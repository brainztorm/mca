package console

import (
	"bytes"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Constantes d'affichage et de lecture des tickets (issues/).
var (
	TempsTickets  = []string{"past", "present", "future"}
	NomsTemps     = map[string]string{"past": "Passé", "present": "Présent", "future": "Futur"}
	OrdreCurseur  = []string{"present", "future", "past"}
	OrdreFichiers = []string{"issue.md", "comments.md", "research.md", "design.md", "plan.md"}
)

type repereDef struct {
	etiquette string
	signe     string
}

var ReperesTickets = []repereDef{
	{"in progress", "●"},
	{"question", "?"},
	{"wontfix", "✗"},
	{"duplicate", "="},
}

const (
	LegendeTickets = "? question · ● en cours · ✗ abandonné · = doublon"
	LimiteMarkdown = 200 * 1024
	TitreIllisible = "(titre illisible)"
)

var (
	reCaseACocher  = regexp.MustCompile(`^(\s*(?:[-*+]|\d+[.)])\s+)\[([ xX])\](\s|$)`)
	reDebutBloc    = regexp.MustCompile("^ {0,3}(```|~~~)")
	reNumeroTicket = regexp.MustCompile(`^\d{4}$`)
)

// Ticket représente un ticket lu dans issues/<temps>/<NNNN>/.
type Ticket struct {
	Numero     int
	Temps      string
	Dossier    string
	Titre      string
	Etiquettes []string
	Fichiers   []string
}

// Ident retourne "MCA-<numero>".
func (t Ticket) Ident() string {
	return fmt.Sprintf("MCA-%d", t.Numero)
}

// ContenuTicketResult représente le rendu préparé d'un fichier de ticket.
type ContenuTicketResult struct {
	Genre string // "markdown", "texte", "binaire", "erreur"
	Texte string
}

func sansGuillemets(valeur string) string {
	valeur = strings.TrimSpace(valeur)
	if len(valeur) >= 2 && valeur[0] == valeur[len(valeur)-1] && (valeur[0] == '"' || valeur[0] == '\'') {
		return valeur[1 : len(valeur)-1]
	}
	return valeur
}

// LireEnTeteTicket extrait (titre, étiquettes, corps) de l'en-tête YAML `---` d'un issue.md.
func LireEnTeteTicket(texte string) (string, bool, []string, string) {
	lignes := strings.Split(texte, "\n")
	if len(lignes) == 0 || lignes[0] != "---" {
		return "", false, nil, texte
	}
	fin := -1
	for i := 1; i < len(lignes); i++ {
		if lignes[i] == "---" {
			fin = i
			break
		}
	}
	if fin < 0 {
		return "", false, nil, texte
	}
	var titre string
	hasTitre := false
	var etiquettes []string
	for _, ligne := range lignes[1:fin] {
		if strings.HasPrefix(ligne, "title:") {
			v := sansGuillemets(ligne[len("title:"):])
			if v != "" {
				titre = v
				hasTitre = true
			} else {
				titre = ""
				hasTitre = false
			}
		} else if strings.HasPrefix(ligne, "labels:") {
			valeur := strings.TrimSpace(ligne[len("labels:"):])
			if len(valeur) >= 2 && valeur[0] == '[' && valeur[len(valeur)-1] == ']' {
				etiquettes = nil
				for _, m := range strings.Split(valeur[1:len(valeur)-1], ",") {
					s := sansGuillemets(m)
					if s != "" {
						etiquettes = append(etiquettes, s)
					}
				}
			}
		}
	}
	return titre, hasTitre, etiquettes, strings.Join(lignes[fin+1:], "\n")
}

// ListerFichiersTicket liste les fichiers visibles d'un dossier de ticket.
func ListerFichiersTicket(dossier string) []string {
	var trouves []string
	_ = filepath.WalkDir(dossier, func(chemin string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if chemin == dossier {
			return nil
		}
		nom := d.Name()
		if d.IsDir() {
			if strings.HasPrefix(nom, ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(nom, ".") {
			return nil
		}
		rel, err := filepath.Rel(dossier, chemin)
		if err == nil {
			trouves = append(trouves, filepath.ToSlash(rel))
		}
		return nil
	})
	rang := func(rel string) int {
		idx := slices.Index(OrdreFichiers, rel)
		if idx >= 0 {
			return idx
		}
		return len(OrdreFichiers)
	}
	sort.Slice(trouves, func(i, j int) bool {
		ri, rj := rang(trouves[i]), rang(trouves[j])
		if ri != rj {
			return ri < rj
		}
		return strings.ToLower(trouves[i]) < strings.ToLower(trouves[j])
	})
	return trouves
}

func lireUnTicket(racine, temps, nom string) Ticket {
	dossier := filepath.Join(racine, "issues", temps, nom)
	titre := TitreIllisible
	var etiquettes []string
	if b, err := os.ReadFile(filepath.Join(dossier, "issue.md")); err == nil {
		t, ok, etiqs, _ := LireEnTeteTicket(string(b))
		if ok && t != "" {
			titre = t
		}
		etiquettes = etiqs
	}
	num, _ := strconv.Atoi(nom)
	return Ticket{
		Numero:     num,
		Temps:      temps,
		Dossier:    dossier,
		Titre:      titre,
		Etiquettes: etiquettes,
		Fichiers:   ListerFichiersTicket(dossier),
	}
}

// LireTickets lit les tickets de issues/{past,present,future} du plus récent au plus ancien.
// Retourne nil si racine/issues n'est pas un dossier.
func LireTickets(racine string) map[string][]Ticket {
	absRacine, err := filepath.Abs(racine)
	if err != nil {
		return nil
	}
	base := filepath.Join(absRacine, "issues")
	info, err := os.Stat(base)
	if err != nil || !info.IsDir() {
		return nil
	}
	resultat := make(map[string][]Ticket, len(TempsTickets))
	for _, temps := range TempsTickets {
		dossierTemps := filepath.Join(base, temps)
		entries, err := os.ReadDir(dossierTemps)
		var liste []Ticket
		if err == nil {
			for _, ent := range entries {
				nom := ent.Name()
				if reNumeroTicket.MatchString(nom) && nom != "0000" {
					if st, err := os.Stat(filepath.Join(dossierTemps, nom)); err == nil && st.IsDir() {
						liste = append(liste, lireUnTicket(absRacine, temps, nom))
					}
				}
			}
		}
		sort.Slice(liste, func(i, j int) bool { return liste[i].Numero > liste[j].Numero })
		resultat[temps] = liste
	}
	return resultat
}

// RepereTicket retourne le repère visuel de la première étiquette correspondante, sinon " ".
func RepereTicket(ticket Ticket) string {
	for _, r := range ReperesTickets {
		if slices.Contains(ticket.Etiquettes, r.etiquette) {
			return r.signe
		}
	}
	return " "
}

// LigneTicket formate une ligne de ticket dans une colonne.
func LigneTicket(ticket Ticket) string {
	return fmt.Sprintf("%s %s %s", RepereTicket(ticket), ticket.Ident(), ticket.Titre)
}

// CorrespondTicket indique si chaque mot du filtre figure dans le numéro, le titre ou les étiquettes.
func CorrespondTicket(ticket Ticket, filtre string) bool {
	mots := strings.Fields(strings.ToLower(filtre))
	texte := strings.ToLower(fmt.Sprintf("%s %d %s %s", ticket.Ident(), ticket.Numero, ticket.Titre, strings.Join(ticket.Etiquettes, " ")))
	for _, mot := range mots {
		if !strings.Contains(texte, mot) {
			return false
		}
	}
	return true
}

// TitreColonne formate l'en-tête d'une colonne de tickets.
func TitreColonne(temps string, montres, total int, filtre string) string {
	nom := NomsTemps[temps]
	if strings.TrimSpace(filtre) != "" {
		return fmt.Sprintf("%s (%d sur %d)", nom, montres, total)
	}
	return fmt.Sprintf("%s (%d)", nom, total)
}

// CasesMarkdown remplace `[ ]` par `☐` et `[x]`/`[X]` par `☑` hors blocs de code.
func CasesMarkdown(markdown string) string {
	lignes := strings.Split(markdown, "\n")
	sortie := make([]string, 0, len(lignes))
	cloture := ""
	for _, ligneMD := range lignes {
		if m := reDebutBloc.FindStringSubmatch(ligneMD); m != nil {
			if cloture == "" {
				cloture = m[1]
			} else if m[1] == cloture {
				cloture = ""
			}
		} else if cloture == "" {
			ligneMD = reCaseACocher.ReplaceAllStringFunc(ligneMD, func(s string) string {
				m := reCaseACocher.FindStringSubmatch(s)
				caseSym := "☑"
				if m[2] == " " {
					caseSym = "☐"
				}
				return m[1] + caseSym + m[3]
			})
		}
		sortie = append(sortie, ligneMD)
	}
	return strings.Join(sortie, "\n")
}

// TailleLisible formate une taille en octets, Ko ou Mo.
func TailleLisible(octets int) string {
	if octets < 1024 {
		return fmt.Sprintf("%d octets", octets)
	}
	if octets < 1024*1024 {
		ko := int(math.RoundToEven(float64(octets) / 1024.0))
		if ko < 1 {
			ko = 1
		}
		return fmt.Sprintf("%d Ko", ko)
	}
	mo := fmt.Sprintf("%.1f", float64(octets)/(1024.0*1024.0))
	return strings.ReplaceAll(mo, ".", ",") + " Mo"
}

// ContenuTicket retourne le contenu prêt à afficher pour le fichier rel d'un ticket.
func ContenuTicket(ticket Ticket, rel string) ContenuTicketResult {
	donnees, err := os.ReadFile(filepath.Join(ticket.Dossier, filepath.FromSlash(rel)))
	if err != nil {
		return ContenuTicketResult{Genre: "erreur", Texte: fmt.Sprintf("Lecture impossible : %v", err)}
	}
	taille := TailleLisible(len(donnees))
	if bytes.IndexByte(donnees, 0) >= 0 || !utf8.Valid(donnees) {
		ext := strings.ToUpper(strings.TrimPrefix(filepath.Ext(rel), "."))
		if ext == "" {
			ext = "sans extension"
		}
		return ContenuTicketResult{
			Genre: "binaire",
			Texte: fmt.Sprintf("Fichier binaire (%s), %s : à ouvrir hors de la console.", ext, taille),
		}
	}
	texte := string(donnees)
	if strings.HasSuffix(rel, ".md") && len(donnees) > LimiteMarkdown {
		return ContenuTicketResult{
			Genre: "texte",
			Texte: fmt.Sprintf("Fichier de %s, trop long pour la mise en forme (au-delà de 200 Ko) : affiché en texte brut.\n\n%s", taille, texte),
		}
	}
	if rel == "issue.md" {
		titre, ok, etiquettes, corps := LireEnTeteTicket(texte)
		if ok {
			liste := strings.Join(etiquettes, ", ")
			if liste == "" {
				liste = "aucune"
			}
			return ContenuTicketResult{
				Genre: "markdown",
				Texte: CasesMarkdown(fmt.Sprintf("# %s\n\nÉtiquettes : %s\n\n%s", titre, liste, strings.TrimLeft(corps, "\n"))),
			}
		}
	}
	if strings.HasSuffix(rel, ".md") {
		return ContenuTicketResult{Genre: "markdown", Texte: CasesMarkdown(texte)}
	}
	return ContenuTicketResult{Genre: "texte", Texte: texte}
}
