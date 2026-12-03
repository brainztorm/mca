// Package checkprojectrules implémente le contrôle automatique des règles du projet MCA (`PROJECT_RULES.md` §9).
package checkprojectrules

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/dlclark/regexp2"
)

// Constantes de règles (PROJECT_RULES.md).
const (
	LimiteTitre                = 255
	LimiteCorps                = 65536
	LimiteNomEtiquette         = 50
	LimiteDescriptionEtiquette = 100
	LimiteAgentsLignes         = 200
	LimiteAgentsOctets         = 15000
)

var (
	// §3 : la racine est une liste fermée. Dossiers suivis d'un « / ».
	racinePermise = map[string]bool{
		"README.md": true, "README.fr.md": true, "AGENTS.md": true, "PROJECT_RULES.md": true,
		"code/": true, "config/": true, "issues/": true, "docs/": true,
		"legacy/": true, ".claude/": true, ".local/": true,
		".git/": true, ".gitignore": true,
	}

	// Garde-fou 100 % Go : extensions de scripts interdites dans le dépôt.
	extensionsInterdites = map[string]bool{
		".py": true, ".sh": true, ".rb": true,
	}

	// §7 : fichiers en majuscules, liste fermée.
	majusculesRacine = map[string]bool{
		"README.fr.md": true,
		"AGENTS.md":    true, "PROJECT_RULES.md": true, "LICENSE": true,
		"CHANGELOG.md": true, "CONTRIBUTING.md": true, "SECURITY.md": true,
	}
	majusculesPartout = regexp.MustCompile(`^(README\.md|Dockerfile(\.[a-z0-9-]+)?|Brewfile)$`)
	interditsAbsolus  = map[string]bool{"CLAUDE.local.md": true}
	dossiersFrancais  = map[string]bool{
		"outils": true, "recette": true, "donnees_test": true, "quick_start_reel": true, "releves": true,
	}

	// §3 et §7 : contenu de dépôts embarqués (poussés dans Forgejo).
	depotsEmbarques = []string{"code/gitops/", "code/demo-app/"}

	nonVivants    = map[string]bool{}
	entreesIssues = map[string]bool{
		"future/": true, "present/": true, "past/": true, "labels.yaml": true, "template.md": true,
	}
	clesEnTete = []string{"title", "labels"}

	// Regexes standard (RE2).
	motifRelation         = regexp.MustCompile(`^(Bloquée par|Partie de|Remplace|Doublon de)\s*:`)
	motifRelationComplete = regexp.MustCompile(`\A(Bloquée par|Partie de|Remplace|Doublon de) : MCA-(\d+)\.\z`)
	motifCheminIssue      = regexp.MustCompile(`issues/(?:future|present|past)/\d`)
	motifZeroDeTete       = regexp.MustCompile(`\bMCA-(0\d*)\b`)
	ancienNomCourt        = string([]byte{97, 105, 114})
	ancienNomLong         = string([]byte{97, 105, 114, 109, 99, 115})
	motifAncienNomLong    = regexp.MustCompile(`(?i)` + ancienNomLong)
	ancienNomAuteur       = string([]byte{103, 105, 108, 98, 101, 114, 116})
	motifAncienNomAuteur  = regexp.MustCompile("(?i)" + ancienNomAuteur)
	motifYAMLNonTexte     = regexp.MustCompile(`\A(?i)(?:y|n|yes|no|true|false|on|off|null|~|[-+]?(?:\d[\d_]*(?:\.\d*)?|\.\d+)(?:e[-+]?\d+)?|0x[0-9a-f]+|0o[0-7]+|[-+]?\.(?:inf|nan)|\d{4}-\d{1,2}-\d{1,2}(?:[t ]\d{1,2}:\d{2}:\d{2}(?:\.\d*)?\s*(?:z|[-+]\d{1,2}(?::\d{2})?)?)?)\z`)
	motifAncienneRef      = regexp.MustCompile(`\b(?:[TD]\d{2}|U[1-7]|RF-\d+)\b`)
	motifRefDansReprise   = regexp.MustCompile(`\b[A-Z]{1,4}-?\d{1,3}\b`)
	motifClotureCode      = regexp.MustCompile(`^\s*(` + "`" + `{3,}|~{3,})`)
	motifCarSpeciaux      = regexp.MustCompile(`[^A-Za-z0-9._/-]`)
	motifDossierTirets    = regexp.MustCompile(`\A[a-z0-9]+(-[a-z0-9]+)*\z`)
	motifMajuscule        = regexp.MustCompile(`[A-Z]`)
	motifSkillPath        = regexp.MustCompile(`\A\.claude/skills/[^/]+/SKILL\.md\z`)
	motifDocNom           = regexp.MustCompile(`\A[a-z0-9]+(-[a-z0-9]+)*\.(md|drawio)\z`)
	motifSuffixeBase      = regexp.MustCompile(`(?i)[_.-](v\d+|final|old|bak|backup|copy|copie|orig)$`)
	motifSuffixeNom       = regexp.MustCompile(`(?i)\.(bak|orig|old)$`)
	motifLigneEnTete      = regexp.MustCompile(`\A([a-z_]+):(?: (.*))?\z`)
	motifListeLabels      = regexp.MustCompile(`\A\[([^\[\]]*)\]\z`)
	motifImage            = regexp.MustCompile(`(?i)!\[|<img\b`)
	motifEncadre          = regexp.MustCompile(`(?m)^\s*>\s*\[!`)
	motifDetails          = regexp.MustCompile(`(?i)<details\b`)
	motifLienInline       = regexp.MustCompile(`\]\(\s*<?([^)\s>]*)`)
	motifLienHTML         = regexp.MustCompile(`(?i)<a\s[^>]*href=["']([^"']*)`)
	motifScheme           = regexp.MustCompile(`(?i)^[a-z][a-z0-9+.-]*:`)
	motifStructure        = regexp.MustCompile(`^\s*(?:[-*+]\s|\d+[.)]\s|\||#{1,6}(?:\s|$)|>|\[\^[^\]]+\]:|<!--|(?:-{3,}|\*{3,}|_{3,}|={3,})\s*$)`)
	motifNumeroIssue      = regexp.MustCompile(`\A\d{4}\z`)
	motifLigneLabel       = regexp.MustCompile(`\A(- |  )([a-z]+):(?: (.*))?\z`)
	motifNomEtiquette     = regexp.MustCompile(`\A[a-z0-9]+( [a-z0-9]+)*\z`)
	motifCouleurEtiquette = regexp.MustCompile(`\A[0-9a-fA-F]{6}\z`)
	motifEntreeFil        = regexp.MustCompile(`\A## \d{4}-(0[1-9]|1[0-2])-(0[1-9]|[12]\d|3[01]) ([01]\d|2[0-3]):[0-5]\d — \S.*\z`)
	motifBranche          = regexp.MustCompile(`^mca-0*([1-9]\d*)(?:-|$)`)
	motifTitreMarkdown    = regexp.MustCompile("[`*\\[\\]<>]|^#|__")
	motifCaseNonCochee    = regexp.MustCompile(`(?m)^\s*[-*+] \[ \]`)

	// Regexes avec lookahead/lookbehind/backreference (github.com/dlclark/regexp2).
	motifCodeEnLigne = regexp2.MustCompile("(`+)(?:(?!\\1).)+?\\1", regexp2.None)
	motifLienDef     = regexp2.MustCompile(`^\s*\[(?!\^)[^\]]+\]:\s*<?(\S+?)>?\s*$`, regexp2.Multiline)
	motifRefDiese    = regexp2.MustCompile(`(?<![\w&#/])#\d+\b`, regexp2.None)
	motifMentionAt   = regexp2.MustCompile(`(?<![\w.@/+-])@[A-Za-z0-9_][A-Za-z0-9_-]*`, regexp2.None)

	motifsSecrets = []secretRule{
		{nature: "clé privée", re: regexp2.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`, regexp2.None)},
		{nature: "jeton GitHub", re: regexp2.MustCompile(`\b(?:gh[pousr]_[A-Za-z0-9]{36,}|github_pat_[A-Za-z0-9_]{22,})`, regexp2.None)},
		{nature: "jeton GitLab", re: regexp2.MustCompile(`\bglpat-[A-Za-z0-9_-]{20,}`, regexp2.None)},
		{nature: "jeton SonarQube", re: regexp2.MustCompile(`\bsq[pau]_[0-9a-f]{40}\b`, regexp2.None)},
		{nature: "clé AWS", re: regexp2.MustCompile(`\bAKIA[0-9A-Z]{16}\b`, regexp2.None)},
		{nature: "jeton Slack", re: regexp2.MustCompile(`\bxox[abprs]-[A-Za-z0-9-]{10,}`, regexp2.None)},
		{nature: "jeton JWT", re: regexp2.MustCompile(`(?<![A-Za-z0-9])eyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}`, regexp2.None)},
		{nature: "mot de passe ou jeton en clair", re: regexp2.MustCompile(
			`\b(?:password|passwd|pwd|mot de passe|secret|token|jeton)\b["']?\s*[:=]\s*["']?(?=[^\s"'`+"`"+`]*\d)(?=[^\s"'`+"`"+`]*[A-Za-z])[A-Za-z0-9+/=_.!%^&*-]{8,}`,
			regexp2.IgnoreCase)},
	}
)

type secretRule struct {
	nature string
	re     *regexp2.Regexp
}

// Exceptions représente les exceptions temporaires de la reprise (vides depuis le lot 7).
type Exceptions struct {
	Racine              map[string]string
	Noms                map[string]string
	AnciennesReferences map[string]string
	AgentsMD            string
}

// DefaultExceptions est la table des exceptions actives (vide au lot 7).
var DefaultExceptions = Exceptions{
	Racine:              map[string]string{},
	Noms:                map[string]string{},
	AnciennesReferences: map[string]string{},
	AgentsMD:            "",
}

// NombreDExceptions compte les exceptions actives dans exc.
func NombreDExceptions(exc Exceptions) int {
	n := len(exc.Racine) + len(exc.Noms) + len(exc.AnciennesReferences)
	if exc.AgentsMD != "" {
		n++
	}
	return n
}

// PasUnDepotGit signale qu'un répertoire n'est pas un dépôt git.
type PasUnDepotGit struct {
	Dir string
}

func (e *PasUnDepotGit) Error() string { return e.Dir }

// defaultRootFunc permet aux tests de substituer la détection de racine par défaut.
var defaultRootFunc = RacineParDefaut

// RacineParDefaut retourne la racine du dépôt git contenant l'exécutable ou le répertoire courant, ou "" hors dépôt.
func RacineParDefaut() string {
	candidates := []string{}
	if exe, err := os.Executable(); err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			exe = real
		}
		candidates = append(candidates, filepath.Dir(exe))
	}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, wd)
	}
	for _, dir := range candidates {
		cmd := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel")
		out, err := cmd.Output()
		if err == nil {
			top := strings.TrimSpace(string(out))
			if top != "" {
				return top
			}
		}
	}
	return ""
}

// FichiersVisibles rend les chemins relatifs triés des fichiers que git voit (suivis, ou nouveaux et non ignorés) existant sur le disque.
func FichiersVisibles(racine string) ([]string, error) {
	cmd := exec.Command("git", "-C", racine, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	out, err := cmd.Output()
	if err != nil {
		return nil, &PasUnDepotGit{Dir: racine}
	}
	seen := map[string]bool{}
	for _, part := range bytes.Split(out, []byte{0}) {
		if len(part) == 0 {
			continue
		}
		seen[string(part)] = true
	}
	chemins := make([]string, 0, len(seen))
	for c := range seen {
		chemins = append(chemins, c)
	}
	sort.Strings(chemins)
	res := make([]string, 0, len(chemins))
	for _, c := range chemins {
		fi, err := os.Stat(filepath.Join(racine, filepath.FromSlash(c)))
		if err == nil && fi.Mode().IsRegular() {
			res = append(res, c)
		}
	}
	return res, nil
}

func lireTexte(racine, chemin string) (string, bool) {
	raw, err := os.ReadFile(filepath.Join(racine, filepath.FromSlash(chemin)))
	if err != nil || !utf8.Valid(raw) {
		return "", false
	}
	// Normalisation des fins de ligne CRLF/CR en LF.
	s := string(raw)
	if strings.ContainsRune(s, '\r') {
		s = strings.ReplaceAll(s, "\r\n", "\n")
		s = strings.ReplaceAll(s, "\r", "\n")
	}
	return s, true
}

// fnmatchMatch reproduit la correspondance de motifs POSIX : `*` traverse les `/`, `?` vaut un caractère, `[seq]` / `[!seq]` gère les classes.
func fnmatchMatch(name, pat string) bool {
	return fnmatchRunes([]rune(name), []rune(pat))
}

func fnmatchRunes(name, pat []rune) bool {
	ni, pi := 0, 0
	starP, starN := -1, -1
	for ni < len(name) {
		if pi < len(pat) {
			switch pat[pi] {
			case '*':
				starP = pi
				starN = ni
				pi++
				continue
			case '?':
				pi++
				ni++
				continue
			case '[':
				if matched, nextP, ok := matchBracket(name[ni], pat, pi); ok {
					if matched {
						pi = nextP
						ni++
						continue
					}
					goto backtrack
				}
				// `[` sans `]` fermant : littéral `[`
				if name[ni] == '[' {
					pi++
					ni++
					continue
				}
				goto backtrack
			default:
				if name[ni] == pat[pi] {
					pi++
					ni++
					continue
				}
			}
		}
	backtrack:
		if starP != -1 {
			pi = starP + 1
			starN++
			ni = starN
			continue
		}
		return false
	}
	for pi < len(pat) && pat[pi] == '*' {
		pi++
	}
	return pi == len(pat)
}

func matchBracket(ch rune, pat []rune, start int) (matched bool, next int, ok bool) {
	j := start + 1
	if j >= len(pat) {
		return false, 0, false
	}
	neg := false
	if pat[j] == '!' {
		neg = true
		j++
	}
	if j < len(pat) && pat[j] == ']' {
		j++
	}
	for j < len(pat) && pat[j] != ']' {
		j++
	}
	if j >= len(pat) {
		return false, 0, false
	}
	inner := pat[start+1 : j]
	if neg {
		inner = inner[1:]
	}
	found := false
	for k := 0; k < len(inner); k++ {
		if k+2 < len(inner) && inner[k+1] == '-' {
			lo, hi := inner[k], inner[k+2]
			if lo <= ch && ch <= hi {
				found = true
			}
			k += 2
		} else if inner[k] == ch {
			found = true
		}
	}
	if neg {
		found = !found
	}
	return found, j + 1, true
}

func couvert(chemin string, motifs []string) bool {
	for _, m := range motifs {
		if fnmatchMatch(chemin, m+"*") {
			return true
		}
	}
	return false
}

// HorsCode retire les blocs de code (lignes vidées) et, si enLigne, le code en ligne (remplacé par des espaces), en conservant les numéros de ligne.
func HorsCode(texte string, enLigne bool) string {
	lignesIn := strings.Split(texte, "\n")
	lignes := make([]string, 0, len(lignesIn))
	dansBloc := false
	cloture := ""
	for _, ligne := range lignesIn {
		m := motifClotureCode.FindStringSubmatch(ligne)
		if dansBloc {
			if m != nil && m[1][0] == cloture[0] && len(m[1]) >= len(cloture) {
				dansBloc = false
			}
			lignes = append(lignes, "")
			continue
		}
		if m != nil {
			dansBloc = true
			cloture = m[1]
			lignes = append(lignes, "")
			continue
		}
		if enLigne && strings.ContainsRune(ligne, '`') {
			replaced, err := motifCodeEnLigne.ReplaceFunc(ligne, func(m regexp2.Match) string {
				return strings.Repeat(" ", utf8.RuneCountInString(m.String()))
			}, -1, -1)
			if err == nil {
				ligne = replaced
			}
		}
		lignes = append(lignes, ligne)
	}
	return strings.Join(lignes, "\n")
}

// ValeurYAML analyse la valeur scalaire d'une ligne `clé: valeur`.
func ValeurYAML(brut string) (string, string) {
	brut = strings.TrimSpace(brut)
	if len(brut) >= 2 && brut[0] == brut[len(brut)-1] && (brut[0] == '"' || brut[0] == '\'') {
		return brut[1 : len(brut)-1], ""
	}
	if brut != "" && (strings.ContainsRune("[]{}&*!|>'\"%@`,#?:", rune(brut[0])) || strings.Contains(brut, ": ") || strings.Contains(brut, " #")) {
		return brut, "valeur à mettre entre guillemets (YAML)"
	}
	if motifYAMLNonTexte.MatchString(brut) {
		return brut, "valeur à mettre entre guillemets (YAML la lirait comme un booléen, un nombre, une date ou une valeur vide)"
	}
	return brut, ""
}

type excCle struct {
	famille string
	cle     string
}

func matchException(cible string, table map[string]string) (string, bool) {
	if len(table) == 0 {
		return "", false
	}
	keys := make([]string, 0, len(table))
	for m := range table {
		keys = append(keys, m)
	}
	sort.Strings(keys)
	for _, m := range keys {
		if fnmatchMatch(cible, m) {
			return m, true
		}
	}
	return "", false
}

func controlerRacine(chemins []string, exc Exceptions, ecarts *[]string, utilisees map[excCle]bool) {
	set := map[string]bool{}
	for _, c := range chemins {
		if idx := strings.IndexByte(c, '/'); idx >= 0 {
			set[c[:idx]+"/"] = true
		} else {
			set[c] = true
		}
	}
	entrees := make([]string, 0, len(set))
	for e := range set {
		entrees = append(entrees, e)
	}
	sort.Strings(entrees)
	for _, entree := range entrees {
		if racinePermise[entree] {
			continue
		}
		if cle, ok := matchException(entree, exc.Racine); ok {
			utilisees[excCle{"racine", cle}] = true
			continue
		}
		*ecarts = append(*ecarts, fmt.Sprintf("%s : hors de la liste fermée de la racine (PROJECT_RULES.md §3)", entree))
	}
}

// EcartsDeNom renvoie les écarts de nommage (§7) d'un chemin hors de legacy/ et des dépôts embarqués.
func EcartsDeNom(chemin string) []string {
	var ecarts []string
	parties := strings.Split(chemin, "/")
	nom := parties[len(parties)-1]
	if motifCarSpeciaux.MatchString(chemin) {
		ecarts = append(ecarts, "espace, accent ou caractère spécial")
	}
	for _, dossier := range parties[:len(parties)-1] {
		if strings.HasPrefix(dossier, ".") {
			continue
		}
		if dossiersFrancais[dossier] {
			ecarts = append(ecarts, fmt.Sprintf("dossier « %s » en français : nom anglais attendu", dossier))
			continue
		}
		if motifDossierTirets.MatchString(dossier) {
			continue
		}
		ecarts = append(ecarts, fmt.Sprintf("dossier « %s » : minuscules et tirets", dossier))
	}
	if interditsAbsolus[nom] {
		ecarts = append(ecarts, "nom interdit (empêche Claude Code de lire AGENTS.md)")
	} else if motifMajuscule.MatchString(nom) {
		if majusculesRacine[nom] {
			if len(parties) > 1 {
				ecarts = append(ecarts, "ce nom en majuscules n'existe qu'à la racine")
			}
		} else if nom == "SKILL.md" {
			if !motifSkillPath.MatchString(chemin) {
				ecarts = append(ecarts, "SKILL.md n'existe que dans .claude/skills/<nom>/")
			}
		} else if !majusculesPartout.MatchString(nom) {
			ecarts = append(ecarts, "majuscules hors de la liste fermée")
		}
	} else if (strings.HasSuffix(nom, ".md") || strings.HasSuffix(nom, ".drawio")) && !motifDocNom.MatchString(nom) {
		ecarts = append(ecarts, "document : minuscules et tirets")
	}
	base := nom
	if !strings.HasPrefix(nom, ".") {
		base = strings.SplitN(nom, ".", 2)[0]
	}
	if motifSuffixeBase.MatchString(base) || strings.HasSuffix(nom, "~") || motifSuffixeNom.MatchString(nom) {
		ecarts = append(ecarts, "suffixe de version ou d'état")
	}
	return ecarts
}

func controlerNoms(chemins []string, exc Exceptions, ecarts *[]string, utilisees map[excCle]bool) {
	for _, chemin := range chemins {
		if strings.HasPrefix(chemin, "legacy/") || couvert(chemin, depotsEmbarques) {
			continue
		}
		trouves := EcartsDeNom(chemin)
		if len(trouves) == 0 {
			continue
		}
		if cle, ok := matchException(chemin, exc.Noms); ok {
			utilisees[excCle{"noms", cle}] = true
			continue
		}
		for _, e := range trouves {
			*ecarts = append(*ecarts, fmt.Sprintf("%s : %s (PROJECT_RULES.md §7)", chemin, e))
		}
	}
}

type enTete struct {
	hasTitle  bool
	title     string
	hasLabels bool
	labels    []string
}

func lireEnTete(texte string) (enTete, string, []string) {
	lignes := strings.Split(texte, "\n")
	fin := -1
	if len(lignes) > 0 && lignes[0] == "---" {
		for i := 1; i < len(lignes); i++ {
			if lignes[i] == "---" {
				fin = i
				break
			}
		}
	}
	if fin == -1 {
		return enTete{}, texte, []string{"en-tête `---` absent"}
	}
	var cles enTete
	var erreurs []string
	vus := map[string]bool{}
	for _, ligne := range lignes[1:fin] {
		m := motifLigneEnTete.FindStringSubmatch(ligne)
		if m == nil {
			erreurs = append(erreurs, fmt.Sprintf("ligne d'en-tête illisible : %s", fmt.Sprintf("%q", ligne)))
			continue
		}
		cle, valeur := m[1], m[2]
		if cle != "title" && cle != "labels" {
			erreurs = append(erreurs, fmt.Sprintf("clé d'en-tête interdite : %s (seulement title et labels)", cle))
		} else if vus[cle] {
			erreurs = append(erreurs, fmt.Sprintf("clé d'en-tête en double : %s", cle))
		} else if cle == "labels" {
			vus[cle] = true
			cles.hasLabels = true
			trimmed := strings.TrimSpace(valeur)
			if !motifListeLabels.MatchString(trimmed) {
				erreurs = append(erreurs, "labels : liste entre crochets attendue, par exemple [bug, documentation]")
				cles.labels = nil
			} else {
				inner := trimmed[1 : len(trimmed)-1]
				for _, elem := range strings.Split(inner, ",") {
					if strings.TrimSpace(elem) != "" {
						v, _ := ValeurYAML(elem)
						cles.labels = append(cles.labels, v)
					}
				}
			}
		} else {
			vus[cle] = true
			cles.hasTitle = true
			v, err := ValeurYAML(valeur)
			cles.title = v
			if err != "" {
				erreurs = append(erreurs, fmt.Sprintf("title : %s", err))
			}
		}
	}
	for _, cle := range clesEnTete {
		if !vus[cle] {
			erreurs = append(erreurs, fmt.Sprintf("clé d'en-tête absente : %s", cle))
		}
	}
	return cles, strings.Join(lignes[fin+1:], "\n"), erreurs
}

func regexp2FindAllGroup1(re *regexp2.Regexp, s string) []string {
	var out []string
	m, err := re.FindStringMatch(s)
	for err == nil && m != nil {
		g := m.GroupByNumber(1)
		if g != nil {
			out = append(out, g.String())
		}
		m, err = re.FindNextMatch(m)
	}
	return out
}

func regexp2Match(re *regexp2.Regexp, s string) bool {
	ok, err := re.MatchString(s)
	return err == nil && ok
}

// EcartsDeRedaction renvoie les écarts de rédaction (§4.6) d'un issue.md ou d'un comments.md.
func EcartsDeRedaction(texte string) []string {
	var ecarts []string
	if motifCheminIssue.MatchString(texte) {
		ecarts = append(ecarts, "chemin d'une issue précise issues/<temps>/NNNN (il change quand l'issue avance : citer MCA-n)")
	}
	prose := HorsCode(texte, true)
	if motifImage.MatchString(prose) {
		ecarts = append(ecarts, "image (citer le fichier de l'issue par son nom)")
	}
	if motifEncadre.MatchString(prose) {
		ecarts = append(ecarts, "encadré > [!…] (non vérifié sur Forgejo)")
	}
	if motifDetails.MatchString(prose) {
		ecarts = append(ecarts, "section repliable <details> (non vérifiée sur Forgejo)")
	}
	if strings.Contains(prose, "$$") {
		ecarts = append(ecarts, "formule mathématique $$ (non vérifiée sur Forgejo)")
	}
	var cibles []string
	for _, m := range motifLienInline.FindAllStringSubmatch(prose, -1) {
		cibles = append(cibles, m[1])
	}
	cibles = append(cibles, regexp2FindAllGroup1(motifLienDef, prose)...)
	for _, m := range motifLienHTML.FindAllStringSubmatch(prose, -1) {
		cibles = append(cibles, m[1])
	}
	for _, cible := range cibles {
		if !motifScheme.MatchString(cible) {
			aff := cible
			if aff == "" {
				aff = "vide"
			}
			ecarts = append(ecarts, fmt.Sprintf("lien relatif (%s)", aff))
		}
	}
	if regexp2Match(motifRefDiese, prose) {
		ecarts = append(ecarts, "référence #n (sur une forge, c'est une autre issue : citer MCA-n)")
	}
	if regexp2Match(motifMentionAt, prose) {
		ecarts = append(ecarts, "mention @nom (les comptes diffèrent d'une forge à l'autre)")
	}
	return ecarts
}

func estProse(ligne string) bool {
	return strings.TrimSpace(ligne) != "" &&
		!strings.HasPrefix(ligne, "    ") &&
		!strings.HasPrefix(ligne, "\t") &&
		!motifStructure.MatchString(ligne) &&
		!motifRelation.MatchString(ligne) &&
		!strings.HasPrefix(ligne, "Reprise de ")
}

func paragraphesSurPlusieursLignes(texte string) []int {
	lignes := strings.Split(HorsCode(texte, false), "\n")
	var suites []int
	for i := 1; i < len(lignes); i++ {
		if estProse(lignes[i]) && estProse(lignes[i-1]) {
			suites = append(suites, i+1)
		}
	}
	return suites
}

func controlerParagraphes(lieu, texte string, decalage int, ecarts *[]string) {
	suites := paragraphesSurPlusieursLignes(texte)
	if len(suites) > 0 {
		autres := ""
		if len(suites) > 1 {
			autres = fmt.Sprintf(" (et %d autre(s) ligne(s))", len(suites)-1)
		}
		*ecarts = append(*ecarts, fmt.Sprintf(
			"%s:%d : paragraphe sur plusieurs lignes%s ; un paragraphe = une seule ligne (PROJECT_RULES.md §4.6)",
			lieu, suites[0]+decalage, autres,
		))
	}
}

func titres2(texte string) []string {
	var res []string
	for _, l := range strings.Split(HorsCode(texte, true), "\n") {
		if strings.HasPrefix(l, "## ") {
			res = append(res, strings.TrimSpace(l[3:]))
		}
	}
	return res
}

func section(corps, titre string) []string {
	brutes := strings.Split(corps, "\n")
	nettes := strings.Split(HorsCode(corps, true), "\n")
	var lignes []string
	dedans := false
	for i := 0; i < len(brutes) && i < len(nettes); i++ {
		if strings.HasPrefix(nettes[i], "## ") {
			dedans = strings.TrimSpace(nettes[i][3:]) == titre
			continue
		}
		if dedans {
			lignes = append(lignes, brutes[i])
		}
	}
	return lignes
}

type issueInfo struct {
	temps          string
	dossier        string
	fichiers       map[string]bool
	doublonSignale bool
}

func lireIssues(chemins []string, ecarts *[]string) map[int]*issueInfo {
	issues := map[int]*issueInfo{}
	for _, chemin := range chemins {
		if !strings.HasPrefix(chemin, "issues/") {
			continue
		}
		parties := strings.Split(chemin, "/")
		entree := parties[1]
		if len(parties) > 2 {
			entree += "/"
		}
		if !entreesIssues[entree] {
			*ecarts = append(*ecarts, fmt.Sprintf("%s : issues/ ne contient que future/, present/, past/, labels.yaml et template.md", chemin))
			continue
		}
		if len(parties) == 2 {
			continue
		}
		if len(parties) < 4 {
			*ecarts = append(*ecarts, fmt.Sprintf("%s : un temps ne contient que des dossiers d'issue", chemin))
			continue
		}
		numero := parties[2]
		if !motifNumeroIssue.MatchString(numero) || numero == "0000" {
			*ecarts = append(*ecarts, fmt.Sprintf("%s : numéro d'issue à 4 chiffres, à partir de 0001, attendu, pas « %s »", chemin, numero))
			continue
		}
		n, _ := strconv.Atoi(numero)
		dossier := strings.Join(parties[:3], "/")
		deja, ok := issues[n]
		if ok && deja.dossier != dossier {
			if !deja.doublonSignale {
				*ecarts = append(*ecarts, fmt.Sprintf("%s : numéro déjà pris par %s (unique sur les trois temps)", dossier, deja.dossier))
				deja.doublonSignale = true
			}
			continue
		}
		if !ok {
			deja = &issueInfo{temps: parties[1], dossier: dossier, fichiers: map[string]bool{}}
			issues[n] = deja
		}
		deja.fichiers[strings.Join(parties[3:], "/")] = true
	}
	return issues
}

func lireEtiquettes(racine string, ecarts *[]string) map[string]map[string]string {
	texte, ok := lireTexte(racine, "issues/labels.yaml")
	if !ok {
		*ecarts = append(*ecarts, "issues/labels.yaml : absent (les étiquettes sont définies là, PROJECT_RULES.md §4.7)")
		return map[string]map[string]string{}
	}
	cleOK := map[string]bool{"name": true, "color": true, "description": true}
	var liste []map[string]string
	var courante map[string]string
	for idx, ligne := range strings.Split(texte, "\n") {
		num := idx + 1
		if strings.TrimSpace(ligne) == "" || strings.HasPrefix(strings.TrimLeft(ligne, " \t\r\n\v\f"), "#") {
			continue
		}
		m := motifLigneLabel.FindStringSubmatch(ligne)
		if m == nil {
			*ecarts = append(*ecarts, fmt.Sprintf("issues/labels.yaml:%d : ligne illisible (attendu : « - name: … » puis « color: », « description: »)", num))
			continue
		}
		if m[1] == "- " {
			courante = map[string]string{}
			liste = append(liste, courante)
		} else if courante == nil {
			*ecarts = append(*ecarts, fmt.Sprintf("issues/labels.yaml:%d : propriété hors d'une étiquette", num))
			continue
		}
		cle := m[2]
		valeur, err := ValeurYAML(m[3])
		_, deja := courante[cle]
		if !cleOK[cle] || deja {
			*ecarts = append(*ecarts, fmt.Sprintf("issues/labels.yaml:%d : propriété « %s » inconnue ou en double", num, cle))
		}
		if err != "" {
			*ecarts = append(*ecarts, fmt.Sprintf("issues/labels.yaml:%d : %s", num, err))
		}
		courante[cle] = valeur
	}
	resultat := map[string]map[string]string{}
	for _, e := range liste {
		nom := e["name"]
		lieu := fmt.Sprintf("issues/labels.yaml, étiquette « %s »", nom)
		_, hasName := e["name"]
		_, hasColor := e["color"]
		_, hasDesc := e["description"]
		if len(e) != 3 || !hasName || !hasColor || !hasDesc {
			*ecarts = append(*ecarts, fmt.Sprintf("%s : name, color et description attendus", lieu))
		}
		if utf8.RuneCountInString(nom) > LimiteNomEtiquette || !motifNomEtiquette.MatchString(nom) {
			*ecarts = append(*ecarts, fmt.Sprintf("%s : nom en mots anglais minuscules séparés par une espace, %d caractères au plus, sans / ni :: ni ,", lieu, LimiteNomEtiquette))
		}
		if !motifCouleurEtiquette.MatchString(e["color"]) {
			*ecarts = append(*ecarts, fmt.Sprintf("%s : couleur à 6 chiffres hexadécimaux, sans #", lieu))
		}
		if utf8.RuneCountInString(e["description"]) > LimiteDescriptionEtiquette {
			*ecarts = append(*ecarts, fmt.Sprintf("%s : description de plus de %d caractères", lieu, LimiteDescriptionEtiquette))
		}
		if _, dup := resultat[nom]; dup {
			*ecarts = append(*ecarts, fmt.Sprintf("%s : nom en double", lieu))
		}
		resultat[nom] = e
	}
	return resultat
}

func controlerFil(lieu, texte string, ecarts *[]string) {
	lignes := strings.Split(texte, "\n")
	code := strings.Split(HorsCode(texte, true), "\n")
	var debuts []int
	for i, l := range code {
		if strings.HasPrefix(l, "## ") {
			debuts = append(debuts, i)
		}
	}
	avantFin := len(lignes)
	if len(debuts) > 0 {
		avantFin = debuts[0]
	}
	for _, l := range lignes[:avantFin] {
		if strings.TrimSpace(l) != "" {
			*ecarts = append(*ecarts, fmt.Sprintf("%s : du texte avant la première entrée", lieu))
			break
		}
	}
	for k, i := range debuts {
		if !motifEntreeFil.MatchString(lignes[i]) {
			*ecarts = append(*ecarts, fmt.Sprintf("%s:%d : titre d'entrée attendu « ## AAAA-MM-JJ HH:MM — auteur »", lieu, i+1))
		}
		fin := len(lignes)
		if k+1 < len(debuts) {
			fin = debuts[k+1]
		}
		if utf8.RuneCountInString(strings.Join(lignes[i:fin], "\n")) > LimiteCorps {
			*ecarts = append(*ecarts, fmt.Sprintf("%s:%d : entrée de plus de %d caractères", lieu, i+1, LimiteCorps))
		}
	}
	for _, e := range EcartsDeRedaction(texte) {
		*ecarts = append(*ecarts, fmt.Sprintf("%s : %s (PROJECT_RULES.md §4.6)", lieu, e))
	}
	controlerParagraphes(lieu, texte, 0, ecarts)
}

func containsStr(slice []string, target string) bool {
	for _, s := range slice {
		if s == target {
			return true
		}
	}
	return false
}

func controlerIssues(racine string, chemins []string, ecarts *[]string) map[string][]string {
	reprises := map[string][]string{}
	hasIssues := false
	for _, c := range chemins {
		if strings.HasPrefix(c, "issues/") {
			hasIssues = true
			break
		}
	}
	if !hasIssues {
		return reprises
	}
	issues := lireIssues(chemins, ecarts)
	etiquettes := lireEtiquettes(racine, ecarts)

	numeroBranche := 0
	cmd := exec.Command("git", "-C", racine, "symbolic-ref", "--quiet", "--short", "HEAD")
	if out, err := cmd.Output(); err == nil {
		if m := motifBranche.FindStringSubmatch(strings.TrimSpace(string(out))); m != nil {
			numeroBranche, _ = strconv.Atoi(m[1])
		}
	}

	nums := make([]int, 0, len(issues))
	for n := range issues {
		nums = append(nums, n)
	}
	sort.Ints(nums)

	reglesTemps := []struct{ nom, permis string }{
		{"question", "future"},
		{"in progress", "present"},
		{"wontfix", "past"},
		{"duplicate", "past"},
	}

	for _, n := range nums {
		issue := issues[n]
		lieu, temps := issue.dossier, issue.temps
		if !issue.fichiers["issue.md"] {
			*ecarts = append(*ecarts, fmt.Sprintf("%s : issue.md absent", lieu))
			continue
		}
		texte, _ := lireTexte(racine, lieu+"/issue.md")
		cles, corps, erreurs := lireEnTete(texte)
		for _, e := range erreurs {
			*ecarts = append(*ecarts, fmt.Sprintf("%s/issue.md : %s", lieu, e))
		}
		titre := cles.title
		if strings.TrimSpace(titre) == "" && cles.hasTitle {
			*ecarts = append(*ecarts, fmt.Sprintf("%s/issue.md : titre vide", lieu))
		}
		if utf8.RuneCountInString(titre) > LimiteTitre {
			*ecarts = append(*ecarts, fmt.Sprintf("%s/issue.md : titre de plus de %d caractères", lieu, LimiteTitre))
		}
		if motifTitreMarkdown.MatchString(titre) {
			*ecarts = append(*ecarts, fmt.Sprintf("%s/issue.md : titre en texte simple, sans Markdown", lieu))
		}
		if utf8.RuneCountInString(corps) > LimiteCorps {
			*ecarts = append(*ecarts, fmt.Sprintf("%s/issue.md : corps de plus de %d caractères", lieu, LimiteCorps))
		}
		t2 := titres2(corps)
		if len(t2) != 2 || t2[0] != "Contexte" || t2[1] != "Attendu" {
			*ecarts = append(*ecarts, fmt.Sprintf("%s/issue.md : le corps a deux sections, « ## Contexte » puis « ## Attendu »", lieu))
		}
		noms := cles.labels
		implementation := (temps == "future" || temps == "present") &&
			((numeroBranche != 0 && n == numeroBranche) || (temps == "present" && containsStr(noms, "in progress")))
		if implementation && issue.fichiers["plan.md"] && !issue.fichiers["supervision.md"] {
			*ecarts = append(*ecarts, fmt.Sprintf("%s : plan.md sans supervision.md (PROJECT_RULES.md §4.3)", lieu))
		}
		for _, nom := range noms {
			if _, ok := etiquettes[nom]; !ok {
				*ecarts = append(*ecarts, fmt.Sprintf("%s/issue.md : étiquette « %s » absente de issues/labels.yaml", lieu, nom))
			}
		}
		if containsStr(noms, "to do") {
			*ecarts = append(*ecarts, fmt.Sprintf("%s/issue.md : « to do » n'est jamais écrite (calculée à l'export)", lieu))
		}
		for _, rt := range reglesTemps {
			if containsStr(noms, rt.nom) && temps != rt.permis {
				*ecarts = append(*ecarts, fmt.Sprintf("%s/issue.md : « %s » seulement dans %s/", lieu, rt.nom, rt.permis))
			}
		}
		if temps == "past" && !containsStr(noms, "wontfix") && !containsStr(noms, "duplicate") && motifCaseNonCochee.MatchString(HorsCode(corps, true)) {
			*ecarts = append(*ecarts, fmt.Sprintf("%s/issue.md : issue faite avec une case non cochée dans « Attendu »", lieu))
		}
		for _, e := range EcartsDeRedaction(texte) {
			*ecarts = append(*ecarts, fmt.Sprintf("%s/issue.md : %s (PROJECT_RULES.md §4.6)", lieu, e))
		}
		decalage := strings.Count(texte, "\n") - strings.Count(corps, "\n")
		controlerParagraphes(lieu+"/issue.md", corps, decalage, ecarts)

		// Contexte : « Reprise de … » au plus une fois, en tête ; puis les relations, une par ligne.
		var contexte []string
		for _, l := range section(corps, "Contexte") {
			if strings.TrimSpace(l) != "" {
				contexte = append(contexte, l)
			}
		}
		var lignesReprise []string
		for _, l := range strings.Split(corps, "\n") {
			if strings.HasPrefix(l, "Reprise de ") {
				lignesReprise = append(lignesReprise, l)
			}
		}
		if len(lignesReprise) > 1 {
			*ecarts = append(*ecarts, fmt.Sprintf("%s/issue.md : plusieurs lignes « Reprise de »", lieu))
		}
		if len(lignesReprise) > 0 && (len(contexte) == 0 || contexte[0] != lignesReprise[0]) {
			*ecarts = append(*ecarts, fmt.Sprintf("%s/issue.md : la ligne « Reprise de » est la première de « Contexte »", lieu))
		}
		if len(lignesReprise) > 0 {
			for _, ref := range motifRefDansReprise.FindAllString(lignesReprise[0], -1) {
				reprises[ref] = append(reprises[ref], lieu+"/issue.md")
			}
		}
		tete := contexte
		if len(contexte) > 0 && strings.HasPrefix(contexte[0], "Reprise de ") {
			tete = contexte[1:]
		}
		enTeteRelations := true
		doublon := false
		for _, ligne := range tete {
			rel := motifRelation.FindStringSubmatch(ligne)
			if rel == nil {
				enTeteRelations = false
				continue
			}
			mot := rel[1]
			m := motifRelationComplete.FindStringSubmatch(ligne)
			if m == nil {
				*ecarts = append(*ecarts, fmt.Sprintf("%s/issue.md : relation mal formée : « %s » (forme : « %s : MCA-n. »)", lieu, ligne, mot))
			} else {
				refNum, _ := strconv.Atoi(m[2])
				if _, ok := issues[refNum]; !ok {
					*ecarts = append(*ecarts, fmt.Sprintf("%s/issue.md : « %s » cite une issue qui n'existe pas", lieu, ligne))
				}
			}
			if !enTeteRelations {
				*ecarts = append(*ecarts, fmt.Sprintf("%s/issue.md : les relations sont en tête de « Contexte »", lieu))
			}
			if mot == "Doublon de" {
				doublon = true
			}
		}
		if containsStr(noms, "duplicate") && !doublon {
			*ecarts = append(*ecarts, fmt.Sprintf("%s/issue.md : doublon sans la ligne « Doublon de : MCA-n. »", lieu))
		}
		if doublon && !containsStr(noms, "duplicate") {
			*ecarts = append(*ecarts, fmt.Sprintf("%s/issue.md : « Doublon de » seulement avec l'étiquette duplicate", lieu))
		}
		if issue.fichiers["comments.md"] {
			ct, _ := lireTexte(racine, lieu+"/comments.md")
			controlerFil(lieu+"/comments.md", ct, ecarts)
		}
	}
	return reprises
}

func estVivant(chemin string) bool {
	if strings.HasPrefix(chemin, "legacy/") || nonVivants[chemin] {
		return false
	}
	if strings.HasPrefix(chemin, "issues/") {
		return strings.HasSuffix(chemin, "/issue.md") || strings.HasSuffix(chemin, "/comments.md")
	}
	return true
}

func controlerContenuVivant(racine string, chemins []string, reprises map[string][]string, exc Exceptions, ecarts *[]string, utilisees map[excCle]bool) {
	refs := make([]string, 0, len(reprises))
	for ref := range reprises {
		refs = append(refs, ref)
	}
	sort.Strings(refs)
	for _, ref := range refs {
		lieux := reprises[ref]
		if len(lieux) > 1 {
			*ecarts = append(*ecarts, fmt.Sprintf("%s : reprise par plusieurs issues (%s) ; un même travail donne une seule issue", ref, strings.Join(lieux, ", ")))
		}
	}
	for _, chemin := range chemins {
		if !estVivant(chemin) {
			continue
		}
		texte, ok := lireTexte(racine, chemin)
		if !ok {
			continue
		}
		lignes := strings.Split(texte, "\n")
		for idx, ligne := range lignes {
			for _, m := range motifZeroDeTete.FindAllStringSubmatch(ligne, -1) {
				numero := m[1]
				n, _ := strconv.Atoi(numero)
				*ecarts = append(*ecarts, fmt.Sprintf("%s:%d : MCA-%s : sans zéro de tête, MCA-%d (PROJECT_RULES.md §4.2)", chemin, idx+1, numero, n))
			}
		}
		if strings.HasSuffix(chemin, ".md") && !strings.HasPrefix(chemin, "issues/") {
			for idx, ligne := range strings.Split(HorsCode(texte, false), "\n") {
				if motifCheminIssue.MatchString(ligne) {
					*ecarts = append(*ecarts, fmt.Sprintf("%s:%d : chemin d'une issue précise issues/<temps>/NNNN (il change quand l'issue avance : citer MCA-n ; PROJECT_RULES.md §4.6)", chemin, idx+1))
				}
			}
		}
		type trouvaille struct {
			ligne int
			ref   string
		}
		var trouvees []trouvaille
		for idx, l := range lignes {
			if strings.HasSuffix(chemin, "/issue.md") && strings.HasPrefix(l, "Reprise de ") {
				continue
			}
			if ref := motifAncienneRef.FindString(l); ref != "" {
				trouvees = append(trouvees, trouvaille{idx + 1, ref})
			}
		}
		if len(trouvees) == 0 {
			continue
		}
		if cle, ok := matchException(chemin, exc.AnciennesReferences); ok {
			utilisees[excCle{"anciennes_references", cle}] = true
			continue
		}
		limit := len(trouvees)
		if limit > 5 {
			limit = 5
		}
		for _, t := range trouvees[:limit] {
			*ecarts = append(*ecarts, fmt.Sprintf("%s:%d : ancienne référence %s (citer MCA-n ; PROJECT_RULES.md §10)", chemin, t.ligne, t.ref))
		}
		if len(trouvees) > 5 {
			*ecarts = append(*ecarts, fmt.Sprintf("%s : … et %d autres lignes avec une ancienne référence", chemin, len(trouvees)-5))
		}
	}
}

func controlerExtensionsInterdites(chemins []string, ecarts *[]string) {
	for _, chemin := range chemins {
		ext := strings.ToLower(filepath.Ext(chemin))
		if extensionsInterdites[ext] {
			*ecarts = append(*ecarts, fmt.Sprintf("%s : extension interdite %s (dépôt MCA 100 %% Go, zéro script suivi .py/.sh/.rb)", chemin, ext))
		}
	}
}

func trouverAncienNomProjet(texte string) string {
	for _, mot := range strings.FieldsFunc(texte, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r)
	}) {
		// Une casse irrégulière peut couper le nom à une frontière CamelCase.
		if strings.EqualFold(mot, ancienNomCourt) {
			return mot
		}
		if ref := motifAncienNomLong.FindString(mot); ref != "" {
			return ref
		}
		runes := []rune(mot)
		debut := 0
		for i := 1; i < len(runes); i++ {
			precedent, courant := runes[i-1], runes[i]
			changementChiffre := unicode.IsDigit(precedent) != unicode.IsDigit(courant)
			debutMajuscule := unicode.IsUpper(courant) && (unicode.IsLower(precedent) || unicode.IsMark(precedent))
			finSigle := unicode.IsUpper(precedent) && unicode.IsUpper(courant) &&
				i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if changementChiffre || debutMajuscule || finSigle {
				atome := string(runes[debut:i])
				if strings.EqualFold(atome, ancienNomCourt) {
					return atome
				}
				debut = i
			}
		}
		if atome := string(runes[debut:]); strings.EqualFold(atome, ancienNomCourt) {
			return atome
		}
	}
	return ""
}

func controlerAncienNomProjet(racine string, chemins []string, ecarts *[]string) {
	for _, chemin := range chemins {
		if ref := trouverAncienNomProjet(chemin); ref != "" {
			*ecarts = append(*ecarts, fmt.Sprintf("%s : mention résiduelle %s interdite dans le chemin (nom du projet : MCA)", chemin, ref))
		}
		texte, ok := lireTexte(racine, chemin)
		if !ok {
			continue
		}
		type trouvaille struct {
			ligne int
			ref   string
		}
		var trouvees []trouvaille
		for idx, ligne := range strings.Split(texte, "\n") {
			if ref := trouverAncienNomProjet(ligne); ref != "" {
				trouvees = append(trouvees, trouvaille{idx + 1, ref})
			}
		}
		if len(trouvees) == 0 {
			continue
		}
		limit := len(trouvees)
		if limit > 5 {
			limit = 5
		}
		for _, t := range trouvees[:limit] {
			*ecarts = append(*ecarts, fmt.Sprintf("%s:%d : mention résiduelle %s interdite (nom du projet : MCA)", chemin, t.ligne, t.ref))
		}
		if len(trouvees) > 5 {
			*ecarts = append(*ecarts, fmt.Sprintf("%s : … et %d autres lignes avec une mention résiduelle de l'ancien nom", chemin, len(trouvees)-5))
		}
	}
}

func controlerAncienNomAuteur(racine string, chemins []string, ecarts *[]string) {
	for _, chemin := range chemins {
		cheminAffiche := motifAncienNomAuteur.ReplaceAllString(chemin, "[masqué]")
		if cheminAffiche != chemin {
			*ecarts = append(*ecarts, fmt.Sprintf("%s : ancien nom de l'auteur interdit dans le chemin (auteur : Brainztorm)", cheminAffiche))
		}
		texte, ok := lireTexte(racine, chemin)
		if !ok {
			continue
		}
		const limite = 5
		trouvees := 0
		for idx, ligne := range strings.Split(texte, "\n") {
			if motifAncienNomAuteur.MatchString(ligne) {
				trouvees++
				if trouvees <= limite {
					*ecarts = append(*ecarts, fmt.Sprintf("%s:%d : ancien nom de l'auteur interdit (auteur : Brainztorm)", cheminAffiche, idx+1))
				}
			}
		}
		if trouvees > limite {
			*ecarts = append(*ecarts, fmt.Sprintf("%s : … et %d autres lignes avec l'ancien nom de l'auteur", cheminAffiche, trouvees-limite))
		}
	}
}

func controlerSecrets(racine string, chemins []string, ecarts *[]string) {
	for _, chemin := range chemins {
		if !strings.HasPrefix(chemin, "issues/") && !strings.HasPrefix(chemin, "docs/") {
			continue
		}
		texte, _ := lireTexte(racine, chemin)
		for idx, ligne := range strings.Split(texte, "\n") {
			for _, rule := range motifsSecrets {
				if regexp2Match(rule.re, ligne) {
					*ecarts = append(*ecarts, fmt.Sprintf("%s:%d : motif de secret (%s) ; jamais de secret dans issues/ ni docs/", chemin, idx+1, rule.nature))
				}
			}
		}
	}
}

func controlerAgentsMD(racine string, exc Exceptions, ecarts *[]string, utilisees map[excCle]bool) {
	contenu, err := os.ReadFile(filepath.Join(racine, "AGENTS.md"))
	if err != nil {
		return
	}
	lignes := bytes.Count(contenu, []byte{'\n'})
	if len(contenu) > 0 && contenu[len(contenu)-1] != '\n' {
		lignes++
	}
	if lignes < LimiteAgentsLignes && len(contenu) < LimiteAgentsOctets {
		return
	}
	if exc.AgentsMD != "" {
		utilisees[excCle{"agents_md", "AGENTS.md"}] = true
		return
	}
	*ecarts = append(*ecarts, fmt.Sprintf(
		"AGENTS.md : %d lignes et %d octets ; moins de %d lignes et de %d octets attendus (PROJECT_RULES.md §8)",
		lignes, len(contenu), LimiteAgentsLignes, LimiteAgentsOctets,
	))
}

// Verifier contrôle les règles du projet dans `racine` avec DefaultExceptions.
func Verifier(racine string) ([]string, error) {
	return VerifierAvecExceptions(racine, DefaultExceptions)
}

// VerifierAvecExceptions contrôle les règles du projet dans `racine` avec des exceptions explicites.
func VerifierAvecExceptions(racine string, exc Exceptions) ([]string, error) {
	abs, err := filepath.Abs(racine)
	if err != nil {
		return nil, err
	}
	chemins, err := FichiersVisibles(abs)
	if err != nil {
		return nil, err
	}
	var ecarts []string
	utilisees := map[excCle]bool{}
	controlerRacine(chemins, exc, &ecarts, utilisees)
	controlerExtensionsInterdites(chemins, &ecarts)
	controlerNoms(chemins, exc, &ecarts, utilisees)
	reprises := controlerIssues(abs, chemins, &ecarts)
	controlerContenuVivant(abs, chemins, reprises, exc, &ecarts, utilisees)
	controlerAncienNomProjet(abs, chemins, &ecarts)
	controlerAncienNomAuteur(abs, chemins, &ecarts)
	controlerSecrets(abs, chemins, &ecarts)
	controlerAgentsMD(abs, exc, &ecarts, utilisees)

	familles := []struct {
		nom   string
		table map[string]string
	}{
		{"racine", exc.Racine},
		{"noms", exc.Noms},
		{"anciennes_references", exc.AnciennesReferences},
	}
	for _, f := range familles {
		keys := make([]string, 0, len(f.table))
		for k := range f.table {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, cle := range keys {
			if !utilisees[excCle{f.nom, cle}] {
				ecarts = append(ecarts, fmt.Sprintf("exception devenue inutile (%s) : %s (%s) : la retirer de EXCEPTIONS", f.nom, cle, f.table[cle]))
			}
		}
	}
	if exc.AgentsMD != "" && !utilisees[excCle{"agents_md", "AGENTS.md"}] {
		ecarts = append(ecarts, fmt.Sprintf("exception devenue inutile (agents_md) : %s : la retirer de EXCEPTIONS", exc.AgentsMD))
	}
	// Les autres contrôles peuvent eux aussi citer un chemin ou un extrait.
	for i, ecart := range ecarts {
		ecarts[i] = motifAncienNomAuteur.ReplaceAllString(ecart, "[masqué]")
	}
	return ecarts, nil
}

const usage = `usage: check-project-rules [-h] [--root ROOT]

Contrôle des règles du projet MCA (PROJECT_RULES.md §9)

options:
  -h, --help   show this help message and exit
  --root ROOT  racine du dépôt (défaut : celle du dépôt git qui contient ce fichier)
`

// Main exécute la ligne de commande de check-project-rules et rend le code de sortie (0 conforme, 1 écart(s), 2 erreur/hors git).
func Main(args []string, out, errw io.Writer) int {
	var racine string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-h" || a == "--help":
			_, _ = fmt.Fprint(out, usage)
			return 0
		case a == "--root":
			if i+1 >= len(args) {
				_, _ = fmt.Fprintln(errw, "usage: check-project-rules [-h] [--root ROOT]")
				_, _ = fmt.Fprintln(errw, "check-project-rules: error: argument --root: expected one argument")
				return 2
			}
			i++
			racine = args[i]
		case strings.HasPrefix(a, "--root="):
			racine = strings.TrimPrefix(a, "--root=")
		default:
			_, _ = fmt.Fprintln(errw, "usage: check-project-rules [-h] [--root ROOT]")
			_, _ = fmt.Fprintf(errw, "check-project-rules: error: unrecognized arguments: %s\n", a)
			return 2
		}
	}
	if racine == "" {
		racine = defaultRootFunc()
	}
	if racine == "" {
		wd, _ := os.Getwd()
		_, _ = fmt.Fprintf(errw, "RÈGLES DU PROJET : %s n'est pas un dépôt git (le contrôle examine les fichiers que git voit)\n", wd)
		return 2
	}
	ecarts, err := Verifier(racine)
	if err != nil {
		var pErr *PasUnDepotGit
		if errors.As(err, &pErr) {
			_, _ = fmt.Fprintf(errw, "RÈGLES DU PROJET : %s n'est pas un dépôt git (le contrôle examine les fichiers que git voit)\n", pErr.Dir)
			return 2
		}
		_, _ = fmt.Fprintf(errw, "RÈGLES DU PROJET : %v\n", err)
		return 2
	}
	for _, e := range ecarts {
		_, _ = fmt.Fprintf(out, "  ÉCART  %s\n", e)
	}
	if len(ecarts) > 0 {
		_, _ = fmt.Fprintf(out, "RÈGLES DU PROJET : %d ÉCART(S)\n", len(ecarts))
		return 1
	}
	_, _ = fmt.Fprintf(out, "RÈGLES DU PROJET : CONFORMES (%d exception(s) de la reprise en cours)\n", NombreDExceptions(DefaultExceptions))
	return 0
}

// Run exécute la ligne de commande de check-project-rules (alias de Main).
func Run(args []string, stdout, stderr io.Writer) int {
	return Main(args, stdout, stderr)
}
