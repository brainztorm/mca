package ops

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/llmpreflight"
	"github.com/brainztorm/mca/code/internal/platform/drivers"
	"golang.org/x/sys/unix"
)

func setupUsage() string {
	return `setup — installer MCA en une commande (C-110, C-143) :
  setup [--platform mac-kiac|linux-k3s]          installe ou reprend (cache → Day-0 → finalize → verify → Pause)
  setup --check [--platform mac-kiac|linux-k3s]  essai à blanc sans rien modifier (GO=0, NO-GO=1)
  setup -h|--help                                cette aide

Sur un Mac neuf, setup prépare Homebrew, les outils de config/Brewfile, le moteur container,
la console, les téléchargements de config/downloads.txt, oMLX et son modèle. Il prépare le
cache d’images, installe la plateforme, guide l’activation du jeton Woodpecker, vérifie le
résultat et propose le Quick Start. Une plateforme déjà en Production garde son état. Pendant un test Python, setup refuse la reprise.
Après une interruption, relancez setup pour terminer les étapes manquantes.
Confirmez « Installer ? » au terminal, ou utilisez CONFIRM_SETUP=1 sans terminal.
Le mot de passe du Mac sert à installer Homebrew et à mettre à jour /etc/hosts.
Codes : 0 = plateforme vérifiée ou essai à blanc GO, 1 = échec ou NO-GO, 2 = option inconnue.
`
}

func runDay0Subcommand(args []string, extraEnv []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if script := strings.TrimSpace(os.Getenv("MCA_DAY0_SCRIPT")); script != "" {
		return runExecStream(60*time.Minute, extraEnv, stdin, stdout, stderr, script, args...)
	}
	// Appliquer temporairement extraEnv si demandé (ex. MCA_GUIDE_JETON=1).
	prev := make(map[string]*string, len(extraEnv))
	for _, kv := range extraEnv {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			continue
		}
		if cur, existed := os.LookupEnv(k); existed {
			c := cur
			prev[k] = &c
		} else {
			prev[k] = nil
		}
		_ = os.Setenv(k, v)
	}
	defer func() {
		for k, old := range prev {
			if old == nil {
				_ = os.Unsetenv(k)
			} else {
				_ = os.Setenv(k, *old)
			}
		}
	}()
	return RunDay0(args, stdin, stdout, stderr)
}

func nomEtatGarde(etat string) string {
	if etat == "production" {
		return "Production"
	}
	return etat
}

// RunSetup porte `mca-platform setup` avec support multi-pilotes `mac-kiac` et `linux-k3s` (C-110, C-143).
func RunSetup(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	platform, rest, err := parsePlatformFlag(args)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 2
	}
	if len(rest) > 1 {
		_, _ = fmt.Fprintf(stderr, "Trop d'arguments : %s\n%s", strings.Join(rest, " "), setupUsage())
		return 2
	}
	checkOnly := false
	for _, a := range rest {
		switch a {
		case "-h", "--help":
			_, _ = fmt.Fprint(stdout, setupUsage())
			return 0
		case "--check":
			checkOnly = true
		default:
			_, _ = fmt.Fprintf(stderr, "Option inconnue : %s\n%s", a, setupUsage())
			return 2
		}
	}
	if platform == "" {
		platform = drivers.DefaultPlatform()
	}

	cfg, err := LoadPlatformFolder(ProjectRoot())
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	guardMode := "install"
	if checkOnly {
		guardMode = "read"
	}
	if _, rc := OwnerCheck(cfg, guardMode, stderr); rc != 0 {
		return rc
	}

	drv, err := makeDriver(platform, cfg)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 2
	}

	timer := setupClock{start: time.Now()}
	var downloads setupDownloads
	var downloadErr error
	if drv.Name() == drivers.PlatformMacKiac {
		downloads, downloadErr = inspectSetupDownloads(cfg)
	}
	blockers, todo, existingState, preservedState := evaluateSetupState(drv, cfg, stdout, downloads, downloadErr)

	if checkOnly {
		_, _ = fmt.Fprintln(stdout)
		if len(blockers) == 0 {
			_, _ = fmt.Fprintf(stdout, "GO : l'installation peut commencer (%d étape(s) à faire) : setup --platform %s\n", todo, drv.Name())
			return 0
		}
		_, _ = fmt.Fprintf(stdout, "NO-GO : %s\n", strings.Join(blockers, " ; "))
		return 1
	}

	if os.Getenv("CONFIRM_SETUP") != "1" && len(blockers) == 1 && strings.HasPrefix(blockers[0], missingSetupKey) && promptSetupKey(cfg, stdin, stdout) {
		blockers = nil
	}
	if len(blockers) > 0 {
		_, _ = fmt.Fprintf(stderr, "NO-GO : %s\n", strings.Join(blockers, " ; "))
		return 1
	}

	// Confirmation unique (CONFIRM_SETUP=1 sans terminal).
	if os.Getenv("CONFIRM_SETUP") != "1" {
		if existingState != "" && existingState != "aucun-cluster" {
			_, _ = fmt.Fprintf(stdout, "Une plateforme existe déjà (état : %s) : l'installation la reprend sans rien supprimer.\n", existingState)
		}
		ans, hasTTY := readConfirmation(stdin, stdout, "   Installer ? [o/N] ")
		if !hasTTY {
			_, _ = fmt.Fprintln(stderr, "Refusé : pas de terminal pour confirmer. Relancez avec CONFIRM_SETUP=1. Rien n'a été fait.")
			return 1
		}
		if !isYesAnswer(ans) {
			_, _ = fmt.Fprintf(stderr, "Refusé : réponse « %s ». Rien n'a été fait.\n", ans)
			return 1
		}
	}

	reportPath := strings.TrimSpace(os.Getenv("MCA_SETUP_RAPPORT"))
	if reportPath == "" {
		reportPath = filepath.Join(cfg.PlatformDir, ".local", "state", "setup-report.txt")
	}
	writeReport := func(verdict string) {
		timer.report(cfg.PlatformDir, drv.Name(), reportPath, verdict, stdout, stderr)
	}

	if drv.Name() == drivers.PlatformMacKiac {
		timer.begin(1)
		_, _ = fmt.Fprintln(stdout, "\n=== 1/13 — Homebrew ===")
		if brewExecutable() == "" {
			if err := installSetupBrew(stdin, stdout, stderr); err != nil {
				writeReport("ROUGE : " + err.Error())
				return 1
			}
		}
		restore, err := enableSetupBrew(cfg.PlatformDir)
		defer restore()
		if err != nil {
			writeReport("ROUGE : " + err.Error())
			return 1
		}
		timer.begin(2)
		_, _ = fmt.Fprintln(stdout, "\n=== 2/13 — Outils (config/Brewfile) ===")
		if err := installSetupTools(cfg.PlatformDir, stdin, stdout, stderr); err != nil {
			writeReport("ROUGE : " + err.Error())
			return 1
		}
		timer.begin(3)
		_, _ = fmt.Fprintln(stdout, "\n=== 3/13 — Moteur container ===")
		if err := prepareSetupEngine(stdin, stdout, stderr); err != nil {
			writeReport("ROUGE : " + err.Error())
			return 1
		}
		timer.begin(4)
		_, _ = fmt.Fprintln(stdout, "\n=== 4/13 — Console ===")
		if !setupConsoleReady() {
			_ = runExecStream(3*time.Minute, nil, stdin, stdout, stderr, setupConsolePath(), "--verify")
			writeReport("ROUGE : console indisponible (reconstruire avec go -C code run ./cmd/mca-build puis vérifier avec mca-console --verify)")
			return 1
		}
		timer.begin(5)
		_, _ = fmt.Fprintln(stdout, "\n=== 5/13 — Téléchargements ===")
		if err := downloads.fetch(stdout, stderr); err != nil {
			writeReport("ROUGE : " + err.Error())
			return 1
		}
		timer.begin(6)
		_, _ = fmt.Fprintln(stdout, "\n=== 6/13 — oMLX et son modèle ===")
		if err := setupOMLX(cfg, downloads.dir, stdout); err != nil {
			writeReport("ROUGE : " + err.Error())
			return 1
		}
		timer.begin(7)
		_, _ = fmt.Fprintln(stdout, "\n=== 7/13 — Adresse du Mac vue des machines virtuelles ===")
		if address, err := setupGateway(cfg.PlatformDir); err != nil {
			writeReport("ROUGE : " + err.Error())
			return 1
		} else if address == "" {
			_, _ = fmt.Fprintln(stdout, "  ⚠ adresse illisible : le préflight du Day-0 la vérifiera")
		}

	}

	// Ordre impératif (C-110) : cache (8/13) → Day-0 phase 1 (9/13) → jeton/phase 2 (10-11/13) → verify (12/13) → Pause (13/13).

	// Étape 8/13 — Cache d'images
	timer.begin(8)
	_, _ = fmt.Fprintln(stdout, "\n=== 8/13 — Cache d'images ===")
	if script1 := strings.TrimSpace(os.Getenv("MCA_SCRIPT1")); script1 != "" {
		if rc := runExecStream(60*time.Minute, nil, stdin, stdout, stderr, script1); rc != 0 {
			writeReport("ROUGE : préparation du cache d'images en échec")
			return 1
		}
	} else {
		if rc := RunOfflineImages([]string{"--platform", drv.Name()}, stdin, stdout, stderr); rc != 0 {
			writeReport("ROUGE : préparation du cache d'images en échec")
			return 1
		}
	}
	_, _ = fmt.Fprintln(stdout, "  ✔ fait")

	// Étape 9/13 — Plateforme, phase 1 (Day-0)
	timer.begin(9)
	_, _ = fmt.Fprintln(stdout, "\n=== 9/13 — Plateforme, phase 1 ===")
	if rc := runDay0Subcommand(nil, []string{"MCA_GUIDE_JETON=1"}, stdin, stdout, stderr); rc != 0 {
		writeReport("ROUGE : Day-0 phase 1 en échec")
		return 1
	}
	_, _ = fmt.Fprintln(stdout, "  ✔ fait")

	// Étapes 10/13 et 11/13 — Jeton Woodpecker et Plateforme, phase 2
	timer.begin(10)
	_, _ = fmt.Fprintln(stdout, "\n=== 10/13 — Jeton Woodpecker ===")
	tokenFile := filepath.Join(cfg.PlatformDir, ".local", "secrets", "woodpecker-token.txt")
	if fileNonEmpty(tokenFile) {
		_, _ = fmt.Fprintln(stdout, "  ✔ déjà fait (donné pendant le Day-0)")
	} else {
		if rc := runDay0Subcommand([]string{"--finalize"}, []string{"MCA_GUIDE_JETON=1"}, stdin, stdout, stderr); rc != 0 {
			writeReport("ROUGE : --finalize a échoué")
			return 1
		}
		if !fileNonEmpty(tokenFile) {
			_, _ = fmt.Fprintln(stderr, "Erreur : jeton Woodpecker absent : relancez mca-platform setup dans un terminal.")
			writeReport("ROUGE : jeton Woodpecker absent")
			return 1
		}
		_, _ = fmt.Fprintln(stdout, "  ✔ fait")
	}

	timer.begin(11)
	_, _ = fmt.Fprintln(stdout, "\n=== 11/13 — Plateforme, phase 2 ===")
	if rc := runDay0Subcommand([]string{"--finalize-check"}, nil, nil, io.Discard, io.Discard); rc == 0 {
		_, _ = fmt.Fprintln(stdout, "  ✔ déjà faite (contrôlée : jeton accepté, secret de SonarQube défini)")
	} else {
		_, _ = fmt.Fprintln(stdout, "  phase 2 non faite : --finalize est relancé")
		if rc2 := runDay0Subcommand([]string{"--finalize"}, []string{"MCA_GUIDE_JETON=1"}, stdin, stdout, stderr); rc2 != 0 {
			writeReport("ROUGE : --finalize a échoué")
			return 1
		}
		if rc3 := runDay0Subcommand([]string{"--finalize-check"}, nil, nil, io.Discard, io.Discard); rc3 != 0 {
			writeReport("ROUGE : phase 2 toujours non faite après --finalize")
			return 1
		}
		_, _ = fmt.Fprintln(stdout, "  ✔ faite")
	}

	// Étape 12/13 — Verdict (--verify) : code 0 OK ; code 3 oMLX/LLM indisponible accepté avec avertissement ; autre code = échec avant Pause !
	timer.begin(12)
	_, _ = fmt.Fprintln(stdout, "\n=== 12/13 — Verdict ===")
	verifyRC := runDay0Subcommand([]string{"--verify"}, nil, stdin, stdout, stderr)
	if verifyRC == llmpreflight.ExitUnavailable {
		_, _ = fmt.Fprintln(stderr, "  ⚠ les tests passent sauf oMLX (non joué : il n'est pas disponible) ; relancez mca-platform day0 --verify quand il l'est")
	} else if verifyRC != 0 {
		_, _ = fmt.Fprintln(stderr, "Erreur : contrôle final en échec (voir ci-dessus) ; corrigez puis relancez mca-platform setup")
		writeReport("ROUGE : contrôle final en échec (la Pause n'a pas été posée)")
		return 1
	} else {
		_, _ = fmt.Fprintln(stdout, "  ✔ contrôle final vert")
	}
	if preservedState != "" {
		_, _ = fmt.Fprintf(stdout, "  Quick Start : non proposé (la plateforme est gardée en %s : il la remettrait à zéro)\n", nomEtatGarde(preservedState))
	} else {
		_, _ = fmt.Fprintln(stdout, "  Console : mca-console")
	}

	// Étape 13/13 — Pause (sauf si plateforme trouvée en Production ou en test au départ)
	timer.begin(13)
	_, _ = fmt.Fprintln(stdout, "\n=== 13/13 — Pause ===")
	pauseOK := true
	switch preservedState {
	case "production":
		_, _ = fmt.Fprintln(stdout, "  ✔ laissée en Production : les mises à jour de sécurité continuent")
	case "test":
		_, _ = fmt.Fprintln(stdout, "  ✔ laissée en test : le test n'est pas interrompu")
	default:
		curState := queryPlatformStateForSetup(drv, cfg)
		if curState == "pause" {
			_, _ = fmt.Fprintln(stdout, "  ✔ déjà fait")
		} else {
			var pRC int
			if platScript := strings.TrimSpace(os.Getenv("MCA_PLATEFORME_SCRIPT")); platScript != "" {
				pRC = runExecStream(5*time.Minute, nil, stdin, stdout, stderr, platScript, "pause")
			} else {
				pRC = RunPlatform([]string{"--platform", drv.Name(), "pause"}, stdin, stdout, stderr)
			}
			afterState := queryPlatformStateForSetup(drv, cfg)
			if pRC != 0 || afterState != "pause" {
				_, _ = fmt.Fprintf(stderr, "  ⚠ la plateforme est installée mais la Pause a échoué (état relu : %s) : relancez mca-platform platform pause\n", afterState)
				pauseOK = false
			} else {
				_, _ = fmt.Fprintln(stdout, "  ✔ fait")
			}
		}
	}

	if !pauseOK {
		writeReport("ROUGE : plateforme installée et vérifiée, mais la Pause a échoué")
		return 1
	}
	finalState := queryPlatformStateForSetup(drv, cfg)
	if finalState == "" {
		finalState = "inconnu"
	}

	switch finalState {
	case "pause":
		writeReport("VERT : plateforme installée, vérifiée, en Pause")
		_, _ = fmt.Fprintln(stdout, "✔ MCA est installé, vérifié et en Pause.")
		return 0
	case "production":
		writeReport("VERT : plateforme installée, vérifiée, laissée en production")
		_, _ = fmt.Fprintln(stdout, "✔ MCA est installé et vérifié, laissé en Production.")
		return 0
	case "test":
		writeReport("VERT : plateforme installée, vérifiée, laissée en test")
		_, _ = fmt.Fprintln(stdout, "✔ MCA est installé et vérifié, laissé en test.")
		return 0
	default:
		writeReport(fmt.Sprintf("ROUGE : plateforme installée et vérifiée, mais son état final est « %s »", finalState))
		return 1
	}
}

type omlxSettingsDoc struct {
	Auth struct {
		APIKey string `json:"api_key"`
	} `json:"auth"`
	Server struct {
		Host string `json:"host"`
		Port int    `json:"port"`
	} `json:"server"`
	Model struct {
		ModelDir  string   `json:"model_dir"`
		ModelDirs []string `json:"model_dirs"`
	} `json:"model"`
}

func checkOMLXBlockers(cfg *FolderConfig, stdout io.Writer) []string {
	var blockers []string
	omlxURL := EnvValue(cfg.PlatformDir, "OMLX_BASE_URL", "http://192.168.64.1:8000/v1")
	omlxPort := 8000
	if u, err := url.Parse(omlxURL); err == nil && u.Port() != "" {
		if p, err := strconv.Atoi(u.Port()); err == nil && p > 0 {
			omlxPort = p
		}
	}
	omlxBase := strings.TrimSpace(EnvValue(cfg.PlatformDir, "OMLX_BASE_PATH", filepath.Join(os.Getenv("HOME"), ".omlx")))
	keyFile := strings.TrimSpace(EnvValue(cfg.PlatformDir, "OMLX_API_KEY_FILE", filepath.Join(os.Getenv("HOME"), ".omlx", "api_key")))
	if cfg.KeyFile != "" {
		keyFile = cfg.KeyFile
	}
	appsDir := strings.TrimSpace(EnvValue(cfg.PlatformDir, "MCA_APPLICATIONS_DIR", "/Applications"))
	appExists := false
	if st, err := os.Stat(filepath.Join(appsDir, "oMLX.app")); err == nil && st.IsDir() {
		appExists = true
	}

	// Probe oMLX HTTP via curl (compatible avec la doublure réseau).
	omlxResponds := false
	probeURL := fmt.Sprintf("http://127.0.0.1:%d/v1/models", omlxPort)
	res := runExec(6*time.Second, nil, nil, "curl", "-s", "-o", "/dev/null", "-m", "5", "-w", "%{http_code}", probeURL)
	code := strings.TrimSpace(res.Stdout)
	if code == "200" || code == "401" {
		omlxResponds = true
	}
	omlxPresent := appExists || omlxResponds
	if !omlxPresent {
		return blockers
	}

	settingsPath := filepath.Join(omlxBase, "settings.json")
	raw, readErr := os.ReadFile(settingsPath)
	var doc omlxSettingsDoc
	hasSettings := readErr == nil && json.Unmarshal(raw, &doc) == nil
	unprotected := omlxResponds && setupUnknownKeyStatus(probeURL) == "200"
	if unprotected || hasSettings && doc.Auth.APIKey == "" && !fileNonEmpty(keyFile) {
		msg := fmt.Sprintf("%s : créez une clé pour MCA dans http://127.0.0.1:%d/admin et relancez setup au terminal pour la saisie masquée (%s)", missingSetupKey, omlxPort, keyFile)
		if unprotected {
			msg += " ; le serveur accepte toute clé"
		}
		_, _ = fmt.Fprintln(stdout, "  ✖ bloquant :", msg)
		blockers = append(blockers, msg)
	}

	if hasSettings {
		if doc.Server.Port != 0 && doc.Server.Port != omlxPort {
			msg := fmt.Sprintf("oMLX écoute sur le port %d et OMLX_BASE_URL dit %d : changez le port dans oMLX, ou OMLX_BASE_URL dans config/mca.env (MCA ne change pas le port d'un oMLX qui sert à d'autres usages)", doc.Server.Port, omlxPort)
			_, _ = fmt.Fprintf(stdout, "  ✖ bloquant : %s\n", msg)
			blockers = append(blockers, msg)
		}
		defaultModelDir := filepath.Join(omlxBase, "models")
		modelDir := defaultModelDir
		if len(doc.Model.ModelDirs) > 0 && strings.TrimSpace(doc.Model.ModelDirs[0]) != "" {
			modelDir = strings.TrimSpace(doc.Model.ModelDirs[0])
		} else if strings.TrimSpace(doc.Model.ModelDir) != "" {
			modelDir = strings.TrimSpace(doc.Model.ModelDir)
		}
		if modelDir == "~" {
			modelDir = os.Getenv("HOME")
		} else if strings.HasPrefix(modelDir, "~/") {
			modelDir = filepath.Join(os.Getenv("HOME"), strings.TrimPrefix(modelDir, "~/"))
		}
		needsModel := false
		if omlxResponds {
			needsModel = !setupServesModel(cfg, fmt.Sprintf("http://127.0.0.1:%d", omlxPort))
		} else {
			needsModel = !fileNonEmpty(filepath.Join(modelDir, setupModel, "config.json"))
		}
		if needsModel {
			st, err := os.Stat(modelDir)
			usable := (err == nil && st.IsDir() && unix.Access(modelDir, unix.W_OK) == nil) || modelDir == defaultModelDir
			if !usable {
				msg := fmt.Sprintf("dossier de modèles d'oMLX absent ou inaccessible : branchez le disque de %s, puis relancez", modelDir)
				_, _ = fmt.Fprintf(stdout, "  ✖ bloquant : %s\n", msg)
				blockers = append(blockers, msg)
			} else if err == nil && st.IsDir() {
				const modelFreeMinGB = 7
				if gb := setupFreeGB(modelDir); gb < modelFreeMinGB {
					msg := fmt.Sprintf("%d Go libres dans le dossier de modèles d'oMLX (%s), %d exigés : libérez de la place", gb, modelDir, modelFreeMinGB)
					_, _ = fmt.Fprintf(stdout, "  ✖ bloquant : %s\n", msg)
					blockers = append(blockers, msg)
				}
			}
		}
	}
	return blockers
}

func evaluateSetupState(drv drivers.Driver, cfg *FolderConfig, stdout io.Writer, downloads setupDownloads, downloadErr error) (blockers []string, todo int, existingState, preservedState string) {
	_, _ = fmt.Fprintf(stdout, "Installation de MCA (%s) : contrôle des prérequis.\n", drv.Name())
	_, _ = fmt.Fprintln(stdout, "\n=== Prérequis hôte ===")

	existingState, lastState := queryPlatformStateWithLast(drv, cfg)
	if drv.Name() == drivers.PlatformMacKiac {
		blockers = append(blockers, setupMacBlockers(cfg, existingState != "" && existingState != "aucun-cluster", stdout)...)

		blockers = append(blockers, checkOMLXBlockers(cfg, stdout)...)
		table := setupTable{out: stdout}
		table.mac(cfg, existingState != "" && existingState != "aucun-cluster", downloads, downloadErr)
		todo += table.todo
		blockers = append(blockers, table.blockers...)

	} else {
		if err := drv.CheckPrereqs(); err != nil {
			_, _ = fmt.Fprintf(stdout, "  ✖ bloquant : %v\n", err)
			blockers = append(blockers, err.Error())
		} else {
			_, _ = fmt.Fprintf(stdout, "  ✔ pilote %s prêt\n", drv.Name())
		}
		// Profil Linux k3s (C-143) : vérifier projects.yaml, cache hors ligne et joignabilité LLM_BASE_URL si configuré.
		if _, err := os.Stat(filepath.Join(cfg.PlatformDir, "config", "projects.yaml")); err != nil {
			msg := "config/projects.yaml introuvable"
			_, _ = fmt.Fprintf(stdout, "  ✖ bloquant : %s\n", msg)
			blockers = append(blockers, msg)
		} else {
			_, _ = fmt.Fprintln(stdout, "  ✔ prêt : config/projects.yaml")
		}
		if llmURL := strings.TrimSpace(EnvValue(cfg.PlatformDir, "LLM_BASE_URL", "")); llmURL != "" {
			_, _ = fmt.Fprintf(stdout, "  ✔ configuré : API OpenAI externe (%s)\n", llmURL)
		}
	}

	if existingState != "" && existingState != "aucun-cluster" {
		_, _ = fmt.Fprintf(stdout, "  ✔ plateforme déjà installée (état : %s)\n", existingState)
		switch existingState {
		case "production", "test":
			preservedState = existingState
		case "coupure", "arretee":
			if lastState == "production" || lastState == "test" {
				preservedState = lastState
			}
		}
	}

	// Étapes cache / Day-0 / jeton / Pause
	targetArch := "arm64"
	if drv.Name() == drivers.PlatformLinuxK3s {
		targetArch = "amd64"
	}
	table := setupTable{out: stdout}
	table.platform(cfg, targetArch, existingState, preservedState)
	todo += table.todo
	return blockers, todo, existingState, preservedState
}

func queryPlatformStateForSetup(drv drivers.Driver, cfg *FolderConfig) string {
	e, _ := queryPlatformStateWithLast(drv, cfg)
	return e
}

func queryPlatformStateWithLast(drv drivers.Driver, cfg *FolderConfig) (etat, dernier string) {
	if platScript := strings.TrimSpace(os.Getenv("MCA_PLATEFORME_SCRIPT")); platScript != "" {
		res := runExec(15*time.Second, nil, nil, platScript, "status", "--json")
		if res.Err == nil {
			var obj struct {
				Etat        string `json:"etat"`
				DernierEtat string `json:"dernier_etat"`
			}
			if json.Unmarshal([]byte(strings.TrimSpace(res.Stdout)), &obj) == nil {
				return obj.Etat, obj.DernierEtat
			}
		}
		return "", ""
	}
	st := probePlatformStatus(drv, cfg)
	if st.DernierEtat != nil {
		dernier = *st.DernierEtat
	}
	return st.Etat, dernier
}

func fileNonEmpty(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir() && st.Size() > 0
}
