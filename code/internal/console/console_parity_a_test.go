package console

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func makePlatformLanceurA(etat string, workArg *atomic.Bool) LanceurScript {
	return func(argv []string, _ string, _ float64) (ResultatProcessus, error) {
		if slices.Contains(argv, "--work") && workArg != nil {
			workArg.Store(true)
		}
		return ResultatProcessus{
			ReturnCode: 0,
			Stdout:     `{"etat":"` + etat + `","identite":{"plateforme":"mca-cluster","machine":"MacStudio1","cluster":"mca-cluster","contexte":"mca-cluster-context"},"travail_en_cours":["build-demo"]}`,
		}, nil
	}
}

func TestPariteH227AccueilPendantReleveAsynchrone(t *testing.T) {
	root := repoRoot(t)
	var called atomic.Int32
	lanceur := func(argv []string, _ string, _ float64) (ResultatProcessus, error) {
		called.Add(1)
		return ResultatProcessus{
			ReturnCode: 0,
			Stdout:     `{"etat":"pause","identite":{"plateforme":"mca-cluster","machine":"MacStudio1"}}`,
		}, nil
	}
	m, err := NewConsoleModel(ConsoleOptions{
		Racine:            root,
		BaseSessions:      t.TempDir(),
		LanceurPlateforme: lanceur,
	})
	if err != nil {
		t.Fatalf("NewConsoleModel: %v", err)
	}
	if called.Load() != 0 {
		t.Fatalf("H227: NewConsoleModel ne doit pas bloquer sur le relevé plateforme (appels=%d)", called.Load())
	}
	before := m.ViewString()
	if !strings.Contains(strings.ToLower(before), "relevé") {
		t.Fatalf("H227: l'accueil doit afficher l'attente pendant le relevé, reçu:\n%s", before)
	}
	cmd := m.Init()
	if cmd == nil {
		t.Fatal("H227: Init() doit lancer le relevé asynchrone")
	}
	m.Update(cmd())
	if called.Load() == 0 {
		t.Fatal("H227: Init() n'a pas déclenché le relevé plateforme")
	}
	after := m.ViewString()
	if !strings.Contains(after, "EN PAUSE") {
		t.Fatalf("H227: après relevé asynchrone, l'accueil doit afficher EN PAUSE, reçu:\n%s", after)
	}
}

func TestPariteH228IdentiteEtSelectionGesteActif(t *testing.T) {
	root := repoRoot(t)
	m, err := NewConsoleModel(ConsoleOptions{
		Racine:            root,
		BaseSessions:      t.TempDir(),
		LanceurPlateforme: makePlatformLanceurA("pause", nil),
	})
	if err != nil {
		t.Fatalf("NewConsoleModel: %v", err)
	}
	if cmd := m.Init(); cmd != nil {
		m.Update(cmd())
	}
	view := m.ViewString()
	if !strings.Contains(view, "mca-cluster") {
		t.Fatalf("H228: l'accueil doit afficher l'identité de la plateforme (mca-cluster), reçu:\n%s", view)
	}
	if !strings.Contains(view, "> Production") {
		t.Fatalf("H228: le curseur doit se placer sur la première entrée active (Production), reçu:\n%s", view)
	}
	m.HandleKey("down")
	viewAfterDown := m.ViewString()
	if strings.Contains(viewAfterDown, "> Pause") {
		t.Fatalf("H228: la navigation ne doit pas s'arrêter sur un geste verrouillé (Pause):\n%s", viewAfterDown)
	}
	if !strings.Contains(viewAfterDown, "> Arrêter") {
		t.Fatalf("H228: après down depuis Production en état pause, le curseur doit sauter Pause vers Arrêter:\n%s", viewAfterDown)
	}
}

func TestPariteH229PanneauExploitationEtTravailPourArreter(t *testing.T) {
	root := repoRoot(t)
	var workChecked atomic.Bool
	m, err := NewConsoleModel(ConsoleOptions{
		Racine:            root,
		BaseSessions:      t.TempDir(),
		LanceurPlateforme: makePlatformLanceurA("pause", &workChecked),
		ExecuterCommande: func(plan PlanLancement) (ResultatExecution, error) {
			return ResultatExecution{Code: 0}, nil
		},
	})
	if err != nil {
		t.Fatalf("NewConsoleModel: %v", err)
	}
	if cmd := m.Init(); cmd != nil {
		m.Update(cmd())
	}
	m.HandleKey("down")
	cmd := m.HandleKey("enter")
	if cmd != nil {
		m.Update(cmd())
	}
	if !workChecked.Load() {
		t.Fatal("H229: le panneau Arrêter doit déclencher un relevé du travail en cours (--work)")
	}
	panelView := m.ViewString()
	if !strings.Contains(panelView, "Éteint le cluster MCA") || !strings.Contains(panelView, "Travail en cours") || !strings.Contains(panelView, "▶ Non") {
		t.Fatalf("H229: le panneau d'exploitation doit détailler les effets et proposer Oui/Non, reçu:\n%s", panelView)
	}
	m.HandleKey("enter")
	if len(m.ExecutedPlans()) != 0 {
		t.Fatalf("H229: refus présélectionné doit annuler sans exécution, plans=%d", len(m.ExecutedPlans()))
	}
	if m.ActiveScreen() != ScreenAccueil {
		t.Fatalf("H229: retour attendu sur l'accueil après refus, écran=%s", m.ActiveScreen())
	}
}

func TestPariteH230DemarragePrealableEnchaine(t *testing.T) {
	root := repoRoot(t)
	var ran []string
	m, err := NewConsoleModel(ConsoleOptions{
		Racine:            root,
		BaseSessions:      t.TempDir(),
		LanceurPlateforme: makePlatformLanceurA("arretee", nil),
		ExecuterCommande: func(plan PlanLancement) (ResultatExecution, error) {
			ran = append(ran, plan.Commande.ID)
			return ResultatExecution{Code: 0, DernieresLignes: []string{"OK"}}, nil
		},
		SuspendreCommande: func(plan PlanLancement) tea.Cmd {
			return func() tea.Msg {
				ran = append(ran, plan.Commande.ID)
				return CommandExecMsg{Plan: plan, Resultat: ResultatExecution{Code: 0, DernieresLignes: []string{"OK"}}}
			}
		},
	})
	if err != nil {
		t.Fatalf("NewConsoleModel: %v", err)
	}
	if cmd := m.Init(); cmd != nil {
		m.Update(cmd())
	}
	for i := 0; i < 12; i++ {
		if strings.Contains(m.ViewString(), "> Vérifier") {
			break
		}
		m.HandleKey("down")
	}
	if cmd := m.HandleKey("enter"); cmd != nil {
		m.Update(cmd())
	}
	panel := m.ViewString()
	if !strings.Contains(panel, "Vérifier") {
		t.Fatalf("H230: panneau Vérifier attendu, reçu:\n%s", panel)
	}
	if strings.Contains(panel, "▶ Annuler") || strings.Contains(panel, "▶ Non") {
		m.HandleKey("left")
	}
	cmd := m.HandleKey("enter")
	if cmd == nil {
		t.Fatal("H230: confirmation du panneau Vérifier en état arrêté doit démarrer l'enchaînement")
	}
	startView := m.ViewString()
	if !strings.Contains(startView, "Cluster arrêté") {
		t.Fatalf("H230: doit annoncer le démarrage préalable du cluster, reçu:\n%s", startView)
	}
	_, secondCmd := m.Update(cmd())
	if secondCmd != nil {
		m.Update(secondCmd())
	}
	if !slices.Equal(ran, []string{"plateforme-demarrer", "day0-verify"}) {
		t.Fatalf("H230: séquence attendue [plateforme-demarrer day0-verify], obtenu %v", ran)
	}
}

func TestPariteH234FiltreCommandesMultiMotsEtGroupageFamille(t *testing.T) {
	root := repoRoot(t)
	tmpRoot := t.TempDir()
	catDst := CheminCatalogueDefaut(tmpRoot)
	manDst := CheminManuelDefaut(tmpRoot)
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
	if err := os.WriteFile(catDst, catBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	fixtureManual := `# ALL_COMMANDS — MCA

## Index

| Commande | Risque | Rôle | § |
|---|---|---|---|
| ` + "`mca-platform day0 --verify`" + ` | 🟢 | Contrôle complet de conformité | 2.3 |

---

## 2. Installation et exploitation

### 2.3 --verify

Contrôle complet de conformité MCA.
`
	if err := os.WriteFile(manDst, []byte(fixtureManual), 0o644); err != nil {
		t.Fatal(err)
	}

	m, err := NewConsoleModel(ConsoleOptions{
		Racine:            tmpRoot,
		BaseSessions:      t.TempDir(),
		LanceurPlateforme: makePlatformLanceurA("pause", nil),
	})
	if err != nil {
		t.Fatalf("NewConsoleModel: %v", err)
	}
	if c := m.Init(); c != nil {
		m.Update(c())
	}
	for i := 0; i < 12; i++ {
		if strings.Contains(m.ViewString(), "> Toutes les commandes") {
			break
		}
		m.HandleKey("down")
	}
	m.HandleKey("enter")
	if m.ActiveScreen() != ScreenCommandes {
		t.Fatalf("H234: ScreenCommandes attendu, obtenu %s", m.ActiveScreen())
	}
	m.HandleKey("/")
	for _, r := range "verify complet" {
		if r == ' ' {
			m.HandleKey("space")
		} else {
			m.HandleKey(string(r))
		}
	}
	m.HandleKey("enter")
	view := m.ViewString()
	if !strings.Contains(view, "day0-verify") {
		t.Fatalf("H234: le filtre multi-mots (ID + rôle du manuel) doit trouver day0-verify, reçu:\n%s", view)
	}
}

func TestPariteH235DetailCommandeEtManuelDefilable(t *testing.T) {
	root := repoRoot(t)
	m, err := NewConsoleModel(ConsoleOptions{
		Racine:            root,
		BaseSessions:      t.TempDir(),
		LanceurPlateforme: makePlatformLanceurA("pause", nil),
	})
	if err != nil {
		t.Fatalf("NewConsoleModel: %v", err)
	}
	if c := m.Init(); c != nil {
		m.Update(c())
	}
	for i := 0; i < 12; i++ {
		if strings.Contains(m.ViewString(), "> Toutes les commandes") {
			break
		}
		m.HandleKey("down")
	}
	m.HandleKey("enter")
	viewCmd := m.ViewString()
	if !strings.Contains(viewCmd, "Rôle :") || !strings.Contains(viewCmd, "Durée indicative :") {
		t.Fatalf("H235: le détail de la commande doit afficher Rôle et Risque, reçu:\n%s", viewCmd)
	}
	m.HandleKey("esc")
	m.HandleKey("f1")
	if m.ActiveScreen() != ScreenManuel {
		t.Fatalf("H235: ScreenManuel attendu, obtenu %s", m.ActiveScreen())
	}
	topView := m.ViewString()
	if strings.Contains(topView, "### ") {
		t.Fatalf("H235: le manuel doit être mis en forme (pas de ### brut), reçu:\n%s", topView)
	}
	m.HandleKey("pgdown")
	scrolledView := m.ViewString()
	if scrolledView == topView {
		t.Fatal("H235: pgdown dans le manuel doit faire défiler le texte")
	}
}

func TestPariteH236FormulaireParametresEtProjets(t *testing.T) {
	tmp := t.TempDir()
	if err := os.MkdirAll(filepath.Join(tmp, "config"), 0o755); err != nil {
		t.Fatalf("mkdir config: %v", err)
	}
	yamlContent := "projects:\n  - name: \"zeta\"\n  - name: 'alpha'\n  - name: beta\n"
	if err := os.WriteFile(filepath.Join(tmp, "config", "projects.yaml"), []byte(yamlContent), 0o600); err != nil {
		t.Fatalf("write projects.yaml: %v", err)
	}
	gotProjs := Projets(tmp)
	if !slices.Equal(gotProjs, []string{"zeta", "alpha", "beta"}) {
		t.Fatalf("H236: Projets doit préserver l'ordre et retirer les guillemets, obtenu %v", gotProjs)
	}

	root := repoRoot(t)
	m, err := NewConsoleModel(ConsoleOptions{
		Racine:            root,
		BaseSessions:      t.TempDir(),
		LanceurPlateforme: makePlatformLanceurA("pause", nil),
	})
	if err != nil {
		t.Fatalf("NewConsoleModel: %v", err)
	}
	if c := m.Init(); c != nil {
		m.Update(c())
	}
	for i := 0; i < 12; i++ {
		if strings.Contains(m.ViewString(), "> Toutes les commandes") {
			break
		}
		m.HandleKey("down")
	}
	m.HandleKey("enter")
	m.HandleKey("/")
	for _, r := range "day0-remove-project" {
		m.HandleKey(string(r))
	}
	m.HandleKey("enter")
	m.HandleKey("enter")
	viewParam := m.ViewString()
	if !strings.Contains(viewParam, "Paramètres") {
		t.Fatalf("H236: une commande avec paramètre obligatoire doit ouvrir le formulaire de paramètres, reçu:\n%s", viewParam)
	}
	m.HandleKey("esc")
	if m.ActiveScreen() != ScreenCommandes || len(m.ExecutedPlans()) != 0 {
		t.Fatalf("H236: Échap dans le formulaire doit revenir aux commandes sans rien lancer (screen=%s, plans=%d)", m.ActiveScreen(), len(m.ExecutedPlans()))
	}
}

func TestPariteH237EntreeConsoleDejaDansLaConsole(t *testing.T) {
	root := repoRoot(t)
	m, err := NewConsoleModel(ConsoleOptions{
		Racine:            root,
		BaseSessions:      t.TempDir(),
		LanceurPlateforme: makePlatformLanceurA("pause", nil),
		ExecuterCommande: func(plan PlanLancement) (ResultatExecution, error) {
			return ResultatExecution{Code: 0}, nil
		},
	})
	if err != nil {
		t.Fatalf("NewConsoleModel: %v", err)
	}
	if c := m.Init(); c != nil {
		m.Update(c())
	}
	for i := 0; i < 12; i++ {
		if strings.Contains(m.ViewString(), "> Toutes les commandes") {
			break
		}
		m.HandleKey("down")
	}
	m.HandleKey("enter")
	m.HandleKey("/")
	for _, r := range "console" {
		m.HandleKey(string(r))
	}
	m.HandleKey("enter")
	for i := 0; i < 15; i++ {
		if strings.Contains(m.ViewString(), "> console —") {
			break
		}
		m.HandleKey("down")
	}
	if !strings.Contains(m.ViewString(), "> console —") {
		t.Fatalf("H237: impossible de sélectionner l'entrée console:\n%s", m.ViewString())
	}
	m.HandleKey("enter")
	if len(m.ExecutedPlans()) != 0 {
		t.Fatalf("H237: l'entrée console ne doit pas être lancée depuis la console, plans=%d", len(m.ExecutedPlans()))
	}
	if m.ActiveScreen() != ScreenCommandes {
		t.Fatalf("H237: doit rester sur ScreenCommandes, obtenu %s", m.ActiveScreen())
	}
	if !strings.Contains(strings.ToLower(m.ViewString()), "déjà dans la console") {
		t.Fatalf("H237: doit afficher le message 'déjà dans la console', reçu:\n%s", m.ViewString())
	}
}
