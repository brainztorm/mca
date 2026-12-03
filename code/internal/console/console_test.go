package console

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	cur := wd
	for {
		if _, err := os.Stat(filepath.Join(cur, "code", "internal", "console", "commands.toml")); err == nil {
			return cur
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			t.Fatalf("could not find repo root from %s", wd)
		}
		cur = parent
	}
}

func makeFakeExecutable(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if body == "" {
		body = "#!/bin/sh\necho \"FAKE_GO:$(basename \"$0\") $*\"\n"
	}
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

func installFakeGoBinaries(t *testing.T, root string) string {
	t.Helper()
	binDir := filepath.Join(root, ".local", "bin", "mca", runtime.GOOS+"-"+runtime.GOARCH)
	for name := range binairesGoMCA {
		makeFakeExecutable(t, filepath.Join(binDir, name), "")
	}
	return binDir
}

func buildSyntheticMCAManual(cmds []Commande) string {
	var b strings.Builder
	b.WriteString("# ALL_COMMANDS — MCA\n\n## Index\n\n| Commande | Risque | Rôle | § |\n|---|---|---|---|\n")
	pastille := map[string]string{"vert": "🟢", "orange": "🟠", "rouge": "🔴"}
	byIndex := make(map[string]map[string]bool)
	var indexOrder []string
	indexAncre := make(map[string]string)
	for _, c := range cmds {
		if _, ok := byIndex[c.Index]; !ok {
			byIndex[c.Index] = make(map[string]bool)
			indexOrder = append(indexOrder, c.Index)
			indexAncre[c.Index] = c.Ancre
		}
		byIndex[c.Index][c.Risque] = true
	}
	for _, idx := range indexOrder {
		var ps []string
		for _, r := range RisquesCatalogue {
			if byIndex[idx][r] {
				ps = append(ps, pastille[r])
			}
		}
		fmt.Fprintf(&b, "| `%s` | %s | Rôle de %s | %s |\n", idx, strings.Join(ps, " / "), idx, indexAncre[idx])
	}
	b.WriteString("\n---\n\n")
	seenSec := make(map[string]bool)
	seenSub := make(map[string]bool)
	for _, c := range cmds {
		mainSec := strings.SplitN(c.Ancre, ".", 2)[0]
		if !seenSec[mainSec] {
			seenSec[mainSec] = true
			fmt.Fprintf(&b, "## %s. Famille %s\n\nTexte de la famille %s.\n\n", mainSec, mainSec, mainSec)
		}
		if strings.Contains(c.Ancre, ".") && !seenSub[c.Ancre] {
			seenSub[c.Ancre] = true
			fmt.Fprintf(&b, "### %s Détail %s\n\nDescription %s.\n\n", c.Ancre, c.Ancre, c.Ancre)
		}
	}
	return b.String()
}

func TestCatalogueMCA100PourcentGo(t *testing.T) {
	root := repoRoot(t)
	cat, err := ChargerCatalogue(CheminCatalogueDefaut(root))
	if err != nil {
		t.Fatalf("ChargerCatalogue failed: %v", err)
	}
	if len(cat) == 0 {
		t.Fatal("expected non-empty MCA commands catalogue")
	}

	present := make(map[string]bool, len(cat))
	for _, c := range cat {
		present[c.ID] = true
		if len(c.Commande) == 0 {
			t.Fatalf("command %s has empty argv", c.ID)
		}
		if !binairesGoMCA[c.Commande[0]] {
			t.Fatalf("command %s does not invoke an MCA Go binary: %v", c.ID, c.Commande)
		}
		for _, tok := range c.Commande {
			if strings.HasSuffix(tok, ".sh") || strings.HasSuffix(tok, ".py") {
				t.Fatalf("command %s contains forbidden script token %q", c.ID, tok)
			}
		}
		if contientConfirmationAuto(c.Commande) {
			t.Fatalf("command %s contains forbidden auto-confirm flag: %v", c.ID, c.Commande)
		}
	}

	for _, expected := range []string{
		"setup", "setup-check", "day0", "day0-verify", "day0-update-hosts",
		"plateforme-etat", "plateforme-diagnostic", "plateforme-pause",
		"plateforme-production", "plateforme-demarrer", "plateforme-arreter",
		"plateforme-arreter-remettre-a-zero", "projets-status",
		"projets-remove-declared", "projets-test-pr", "check-all",
		"check-project-rules", "build-verify", "llm-preflight",
		"forgejo-restore-moteur", "etat-format", "console", "console-verify",
		"remise-a-zero-plateforme",
	} {
		if !present[expected] {
			t.Fatalf("expected MCA command %q missing from commands.toml", expected)
		}
	}

	// Vérifier que toutes les ancres existent déjà dans le manuel réel et que FamillesNonVides fonctionne.
	manuelReel, err := LireManuel(CheminManuelDefaut(root))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cat {
		if !AncreExiste(manuelReel, c.Ancre) {
			t.Fatalf("anchor %q of command %s not found in docs/manuals/commands/all-commands.md", c.Ancre, c.ID)
		}
	}
	fams := FamillesNonVides(cat, manuelReel)
	if len(fams) == 0 {
		t.Fatal("expected non-empty families")
	}
	for _, f := range fams {
		if len(f.Commandes) == 0 {
			t.Fatalf("empty family %q should be hidden", f.Titre)
		}
	}

	// Vérifier l'alignement 1:1 de VerifierCatalogue sur le vrai manuel docs/manuals/commands/all-commands.md.
	if errs := VerifierCatalogue(cat, LireIndex(manuelReel), manuelReel); len(errs) > 0 {
		t.Fatalf("VerifierCatalogue returned errors on real all-commands.md: %v", errs)
	}

	// Vérifier VerifierCatalogue sur un manuel MCA synthétique.
	manuelSynth := buildSyntheticMCAManual(cat)
	if errs := VerifierCatalogue(cat, LireIndex(manuelSynth), manuelSynth); len(errs) > 0 {
		t.Fatalf("VerifierCatalogue returned errors on MCA manual fixture: %v", errs)
	}

	// Vérifier qu'IndexNonLancables ne contient ni .sh ni Python.
	for _, idx := range IndexNonLancables {
		if strings.Contains(idx, ".sh") || strings.Contains(idx, ".py") || strings.Contains(strings.ToLower(idx), "python") {
			t.Fatalf("IndexNonLancables contains forbidden legacy entry: %q", idx)
		}
	}
}

func TestConsoleCLIAnglaisEtAutonome(t *testing.T) {
	root := repoRoot(t)

	minimalRoot := t.TempDir()
	catDst := CheminCatalogueDefaut(minimalRoot)
	manDst := CheminManuelDefaut(minimalRoot)
	if err := os.MkdirAll(filepath.Dir(catDst), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(manDst), 0o755); err != nil {
		t.Fatal(err)
	}
	catBytes, err := os.ReadFile(CheminCatalogueDefaut(root))
	if err != nil {
		t.Fatal(err)
	}
	manBytes, err := os.ReadFile(CheminManuelDefaut(root))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(catDst, catBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manDst, manBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	// --help en anglais uniquement (--verify, --root, --help).
	var out, errOut bytes.Buffer
	rc := Main([]string{"--help"}, strings.NewReader(""), &out, &errOut)
	if rc != 0 || errOut.Len() != 0 {
		t.Fatalf("--help failed: rc=%d out=%q err=%q", rc, out.String(), errOut.String())
	}
	for _, want := range []string{"mca-console", "--verify", "--root", "--help"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("--help missing %q: %s", want, out.String())
		}
	}
	for _, forbidden := range []string{"--verifier", "--installer", "recette", "quick-start"} {
		if strings.Contains(out.String(), forbidden) {
			t.Fatalf("--help must not mention %q: %s", forbidden, out.String())
		}
	}

	// --verify --root <minimalRoot> -> 0
	out.Reset()
	errOut.Reset()
	rc = Main([]string{"--verify", "--root", minimalRoot}, strings.NewReader(""), &out, &errOut)
	if rc != 0 || !strings.Contains(out.String(), "commands.toml présent") || !strings.Contains(out.String(), "GO :") {
		t.Fatalf("--verify --root failed: rc=%d out=%q err=%q", rc, out.String(), errOut.String())
	}

	// --root=<minimalRoot> --verify -> 0
	out.Reset()
	errOut.Reset()
	rc = Main([]string{"--root=" + minimalRoot, "--verify"}, strings.NewReader(""), &out, &errOut)
	if rc != 0 || !strings.Contains(out.String(), "GO :") {
		t.Fatalf("--root= --verify failed: rc=%d out=%q err=%q", rc, out.String(), errOut.String())
	}

	// MCA_CONSOLE_ROOT + --verify -> 0
	t.Setenv("MCA_CONSOLE_ROOT", minimalRoot)
	out.Reset()
	errOut.Reset()
	rc = Main([]string{"--verify"}, strings.NewReader(""), &out, &errOut)
	if rc != 0 || !strings.Contains(out.String(), "GO :") {
		t.Fatalf("MCA_CONSOLE_ROOT --verify failed: rc=%d out=%q err=%q", rc, out.String(), errOut.String())
	}

	// Refus code 2 sur anciennes options françaises et options inconnues, stdout vide.
	for _, args := range [][]string{
		{"--verifier"},
		{"--installer"},
		{"ecran"},
		{"recette"},
		{"--root"},
		{"--root="},
		{"--inconnue"},
	} {
		out.Reset()
		errOut.Reset()
		rc = Main(args, strings.NewReader(""), &out, &errOut)
		if rc != 2 {
			t.Fatalf("args %v expected rc=2, got %d", args, rc)
		}
		if out.Len() != 0 {
			t.Fatalf("args %v expected empty stdout on refusal, got %q", args, out.String())
		}
		if !strings.Contains(errOut.String(), "Usage :") {
			t.Fatalf("args %v expected usage on stderr, got %q", args, errOut.String())
		}
	}
}

func TestConsoleTUIMonoPlateformeEtVerrouillageDesinstaller(t *testing.T) {
	root := repoRoot(t)
	sessDir := t.TempDir()

	// 1) État EN TEST : Désinstaller grisé et verrouillé, aucun geste Tests/LAN.
	mTest, err := NewConsoleModel(ConsoleOptions{
		Racine:       root,
		BaseSessions: sessDir,
		RelevePlateforme: func(bool) map[string]any {
			return map[string]any{
				"etat":          "test",
				"test_en_cours": true,
				"test_coupe":    float64(1700000000),
				"identite":      map[string]any{"plateforme": "mca-cluster"},
			}
		},
		ExecuterCommande: func(plan PlanLancement) (ResultatExecution, error) {
			return ResultatExecution{Code: 0, DernieresLignes: []string{"OK"}}, nil
		},
	})
	if err != nil {
		t.Fatalf("NewConsoleModel failed: %v", err)
	}
	if cmd := mTest.Init(); cmd != nil {
		mTest.Update(cmd())
	}
	for _, exclu := range []string{"tests", "quitter-le-test", "remettre-tests", "retirer-test-gitops", "choisir-master"} {
		if slices.Contains(mTest.gestesVisibles, exclu) {
			t.Fatalf("excluded gesture %q must not appear on Home: %v", exclu, mTest.gestesVisibles)
		}
	}
	viewHome := mTest.ViewString()
	if !strings.Contains(viewHome, "Console MCA") || !strings.Contains(viewHome, "EN TEST") {
		t.Fatalf("expected MCA EN TEST status on Home, got:\n%s", viewHome)
	}
	if !slices.Contains(mTest.gestesVisibles, "desinstaller") {
		t.Fatalf("expected desinstaller to remain visible (grayed out) during test: %v", mTest.gestesVisibles)
	}
	if mTest.GesteEstActif("desinstaller") {
		t.Fatal("desinstaller MUST be locked/inactive during an active test")
	}
	if !strings.Contains(viewHome, "[verrouillé]") {
		t.Fatalf("expected locked indicator on Home for desinstaller:\n%s", viewHome)
	}
	for i, g := range mTest.gestesVisibles {
		if g == "desinstaller" {
			mTest.accueilIdx = i
			break
		}
	}
	mTest.HandleKey("enter")
	if mTest.ActiveScreen() != ScreenAccueil || len(mTest.ExecutedPlans()) != 0 {
		t.Fatalf("desinstaller must stay blocked during test: screen=%s plans=%d", mTest.ActiveScreen(), len(mTest.ExecutedPlans()))
	}

	// 2) État PAUSE : confirmation oui/non, confirmation par mot, suspension terminal, tickets MCA-n.
	m, err := NewConsoleModel(ConsoleOptions{
		Racine:       root,
		BaseSessions: sessDir,
		RelevePlateforme: func(bool) map[string]any {
			return map[string]any{
				"etat":     "pause",
				"identite": map[string]any{"plateforme": "mca-cluster"},
			}
		},
		ExecuterCommande: func(plan PlanLancement) (ResultatExecution, error) {
			return ResultatExecution{Code: 0, DernieresLignes: []string{"OK"}}, nil
		},
		SuspendreCommande: func(plan PlanLancement) tea.Cmd {
			return func() tea.Msg {
				return CommandExecMsg{Plan: plan, Resultat: ResultatExecution{Code: 0}}
			}
		},
	})
	if err != nil {
		t.Fatalf("NewConsoleModel(pause) failed: %v", err)
	}
	if cmd := m.Init(); cmd != nil {
		m.Update(cmd())
	}

	// Confirmation Oui/Non (commande orange sans confirmation interne) : refus 'n' ne lance rien.
	orangeCmd := Commande{
		ID:       "test-orange",
		Index:    "mca-platform platform pause",
		Commande: []string{"mca-platform", "platform", "pause"},
		Risque:   "orange",
		Ancre:    "11",
		Lancable: true,
	}
	m.startCommandFlow(orangeCmd, nil)
	if m.ActiveScreen() != ScreenConfirmation {
		t.Fatalf("expected ScreenConfirmation for orange command, got %s", m.ActiveScreen())
	}
	m.HandleKey("n")
	if m.ActiveScreen() != ScreenAccueil || len(m.ExecutedPlans()) != 0 {
		t.Fatalf("refused orange command must not execute: screen=%s plans=%d", m.ActiveScreen(), len(m.ExecutedPlans()))
	}

	// Confirmation par mot (commande rouge sans confirmation interne).
	redCmd := Commande{
		ID:       "test-rouge",
		Index:    "mca-platform reset platform",
		Commande: []string{"mca-platform", "reset", "platform"},
		Risque:   "rouge",
		Ancre:    "5.2",
		Lancable: true,
	}
	m.startCommandFlow(redCmd, nil)
	if m.ActiveScreen() != ScreenConfirmation {
		t.Fatalf("expected ScreenConfirmation for red command, got %s", m.ActiveScreen())
	}
	for _, ch := range "mauvais" {
		m.HandleKey(string(ch))
	}
	m.HandleKey("enter")
	if m.ActiveScreen() != ScreenConfirmation || len(m.ExecutedPlans()) != 0 {
		t.Fatalf("wrong confirmation word must stay on ScreenConfirmation without executing")
	}
	for range "mauvais" {
		m.HandleKey("backspace")
	}
	for _, ch := range "test-rouge" {
		m.HandleKey(string(ch))
	}
	m.HandleKey("enter")
	if len(m.ExecutedPlans()) != 1 {
		t.Fatalf("exact confirmation word must launch command, got %d plans", len(m.ExecutedPlans()))
	}

	// Préservation d'une tâche de fond lors d'une suspension du terminal.
	m.RegisterBackgroundTask("bg-watch", "Suivi", "en_cours")
	var interCmd Commande
	for _, c := range m.Commandes {
		if c.Lancable && c.ConfirmationInterne && len(c.Parametres) == 0 {
			interCmd = c
			break
		}
	}
	if interCmd.ID == "" {
		t.Fatal("no interactive command found")
	}
	m.launchCommand(interCmd, nil)
	if !m.execSuspended {
		t.Fatalf("expected execSuspended for interactive command %s", interCmd.ID)
	}
	m.Update(CommandExecMsg{Plan: *m.execPlan, Resultat: ResultatExecution{Code: 0}})
	bg, ok := m.BackgroundTaskState("bg-watch")
	if !ok || bg.Etat != "en_cours" {
		t.Fatalf("background task lost during terminal suspension: %+v ok=%v", bg, ok)
	}

	// Tickets (lecture seule, préfixe MCA-n).
	m.HandleKey("esc")
	m.HandleKey("esc")
	for i, g := range m.gestesVisibles {
		if g == "tickets" {
			m.accueilIdx = i
			break
		}
	}
	m.HandleKey("enter")
	if m.ActiveScreen() != ScreenTickets {
		t.Fatalf("expected ScreenTickets, got %s", m.ActiveScreen())
	}
	if !strings.Contains(m.ViewString(), "MCA-") {
		t.Fatalf("expected MCA- prefix in tickets screen, got:\n%s", m.ViewString())
	}
	m.HandleKey("enter")
	if m.ActiveScreen() != ScreenTicket {
		t.Fatalf("expected ScreenTicket, got %s", m.ActiveScreen())
	}
	if !strings.Contains(m.ViewString(), "MCA-") {
		t.Fatalf("expected MCA- prefix in ticket detail view")
	}
}

func TestResoudreCommandeGoEtOrdreRecherche(t *testing.T) {
	root := repoRoot(t)
	fakeRoot := t.TempDir()
	binDir := installFakeGoBinaries(t, fakeRoot)

	emptySibling := filepath.Join(t.TempDir(), "mca-console")
	origExe := executableCourantFn
	executableCourantFn = func() (string, error) { return emptySibling, nil }
	t.Cleanup(func() { executableCourantFn = origExe })

	// 1) Résolution directe de chaque binaire Go MCA dans .local/bin/mca/<os>-<arch>/.
	cases := []struct {
		argv     []string
		wantBin  string
		wantArgs []string
	}{
		{[]string{"mca-platform", "platform", "status", "--json"}, "mca-platform", []string{"platform", "status", "--json"}},
		{[]string{"mca-platform", "day0", "--verify"}, "mca-platform", []string{"day0", "--verify"}},
		{[]string{"mca-platform", "projects", "test-pr", "demo-app"}, "mca-platform", []string{"projects", "test-pr", "demo-app"}},
		{[]string{"mca-check", "--all"}, "mca-check", []string{"--all"}},
		{[]string{"mca-tools", "etat-format", "etat.json", "--json"}, "mca-tools", []string{"etat-format", "etat.json", "--json"}},
		{[]string{"mca-console", "--verify"}, "mca-console", []string{"--verify"}},
		{[]string{"mca-restore"}, "mca-restore", nil},
		{[]string{"mca-llm-preflight"}, "mca-llm-preflight", nil},
		{[]string{"mca-build", "-verify"}, "mca-build", []string{"-verify"}},
	}
	for _, tc := range cases {
		got, err := ResoudreCommandeGo(fakeRoot, tc.argv)
		if err != nil {
			t.Fatalf("ResoudreCommandeGo(%v) failed: %v", tc.argv, err)
		}
		want := append([]string{filepath.Join(binDir, tc.wantBin)}, tc.wantArgs...)
		if !slices.Equal(got, want) {
			t.Fatalf("ResoudreCommandeGo(%v) = %v, want %v", tc.argv, got, want)
		}
	}

	// 2) Toutes les commandes du catalogue se résolvent vers un binaire Go dans .local/bin/mca/<os>-<arch>/.
	cat, err := ChargerCatalogue(CheminCatalogueDefaut(root))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cat {
		vals := map[string]string{}
		for _, p := range c.Parametres {
			if p.Obligatoire {
				switch p.Type {
				case "projet":
					vals[p.Nom] = "demo-app"
				case "fichier":
					vals[p.Nom] = "fichier.json"
				case "choix":
					vals[p.Nom] = p.Choix[0]
				default:
					vals[p.Nom] = "valeur"
				}
			}
		}
		argv, err := ConstruireArgv(c, vals)
		if err != nil {
			t.Fatalf("ConstruireArgv(%s) failed: %v", c.ID, err)
		}
		resolved, err := ResoudreCommandeGo(fakeRoot, argv)
		if err != nil {
			t.Fatalf("ResoudreCommandeGo(%s, %v) failed: %v", c.ID, argv, err)
		}
		if !strings.HasPrefix(resolved[0], binDir) {
			t.Fatalf("command %s resolved to %q, expected under %q", c.ID, resolved[0], binDir)
		}
	}

	// 3) Refus des scripts shell et interpréteur Python ; outils système externes (kubectl) autorisés.
	legacyShell := filepath.Join("bin", "legacy") + ".sh"
	if _, err := ResoudreCommandeGo(fakeRoot, []string{legacyShell}); err == nil {
		t.Fatal("expected shell script to be rejected")
	}
	if _, err := ResoudreCommandeGo(fakeRoot, []string{"bash", legacyShell}); err == nil {
		t.Fatal("expected bash wrapper around local script to be rejected")
	}
	if _, err := ResoudreCommandeGo(fakeRoot, []string{"python", "code/script.py"}); err == nil {
		t.Fatal("expected python script to be rejected")
	}
	if _, err := ResoudreCommandeGo(fakeRoot, []string{"source", "code/script.sh"}); err == nil {
		t.Fatal("expected source command to be rejected")
	}
	gotExt, err := ResoudreCommandeGo(fakeRoot, []string{"kubectl", "get", "pods"})
	if err != nil || !slices.Equal(gotExt, []string{"kubectl", "get", "pods"}) {
		t.Fatalf("external tool kubectl should pass unchanged, got (%v, %v)", gotExt, err)
	}

	// 4) Ordre de recherche : frère de os.Executable() prioritaire sur .local/bin/mca/.
	siblingDir := t.TempDir()
	siblingPlat := filepath.Join(siblingDir, "mca-platform")
	makeFakeExecutable(t, siblingPlat, "")
	executableCourantFn = func() (string, error) { return filepath.Join(siblingDir, "mca-console"), nil }
	gotSib, err := ResoudreCommandeGo(fakeRoot, []string{"mca-platform", "platform", "status"})
	if err != nil || gotSib[0] != siblingPlat {
		t.Fatalf("expected sibling binary %s to take precedence, got (%v, %v)", siblingPlat, gotSib, err)
	}
}

func TestExecutionEtJournalisationSansUsrBinScript(t *testing.T) {
	fakeRoot := t.TempDir()
	installFakeGoBinaries(t, fakeRoot)

	emptySibling := filepath.Join(t.TempDir(), "mca-console")
	origExe := executableCourantFn
	executableCourantFn = func() (string, error) { return emptySibling, nil }
	t.Cleanup(func() { executableCourantFn = origExe })

	// 1) Executer (PTY creack/pty) : résout mca-check --all et journalise.
	journal1 := filepath.Join(t.TempDir(), "sorties", "check.log")
	var streamed []string
	res1, err := Executer([]string{"mca-check", "--all"}, fakeRoot, nil, func(l string) {
		streamed = append(streamed, l)
	}, journal1, NewExecution(DelaiTermS))
	if err != nil || res1.Code != 0 {
		t.Fatalf("Executer failed: res=%+v err=%v", res1, err)
	}
	raw1, err := os.ReadFile(journal1)
	if err != nil || !strings.Contains(string(raw1), "FAKE_GO:mca-check --all") {
		t.Fatalf("expected journal1 to contain FAKE_GO:mca-check --all, got %q (err=%v)", string(raw1), err)
	}
	if len(streamed) == 0 || !strings.Contains(strings.Join(streamed, "\n"), "FAKE_GO:mca-check --all") {
		t.Fatalf("expected streamed lines to contain FAKE_GO:mca-check --all, got %v", streamed)
	}

	// 2) ExecuterTerminal (repli non-TTY io.MultiWriter sans /usr/bin/script) : mca-platform setup --check.
	journal2 := filepath.Join(t.TempDir(), "sorties", "setup.log")
	var outBuf bytes.Buffer
	res2, err := ExecuterTerminal([]string{"mca-platform", "setup", "--check"}, fakeRoot, nil, journal2, &outBuf)
	if err != nil || res2.Code != 0 {
		t.Fatalf("ExecuterTerminal failed: res=%+v err=%v", res2, err)
	}
	if !strings.Contains(outBuf.String(), "FAKE_GO:mca-platform setup --check") {
		t.Fatalf("expected ExecuterTerminal stdout to contain Go output, got %q", outBuf.String())
	}
	raw2, err := os.ReadFile(journal2)
	if err != nil || !strings.Contains(string(raw2), "FAKE_GO:mca-platform setup --check") {
		t.Fatalf("expected journal2 to contain Go output, got %q (err=%v)", string(raw2), err)
	}
	if len(res2.DernieresLignes) == 0 || !strings.Contains(strings.Join(res2.DernieresLignes, "\n"), "FAKE_GO:mca-platform setup --check") {
		t.Fatalf("expected DernieresLignes to contain Go output, got %v", res2.DernieresLignes)
	}

	// 3) Refus --oui / --yes dans Executer et VerifierEnvSup.
	if _, err := Executer([]string{"mca-platform", "projects", "test-pr", "demo-app", "--yes"}, fakeRoot, nil, nil, "", nil); err == nil {
		t.Fatal("expected --yes to be rejected by Executer")
	}
	if err := VerifierEnvSup(map[string]string{"CONFIRM_PLATEFORME": "1"}, []string{"mca-platform", "platform", "stop"}, ""); err != nil {
		t.Fatalf("CONFIRM_PLATEFORME=1 should be allowed for mca-platform platform stop: %v", err)
	}
	if err := VerifierEnvSup(map[string]string{"CONFIRM_DESTROY": "mca-cluster"}, []string{"mca-platform", "teardown"}, ""); err == nil {
		t.Fatal("expected CONFIRM_DESTROY to be rejected by VerifierEnvSup")
	}
}

func TestDistinctSessionsSameSecond(t *testing.T) {
	base := t.TempDir()
	now := time.Date(2026, 12, 2, 20, 30, 0, 0, time.Local)
	cmd := Commande{
		ID:       "check-all",
		Index:    "mca-check --all",
		Commande: []string{"mca-check", "--all"},
		Risque:   "vert",
		Ancre:    "7",
		Lancable: true,
	}
	p1, err := PreparerLancement(cmd, nil, base, &now)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := PreparerLancement(cmd, nil, base, &now)
	if err != nil {
		t.Fatal(err)
	}
	if p1.Dossier == p2.Dossier {
		t.Fatalf("expected distinct session directories in same second, got %s", p1.Dossier)
	}
}

func TestHelpersEtTicketsPrefixeMCA(t *testing.T) {
	if got := (Ticket{Numero: 409}).Ident(); got != "MCA-409" {
		t.Fatalf("Ticket.Ident() = %q, want MCA-409", got)
	}
	if v, ok := stringSliceStrict([]any{"a", "b"}); !ok || !slices.Equal(v, []string{"a", "b"}) {
		t.Fatalf("stringSliceStrict failed: %v %v", v, ok)
	}
	if _, ok := stringSliceStrict([]any{"a", 1}); ok {
		t.Fatal("stringSliceStrict should fail on non-string element")
	}
	if keys := sortedSetKeys(strSet("b", "a")); !slices.Equal(keys, []string{"a", "b"}) {
		t.Fatalf("sortedSetKeys failed: %v", keys)
	}
	if fp := floatPtr(1.5); fp == nil || *fp != 1.5 {
		t.Fatalf("floatPtr failed: %v", fp)
	}
	if nowEpoch() <= 0 {
		t.Fatal("nowEpoch should be positive")
	}
}
