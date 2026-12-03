// Package check porte en Go le contrôle qualité natif 100 % Go de MCA
// et le contrôle de cohérence entre les sources Go du contrôleur et `docs/architecture/controller.md`.
package check

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const usageText = `Usage : mca-check [mode | options]

Modes :
  (défaut) / --all        Contrôle complet 100 % Go (go vet, go test -race, golangci-lint, check-project-rules, controller-doc)
  --only [names...]       Contrôle ciblé sur les unités nommées. Sans nom, la carte sélectionne les contrôles liés aux fichiers modifiés.
  --sequential            Exécute les contrôles un par un, sortie en direct
  --no-auto-container     Option conservée pour compatibilité CLI
  --root <path>           Racine du dépôt MCA (défaut : détection automatique)
  --processes <N>         Nombre de processus en parallèle

Sous-commandes (ou drapeaux équivalents) :
  controller-doc / --controller-doc    Confronte les routes et états Go du contrôleur à docs/architecture/controller.md
`

// Run est le point d'entrée CLI de `mca-check`.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "controller-doc", "--controller-doc":
			return runControllerDocCLI(args[1:], stdout, stderr)
		case "-h", "--help", "help":
			_, _ = fmt.Fprint(stdout, usageText)
			return 0
		}
	}
	return runCheckAllCLI(args, stdout, stderr)
}

// RepoRoot remonte depuis le répertoire courant (ou start) jusqu'au dossier contenant `code/go.mod`.
func RepoRoot(start string) (string, error) {
	if start == "" {
		wd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		start = wd
	}
	abs, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for d := abs; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "code", "go.mod")); err == nil {
			return d, nil
		}
		parent := filepath.Dir(d)
		if parent == d {
			break
		}
	}
	return "", fmt.Errorf("racine du projet introuvable depuis %s (code/go.mod absent)", abs)
}
