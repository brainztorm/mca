// Package project porte en Go la gestion des projets de recette de `mca-platform projects`
// (contrat C-090) : ajout/retrait de bloc `# --- recette:NOM ---` dans `config/projects.yaml`,
// confirmation `CONFIRM_MCA=1`, observation, périmètre du nettoyage et retrait ordonné.
package projects

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"
)

type projectsYAML struct {
	Projects []struct {
		Name string `yaml:"name"`
	} `yaml:"projects"`
}

// RecetteProjects liste les noms triés des projets de recette disponibles (dossier contenant contract.yaml).
func RecetteProjects(recetteDir string) ([]string, error) {
	entries, err := os.ReadDir(recetteDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		info, err := os.Stat(filepath.Join(recetteDir, entry.Name(), "contract.yaml"))
		if err == nil && !info.IsDir() {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

// RecetteKnown indique si name correspond exactement à un projet de recette disponible.
func RecetteKnown(recetteDir, name string) bool {
	if name == "" {
		return false
	}
	list, err := RecetteProjects(recetteDir)
	if err != nil {
		return false
	}
	for _, item := range list {
		if item == name {
			return true
		}
	}
	return false
}

func readLines(path string) ([]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, nil
	}
	text := string(raw)
	text = strings.TrimSuffix(text, "\n")
	return strings.Split(text, "\n"), nil
}

func writeLines(path string, lines []string) error {
	var buf bytes.Buffer
	for _, l := range lines {
		buf.WriteString(l)
		buf.WriteByte('\n')
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// ContractHas vérifie la présence exacte du marqueur `# --- recette:<name> ---` dans projectsFile.
func ContractHas(name, projectsFile string) (bool, error) {
	lines, err := readLines(projectsFile)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	marker := fmt.Sprintf("# --- recette:%s ---", name)
	for _, l := range lines {
		if l == marker {
			return true, nil
		}
	}
	return false, nil
}

// ProjectNames lit et valide le fichier YAML des projets puis retourne la liste ordonnée des noms déclarés.
func ProjectNames(projectsFile string) ([]string, error) {
	raw, err := os.ReadFile(projectsFile)
	if err != nil {
		return nil, err
	}
	var doc projectsYAML
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	names := make([]string, 0, len(doc.Projects))
	for _, p := range doc.Projects {
		names = append(names, p.Name)
	}
	return names, nil
}

// ContractDeclared indique si name est déclaré dans la liste `projects:` de projectsFile.
func ContractDeclared(name, projectsFile string) (bool, error) {
	names, err := ProjectNames(projectsFile)
	if err != nil {
		return false, err
	}
	for _, n := range names {
		if n == name {
			return true, nil
		}
	}
	return false, nil
}

// ContractInsert ajoute de manière idempotente le bloc `# --- recette:<name> ---` … `# --- fin recette:<name> ---`.
// Si le YAML résultant est illisible ou ne déclare pas name, le bloc est immédiatement retiré.
func ContractInsert(recetteDir, name, projectsFile string) error {
	has, err := ContractHas(name, projectsFile)
	if err != nil {
		return err
	}
	if has {
		return nil
	}
	contractPath := filepath.Join(recetteDir, name, "contract.yaml")
	rawContract, err := os.ReadFile(contractPath)
	if err != nil {
		return fmt.Errorf("contrat introuvable : %s", contractPath)
	}
	existing, err := os.ReadFile(projectsFile)
	if err != nil {
		return err
	}
	var block bytes.Buffer
	block.Write(existing)
	_, _ = fmt.Fprintf(&block, "\n# --- recette:%s ---\n", name)
	scanner := bufio.NewScanner(bytes.NewReader(rawContract))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "# Contrat MCA du projet") {
			continue
		}
		block.WriteString(line)
		block.WriteByte('\n')
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(&block, "# --- fin recette:%s ---\n", name)
	if err := os.WriteFile(projectsFile, block.Bytes(), 0o644); err != nil {
		return err
	}
	declared, err := ContractDeclared(name, projectsFile)
	if err != nil || !declared {
		_ = ContractRemove(name, projectsFile)
		return fmt.Errorf("le contrat de %s rend %s illisible : bloc retiré", name, projectsFile)
	}
	return nil
}

// ContractRemove retire de manière idempotente le bloc `# --- recette:<name> ---` … `# --- fin recette:<name> ---`
// ainsi que la ligne vide qui le précède immédiatement.
func ContractRemove(name, projectsFile string) error {
	has, err := ContractHas(name, projectsFile)
	if err != nil {
		return err
	}
	if !has {
		return nil
	}
	lines, err := readLines(projectsFile)
	if err != nil {
		return err
	}
	startMarker := fmt.Sprintf("# --- recette:%s ---", name)
	endMarker := fmt.Sprintf("# --- fin recette:%s ---", name)
	start, end := -1, -1
	for i, l := range lines {
		if l == startMarker {
			start = i
		}
		if l == endMarker {
			end = i
		}
	}
	if start >= 0 && end >= start {
		if start > 0 && lines[start-1] == "" {
			start--
		}
		out := make([]string, 0, len(lines)-(end-start+1))
		out = append(out, lines[:start]...)
		out = append(out, lines[end+1:]...)
		return writeLines(projectsFile, out)
	}
	return nil
}

func leadingSpaces(s string) int {
	n := 0
	for n < len(s) && s[n] == ' ' {
		n++
	}
	return n
}

func isBlankSpaces(s string) bool {
	return leadingSpaces(s) == len(s)
}

// ContractEntryRemove retire l'entrée `- name: <name>` de la liste `projects:` en préservant
// le reste du fichier et ses commentaires à l'octet près.
func ContractEntryRemove(name, projectsFile string) error {
	lines, err := readLines(projectsFile)
	if err != nil {
		return err
	}
	pat := regexp.MustCompile(`^[ ]*- name:[ ]*"?` + regexp.QuoteMeta(name) + `"?[ ]*(#.*)?$`)
	start := -1
	ind := 0
	for i, l := range lines {
		if pat.MatchString(l) {
			start = i
			ind = leadingSpaces(l)
			break
		}
	}
	if start < 0 {
		return nil
	}
	end := start
	for j := start + 1; j < len(lines); j++ {
		if isBlankSpaces(lines[j]) {
			continue
		}
		if leadingSpaces(lines[j]) <= ind {
			break
		}
		end = j
	}
	if start > 0 && lines[start-1] == "" {
		start--
	}
	out := make([]string, 0, len(lines)-(end-start+1))
	out = append(out, lines[:start]...)
	out = append(out, lines[end+1:]...)
	return writeLines(projectsFile, out)
}

// ContractWithdrawDeclaration retire la déclaration d'un projet (bloc recette ou entrée déclarée)
// après sauvegarde dans un dossier jetable, et restaure l'original si le retrait échoue.
// Retourne removed=false si le projet n'était ni marqué ni déclaré.
func ContractWithdrawDeclaration(name, projectsFile string, stdout io.Writer) (removed bool, backupPath string, err error) {
	hasBlock, err := ContractHas(name, projectsFile)
	if err != nil {
		return false, "", err
	}
	declared, _ := ContractDeclared(name, projectsFile)
	if !hasBlock && !declared {
		return false, "", nil
	}
	origBytes, err := os.ReadFile(projectsFile)
	if err != nil {
		return false, "", err
	}
	backupDir, err := os.MkdirTemp("", "mca-projets.")
	if err != nil {
		return false, "", err
	}
	backupPath = filepath.Join(backupDir, "projects.yaml")
	if err := os.WriteFile(backupPath, origBytes, 0o644); err != nil {
		return false, "", err
	}
	if stdout != nil {
		_, _ = fmt.Fprintf(stdout, "  ok  copie du fichier d'origine : %s\n", backupPath)
	}
	beforeNames, err := ProjectNames(projectsFile)
	if err != nil {
		return false, backupPath, err
	}
	beforeCount := len(beforeNames)
	if hasBlock {
		err = ContractRemove(name, projectsFile)
	} else {
		err = ContractEntryRemove(name, projectsFile)
	}
	if err != nil {
		_ = os.WriteFile(projectsFile, origBytes, 0o644)
		return false, backupPath, err
	}
	afterNames, parseErr := ProjectNames(projectsFile)
	afterState := "illisible"
	validAfter := false
	if parseErr == nil {
		stillPresent := false
		for _, n := range afterNames {
			if n == name {
				stillPresent = true
				break
			}
		}
		if stillPresent {
			afterState = "présent"
		} else {
			afterState = fmt.Sprintf("%d", len(afterNames))
			validAfter = len(afterNames) == beforeCount-1
		}
	}
	if !validAfter {
		_ = os.WriteFile(projectsFile, origBytes, 0o644)
		return false, backupPath, fmt.Errorf(
			"la déclaration de %s n'a pas pu être retirée proprement de %s (projets : %d avant, %s après) : fichier d'origine rétabli, copie dans %s",
			name, projectsFile, beforeCount, afterState, backupDir,
		)
	}
	return true, backupPath, nil
}

// RenderGitOpsBase dérive bases/<name> et production/<name> depuis ceux de demo-app.
func RenderGitOpsBase(root, name, dest string) error {
	src := filepath.Join(root, "code", "gitops", "apps-gitops")
	for _, sub := range []string{"bases", "production"} {
		srcDir := filepath.Join(src, sub, "demo-app")
		dstDir := filepath.Join(dest, sub, name)
		if err := os.MkdirAll(dstDir, 0o755); err != nil {
			return err
		}
		matches, err := filepath.Glob(filepath.Join(srcDir, "*.yaml"))
		if err != nil {
			return err
		}
		if len(matches) == 0 {
			return fmt.Errorf("modèle GitOps introuvable dans %s", srcDir)
		}
		for _, f := range matches {
			raw, err := os.ReadFile(f)
			if err != nil {
				return err
			}
			replaced := strings.ReplaceAll(string(raw), "demo-app", name)
			if err := os.WriteFile(filepath.Join(dstDir, filepath.Base(f)), []byte(replaced), 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

// IsTerminal indique si r est un descripteur de fichier rattaché à un terminal interactif.
func IsTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	fi, err := f.Stat()
	return err == nil && (fi.Mode()&os.ModeCharDevice) != 0
}

// ConfirmRecette exige CONFIRM_MCA=1 hors terminal ou la saisie exacte de word sur un terminal,
// avant tout appel au cluster ou aux API (MCA-182).
func ConfirmRecette(word string, reasons []string, stdin io.Reader, stderr io.Writer, isTTY func(io.Reader) bool) error {
	if os.Getenv("CONFIRM_MCA") == "1" {
		return nil
	}
	if isTTY == nil {
		isTTY = IsTerminal
	}
	_, _ = fmt.Fprintln(stderr, "⚠  Ce qui va être effacé :")
	for _, line := range reasons {
		_, _ = fmt.Fprintf(stderr, "   - %s\n", line)
	}
	_, _ = fmt.Fprintln(stderr, "   L'installation, les images et la production de demo-app ne sont pas touchées.")
	if !isTTY(stdin) {
		_, _ = fmt.Fprintln(stderr, "Refusé : pas de terminal pour confirmer. Relancez avec CONFIRM_MCA=1. Rien n'a été fait.")
		return errors.New("refusé : pas de terminal pour confirmer (relancez avec CONFIRM_MCA=1)")
	}
	_, _ = fmt.Fprintf(stderr, "   Pour confirmer, tapez %s : ", word)
	var answer string
	if stdin != nil {
		reader := bufio.NewReader(stdin)
		line, _ := reader.ReadString('\n')
		answer = strings.TrimRight(line, "\r\n")
	}
	if answer != word {
		msg := fmt.Sprintf("Refusé : confirmation « %s » différente de « %s ». Rien n'a été fait.", answer, word)
		_, _ = fmt.Fprintln(stderr, msg)
		return errors.New(msg)
	}
	return nil
}

// ClosedRepos retourne la liste fermée des dépôts autorisés pour le nettoyage de recette.
// ci-admin/mca n'en fait jamais partie.
func ClosedRepos(recetteDir, platformValuesRepo string) ([]string, error) {
	if platformValuesRepo == "" {
		platformValuesRepo = "platform-values"
	}
	repos := []string{"demo-app", "infra-gitops", "apps-gitops", platformValuesRepo}
	projects, err := RecetteProjects(recetteDir)
	if err != nil {
		return nil, err
	}
	repos = append(repos, projects...)
	return repos, nil
}

// AuthorizeRepo refuse ci-admin/mca ainsi que tout dépôt absent de la liste fermée.
func AuthorizeRepo(recetteDir, platformValuesRepo, name string) error {
	if name == "mca" {
		return errors.New("ci-admin/mca est le dépôt de travail de l'utilisateur : il n'est jamais supprimé, recréé ni vérifié")
	}
	closed, err := ClosedRepos(recetteDir, platformValuesRepo)
	if err != nil {
		return err
	}
	for _, item := range closed {
		if item == name {
			return nil
		}
	}
	return fmt.Errorf("%s n'est pas dans la liste fermée des dépôts de la remise à zéro (%s)", name, strings.Join(closed, " "))
}

// SonarProjectKeysForProject filtre strictement les clés SonarQube `NOM` et `NOM-prN`.
func SonarProjectKeysForProject(allKeys []string, name string) []string {
	pat := regexp.MustCompile(`^` + regexp.QuoteMeta(name) + `(-pr[0-9]+)?$`)
	var matched []string
	for _, key := range allKeys {
		if pat.MatchString(key) {
			matched = append(matched, key)
		}
	}
	return matched
}

// ProtectedSonarRegex retourne l'expression régulière des clés SonarQube à ne jamais supprimer
// (famille mca + projets réels déclarés dans projects.yaml hors demo-app et hors projets de recette).
func ProtectedSonarRegex(recetteDir, projectsFile string) (*regexp.Regexp, error) {
	protected := []string{"mca", "ci-admin_mca"}
	names, err := ProjectNames(projectsFile)
	if err != nil {
		return nil, err
	}
	for _, n := range names {
		if n == "demo-app" || RecetteKnown(recetteDir, n) {
			continue
		}
		protected = append(protected, regexp.QuoteMeta(n))
	}
	return regexp.Compile(`^(` + strings.Join(protected, "|") + `)(-pr[0-9]+)?$`)
}
