package console

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	BaseSessionsDefaut       = "/tmp/mca-console"
	CommandeConsole          = "console"
	MessageDejaDansLaConsole = "Vous êtes déjà dans la console."
)

// EnvPanneau définit les seules confirmations ajoutables par un panneau de l'accueil (après Oui).
var EnvPanneau = map[string]map[string]string{
	"plateforme-arreter":                 {"CONFIRM_PLATEFORME": "1"},
	"plateforme-arreter-remettre-a-zero": {"CONFIRM_PLATEFORME": "1"},
}

var (
	reProjetYAML = regexp.MustCompile(`^  - name:\s*(\S+?)\s*(?:#.*)?$`)
	reSafeShell  = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./-]+$`)
	reNonSafeNom = regexp.MustCompile(`[^A-Za-z0-9._-]+`)
)

// ShellJoin reproduit le quoting POSIX à guillemets simples.
func ShellJoin(argv []string) string {
	parts := make([]string, len(argv))
	for i, s := range argv {
		if s == "" {
			parts[i] = "''"
		} else if reSafeShell.MatchString(s) {
			parts[i] = s
		} else {
			parts[i] = "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
		}
	}
	return strings.Join(parts, " ")
}

// Confirmation décrit la confirmation exigée avant de lancer une commande.
type Confirmation struct {
	Mode     string // "aucune" | "oui_non" | "mot" | "script" | "panneau"
	Question string
	Mot      string
}

// PlanLancement décrit un lancement préparé (non encore exécuté).
type PlanLancement struct {
	Commande     Commande
	Argv         []string
	EnvSup       map[string]string
	Confirmation Confirmation
	Dossier      string
	Journal      string
}

// EntreeHistorique est une ligne enregistrée dans historique.jsonl.
type EntreeHistorique struct {
	Heure   string   `json:"heure"`
	ID      string   `json:"id"`
	Argv    []string `json:"argv"`
	Code    int      `json:"code"`
	DureeS  float64  `json:"duree_s"`
	Journal string   `json:"journal"`
}

func motConfirmation(cmd Commande, valeurs map[string]string) string {
	for _, p := range cmd.Parametres {
		if p.Type == "projet" {
			if v := strings.TrimSpace(valeurs[p.Nom]); v != "" {
				return v
			}
		}
	}
	return cmd.ID
}

// ConfirmationCommande retourne la règle de confirmation applicable à une commande du catalogue.
func ConfirmationCommande(cmd Commande, valeurs map[string]string) (Confirmation, error) {
	argv, err := ConstruireArgv(cmd, valeurs)
	if err != nil {
		return Confirmation{}, err
	}
	ligne := ShellJoin(argv)
	if cmd.ConfirmationInterne {
		return Confirmation{Mode: "script"}, nil
	}
	if cmd.Risque == "vert" {
		return Confirmation{Mode: "aucune"}, nil
	}
	if cmd.Risque == "orange" {
		return Confirmation{Mode: "oui_non", Question: fmt.Sprintf("Lancer ? (o/n)  %s", ligne)}, nil
	}
	mot := motConfirmation(cmd, valeurs)
	return Confirmation{
		Mode:     "mot",
		Question: fmt.Sprintf("Commande destructrice : %s. Pour la lancer, tapez « %s ».", ligne, mot),
		Mot:      mot,
	}, nil
}

// Projets retourne la liste des projets déclarés dans config/projects.yaml (dans leur ordre, sans doublon).
func Projets(racine string) []string {
	var out []string
	if b, err := os.ReadFile(filepath.Join(racine, "config", "projects.yaml")); err == nil {
		dansProjets := false
		for _, ligne := range splitLines(string(b)) {
			if strings.HasPrefix(ligne, "projects:") {
				dansProjets = true
				continue
			}
			if dansProjets && ligne != "" && !strings.HasPrefix(ligne, " ") && !strings.HasPrefix(ligne, "\t") && !strings.HasPrefix(ligne, "#") {
				break
			}
			if dansProjets {
				if m := reProjetYAML.FindStringSubmatch(ligne); m != nil {
					nom := strings.Trim(m[1], `"'`)
					if nom != "" && !slices.Contains(out, nom) {
						out = append(out, nom)
					}
				}
			}
		}
	}
	return out
}

func nomSafeSession(nom string) string {
	s := reNonSafeNom.ReplaceAllString(nom, "-")
	s = strings.Trim(s, "-.")
	if s == "" {
		return "sans-nom"
	}
	return s
}

func creerDossierSessionCommande(base, idCommande string, maintenant time.Time) (string, error) {
	if err := os.MkdirAll(base, 0o755); err != nil {
		return "", err
	}
	horodatage := maintenant.Local().Format("20060102-150405")
	radical := fmt.Sprintf("%s-commande-%s", horodatage, nomSafeSession(idCommande))
	for i := 1; ; i++ {
		nom := radical
		if i > 1 {
			nom = fmt.Sprintf("%s-%d", radical, i)
		}
		dossier := filepath.Join(base, nom)
		err := os.Mkdir(dossier, 0o755)
		if err == nil {
			return dossier, nil
		}
		if !os.IsExist(err) {
			return "", err
		}
	}
}

// PreparerLancement prépare une commande depuis "Toutes les commandes" (env_sup toujours vide).
func PreparerLancement(cmd Commande, valeurs map[string]string, baseSessions string, maintenant *time.Time) (PlanLancement, error) {
	if !cmd.Lancable {
		return PlanLancement{}, &ErreurExecution{Message: fmt.Sprintf("la commande « %s » n'est pas lançable", cmd.ID)}
	}
	argv, err := ConstruireArgv(cmd, valeurs)
	if err != nil {
		return PlanLancement{}, err
	}
	envSup := map[string]string{}
	if err := VerifierEnvSup(envSup, argv, ""); err != nil {
		return PlanLancement{}, err
	}
	conf, err := ConfirmationCommande(cmd, valeurs)
	if err != nil {
		return PlanLancement{}, err
	}
	if baseSessions == "" {
		baseSessions = BaseSessionsDefaut
	}
	t := time.Now()
	if maintenant != nil {
		t = *maintenant
	}
	dossier, err := creerDossierSessionCommande(baseSessions, cmd.ID, t)
	if err != nil {
		return PlanLancement{}, err
	}
	journal := filepath.Join(dossier, "sortie.log")
	if err := os.WriteFile(journal, nil, 0o644); err != nil {
		return PlanLancement{}, err
	}
	return PlanLancement{
		Commande:     cmd,
		Argv:         argv,
		EnvSup:       envSup,
		Confirmation: conf,
		Dossier:      dossier,
		Journal:      journal,
	}, nil
}

// PreparerGeste prépare un geste de l'accueil confirmé par son panneau (ajoute EnvPanneau si applicable).
func PreparerGeste(cmd Commande, baseSessions string, maintenant *time.Time) (PlanLancement, error) {
	if !cmd.Lancable {
		return PlanLancement{}, &ErreurExecution{Message: fmt.Sprintf("le geste « %s » n'est pas lançable", cmd.ID)}
	}
	argv, err := ConstruireArgv(cmd, nil)
	if err != nil {
		return PlanLancement{}, err
	}
	envSup := make(map[string]string)
	for k, v := range EnvPanneau[cmd.ID] {
		envSup[k] = v
	}
	if err := VerifierEnvSup(envSup, argv, ""); err != nil {
		return PlanLancement{}, err
	}
	if baseSessions == "" {
		baseSessions = BaseSessionsDefaut
	}
	t := time.Now()
	if maintenant != nil {
		t = *maintenant
	}
	dossier, err := creerDossierSessionCommande(baseSessions, cmd.ID, t)
	if err != nil {
		return PlanLancement{}, err
	}
	journal := filepath.Join(dossier, "sortie.log")
	if err := os.WriteFile(journal, nil, 0o644); err != nil {
		return PlanLancement{}, err
	}
	mode := "oui_non"
	if cmd.ConfirmationInterne {
		mode = "script"
	}
	return PlanLancement{
		Commande:     cmd,
		Argv:         argv,
		EnvSup:       envSup,
		Confirmation: Confirmation{Mode: mode},
		Dossier:      dossier,
		Journal:      journal,
	}, nil
}

// Historique mémorise les commandes lancées dans la session et les enregistre dans historique.jsonl.
type Historique struct {
	Dossier string
	Entrees []EntreeHistorique
}

func NewHistorique(dossier string) *Historique {
	return &Historique{Dossier: dossier}
}

// AjouterAvecErreur enregistre une entrée en mémoire et dans historique.jsonl, et retourne toute erreur disque.
func (h *Historique) AjouterAvecErreur(idCommande string, argv []string, code int, dureeS float64, journal string, maintenant *time.Time) (EntreeHistorique, error) {
	t := time.Now()
	if maintenant != nil {
		t = *maintenant
	}
	entree := EntreeHistorique{
		Heure:   t.Local().Format("2006-01-02 15:04:05"),
		ID:      idCommande,
		Argv:    append([]string(nil), argv...),
		Code:    code,
		DureeS:  dureeS,
		Journal: journal,
	}
	h.Entrees = append(h.Entrees, entree)
	if h.Dossier == "" {
		return entree, nil
	}
	if err := os.MkdirAll(h.Dossier, 0o755); err != nil {
		return entree, err
	}
	f, err := os.OpenFile(filepath.Join(h.Dossier, "historique.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return entree, err
	}
	enc := json.NewEncoder(f)
	enc.SetEscapeHTML(false)
	encErr := enc.Encode(entree)
	closeErr := f.Close()
	if encErr != nil {
		return entree, encErr
	}
	return entree, closeErr
}

func (h *Historique) Ajouter(idCommande string, argv []string, code int, dureeS float64, journal string, maintenant *time.Time) EntreeHistorique {
	entree, _ := h.AjouterAvecErreur(idCommande, argv, code, dureeS, journal, maintenant)
	return entree
}

func (h *Historique) Texte() string {
	if len(h.Entrees) == 0 {
		return "Aucune commande lancée dans cette session."
	}
	lignes := make([]string, len(h.Entrees))
	for i, e := range h.Entrees {
		lignes[i] = fmt.Sprintf("%s  %s  code %d  %.1f s  %s  (%s)", e.Heure, e.ID, e.Code, e.DureeS, e.Journal, ShellJoin(e.Argv))
	}
	return strings.Join(lignes, "\n")
}
