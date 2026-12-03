package console

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Pastilles associe les pastilles Unicode de l'index du manuel aux niveaux de risque.
var Pastilles = map[string]string{
	"🟢": "vert",
	"🟠": "orange",
	"🔴": "rouge",
}

// CheminManuelDefaut retourne le chemin par défaut vers docs/manuals/commands/all-commands.md.
func CheminManuelDefaut(racine string) string {
	return filepath.Join(racine, "docs", "manuals", "commands", "all-commands.md")
}

// LigneIndex représente une ligne du tableau "## Index" du manuel des commandes.
type LigneIndex struct {
	Cellule string
	Risques map[string]bool
	Role    string
	Ancre   string
}

var (
	reTitreIndex       = regexp.MustCompile(`^##\s+Index\s*$`)
	reTitreMD          = regexp.MustCompile(`^(#{1,6})\s`)
	reTitreNiveau      = regexp.MustCompile(`^(#{1,6}) `)
)

// LireManuel lit le texte UTF-8 de la page de manuel des commandes.
func LireManuel(chemin string) (string, error) {
	b, err := os.ReadFile(chemin)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// Normaliser retire les accents graves, remplace `\|` par `|` et réduit les espaces multiples.
func Normaliser(cellule string) string {
	texte := strings.ReplaceAll(cellule, `\|`, "|")
	texte = strings.ReplaceAll(texte, "`", "")
	return strings.Join(strings.Fields(texte), " ")
}

// splitLines reproduit str.splitlines() de Python sur les fins de ligne usuelles (\r\n, \n, \r).
func splitLines(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

// cellules découpe une ligne de tableau Markdown en cellules sans couper sur `\|`.
func cellules(ligne string) []string {
	interieur := strings.TrimSpace(ligne)
	interieur = strings.TrimPrefix(interieur, "|")
	if strings.HasSuffix(interieur, "|") && !strings.HasSuffix(interieur, `\|`) {
		interieur = interieur[:len(interieur)-1]
	}
	var out []string
	var cur strings.Builder
	for i := 0; i < len(interieur); i++ {
		if interieur[i] == '|' && (i == 0 || interieur[i-1] != '\\') {
			out = append(out, strings.TrimSpace(cur.String()))
			cur.Reset()
		} else {
			cur.WriteByte(interieur[i])
		}
	}
	out = append(out, strings.TrimSpace(cur.String()))
	return out
}

func estSeparateurTableau(s string) bool {
	if s == "" {
		return true
	}
	for _, r := range s {
		if r != '-' && r != ':' && r != ' ' {
			return false
		}
	}
	return true
}

// LireIndex extrait les lignes du tableau situé sous "## Index".
func LireIndex(texte string) []LigneIndex {
	lignes := splitLines(texte)
	debut := -1
	for i, l := range lignes {
		if reTitreIndex.MatchString(l) {
			debut = i
			break
		}
	}
	if debut < 0 {
		return nil
	}
	var resultat []LigneIndex
	for _, ligne := range lignes[debut+1:] {
		if reTitreMD.MatchString(ligne) || strings.TrimSpace(ligne) == "---" {
			break
		}
		if !strings.HasPrefix(strings.TrimLeft(ligne, " \t"), "|") {
			continue
		}
		cels := cellules(ligne)
		if len(cels) < 4 {
			continue
		}
		cellule := Normaliser(cels[0])
		if cellule == "Commande" || estSeparateurTableau(cellule) {
			continue
		}
		risques := make(map[string]bool)
		for pastille, risque := range Pastilles {
			if strings.Contains(cels[1], pastille) {
				risques[risque] = true
			}
		}
		resultat = append(resultat, LigneIndex{
			Cellule: cellule,
			Risques: risques,
			Role:    Normaliser(cels[2]),
			Ancre:   strings.TrimSpace(cels[3]),
		})
	}
	return resultat
}

type titreManuel struct {
	niveau int
	ligne  string
	num    int
}

func titresManuel(texte string) []titreManuel {
	var resultat []titreManuel
	dansCode := false
	for n, ligne := range splitLines(texte) {
		if strings.HasPrefix(strings.TrimLeft(ligne, " \t"), "```") {
			dansCode = !dansCode
			continue
		}
		if dansCode {
			continue
		}
		m := reTitreNiveau.FindStringSubmatch(ligne)
		if m != nil {
			resultat = append(resultat, titreManuel{
				niveau: len(m[1]),
				ligne:  ligne,
				num:    n,
			})
		}
	}
	return resultat
}

func motifTitreAncre(ancre string) *regexp.Regexp {
	return regexp.MustCompile(`^#{2,3} ` + regexp.QuoteMeta(ancre) + `(?:\. | )`)
}

// Paragraphe extrait le texte d'une section identifiée par son ancre ("2.3", "7", ...).
func Paragraphe(texte, ancre string) string {
	motif := motifTitreAncre(ancre)
	lignes := splitLines(texte)
	titres := titresManuel(texte)
	for i, t := range titres {
		if (t.niveau == 2 || t.niveau == 3) && motif.MatchString(t.ligne) {
			fin := len(lignes)
			for _, t2 := range titres[i+1:] {
				if t2.niveau <= t.niveau {
					fin = t2.num
					break
				}
			}
			corps := append([]string(nil), lignes[t.num:fin]...)
			for len(corps) > 0 {
				trimmed := strings.TrimSpace(corps[len(corps)-1])
				if trimmed == "" || trimmed == "---" {
					corps = corps[:len(corps)-1]
				} else {
					break
				}
			}
			return strings.Join(corps, "\n") + "\n"
		}
	}
	return ""
}

// AncreExiste indique si une ancre existe dans la page de manuel.
func AncreExiste(texte, ancre string) bool {
	return Paragraphe(texte, ancre) != ""
}

// TitreFamille retourne le titre `##` du numéro principal de l'ancre, sans "N. " ni accents graves.
func TitreFamille(texte, ancre string) string {
	principal := strings.SplitN(ancre, ".", 2)[0]
	motif := regexp.MustCompile(`^## ` + regexp.QuoteMeta(principal) + `\. (.*)$`)
	for _, t := range titresManuel(texte) {
		if t.niveau == 2 {
			if m := motif.FindStringSubmatch(t.ligne); m != nil {
				return Normaliser(m[1])
			}
		}
	}
	return ""
}
