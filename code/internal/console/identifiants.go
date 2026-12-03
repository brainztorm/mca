package console

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Constantes d'identification et de masquage des mots de passe de laboratoire (C-077).
var (
	NomsIdentifiants  = []string{"FORGEJO_ADMIN_PASSWORD", "SONAR_ADMIN_PASSWORD"}
	FichierSecrets    = "mca.secrets.env"
	CheminSecretsRel  = filepath.Join(".local", "secrets", FichierSecrets)
	FichierEnvRel     = filepath.Join("config", "mca.env")
	FichierExempleRel = filepath.Join("config", "mca.secrets.env.example")
)

const (
	SourceLaboratoire = "laboratoire"
	SourceAucune      = "aucune"

	TexteLaboratoire = "mots de passe de laboratoire par défaut : à changer pour un usage durable (docs/manuals/administrator/operating-principles.md)"
	TexteMasque      = "mot de passe : masqué (sortie non interactive)"
	TexteAVoir       = "mot de passe : voir mca.secrets.env"
)

var reNomVarEnv = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// ResultatMotsDePasse contient les mots de passe résolus et leur origine.
type ResultatMotsDePasse struct {
	Valeurs map[string]string
	Source  string
}

// LireFichierEnv lit un fichier `NOM=valeur` ligne à ligne comme le Day-0 (sans jamais rien exécuter).
func LireFichierEnv(chemin string) map[string]string {
	valeurs := make(map[string]string)
	b, err := os.ReadFile(chemin)
	if err != nil {
		return valeurs
	}
	maison, _ := os.UserHomeDir()
	for _, ligne := range splitLines(string(b)) {
		cle, valeur, ok := strings.Cut(ligne, "=")
		if !ok || strings.HasPrefix(cle, "#") || !reNomVarEnv.MatchString(cle) {
			continue
		}
		valeur = strings.TrimPrefix(valeur, `"`)
		valeur = strings.TrimSuffix(valeur, `"`)
		valeur = strings.TrimPrefix(valeur, "'")
		valeur = strings.TrimSuffix(valeur, "'")
		if _, existe := valeurs[cle]; !existe {
			valeurs[cle] = strings.ReplaceAll(valeur, "${HOME}", maison)
		}
	}
	return valeurs
}

// MotsDePasse résout FORGEJO_ADMIN_PASSWORD et SONAR_ADMIN_PASSWORD selon la priorité exacte du Day-0.
func MotsDePasse(racine string) ResultatMotsDePasse {
	return MotsDePasseAvecEnv(racine, os.LookupEnv)
}

// MotsDePasseAvecEnv résout les mots de passe avec un lecteur d'environnement injectable (tests).
func MotsDePasseAvecEnv(racine string, lookupEnv func(string) (string, bool)) ResultatMotsDePasse {
	type sourceFichier struct {
		nom     string
		contenu map[string]string
	}
	sourcesFichiers := []sourceFichier{
		{nom: FichierEnvRel, contenu: LireFichierEnv(filepath.Join(racine, FichierEnvRel))},
		{nom: FichierSecrets, contenu: LireFichierEnv(filepath.Join(racine, CheminSecretsRel))},
	}
	exemple := LireFichierEnv(filepath.Join(racine, FichierExempleRel))

	valeurs := make(map[string]string)
	var originesReelles []string
	for _, nom := range NomsIdentifiants {
		if v, ok := lookupEnv(nom); ok {
			valeurs[nom] = v
			originesReelles = append(originesReelles, "environnement")
			continue
		}
		trouve := false
		for _, sf := range sourcesFichiers {
			if v, ok := sf.contenu[nom]; ok {
				valeurs[nom] = v
				originesReelles = append(originesReelles, sf.nom)
				trouve = true
				break
			}
		}
		if !trouve {
			if v, ok := exemple[nom]; ok {
				valeurs[nom] = v
			}
		}
	}
	if len(valeurs) == 0 {
		return ResultatMotsDePasse{Valeurs: map[string]string{}, Source: SourceAucune}
	}
	source := SourceLaboratoire
	if len(originesReelles) > 0 {
		source = originesReelles[0]
	}
	return ResultatMotsDePasse{Valeurs: valeurs, Source: source}
}

// TexteMotDePasse retourne le texte "mot de passe : ..." d'une entrée identifiants, ou ("", false) sans mot de passe propre.
func TexteMotDePasse(ident map[string]string, mots *ResultatMotsDePasse, montrer bool) (string, bool) {
	nom := ident["mot_de_passe"]
	if nom == "" {
		return "", false
	}
	if !montrer {
		return TexteMasque, true
	}
	if mots != nil {
		if v := mots.Valeurs[nom]; v != "" {
			return fmt.Sprintf("mot de passe : %s", v), true
		}
	}
	return TexteAVoir, true
}

// NoteSource retourne la note d'avertissement lorsque les mots de passe viennent des valeurs de laboratoire.
func NoteSource(mots *ResultatMotsDePasse) string {
	if mots != nil && mots.Source == SourceLaboratoire {
		return TexteLaboratoire
	}
	return ""
}
