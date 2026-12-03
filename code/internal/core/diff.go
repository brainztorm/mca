package core

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

var (
	diffGitLineRe  = regexp.MustCompile(`^diff --git a/(.+?) b/(.+)$`)
	diffGitMultiRe = regexp.MustCompile(`(?m)^diff --git a/(.+?) b/(.+)$`)
)

// SecretPatterns regroupe les motifs de secrets détectés dans les diffs et masqués dans les logs.
var SecretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`),
	regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{30,}\b`),
	regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`),
	regexp.MustCompile(`(?i)(api[_-]?key|secret|token|passw(or)?d)\s*[:=]\s*['"][^'"\s]{12,}['"]`),
	regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{15,}\.[A-Za-z0-9_-]{15,}\.[A-Za-z0-9_-]{10,}\b`),
}

// NeutralizePatterns regroupe les ajouts qui neutralisent un test ou un contrôle de sécurité.
var NeutralizePatterns = []*regexp.Regexp{
	regexp.MustCompile(`^\+.*\b(it|test|describe)\.skip\b`),
	regexp.MustCompile(`^\+.*\b(it|test|describe|context|suite)\.(only|todo)\b`),
	regexp.MustCompile(`^\+.*\b(xit|xdescribe|xtest)\(`),
	regexp.MustCompile(`^\+.*\bprocess\.exit\(0\)`),
	regexp.MustCompile(`^\+.*\|\|\s*true\b`),
	regexp.MustCompile(`^\+.*(--passWithNoTests|--no-verify|continue-on-error)`),
	regexp.MustCompile(`^\+.*\bosv-scanner\b.*(--ignore|exit-code)`),
}

// pySplitLines reproduit `str.splitlines()` de Python (sans conserver les fins de ligne).
func pySplitLines(s string) []string {
	if s == "" {
		return nil
	}
	var lines []string
	start := 0
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		switch r {
		case '\n', '\v', '\f', 0x1c, 0x1d, 0x1e, 0x85, '\u2028', '\u2029':
			lines = append(lines, s[start:i])
			i += size
			start = i
		case '\r':
			lines = append(lines, s[start:i])
			i += size
			if i < len(s) && s[i] == '\n' {
				i++
			}
			start = i
		default:
			i += size
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

// DiffSignature calcule l'empreinte SHA-256 d'un diff indépendante des en-têtes de hunk, des index et du contexte.
func DiffSignature(diff string) string {
	var parts []string
	current := ""
	for _, line := range pySplitLines(diff) {
		if m := diffGitLineRe.FindStringSubmatch(line); m != nil {
			current = m[2]
			parts = append(parts, "\x00file:"+current)
		} else if current != "" &&
			(strings.HasPrefix(line, "+") || strings.HasPrefix(line, "-")) &&
			!strings.HasPrefix(line, "+++") && !strings.HasPrefix(line, "---") {
			parts = append(parts, line)
		}
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\n")))
	return hex.EncodeToString(sum[:])
}

// DiffFiles retourne la liste triée et dédoublonnée des chemins touchés par un diff unifié.
func DiffFiles(diff string) []string {
	seen := map[string]bool{}
	for _, m := range diffGitMultiRe.FindAllStringSubmatch(diff, -1) {
		seen[m[2]] = true
	}
	files := make([]string, 0, len(seen))
	for f := range seen {
		files = append(files, f)
	}
	sort.Strings(files)
	return files
}

// ScanSecrets retourne les motifs de secrets trouvés dans `text` (jamais leur valeur).
func ScanSecrets(text string, knownValues []string) []string {
	hits := []string{}
	for _, p := range SecretPatterns {
		if p.MatchString(text) {
			hits = append(hits, SliceRunes(p.String(), 40))
		}
	}
	for _, v := range knownValues {
		if len([]rune(v)) >= 8 && strings.Contains(text, v) {
			hits = append(hits, "valeur-secrete-connue")
		}
	}
	return hits
}

// NeutralizedTests détecte les lignes ajoutées dans un diff qui neutralisent un test ou un contrôle.
func NeutralizedTests(diff string) []string {
	out := []string{}
	for _, line := range pySplitLines(diff) {
		for _, p := range NeutralizePatterns {
			if p.MatchString(line) {
				out = append(out, SliceRunes(line, 120))
				break
			}
		}
	}
	return out
}
