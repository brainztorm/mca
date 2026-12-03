package console

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
)

// RisquesCatalogue énumère les niveaux de risque valides dans commands.toml.
var RisquesCatalogue = []string{"vert", "orange", "rouge"}

// TypesParametre énumère les types de paramètres valides.
var TypesParametre = []string{"projet", "texte", "fichier", "choix"}

// IndexNonLancables liste les lignes d'index affichées pour information seulement.
var IndexNonLancables = []string{
	"mca-platform day0 --reinstall-infra-repo",
	"mca-restore …",
}

var (
	champsObligatoiresCatalogue = []string{
		"id", "index", "commande", "risque", "ancre",
		"lancable", "confirmation_interne", "saisie_possible", "duree_s",
	}
	reParametreCatalogue = regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_]*)\}`)
	reIDCommande         = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

// ErreurCatalogue signale un fichier commands.toml mal formé.
type ErreurCatalogue struct {
	Message string
}

func (e *ErreurCatalogue) Error() string { return e.Message }

// Parametre représente un paramètre déclaré pour une commande du catalogue.
type Parametre struct {
	Nom              string
	Type             string
	Obligatoire      bool
	HasObligatoire   bool
	ObligatoireValid bool
	Choix            []string
	ChoixValide      bool
	Brut             map[string]any
}

// Commande représente une entrée de commands.toml.
type Commande struct {
	ID                  string
	Index               string
	Commande            []string
	Risque              string
	Ancre               string
	Lancable            bool
	ConfirmationInterne bool
	SaisiePossible      bool
	DureeS              float64
	Parametres          []Parametre
}

// CheminCatalogueDefaut retourne le chemin par défaut de commands.toml.
func CheminCatalogueDefaut(racine string) string {
	return filepath.Join(racine, "code", "internal", "console", "commands.toml")
}

func asNumber(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case float64:
		return n, true
	default:
		return 0, false
	}
}

func formatPyList(items []string) string {
	quoted := make([]string, len(items))
	for i, s := range items {
		quoted[i] = "'" + s + "'"
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

func parserCommande(brut map[string]any, rang int) (Commande, error) {
	var manquants []string
	for _, c := range champsObligatoiresCatalogue {
		if _, ok := brut[c]; !ok {
			manquants = append(manquants, c)
		}
	}
	idStr := "?"
	if v, ok := brut["id"]; ok {
		idStr = fmt.Sprint(v)
	}
	if len(manquants) > 0 {
		return Commande{}, &ErreurCatalogue{Message: fmt.Sprintf("entrée n° %d (%s) : champs manquants %s", rang, idStr, formatPyList(manquants))}
	}
	autorises := make(map[string]bool, len(champsObligatoiresCatalogue)+1)
	for _, c := range champsObligatoiresCatalogue {
		autorises[c] = true
	}
	autorises["parametres"] = true
	var inconnus []string
	for k := range brut {
		if !autorises[k] {
			inconnus = append(inconnus, k)
		}
	}
	sort.Strings(inconnus)
	if len(inconnus) > 0 {
		return Commande{}, &ErreurCatalogue{Message: fmt.Sprintf("entrée n° %d (%s) : champs inconnus %s", rang, idStr, formatPyList(inconnus))}
	}

	rawCmd, ok := brut["commande"].([]any)
	if !ok || len(rawCmd) == 0 {
		return Commande{}, &ErreurCatalogue{Message: fmt.Sprintf("entrée %s : « commande » doit être une liste non vide de chaînes", idStr)}
	}
	argv := make([]string, len(rawCmd))
	for i, a := range rawCmd {
		s, ok := a.(string)
		if !ok {
			return Commande{}, &ErreurCatalogue{Message: fmt.Sprintf("entrée %s : « commande » doit être une liste non vide de chaînes", idStr)}
		}
		argv[i] = s
	}

	boolVals := make(map[string]bool, 3)
	for _, champ := range []string{"lancable", "confirmation_interne", "saisie_possible"} {
		b, ok := brut[champ].(bool)
		if !ok {
			return Commande{}, &ErreurCatalogue{Message: fmt.Sprintf("entrée %s : « %s » doit être un booléen", idStr, champ)}
		}
		boolVals[champ] = b
	}
	dureeS, ok := asNumber(brut["duree_s"])
	if !ok {
		return Commande{}, &ErreurCatalogue{Message: fmt.Sprintf("entrée %s : « duree_s » doit être un nombre", idStr)}
	}

	strVals := make(map[string]string, 4)
	for _, champ := range []string{"id", "index", "risque", "ancre"} {
		s, ok := brut[champ].(string)
		if !ok {
			return Commande{}, &ErreurCatalogue{Message: fmt.Sprintf("entrée %s : « %s » doit être une chaîne", idStr, champ)}
		}
		strVals[champ] = s
	}

	var params []Parametre
	if rawParams, exists := brut["parametres"]; exists {
		list, ok := rawParams.([]any)
		if !ok {
			if maps, ok2 := rawParams.([]map[string]any); ok2 {
				list = make([]any, len(maps))
				for i, m := range maps {
					list[i] = m
				}
				ok = true
			}
		}
		if !ok {
			return Commande{}, &ErreurCatalogue{Message: fmt.Sprintf("entrée %s : « parametres » doit être une liste de tables", idStr)}
		}
		for _, item := range list {
			tbl, ok := item.(map[string]any)
			if !ok {
				return Commande{}, &ErreurCatalogue{Message: fmt.Sprintf("entrée %s : « parametres » doit être une liste de tables", idStr)}
			}
			p := Parametre{
				Obligatoire:      true,
				ObligatoireValid: true,
				Brut:             make(map[string]any, len(tbl)),
			}
			for k, v := range tbl {
				p.Brut[k] = v
			}
			if nom, ok := tbl["nom"].(string); ok {
				p.Nom = nom
			}
			if typ, ok := tbl["type"].(string); ok {
				p.Type = typ
			}
			if rawOblig, has := tbl["obligatoire"]; has {
				p.HasObligatoire = true
				if b, ok := rawOblig.(bool); ok {
					p.Obligatoire = b
					p.ObligatoireValid = true
				} else {
					p.ObligatoireValid = false
				}
			}
			if rawChoix, has := tbl["choix"]; has {
				if arr, ok := rawChoix.([]any); ok && len(arr) > 0 {
					choix := make([]string, 0, len(arr))
					allStr := true
					for _, c := range arr {
						if s, ok := c.(string); ok {
							choix = append(choix, s)
						} else {
							allStr = false
						}
					}
					if allStr {
						p.Choix = choix
						p.ChoixValide = true
					}
				}
			}
			params = append(params, p)
		}
	}

	return Commande{
		ID:                  strVals["id"],
		Index:               strVals["index"],
		Commande:            argv,
		Risque:              strVals["risque"],
		Ancre:               strVals["ancre"],
		Lancable:            boolVals["lancable"],
		ConfirmationInterne: boolVals["confirmation_interne"],
		SaisiePossible:      boolVals["saisie_possible"],
		DureeS:              dureeS,
		Parametres:          params,
	}, nil
}

// FamilleCommandes regroupe des commandes du catalogue sous un titre de section non vide.
type FamilleCommandes struct {
	Titre     string
	Commandes []Commande
}

// FamillesNonVides regroupe les commandes par famille du manuel en masquant toute section devenue vide.
func FamillesNonVides(commandes []Commande, texteManuel string) []FamilleCommandes {
	var ordre []string
	groupes := make(map[string][]Commande)
	for _, c := range commandes {
		titre := Famille(c, texteManuel)
		if titre == "" {
			titre = "Autres commandes"
		}
		if _, ok := groupes[titre]; !ok {
			ordre = append(ordre, titre)
		}
		groupes[titre] = append(groupes[titre], c)
	}
	out := make([]FamilleCommandes, 0, len(ordre))
	for _, titre := range ordre {
		if len(groupes[titre]) > 0 {
			out = append(out, FamilleCommandes{Titre: titre, Commandes: groupes[titre]})
		}
	}
	return out
}

// ChargerCatalogue charge et vérifie la forme de toutes les entrées de commands.toml.
func ChargerCatalogue(cheminTOML string) ([]Commande, error) {
	var donnees map[string]any
	if _, err := toml.DecodeFile(cheminTOML, &donnees); err != nil {
		return nil, err
	}
	raw, exists := donnees["commande"]
	if !exists {
		return nil, nil
	}
	var items []map[string]any
	switch v := raw.(type) {
	case []map[string]any:
		items = v
	case []any:
		for _, elem := range v {
			m, ok := elem.(map[string]any)
			if !ok {
				return nil, &ErreurCatalogue{Message: "entrée [[commande]] mal formée"}
			}
			items = append(items, m)
		}
	default:
		return nil, &ErreurCatalogue{Message: "« commande » doit être une liste de tables"}
	}
	out := make([]Commande, 0, len(items))
	for i, brut := range items {
		cmd, err := parserCommande(brut, i+1)
		if err != nil {
			return nil, err
		}
		out = append(out, cmd)
	}
	return out, nil
}

// Famille retourne le titre de famille d'une commande à partir de la page de manuel.
func Famille(cmd Commande, texteManuel string) string {
	return TitreFamille(texteManuel, cmd.Ancre)
}

func mapKeysSorted(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k, v := range m {
		if v {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

// VerifierCatalogue contrôle la cohérence entre commands.toml et docs/manuals/commands/all-commands.md.
func VerifierCatalogue(catalogue []Commande, lignesIndex []LigneIndex, texteManuel string) []string {
	var erreurs []string
	parCellule := make(map[string]LigneIndex)
	for _, ligne := range lignesIndex {
		if _, exists := parCellule[ligne.Cellule]; !exists {
			parCellule[ligne.Cellule] = ligne
		}
	}
	entreesParIndex := make(map[string][]Commande)
	for _, c := range catalogue {
		entreesParIndex[c.Index] = append(entreesParIndex[c.Index], c)
	}

	for _, ligne := range lignesIndex {
		entrees := entreesParIndex[ligne.Cellule]
		if len(entrees) == 0 {
			erreurs = append(erreurs, fmt.Sprintf("ligne d'index sans entrée au catalogue : %s", ligne.Cellule))
			continue
		}
		risques := make(map[string]bool)
		for _, e := range entrees {
			risques[e.Risque] = true
		}
		rCat := mapKeysSorted(risques)
		rIdx := mapKeysSorted(ligne.Risques)
		if !slices.Equal(rCat, rIdx) {
			erreurs = append(erreurs, fmt.Sprintf("risques différents pour « %s » : catalogue %s, index %s",
				ligne.Cellule, formatPyList(rCat), formatPyList(rIdx)))
		}
	}

	vus := make(map[string]bool)
	for _, c := range catalogue {
		if vus[c.ID] {
			erreurs = append(erreurs, fmt.Sprintf("id en double : %s", c.ID))
		}
		vus[c.ID] = true
		if !reIDCommande.MatchString(c.ID) {
			erreurs = append(erreurs, fmt.Sprintf("%s : id invalide (minuscules, chiffres et tirets)", c.ID))
		}
		if _, ok := parCellule[c.Index]; !ok {
			erreurs = append(erreurs, fmt.Sprintf("%s : index sans ligne correspondante dans la page de manuel : %s", c.ID, c.Index))
		}
		if !slices.Contains(RisquesCatalogue, c.Risque) {
			erreurs = append(erreurs, fmt.Sprintf("%s : risque inconnu « %s »", c.ID, c.Risque))
		}
		if !AncreExiste(texteManuel, c.Ancre) {
			erreurs = append(erreurs, fmt.Sprintf("%s : ancre introuvable dans la page de manuel : %s", c.ID, c.Ancre))
		}

		noms := make([]string, 0, len(c.Parametres))
		nomsSet := make(map[string]bool, len(c.Parametres))
		for _, p := range c.Parametres {
			noms = append(noms, p.Nom)
			nomsSet[p.Nom] = true
		}
		if len(nomsSet) != len(noms) {
			erreurs = append(erreurs, fmt.Sprintf("%s : paramètres en double %s", c.ID, formatPyList(noms)))
		}
		for _, p := range c.Parametres {
			if !slices.Contains(TypesParametre, p.Type) {
				erreurs = append(erreurs, fmt.Sprintf("%s : paramètre %s de type inconnu « %s »", c.ID, p.Nom, p.Type))
			}
			if p.HasObligatoire && !p.ObligatoireValid {
				erreurs = append(erreurs, fmt.Sprintf("%s : paramètre %s : « obligatoire » doit être un booléen", c.ID, p.Nom))
			}
			if p.Type == "choix" && !p.ChoixValide {
				erreurs = append(erreurs, fmt.Sprintf("%s : paramètre %s de type choix sans liste « choix »", c.ID, p.Nom))
			}
		}

		utilises := make(map[string]bool)
		for _, arg := range c.Commande {
			for _, m := range reParametreCatalogue.FindAllStringSubmatch(arg, -1) {
				utilises[m[1]] = true
			}
		}
		var nonDeclares []string
		for nom := range utilises {
			if !nomsSet[nom] {
				nonDeclares = append(nonDeclares, nom)
			}
		}
		sort.Strings(nonDeclares)
		for _, nom := range nonDeclares {
			erreurs = append(erreurs, fmt.Sprintf("%s : paramètre {%s} du gabarit non déclaré", c.ID, nom))
		}
		var nonUtilises []string
		for nom := range nomsSet {
			if !utilises[nom] {
				nonUtilises = append(nonUtilises, nom)
			}
		}
		sort.Strings(nonUtilises)
		for _, nom := range nonUtilises {
			erreurs = append(erreurs, fmt.Sprintf("%s : paramètre %s déclaré mais absent du gabarit", c.ID, nom))
		}

		contientAuto := contientConfirmationAuto(c.Commande)
		if !contientAuto {
			for _, p := range c.Parametres {
				if contientConfirmationAuto(p.Choix) {
					contientAuto = true
					break
				}
			}
		}
		if contientAuto {
			erreurs = append(erreurs, fmt.Sprintf("%s : le gabarit contient --oui ou --yes (la console ne répond jamais à la place de l'utilisateur)", c.ID))
		}
		if c.ConfirmationInterne && !c.SaisiePossible {
			erreurs = append(erreurs, fmt.Sprintf("%s : confirmation_interne sans saisie_possible", c.ID))
		}
		nonLancableAttendue := slices.Contains(IndexNonLancables, c.Index)
		if c.Lancable == nonLancableAttendue {
			erreurs = append(erreurs, fmt.Sprintf("%s : lancable = %v incohérent avec la ligne « %s »", c.ID, c.Lancable, c.Index))
		}
	}
	for _, cellule := range IndexNonLancables {
		if _, ok := parCellule[cellule]; !ok {
			erreurs = append(erreurs, fmt.Sprintf("ligne non lançable attendue absente de l'index : %s", cellule))
		}
	}
	return erreurs
}
