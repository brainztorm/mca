package console

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	DelaiRelevePlateformeS = 20.0
)

var (
	CommandeEtatPlateforme = []string{"mca-platform", "platform", "status", "--json"}

	GestesOrdre = []string{
		"installer", "demarrer", "production", "pause",
		"arreter", "arreter-raz", "verifier", "desinstaller",
		"commandes", "tickets", "quitter",
	}
	GestesToujours       = []string{"commandes", "tickets", "quitter"}
	GestesAvecCluster    = []string{"verifier"}
	EtatsInstallee       = []string{"pause", "production", "test", "arretee", "coupure"}
	ConfirmesParLeScript = []string{"installer", "desinstaller"}

	CommandeDuGeste = map[string]string{
		"demarrer":     "plateforme-demarrer",
		"production":   "plateforme-production",
		"pause":        "plateforme-pause",
		"arreter":      "plateforme-arreter",
		"arreter-raz":  "plateforme-arreter-remettre-a-zero",
		"verifier":     "day0-verify",
		"installer":    "setup",
		"desinstaller": "teardown-purge-images",
	}
)

// EstEnTest indique si l'état de la plateforme signale un test en cours.
func EstEnTest(etat map[string]any) bool {
	if etat == nil {
		return false
	}
	if asString(etat["etat"]) == "test" {
		return true
	}
	if b, ok := etat["test_en_cours"].(bool); ok && b {
		return true
	}
	if s, ok := etat["test_en_cours"].(string); ok && strings.TrimSpace(s) != "" {
		return true
	}
	return false
}

// LireEtatFichierLocal lit le fichier JSON d'état local (`MCA_STATE_FILE` ou `.local/state/mca-state.json`).
func LireEtatFichierLocal(racine string) map[string]any {
	chemin := os.Getenv("MCA_STATE_FILE")
	if chemin == "" {
		chemin = filepath.Join(racine, ".local", "state", "mca-state.json")
	}
	b, err := os.ReadFile(chemin)
	if err != nil {
		return nil
	}
	var donnees map[string]any
	if err := json.Unmarshal(b, &donnees); err != nil {
		return nil
	}
	return donnees
}

// ReleverPlateforme exécute `mca-platform platform status --json [--work]` via lanceur (Go natif par défaut).
func ReleverPlateforme(racine string, travail bool, lanceur LanceurScript, delaiS float64) map[string]any {
	argv := append([]string(nil), CommandeEtatPlateforme...)
	if travail {
		argv = append(argv, "--work")
	}
	if lanceur == nil {
		lanceur = LancerCommandeGo
	}
	if delaiS <= 0 {
		delaiS = DelaiRelevePlateformeS
	}
	fini, err := lanceur(argv, racine, delaiS)
	if err != nil {
		if errors.Is(err, ErrTimeout) {
			return map[string]any{"etat": "inconnu", "erreur": fmt.Sprintf("délai dépassé (%g s)", delaiS)}
		}
		return map[string]any{"etat": "inconnu", "erreur": fmt.Sprintf("impossible de lancer le relevé : %s", texteCourt(err.Error(), 200))}
	}
	if fini.ReturnCode != 0 {
		detail := texteCourt(fini.Stderr, 200)
		if detail == "" {
			detail = texteCourt(fini.Stdout, 200)
		}
		msg := fmt.Sprintf("code %d", fini.ReturnCode)
		if detail != "" {
			msg += " : " + detail
		}
		return map[string]any{"etat": "inconnu", "erreur": msg}
	}
	var parsed any
	if err := json.Unmarshal([]byte(fini.Stdout), &parsed); err != nil {
		return map[string]any{"etat": "inconnu", "erreur": fmt.Sprintf("JSON invalide : %s", texteCourt(err.Error(), 200))}
	}
	donnees, ok := parsed.(map[string]any)
	if !ok {
		return map[string]any{"etat": "inconnu", "erreur": "JSON inattendu : un objet était attendu"}
	}
	return donnees
}

// GestesActifs retourne la liste ordonnée des gestes permis depuis etat.
func GestesActifs(etat map[string]any) []string {
	nom := ""
	if etat != nil {
		nom = asString(etat["etat"])
	}
	enTest := EstEnTest(etat)
	actifs := make(map[string]bool)
	for _, g := range GestesToujours {
		actifs[g] = true
	}
	addCluster := func() {
		for _, g := range GestesAvecCluster {
			actifs[g] = true
		}
	}
	switch nom {
	case "aucun-cluster":
		actifs["installer"] = true
	case "arretee", "coupure":
		actifs["demarrer"] = true
		actifs["desinstaller"] = true
		addCluster()
	case "pause":
		actifs["production"] = true
		actifs["arreter"] = true
		actifs["arreter-raz"] = true
		actifs["desinstaller"] = true
		addCluster()
	case "production":
		actifs["pause"] = true
		actifs["arreter"] = true
		actifs["arreter-raz"] = true
		actifs["desinstaller"] = true
		addCluster()
	case "test":
		actifs["pause"] = true
		actifs["arreter"] = true
		actifs["arreter-raz"] = true
		addCluster()
	}
	if enTest {
		// Verrouillage impératif de « Désinstaller » pendant un test en cours.
		delete(actifs, "desinstaller")
		actifs["pause"] = true
		actifs["arreter"] = true
		actifs["arreter-raz"] = true
	}
	if etat != nil {
		if b, _ := etat["services_arretes"].(bool); b && (nom == "pause" || nom == "production" || nom == "test") {
			actifs["demarrer"] = true
		}
	}
	var out []string
	for _, g := range GestesOrdre {
		if actifs[g] {
			out = append(out, g)
		}
	}
	return out
}

// GesteVisible indique si l'entrée cle de l'accueil est affichée (active ou grisée).
func GesteVisible(cle string, etat map[string]any) bool {
	if cle == "installer" {
		return slices.Contains(GestesActifs(etat), cle)
	}
	if cle == "desinstaller" {
		return slices.Contains(EtatsInstallee, asString(etat["etat"])) || EstEnTest(etat)
	}
	return slices.Contains(GestesOrdre, cle)
}

func dureeHumaine(secondes float64) string {
	s := int(secondes)
	if s < 0 {
		s = 0
	}
	if s >= 172800 {
		return fmt.Sprintf("%d j", s/86400)
	}
	if s >= 7200 {
		return fmt.Sprintf("%d h", s/3600)
	}
	if s >= 120 {
		return fmt.Sprintf("%d min", s/60)
	}
	return fmt.Sprintf("%d s", s)
}

func heureLocaleHHMM(epoch float64) string {
	return time.Unix(int64(epoch), 0).Local().Format("15 h 04")
}

// DureeGeste formate "environ N min (dernière fois : M min S s)" depuis `duree_<cle>_s`, ou defaut.
func DureeGeste(etat map[string]any, cle, defaut string) string {
	if etat == nil {
		return defaut
	}
	raw := etat["duree_"+cle+"_s"]
	if _, isBool := raw.(bool); isBool {
		return defaut
	}
	val, ok := asFloat(raw)
	if !ok || val <= 0 {
		return defaut
	}
	s := int(val)
	return fmt.Sprintf("environ %d min (dernière fois : %d min %d s)", (s+59)/60, s/60, s%60)
}

// MinutesGeste retourne "N min" arrondi au-dessus d'après `duree_<cle>_s`, sinon defaut.
func MinutesGeste(etat map[string]any, cle, defaut string) string {
	if etat == nil {
		return defaut
	}
	raw := etat["duree_"+cle+"_s"]
	if _, isBool := raw.(bool); isBool {
		return defaut
	}
	val, ok := asFloat(raw)
	if !ok || val <= 0 {
		return defaut
	}
	return fmt.Sprintf("%d min", (int(val)+59)/60)
}

// TexteLigneEtat construit la ligne d'état complète de l'accueil.
func TexteLigneEtat(etat map[string]any, maintenant *float64, chapitre string) string {
	if etat == nil {
		return "MCA — état de la plateforme en cours de relevé…"
	}
	now := nowEpoch()
	if maintenant != nil {
		now = *maintenant
	}
	nom := asString(etat["etat"])
	age := ""
	if _, isBool := etat["depuis"].(bool); !isBool {
		if depuis, ok := asFloat(etat["depuis"]); ok {
			age = fmt.Sprintf(" depuis %s", dureeHumaine(now-depuis))
		}
	}
	var corps string
	switch nom {
	case "pause":
		corps = fmt.Sprintf("EN PAUSE%s (aucune mise à jour de sécurité)", age)
	case "production":
		corps = fmt.Sprintf("EN PRODUCTION%s", age)
	case "test":
		corps = fmt.Sprintf("EN TEST%s", age)
		if chapitre != "" {
			corps += fmt.Sprintf(" (%s)", chapitre)
		}
		if _, isBool := etat["fin_test_prevue"].(bool); !isBool {
			if fin, ok := asFloat(etat["fin_test_prevue"]); ok {
				corps += fmt.Sprintf(" · fin du test programmée à %s", heureLocaleHHMM(fin))
			} else if chapitre == "" {
				corps += " · un test est en cours (Désinstaller verrouillé)"
			}
		} else if chapitre == "" {
			corps += " · un test est en cours (Désinstaller verrouillé)"
		}
	case "arretee":
		corps = fmt.Sprintf("ARRÊTÉE%s, mémoire libérée", age)
	case "coupure":
		dernier := asString(etat["dernier_etat"])
		if dernier == "" {
			dernier = "inconnu"
		}
		corps = fmt.Sprintf("arrêtée (Mac redémarré ?)%s · dernier état connu : %s", age, dernier)
	case "aucun-cluster":
		corps = "aucun cluster : « Installer la plateforme »"
	default:
		corps = "état non relevé"
		if errStr := asString(etat["erreur"]); errStr != "" {
			corps += fmt.Sprintf(" (%s)", errStr)
		}
	}
	if b, _ := etat["services_arretes"].(bool); b && slices.Contains(GestesActifs(etat), "demarrer") {
		corps += " · SERVICES ARRÊTÉS : Démarrer"
	}
	mac := ""
	if _, isBool := etat["mac_go_libres"].(bool); !isBool {
		if libres, ok := asFloat(etat["mac_go_libres"]); ok {
			mac = fmt.Sprintf(" · Mac : %s Go libres", formatScalar(libres))
		}
	}
	if nom != "test" && EstEnTest(etat) {
		corps += " · EN TEST (Désinstaller verrouillé)"
	}
	coupe := ""
	if b, isBool := etat["test_coupe"].(bool); isBool {
		if b {
			coupe = " · un test a été coupé"
		}
	} else if tc, ok := asFloat(etat["test_coupe"]); ok {
		coupe = fmt.Sprintf(" · un test a été coupé le %s", heureLocaleHHMM(tc))
	}
	return fmt.Sprintf("MCA — plateforme : %s%s%s", corps, coupe, mac)
}

func EtatArrete(etat map[string]any) bool {
	nom := asString(etat["etat"])
	return nom == "arretee" || nom == "coupure"
}

func BesoinDemarrage(cle string, etat map[string]any) bool {
	if !EtatArrete(etat) {
		return false
	}
	return slices.Contains(GestesAvecCluster, cle)
}

func arriveeDemarrage(etat map[string]any) string {
	dernier := asString(etat["dernier_etat"])
	if dernier == "" {
		dernier = asString(etat["etat"])
	}
	arreteeFlag, _ := etat["arretee"].(bool)
	if dernier == "production" && !arreteeFlag && asString(etat["etat"]) != "arretee" {
		return "Production"
	}
	return "Pause"
}

// LibelleAccueil retourne la ligne complète de l'entrée cle de l'accueil.
func LibelleAccueil(cle string, etat map[string]any) string {
	if etat == nil {
		etat = map[string]any{}
	}
	var libelle, desc string
	switch cle {
	case "installer":
		libelle, desc = "Installer la plateforme", "installe MCA sur ce Mac jusqu'au verdict (1 à 3 h) ; la commande demande confirmation"
	case "desinstaller":
		libelle, desc = "Désinstaller la plateforme", "supprime le cluster et ses données ; garde ce qui sert à réinstaller"
	case "demarrer":
		libelle = "Démarrer"
		quoi := "rallume le cluster arrêté"
		if b, _ := etat["services_arretes"].(bool); b && slices.Contains([]string{"pause", "production", "test"}, asString(etat["etat"])) {
			quoi = "rétablit les services du cluster allumé"
		}
		duree := "5 à 8 min"
		if m := MinutesGeste(etat, "demarrage", ""); m != "" {
			duree = "environ " + m
		}
		desc = fmt.Sprintf("%s ; arrivée en %s (%s)", quoi, arriveeDemarrage(etat), duree)
	case "production":
		libelle, desc = "Production", "fonctionnement normal : mises à jour de sécurité, CI, déploiements (quelques secondes depuis la pause)"
	case "pause":
		libelle, desc = "Pause", "plus aucun travail automatique ; tout reste allumé, prêt à repartir"
	case "arreter":
		libelle, desc = "Arrêter", "éteint le cluster, rend la mémoire et la place disque au Mac ; rien n'est effacé"
	case "arreter-raz":
		libelle, desc = "Arrêter et remettre à zéro", "remet l'état à zéro, puis éteint le cluster ; au prochain Démarrer, tout est propre"
	case "verifier":
		libelle, desc = "Vérifier", "contrôle complet, verdict vert ou rouge"
	case "commandes":
		libelle, desc = "Toutes les commandes", "toutes les commandes, pour l'expert"
	case "tickets":
		libelle, desc = "Tickets", "les tickets du passé, du présent et du futur, en lecture seule"
	case "quitter":
		libelle, desc = "Quitter", "ferme la console ; la plateforme n'est jamais touchée"
	default:
		return cle
	}
	return fmt.Sprintf("%s   %s", libelle, desc)
}

func listeTravail(travail map[string]any) ([]string, bool) {
	if travail == nil {
		return nil, false
	}
	raw, has := travail["travail_en_cours"]
	if !has {
		return nil, false
	}
	arr, ok := toAnySlice(raw)
	if !ok {
		return nil, false
	}
	out := make([]string, len(arr))
	for i, x := range arr {
		out[i] = asString(x)
	}
	return out, true
}

// Panneau retourne les paragraphes descriptifs du panneau du geste cle.
func Panneau(cle string, etat map[string]any, travail map[string]any, enAttente bool) []string {
	if etat == nil {
		etat = map[string]any{}
	}
	enTest := asString(etat["etat"]) == "test"
	var textes []string
	switch cle {
	case "demarrer":
		depart := "Rallume le cluster MCA : les deux machines virtuelles, puis Forgejo, la CI, SonarQube, Argo CD et le contrôleur."
		if b, _ := etat["services_arretes"].(bool); b && slices.Contains([]string{"pause", "production", "test"}, asString(etat["etat"])) {
			depart = "Le cluster est allumé : rétablit les services arrêtés (Forgejo, CI, SonarQube, Argo CD et contrôleur)."
		}
		textes = []string{
			fmt.Sprintf("%s La plateforme arrive en %s. Durée : %s.", depart, arriveeDemarrage(etat), DureeGeste(etat, "demarrage", "5 à 8 min")),
			"Si l'adresse du cluster a changé, le mot de passe du Mac sera demandé pour mettre à jour /etc/hosts (dans le terminal, que la console vous rend le temps du geste). À la fin : contrôle vert ou rouge. Aucune donnée n'est effacée.",
		}
	case "production":
		textes = []string{
			"Fonctionnement normal : lève la Pause du contrôleur (les pipelines en attente sont approuvés), réactive Renovate et lance un passage tout de suite ; reprend le travail qu'un Arrêter avait coupé. Durée : quelques secondes.",
			"Les mises à jour de sécurité, la CI et les déploiements reprennent.",
		}
	case "pause":
		textes = []string{
			"Plus aucun travail automatique : les pipelines des dépôts attendent une approbation, le contrôleur ne répare, ne fusionne, ne met en production ni ne scanne plus rien, Renovate est suspendu (un passage déjà lancé va à son terme). Tout reste allumé, prêt à repartir.",
			"Aucune mise à jour de sécurité n'est appliquée tant que la plateforme est en Pause.",
		}
	case "arreter":
		textes = []string{
			"Éteint le cluster MCA, tout de suite. Le travail en cours est coupé ; la plateforme le relance d'elle-même au retour en Production. Les services qui gardent des données sont arrêtés proprement, la place disque en trop est rendue au Mac, puis les deux machines virtuelles s'arrêtent (≈ 22 Go de mémoire rendus au Mac).",
			"Pendant l'arrêt : plus de mises à jour de sécurité, plus d'accès à Forgejo, à la CI ni aux applications. Rien n'est effacé ; « Démarrer » reprend tout. Durée : 1 à 3 min. L'IA locale (oMLX, ≈ 3 Go) n'est pas touchée : quittez-la à la main si vous voulez aussi cette mémoire.",
		}
		if enTest {
			textes = append([]string{"Un test est en cours : il sera d'abord quitté, puis le cluster s'éteint."}, textes...)
		}
		liste, okListe := listeTravail(travail)
		if enAttente {
			textes = append(textes, "Travail en cours : relevé en cours…")
		} else if !okListe {
			textes = append(textes, "Travail en cours : non relevé (Arrêter reste possible).")
		} else {
			if len(liste) > 0 {
				textes = append(textes, "Travail en cours : "+strings.Join(liste, "; ")+" — sera coupé.")
			} else {
				textes = append(textes, "Travail en cours : aucun.")
			}
			if _, isBool := travail["place_a_rendre_go"].(bool); !isBool {
				if place, ok := asFloat(travail["place_a_rendre_go"]); ok && place > 0 {
					textes = append(textes, fmt.Sprintf("Place à rendre au Mac : environ %g Go.", place))
				}
			}
		}
	case "arreter-raz":
		total := "5 à 8 min"
		if _, isBool := etat["duree_remise_recette_s"].(bool); !isBool {
			if n, ok := asFloat(etat["duree_remise_recette_s"]); ok && n > 0 {
				total = fmt.Sprintf("environ %d min", (int(n)+59)/60+2)
			}
		}
		textes = []string{
			fmt.Sprintf("Remet l'état à zéro (%s), puis éteint le cluster comme Arrêter. La production de demo-app et l'installation sont gardées. Au prochain Démarrer, la plateforme repart en Pause.", DureeGeste(etat, "remise_recette", "2 à 5 min")),
			fmt.Sprintf("Durée totale : %s.", total),
		}
	case "verifier":
		textes = []string{"Contrôle complet de la plateforme, sans rien modifier (≈ 1 min) : registre d'images, isolation réseau, IA locale, accès Internet sortant, production de demo-app, état de la Pause. Verdict vert ou rouge."}
	case "installer":
		textes = []string{
			"Installe la plateforme MCA sur ce Mac : Homebrew et les outils, le moteur container, l'IA locale oMLX et son modèle (≈ 6 Go), le cache d'images, puis le cluster (Forgejo, CI, SonarQube, Argo CD, contrôleur) ; contrôle complet à la fin, plateforme laissée en Pause. Durée : 1 à 3 h selon Internet.",
			"« Lancer » ouvre le terminal : la commande affiche ce qu'elle va faire et demande « Installer ? [o/N] » ; elle demandera aussi le mot de passe du Mac et, vers la fin, de copier le jeton Woodpecker (les pages s'ouvrent pour vous). Essai à blanc sans rien modifier : Toutes les commandes → setup-check.",
		}
	case "desinstaller":
		textes = []string{
			"Supprime le cluster et toutes ses données (dépôts Forgejo, PR, pipelines, analyses SonarQube, productions), les images inutilisées du moteur container, les lignes MCA de /etc/hosts, les contextes kubectl et le jeton Woodpecker. Aucune sauvegarde n'est faite : mca-platform dump avant, si vous voulez garder Forgejo.",
			"Gardé pour réinstaller : les téléchargements, le cache d'images, la console. Les outils, container et oMLX restent sur le Mac : les commandes pour les enlever sont affichées à la fin.",
			"« Lancer » ouvre le terminal : la commande vous demande de taper le nom du cluster (c'est sa seule confirmation, la console n'en ajoute aucune).",
		}
	}
	if BesoinDemarrage(cle, etat) {
		demarre := fmt.Sprintf("Le cluster est arrêté : la console le démarre d'abord (%s), puis lance ce geste ; si le démarrage échoue, rien d'autre n'est fait.",
			DureeGeste(etat, "demarrage", "5 à 8 min"))
		textes = append([]string{demarre}, textes...)
	}
	return textes
}

// TexteIdentite formate l'identité de la plateforme depuis le dernier statut.
func TexteIdentite(etat map[string]any) string {
	ident := asMap(etat["identite"])
	if ident == nil {
		return "Identité de la plateforme : non relevée"
	}
	dossierInst := asString(ident["dossier_installation"])
	if dossierInst == "" {
		dossierInst = "non relevé"
	}
	return fmt.Sprintf("Plateforme : %s · dossier : %s · choix : %s · installée depuis : %s",
		asString(ident["plateforme"]), asString(ident["dossier"]), asString(ident["origine"]), dossierInst)
}
