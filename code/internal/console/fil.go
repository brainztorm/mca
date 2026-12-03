package console

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
)

const (
	LargeurDefaut = 100
	IndentFil     = 10
	SymbolesTexte = "✔✖⚠…▶?–"
)

var (
	reANSIFil = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)

	couleursFil = map[string]string{
		"✔": "32", "…": "34", "⚠": "33", "✖": "31", "▶": "36", "?": "35", "–": "90",
	}

	symboleParType = map[string]string{
		"accueil":               "▶",
		"question":              "?",
		"reponse":               "▶",
		"question_sans_reponse": "?",
		"action_debut":          "▶",
		"action_ligne":          "⚠",
		"etat_depart":           "✔",
		"arret_motive":          "✖",
		"releve_saute":          "…",
		"releve_en_erreur":      "⚠",
		"etape_en_cours":        "…",
		"etape_faite":           "✔",
		"retard":                "⚠",
		"action_secours":        "▶",
		"action_etape":          "▶",
		"objet_remplace":        "…",
		"imprevu":               "⚠",
		"objectif_atteint":      "✔",
		"chapitres":             "▶",
		"chapitre_debut":        "▶",
		"chapitre_fin":          "✔",
		"sous_etape":            "…",
		"attente":               "…",
		"pas_a_pas":             "▶",
	}

	sansIdentifiant = map[string]bool{
		"sous_etape": true,
		"action_fin": true,
	}
)

// SansANSI retire les séquences CSI d'une ligne de texte.
func SansANSI(texte string) string {
	return reANSIFil.ReplaceAllString(texte, "")
}

// SymboleEvenement retourne le symbole d'un évènement pour le fil texte.
func SymboleEvenement(ev Evenement) string {
	t := ev.Type
	d := ev.Donnees
	if t == "action_fin" {
		code, ok := asInt(d["code"])
		inter, _ := d["interrompu"].(bool)
		if ok && code == 0 && !inter {
			return "✔"
		}
		return "✖"
	}
	if t == "etat_depart" {
		if ev.Gravite == GraviteGrave {
			return "✖"
		}
		return "✔"
	}
	if t == "reponse" && ev.Gravite != GraviteInfo {
		return "⚠"
	}
	if t == "verdict" {
		res := asString(d["resultat"])
		if res == VerdictOK {
			return "✔"
		}
		if res == VerdictKO {
			return "✖"
		}
		return "⚠"
	}
	if t == "chapitre_fin" {
		if inter, _ := d["interrompu"].(bool); inter {
			return "⚠"
		}
	}
	if t == "recit_echec" {
		if ev.Gravite == GraviteGrave {
			return "✖"
		}
		return "⚠"
	}
	if s, ok := symboleParType[t]; ok {
		return s
	}
	return "…"
}

// AffichableEnFil indique si un évènement doit être rendu dans le fil texte.
func AffichableEnFil(ev Evenement) bool {
	if ev.Type == "attente" {
		return false
	}
	if ev.Type == "action_ligne" && ev.Gravite == GraviteInfo && asString(ev.Donnees["commande"]) != "plateforme-diagnostic" {
		return false
	}
	return true
}

// LienNumerote associe un numéro séquentiel (1, 2, ...) à un Lien.
type LienNumerote struct {
	N        int
	Libelle  string
	URL      string
	Platform string
	Context  string
	Commande string
}

type cleLien struct {
	platform string
	url      string
}

// LiensNumerotes conserve une numérotation unique par couple (platform, url).
type LiensNumerotes struct {
	numeros map[cleLien]int
}

func NewLiensNumerotes() *LiensNumerotes {
	return &LiensNumerotes{numeros: make(map[cleLien]int)}
}

func (l *LiensNumerotes) Numero(lien Lien) int {
	k := cleLien{platform: lien.Platform, url: lien.URL}
	if n, ok := l.numeros[k]; ok {
		return n
	}
	n := len(l.numeros) + 1
	l.numeros[k] = n
	return n
}

func (l *LiensNumerotes) Ajouter(liens []Lien) []LienNumerote {
	if len(liens) == 0 {
		return nil
	}
	out := make([]LienNumerote, 0, len(liens))
	for _, lk := range liens {
		out = append(out, LienNumerote{
			N:        l.Numero(lk),
			Libelle:  lk.Libelle,
			URL:      lk.URL,
			Platform: lk.Platform,
			Context:  lk.Context,
			Commande: lk.Commande,
		})
	}
	return out
}

func instant(heure float64, fuseau *time.Location) time.Time {
	sec, frac := math.Modf(heure)
	t := time.Unix(int64(sec), int64(frac*1e9))
	if fuseau != nil {
		return t.In(fuseau)
	}
	return t.Local()
}

// textWrap reproduit textwrap.wrap(..., break_long_words=False, break_on_hyphens=False) en runes.
func textWrap(texte string, width int, initialIndent, subsequentIndent string) []string {
	// Remplace les blancs de contrôle (\t\n\v\f\r) par ' ' (replace_whitespace=True de Python)
	var norm strings.Builder
	for _, r := range texte {
		switch r {
		case '\t', '\n', '\v', '\f', '\r':
			norm.WriteByte(' ')
		default:
			norm.WriteRune(r)
		}
	}
	s := norm.String()
	// Découpe en chunks alternés blancs / non-blancs
	var chunks []string
	i := 0
	runes := []rune(s)
	for i < len(runes) {
		isSp := unicode.IsSpace(runes[i])
		j := i + 1
		for j < len(runes) && unicode.IsSpace(runes[j]) == isSp {
			j++
		}
		chunks = append(chunks, string(runes[i:j]))
		i = j
	}
	// Inverse pour popper depuis la fin comme Python textwrap._wrap_chunks
	for l, r := 0, len(chunks)-1; l < r; l, r = l+1, r-1 {
		chunks[l], chunks[r] = chunks[r], chunks[l]
	}

	var lines []string
	for len(chunks) > 0 {
		var curLine []string
		curLen := 0
		indent := subsequentIndent
		if len(lines) == 0 {
			indent = initialIndent
		}
		w := width - len([]rune(indent))
		if len(lines) > 0 && strings.TrimSpace(chunks[len(chunks)-1]) == "" {
			chunks = chunks[:len(chunks)-1]
		}
		for len(chunks) > 0 {
			top := chunks[len(chunks)-1]
			l := len([]rune(top))
			if curLen+l <= w {
				curLine = append(curLine, top)
				chunks = chunks[:len(chunks)-1]
				curLen += l
			} else {
				break
			}
		}
		if len(chunks) > 0 && len([]rune(chunks[len(chunks)-1])) > w && len(curLine) == 0 {
			curLine = append(curLine, chunks[len(chunks)-1])
			chunks = chunks[:len(chunks)-1]
		}
		if len(curLine) > 0 && strings.TrimSpace(curLine[len(curLine)-1]) == "" {
			curLine = curLine[:len(curLine)-1]
		}
		if len(curLine) > 0 {
			lines = append(lines, indent+strings.Join(curLine, ""))
		}
	}
	return lines
}

// RenduFil écrit un flux d'évènements en texte pur (avec couleurs ANSI facultatives).
type RenduFil struct {
	Sortie  io.Writer
	Couleur bool
	Largeur int
	Fuseau  *time.Location
	Liens   *LiensNumerotes
}

// NewRenduFil crée un RenduFil (largeur minimale 40).
func NewRenduFil(sortie io.Writer, couleur bool, largeur int, fuseau *time.Location) *RenduFil {
	if largeur < 40 {
		largeur = 40
	}
	return &RenduFil{
		Sortie:  sortie,
		Couleur: couleur,
		Largeur: largeur,
		Fuseau:  fuseau,
		Liens:   NewLiensNumerotes(),
	}
}

func (r *RenduFil) colorer(sym string) string {
	if !r.Couleur {
		return sym
	}
	if code, ok := couleursFil[sym]; ok {
		return fmt.Sprintf("\x1b[%sm%s\x1b[0m", code, sym)
	}
	return sym
}

func (r *RenduFil) plier(texte, premier, suite string) []string {
	lignes := textWrap(texte, r.Largeur, premier, suite)
	if len(lignes) == 0 {
		return []string{strings.TrimRight(premier, " ")}
	}
	return lignes
}

// Afficher rend un évènement sur Sortie.
func (r *RenduFil) Afficher(ev Evenement) {
	liens := r.Liens.Ajouter(ev.Liens)
	if !AffichableEnFil(ev) {
		return
	}
	sym := SymboleEvenement(ev)
	t := instant(ev.Heure, r.Fuseau)
	premier := t.Format("15:04:05") + "  "
	suite := strings.Repeat(" ", IndentFil)
	corps := strings.TrimSpace(SansANSI(ev.Texte))
	for {
		runes := []rune(corps)
		if len(runes) >= 2 && strings.ContainsRune(SymbolesTexte, runes[0]) && runes[1] == ' ' {
			corps = strings.TrimLeft(string(runes[2:]), " \t")
		} else {
			break
		}
	}
	if ev.HasEtape && ev.Etape != "" && !sansIdentifiant[ev.Type] {
		corps = fmt.Sprintf("%s — %s", ev.Etape, corps)
	}
	lignes := r.plier(sym+" "+corps, premier, suite)
	if r.Couleur && len(lignes) > 0 {
		l0Runes := []rune(lignes[0])
		pLen := len([]rune(premier))
		if pLen < len(l0Runes) {
			lignes[0] = string(l0Runes[:pLen]) + r.colorer(sym) + string(l0Runes[pLen+1:])
		}
	}
	for _, paragraphe := range asStringSlice(ev.Donnees["details"]) {
		if strings.TrimSpace(paragraphe) != "" {
			lignes = append(lignes, r.plier(SansANSI(paragraphe), suite, suite)...)
		}
	}
	for _, brute := range asStringSlice(ev.Donnees["details_brut"]) {
		lignes = append(lignes, suite+strings.TrimRight(SansANSI(brute), " \t\r\n"))
	}
	if ev.Type == "verdict" {
		if sansObj := asStringSlice(ev.Donnees["sans_objet"]); len(sansObj) > 0 {
			lignes = append(lignes, r.plier("– étapes sans objet (non obligatoires, non observées) : "+strings.Join(sansObj, ", "), suite, suite)...)
		}
		for _, imp := range asStringSlice(ev.Donnees["imprevus"]) {
			lignes = append(lignes, r.plier("· imprévu : "+imp, suite, suite)...)
		}
	}
	for _, lk := range liens {
		cible := lk.Commande
		if cible == "" {
			cible = lk.URL
		}
		lignes = append(lignes, fmt.Sprintf("%s[%d] %s  %s", suite, lk.N, lk.Libelle, cible))
	}
	_, _ = io.WriteString(r.Sortie, strings.Join(lignes, "\n")+"\n")
}

// RenduJson écrit un flux d'évènements en JSON Lines.
type RenduJson struct {
	Sortie io.Writer
	Fuseau *time.Location
	Liens  *LiensNumerotes
}

func NewRenduJson(sortie io.Writer, fuseau *time.Location) *RenduJson {
	return &RenduJson{
		Sortie: sortie,
		Fuseau: fuseau,
		Liens:  NewLiensNumerotes(),
	}
}

func isoSeconds(t time.Time) string {
	// Python datetime.isoformat(timespec="seconds") formate l'offset UTC en "+00:00"
	_, offset := t.Zone()
	if offset == 0 {
		return t.Format("2006-01-02T15:04:05") + "+00:00"
	}
	return t.Format("2006-01-02T15:04:05-07:00")
}

func marshalNoEscape(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	b := buf.Bytes()
	if len(b) > 0 && b[len(b)-1] == '\n' {
		b = b[:len(b)-1]
	}
	return b, nil
}

// Afficher écrit un objet JSON sur une ligne.
func (r *RenduJson) Afficher(ev Evenement) {
	liensNum := r.Liens.Ajouter(ev.Liens)
	liensJSON := make([]map[string]any, 0, len(liensNum))
	for _, lk := range liensNum {
		m := map[string]any{
			"n":       lk.N,
			"libelle": lk.Libelle,
			"url":     lk.URL,
		}
		if lk.Platform != "" {
			m["platform"] = lk.Platform
		}
		if lk.Context != "" {
			m["context"] = lk.Context
		}
		if lk.Commande != "" {
			m["commande"] = lk.Commande
		}
		liensJSON = append(liensJSON, m)
	}

	var etapeVal any
	if ev.HasEtape {
		etapeVal = ev.Etape
	}
	type kv struct {
		k string
		v any
	}
	champs := []kv{
		{"heure", isoSeconds(instant(ev.Heure, r.Fuseau))},
		{"type", ev.Type},
		{"etape", etapeVal},
		{"gravite", ev.Gravite},
		{"texte", ev.Texte},
		{"liens", liensJSON},
	}
	baseKeys := strSet("heure", "type", "etape", "gravite", "texte", "liens")
	var extraKeys []string
	for k := range ev.Donnees {
		if !baseKeys[k] {
			extraKeys = append(extraKeys, k)
		}
	}
	sort.Strings(extraKeys)
	for _, k := range extraKeys {
		champs = append(champs, kv{k, ev.Donnees[k]})
	}

	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, c := range champs {
		if i > 0 {
			buf.WriteString(", ")
		}
		kb, _ := marshalNoEscape(c.k)
		vb, err := marshalNoEscape(c.v)
		if err != nil {
			vb, _ = marshalNoEscape(fmt.Sprint(c.v))
		}
		buf.Write(kb)
		buf.WriteString(": ")
		buf.Write(vb)
	}
	buf.WriteString("}\n")
	_, _ = r.Sortie.Write(buf.Bytes())
}
