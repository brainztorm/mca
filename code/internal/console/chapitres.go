package console

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// Constantes d'affichage du tableau de chapitres.
const (
	SymFait      = "✔"
	SymEnCours   = "…"
	SymAVenir    = "○"
	SymSansObjet = "–"
	SymEchec     = "✖"
	SymRetard    = "⚠"

	QuestionChapitre = "chapitre-suivant"
	BadgeAttend      = "⏸ La plateforme vous attend : prenez le temps de regarder, puis répondez en bas."
	BadgeContinu     = "⏵ En continu : tout s'enchaîne sans arrêt."
	BadgeRetenue     = "⏵ La plateforme travaille ; elle s'arrêtera et vous attendra à la fin de ce chapitre."
	BadgePasAPas     = "⏵ En cours ; la console s'arrêtera à la fin de ce chapitre."
	BadgeFini        = "✔ Test terminé."
)

// BadgesModes regroupe les badges qui décrivent le mode de déroulé (en bas de l'écran).
var BadgesModes = []string{BadgeContinu, BadgeRetenue, BadgePasAPas}

// DureeMMSS formate une durée en mm:ss ou h:mm:ss.
func DureeMMSS(secondes float64) string {
	s := int(secondes)
	if s < 0 {
		s = 0
	}
	heures := s / 3600
	reste := s % 3600
	minutes := reste / 60
	secs := reste % 60
	if heures > 0 {
		return fmt.Sprintf("%d:%02d:%02d", heures, minutes, secs)
	}
	return fmt.Sprintf("%02d:%02d", minutes, secs)
}

func capitalizePy(s string) string {
	runes := []rune(s)
	if len(runes) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteRune(unicode.ToUpper(runes[0]))
	for _, r := range runes[1:] {
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}

// AttenteJalon représente la progression d'une attente déclarée par le script.
type AttenteJalon struct {
	EcouleS float64
	MaxS    float64
	Heure   float64
}

// LigneChapitre représente une ligne dans "Ce que fait la plateforme".
type LigneChapitre struct {
	Cle     string
	Texte   string
	Symbole string
	Debut   *float64
	Fin     *float64
	Attente *AttenteJalon
	Genre   string // "action" | "jalon" | "etape"
	Action  string
}

// ChapitreEtat est l'état courant d'un chapitre tel qu'affiché dans le tableau.
type ChapitreEtat struct {
	ID          string
	Titre       string
	Moment      string
	Fonctionnel string
	Technique   string
	Duree       string
	Arret       string
	Debut       *float64
	Fin         *float64
	Lignes      []*LigneChapitre
	Prevues     map[string]*LigneChapitre
	JalonsRecus map[string]bool
	Liens       []Lien
	Constater   []string
	Fini        bool
	Interrompu  bool
	Recit       []string
}

// LigneCarte est une ligne de la carte rendue pour l'écran.
type LigneCarte struct {
	Genre   string // titre, badge, info, section, texte, ligne, lien, constat, technique, aide
	Texte   string
	Symbole string
	Adresse string
}

// TableauChapitres construit l'état du chapitre courant à partir du flux d'évènements.
type TableauChapitres struct {
	Plan    []map[string]any
	Etats   map[string]string
	Courant *ChapitreEtat
	PasAPas bool
	Attend  *float64
	Retenue bool
	Termine bool
}

func NewTableauChapitres() *TableauChapitres {
	return &TableauChapitres{Etats: make(map[string]string)}
}

func (t *TableauChapitres) Actif() bool {
	return len(t.Plan) > 0
}

// Recevoir met à jour le tableau à partir d'un évènement.
func (t *TableauChapitres) Recevoir(ev Evenement) {
	d := ev.Donnees
	if d == nil {
		d = map[string]any{}
	}
	switch ev.Type {
	case "chapitres":
		t.Plan = nil
		for _, c := range asMapSlice(d["chapitres"]) {
			t.Plan = append(t.Plan, copyMap(c))
		}
		t.PasAPas, _ = d["pas_a_pas"].(bool)
	case "chapitre_debut":
		t.debut(ev, d)
	case "chapitre_fin":
		c := t.Courant
		chapID := asString(d["chapitre"])
		if c != nil && c.ID == chapID {
			c.Fini = true
			c.Fin = floatPtr(ev.Heure)
			c.Constater = asStringSlice(d["constater"])
			c.Interrompu, _ = d["interrompu"].(bool)
			if len(ev.Liens) > 0 {
				c.Liens = append([]Lien(nil), ev.Liens...)
			}
			for _, ligne := range c.Lignes {
				if ligne.Symbole == SymEnCours && ligne.Genre != "etape" {
					ligne.Symbole = SymFait
					ligne.Fin = floatPtr(ev.Heure)
				}
			}
		}
		t.Etats[chapID] = SymFait
	case "recit_echec":
		if t.Courant != nil {
			t.Courant.Recit = asStringSlice(d["recit"])
		}
	default:
		if t.Courant == nil {
			if ev.Type == "question" && asString(d["id"]) == QuestionChapitre {
				t.Attend = floatPtr(ev.Heure)
			} else if ev.Type == "reponse" {
				t.Attend = nil
			}
			return
		}
		switch ev.Type {
		case "action_debut":
			action := asString(d["action"])
			texte := strings.SplitN(ev.Texte, " — ", 2)[0]
			t.ligne("action:"+action, texte, ev.Heure, "action", action)
		case "sous_etape":
			t.jalon(ev, d)
		case "attente":
			action := asString(d["action"])
			ligne := t.enCours(action, "jalon")
			if ligne == nil {
				ligne = t.enCours(action, "action")
			}
			if ligne != nil {
				ec, _ := asFloat(d["ecoule_s"])
				mx, _ := asFloat(d["max_s"])
				ligne.Attente = &AttenteJalon{EcouleS: ec, MaxS: mx, Heure: ev.Heure}
			}
		case "action_fin":
			t.finAction(ev, d)
		case "etape_en_cours", "etape_faite", "retard":
			t.etape(ev)
		case "question":
			if asString(d["id"]) == QuestionChapitre {
				t.Attend = floatPtr(ev.Heure)
			}
		case "reponse":
			t.Attend = nil
			if strings.Contains(ev.Texte, "Tout s'enchaîne") {
				t.PasAPas = false
			}
		case "verdict":
			t.Termine = true
		}
	}
}

func (t *TableauChapitres) debut(ev Evenement, d map[string]any) {
	if t.Courant != nil && !t.Courant.Fini {
		t.Etats[t.Courant.ID] = SymFait
	}
	arret := asString(d["arret"])
	if arret == "" {
		arret = "garanti"
	}
	c := &ChapitreEtat{
		ID:          asString(d["chapitre"]),
		Titre:       ev.Texte,
		Moment:      asString(d["moment"]),
		Fonctionnel: asString(d["fonctionnel"]),
		Technique:   asString(d["technique"]),
		Duree:       asString(d["duree"]),
		Arret:       arret,
		Debut:       floatPtr(ev.Heure),
		Prevues:     make(map[string]*LigneChapitre),
		JalonsRecus: make(map[string]bool),
		Liens:       append([]Lien(nil), ev.Liens...),
	}
	for _, s := range asMapSlice(d["sous_etapes"]) {
		j := asString(s["jalon"])
		c.Prevues[j] = &LigneChapitre{Cle: "jalon:" + j, Texte: asString(s["texte"]), Symbole: SymAVenir, Genre: "jalon"}
	}
	for _, e := range asMapSlice(d["etapes"]) {
		c.Lignes = append(c.Lignes, &LigneChapitre{Cle: "etape:" + asString(e["id"]), Texte: asString(e["titre"]), Symbole: SymAVenir, Genre: "etape"})
	}
	t.Courant = c
	t.Retenue, _ = d["retenue"].(bool)
	if rawPas, has := d["pas_a_pas"]; has {
		t.PasAPas, _ = rawPas.(bool)
	}
	t.Etats[c.ID] = SymEnCours
	t.Attend = nil
}

func (t *TableauChapitres) ligne(cle, texte string, heure float64, genre, action string) *LigneChapitre {
	c := t.Courant
	var existante *LigneChapitre
	for _, x := range c.Lignes {
		if x.Cle == cle {
			existante = x
			break
		}
	}
	if existante == nil {
		existante = &LigneChapitre{Cle: cle, Texte: texte, Symbole: SymAVenir, Genre: genre, Action: action}
		rang := len(c.Lignes)
		for i, x := range c.Lignes {
			if x.Genre == "etape" {
				rang = i
				break
			}
		}
		c.Lignes = append(c.Lignes, nil)
		copy(c.Lignes[rang+1:], c.Lignes[rang:])
		c.Lignes[rang] = existante
	}
	existante.Symbole = SymEnCours
	existante.Debut = floatPtr(heure)
	existante.Fin = nil
	existante.Attente = nil
	return existante
}

func (t *TableauChapitres) enCours(action, genre string) *LigneChapitre {
	c := t.Courant
	for i := len(c.Lignes) - 1; i >= 0; i-- {
		x := c.Lignes[i]
		if x.Symbole == SymEnCours && x.Genre == genre && (x.Action == action || genre == "jalon") {
			return x
		}
	}
	return nil
}

func (t *TableauChapitres) jalon(ev Evenement, d map[string]any) {
	c := t.Courant
	jalon := asString(d["jalon"])
	action := asString(d["action"])
	c.JalonsRecus[action] = true
	if prec := t.enCours(action, "jalon"); prec != nil {
		prec.Symbole = SymFait
		prec.Fin = floatPtr(ev.Heure)
	}
	if jalon == "fin" {
		return
	}
	prevue, hasPrevue := c.Prevues[jalon]
	if hasPrevue {
		delete(c.Prevues, jalon)
	}
	texte := jalon
	if hasPrevue {
		texte = prevue.Texte
	} else if ev.Texte != "" {
		texte = ev.Texte
	}
	ligne := t.ligne("jalon:"+jalon, texte, ev.Heure, "jalon", action)
	if !hasPrevue && ev.Texte != "" && ev.Texte != jalon && ligne.Texte == "" {
		ligne.Texte = ev.Texte
	}
}

func (t *TableauChapitres) finAction(ev Evenement, d map[string]any) {
	c := t.Courant
	action := asString(d["action"])
	code, okCode := asInt(d["code"])
	interrompu, _ := d["interrompu"].(bool)
	reussie := okCode && code == 0 && !interrompu
	for _, ligne := range c.Lignes {
		if ligne.Symbole == SymEnCours && ligne.Action == action {
			if reussie {
				ligne.Symbole = SymFait
			} else {
				ligne.Symbole = SymEchec
			}
			ligne.Fin = floatPtr(ev.Heure)
			ligne.Attente = nil
		}
	}
}

func (t *TableauChapitres) etape(ev Evenement) {
	c := t.Courant
	cle := "etape:" + ev.Etape
	var ligne *LigneChapitre
	for _, x := range c.Lignes {
		if x.Cle == cle {
			ligne = x
			break
		}
	}
	if ligne == nil {
		return
	}
	switch ev.Type {
	case "etape_faite":
		ligne.Symbole = SymFait
		ligne.Fin = floatPtr(ev.Heure)
		if ev.Texte != "" {
			ligne.Texte = ev.Texte
		}
		if ligne.Debut == nil {
			ligne.Debut = floatPtr(ev.Heure)
		}
	case "retard":
		ligne.Symbole = SymRetard
	default:
		if ligne.Symbole == SymAVenir {
			ligne.Symbole = SymEnCours
			ligne.Debut = floatPtr(ev.Heure)
		}
	}
}

// Numero retourne (rang, total) du chapitre courant (préparation = 0), ou (nil, nil).
func (t *TableauChapitres) Numero() (*int, *int) {
	if t.Courant == nil || len(t.Plan) == 0 {
		return nil, nil
	}
	total := len(t.Plan) - 1
	for i, c := range t.Plan {
		if asString(c["id"]) == t.Courant.ID {
			rang := i
			return &rang, &total
		}
	}
	return nil, &total
}

// Barre retourne "Chapitre R/T : titre" ou "".
func (t *TableauChapitres) Barre() string {
	rang, total := t.Numero()
	if rang == nil {
		return ""
	}
	return fmt.Sprintf("Chapitre %d/%d : %s", *rang, *total, t.Courant.Titre)
}

// Badge retourne l'état actuel (attente, continu, retenue, pas à pas, fini).
func (t *TableauChapitres) Badge() string {
	if t.Termine && (t.Courant == nil || slices.Contains([]string{"rapports", "remise-en-etat", "suivi"}, t.Courant.Moment)) && t.Attend == nil {
		if t.Courant == nil || t.Courant.Fini {
			return BadgeFini
		}
		if !t.PasAPas {
			return BadgeContinu
		}
		return BadgePasAPas
	}
	if t.Attend != nil {
		return BadgeAttend
	}
	if !t.PasAPas {
		return BadgeContinu
	}
	if t.Retenue {
		return BadgeRetenue
	}
	return BadgePasAPas
}

// Mode retourne le badge de mode de déroulé (affiché en bas de l'écran) ou "".
func (t *TableauChapitres) Mode() string {
	if t.Courant == nil && len(t.Plan) == 0 {
		return ""
	}
	b := t.Badge()
	if slices.Contains(BadgesModes, b) {
		return b
	}
	return ""
}

func (t *TableauChapitres) lignesVisibles() []*LigneChapitre {
	c := t.Courant
	var out []*LigneChapitre
	for _, ligne := range c.Lignes {
		if ligne.Genre == "jalon" && !c.JalonsRecus[ligne.Action] {
			continue
		}
		out = append(out, ligne)
	}
	return out
}

func (t *TableauChapitres) tempsLigne(ligne *LigneChapitre, maintenant float64) string {
	if ligne.Symbole == SymEnCours && ligne.Debut != nil {
		texte := fmt.Sprintf("depuis %s", DureeMMSS(maintenant-*ligne.Debut))
		if ligne.Attente != nil && ligne.Attente.MaxS != 0 {
			delta := maintenant - ligne.Attente.Heure
			if delta < 0 {
				delta = 0
			}
			ecoule := ligne.Attente.EcouleS + delta
			if ecoule < ligne.Attente.MaxS {
				texte += fmt.Sprintf(" · au plus %s", DureeMMSS(ligne.Attente.MaxS))
			} else {
				texte += " · plus long que prévu"
			}
		}
		return texte
	}
	if (ligne.Symbole == SymFait || ligne.Symbole == SymEchec) && ligne.Debut != nil && ligne.Fin != nil && ligne.Genre != "etape" {
		return DureeMMSS(*ligne.Fin - *ligne.Debut)
	}
	return ""
}

// EnCeMoment décrit ce qui se passe à l'instant donné.
func (t *TableauChapitres) EnCeMoment(maintenant float64) string {
	if t.Courant == nil {
		return ""
	}
	if t.Attend != nil {
		return fmt.Sprintf("En ce moment : la plateforme vous attend (depuis %s).", DureeMMSS(maintenant-*t.Attend))
	}
	var courantes []*LigneChapitre
	for _, x := range t.lignesVisibles() {
		if x.Symbole == SymEnCours {
			courantes = append(courantes, x)
		}
	}
	if len(courantes) == 0 {
		if t.Courant.Fini {
			return ""
		}
		return "En ce moment : la plateforme travaille."
	}
	choisie := courantes[len(courantes)-1]
	for _, x := range courantes {
		if x.Genre == "jalon" {
			choisie = x
			break
		}
	}
	return fmt.Sprintf("En ce moment : %s — %s.", choisie.Texte, t.tempsLigne(choisie, maintenant))
}

// Carte rend les lignes structurées de la carte du chapitre courant.
func (t *TableauChapitres) Carte(maintenant float64, technique bool) []LigneCarte {
	c := t.Courant
	if c == nil {
		return nil
	}
	rang, total := t.Numero()
	titre := c.Titre
	if rang != nil {
		titre = fmt.Sprintf("Chapitre %d/%d — %s", *rang, *total, c.Titre)
	}
	out := []LigneCarte{{Genre: "titre", Texte: titre}}
	badge := t.Badge()
	if !slices.Contains(BadgesModes, badge) {
		out = append(out, LigneCarte{Genre: "badge", Texte: badge})
	}
	var info []string
	if c.Duree != "" {
		info = append(info, "durée habituelle : "+c.Duree)
	}
	if c.Fini && c.Debut != nil && c.Fin != nil {
		if c.Interrompu {
			info = append(info, fmt.Sprintf("interrompu après %s", DureeMMSS(*c.Fin-*c.Debut)))
		} else {
			info = append(info, fmt.Sprintf("terminé en %s", DureeMMSS(*c.Fin-*c.Debut)))
		}
	} else if c.Debut != nil {
		info = append(info, fmt.Sprintf("en cours depuis %s", DureeMMSS(maintenant-*c.Debut)))
	}
	if len(info) > 0 {
		out = append(out, LigneCarte{Genre: "info", Texte: capitalizePy(strings.Join(info, " · "))})
	}
	if moment := t.EnCeMoment(maintenant); moment != "" {
		out = append(out, LigneCarte{Genre: "info", Texte: moment})
	}
	if c.Fonctionnel != "" {
		out = append(out,
			LigneCarte{Genre: "section", Texte: "Ce qui se passe"},
			LigneCarte{Genre: "texte", Texte: c.Fonctionnel},
		)
	}
	var plateformeLignes []LigneCarte
	lignes := t.lignesVisibles()
	if len(lignes) > 0 {
		plateformeLignes = append(plateformeLignes, LigneCarte{Genre: "section", Texte: "Ce que fait la plateforme"})
		for _, ligne := range lignes {
			temps := t.tempsLigne(ligne, maintenant)
			txt := ligne.Texte
			if temps != "" {
				txt += " — " + temps
			}
			plateformeLignes = append(plateformeLignes, LigneCarte{Genre: "ligne", Texte: txt, Symbole: ligne.Symbole})
		}
	}
	var regarder []LigneCarte
	if len(c.Liens) > 0 {
		regarder = append(regarder, LigneCarte{Genre: "section", Texte: "Où regarder"})
		for _, lien := range c.Liens {
			txt := lien.Libelle
			if txt == "" {
				txt = lien.URL
			}
			regarder = append(regarder, LigneCarte{Genre: "lien", Texte: txt, Adresse: lien.URL})
		}
	}
	var constats []LigneCarte
	if len(c.Recit) > 0 {
		constats = append(constats, LigneCarte{Genre: "section", Texte: "Ce qui s'est passé"})
		for _, r := range c.Recit {
			constats = append(constats, LigneCarte{Genre: "constat", Texte: r})
		}
	}
	if c.Fini && len(c.Constater) > 0 {
		constats = append(constats, LigneCarte{Genre: "section", Texte: "Ce que vous devez constater"})
		for _, ct := range c.Constater {
			constats = append(constats, LigneCarte{Genre: "constat", Texte: "→ " + ct})
		}
	}
	if c.Fini {
		out = append(out, constats...)
		out = append(out, regarder...)
		out = append(out, plateformeLignes...)
	} else {
		out = append(out, plateformeLignes...)
		out = append(out, regarder...)
	}
	if c.Technique != "" {
		if technique {
			out = append(out,
				LigneCarte{Genre: "section", Texte: "Techniquement (t : masquer)"},
				LigneCarte{Genre: "technique", Texte: c.Technique},
			)
		} else {
			out = append(out, LigneCarte{Genre: "aide", Texte: "t : afficher la partie technique de ce chapitre"})
		}
	}
	return out
}
