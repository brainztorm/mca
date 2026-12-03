package console

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// ScreenKind identifie l'écran actif de la console Bubble Tea v2 (C-079).
type ScreenKind string

const (
	ScreenAccueil      ScreenKind = "accueil"
	ScreenCommandes    ScreenKind = "commandes"
	ScreenManuel       ScreenKind = "manuel"
	ScreenTickets      ScreenKind = "tickets"
	ScreenTicket       ScreenKind = "ticket"
	ScreenConfirmation ScreenKind = "confirmation"
	ScreenExecution    ScreenKind = "execution"
	ScreenHistorique   ScreenKind = "historique"
)

const MessageCtrlCIci = "Rien n'est en cours à interrompre ici. Appuyez sur q pour quitter la console."

// TacheFond représente l'état d'une tâche de fond (ex. suivi ou relevé) préservé pendant une suspension du terminal (C-079).
type TacheFond struct {
	ID      string
	Libelle string
	Etat    string // "en_cours" | "termine" | "interrompu"
	Details []string
}

// CommandExecMsg est envoyé à la fin d'une exécution (directe ou suspendue via tea.ExecProcess).
type CommandExecMsg struct {
	Plan     PlanLancement
	Resultat ResultatExecution
	Err      error
}

// ConsoleOptions injecte les dépendances de la TUI (réelles ou factices pour les tests C-079).
type ConsoleOptions struct {
	Racine             string
	BaseSessions       string
	MontrerMotsDePasse bool
	Ouvreur            func(url string) error
	RelevePlateforme   func(travail bool) map[string]any
	LanceurPlateforme  LanceurScript
	ExecuterCommande   func(plan PlanLancement) (ResultatExecution, error)
	SuspendreCommande  func(plan PlanLancement) tea.Cmd
}

// ConsoleModel implémente `tea.Model` (Bubble Tea v2) pour la console MCA.
type ConsoleModel struct {
	Racine             string
	BaseSessions       string
	MontrerMotsDePasse bool
	Ouvreur            func(url string) error
	RelevePlateforme   func(travail bool) map[string]any
	LanceurPlateforme  LanceurScript
	ExecuterCommande   func(plan PlanLancement) (ResultatExecution, error)
	SuspendreCommande  func(plan PlanLancement) tea.Cmd

	TexteManuel string
	LignesIndex map[string]LigneIndex
	Commandes   []Commande
	Historique  *Historique
	EtatPlat    map[string]any

	stack        []ScreenKind
	width        int
	height       int
	notification string
	quitting     bool

	// Accueil
	gestesVisibles    []string
	accueilIdx        int
	accueilScroll     int
	accueilCleCurseur string
	accueilLoading    bool
	dejaReleve        bool

	// Panneau d'exploitation (H229)
	panelGeste       string
	panelTitre       string
	panelQuestion    string
	panelChoix       [2]string
	panelChoiceIdx   int
	panelScroll      int
	panelWorkPending bool
	panelParagraphs  []string
	panelComplement  []string
	panelOnAccept    func(m *ConsoleModel) tea.Cmd

	// Commandes / Manuel / Formulaire paramètres (H234-H237)
	cmdFilterMode bool
	cmdFilter     string
	cmdIdx        int
	manuelAncre   string
	manuelTexte   string
	manuelScroll  int
	paramCmd      *Commande
	paramRang     int
	paramValeurs  map[string]string
	paramOptions  [][]string
	paramOptIdx   int
	paramSaisie   string
	paramError    string

	// Tickets (H243-H244)
	ticketsSansIssues bool
	ticketOuvertNum   int
	ticketsByCol      map[string][]Ticket
	ticketColIdx      int // 0=present, 1=future, 2=past
	ticketRowIdx      [3]int
	ticketFilterOn    bool
	ticketFilter      string
	activeTicket      *Ticket
	ticketFileIdx     int
	ticketInBody      bool
	ticketScroll      int

	// Confirmation
	pendingCmd       *Commande
	pendingConfirm   Confirmation
	confirmChoiceIdx int // 0=Oui, 1=Non
	confirmTypedWord string
	confirmError     string
	confirmOnAccept  func(m *ConsoleModel) tea.Cmd

	// Exécution & tâches de fond (C-079, H230, H238-H242)
	execPlan            *PlanLancement
	execRunning         bool
	execSuspended       bool
	execAnnonce         string
	execSuite           func(m *ConsoleModel) tea.Cmd
	execOutput          []string
	execResult          *ResultatExecution
	execActive          *Execution
	execStreamCh        chan tea.Msg
	execStart           time.Time
	execFollow          bool
	execScroll          int
	execNewLines        int
	execActivity        string
	execEtat            string
	execQuestion        string
	execQuestionPour    string
	execQuestionIdx     int
	execSortieConfirmee string
	executedPlans       []PlanLancement
	openedURLs          []string
	muBg                sync.Mutex
	backgroundTasks     map[string]*TacheFond
}

var (
	styleTitle    = lipgloss.NewStyle().Bold(true)
	styleActive   = lipgloss.NewStyle().Bold(true).Reverse(true)
	styleDisabled = lipgloss.NewStyle().Faint(true)
	styleFooter   = lipgloss.NewStyle().Faint(true)
	styleWarning  = lipgloss.NewStyle().Bold(true)
)

// NewConsoleModel charge catalogue filtré et manuel et initialise l'écran Accueil sans bloquer sur le relevé (H227).
func NewConsoleModel(opts ConsoleOptions) (*ConsoleModel, error) {
	racine := opts.Racine
	if racine == "" {
		racine = RacineParDefaut()
	}
	baseSessions := opts.BaseSessions
	if baseSessions == "" {
		baseSessions = os.Getenv("MCA_CONSOLE_SESSIONS")
		if baseSessions == "" {
			baseSessions = BaseSessionsDefaut
		}
	}
	txtManuel, err := LireManuel(CheminManuelDefaut(racine))
	if err != nil {
		return nil, err
	}
	idxMap := map[string]LigneIndex{}
	for _, l := range LireIndex(txtManuel) {
		idxMap[l.Cellule] = l
	}
	cmds, err := ChargerCatalogue(CheminCatalogueDefaut(racine))
	if err != nil {
		return nil, err
	}
	ouvreur := opts.Ouvreur
	if ouvreur == nil {
		ouvreur = OuvrirAvecOpen
	}
	m := &ConsoleModel{
		Racine:             racine,
		BaseSessions:       baseSessions,
		MontrerMotsDePasse: opts.MontrerMotsDePasse,
		Ouvreur:            ouvreur,
		RelevePlateforme:   opts.RelevePlateforme,
		LanceurPlateforme:  opts.LanceurPlateforme,
		ExecuterCommande:   opts.ExecuterCommande,
		SuspendreCommande:  opts.SuspendreCommande,
		TexteManuel:        txtManuel,
		LignesIndex:        idxMap,
		Commandes:          cmds,
		Historique:         NewHistorique(baseSessions),
		stack:              []ScreenKind{ScreenAccueil},
		width:              100,
		height:             32,
		accueilLoading:     opts.RelevePlateforme != nil || opts.LanceurPlateforme != nil,
		backgroundTasks:    map[string]*TacheFond{},
	}
	m.refreshGestes()
	m.placerCurseur()
	return m, nil
}

func (m *ConsoleModel) refreshGestes() {
	var vis []string
	for _, g := range GestesOrdre {
		if GesteVisible(g, m.EtatPlat) {
			vis = append(vis, g)
		}
	}
	if len(vis) == 0 {
		vis = append([]string(nil), GestesToujours...)
	}
	m.gestesVisibles = vis
	if m.accueilIdx >= len(m.gestesVisibles) {
		m.accueilIdx = 0
	}
}

// GesteEstActif indique si le geste cle est actif (non verrouillé/grisé) dans l'état courant.
func (m *ConsoleModel) GesteEstActif(cle string) bool {
	return slices.Contains(GestesActifs(m.EtatPlat), cle)
}

// ActiveScreen retourne l'écran au sommet de la pile.
func (m *ConsoleModel) ActiveScreen() ScreenKind {
	if len(m.stack) == 0 {
		return ScreenAccueil
	}
	return m.stack[len(m.stack)-1]
}

func (m *ConsoleModel) pushScreen(s ScreenKind) {
	m.stack = append(m.stack, s)
}

func (m *ConsoleModel) popScreen() {
	if len(m.stack) > 1 {
		m.stack = m.stack[:len(m.stack)-1]
	}
}

// RegisterBackgroundTask enregistre ou met à jour une tâche de fond (préservée lors d'une suspension terminal).
func (m *ConsoleModel) RegisterBackgroundTask(id, libelle, etat string) {
	m.muBg.Lock()
	defer m.muBg.Unlock()
	m.backgroundTasks[id] = &TacheFond{ID: id, Libelle: libelle, Etat: etat}
}

// BackgroundTaskState retourne l'état courant d'une tâche de fond.
func (m *ConsoleModel) BackgroundTaskState(id string) (TacheFond, bool) {
	m.muBg.Lock()
	defer m.muBg.Unlock()
	t, ok := m.backgroundTasks[id]
	if !ok {
		return TacheFond{}, false
	}
	return *t, true
}

// ExecutedPlans renvoie les commandes effectivement lancées (vide si refusées).
func (m *ConsoleModel) ExecutedPlans() []PlanLancement {
	return append([]PlanLancement(nil), m.executedPlans...)
}

// OpenedURLs renvoie les URLs ouvertes via l'ouvreur.
func (m *ConsoleModel) OpenedURLs() []string {
	return append([]string(nil), m.openedURLs...)
}

// Init implémente tea.Model : lance le relevé d'accueil en fil de fond (H227).
func (m *ConsoleModel) Init() tea.Cmd {
	return m.releverAccueilCmd()
}

// Update implémente tea.Model (Bubble Tea v2).
func (m *ConsoleModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.assurerAccueilVisible()
		return m, nil
	case platformStateMsg:
		if msg.apply != nil {
			msg.apply(m)
		}
		return m, nil
	case panelWorkMsg:
		if msg.apply != nil {
			msg.apply(m)
		}
		return m, nil
	case execLineMsg:
		m.recevoirLigneExec(msg.ligne)
		if m.execRunning && m.execStreamCh != nil {
			return m, waitExecStreamCmd(m.execStreamCh)
		}
		return m, nil
	case execTickMsg:
		if m.execRunning && m.ActiveScreen() == ScreenExecution {
			return m, execTickCmd()
		}
		return m, nil
	case CommandExecMsg:
		return m, m.finaliserExecution(msg.Plan, msg.Resultat, msg.Err)
	case tea.KeyPressMsg:
		return m, m.HandleKey(msg.String())
	}
	return m, nil
}

// HandleKey traite une séquence clavier (utilisable en Bubble Tea v2 ou en pilotage direct C-079).
func (m *ConsoleModel) HandleKey(key string) tea.Cmd {
	m.notification = ""
	scr := m.ActiveScreen()

	// Mode saisie de filtre, mot de confirmation ou paramètre texte : ne pas intercepter 'q'.
	if scr == ScreenCommandes && m.cmdFilterMode {
		return m.handleCommandesFilterKey(key)
	}
	if scr == ScreenTickets && m.ticketFilterOn {
		return m.handleTicketsFilterKey(key)
	}
	if scr == ScreenConfirmation && m.pendingConfirm.Mot != "" {
		return m.handleConfirmWordKey(key)
	}
	if scr == ScreenParametres && m.paramCmd != nil && m.paramRang < len(m.paramOptions) && m.paramOptions[m.paramRang] == nil && key != "ctrl+q" && key != "ctrl+c" {
		return m.handleParametresKey(key)
	}

	if key == "ctrl+q" || key == "q" {
		if scr == ScreenExecution && m.execRunning {
			m.poserQuestionSortieExec("app")
			return nil
		}
		m.quitting = true
		return tea.Quit
	}
	if key == "ctrl+c" {
		if scr == ScreenExecution {
			return m.handleExecutionKey("ctrl+c")
		}
		m.notification = MessageCtrlCIci
		return nil
	}

	switch scr {
	case ScreenAccueil:
		return m.handleAccueilKey(key)
	case ScreenPanneau:
		return m.handlePanneauKey(key)
	case ScreenCommandes:
		return m.handleCommandesKey(key)
	case ScreenParametres:
		return m.handleParametresKey(key)
	case ScreenManuel:
		return m.handleManuelKey(key)
	case ScreenTickets:
		return m.handleTicketsKey(key)
	case ScreenTicket:
		return m.handleTicketKey(key)
	case ScreenConfirmation:
		return m.handleConfirmYesNoKey(key)
	case ScreenExecution:
		return m.handleExecutionKey(key)
	case ScreenHistorique:
		if key == "esc" {
			m.popScreen()
		}
		return nil
	}
	return nil
}

func (m *ConsoleModel) ouvrirManuelGeste(geste string) {
	m.manuelScroll = 0
	if cmdID, ok := CommandeDuGeste[geste]; ok {
		for _, c := range m.Commandes {
			if c.ID == cmdID {
				m.manuelAncre = c.Ancre
				m.manuelTexte = Paragraphe(m.TexteManuel, c.Ancre)
				if m.manuelTexte == "" {
					m.manuelTexte = c.Index
				}
				m.pushScreen(ScreenManuel)
				return
			}
		}
	}
	m.manuelAncre = "manuel"
	m.manuelTexte = m.TexteManuel
	m.pushScreen(ScreenManuel)
}

func (m *ConsoleModel) handleAccueilKey(key string) tea.Cmd {
	switch key {
	case "esc":
		m.notification = MessageDejaAccueil
	case "up", "k":
		m.deplacerAccueilActif(-1)
	case "down", "j":
		m.deplacerAccueilActif(1)
	case "h":
		m.pushScreen(ScreenHistorique)
	case "f1":
		geste := ""
		if m.accueilIdx >= 0 && m.accueilIdx < len(m.gestesVisibles) {
			geste = m.gestesVisibles[m.accueilIdx]
		}
		m.ouvrirManuelGeste(geste)
	case "enter":
		if m.accueilIdx < 0 || m.accueilIdx >= len(m.gestesVisibles) {
			return nil
		}
		geste := m.gestesVisibles[m.accueilIdx]
		if !m.GesteEstActif(geste) {
			if geste == "desinstaller" && EstEnTest(m.EtatPlat) {
				m.notification = "Désinstaller est verrouillé pendant un test en cours."
			} else {
				m.notification = "Ce geste n'est pas disponible dans l'état actuel de la plateforme."
			}
			return nil
		}
		switch geste {
		case "commandes":
			m.pushScreen(ScreenCommandes)
		case "tickets":
			m.ticketOuvertNum = 0
			m.rechargerTickets(0)
			m.pushScreen(ScreenTickets)
		case "quitter":
			m.quitting = true
			return tea.Quit
		default:
			if _, ok := CommandeDuGeste[geste]; ok {
				return m.ouvrirPanneauGeste(geste)
			}
		}
	}
	return nil
}

func (m *ConsoleModel) filteredCommandes() []Commande {
	return m.filteredCommandesGrouped()
}

func (m *ConsoleModel) handleCommandesFilterKey(key string) tea.Cmd {
	switch key {
	case "esc":
		m.cmdFilterMode = false
		m.cmdFilter = ""
		m.cmdIdx = 0
	case "enter":
		m.cmdFilterMode = false
	case "backspace":
		if len(m.cmdFilter) > 0 {
			r := []rune(m.cmdFilter)
			m.cmdFilter = string(r[:len(r)-1])
			m.cmdIdx = 0
		}
	case "space":
		m.cmdFilter += " "
		m.cmdIdx = 0
	default:
		if len([]rune(key)) == 1 {
			m.cmdFilter += key
			m.cmdIdx = 0
		}
	}
	return nil
}

func (m *ConsoleModel) handleCommandesKey(key string) tea.Cmd {
	cmds := m.filteredCommandes()
	if m.cmdIdx >= len(cmds) && len(cmds) > 0 {
		m.cmdIdx = len(cmds) - 1
	}
	switch key {
	case "esc":
		if m.cmdFilter != "" {
			m.cmdFilter = ""
			m.cmdIdx = 0
		} else {
			m.popScreen()
		}
	case "/":
		m.cmdFilterMode = true
	case "h":
		m.pushScreen(ScreenHistorique)
	case "f1":
		if m.cmdIdx >= 0 && m.cmdIdx < len(cmds) {
			c := cmds[m.cmdIdx]
			m.manuelAncre = c.Ancre
			m.manuelScroll = 0
			m.manuelTexte = Paragraphe(m.TexteManuel, c.Ancre)
			if m.manuelTexte == "" {
				m.manuelTexte = c.Index
			}
			m.pushScreen(ScreenManuel)
		}
	case "up", "k":
		if m.cmdIdx > 0 {
			m.cmdIdx--
		}
	case "down", "j":
		if m.cmdIdx+1 < len(cmds) {
			m.cmdIdx++
		}
	case "enter":
		if m.cmdIdx >= 0 && m.cmdIdx < len(cmds) {
			c := cmds[m.cmdIdx]
			if c.ID == CommandeConsole {
				m.notification = MessageDejaDansLaConsole
				return nil
			}
			if !c.Lancable {
				m.notification = MessageNonLancable
				return nil
			}
			if len(c.Parametres) > 0 {
				m.ouvrirFormulaireParametres(c)
				return nil
			}
			return m.startCommandFlow(c, nil)
		}
	}
	return nil
}

func (m *ConsoleModel) startCommandFlow(cmd Commande, valeurs map[string]string) tea.Cmd {
	if cmd.ID == CommandeConsole {
		m.notification = MessageDejaDansLaConsole
		return nil
	}
	if !cmd.Lancable {
		m.notification = MessageNonLancable
		return nil
	}
	conf, err := ConfirmationCommande(cmd, valeurs)
	if err != nil {
		m.notification = err.Error()
		return nil
	}
	if conf.Mode == "oui_non" || conf.Mode == "mot" {
		cCopy := cmd
		valsCopy := make(map[string]string, len(valeurs))
		for k, v := range valeurs {
			valsCopy[k] = v
		}
		m.pendingCmd = &cCopy
		m.pendingConfirm = conf
		m.confirmChoiceIdx = 1 // Non par défaut (sûreté)
		m.confirmTypedWord = ""
		m.confirmError = ""
		m.confirmOnAccept = func(mod *ConsoleModel) tea.Cmd {
			return mod.launchCommand(cCopy, valsCopy)
		}
		m.pushScreen(ScreenConfirmation)
		return nil
	}
	return m.launchCommand(cmd, valeurs)
}

func (m *ConsoleModel) handleConfirmYesNoKey(key string) tea.Cmd {
	switch key {
	case "esc", "n":
		// Refus : aucune commande n'est lancée (C-074, C-079).
		m.pendingCmd = nil
		m.confirmOnAccept = nil
		m.popScreen()
		m.notification = "Action annulée."
	case "o":
		cb := m.confirmOnAccept
		m.pendingCmd = nil
		m.confirmOnAccept = nil
		m.popScreen()
		if cb != nil {
			return cb(m)
		}
	case "left":
		m.confirmChoiceIdx = 0
	case "right":
		m.confirmChoiceIdx = 1
	case "enter":
		if m.confirmChoiceIdx == 0 {
			cb := m.confirmOnAccept
			m.pendingCmd = nil
			m.confirmOnAccept = nil
			m.popScreen()
			if cb != nil {
				return cb(m)
			}
		} else {
			m.pendingCmd = nil
			m.confirmOnAccept = nil
			m.popScreen()
			m.notification = "Action annulée."
		}
	}
	return nil
}

func (m *ConsoleModel) handleConfirmWordKey(key string) tea.Cmd {
	switch key {
	case "esc":
		m.pendingCmd = nil
		m.confirmOnAccept = nil
		m.confirmTypedWord = ""
		m.confirmError = ""
		m.popScreen()
		m.notification = "Action annulée."
	case "backspace":
		if len(m.confirmTypedWord) > 0 {
			r := []rune(m.confirmTypedWord)
			m.confirmTypedWord = string(r[:len(r)-1])
		}
	case "enter":
		if strings.TrimSpace(m.confirmTypedWord) == m.pendingConfirm.Mot {
			cb := m.confirmOnAccept
			m.pendingCmd = nil
			m.confirmOnAccept = nil
			m.confirmTypedWord = ""
			m.confirmError = ""
			m.popScreen()
			if cb != nil {
				return cb(m)
			}
		} else {
			m.confirmError = fmt.Sprintf("Tapez exactement « %s » pour confirmer.", m.pendingConfirm.Mot)
		}
	default:
		if len([]rune(key)) == 1 {
			m.confirmTypedWord += key
			m.confirmError = ""
		}
	}
	return nil
}

func (m *ConsoleModel) launchCommand(cmd Commande, valeurs map[string]string) tea.Cmd {
	plan, err := PreparerLancement(cmd, valeurs, m.BaseSessions, nil)
	if err != nil {
		m.notification = "Lancement refusé : " + err.Error()
		return nil
	}
	return m.launchPreparedPlan(plan, "", nil)
}

func (m *ConsoleModel) launchPreparedPlan(plan PlanLancement, annonce string, suite func(*ConsoleModel) tea.Cmd) tea.Cmd {
	if slices.Contains(plan.Argv, "--oui") || slices.Contains(plan.Argv, "--yes") {
		m.notification = "« --oui » / « --yes » refusé : la console ne répond jamais à la place de l'utilisateur"
		return nil
	}
	m.executedPlans = append(m.executedPlans, plan)
	pCopy := plan
	m.execPlan = &pCopy
	m.execRunning = true
	m.execSuspended = false
	m.execAnnonce = annonce
	m.execSuite = suite
	m.execOutput = nil
	m.execActive = nil
	m.execStreamCh = nil
	m.execStart = time.Now()
	m.execFollow = true
	m.execScroll = 0
	m.execNewLines = 0
	m.execActivity = ""
	m.execEtat = "en cours"
	m.execQuestion = ""
	m.execQuestionPour = ""
	m.execQuestionIdx = 1
	m.execSortieConfirmee = ""
	if annonce != "" {
		m.ecrireLocalExec(annonce, "⚠")
	}
	m.execResult = nil
	m.pushScreen(ScreenExecution)

	// Si la commande pose ses propres questions (confirmation/saisie), suspendre le terminal via tea.Exec (H241)
	// tout en préservant l'état de toutes les tâches de fond (C-079) et en résolvant vers le binaire Go.
	if plan.Commande.ConfirmationInterne || plan.Commande.SaisiePossible {
		m.execSuspended = true
		if m.SuspendreCommande != nil {
			return m.SuspendreCommande(plan)
		}
		if len(plan.Argv) == 0 {
			return m.finaliserExecution(plan, ResultatExecution{}, &ErreurExecution{Message: "commande vide"})
		}
		if _, resErr := ResoudreCommandeGo(m.Racine, plan.Argv); resErr != nil {
			return m.finaliserExecution(plan, ResultatExecution{}, resErr)
		}
		return m.lancerTerminalRendu(plan, annonce)
	}

	if m.ExecuterCommande != nil {
		res, execErr := m.ExecuterCommande(plan)
		for _, l := range res.DernieresLignes {
			m.recevoirLigneExec(l)
		}
		return m.finaliserExecution(plan, res, execErr)
	}

	return m.lancerExecEnDirect(plan)
}

var colonnesTickets = []string{"present", "future", "past"}

func (m *ConsoleModel) filteredTickets(col string) []Ticket {
	all := m.ticketsByCol[col]
	if strings.TrimSpace(m.ticketFilter) == "" {
		return all
	}
	var out []Ticket
	for _, t := range all {
		if CorrespondTicket(t, m.ticketFilter) {
			out = append(out, t)
		}
	}
	return out
}

func (m *ConsoleModel) handleTicketsFilterKey(key string) tea.Cmd {
	switch key {
	case "esc":
		m.ticketFilterOn = false
		m.ticketFilter = ""
		m.ticketRowIdx = [3]int{}
	case "enter":
		m.ticketFilterOn = false
	case "backspace":
		if len(m.ticketFilter) > 0 {
			r := []rune(m.ticketFilter)
			m.ticketFilter = string(r[:len(r)-1])
			m.ticketRowIdx = [3]int{}
		}
	case "space":
		m.ticketFilter += " "
		m.ticketRowIdx = [3]int{}
	default:
		if len([]rune(key)) == 1 {
			m.ticketFilter += key
			m.ticketRowIdx = [3]int{}
		}
	}
	return nil
}

func (m *ConsoleModel) handleTicketsKey(key string) tea.Cmd {
	col := colonnesTickets[m.ticketColIdx]
	items := m.filteredTickets(col)
	switch key {
	case "esc":
		m.popScreen()
	case "/":
		m.ticketFilterOn = true
	case "left":
		m.deplacerColonneTicket(-1)
	case "right":
		m.deplacerColonneTicket(1)
	case "up", "k":
		if m.ticketRowIdx[m.ticketColIdx] > 0 {
			m.ticketRowIdx[m.ticketColIdx]--
		}
	case "down", "j":
		if m.ticketRowIdx[m.ticketColIdx]+1 < len(items) {
			m.ticketRowIdx[m.ticketColIdx]++
		}
	case "enter":
		row := m.ticketRowIdx[m.ticketColIdx]
		if row >= 0 && row < len(items) {
			t := items[row]
			m.ticketOuvertNum = t.Numero
			m.activeTicket = &t
			m.ticketFileIdx = 0
			m.ticketInBody = false
			m.ticketScroll = 0
			m.pushScreen(ScreenTicket)
		}
	}
	return nil
}

func (m *ConsoleModel) handleTicketKey(key string) tea.Cmd {
	if m.activeTicket == nil {
		m.popScreen()
		return nil
	}
	switch key {
	case "esc":
		m.popScreen()
		m.rechargerTickets(m.ticketOuvertNum)
	case "right":
		m.ticketInBody = true
	case "left":
		m.ticketInBody = false
	case "up", "k":
		if m.ticketInBody {
			if m.ticketScroll > 0 {
				m.ticketScroll--
			}
		} else if m.ticketFileIdx > 0 {
			m.ticketFileIdx--
			m.ticketScroll = 0
		}
	case "down", "j":
		if m.ticketInBody {
			m.ticketScroll++
		} else if m.ticketFileIdx+1 < len(m.activeTicket.Fichiers) {
			m.ticketFileIdx++
			m.ticketScroll = 0
		}
	case "pgup":
		m.ticketScroll -= 10
		if m.ticketScroll < 0 {
			m.ticketScroll = 0
		}
	case "pgdown", "space", " ":
		m.ticketScroll += 10
	case "home":
		m.ticketScroll = 0
	case "end":
		m.ticketScroll = 999999
	}
	return nil
}

// ViewString rend le texte complet de l'écran actif (également inspectable par les tests C-079).
func (m *ConsoleModel) ViewString() string {
	var b strings.Builder
	switch m.ActiveScreen() {
	case ScreenAccueil:
		b.WriteString(styleTitle.Render("Console MCA — Accueil") + "\n")
		b.WriteString(TexteIdentite(m.EtatPlat) + "\n")
		b.WriteString(TexteLigneEtat(m.EtatPlat, nil, "") + "\n\n")
		actifs := GestesActifs(m.EtatPlat)
		m.assurerAccueilVisible()
		win := m.hauteurFenetreAccueil()
		start := m.accueilScroll
		if start > len(m.gestesVisibles) {
			start = 0
		}
		end := min(len(m.gestesVisibles), start+win)
		for i := start; i < end; i++ {
			g := m.gestesVisibles[i]
			line := LibelleAccueil(g, m.EtatPlat)
			actif := slices.Contains(actifs, g)
			if !actif {
				line += " [verrouillé]"
			}
			switch {
			case i == m.accueilIdx && actif:
				b.WriteString(styleActive.Render("> "+line) + "\n")
			case i == m.accueilIdx:
				b.WriteString(styleDisabled.Render("> "+line) + "\n")
			case !actif:
				b.WriteString(styleDisabled.Render("  "+line) + "\n")
			default:
				b.WriteString("  " + line + "\n")
			}
		}
		b.WriteString("\n" + styleFooter.Render("↑/↓ choisir · Entrée ouvrir · h Journal · F1 Manuel · q quitter"))

	case ScreenPanneau:
		b.WriteString(styleTitle.Render(m.panelTitre) + "\n\n")
		lines := strings.Split(m.textePanneauComplet(), "\n")
		win := max(8, m.height-10)
		off := m.panelScroll
		if off > max(0, len(lines)-1) {
			off = max(0, len(lines)-1)
		}
		end := min(len(lines), off+win)
		b.WriteString(strings.Join(lines[off:end], "\n") + "\n\n")
		b.WriteString("? " + m.panelQuestion + "\n")
		c0 := m.panelChoix[0] + " (o)"
		c1 := m.panelChoix[1] + " (n)"
		if m.panelChoiceIdx == 0 {
			c0 = styleActive.Render("▶ " + c0)
			c1 = "  " + c1
		} else {
			c0 = "  " + c0
			c1 = styleActive.Render("▶ " + c1)
		}
		b.WriteString(c0 + "   " + c1 + "\n")
		b.WriteString("\n" + styleFooter.Render("←/→ choisir · o "+m.panelChoix[0]+" · n "+m.panelChoix[1]+" · PgUp/PgDn défiler · Entrée valider · Échap annuler"))

	case ScreenCommandes:
		b.WriteString(styleTitle.Render("Commandes MCA") + "\n")
		if m.cmdFilterMode || m.cmdFilter != "" {
			fmt.Fprintf(&b, "Filtre : %s\n", m.cmdFilter)
		}
		b.WriteString("\n")
		cmds := m.filteredCommandes()
		if len(cmds) == 0 {
			b.WriteString("  (aucune commande ne correspond au filtre)\n")
		} else {
			if m.cmdIdx >= len(cmds) {
				m.cmdIdx = len(cmds) - 1
			}
			listWin := 8
			if m.height > 36 {
				listWin = min(20, m.height-24)
			}
			start := 0
			if m.cmdIdx >= listWin {
				start = m.cmdIdx - listWin + 1
			}
			end := start + listWin
			if end > len(cmds) {
				end = len(cmds)
			}
			lastFamille := ""
			for i := start; i < end; i++ {
				c := cmds[i]
				fam := strings.SplitN(Famille(c, m.TexteManuel), " : ", 2)[0]
				if fam != "" && fam != lastFamille {
					b.WriteString(styleTitle.Render("["+fam+"]") + "\n")
					lastFamille = fam
				}
				line := fmt.Sprintf("%s — %s", c.ID, c.Index)
				if i == m.cmdIdx {
					b.WriteString(styleActive.Render("> "+line) + "\n")
				} else {
					b.WriteString("  " + line + "\n")
				}
			}
			b.WriteString("\n─── Détail ───\n")
			b.WriteString(m.detailCommandeView(cmds[m.cmdIdx]) + "\n")
		}
		b.WriteString("\n" + styleFooter.Render("/ Filtrer · F1 Manuel · h Journal · Entrée Lancer · Échap retour"))

	case ScreenParametres:
		if m.paramCmd != nil && m.paramRang < len(m.paramCmd.Parametres) {
			b.WriteString(styleTitle.Render("Paramètres — "+m.paramCmd.ID) + "\n")
			b.WriteString("Commande : " + strings.Join(m.paramCmd.Commande, " ") + "\n\n")
			b.WriteString(m.descriptionParametre(m.paramRang) + "\n\n")
			opts := m.paramOptions[m.paramRang]
			if opts != nil {
				for i, opt := range opts {
					label := opt
					if label == "" {
						label = "(aucun : paramètre omis)"
					}
					if i == m.paramOptIdx {
						b.WriteString(styleActive.Render("> "+label) + "\n")
					} else {
						b.WriteString("  " + label + "\n")
					}
				}
			} else {
				fmt.Fprintf(&b, "Saisie : %s\n", m.paramSaisie)
			}
			if m.paramError != "" {
				b.WriteString("\n" + styleWarning.Render(m.paramError) + "\n")
			}
		}
		b.WriteString("\n" + styleFooter.Render("↑/↓ choisir · Entrée valider · Échap annuler (rien n'est lancé)"))

	case ScreenManuel:
		b.WriteString(styleTitle.Render("Manuel — "+m.manuelAncre) + "\n\n")
		rendered := renderMarkdownTerminal(m.manuelTexte)
		lines := strings.Split(rendered, "\n")
		win := max(10, m.height-6)
		off := m.manuelScroll
		if off > max(0, len(lines)-1) {
			off = max(0, len(lines)-1)
		}
		end := min(len(lines), off+win)
		b.WriteString(strings.Join(lines[off:end], "\n") + "\n")
		b.WriteString("\n" + styleFooter.Render("↑/↓ PgUp/PgDn Début/Fin défiler · Échap retour · q quitter"))

	case ScreenTickets:
		b.WriteString(m.renderTicketsView())

	case ScreenTicket:
		b.WriteString(m.renderTicketDetailView())

	case ScreenConfirmation:
		b.WriteString(styleTitle.Render("Confirmation requise") + "\n\n")
		b.WriteString(m.pendingConfirm.Question + "\n\n")
		if m.pendingConfirm.Mot != "" {
			fmt.Fprintf(&b, "Mot attendu : %s\n", m.pendingConfirm.Mot)
			fmt.Fprintf(&b, "Saisi       : %s\n", m.confirmTypedWord)
			if m.confirmError != "" {
				b.WriteString(styleWarning.Render(m.confirmError) + "\n")
			}
			b.WriteString("\n" + styleFooter.Render("Entrée valider · Échap annuler"))
		} else {
			oui := "Oui (o)"
			non := "Non (n)"
			if m.confirmChoiceIdx == 0 {
				oui = styleActive.Render(oui)
			} else {
				non = styleActive.Render(non)
			}
			b.WriteString(oui + "   " + non + "\n")
			b.WriteString("\n" + styleFooter.Render("o Oui · n Non · ←/→ choisir · Entrée valider · Échap annuler"))
		}

	case ScreenExecution:
		b.WriteString(m.renderExecutionView())

	case ScreenHistorique:
		b.WriteString(styleTitle.Render("Journal des commandes") + "\n\n")
		b.WriteString(m.Historique.Texte() + "\n")
		b.WriteString("\n" + styleFooter.Render("Échap retour"))
	}

	if m.notification != "" {
		b.WriteString("\n" + styleWarning.Render(m.notification) + "\n")
	}
	return b.String()
}

// View implémente tea.Model (Bubble Tea v2).
func (m *ConsoleModel) View() tea.View {
	v := tea.NewView(m.ViewString())
	v.AltScreen = true
	return v
}

// RunTUI lance la console interactive Bubble Tea v2.
func fermerGroupeEtReporter(groupe *GroupeReleves, errOut io.Writer, code int) int {
	if groupe == nil {
		return code
	}
	if err := groupe.Fermer(); err != nil {
		if errOut != nil {
			_, _ = fmt.Fprintf(errOut, "Fermeture : %s\n", err.Error())
		}
		return 1
	}
	return code
}

func RunTUI(racine string, sortie, errOut io.Writer) int {
	groupe := NewGroupeReleves()

	lanceurGo := func(argv []string, rac string, delaiS float64) (ResultatProcessus, error) {
		resolved, err := ResoudreCommandeGo(rac, argv)
		if err != nil {
			return ResultatProcessus{}, err
		}
		return groupe.Lancer(resolved, rac, delaiS)
	}

	base := os.Getenv("MCA_CONSOLE_SESSIONS")
	if base == "" {
		base = BaseSessionsDefaut
	}
	presence := PoserPresence(base)
	defer RetirerPresence(presence)

	m, err := NewConsoleModel(ConsoleOptions{
		Racine:             filepath.Clean(racine),
		BaseSessions:       base,
		MontrerMotsDePasse: estTerminalWriter(sortie),
		LanceurPlateforme:  lanceurGo,
		RelevePlateforme: func(travail bool) map[string]any {
			return ReleverPlateforme(racine, travail, lanceurGo, DelaiRelevePlateformeS)
		},
	})
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "Console illisible : %s\n", err.Error())
		return fermerGroupeEtReporter(groupe, errOut, 1)
	}

	// S'il y a un script de touches (tests automatisés C-079 via MCA_CONSOLE_KEYS), jouer sans TTY.
	if keysEnv := os.Getenv("MCA_CONSOLE_KEYS"); keysEnv != "" {
		if initCmd := m.Init(); initCmd != nil {
			m.Update(initCmd())
		}
		for _, k := range strings.Split(keysEnv, ",") {
			k = strings.TrimSpace(k)
			if k == "" {
				continue
			}
			cmd := m.HandleKey(k)
			if cmd != nil && m.ActiveScreen() != ScreenExecution && !m.quitting {
				msg := cmd()
				switch msg.(type) {
				case platformStateMsg, panelWorkMsg:
					m.Update(msg)
				}
			}
			if m.quitting {
				break
			}
		}
		_, _ = fmt.Fprintf(sortie, "SCREEN=%s\n%s\n", m.ActiveScreen(), m.ViewString())
		return fermerGroupeEtReporter(groupe, errOut, 0)
	}

	p := tea.NewProgram(m)
	code := 0
	if _, err := p.Run(); err != nil {
		_, _ = fmt.Fprintf(errOut, "Erreur d'écran : %s\n", err.Error())
		code = 1
	}
	return fermerGroupeEtReporter(groupe, errOut, code)
}
