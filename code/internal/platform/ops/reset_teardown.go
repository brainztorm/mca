package ops

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/platform/day0"
	"github.com/brainztorm/mca/code/internal/platform/drivers"
	"github.com/brainztorm/mca/code/internal/tools/diagnostichelper"
)

func resetUsage() string {
	return `reset_mca.sh — remettre MCA à zéro en UNE commande, au niveau voulu (demande du propriétaire, 19/10/2026) :
  mca-platform reset acceptance     (2 à 5 min) retire tout projet de démonstration resté en place, lève les pannes provoquées,
                                        rétablit aussi la source GitOps locale sans démarrer le peer, remet les délais normaux, et repart d'historiques vierges dans Forgejo, Woodpecker et SonarQube
                                        (dépôts d'infra, GitOps et valeurs recréés à neuf s'ils gardent un historique ; téléchargements, images et installation gardés). → reprendre le Quick Start UAT à l'étape 0.
  mca-platform reset platform  (1 à 2 h) reconstruit le cluster (images gardées) : DÉTRUIT le cluster et le réinstalle à partir des
                                        images déjà présentes sur le Mac (rien n'est retéléchargé) : suppression, installation, jeton
                                        Woodpecker (seul geste à faire dans le navigateur), activation, contrôle final. Marche aussi
                                        quand le cluster n'existe plus.
Le niveau « platform » demande de taper le nom du cluster pour confirmer (ou CONFIRM_RESET=<nom du cluster>) ;
le niveau « acceptance » demande de taper « recette » (ou CONFIRM_RECETTE=1 sans terminal, ex. test de recette). Une seule question.
Le mot de passe administrateur du Mac est demandé pour /etc/hosts (suppression puis réinstallation).
`
}

func teardownUsage() string {
	return `teardown — désinstaller MCA (C-122) :
  teardown                  désinstalle cluster, contextes, jetons, /etc/hosts (garde .local/downloads, .local/offline-images, .local/venv-console)
  teardown --purge-images   supprime aussi les images MCA (.local/offline-images/images.txt) du moteur (jamais le cache)
  teardown --check          essai à blanc lecture seule (code 0)
  teardown -h|--help        affiche cette aide

Confirmez en tapant le nom du cluster, ou avec CONFIRM_DESTROY=<nom du cluster> sans terminal.
Pour conserver Forgejo, faites une sauvegarde avant la désinstallation. Le pair MCA GitOps
géré est retiré après vérification de la source autonome, avant la plateforme propriétaire.
Le moteur container démarre au besoin. Sans kiac, container retire les machines au nom exact.
Si le cluster reste injoignable ou présent, le retrait s’arrête. Son absence est un succès.
Après la suppression du cluster, la commande efface .local/secrets/mca.secrets.env et
OMLX_API_KEY_FILE (~/.omlx/api_key par défaut). Avant la confirmation, elle affiche comment
les garder avec cp -p. Les copies .avant-mca.<date>, les logiciels et le cache de
réinstallation sont conservés. Le bilan indique ce qui reste et les commandes de retrait manuel.
Les contextes Kubernetes, y compris le contexte courant s’il désigne la plateforme, et les
entrées MCA de /etc/hosts sont retirés. Le mot de passe du Mac peut être demandé pour /etc/hosts.
Code 0 en cas de succès, code 1 si des entrées MCA restent ou si un fichier à retirer subsiste.
MCA_TEARDOWN_SANS_RESTE=1 (reconstruction) conserve les deux fichiers privés, omet leur
avertissement et le bilan du Mac, et accepte les lignes /etc/hosts en attente de réinstallation.
`
}

func printResetStep(stdout io.Writer, title string) {
	_, _ = fmt.Fprintf(stdout, "\n=========================================================================\n %s\n=========================================================================\n", title)
}

func runDay0Step(cfg *FolderConfig, args []string, stdin io.Reader, stdout, stderr io.Writer, timeout time.Duration) int {
	if day0Script := strings.TrimSpace(os.Getenv("MCA_DAY0_SCRIPT")); day0Script != "" {
		return runExecStream(timeout, []string{"CLUSTER_NAME=" + cfg.ClusterName}, stdin, stdout, stderr, day0Script, args...)
	}
	env := day0.CurrentEnvMap()
	env["CLUSTER_NAME"] = cfg.ClusterName
	return (operation{}).runDay0(args, env, stdin, stdout, stderr)
}

// RunReset porte `mca-platform reset` (C-122).
func RunReset(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	cfg, err := LoadPlatformFolder(ProjectRoot())
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	if len(args) == 0 {
		_, _ = fmt.Fprint(stderr, resetUsage())
		return 2
	}
	switch args[0] {
	case "-h", "--help":
		_, _ = fmt.Fprint(stdout, resetUsage())
		return 0
	case "all":
		_, _ = fmt.Fprintln(stderr, "« reset all » est retiré (MCA-313) : plus aucune commande n'efface le cache d'images.")
		_, _ = fmt.Fprintln(stderr, "Pour désinstaller : mca-platform teardown --purge-images ; pour reconstruire le cluster avec les images gardées : mca-platform reset platform")
		return 2
	case "acceptance":
		if os.Getenv("CONFIRM_RECETTE") != "1" {
			_, _ = fmt.Fprintln(stdout, "⚠  Niveau « acceptance » : sont effacés")
			_, _ = fmt.Fprintln(stdout, "   - tout projet de démonstration resté en place (dépôt, PR, pipelines, analyses, production de démonstration) ;")
			_, _ = fmt.Fprintln(stdout, "   - l'historique de test de demo-app (PR, issues, pipelines, analyses ; le dépôt est recréé avec le même code) ;")
			_, _ = fmt.Fprintln(stdout, "   - les preuves des pipelines, les comptes créés pour les tests, les pannes simulées et le mode accéléré.")
			_, _ = fmt.Fprintln(stdout, "   L'installation, les images et la production de demo-app ne sont pas touchées.")
			ans, hasTTY := readConfirmation(stdin, stdout, "   Pour confirmer, tapez recette : ")
			if !hasTTY {
				_, _ = fmt.Fprintln(stderr, "Refusé : pas de terminal pour confirmer. Relancez avec CONFIRM_RECETTE=1. Rien n'a été fait.")
				return 1
			}
			if ans != "recette" {
				_, _ = fmt.Fprintf(stderr, "Refusé : confirmation « %s » différente de « recette ». Rien n'a été fait.\n", ans)
				return 1
			}
		}
		if recScript := strings.TrimSpace(os.Getenv("MCA_RECETTE_SCRIPT")); recScript != "" {
			return runExecStream(15*time.Minute, []string{"CONFIRM_RECETTE=1", "CLUSTER_NAME=" + cfg.ClusterName}, stdin, stdout, stderr, recScript, "reset")
		}
		return runInternalStopResetTransaction(cfg, os.Getenv("MCA_SANS_TRIM") == "1", stdout, stderr)

	case "platform":
		ans := os.Getenv("CONFIRM_RESET")
		_, _ = fmt.Fprintf(stdout, "⚠  Niveau « platform » : le cluster '%s' va être SUPPRIMÉ avec toutes ses données\n", cfg.ClusterName)
		_, _ = fmt.Fprintln(stdout, "   (dépôts Forgejo, PR, issues, historique des pipelines, analyses SonarQube, production de demo-app).")
		if ans == "" {
			var hasTTY bool
			ans, hasTTY = readConfirmation(stdin, stdout, fmt.Sprintf("   Pour confirmer, tapez le nom du cluster (%s) : ", cfg.ClusterName))
			if !hasTTY {
				_, _ = fmt.Fprintf(stderr, "Refusé : pas de terminal pour confirmer. Relancez avec CONFIRM_RESET=%s.\n", cfg.ClusterName)
				return 1
			}
		}
		if ans != cfg.ClusterName {
			_, _ = fmt.Fprintf(stderr, "Refusé : confirmation « %s » différente de « %s ». Rien n'a été fait.\n", ans, cfg.ClusterName)
			return 1
		}

		t0 := time.Now()
		printResetStep(stdout, "1/4 — Suppression du cluster (les images restent sur le Mac)")
		if tdScript := strings.TrimSpace(os.Getenv("MCA_TEARDOWN_SCRIPT")); tdScript != "" {
			rc := runExecStream(15*time.Minute, []string{
				"CONFIRM_DESTROY=" + cfg.ClusterName,
				"MCA_TEARDOWN_SANS_RESTE=1",
				"CLUSTER_NAME=" + cfg.ClusterName,
			}, stdin, stdout, stderr, tdScript)
			if rc != 0 {
				return rc
			}
		} else {
			rc := (operation{}).runTeardown(nil, cfg.ClusterName, true, stdin, stdout, stderr)
			if rc != 0 {
				return rc
			}
		}

		printResetStep(stdout, "2/4 — Réinstallation à partir des images locales (45 min à 2 h)")
		if rc := runDay0Step(cfg, nil, stdin, stdout, stderr, 60*time.Minute); rc != 0 {
			return rc
		}
		printResetStep(stdout, "3/4 — Activation : jeton Woodpecker")
		_, _ = fmt.Fprintln(stdout, "  Dans le navigateur :")
		_, _ = fmt.Fprintln(stdout, "    1. http://forgejo.mca.local → Connexion : ci-admin / votre mot de passe (ChangeMe123! par défaut)")
		_, _ = fmt.Fprintln(stdout, "    2. http://woodpecker.mca.local → Login (validez la connexion via Forgejo)")
		_, _ = fmt.Fprintln(stdout, "    3. Avatar en haut à droite → User Settings → Command line and API → Personal Access Token : copiez le jeton (docs/manuals/administrator/installation.md)")
		_, _ = fmt.Fprintln(stdout, "  Puis revenez ici : collez le jeton (ou Entrée si vous venez de le copier).")
		if rc := runDay0Step(cfg, []string{"--finalize"}, stdin, stdout, stderr, 15*time.Minute); rc != 0 {
			return rc
		}
		printResetStep(stdout, "4/4 — Contrôle final")
		verifyRC := runDay0Step(cfg, []string{"--verify"}, stdin, stdout, stderr, 15*time.Minute)
		_, _ = fmt.Fprintf(stdout, "\n✔ Plateforme réinstallée en %d min (contrôle final : code %d).\n", int(time.Since(t0).Minutes()), verifyRC)
		_, _ = fmt.Fprintln(stdout, "  Plateforme installée, en pause : mca-platform platform production pour la mettre en service (Renovate assainit alors demo-app :")
		_, _ = fmt.Fprintln(stdout, "  première mise en production), ou lancez un test. État : mca-platform platform status")
		return verifyRC

	default:
		_, _ = fmt.Fprint(stderr, resetUsage())
		return 2
	}
}

type mcaOwnedFile struct {
	Kind  string // "mdp" ou "cle"
	Label string
	Path  string
}

func (o operation) listMCAOwnedFiles(cfg *FolderConfig, sansReste bool) []mcaOwnedFile {
	if sansReste {
		return nil
	}
	var out []mcaOwnedFile
	secPath := filepath.Join(cfg.PlatformDir, ".local", "secrets", "mca.secrets.env")
	if st, err := os.Lstat(secPath); err == nil && !st.IsDir() {
		out = append(out, mcaOwnedFile{Kind: "mdp", Label: "vos mots de passe de la plateforme", Path: secPath})
	}
	keyPath := cfg.KeyFile
	if keyPath == "" {
		keyPath = o.envValue(cfg.PlatformDir, "OMLX_API_KEY_FILE", filepath.Join(o.getenv("HOME"), ".omlx", "api_key"))
	}
	if keyPath != "" {
		if st, err := os.Lstat(keyPath); err == nil && !st.IsDir() {
			out = append(out, mcaOwnedFile{Kind: "cle", Label: "le fichier de clé d'oMLX de MCA", Path: keyPath})
		}
	}
	return out
}

func readMCAImagesList(root string) []string {
	raw, err := os.ReadFile(filepath.Join(root, ".local", "offline-images", "images.txt"))
	if err != nil {
		return nil
	}
	var refs []string
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if ref, _, ok := strings.Cut(line, "\t"); ok && strings.TrimSpace(ref) != "" {
			refs = append(refs, strings.TrimSpace(ref))
		}
	}
	return refs
}

func destroyCluster(cfg *FolderConfig, drv drivers.Driver, stdout, stderr io.Writer) error {
	if mac, ok := drv.(*drivers.MacKiacDriver); ok {
		if err := mac.DeleteWithReport(stdout); err != nil {
			if errors.Is(err, drivers.ErrDeleteEngineStopped) {
				_, _ = fmt.Fprintln(stderr, err)
				if os.Getenv("MCA_IN_DIAGNOSE") == "1" {
					_, _ = fmt.Fprintln(stderr, "(diagnostic : kiac doctor)")
				} else {
					_ = diagnostichelper.RunForFolder(nil, cfg.ClusterName, cfg.KubeContext, stdout, stderr)
				}
			}
			return err
		}
	} else if err := drv.Delete(); err != nil {
		return err
	}
	return os.RemoveAll(filepath.Join(cfg.PlatformDir, ".local", "test-tmp"))
}

func cleanupClusterArtifacts(cfg *FolderConfig, stdin io.Reader, stdout, stderr io.Writer) {
	for _, rel := range []string{
		filepath.Join(".local", "secrets", "woodpecker-token.txt"),
		filepath.Join(".local", "secrets", "sonar-token.txt"),
	} {
		_ = os.Remove(filepath.Join(cfg.PlatformDir, rel))
	}
	_ = os.Remove(StateFilePath(cfg.PlatformDir))
	removeDestroyHosts(cfg, stdin, stdout, stderr)
}

// RunDay0 choisit le mode après analyse des options globales, y compris --root.
func RunDay0(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return (operation{}).runDay0(args, day0.CurrentEnvMap(), stdin, stdout, stderr)
}

func (o operation) runDay0(args []string, env map[string]string, stdin io.Reader, stdout, stderr io.Writer) int {
	opts, err := day0.ParseArgs(args)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	if (opts.Mode != day0.ModeDestroy && opts.Mode != day0.ModeAdopt) || env["MCA_SOURCE_ONLY"] == "1" {
		commandEnv := make([]string, 0, len(env))
		for key, value := range env {
			commandEnv = append(commandEnv, key+"="+value)
		}
		runner := &day0.ExecRunner{Env: commandEnv, PrepareReload: o.buildReloadImage}
		return day0.RunOptions(context.Background(), opts, env, runner, stdin, stdout, stderr)
	}
	platform := ""
	if opts.PlatformExplicit {
		platform = string(opts.Platform)
		if opts.Platform == day0.PlatformMacOSKiac {
			platform = drivers.PlatformMacKiac
		}
	}
	root := opts.RootDir
	if root == "" {
		root = o.projectRoot()
	}
	cfg, err := o.loadFolder(root)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	if opts.Mode == day0.ModeAdopt {
		if err := OwnerAdopt(cfg, platform, stdin, stdout, stderr); err != nil {
			_, _ = fmt.Fprintln(stderr, err)
			return 2
		}
		_, _ = fmt.Fprintf(stdout, "  ✔ Plateforme « %s » rattachée au dossier %s.\n", cfg.ClusterName, cfg.PlatformDir)
		return 0
	}
	if _, rc := o.ownerCheck(cfg, "mutate", stderr); rc != 0 {
		return rc
	}
	drv, err := makeDriver(platform, cfg)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 2
	}
	_, _ = fmt.Fprintln(stdout, "\n=== Destruction du cluster et remise à l'état originel ===")
	_, _ = fmt.Fprintf(stdout, "⚠  Le cluster '%s' va être SUPPRIMÉ avec toutes ses données : dépôts Forgejo, PR, issues, historique des pipelines, analyses SonarQube, productions. Sauvegarde conseillée avant : mca-platform dump\n", cfg.ClusterName)
	ans := env["CONFIRM_DESTROY"]
	if ans == "" {
		var hasTTY bool
		ans, hasTTY = readConfirmation(stdin, stderr, fmt.Sprintf("Pour confirmer, tapez le nom du cluster (%s) : ", cfg.ClusterName))
		if !hasTTY {
			_, _ = fmt.Fprintf(stderr, "Refusé : pas de terminal pour confirmer. Relancez avec CONFIRM_DESTROY=%s. Rien n'a été fait.\n", cfg.ClusterName)
			return 1
		}
	}
	if ans != cfg.ClusterName {
		_, _ = fmt.Fprintf(stderr, "Refusé : confirmation « %s » différente de « %s ». Rien n'a été fait.\n", ans, cfg.ClusterName)
		return 1
	}
	if err := destroyCluster(cfg, drv, stdout, stderr); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : suppression du cluster en échec : %v\n", err)
		return 1
	}
	cleanupClusterArtifacts(cfg, stdin, stdout, stderr)
	return 0
}

func (o operation) buildReloadImage(_ context.Context, cfg *day0.Config, role string, stdout, stderr io.Writer) int {
	if cfg.Platform == day0.PlatformLinuxK3s {
		// Linux imports the archive prepared by the kit builder.
		return 0
	}
	env := o.environment()
	env["MCA_PLATFORM_DIR"] = cfg.RootDir
	env["MCA_OFFLINE_REBUILD_GO"] = "1"
	o.env = env
	return o.offlineImages([]string{"--platform", drivers.PlatformMacKiac, "--only", role}, nil, stdout, stderr)
}

// RunTeardown porte `mca-platform teardown` (C-122).
func RunTeardown(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return (operation{}).teardown(args, stdin, stdout, stderr)
}

func (o operation) teardown(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return o.runTeardown(args, o.getenv("CONFIRM_DESTROY"), o.getenv("MCA_TEARDOWN_SANS_RESTE") == "1", stdin, stdout, stderr)
}

func (o operation) runTeardown(args []string, confirmation string, sansReste bool, stdin io.Reader, stdout, stderr io.Writer) int {
	platform, rest, err := parsePlatformFlag(args)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 2
	}
	purgeImages := false
	checkOnly := false
	for _, a := range rest {
		switch a {
		case "":
		case "--purge-images":
			purgeImages = true
		case "--check":
			checkOnly = true
		case "--purge-all":
			_, _ = fmt.Fprintln(stderr, "--purge-all est retiré (MCA-313) : la désinstallation garde toujours ce qui sert à réinstaller.")
			_, _ = fmt.Fprintln(stderr, "Pour désinstaller : mca-platform teardown --purge-images ; la liste de ce qui reste, avec les commandes pour l'enlever : mca-platform teardown --check")
			return 2
		case "-h", "--help":
			_, _ = fmt.Fprint(stdout, teardownUsage())
			return 0
		default:
			_, _ = fmt.Fprintf(stderr, "Option inconnue : %s (voir --help)\n", a)
			return 2
		}
	}

	cfg, err := o.loadFolder(o.projectRoot())
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	drv, err := o.makeDriver(platform, cfg)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 2
	}
	hostsPath, isPrivHosts := o.resolveHostsFile(cfg)
	ownedFiles := o.listMCAOwnedFiles(cfg, sansReste)

	if checkOnly {
		if _, rc := o.ownerCheck(cfg, "read", stderr); rc != 0 {
			return rc
		}
		_, _ = fmt.Fprintln(stdout, "Désinstallation, essai à blanc : rien n'est modifié.")
		_, _ = fmt.Fprintln(stdout, "Serait enlevé :")
		count := o.reportTeardownCluster(cfg, drv, stdout)
		for _, d := range []string{
			filepath.Join(".local", "navigateurs", cfg.ClusterName+"-ui"),
			filepath.Join(".local", "ui-playwright"),
		} {
			if st, err := os.Stat(filepath.Join(cfg.PlatformDir, d)); err == nil && st.IsDir() {
				_, _ = fmt.Fprintf(stdout, "  - %s (Quick Start UI)\n", d)
				count++
			}
		}
		for _, tok := range []struct{ rel, label string }{
			{".local/secrets/woodpecker-token.txt", "jeton Woodpecker"},
			{".local/secrets/sonar-token.txt", "jeton SonarQube"},
		} {
			if fileNonEmpty(filepath.Join(cfg.PlatformDir, tok.rel)) {
				_, _ = fmt.Fprintf(stdout, "  - %s : %s\n", tok.label, tok.rel)
				count++
			}
		}
		for _, f := range ownedFiles {
			_, _ = fmt.Fprintf(stdout, "  - %s : %s (effacé après le cluster ; sauvegardez-le avant si vous voulez le garder)\n", f.Label, f.Path)
			count++
		}
		if raw, err := os.ReadFile(hostsPath); err == nil {
			if h := CountManagedHostLines(string(raw), ManagedHosts); h > 0 {
				_, _ = fmt.Fprintf(stdout, "  - %d ligne(s) MCA de %s\n", h, hostsPath)
				count++
			}
		}
		if purgeImages {
			imgs := readMCAImagesList(cfg.PlatformDir)
			_, _ = fmt.Fprintf(stdout, "  - les images de MCA du moteur (%d image(s) de .local/offline-images/images.txt ; vos autres images sont gardées)\n", len(imgs))
			count++
		}
		if count == 0 {
			_, _ = fmt.Fprintln(stdout, "  Rien à enlever : aucun cluster, aucun contexte, aucun jeton, aucune ligne MCA.")
		}
		_, _ = fmt.Fprintln(stdout)
		o.reportTeardownKept(cfg, drv.Name(), stdout)
		return 0
	}

	// Confirmation obligatoire AVANT toute action (C-122).
	_, _ = fmt.Fprintln(stdout, "=========================================================================")
	_, _ = fmt.Fprintln(stdout, " DÉSINSTALLATION DU BANC MCA")
	_, _ = fmt.Fprintln(stdout, "=========================================================================")
	_, _ = fmt.Fprintln(stdout, "⚠  Ce qui va être supprimé :")
	_, _ = fmt.Fprintf(stdout, "   - le cluster '%s' et toutes ses données (dépôts Forgejo, PR, issues, pipelines, analyses SonarQube, productions) ;\n", cfg.ClusterName)
	hostsSuffix := " (mot de passe du Mac demandé)"
	if isPrivHosts {
		hostsSuffix = ""
	}
	_, _ = fmt.Fprintf(stdout, "   - les contextes Kubernetes, le jeton Woodpecker et les lignes *.local de %s%s ;\n", hostsPath, hostsSuffix)
	if purgeImages {
		_, _ = fmt.Fprintln(stdout, "   - les images de MCA du moteur container (liste .local/offline-images/images.txt, plusieurs dizaines de Go ; vos autres images sont gardées) ;")
	}
	_, _ = fmt.Fprintln(stdout, "   Aucune sauvegarde n'est faite : les données de Forgejo seront perdues (pour les garder : mca-platform dump avant).")
	_, _ = fmt.Fprintln(stdout, "   Gardé pour réinstaller : .local/downloads/, .local/offline-images/, .local/venv-console/.")
	if len(ownedFiles) > 0 {
		_, _ = fmt.Fprintln(stdout, "⚠  Ces fichiers propres à MCA seront EFFACÉS, une fois le cluster supprimé (jamais si la suppression échoue) :")
		for _, f := range ownedFiles {
			_, _ = fmt.Fprintf(stdout, "   - %s : %s\n", f.Label, f.Path)
			_, _ = fmt.Fprintf(stdout, "       pour le garder, copiez-le MAINTENANT, dans un autre terminal : cp -p %q \"<fichier de sauvegarde de votre choix>\"\n", f.Path)
			if f.Kind == "mdp" {
				_, _ = fmt.Fprintln(stdout, "       sans lui, une réinstallation prend les mots de passe d'exemple publics de config/mca.secrets.env.example")
			} else {
				_, _ = fmt.Fprintln(stdout, "       la clé reste dans les réglages d'oMLX : une réinstallation réécrit ce fichier")
			}
		}
		_, _ = fmt.Fprintln(stdout, "   Un fichier sauvegardé contient des secrets : rangez-le avec soin.")
	}

	ans := confirmation
	if ans == "" {
		var hasTTY bool
		ans, hasTTY = readConfirmation(stdin, stdout, fmt.Sprintf("   Pour confirmer, tapez le nom du cluster (%s) : ", cfg.ClusterName))
		if !hasTTY {
			_, _ = fmt.Fprintf(stderr, "Refusé : pas de terminal pour confirmer. Relancez avec CONFIRM_DESTROY=%s. Rien n'a été fait.\n", cfg.ClusterName)
			return 1
		}
	}
	if ans != cfg.ClusterName {
		_, _ = fmt.Fprintf(stderr, "Refusé : confirmation « %s » différente de « %s ». Rien n'a été fait.\n", ans, cfg.ClusterName)
		return 1
	}

	if _, rc := o.ownerCheck(cfg, "mutate", stderr); rc != 0 {
		return rc
	}

	executeBody := func() int {
		return o.runTeardownBody(cfg, drv, ownedFiles, hostsPath, purgeImages, sansReste, stdin, stdout, stderr)
	}

	return executeBody()
}

func (o operation) runTeardownBody(cfg *FolderConfig, drv drivers.Driver, ownedFiles []mcaOwnedFile, hostsPath string, purgeImages, sansReste bool, stdin io.Reader, stdout, stderr io.Writer) int {
	// 1. Destruction du cluster (jamais d'effacement des fichiers MCA si cette étape échoue).
	if day0Script := strings.TrimSpace(o.getenv("MCA_DAY0_SCRIPT")); day0Script != "" {
		rc := o.stream(15*time.Minute, []string{
			"CONFIRM_DESTROY=" + cfg.ClusterName,
			"CLUSTER_NAME=" + cfg.ClusterName,
		}, stdin, stdout, stderr, day0Script, "--destroy")
		if rc != 0 {
			return rc
		}
	} else {
		if err := destroyCluster(cfg, drv, stdout, stderr); err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur : suppression du cluster en échec : %v\n", err)
			return 1
		}
		cleanupClusterArtifacts(cfg, stdin, stdout, stderr)
	}

	// 2. Effacement des fichiers propres à MCA (uniquement après réussite de la destruction, jamais lus).
	rc := 0
	for _, f := range ownedFiles {
		if err := os.Remove(f.Path); err != nil && !os.IsNotExist(err) {
			_, _ = fmt.Fprintf(stderr, "⚠ Impossible d'effacer %s (%s) : effacez-le vous-même si vous ne réinstallez pas.\n", f.Path, f.Label)
			rc = 1
		} else {
			_, _ = fmt.Fprintf(stdout, "Effacé : %s (%s)\n", f.Path, f.Label)
		}
	}
	pwDir := filepath.Join(cfg.PlatformDir, ".local", "ui-playwright")
	if _, err := os.Stat(pwDir); err == nil {
		if err := os.RemoveAll(pwDir); err != nil {
			rc = 1
		}
	}

	// 3. Purge ciblée des seules images de MCA (jamais le cache .local/offline-images/).
	if purgeImages {
		imgs := readMCAImagesList(cfg.PlatformDir)
		deleted := 0
		if drv.Name() == drivers.PlatformMacKiac {
			if _, err := o.lookPath("container"); err == nil {
				_, _ = fmt.Fprintln(stdout, "Suppression des images de MCA du moteur container (liste .local/offline-images/images.txt ; vos autres images sont gardées)...")
				for _, img := range imgs {
					if res := o.capture(context.Background(), 30*time.Second, nil, nil, "container", "image", "delete", img); res.Err == nil {
						deleted++
					}
				}
				_, _ = fmt.Fprintf(stdout, "  %d image(s) de MCA supprimée(s).\n", deleted)
				o.stream(30*time.Second, nil, nil, stdout, stderr, "container", "system", "df")
			}
		} else if _, err := o.lookPath("k3s"); err == nil {
			for _, img := range imgs {
				if res := o.capture(context.Background(), 30*time.Second, nil, nil, "k3s", "ctr", "images", "rm", img); res.Err == nil {
					deleted++
				}
			}
			_, _ = fmt.Fprintf(stdout, "  %d image(s) de MCA supprimée(s) de containerd k3s.\n", deleted)
		}
	}

	if raw, err := os.ReadFile(hostsPath); err == nil && CountManagedHostLines(string(raw), ManagedHosts) > 0 {
		_, _ = fmt.Fprintf(stdout, "⚠ Désinstallation terminée, SAUF %s : lancez dans un terminal mca-platform day0 --update-hosts.\n", hostsPath)
		if !sansReste {
			rc = 1
		}
	} else if rc == 0 {
		_, _ = fmt.Fprintln(stdout, "✔ Désinstallation terminée.")
	} else {
		_, _ = fmt.Fprintln(stdout, "⚠ Désinstallation terminée, SAUF les fichiers signalés plus haut.")
	}
	if !sansReste && drv.Name() == drivers.PlatformMacKiac {
		o.reportTeardownKept(cfg, drv.Name(), stdout)
	}
	return rc
}
