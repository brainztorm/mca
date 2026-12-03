package console

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"golang.org/x/term"
)

// -----------------------------------------------------------------------------
// H238 & H239 — Messages de flux en direct, chrono et interruption effective
// -----------------------------------------------------------------------------

type execLineMsg struct {
	ligne string
}

type execTickMsg struct{}

func waitExecStreamCmd(ch <-chan tea.Msg) tea.Cmd {
	if ch == nil {
		return nil
	}
	return func() tea.Msg {
		msg, ok := <-ch
		if !ok {
			return nil
		}
		return msg
	}
}

func execTickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg {
		return execTickMsg{}
	})
}

func formaterChrono(secondes float64) string {
	s := max(0, int(secondes))
	if s < 60 {
		return fmt.Sprintf("%d s", s)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

func (m *ConsoleModel) lancerExecEnDirect(plan PlanLancement) tea.Cmd {
	ex := NewExecution(DelaiTermS)
	m.execActive = ex
	ch := make(chan tea.Msg, 256)
	m.execStreamCh = ch
	racine := m.Racine
	go func() {
		defer close(ch)
		res, execErr := Executer(plan.Argv, racine, plan.EnvSup, func(ligne string) {
			ch <- execLineMsg{ligne: ligne}
		}, plan.Journal, ex)
		ch <- CommandExecMsg{Plan: plan, Resultat: res, Err: execErr}
	}()
	return tea.Batch(waitExecStreamCmd(ch), execTickCmd())
}

func (m *ConsoleModel) recevoirLigneExec(ligne string) {
	m.execOutput = append(m.execOutput, ligne)
	if !m.execFollow {
		m.execNewLines++
	}
}

func (m *ConsoleModel) ecrireLocalExec(texte, symbole string) {
	ligne := fmt.Sprintf("%s  %s %s", time.Now().Format("15:04:05"), symbole, texte)
	m.recevoirLigneExec(ligne)
}

func (m *ConsoleModel) interrompreExecution() {
	if m.execActive != nil {
		m.execActive.Interrompre()
	}
}

func (m *ConsoleModel) poserQuestionSortieExec(pour string) {
	suite := "revenir"
	if pour == "app" {
		suite = "quitter la console"
	}
	m.execQuestion = fmt.Sprintf("Interrompre la commande et %s ? (o/n)", suite)
	m.execQuestionPour = pour
	m.execQuestionIdx = 1 // Non présélectionné
}

func (m *ConsoleModel) hauteurFenetreExec() int {
	h := m.height - 10
	if h < 8 {
		h = 8
	}
	return h
}

func (m *ConsoleModel) handleExecutionKey(key string) tea.Cmd {
	if m.execQuestion != "" {
		switch key {
		case "esc", "n":
			m.execQuestion = ""
			m.execQuestionPour = ""
			m.execQuestionIdx = 1
		case "left", "right", "tab":
			m.execQuestionIdx = 1 - m.execQuestionIdx
		case "o":
			pour := m.execQuestionPour
			m.execQuestion = ""
			m.execQuestionPour = ""
			m.execQuestionIdx = 1
			if m.execRunning {
				m.execSortieConfirmee = pour
				m.interrompreExecution()
				m.execActivity = "Interruption demandée…"
			}
		case "enter":
			idx := m.execQuestionIdx
			pour := m.execQuestionPour
			m.execQuestion = ""
			m.execQuestionPour = ""
			m.execQuestionIdx = 1
			if idx == 0 && m.execRunning {
				m.execSortieConfirmee = pour
				m.interrompreExecution()
				m.execActivity = "Interruption demandée…"
			}
		}
		return nil
	}

	switch key {
	case "ctrl+c":
		if !m.execRunning || (m.execPlan != nil && m.execPlan.Commande.SaisiePossible) {
			m.execActivity = "Aucune commande en cours : rien à interrompre."
			return nil
		}
		m.interrompreExecution()
		m.execActivity = "Interruption demandée…"
		return nil
	case "esc":
		if m.execRunning {
			m.poserQuestionSortieExec("ecran")
			return nil
		}
		m.popScreen()
		return nil
	case "up", "k":
		if m.execFollow {
			win := m.hauteurFenetreExec()
			m.execScroll = max(0, len(m.execOutput)-win)
			m.execFollow = false
		}
		if m.execScroll > 0 {
			m.execScroll--
		}
	case "pgup":
		win := m.hauteurFenetreExec()
		if m.execFollow {
			m.execScroll = max(0, len(m.execOutput)-win)
			m.execFollow = false
		}
		m.execScroll = max(0, m.execScroll-win)
	case "home":
		m.execFollow = false
		m.execScroll = 0
	case "down", "j":
		if !m.execFollow {
			win := m.hauteurFenetreExec()
			maxOff := max(0, len(m.execOutput)-win)
			if m.execScroll+1 >= maxOff {
				m.execScroll = maxOff
				m.execFollow = true
				m.execNewLines = 0
			} else {
				m.execScroll++
			}
		}
	case "pgdown":
		if !m.execFollow {
			win := m.hauteurFenetreExec()
			maxOff := max(0, len(m.execOutput)-win)
			if m.execScroll+win >= maxOff {
				m.execScroll = maxOff
				m.execFollow = true
				m.execNewLines = 0
			} else {
				m.execScroll += win
			}
		}
	case "end":
		m.execFollow = true
		m.execNewLines = 0
	}
	return nil
}

// -----------------------------------------------------------------------------
// H241 — Terminal rendu à la commande via tea.ExecCommand + ExecuterTerminal
// -----------------------------------------------------------------------------

type terminalExecCmd struct {
	plan    PlanLancement
	racine  string
	annonce string
	stdin   io.Reader
	stdout  io.Writer
	stderr  io.Writer
	res     ResultatExecution
	err     error
}

func (c *terminalExecCmd) SetStdin(r io.Reader)  { c.stdin = r }
func (c *terminalExecCmd) SetStdout(w io.Writer) { c.stdout = w }
func (c *terminalExecCmd) SetStderr(w io.Writer) { c.stderr = w }

func (c *terminalExecCmd) Run() error {
	if slices.Contains(c.plan.Argv, "--oui") || slices.Contains(c.plan.Argv, "--yes") {
		c.err = &ErreurExecution{Message: "« --oui » / « --yes » refusé : la console ne répond jamais à la place de l'utilisateur"}
		return c.err
	}
	if err := VerifierEnvSup(c.plan.EnvSup, c.plan.Argv, ""); err != nil {
		c.err = err
		return c.err
	}
	debut := time.Now()
	if c.plan.Journal != "" {
		if mkErr := os.MkdirAll(filepath.Dir(realpathLike(c.plan.Journal)), 0o755); mkErr == nil {
			if f, oErr := os.OpenFile(c.plan.Journal, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); oErr == nil {
				_, _ = fmt.Fprintf(f, "[console] commande lancée dans le terminal : %s\n", strings.Join(c.plan.Argv, " "))
				_ = f.Close()
			}
		}
	}
	out := c.stdout
	if out == nil {
		out = os.Stdout
	}
	_, _ = fmt.Fprintf(out, "\n== MCA : %s ==\n", strings.Join(c.plan.Argv, " "))
	if c.annonce != "" {
		_, _ = fmt.Fprintf(out, "%s\n", c.annonce)
	}
	res, err := ExecuterTerminal(c.plan.Argv, c.racine, c.plan.EnvSup, c.plan.Journal, out)
	if err != nil {
		c.err = err
		c.res = ResultatExecution{Code: 127, DureeS: time.Since(debut).Seconds()}
		return err
	}
	res.DureeS = time.Since(debut).Seconds()
	c.res = res
	_, _ = fmt.Fprintf(out, "\n== Terminé (code %d). Entrée pour revenir à la console. ==\n", res.Code)
	if inFile, ok := c.stdin.(*os.File); ok && term.IsTerminal(int(inFile.Fd())) {
		_, _ = bufio.NewReader(inFile).ReadString('\n')
	}
	return nil
}

func (m *ConsoleModel) lancerTerminalRendu(plan PlanLancement, annonce string) tea.Cmd {
	tcmd := &terminalExecCmd{
		plan:    plan,
		racine:  m.Racine,
		annonce: annonce,
	}
	return tea.Exec(tcmd, func(err error) tea.Msg {
		if err != nil && tcmd.err == nil {
			tcmd.err = err
		}
		return CommandExecMsg{Plan: plan, Resultat: tcmd.res, Err: tcmd.err}
	})
}

// -----------------------------------------------------------------------------
// H241 & H242 — Finalisation commune (bilan, code 127, historique sur disque)
// -----------------------------------------------------------------------------

func (m *ConsoleModel) finaliserExecution(plan PlanLancement, res ResultatExecution, execErr error) tea.Cmd {
	etaitSuspendu := m.execSuspended
	m.execRunning = false
	m.execSuspended = false
	m.execActive = nil
	m.execStreamCh = nil
	m.execQuestion = ""
	m.execQuestionPour = ""
	m.execActivity = ""

	if etaitSuspendu && execErr == nil {
		if len(res.DernieresLignes) > 0 {
			m.ecrireLocalExec(
				fmt.Sprintf("Fin de la sortie du script (%d dernières lignes ; journal complet dans %s) :", len(res.DernieresLignes), plan.Journal),
				"–",
			)
			for _, l := range res.DernieresLignes {
				m.recevoirLigneExec(l)
			}
		} else {
			m.ecrireLocalExec("La sortie du script s'est affichée dans le terminal (elle n'est pas recopiée ici).", "–")
		}
	}

	var code int
	var duree float64
	var interrompu bool
	if execErr != nil {
		code = 127
		duree = time.Since(m.execStart).Seconds()
		interrompu = false
		res.Code = code
		res.DureeS = duree
		m.execEtat = fmt.Sprintf("impossible à lancer (%s)", execErr.Error())
		m.ecrireLocalExec(fmt.Sprintf("Défaut : %s. Journal : %s. Échap pour revenir.", execErr.Error(), plan.Journal), "✖")
		m.notification = execErr.Error()
	} else {
		code = res.Code
		duree = res.DureeS
		interrompu = res.Interrompu
		symbole := "✔"
		if interrompu {
			m.execEtat = fmt.Sprintf("interrompu (code %d) en %.1f s", code, duree)
			symbole = "⚠"
		} else {
			m.execEtat = fmt.Sprintf("terminé code %d en %.1f s", code, duree)
			if code != 0 {
				symbole = "✖"
			}
		}
		capEtat := m.execEtat
		if len(capEtat) > 0 {
			capEtat = strings.ToUpper(capEtat[:1]) + capEtat[1:]
		}
		m.ecrireLocalExec(fmt.Sprintf("%s. Journal : %s. Échap pour revenir.", capEtat, plan.Journal), symbole)
	}
	rCopy := res
	m.execResult = &rCopy

	if m.Historique != nil {
		if _, hErr := m.Historique.AjouterAvecErreur(plan.Commande.ID, plan.Argv, code, duree, plan.Journal, nil); hErr != nil {
			m.ecrireLocalExec(fmt.Sprintf("Historique non enregistré sur disque : %s", hErr.Error()), "⚠")
		}
	}

	sortie := m.execSortieConfirmee
	m.execSortieConfirmee = ""
	suite := m.execSuite
	m.execSuite = nil
	if suite != nil && sortie == "" && execErr == nil && code == 0 && !interrompu && m.ActiveScreen() == ScreenExecution {
		m.ecrireLocalExec("Cette commande a réussi : je lance la suite.", "✔")
		m.popScreen()
		return suite(m)
	}
	if sortie == "app" {
		m.quitting = true
		return tea.Quit
	}
	if sortie == "ecran" && m.ActiveScreen() == ScreenExecution {
		m.popScreen()
	}
	return nil
}

func (m *ConsoleModel) renderExecutionView() string {
	var b strings.Builder
	titre := "Exécution"
	if m.execPlan != nil {
		titre = "Exécution — " + ShellJoin(m.execPlan.Argv)
	}
	b.WriteString(styleTitle.Render(titre) + "\n")
	etatLigne := m.execEtat
	if m.execRunning {
		if etatLigne == "" {
			etatLigne = "en cours"
		}
		if !m.execStart.IsZero() {
			etatLigne = fmt.Sprintf("%s · %s", etatLigne, formaterChrono(time.Since(m.execStart).Seconds()))
		}
	}
	if etatLigne != "" {
		b.WriteString(etatLigne + "\n")
	}
	b.WriteString("\n")

	win := m.hauteurFenetreExec()
	total := len(m.execOutput)
	start := m.execScroll
	if m.execFollow {
		start = max(0, total-win)
	}
	if start > max(0, total-1) {
		start = max(0, total-1)
	}
	end := min(total, start+win)
	for _, l := range m.execOutput[start:end] {
		b.WriteString(l + "\n")
	}
	if m.execNewLines > 0 {
		fmt.Fprintf(&b, "\nnouvelles lignes ↓ (%d) — Fin pour suivre\n", m.execNewLines)
	}
	if m.execActivity != "" {
		b.WriteString("\n" + m.execActivity + "\n")
	}
	if m.execSuspended && m.execRunning {
		b.WriteString("\nTerminal rendu à la commande (tâches de fond conservées).\n")
	} else if m.execRunning && m.execResult == nil && m.execActivity == "" {
		b.WriteString("\nEn cours…\n")
	}
	if m.execQuestion != "" {
		b.WriteString("\n? " + m.execQuestion + "\n")
		oui := "  Oui (o)"
		non := "  Non (n)"
		if m.execQuestionIdx == 0 {
			oui = styleActive.Render("▶ Oui (o)")
		} else {
			non = styleActive.Render("▶ Non (n)")
		}
		b.WriteString(oui + "   " + non + "\n")
	}
	b.WriteString("\n" + styleFooter.Render("↑/↓ PgUp/PgDn Fin défiler · Ctrl+C Interrompre · Échap retour"))
	return b.String()
}

// -----------------------------------------------------------------------------
// H243 & H244 — Rechargement tickets, 3 colonnes, légende et fiche Markdown
// -----------------------------------------------------------------------------

func (m *ConsoleModel) rechargerTickets(garderNumero int) {
	donnees := LireTickets(m.Racine)
	m.ticketsSansIssues = donnees == nil
	if donnees == nil {
		m.ticketsByCol = map[string][]Ticket{}
	} else {
		m.ticketsByCol = donnees
	}
	// Replacer le curseur sur le ticket rouvert s'il existe encore, sinon sur la 1re colonne non vide dans OrdreCurseur.
	if garderNumero > 0 {
		for ci, col := range colonnesTickets {
			items := m.filteredTickets(col)
			for ri, tk := range items {
				if tk.Numero == garderNumero {
					m.ticketColIdx = ci
					m.ticketRowIdx[ci] = ri
					return
				}
			}
		}
	}
	if len(m.filteredTickets(colonnesTickets[m.ticketColIdx])) > 0 {
		if m.ticketRowIdx[m.ticketColIdx] >= len(m.filteredTickets(colonnesTickets[m.ticketColIdx])) {
			m.ticketRowIdx[m.ticketColIdx] = max(0, len(m.filteredTickets(colonnesTickets[m.ticketColIdx]))-1)
		}
		return
	}
	for _, ordreCol := range OrdreCurseur {
		for ci, col := range colonnesTickets {
			if col == ordreCol && len(m.filteredTickets(col)) > 0 {
				m.ticketColIdx = ci
				m.ticketRowIdx[ci] = 0
				return
			}
		}
	}
}

func (m *ConsoleModel) deplacerColonneTicket(sens int) {
	pos := m.ticketColIdx + sens
	for pos >= 0 && pos < len(colonnesTickets) {
		if len(m.filteredTickets(colonnesTickets[pos])) > 0 {
			m.ticketColIdx = pos
			return
		}
		pos += sens
	}
}

func (m *ConsoleModel) renderTicketsView() string {
	var b strings.Builder
	b.WriteString(styleTitle.Render("Tickets — lecture seule · "+LegendeTickets) + "\n")
	if m.ticketFilterOn || m.ticketFilter != "" {
		fmt.Fprintf(&b, "Filtre : %s\n", m.ticketFilter)
	}
	if m.ticketsSansIssues {
		b.WriteString(styleWarning.Render(MessageSansIssues) + "\n")
	}
	videMsg := "aucun ticket"
	if strings.TrimSpace(m.ticketFilter) != "" {
		videMsg = "aucun ticket ne correspond au filtre"
	}
	for ci, col := range colonnesTickets {
		items := m.filteredTickets(col)
		hdr := TitreColonne(col, len(items), len(m.ticketsByCol[col]), m.ticketFilter)
		if ci == m.ticketColIdx {
			b.WriteString(styleActive.Render(hdr) + "\n")
		} else {
			b.WriteString(hdr + "\n")
		}
		if len(items) == 0 {
			b.WriteString("  " + videMsg + "\n")
			continue
		}
		row := m.ticketRowIdx[ci]
		if row >= len(items) {
			row = len(items) - 1
		}
		if row < 0 {
			row = 0
		}
		maxRows := 10
		if ci != m.ticketColIdx {
			maxRows = 5
		}
		start := 0
		if ci == m.ticketColIdx && row >= maxRows {
			start = row - maxRows + 1
		}
		end := min(len(items), start+maxRows)
		for ri := start; ri < end; ri++ {
			l := LigneTicket(items[ri])
			if ci == m.ticketColIdx && ri == row {
				b.WriteString(styleActive.Render("> "+l) + "\n")
			} else {
				b.WriteString("  " + l + "\n")
			}
		}
	}
	b.WriteString("\n" + styleFooter.Render("←/→ colonne · ↑/↓ ticket · / Filtrer · Entrée lire · Échap retour"))
	return b.String()
}

func (m *ConsoleModel) renderTicketDetailView() string {
	var b strings.Builder
	if m.activeTicket != nil {
		tk := *m.activeTicket
		b.WriteString(styleTitle.Render(fmt.Sprintf("%s — %s", tk.Ident(), tk.Titre)) + "\n")
		nomTemps := NomsTemps[tk.Temps]
		if nomTemps == "" {
			nomTemps = tk.Temps
		}
		etiquettes := "sans étiquette"
		if len(tk.Etiquettes) > 0 {
			etiquettes = strings.Join(tk.Etiquettes, ", ")
		}
		fmt.Fprintf(&b, "%s · %s\n\n", nomTemps, etiquettes)
		if len(tk.Fichiers) == 0 {
			b.WriteString("  aucun fichier\n")
		}
		for i, f := range tk.Fichiers {
			prefix := "  "
			if i == m.ticketFileIdx {
				prefix = "> "
			}
			b.WriteString(prefix + f + "\n")
		}
		if m.ticketFileIdx >= 0 && m.ticketFileIdx < len(tk.Fichiers) {
			rel := tk.Fichiers[m.ticketFileIdx]
			res := ContenuTicket(tk, rel)
			b.WriteString("\n--- " + rel + " ---\n")
			texte := res.Texte
			if res.Genre == "markdown" {
				texte = renderMarkdownTerminal(texte)
			}
			lines := strings.Split(texte, "\n")
			win := max(12, m.height-10)
			off := m.ticketScroll
			if off > max(0, len(lines)-1) {
				off = max(0, len(lines)-1)
			}
			end := min(len(lines), off+win)
			b.WriteString(strings.Join(lines[off:end], "\n") + "\n")
		}
	}
	b.WriteString("\n" + styleFooter.Render("←/→ fichiers/contenu · ↑/↓ PgUp/PgDn Début/Fin défiler · Échap retour"))
	return b.String()
}
