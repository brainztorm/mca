package core

import (
	"fmt"
	"regexp"
	"strings"
)

// InfraLogPatterns repère les pannes réseau, de registre ou d'image dans les logs d'une étape.
var InfraLogPatterns = regexp.MustCompile(
	`(?i)(ENOTFOUND|ETIMEDOUT|ECONNRESET|ECONNREFUSED|EAI_AGAIN|getaddrinfo|Temporary failure in name resolution|` +
		`no such host|connection refused|i/o timeout|TLS handshake timeout|503 Service|502 Bad Gateway|` +
		`ImagePullBackOff|ErrImagePull|pull access denied|dial tcp .*: (connect|i/o)|context deadline exceeded|` +
		`browserType\.launch: Executable doesn't exist|` +
		`error checking push permissions|UNAUTHORIZED: authentication required)`,
)

var ansiEscapeRe = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)

// StepClass associe chaque étape du pipeline à sa classe d'échec par défaut.
var StepClass = map[string]FailureClass{
	"candidate-policy": FailureClassPolicy,
	"install":          FailureClassCode,
	"regression":       FailureClassCode,
	"security":         FailureClassInfra,
	"security-gate":    FailureClassSecurity,
	"sonar-scan":       FailureClassInfra,
	"quality-gate":     FailureClassQuality,
	"build-image":      FailureClassCode,
	"preview-request":  FailureClassInfra,
	"preview-ready":    FailureClassPreview,
	"playwright-fixed": FailureClassCode,
	"ui-agent-request": FailureClassUIAI,
	"publish-evidence": FailureClassInfra,
	"candidate-result": FailureClassInfra,
}

// StepLabels donne le libellé lisible des étapes affichées dans les commentaires et messages de commit.
var StepLabels = map[string]string{
	"playwright-fixed": "tests d'interface Playwright",
	"ui-agent-request": "inspection d'interface par l'IA",
	"regression":       "tests unitaires",
	"quality-gate":     "qualité du code (SonarQube)",
	"install":          "installation des dépendances",
	"build-image":      "construction de l'image",
	"preview-ready":    "démarrage en préproduction",
}

var excerptMarkers = []string{
	"Error", "error:", "✖", "not ok", "AssertionError", "TypeError",
	"ReferenceError", "SyntaxError", "ℹ fail", "S2688", "rule",
}

// ClassifyFailure retourne (classe, raison) avec classe typée FailureClass.
// Un exitCode nil correspond à `exit_code=None` en Python.
func ClassifyFailure(step string, exitCode *int, logText string) (FailureClass, string) {
	base, ok := StepClass[step]
	if !ok {
		base = FailureClassUnknown
	}
	if step == "security-gate" {
		if exitCode != nil && *exitCode == 1 {
			return FailureClassSecurity, "vulnérabilité non autorisée"
		}
		return FailureClassInfra, "résultat OSV inconnu/invalide"
	}
	if step == "quality-gate" {
		if exitCode != nil && *exitCode == 1 {
			return FailureClassQuality, "bugs ou vulnérabilités dans le code (Sonar)"
		}
		return FailureClassInfra, "résultat Sonar inconnu ou indisponible"
	}
	if exitCode != nil {
		switch *exitCode {
		case 70, 127, 137, 143:
			return FailureClassInfra, fmt.Sprintf("code de sortie technique %d", *exitCode)
		}
	}
	switch base {
	case FailureClassCode, FailureClassUIAI:
		if InfraLogPatterns.MatchString(logText) {
			return FailureClassInfra, "motif réseau/registre dans les logs"
		}
	case FailureClassInfra, FailureClassSecurity, FailureClassPolicy, FailureClassPreview, FailureClassQuality, FailureClassUnknown:
	}
	return base, "échec classé par étape"
}

// FilterLogs réduit les logs envoyés à un agent : retire les codes ANSI, masque les secrets et tronque à `maxChars` (défaut 12000).
func FilterLogs(text string, maxChars int) string {
	if maxChars <= 0 {
		maxChars = 12000
	}
	text = ansiEscapeRe.ReplaceAllString(text, "")
	for _, p := range SecretPatterns {
		text = p.ReplaceAllString(text, "[MASQUÉ]")
	}
	runes := []rune(text)
	if len(runes) > maxChars {
		head := maxChars / 3
		// En Python : `-(2 * max_chars) // 3` est la division entière vers -inf, soit `-((2*maxChars + 2) / 3)`.
		tailLen := (2*maxChars + 2) / 3
		if tailLen > len(runes) {
			tailLen = len(runes)
		}
		return string(runes[:head]) + "\n[...tronqué...]\n" + string(runes[len(runes)-tailLen:])
	}
	return text
}

// StepPhrase rend le libellé lisible d'une étape suivi de son identifiant technique.
func StepPhrase(step string) string {
	if label, ok := StepLabels[step]; ok {
		return fmt.Sprintf("l'étape « %s » (`%s`)", label, step)
	}
	return fmt.Sprintf("l'étape `%s`", step)
}

// FailureExcerpt extrait les lignes les plus parlantes d'un journal d'échec (défauts : maxLines=4, width=200).
func FailureExcerpt(logs string, maxLines, width int) []string {
	if maxLines <= 0 {
		maxLines = 4
	}
	if width <= 0 {
		width = 200
	}
	out := []string{}
	seen := map[string]bool{}
	for _, line := range pySplitLines(logs) {
		s := StripSpace(line)
		if s == "" {
			continue
		}
		matched := false
		for _, m := range excerptMarkers {
			if strings.Contains(s, m) {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		clipped := SliceRunes(s, width)
		if !seen[clipped] {
			seen[clipped] = true
			out = append(out, clipped)
			if len(out) >= maxLines {
				break
			}
		}
	}
	return out
}

func quoteExcerpt(lines []string) string {
	if len(lines) == 0 {
		return "    (aucune ligne d'erreur reconnue : voir le journal du pipeline)"
	}
	indented := make([]string, len(lines))
	for i, x := range lines {
		indented[i] = "    " + x
	}
	return strings.Join(indented, "\n")
}

// RepairStartedComment construit le commentaire posté sur la PR au lancement d'une réparation par l'IA locale.
func RepairStartedComment(step string, cls FailureClass, attempt, maxAttempts int, excerpt []string, renovate bool) string {
	if cls == "" {
		cls = FailureClassCode
	}
	body := []string{
		fmt.Sprintf("**MCA : réparation par l'IA locale lancée** (tentative %d/%d).", attempt, maxAttempts),
		"",
		fmt.Sprintf("Ce qui a échoué : %s — échec classé **%s** (un problème du code, pas une panne technique).", StepPhrase(step), string(cls)),
		"",
		"Extrait du journal :",
		"",
		quoteExcerpt(excerpt),
		"",
		"Ce qui va se passer : un agent isolé demande au modèle d'IA local une correction **limitée aux fichiers autorisés** par le " +
			"contrat du projet (jamais les tests, jamais les dépendances), la vérifie en relançant les tests, puis la pousse sur cette " +
			"branche dans un commit « fix(mca): correction automatique ». La chaîne rejouera alors tous les contrôles.",
	}
	if renovate {
		body = append(body, "", "L'étiquette `stop-updating` est posée pour que Renovate n'écrase pas la correction en repoussant sa branche.")
	}
	body = append(body, "", fmt.Sprintf("Si la correction échoue %d fois, la PR sera confiée à un humain (étiquette `mca-escalated`).", maxAttempts))
	return strings.Join(body, "\n")
}

// FixCommitMessage construit le message du commit publié par MCA pour une correction de l'IA.
func FixCommitMessage(attempt, maxAttempts int, repo string, pr int, step, baseSHA string, files, excerpt []string, model string) string {
	if model == "" {
		model = "modèle local"
	}
	lines := []string{
		fmt.Sprintf("fix(mca): correction automatique (tentative %d/%d)", attempt, maxAttempts),
		"",
		fmt.Sprintf("Pourquoi : dans la PR #%d, %s a échoué. Extrait du journal :", pr, StepPhrase(step)),
		"",
	}
	if len(excerpt) > 0 {
		for _, x := range excerpt {
			lines = append(lines, "    "+x)
		}
	} else {
		lines = append(lines, "    (voir le journal du pipeline)")
	}
	lines = append(lines,
		"",
		fmt.Sprintf("Ce que fait ce commit : correction proposée par l'IA locale (%s), vérifiée par ses", model),
		"tests avant publication, limitée aux fichiers autorisés par le contrat du projet. Fichiers modifiés :",
		"",
	)
	if len(files) > 0 {
		for _, f := range files {
			lines = append(lines, "    - "+f)
		}
	} else {
		lines = append(lines, "    (aucun)")
	}
	lines = append(lines,
		"",
		"Ni les tests, ni les dépendances n'ont été modifiés (contrôlé par MCA avant publication).",
		"",
		fmt.Sprintf("MCA-Task: %s#%d", repo, pr),
		fmt.Sprintf("MCA-Failed-Step: %s", step),
		fmt.Sprintf("MCA-Base-SHA: %s", baseSHA),
		"",
	)
	return strings.Join(lines, "\n")
}

// FixPublishedComment construit le commentaire posté sur la PR quand la correction de l'IA est publiée.
func FixPublishedComment(attempt, maxAttempts int, sha string, files []string) string {
	filesText := "aucun"
	if len(files) > 0 {
		quoted := make([]string, len(files))
		for i, f := range files {
			quoted[i] = "`" + f + "`"
		}
		filesText = strings.Join(quoted, ", ")
	}
	return strings.Join([]string{
		fmt.Sprintf("**MCA : correction de l'IA publiée** (tentative %d/%d), commit `%s`.", attempt, maxAttempts, ShortSHA(sha)),
		"",
		"Fichiers modifiés : " + filesText + ".",
		"",
		"Ni les tests ni les dépendances n'ont été touchés. Le pipeline suivant rejoue tous les contrôles ; si tout passe, " +
			"la PR sera fusionnée et mise en production automatiquement.",
	}, "\n")
}
