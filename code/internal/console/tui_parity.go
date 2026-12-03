package console

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
)

const (
	ScreenPanneau    ScreenKind = "panneau"
	ScreenParametres ScreenKind = "parametres"

	MessageLancementAnnule = "Lancement annulé : rien n'a été lancé."
	MessageNonLancable     = "Commande interne ou de contrôle, affichée pour information."
	MessageDejaAccueil     = "Vous êtes déjà à l'accueil : Échap n'a pas d'écran précédent. Pour quitter, utilisez q, Ctrl+Q ou l'entrée « Quitter »."
	MessageSansIssues      = "Aucun dossier issues/ dans ce projet : aucun ticket à montrer."
)

// platformStateMsg livre le relevé asynchrone d'état à l'accueil (H227).
type platformStateMsg struct {
	apply func(*ConsoleModel)
}

// panelWorkMsg livre le relevé asynchrone « travail en cours » du panneau Arrêter (H229).
type panelWorkMsg struct {
	apply func(*ConsoleModel)
}

var (
	reMDBold   = regexp.MustCompile(`\*\*([^*]+)\*\*`)
	reMDCode   = regexp.MustCompile("`([^`]+)`")
	reMDLink   = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	reMDHeader = regexp.MustCompile(`^(#{1,6})\s+(.*)$`)
)

// renderMarkdownTerminal transforme du Markdown en texte lisible au terminal (H235, H244).
func renderMarkdownTerminal(md string) string {
	if strings.TrimSpace(md) == "" {
		return ""
	}
	lignes := splitLines(md)
	out := make([]string, 0, len(lignes))
	inCode := false
	for _, ligne := range lignes {
		trimmed := strings.TrimSpace(ligne)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inCode = !inCode
			if inCode {
				out = append(out, "  ┌────────────────────────────────────────")
			} else {
				out = append(out, "  └────────────────────────────────────────")
			}
			continue
		}
		if inCode {
			out = append(out, "  │ "+ligne)
			continue
		}
		if m := reMDHeader.FindStringSubmatch(ligne); m != nil {
			title := cleanInlineMD(m[2])
			out = append(out, styleTitle.Render(title))
			if len(m[1]) <= 2 {
				out = append(out, strings.Repeat("─", min(len([]rune(title)), 60)))
			}
			continue
		}
		if trimmed == "---" || trimmed == "***" {
			out = append(out, "────────────────────────────────────────")
			continue
		}
		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
			indent := len(ligne) - len(strings.TrimLeft(ligne, " \t"))
			out = append(out, strings.Repeat(" ", indent)+"• "+cleanInlineMD(trimmed[2:]))
			continue
		}
		out = append(out, cleanInlineMD(ligne))
	}
	return strings.Join(out, "\n")
}

func cleanInlineMD(s string) string {
	s = reMDLink.ReplaceAllString(s, "$1 ($2)")
	s = reMDBold.ReplaceAllStringFunc(s, func(match string) string {
		inner := reMDBold.FindStringSubmatch(match)
		if len(inner) == 2 {
			return styleTitle.Render(inner[1])
		}
		return match
	})
	s = reMDCode.ReplaceAllString(s, "« $1 »")
	return s
}

// formaterDureeIndicative reproduit ecrans.py:formater_duree (H235).
func formaterDureeIndicative(secondes float64) string {
	s := int(math.Round(secondes))
	if s < 60 {
		return fmt.Sprintf("≈ %d s", s)
	}
	minutes := int(math.Round(float64(s) / 60.0))
	if minutes < 60 {
		return fmt.Sprintf("≈ %d min", minutes)
	}
	heures := minutes / 60
	reste := minutes % 60
	if reste > 0 {
		return fmt.Sprintf("≈ %d h %02d", heures, reste)
	}
	return fmt.Sprintf("≈ %d h", heures)
}

func risqueLibelle(risque string) string {
	switch risque {
	case "vert":
		return "🟢 lecture seule"
	case "orange":
		return "🟠 modifie, réversible"
	case "rouge":
		return "🔴 détruit ou remplace des données"
	default:
		return risque
	}
}

// -----------------------------------------------------------------------------
// H227 & H228 — Accueil asynchrone, sélection active et défilement à vue
// -----------------------------------------------------------------------------

func (m *ConsoleModel) etatRecu() {
	m.accueilLoading = false
	m.dejaReleve = true
	m.refreshGestes()
	m.placerCurseur()
}

func (m *ConsoleModel) releverAccueilCmd() tea.Cmd {
	if m.RelevePlateforme == nil && m.LanceurPlateforme == nil {
		return nil
	}
	releve := m.RelevePlateforme
	racine := m.Racine
	lanceur := m.LanceurPlateforme
	return func() tea.Msg {
		etat := ReleverPlateforme(racine, false, lanceur, DelaiRelevePlateformeS)
		if releve != nil {
			etat = releve(false)
		}
		return platformStateMsg{apply: func(mod *ConsoleModel) {
			mod.EtatPlat = etat
			mod.etatRecu()
		}}
	}
}

// placerCurseur replace le curseur sur l'entrée active précédente si encore active,
// sinon sur la première entrée active (H228, ecrans.py:318-329).
func (m *ConsoleModel) placerCurseur() {
	if len(m.gestesVisibles) == 0 {
		m.accueilIdx = 0
		m.accueilScroll = 0
		return
	}
	if m.accueilCleCurseur != "" {
		for i, g := range m.gestesVisibles {
			if g == m.accueilCleCurseur && m.GesteEstActif(g) {
				m.accueilIdx = i
				m.assurerAccueilVisible()
				return
			}
		}
	}
	for i, g := range m.gestesVisibles {
		if m.GesteEstActif(g) {
			m.accueilIdx = i
			m.assurerAccueilVisible()
			return
		}
	}
	m.accueilIdx = 0
	m.assurerAccueilVisible()
}

func (m *ConsoleModel) deplacerAccueilActif(sens int) {
	if len(m.gestesVisibles) == 0 {
		return
	}
	pos := m.accueilIdx + sens
	for pos >= 0 && pos < len(m.gestesVisibles) {
		if m.GesteEstActif(m.gestesVisibles[pos]) {
			m.accueilIdx = pos
			m.accueilCleCurseur = m.gestesVisibles[pos]
			m.assurerAccueilVisible()
			return
		}
		pos += sens
	}
}

func (m *ConsoleModel) hauteurFenetreAccueil() int {
	h := m.height - 9
	if h < 4 {
		h = 4
	}
	return h
}

func (m *ConsoleModel) assurerAccueilVisible() {
	win := m.hauteurFenetreAccueil()
	if m.accueilIdx < m.accueilScroll {
		m.accueilScroll = m.accueilIdx
	} else if m.accueilIdx >= m.accueilScroll+win {
		m.accueilScroll = m.accueilIdx - win + 1
	}
	if m.accueilScroll < 0 {
		m.accueilScroll = 0
	}
}

// -----------------------------------------------------------------------------
// H229 & H230 — Panneau d'exploitation et démarrage préalable
// -----------------------------------------------------------------------------

func (m *ConsoleModel) ouvrirPanneauGeste(geste string) tea.Cmd {
	libelle := strings.Split(LibelleAccueil(geste, m.EtatPlat), "   ")[0]
	avecMot := slices.Contains(ConfirmesParLeScript, geste)
	choix := [2]string{"Oui", "Non"}
	question := libelle + " ?"
	if avecMot {
		choix = [2]string{"Lancer", "Annuler"}
		question = "Lancer ?"
	}
	avecTravail := geste == "arreter"
	m.panelGeste = geste
	m.panelTitre = libelle
	m.panelQuestion = question
	m.panelChoix = choix
	m.panelChoiceIdx = 1 // Non / Annuler présélectionné (sûreté)
	m.panelScroll = 0
	m.panelComplement = nil
	m.panelWorkPending = avecTravail
	m.panelParagraphs = Panneau(geste, m.EtatPlat, nil, avecTravail)
	m.panelOnAccept = func(mod *ConsoleModel) tea.Cmd {
		return mod.lancerGeste(geste)
	}
	m.pushScreen(ScreenPanneau)
	if avecTravail && (m.RelevePlateforme != nil || m.LanceurPlateforme != nil) {
		releve := m.RelevePlateforme
		racine := m.Racine
		lanceur := m.LanceurPlateforme
		return func() tea.Msg {
			travail := ReleverPlateforme(racine, true, lanceur, DelaiRelevePlateformeS)
			if releve != nil {
				travail = releve(true)
			}
			return panelWorkMsg{apply: func(mod *ConsoleModel) {
				if mod.ActiveScreen() != ScreenPanneau || mod.panelGeste != "arreter" {
					return
				}
				mod.panelWorkPending = false
				mod.panelParagraphs = Panneau("arreter", mod.EtatPlat, travail, false)
			}}
		}
	}
	return nil
}

func (m *ConsoleModel) handlePanneauKey(key string) tea.Cmd {
	switch key {
	case "esc", "n":
		m.panelOnAccept = nil
		m.popScreen()
		m.notification = "Action annulée."
	case "o":
		cb := m.panelOnAccept
		m.panelOnAccept = nil
		m.popScreen()
		if cb != nil {
			return cb(m)
		}
	case "left":
		m.panelChoiceIdx = 0
	case "right":
		m.panelChoiceIdx = 1
	case "enter":
		if m.panelChoiceIdx == 0 {
			cb := m.panelOnAccept
			m.panelOnAccept = nil
			m.popScreen()
			if cb != nil {
				return cb(m)
			}
		} else {
			m.panelOnAccept = nil
			m.popScreen()
			m.notification = "Action annulée."
		}
	case "up", "k":
		if m.panelScroll > 0 {
			m.panelScroll--
		}
	case "down", "j":
		m.panelScroll++
	case "pgup":
		m.panelScroll -= 10
		if m.panelScroll < 0 {
			m.panelScroll = 0
		}
	case "pgdown", "space", " ":
		m.panelScroll += 10
	case "home":
		m.panelScroll = 0
	case "end":
		m.panelScroll = 999999
	}
	return nil
}

func (m *ConsoleModel) textePanneauComplet() string {
	parts := make([]string, 0, 1+len(m.panelParagraphs)+len(m.panelComplement))
	parts = append(parts, TexteIdentite(m.EtatPlat))
	parts = append(parts, m.panelParagraphs...)
	parts = append(parts, m.panelComplement...)
	return strings.Join(parts, "\n\n")
}

func (m *ConsoleModel) trouverCommande(id string) (Commande, bool) {
	for i := range m.Commandes {
		if m.Commandes[i].ID == id {
			return m.Commandes[i], true
		}
	}
	return Commande{}, false
}

// lancerGeste exécute un geste confirmé par son panneau, avec démarrage préalable si besoin (H229/H230).
func (m *ConsoleModel) lancerGeste(geste string) tea.Cmd {
	cmdID, ok := CommandeDuGeste[geste]
	if !ok {
		m.notification = fmt.Sprintf("Lancement impossible : commande inconnue : %s", geste)
		return nil
	}
	cmd, ok := m.trouverCommande(cmdID)
	if !ok {
		m.notification = fmt.Sprintf("Lancement impossible : commande inconnue : %s", cmdID)
		return nil
	}
	avecPanneau := !slices.Contains(ConfirmesParLeScript, geste)
	if BesoinDemarrage(geste, m.EtatPlat) {
		demCmd, okDem := m.trouverCommande("plateforme-demarrer")
		if !okDem {
			m.notification = "Lancement impossible : commande inconnue : plateforme-demarrer"
			return nil
		}
		annonce := fmt.Sprintf("Cluster arrêté : je le démarre (%s).", DureeGeste(m.EtatPlat, "demarrage", "5 à 8 min"))
		suite := func(mod *ConsoleModel) tea.Cmd {
			return mod.launchGestePlan(cmd, avecPanneau, "", nil)
		}
		return m.launchGestePlan(demCmd, true, annonce, suite)
	}
	return m.launchGestePlan(cmd, avecPanneau, "", nil)
}

func (m *ConsoleModel) launchGestePlan(cmd Commande, avecPanneau bool, annonce string, suite func(*ConsoleModel) tea.Cmd) tea.Cmd {
	var plan PlanLancement
	var err error
	if avecPanneau {
		plan, err = PreparerGeste(cmd, m.BaseSessions, nil)
	} else {
		plan, err = PreparerLancement(cmd, nil, m.BaseSessions, nil)
	}
	if err != nil {
		m.notification = "Lancement impossible : " + err.Error()
		return nil
	}
	return m.launchPreparedPlan(plan, annonce, suite)
}

// -----------------------------------------------------------------------------
// H234, H235, H236, H237 — Commandes : filtre multi-mots, familles, détail/manuel, formulaire, entrée console
// -----------------------------------------------------------------------------

// filteredCommandesGrouped applique le filtre multi-mots sur ID + commande + rôle du manuel,
// puis regroupe par numéro de famille trié numériquement (H234, ecrans.py:562-580).
func (m *ConsoleModel) filteredCommandesGrouped() []Commande {
	mots := strings.Fields(strings.ToLower(m.cmdFilter))
	groupes := make(map[string][]Commande)
	for _, c := range m.Commandes {
		if len(mots) > 0 {
			role := ""
			if l, ok := m.LignesIndex[c.Index]; ok {
				role = l.Role
			}
			meule := strings.ToLower(c.ID + " " + strings.Join(c.Commande, " ") + " " + role)
			match := true
			for _, mot := range mots {
				if !strings.Contains(meule, mot) {
					match = false
					break
				}
			}
			if !match {
				continue
			}
		}
		principal := strings.SplitN(c.Ancre, ".", 2)[0]
		groupes[principal] = append(groupes[principal], c)
	}
	cles := make([]string, 0, len(groupes))
	for k := range groupes {
		cles = append(cles, k)
	}
	sort.Slice(cles, func(i, j int) bool {
		ni, erri := strconv.Atoi(cles[i])
		nj, errj := strconv.Atoi(cles[j])
		if erri != nil {
			ni = 1000000
		}
		if errj != nil {
			nj = 1000000
		}
		if ni != nj {
			return ni < nj
		}
		return cles[i] < cles[j]
	})
	var out []Commande
	for _, k := range cles {
		out = append(out, groupes[k]...)
	}
	return out
}

// detailCommandeView formate le panneau de détail de la commande sélectionnée (H235, ecrans.py:478-496).
func (m *ConsoleModel) detailCommandeView(c Commande) string {
	role := "(non précisé)"
	if l, ok := m.LignesIndex[c.Index]; ok && l.Role != "" {
		role = l.Role
	}
	famille := Famille(c, m.TexteManuel)
	if famille == "" {
		famille = "(sans famille)"
	}
	infos := []string{
		styleTitle.Render(c.ID),
		risqueLibelle(c.Risque),
		"Rôle : " + role,
		fmt.Sprintf("Famille : %s (§ %s)", famille, c.Ancre),
		"Durée indicative : " + formaterDureeIndicative(c.DureeS),
		"Commande : " + strings.Join(c.Commande, " "),
	}
	if len(c.Parametres) > 0 {
		parts := make([]string, 0, len(c.Parametres))
		for _, p := range c.Parametres {
			obl := ""
			if p.Obligatoire {
				obl = ", obligatoire"
			}
			parts = append(parts, fmt.Sprintf("%s (%s%s)", p.Nom, p.Type, obl))
		}
		infos = append(infos, "Paramètres : "+strings.Join(parts, ", "))
	}
	if c.ConfirmationInterne {
		infos = append(infos, "Confirmation demandée par le script : le script pose lui-même sa question avant d'agir.")
	}
	if !c.Lancable {
		infos = append(infos, "Non lançable : affichée pour information.")
	}
	para := Paragraphe(m.TexteManuel, c.Ancre)
	if para != "" {
		rendered := renderMarkdownTerminal(para)
		maxPara := 4
		if m.height > 36 {
			maxPara = 12
		}
		lines := strings.Split(rendered, "\n")
		if len(lines) > maxPara {
			lines = append(lines[:maxPara], "… (F1 pour lire le manuel en plein écran)")
		}
		infos = append(infos, "", strings.Join(lines, "\n"))
	}
	return strings.Join(infos, "\n")
}

func (m *ConsoleModel) handleManuelKey(key string) tea.Cmd {
	switch key {
	case "esc":
		m.popScreen()
	case "up", "k":
		if m.manuelScroll > 0 {
			m.manuelScroll--
		}
	case "down", "j":
		m.manuelScroll++
	case "pgup":
		m.manuelScroll -= 10
		if m.manuelScroll < 0 {
			m.manuelScroll = 0
		}
	case "pgdown", "space", " ":
		m.manuelScroll += 10
	case "home":
		m.manuelScroll = 0
	case "end":
		m.manuelScroll = 999999
	}
	return nil
}

// optionsParametre calcule les choix proposés pour un paramètre (nil = saisie libre, H236, ecrans.py:2079-2088).
func optionsParametre(p Parametre, projets []string) []string {
	var vals []string
	switch p.Type {
	case "projet":
		if len(projets) > 0 {
			vals = append([]string(nil), projets...)
		}
	case "choix":
		if len(p.Choix) > 0 {
			vals = append([]string(nil), p.Choix...)
		}
	default:
		return nil
	}
	if len(vals) > 0 && !p.Obligatoire && !slices.Contains(vals, "") {
		vals = append([]string{""}, vals...)
	}
	return vals
}

func (m *ConsoleModel) ouvrirFormulaireParametres(cmd Commande) {
	cCopy := cmd
	projets := Projets(m.Racine)
	opts := make([][]string, len(cmd.Parametres))
	for i, p := range cmd.Parametres {
		opts[i] = optionsParametre(p, projets)
	}
	m.paramCmd = &cCopy
	m.paramRang = 0
	m.paramValeurs = make(map[string]string)
	m.paramOptions = opts
	m.paramOptIdx = 0
	m.paramSaisie = ""
	m.paramError = ""
	m.pushScreen(ScreenParametres)
}

func (m *ConsoleModel) descriptionParametre(rang int) string {
	p := m.paramCmd.Parametres[rang]
	quoi := p.Type
	switch p.Type {
	case "fichier":
		quoi = "chemin d'un fichier"
	case "projet", "choix", "texte":
		quoi = p.Type
	}
	suite := "facultatif : laissé vide, il est omis"
	if p.Obligatoire {
		suite = "obligatoire"
	}
	return fmt.Sprintf("Paramètre %d/%d : %s (%s, %s)", rang+1, len(m.paramCmd.Parametres), p.Nom, quoi, suite)
}

func (m *ConsoleModel) handleParametresKey(key string) tea.Cmd {
	if m.paramCmd == nil || m.paramRang >= len(m.paramCmd.Parametres) {
		m.popScreen()
		return nil
	}
	if key == "esc" {
		m.paramCmd = nil
		m.paramValeurs = nil
		m.paramOptions = nil
		m.paramError = ""
		m.popScreen()
		m.notification = MessageLancementAnnule
		return nil
	}
	opts := m.paramOptions[m.paramRang]
	if opts != nil {
		switch key {
		case "up", "k":
			if m.paramOptIdx > 0 {
				m.paramOptIdx--
			}
		case "down", "j":
			if m.paramOptIdx+1 < len(opts) {
				m.paramOptIdx++
			}
		case "enter":
			val := ""
			if m.paramOptIdx >= 0 && m.paramOptIdx < len(opts) {
				val = opts[m.paramOptIdx]
			}
			return m.validerParametre(val)
		}
		return nil
	}
	// Mode saisie libre (ne pas intercepter 'q')
	switch key {
	case "backspace":
		if len(m.paramSaisie) > 0 {
			r := []rune(m.paramSaisie)
			m.paramSaisie = string(r[:len(r)-1])
		}
	case "enter":
		return m.validerParametre(strings.TrimSpace(m.paramSaisie))
	case "space":
		m.paramSaisie += " "
		m.paramError = ""
	default:
		if len([]rune(key)) == 1 {
			m.paramSaisie += key
			m.paramError = ""
		}
	}
	return nil
}

func (m *ConsoleModel) validerParametre(val string) tea.Cmd {
	p := m.paramCmd.Parametres[m.paramRang]
	if val == "" && p.Obligatoire {
		m.paramError = fmt.Sprintf("Le paramètre %s est obligatoire : choisissez ou saisissez une valeur.", p.Nom)
		return nil
	}
	m.paramError = ""
	if val != "" {
		m.paramValeurs[p.Nom] = val
	}
	m.paramRang++
	m.paramOptIdx = 0
	m.paramSaisie = ""
	if m.paramRang >= len(m.paramCmd.Parametres) {
		cmd := *m.paramCmd
		vals := m.paramValeurs
		m.paramCmd = nil
		m.paramValeurs = nil
		m.paramOptions = nil
		m.popScreen()
		return m.startCommandFlow(cmd, vals)
	}
	return nil
}
