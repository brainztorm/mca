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
)

const setupOMLXRefVersion = "0.7.2"

type setupTable struct {
	out      io.Writer
	todo     int
	blockers []string
}

func (s *setupTable) step(name string, ready bool, action string) {
	if ready {
		_, _ = fmt.Fprintln(s.out, "  ✔ prêt :", name)
		return
	}
	s.todo++
	_, _ = fmt.Fprintf(s.out, "  ✖ à faire : %s : %s\n", name, action)
}
func (s *setupTable) block(msg string) {
	_, _ = fmt.Fprintln(s.out, "  ✖ bloquant :", msg)
	s.blockers = append(s.blockers, msg)
}
func (s operation) setupKeyPath(cfg *FolderConfig) string {
	if cfg.KeyFile != "" {
		return cfg.KeyFile
	}
	return s.envValue(cfg.PlatformDir, "OMLX_API_KEY_FILE", filepath.Join(s.getenv("HOME"), ".omlx", "api_key"))
}

type setupOMLXState struct {
	app, responds, settings, compatible, served, marked bool
	keyAccepted, hasSettingsKey, unprotected            bool
	version                                             string
	host                                                string
	keyPath                                             string
	modelDir                                            string
	port                                                int
	expectedPort                                        int
}

func (s operation) resolveOMLXModelDir(base string, dirs []string, dir string) string {
	path := strings.TrimSpace(dir)
	if len(dirs) > 0 && strings.TrimSpace(dirs[0]) != "" {
		path = strings.TrimSpace(dirs[0])
	}
	switch {
	case path == "":
		return filepath.Join(base, "models")
	case path == "~":
		return s.getenv("HOME")
	case strings.HasPrefix(path, "~/"):
		return filepath.Join(s.getenv("HOME"), strings.TrimPrefix(path, "~/"))
	default:
		return path
	}
}

func (runtime operation) inspectSetupOMLX(cfg *FolderConfig) setupOMLXState {
	root := cfg.PlatformDir
	endpoint, host := runtime.setupOMLXEndpoint(root)
	expectedPort := 8000
	if u, err := url.Parse(endpoint); err == nil && u.Port() != "" {
		if p, err := strconv.Atoi(u.Port()); err == nil && p > 0 {
			expectedPort = p
		}
	}
	dir := filepath.Join(runtime.envValue(root, "MCA_APPLICATIONS_DIR", "/Applications"), "oMLX.app")
	app, err := os.Stat(dir)
	base := runtime.modelBasePath(root)
	s := setupOMLXState{
		app:          err == nil && app.IsDir(),
		responds:     runtime.setupOMLXResponds(endpoint),
		keyPath:      runtime.setupKeyPath(cfg),
		modelDir:     filepath.Join(base, "models"),
		expectedPort: expectedPort,
	}
	if s.app {
		s.version = runtime.setupCommandOutput("plutil", "-extract", "CFBundleShortVersionString", "raw", filepath.Join(dir, "Contents", "Info.plist"))
	}
	var doc omlxSettingsDoc
	if raw, err := os.ReadFile(filepath.Join(base, "settings.json")); err == nil {
		uerr := json.Unmarshal(raw, &doc)
		clear(raw)
		if uerr == nil {
			s.settings = true
			s.hasSettingsKey = stripKeyNewlines(doc.Auth.APIKey) != ""
			s.host = doc.Server.Host
			s.port = doc.Server.Port
			s.modelDir = runtime.resolveOMLXModelDir(base, doc.Model.ModelDirs, doc.Model.ModelDir)
			if s.host == "" {
				s.host = "127.0.0.1"
			}
			if s.port == 0 {
				s.port = 8000
			}
			for _, e := range strings.Split(s.host, ",") {
				switch strings.TrimSpace(e) {
				case host, "::", "*", "0.0.0.0":
					s.compatible = true
				}
			}
		}
	}
	if s.responds {
		s.unprotected = runtime.setupUnknownKeyStatus(endpoint+"/v1/models") == "200"
		_, s.keyAccepted = runtime.setupMCAKeyAccepted(cfg, endpoint)
		s.served = runtime.setupServesModel(cfg, endpoint)
	}
	_, err = os.Stat(filepath.Join(root, ".local/state/omlx-preflight-ok"))
	s.marked = err == nil
	return s
}

func (s setupOMLXState) present() bool {
	return s.app || s.responds
}

func (s setupOMLXState) versionOK() bool {
	return !s.app || s.version == "" || compareSetupVersion(s.version, setupOMLXRefVersion) >= 0
}

func (s setupOMLXState) ready() bool {
	return s.present() && s.versionOK() && s.settings && s.port == s.expectedPort && s.responds && !s.unprotected && s.keyAccepted && s.served && s.compatible && s.marked
}

func (s setupOMLXState) action() string {
	if !s.app && !s.responds {
		return "setup installe oMLX " + setupOMLXRefVersion + ", configure son écoute et ajoute le modèle " + setupModel
	}
	if !s.responds {
		return "ouvrez oMLX, puis relancez le préflight local"
	}
	if s.settings && !s.unprotected && !s.keyAccepted && s.hasSettingsKey {
		return "setup garde les réglages existants ; la clé de ses réglages sera copiée dans le fichier de clé de MCA, complète le modèle et vérifie le préflight local"
	}
	return "setup garde les réglages existants, complète le modèle et vérifie le préflight local"
}

func formatSetupSizeGB(bytes int64) string {
	return strings.Replace(fmt.Sprintf("%.1f", float64(bytes)/1_000_000_000), ".", ",", 1)
}

func setupOMLXNoKeyGuidance(port int) string {
	return fmt.Sprintf("oMLX n'a aucune clé (il accepte toute requête venue de ce Mac) : créez-en une dans son tableau de bord (http://127.0.0.1:%d/admin), puis relancez mca-platform setup dans un terminal (la clé vous sera demandée, saisie masquée) ; MCA ne crée jamais cette clé", port)
}

func writeSetupOMLXDetails(out io.Writer, s setupOMLXState, modelBytes int64) {
	if !s.present() {
		return
	}
	if s.app {
		if s.versionOK() {
			if s.version != "" && s.version != setupOMLXRefVersion {
				_, _ = fmt.Fprintf(out, "    ✔ déjà là, compatible : application oMLX %s (plus récente que %s : gardée, le préflight tranche)\n", s.version, setupOMLXRefVersion)
			} else {
				ver := s.version
				if ver == "" {
					ver = "?"
				}
				_, _ = fmt.Fprintf(out, "    ✔ déjà là, compatible : application oMLX %s\n", ver)
			}
		} else {
			_, _ = fmt.Fprintf(out, "    ✖ oMLX %s est plus ancienne que %s : elle sera remplacée (.dmg téléchargé, oMLX arrêté puis relancé, l'ancienne application gardée sous un autre nom)\n", s.version, setupOMLXRefVersion)
		}
	} else {
		_, _ = fmt.Fprintf(out, "    ✔ déjà là, compatible : oMLX installé autrement (il répond sur le port %d)\n", s.expectedPort)
	}
	if !s.settings {
		_, _ = fmt.Fprintln(out, "    ✖ réglages d'oMLX absents : ils seront écrits (clé, adresse d'écoute, port)")
		return
	}
	if s.port == s.expectedPort {
		_, _ = fmt.Fprintf(out, "    ✔ déjà là, compatible : port %d\n", s.expectedPort)
	} else {
		_, _ = fmt.Fprintf(out, "    ✖ port %d dans les réglages d'oMLX, %d dans OMLX_BASE_URL : à corriger par vous (MCA ne change pas le port d'oMLX)\n", s.port, s.expectedPort)
	}
	if !s.responds {
		_, _ = fmt.Fprintf(out, "    ✖ oMLX ne répond pas sur le port %d : ouvrez-le\n", s.expectedPort)
		return
	}
	switch {
	case s.unprotected:
		_, _ = fmt.Fprintf(out, "    ✖ %s\n", setupOMLXNoKeyGuidance(s.expectedPort))
	case s.keyAccepted:
		_, _ = fmt.Fprintln(out, "    ✔ déjà là, compatible : clé de MCA acceptée par oMLX")
	case s.hasSettingsKey:
		_, _ = fmt.Fprintf(out, "    ✖ clé de MCA absente ou refusée : la clé des réglages d'oMLX sera copiée dans %s (l'ancien fichier gardé sous un autre nom)\n", s.keyPath)
	default:
		_, _ = fmt.Fprintln(out, "    ✖ clé de MCA refusée et aucune clé dans les réglages d'oMLX : à régler par vous")
	}
	if s.compatible {
		_, _ = fmt.Fprintf(out, "    ✔ déjà là, compatible : écoute d'oMLX (%s)\n", s.host)
	} else {
		_, _ = fmt.Fprintln(out, "    ✖ adresse des machines virtuelles ajoutée à l'écoute d'oMLX, qui sera redémarré une fois (copie de ses réglages gardée : settings.json.avant-mca)")
	}
	if s.served {
		_, _ = fmt.Fprintf(out, "    ✔ déjà là, compatible : modèle %s servi\n", filepath.Base(setupModel))
	} else {
		_, _ = fmt.Fprintf(out, "    ✖ modèle absent du dossier %s : il sera téléchargé (≈ %s Go) et ajouté, sans redémarrer oMLX\n", s.modelDir, formatSetupSizeGB(modelBytes))
	}
	if s.present() && s.versionOK() && s.settings && s.port == s.expectedPort && s.responds && !s.unprotected && s.keyAccepted && s.served && s.compatible && !s.marked {
		_, _ = fmt.Fprintln(out, "    ✖ préflight local oMLX non encore enregistré (.local/state/omlx-preflight-ok absent : lancer mca-llm-preflight ou mca-platform setup)")
	}
	if !s.unprotected && !s.keyAccepted && s.hasSettingsKey {
		_, _ = fmt.Fprintln(out, "  oMLX est déjà installé et sera gardé : la clé de ses réglages sera copiée dans le fichier de clé de MCA.")
	}
}

func (s *setupTable) mac(runtime operation, cfg *FolderConfig, installed bool, downloads setupDownloads, downloadErr error) {
	root := cfg.PlatformDir
	s.step("1/13 Homebrew", runtime.brewPath() != "", "setup (installeur officiel de Homebrew, mot de passe du Mac)")
	actions := runtime.inspectSetupTools(root).actions(runtime, root)
	s.step("2/13 Outils (config/Brewfile)", len(actions) == 0, strings.Join(actions, " ; "))
	engine := runtime.inspectSetupEngine()
	actions = engine.actions()
	s.step("3/13 Moteur container", len(actions) == 0, strings.Join(actions, " ; "))
	s.step("4/13 Console", runtime.setupConsoleReady(), "go -C code run ./cmd/mca-build (puis mca-console --verify)")
	if downloadErr != nil {
		s.block(downloadErr.Error())
	}
	s.step("5/13 Téléchargements (config/downloads.txt)", downloadErr == nil && len(downloads.missing) == 0, fmt.Sprintf("setup télécharge %d fichier(s), %d octets dans %s", len(downloads.missing), downloads.bytes, downloads.dir))
	omlx := runtime.inspectSetupOMLX(cfg)
	writeSetupOMLXDetails(s.out, omlx, downloads.modelBytes)
	s.step("6/13 oMLX et son modèle", omlx.ready(), omlx.action())
	switch {
	case !engine.running:
		s.step("7/13 Adresse du Mac vue des machines virtuelles", false, "à vérifier après l’étape 3")
	default:
		addr, err := runtime.setupGateway(root)
		if err != nil {
			s.block("7/13 Adresse du Mac : " + err.Error())
		} else if addr == "" {
			s.step("7/13 Adresse du Mac vue des machines virtuelles", false, "à vérifier : container network inspect default ne donne pas d’adresse")
		} else {
			s.step("7/13 Adresse du Mac vue des machines virtuelles ("+addr+")", true, "")
		}
	}
	if !installed {
		lanTable := runtime.envValue(root, "MCA_LAN_COMPUTERS", "")
		lanPort := runtime.envValue(root, "MCA_LAN_PORT", "30080")
		inLAN := false
		for _, entry := range strings.Fields(lanTable) {
			if k, _, ok := strings.Cut(entry, "="); ok && k == cfg.ClusterName {
				inLAN = true
				break
			}
		}
		if inLAN {
			res := runtime.captureCommand(6*time.Second, nil, nil, "lsof", "-nP", "-iTCP:"+lanPort, "-sTCP:LISTEN")
			taken := ""
			if lines := strings.Split(strings.TrimSpace(res.Stdout), "\n"); len(lines) >= 2 {
				fields := strings.Fields(lines[1])
				if len(fields) >= 2 {
					taken = fmt.Sprintf("%s (pid %s)", fields[0], fields[1])
				} else {
					taken = strings.TrimSpace(lines[1])
				}
			}
			if taken == "" {
				s.step(fmt.Sprintf("Réseau local : le port %s du Mac est libre (publié à la création du cluster, toutes les interfaces IPv4)", lanPort), true, "")
			} else {
				s.block(fmt.Sprintf("réseau local : le port %s du Mac est pris par %s : libérez-le, ou changez MCA_LAN_PORT dans config/mca.env (le même sur les deux Mac)", lanPort, taken))
			}
		}
	}
}
func (s *setupTable) platform(cfg *FolderConfig, arch, existing, preserved string) {
	installed := existing != "" && existing != "aucun-cluster"
	cacheReady := false
	if arch == "arm64" {
		st, err := os.Stat(filepath.Join(cfg.PlatformDir, ".local", "offline-images", "images.txt"))
		cacheReady = err == nil && st.Mode().IsRegular()
	} else {
		cacheReady = VerifyOfflineCache(cfg.PlatformDir, arch).State == CacheValid
	}
	s.step("8/13 Cache d'images", cacheReady, "mca-platform offline-images")
	s.step("9/13 Plateforme, phase 1 (Day-0)", installed, "mca-platform day0")
	token := fileNonEmpty(filepath.Join(cfg.PlatformDir, ".local", "secrets", "woodpecker-token.txt"))
	s.step("10/13 Jeton Woodpecker", token, "setup ouvre les pages pour copier le jeton Woodpecker")
	s.step("11/13 Plateforme, phase 2", installed && token, "mca-platform day0 --finalize")
	s.step("12/13 Verdict (contrôle complet : mca-platform day0 --verify)", installed, "mca-platform day0 --verify")
	name := "13/13 Pause"
	switch preserved {
	case "production":
		name = "13/13 Pause : non, laissée en Production (les mises à jour de sécurité continuent ; un test n'est pas interrompu)"
	case "test":
		name = "13/13 Pause : non, laissée en test (les mises à jour de sécurité continuent ; un test n'est pas interrompu)"
	}
	s.step(name, existing == "pause" || preserved != "", "mca-platform platform pause")
}
