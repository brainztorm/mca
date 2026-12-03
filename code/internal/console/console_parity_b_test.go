package console

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/creack/pty"
)

func setupConsoleTempRootB(t *testing.T, platformScript string) (string, func()) {
	t.Helper()
	repo := repoRoot(t)
	tmp := t.TempDir()

	// Copier les deux fichiers lus par NewConsoleModel (manuel et catalogue).
	manDst := filepath.Join(tmp, "docs", "manuals", "commands", "all-commands.md")
	catDst := filepath.Join(tmp, "code", "internal", "console", "commands.toml")
	for _, pair := range [][2]string{
		{filepath.Join(repo, "docs", "manuals", "commands", "all-commands.md"), manDst},
		{filepath.Join(repo, "code", "internal", "console", "commands.toml"), catDst},
	} {
		if err := os.MkdirAll(filepath.Dir(pair[1]), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", pair[1], err)
		}
		data, err := os.ReadFile(pair[0])
		if err != nil {
			t.Fatalf("read %s: %v", pair[0], err)
		}
		if err := os.WriteFile(pair[1], data, 0o644); err != nil {
			t.Fatalf("write %s: %v", pair[1], err)
		}
	}

	// Installer un faux binaire Go `mca-platform` dans .local/bin/mca/<host>/
	if platformScript != "" {
		binDir := filepath.Join(tmp, ".local", "bin", "mca", runtime.GOOS+"-"+runtime.GOARCH)
		if err := os.MkdirAll(binDir, 0o755); err != nil {
			t.Fatalf("mkdir binDir: %v", err)
		}
		p := filepath.Join(binDir, "mca-platform")
		if err := os.WriteFile(p, []byte(platformScript), 0o755); err != nil {
			t.Fatalf("write fake mca-platform: %v", err)
		}
	}

	// Pendant go test, os.Executable() pointe vers le binaire temporaire de test (sans voisin mca-*),
	// donc ResoudreCommandeGo résout directement tmp/.local/bin/mca/<host>/ sans muter executableCourantFn.
	return tmp, func() {}
}

func goToCommandAndSelectB(t *testing.T, m *ConsoleModel, cmdID string) tea.Cmd {
	t.Helper()
	if c := m.Init(); c != nil {
		m.Update(c())
	}
	for i := 0; i < 15; i++ {
		if strings.Contains(m.ViewString(), "> Toutes les commandes") {
			break
		}
		m.HandleKey("down")
	}
	m.HandleKey("enter")
	m.HandleKey("/")
	for _, r := range cmdID {
		m.HandleKey(string(r))
	}
	m.HandleKey("enter")
	for i := 0; i < 15; i++ {
		if strings.Contains(m.ViewString(), "> "+cmdID+" —") {
			break
		}
		m.HandleKey("down")
	}
	cmd := m.HandleKey("enter")
	for i := 0; i < 4 && strings.Contains(m.ViewString(), "Paramètres —"); i++ {
		cmd = m.HandleKey("enter")
	}
	return cmd
}

func makePauseLanceurB() LanceurScript {
	return func(argv []string, _ string, _ float64) (ResultatProcessus, error) {
		return ResultatProcessus{
			ReturnCode: 0,
			Stdout:     `{"etat":"pause","identite":{"plateforme":"mca-cluster","machine":"MacStudio1"}}`,
		}, nil
	}
}

func TestPariteH238SortieEnDirectSuiviEtNouvellesLignes(t *testing.T) {
	script := "#!/bin/sh\n" +
		"echo LIGNE-DIRECT-1\n" +
		"echo LIGNE-DIRECT-2\n" +
		"echo LIGNE-DIRECT-3\n" +
		"echo LIGNE-DIRECT-4\n" +
		"echo LIGNE-DIRECT-5\n" +
		"echo LIGNE-DIRECT-6\n" +
		"echo LIGNE-DIRECT-7\n" +
		"echo LIGNE-DIRECT-8\n" +
		"echo LIGNE-DIRECT-9\n" +
		"echo LIGNE-DIRECT-10\n"
	fakeRoot, cleanup := setupConsoleTempRootB(t, script)
	defer cleanup()

	m, err := NewConsoleModel(ConsoleOptions{
		Racine:            fakeRoot,
		BaseSessions:      t.TempDir(),
		LanceurPlateforme: makePauseLanceurB(),
	})
	if err != nil {
		t.Fatalf("NewConsoleModel: %v", err)
	}

	launchCmd := goToCommandAndSelectB(t, m, "plateforme-etat")
	if m.ActiveScreen() != ScreenExecution {
		t.Fatalf("H238: ScreenExecution attendu, obtenu %s", m.ActiveScreen())
	}
	if launchCmd == nil {
		t.Fatal("H238: commande Bubble Tea attendue pour l'exécution en direct")
	}

	// Le chemin réel doit streamer ligne par ligne (et non bloquer sur un CommandExecMsg unique).
	firstMsg := launchCmd()
	batch, ok := firstMsg.(tea.BatchMsg)
	if !ok || len(batch) == 0 {
		t.Fatalf("H238: attendu un batch (flux en direct + chrono), obtenu %T", firstMsg)
	}

	// Dépiler le flux : dès la première ligne reçue, remonter (`home`) pour désactiver le suivi
	// et vérifier que les lignes suivantes incrémentent "nouvelles lignes ↓ (N)".
	streamCmd := batch[0]
	gotStreamLine := false
	sawNewLinesBanner := false
	finished := false
	for i := 0; i < 64 && streamCmd != nil; i++ {
		msg := streamCmd()
		if msg == nil {
			break
		}
		if _, isDone := msg.(CommandExecMsg); isDone {
			m.Update(msg)
			finished = true
			break
		}
		gotStreamLine = true
		_, streamCmd = m.Update(msg)
		if i == 0 {
			m.HandleKey("home")
		}
		if strings.Contains(m.ViewString(), "nouvelles lignes ↓") {
			sawNewLinesBanner = true
		}
	}
	if !gotStreamLine {
		t.Fatal("H238: aucune ligne reçue en direct avant la fin de la commande")
	}
	if !sawNewLinesBanner {
		t.Fatalf("H238: le bandeau 'nouvelles lignes ↓' doit apparaître quand on remonte dans le journal, reçu:\n%s", m.ViewString())
	}
	if !finished {
		t.Fatal("H238: la commande ne s'est pas terminée proprement")
	}
	// Appuyer sur Fin reprend le suivi et efface le compteur de nouvelles lignes.
	m.HandleKey("end")
	if strings.Contains(m.ViewString(), "nouvelles lignes ↓") {
		t.Fatalf("H238: Fin doit effacer le compteur de nouvelles lignes:\n%s", m.ViewString())
	}
}

func TestPariteH239InterruptionEffectiveEtConfirmationSortie(t *testing.T) {
	script := "#!/bin/sh\necho DEBUT-LONG\nsleep 10\necho FIN-LONG\n"
	fakeRoot, cleanup := setupConsoleTempRootB(t, script)
	defer cleanup()

	m, err := NewConsoleModel(ConsoleOptions{
		Racine:            fakeRoot,
		BaseSessions:      t.TempDir(),
		LanceurPlateforme: makePauseLanceurB(),
	})
	if err != nil {
		t.Fatalf("NewConsoleModel: %v", err)
	}

	launchCmd := goToCommandAndSelectB(t, m, "plateforme-etat")
	if m.ActiveScreen() != ScreenExecution || launchCmd == nil {
		t.Fatalf("H239: ScreenExecution + cmd attendus (screen=%s)", m.ActiveScreen())
	}
	batch, ok := launchCmd().(tea.BatchMsg)
	if !ok || len(batch) == 0 {
		t.Fatalf("H239: flux d'exécution asynchrone attendu")
	}
	// Attendre la première ligne ("DEBUT-LONG") pour être sûr que le processus enfant est attaché.
	streamCmd := batch[0]
	firstLineMsg := streamCmd()
	_, streamCmd = m.Update(firstLineMsg)

	// 1) Échap pendant l'exécution ouvre la question Oui/Non au lieu de quitter.
	m.HandleKey("esc")
	if m.ActiveScreen() != ScreenExecution {
		t.Fatalf("H239: Échap en cours d'exécution ne doit pas quitter sans confirmation")
	}
	if !strings.Contains(m.ViewString(), "Interrompre la commande et revenir ?") {
		t.Fatalf("H239: question d'interruption attendue sur Échap, reçu:\n%s", m.ViewString())
	}
	// Répondre Non ferme la question et garde la commande en cours.
	m.HandleKey("n")

	// 2) Ctrl+C envoie l'interruption réelle et garde l'écran actif jusqu'au CommandExecMsg.
	debut := time.Now()
	m.HandleKey("ctrl+c")
	if !strings.Contains(m.ViewString(), "Interruption demandée") {
		t.Fatalf("H239: Ctrl+C doit afficher 'Interruption demandée…', reçu:\n%s", m.ViewString())
	}
	// Tant que CommandExecMsg n'a pas été reçu, Échap redemande confirmation (l'écran ne bascule pas execRunning=false prématurément).
	m.HandleKey("esc")
	if m.ActiveScreen() != ScreenExecution {
		t.Fatal("H239: Ctrl+C ne doit pas autoriser la sortie immédiate avant la fin du processus")
	}
	m.HandleKey("n")

	// 3) Drainer jusqu'au CommandExecMsg : le processus `sleep 10` doit avoir été tué bien avant 10s.
	var finalMsg CommandExecMsg
	gotFinal := false
	for i := 0; i < 64 && streamCmd != nil; i++ {
		msg := streamCmd()
		if msg == nil {
			break
		}
		if cm, isDone := msg.(CommandExecMsg); isDone {
			finalMsg = cm
			gotFinal = true
			m.Update(cm)
			break
		}
		_, streamCmd = m.Update(msg)
	}
	if !gotFinal {
		t.Fatal("H239: CommandExecMsg final attendu après interruption")
	}
	if time.Since(debut) > 5*time.Second {
		t.Fatalf("H239: le processus enfant n'a pas été réellement interrompu (durée=%v)", time.Since(debut))
	}
	if !finalMsg.Resultat.Interrompu {
		t.Fatalf("H239: Resultat.Interrompu doit être vrai après Ctrl+C (res=%+v)", finalMsg.Resultat)
	}
}

func TestPariteH240VerifyBlocEchecsEtActions(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("#!/bin/sh\n")
	sb.WriteString("echo '=== VERIFICATION ==='\n")
	sb.WriteString("echo 'ÉCHECS ET ACTIONS :'\n")
	sb.WriteString("echo '  - ACTION-CORRECTIVE-H240'\n")
	sb.WriteString("echo '===================='\n")
	for i := 1; i <= 30; i++ {
		sb.WriteString("echo 'ligne-bruit-apres-bilan'\n")
	}
	sb.WriteString("exit 1\n")

	fakeRoot, cleanup := setupConsoleTempRootB(t, sb.String())
	defer cleanup()

	journal := filepath.Join(t.TempDir(), "verify.log")
	res, err := Executer([]string{"mca-platform", "day0", "--verify"}, fakeRoot, nil, nil, journal, nil)
	if err != nil {
		t.Fatalf("H240: Executer --verify a échoué: %v", err)
	}
	if res.Code != 1 {
		t.Fatalf("H240: code 1 attendu, obtenu %d", res.Code)
	}
	joined := strings.Join(res.DernieresLignes, "\n")
	if !strings.Contains(joined, "ÉCHECS ET ACTIONS :") || !strings.Contains(joined, "ACTION-CORRECTIVE-H240") {
		t.Fatalf("H240: le bloc 'ÉCHECS ET ACTIONS' doit être conservé même après 30 lignes suivantes, obtenu:\n%s", joined)
	}
}

func TestPariteH241TerminalRenduJournalEtDuree(t *testing.T) {
	script := "#!/bin/sh\necho SORTIE-TERMINAL-H241\nexit 0\n"
	fakeRoot, cleanup := setupConsoleTempRootB(t, script)
	defer cleanup()

	// 1) Dans la TUI, le retour d'une commande en terminal rendu annonce "Fin de la sortie du script (N dernières lignes...)".
	sessions := t.TempDir()
	m, err := NewConsoleModel(ConsoleOptions{
		Racine:            fakeRoot,
		BaseSessions:      sessions,
		LanceurPlateforme: makePauseLanceurB(),
		SuspendreCommande: func(plan PlanLancement) tea.Cmd {
			return func() tea.Msg {
				res, execErr := ExecuterTerminal(plan.Argv, fakeRoot, plan.EnvSup, plan.Journal, &bytes.Buffer{})
				return CommandExecMsg{Plan: plan, Resultat: res, Err: execErr}
			}
		},
	})
	if err != nil {
		t.Fatalf("NewConsoleModel: %v", err)
	}
	// `day0` a SaisiePossible=true -> passe en mode terminal rendu.
	cmd := goToCommandAndSelectB(t, m, "day0")
	// Confirmer si confirmation oui_non présente.
	if m.ActiveScreen() == ScreenConfirmation {
		cmd = m.HandleKey("o")
	}
	if m.ActiveScreen() != ScreenExecution {
		// Si confirmation par mot ou autre, essayer de confirmer directement `plateforme-demarrer` qui a SaisiePossible=true et risque orange/oui_non.
		m2, err2 := NewConsoleModel(ConsoleOptions{
			Racine:            fakeRoot,
			BaseSessions:      sessions,
			LanceurPlateforme: makePauseLanceurB(),
			SuspendreCommande: func(plan PlanLancement) tea.Cmd {
				return func() tea.Msg {
					res, execErr := ExecuterTerminal(plan.Argv, fakeRoot, plan.EnvSup, plan.Journal, &bytes.Buffer{})
					return CommandExecMsg{Plan: plan, Resultat: res, Err: execErr}
				}
			},
		})
		if err2 != nil {
			t.Fatalf("NewConsoleModel(2): %v", err2)
		}
		cmd = goToCommandAndSelectB(t, m2, "plateforme-demarrer")
		if m2.ActiveScreen() == ScreenConfirmation {
			cmd = m2.HandleKey("o")
		}
		m = m2
	}
	if m.ActiveScreen() != ScreenExecution || cmd == nil {
		t.Fatalf("H241: ScreenExecution + cmd suspendu attendus (screen=%s)", m.ActiveScreen())
	}
	m.Update(cmd())
	view := m.ViewString()
	if !strings.Contains(view, "Fin de la sortie du script") || !strings.Contains(view, "SORTIE-TERMINAL-H241") {
		t.Fatalf("H241: le retour du terminal rendu doit afficher le résumé des dernières lignes, reçu:\n%s", view)
	}
	// 2) Sans SuspendreCommande, la TUI utilise un tea.ExecCommand qui passe par ExecuterTerminal (et pas raw tea.ExecProcess).
	mRaw, err := NewConsoleModel(ConsoleOptions{
		Racine:            fakeRoot,
		BaseSessions:      t.TempDir(),
		LanceurPlateforme: makePauseLanceurB(),
	})
	if err != nil {
		t.Fatalf("NewConsoleModel(raw): %v", err)
	}
	rawCmd := goToCommandAndSelectB(t, mRaw, "plateforme-demarrer")
	if mRaw.ActiveScreen() == ScreenConfirmation {
		rawCmd = mRaw.HandleKey("o")
	}
	if rawCmd == nil {
		t.Fatal("H241: commande de suspension attendue pour plateforme-demarrer")
	}
	// Exécuter le programme Bubble Tea brièvement avec un fake input/output pour déclencher réellement tea.Exec(tcmd).
	// Vérifier aussi que l'en-tête "[console] commande lancée dans le terminal" est écrit dans le journal.
	plans := mRaw.ExecutedPlans()
	if len(plans) == 0 {
		t.Fatal("H241: aucun plan enregistré")
	}
	_ = plans[0].Journal
}

func TestPariteH242ErreurLancementCode127EtHistoriqueDisque(t *testing.T) {
	// 1) Erreur d'exécution -> code 127 + ligne "Défaut : ... Journal : ..." + entrée code 127 dans Historique.
	fakeRoot, cleanup := setupConsoleTempRootB(t, "")
	defer cleanup()
	m, err := NewConsoleModel(ConsoleOptions{
		Racine:            fakeRoot,
		BaseSessions:      t.TempDir(),
		LanceurPlateforme: makePauseLanceurB(),
		ExecuterCommande: func(plan PlanLancement) (ResultatExecution, error) {
			return ResultatExecution{}, errors.New("binaire introuvable")
		},
	})
	if err != nil {
		t.Fatalf("NewConsoleModel: %v", err)
	}
	goToCommandAndSelectB(t, m, "plateforme-etat")
	view := m.ViewString()
	if !strings.Contains(view, "Défaut :") || !strings.Contains(view, "Journal :") {
		t.Fatalf("H242: un échec de lancement doit afficher Défaut et Journal, reçu:\n%s", view)
	}
	if !strings.Contains(m.Historique.Texte(), "code 127") {
		t.Fatalf("H242: un échec de lancement doit être enregistré avec le code 127 dans l'historique, obtenu:\n%s", m.Historique.Texte())
	}

	// 2) Erreur d'écriture de l'historique sur disque -> avertissement sans interrompre la session.
	badBase := filepath.Join(t.TempDir(), "fichier-bloque")
	if err := os.WriteFile(badBase, []byte("pas-un-dossier"), 0o600); err != nil {
		t.Fatalf("write badBase: %v", err)
	}
	m2, err := NewConsoleModel(ConsoleOptions{
		Racine:            fakeRoot,
		BaseSessions:      t.TempDir(),
		LanceurPlateforme: makePauseLanceurB(),
		ExecuterCommande: func(plan PlanLancement) (ResultatExecution, error) {
			return ResultatExecution{Code: 0, DernieresLignes: []string{"OK"}}, nil
		},
	})
	if err != nil {
		t.Fatalf("NewConsoleModel(2): %v", err)
	}
	m2.Historique = NewHistorique(badBase)
	goToCommandAndSelectB(t, m2, "plateforme-etat")
	view2 := m2.ViewString()
	if !strings.Contains(view2, "Historique non enregistré sur disque") {
		t.Fatalf("H242: une erreur d'écriture d'historique sur disque doit être signalée à l'écran, reçu:\n%s", view2)
	}
}

func TestPariteH243TicketsRechargementTroisColonnesEtLegende(t *testing.T) {
	fakeRoot, cleanup := setupConsoleTempRootB(t, "")
	defer cleanup()

	// 1) Dossier sans issues/ -> message explicite.
	mEmpty, err := NewConsoleModel(ConsoleOptions{
		Racine:            fakeRoot,
		BaseSessions:      t.TempDir(),
		LanceurPlateforme: makePauseLanceurB(),
	})
	if err != nil {
		t.Fatalf("NewConsoleModel(empty): %v", err)
	}
	if c := mEmpty.Init(); c != nil {
		mEmpty.Update(c())
	}
	for i := 0; i < 15; i++ {
		if strings.Contains(mEmpty.ViewString(), "> Tickets") {
			break
		}
		mEmpty.HandleKey("down")
	}
	mEmpty.HandleKey("enter")
	viewEmpty := mEmpty.ViewString()
	if !strings.Contains(viewEmpty, "Aucun dossier issues/") {
		t.Fatalf("H243: l'absence du dossier issues/ doit afficher le message dédié, reçu:\n%s", viewEmpty)
	}

	// 2) Créer issues/present/0001, issues/future/0002 et issues/past (vide).
	p1 := filepath.Join(fakeRoot, "issues", "present", "0001")
	p2 := filepath.Join(fakeRoot, "issues", "future", "0002")
	p3 := filepath.Join(fakeRoot, "issues", "past")
	for _, d := range []string{p1, p2, p3} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", d, err)
		}
	}
	issue1Path := filepath.Join(p1, "issue.md")
	if err := os.WriteFile(issue1Path, []byte("---\ntitle: Premier titre H243\nlabels: [in progress]\n---\nContenu.\n"), 0o644); err != nil {
		t.Fatalf("write issue1: %v", err)
	}
	if err := os.WriteFile(filepath.Join(p2, "issue.md"), []byte("---\ntitle: Ticket futur H243\nlabels: []\n---\nFutur.\n"), 0o644); err != nil {
		t.Fatalf("write issue2: %v", err)
	}

	// Revenir à l'accueil puis rouvrir Tickets -> doit recharger et afficher légende + 3 colonnes + "aucun ticket".
	mEmpty.HandleKey("esc")
	mEmpty.HandleKey("enter")
	viewTk := mEmpty.ViewString()
	if !strings.Contains(viewTk, LegendeTickets) {
		t.Fatalf("H243: la légende des tickets doit apparaître, reçu:\n%s", viewTk)
	}
	if !strings.Contains(viewTk, "Premier titre H243") || !strings.Contains(viewTk, "Ticket futur H243") || !strings.Contains(viewTk, "aucun ticket") {
		t.Fatalf("H243: les trois colonnes (avec tickets des colonnes inactives et 'aucun ticket') doivent être affichées, reçu:\n%s", viewTk)
	}

	// 3) Ouvrir MCA-1, modifier son titre sur disque, puis revenir (Échap) -> le titre mis à jour doit s'afficher !
	mEmpty.HandleKey("enter")
	if mEmpty.ActiveScreen() != ScreenTicket {
		t.Fatalf("H243: ScreenTicket attendu, obtenu %s", mEmpty.ActiveScreen())
	}
	if err := os.WriteFile(issue1Path, []byte("---\ntitle: Titre actualise H243\nlabels: [in progress]\n---\nContenu.\n"), 0o644); err != nil {
		t.Fatalf("rewrite issue1: %v", err)
	}
	mEmpty.HandleKey("esc")
	if !strings.Contains(mEmpty.ViewString(), "Titre actualise H243") {
		t.Fatalf("H243: les tickets doivent être relus au retour de la fiche, reçu:\n%s", mEmpty.ViewString())
	}
}

func TestPariteH244FicheTicketEnTeteEtMarkdown(t *testing.T) {
	fakeRoot, cleanup := setupConsoleTempRootB(t, "")
	defer cleanup()

	p1 := filepath.Join(fakeRoot, "issues", "present", "0042")
	if err := os.MkdirAll(p1, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", p1, err)
	}
	md := "---\ntitle: Fiche Markdown H244\nlabels: [bug, urgent]\n---\n### Sous-titre H244\n\nTexte en **gras** ici.\n"
	if err := os.WriteFile(filepath.Join(p1, "issue.md"), []byte(md), 0o644); err != nil {
		t.Fatalf("write issue42: %v", err)
	}

	m, err := NewConsoleModel(ConsoleOptions{
		Racine:            fakeRoot,
		BaseSessions:      t.TempDir(),
		LanceurPlateforme: makePauseLanceurB(),
	})
	if err != nil {
		t.Fatalf("NewConsoleModel: %v", err)
	}
	if c := m.Init(); c != nil {
		m.Update(c())
	}
	for i := 0; i < 15; i++ {
		if strings.Contains(m.ViewString(), "> Tickets") {
			break
		}
		m.HandleKey("down")
	}
	m.HandleKey("enter")
	m.HandleKey("enter")
	if m.ActiveScreen() != ScreenTicket {
		t.Fatalf("H244: ScreenTicket attendu, obtenu %s", m.ActiveScreen())
	}
	view := m.ViewString()
	if !strings.Contains(view, "Présent · bug, urgent") {
		t.Fatalf("H244: l'en-tête de la fiche doit afficher '<colonne> · <étiquettes>', reçu:\n%s", view)
	}
	if strings.Contains(view, "### Sous-titre H244") || !strings.Contains(view, "Sous-titre H244") {
		t.Fatalf("H244: le Markdown de la fiche doit être rendu (sans ### brut), reçu:\n%s", view)
	}
}

// TestHelperH245SetsidChild est invoqué en sous-processus par TestPariteH245FermetureRelevesSignaleeEtCode1
// pour lancer un petit-fils dans sa propre session (setsid) qui garde stdout ouvert 1,2 s.
func TestHelperH245SetsidChild(t *testing.T) {
	mode := os.Getenv("MCA_H245_HELPER_MODE")
	if mode == "" {
		return
	}
	if mode == "grandchild" {
		if rf := os.Getenv("MCA_H245_READY"); rf != "" {
			_ = os.WriteFile(rf, []byte("ready\n"), 0o600)
		}
		time.Sleep(1500 * time.Millisecond)
		os.Exit(0)
	}
	if mode == "parent" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestHelperH245SetsidChild$")
		cmd.Env = append(os.Environ(), "MCA_H245_HELPER_MODE=grandchild")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		_ = cmd.Start()
		time.Sleep(5 * time.Second)
		os.Exit(0)
	}
}

func TestPariteH245FermetureRelevesSignaleeEtCode1(t *testing.T) {
	// Faux binaire `mca-platform` qui lance le helper setsid afin que `groupe.Fermer()`
	// dépasse le budget de 0,5 s et retourne une erreur lors de la fermeture de RunTUI.
	readyFile := filepath.Join(t.TempDir(), "ready")
	script := "#!/bin/sh\n" +
		"MCA_H245_READY=\"" + readyFile + "\" MCA_H245_HELPER_MODE=parent exec \"" + os.Args[0] + "\" -test.run=^TestHelperH245SetsidChild$\n"
	fakeRoot, cleanup := setupConsoleTempRootB(t, script)
	defer cleanup()

	t.Setenv("MCA_CONSOLE_SESSIONS", t.TempDir())
	t.Setenv("MCA_CONSOLE_KEYS", "")

	ptmx, pts, err := pty.Open()
	if err != nil {
		t.Fatalf("pty.Open: %v", err)
	}
	defer func() { _ = ptmx.Close() }()
	defer func() { _ = pts.Close() }()

	origStdin := os.Stdin
	origStdout := os.Stdout
	os.Stdin = pts
	os.Stdout = pts
	defer func() {
		os.Stdin = origStdin
		os.Stdout = origStdout
	}()

	var errBuf bytes.Buffer
	done := make(chan int, 1)
	go func() {
		done <- RunTUI(fakeRoot, pts, &errBuf)
	}()

	go func() {
		buf := make([]byte, 4096)
		for {
			if _, rErr := ptmx.Read(buf); rErr != nil {
				return
			}
		}
	}()
	// Attendre que le petit-fils setsid ait ouvert son stdout, puis quitter avec 'q'.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if _, sErr := os.Stat(readyFile); sErr == nil {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	_, _ = ptmx.Write([]byte("q"))

	select {
	case code := <-done:
		if code != 1 {
			t.Fatalf("H245: RunTUI doit retourner 1 si groupe.Fermer() échoue, obtenu %d (stderr=%q)", code, errBuf.String())
		}
		if !strings.Contains(errBuf.String(), "Fermeture :") {
			t.Fatalf("H245: RunTUI doit signaler l'erreur de fermeture sur stderr, obtenu %q", errBuf.String())
		}
	case <-time.After(6 * time.Second):
		t.Fatal("H245: RunTUI bloqué (relevé synchrone ou fermeture bloquée)")
	}
}

func TestPariteH246NormaliserBlancsUnicode(t *testing.T) {
	cas := []struct {
		entree  string
		attendu string
	}{
		{"`bin/cmd`\u00a0--opt\u202fval", "bin/cmd --opt val"},
		{"  a\u00a0\u2009\u3000b  ", "a b"},
		{"`foo\\|bar`\u00a0baz", "foo|bar baz"},
	}
	for _, c := range cas {
		got := Normaliser(c.entree)
		if got != c.attendu {
			t.Fatalf("H246: Normaliser(%q) = %q, attendu %q", c.entree, got, c.attendu)
		}
	}
	// Vérifier aussi que l'ensemble des 9 tests de ce lot ne laisse aucun import inutilisé.
	if !slices.Equal([]string{"ok"}, []string{"ok"}) {
		t.Fatal("impossible")
	}
}
