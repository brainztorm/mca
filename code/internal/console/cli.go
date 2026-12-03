package console

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/term"
)

const AideCLI = `Usage :
  mca-console [--root DIR]            Ouvre l'écran interactif de la console
  mca-console --verify [--root DIR]   Contrôle l'environnement de la console (GO/NO-GO)
  mca-console --help                  Affiche cette aide

Variables :
  MCA_CONSOLE_ROOT      remplace la racine du projet (tests seulement)
  MCA_CONSOLE_SESSIONS  dossier d'enregistrement des journaux et présence (défaut /tmp/mca-console/)
  NO_COLOR              supprime les couleurs
`

func estTerminalWriter(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	return term.IsTerminal(int(f.Fd()))
}

// OuvrirAvecOpen ouvre une URL http(s) via `open` ou `xdg-open`.
func OuvrirAvecOpen(url string) error {
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return fmt.Errorf("adresse non ouverte (http ou https attendu) : %s", url)
	}
	prog, err := exec.LookPath("open")
	if err != nil {
		prog, err = exec.LookPath("xdg-open")
	}
	if err != nil {
		return fmt.Errorf("ni « open » ni « xdg-open » n'est disponible")
	}
	cmd := exec.Command(prog, url)
	cmd.Stdin = nil
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	return cmd.Run()
}

// PoserPresence écrit `<base>/presence/<pid>` tant que la console est ouverte.
func PoserPresence(baseSessions string) string {
	base := os.Getenv("MCA_CONSOLE_SESSIONS")
	if base == "" {
		base = baseSessions
	}
	chemin := filepath.Join(base, "presence", strconv.Itoa(os.Getpid()))
	if err := os.MkdirAll(filepath.Dir(chemin), 0o755); err != nil {
		return ""
	}
	if err := os.WriteFile(chemin, []byte(fmt.Sprintf("%d\n", time.Now().Unix())), 0o644); err != nil {
		return ""
	}
	return chemin
}

// RetirerPresence supprime le fichier de présence.
func RetirerPresence(chemin string) {
	if chemin != "" {
		_ = os.Remove(chemin)
	}
}

// VerifierConsole contrôle la disponibilité de l'exécutable Go, du catalogue et du manuel.
func VerifierConsole(racine string, sortie io.Writer) int {
	rc := 0
	ok := func(msg string) { _, _ = fmt.Fprintf(sortie, "  ✔ %s\n", msg) }
	ko := func(msg string) { _, _ = fmt.Fprintf(sortie, "  ✖ %s\n", msg); rc = 1 }

	_, _ = fmt.Fprintln(sortie, "Contrôle de l'environnement de la console")
	if exe, err := os.Executable(); err == nil && exe != "" {
		ok(fmt.Sprintf("mca-console présent : %s", exe))
	} else {
		ko("mca-console introuvable")
	}
	catPath := CheminCatalogueDefaut(racine)
	cat, err := ChargerCatalogue(catPath)
	if err != nil {
		ko(fmt.Sprintf("catalogue illisible (%s) : %s", catPath, err.Error()))
	} else {
		ok(fmt.Sprintf("commands.toml présent (%d commandes)", len(cat)))
	}
	manPath := CheminManuelDefaut(racine)
	if txt, merr := LireManuel(manPath); merr != nil {
		ko(fmt.Sprintf("manuel illisible (%s) : %s", manPath, merr.Error()))
	} else {
		ok(fmt.Sprintf("all-commands.md présent (%d entrées d'index)", len(LireIndex(txt))))
	}
	_, _ = fmt.Fprintln(sortie)
	if rc == 0 {
		_, _ = fmt.Fprintln(sortie, "GO : la console peut être lancée.")
	} else {
		_, _ = fmt.Fprintln(sortie, "NO-GO : voir les ✖ ci-dessus.")
	}
	return rc
}

// Main est le point d'entrée CLI de `mca-console`.
func Main(args []string, entree io.Reader, sortie, errOut io.Writer) int {
	_ = entree
	racine := ""
	verify := false

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			_, _ = fmt.Fprint(sortie, AideCLI)
			return 0
		case arg == "--verify":
			verify = true
		case arg == "--root":
			if i+1 >= len(args) || strings.TrimSpace(args[i+1]) == "" {
				_, _ = fmt.Fprintln(errOut, "Option --root : chemin manquant.")
				_, _ = fmt.Fprintln(errOut)
				_, _ = fmt.Fprint(errOut, AideCLI)
				return 2
			}
			i++
			racine = args[i]
		case strings.HasPrefix(arg, "--root="):
			val := strings.TrimSpace(strings.TrimPrefix(arg, "--root="))
			if val == "" {
				_, _ = fmt.Fprintln(errOut, "Option --root : chemin manquant.")
				_, _ = fmt.Fprintln(errOut)
				_, _ = fmt.Fprint(errOut, AideCLI)
				return 2
			}
			racine = val
		case strings.HasPrefix(arg, "-"):
			_, _ = fmt.Fprintf(errOut, "Option inconnue : %s\n\n", arg)
			_, _ = fmt.Fprint(errOut, AideCLI)
			return 2
		default:
			_, _ = fmt.Fprintf(errOut, "Argument inconnu : %s\n\n", arg)
			_, _ = fmt.Fprint(errOut, AideCLI)
			return 2
		}
	}

	if racine == "" {
		racine = RacineParDefaut()
	}
	if verify {
		return VerifierConsole(racine, sortie)
	}
	return RunTUI(racine, sortie, errOut)
}
