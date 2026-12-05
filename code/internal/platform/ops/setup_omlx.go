package ops

import (
	"fmt"
	"io"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/llmpreflight"
)

func (s operation) setupMCAKeyAccepted(cfg *FolderConfig, endpoint string) (string, bool) {
	token := readSetupKeyFile(s.setupKeyPath(cfg))
	if token == "" {
		return "", false
	}
	if s.setupKeyStatus(endpoint+"/v1/models", token) != "200" {
		return "", false
	}
	return token, true
}

func (s operation) ensureSetupOMLXKey(cfg *FolderConfig, endpoint string, port int, out io.Writer) (string, error) {
	modelsURL := endpoint + "/v1/models"
	if !s.setupRejectsUnknownKey(modelsURL) {
		return "", fmt.Errorf("oMLX n'a aucune clé (il accepte toute requête venue de ce Mac) : créez-en une dans son tableau de bord (http://127.0.0.1:%d/admin), puis relancez mca-platform setup dans un terminal (la clé vous sera demandée, saisie masquée) ; MCA ne crée jamais cette clé", port)
	}
	if token, ok := s.setupMCAKeyAccepted(cfg, endpoint); ok {
		_, _ = fmt.Fprintln(out, "  ✔ la clé de MCA est acceptée par oMLX")
		return token, nil
	}
	keyPath := s.setupKeyPath(cfg)
	settingsKey := s.readOMLXSettingsAPIKey(cfg.PlatformDir)
	if settingsKey == "" {
		return "", fmt.Errorf("oMLX refuse la clé de MCA (%s) et n'a aucune clé dans ses réglages (auth.api_key) : mettez dans %s la clé d'oMLX (tableau de bord d'oMLX, ou pbcopy), puis relancez mca-platform setup", keyPath, keyPath)
	}
	if _, err := os.Lstat(keyPath); err == nil {
		backup := keyPath + ".avant-mca." + time.Now().Format("20060102-150405")
		if err := os.Rename(keyPath, backup); err != nil {
			return "", fmt.Errorf("oMLX et son modèle : ancien fichier de clé impossible à mettre de côté : %w", err)
		}
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("oMLX et son modèle : ancien fichier de clé impossible à mettre de côté : %w", err)
	}
	if err := writeSetupKeyFile(keyPath, settingsKey); err != nil {
		return "", fmt.Errorf("oMLX et son modèle : fichier de clé impossible à écrire : %w", err)
	}
	token, ok := s.setupMCAKeyAccepted(cfg, endpoint)
	if !ok {
		return "", fmt.Errorf("oMLX refuse aussi la clé principale de ses propres réglages : vérifiez la clé dans le tableau de bord d'oMLX et dans %s, puis relancez mca-platform setup", keyPath)
	}
	_, _ = fmt.Fprintf(out, "  ✔ la clé d'oMLX (de ses réglages) est écrite dans %s (l'ancien fichier, s'il existait, est gardé : api_key.avant-mca.<date>)\n", keyPath)
	return token, nil
}

func (s operation) waitSetupOMLX(root, endpoint string) bool {
	seconds, _ := strconv.Atoi(s.envValue(root, "MCA_SETUP_ATTENTE_OMLX", "120"))
	limit := time.Now().Add(time.Duration(seconds) * time.Second)
	for {
		if s.setupOMLXResponds(endpoint) {
			return true
		}
		if time.Until(limit) <= 0 {
			return false
		}
		time.Sleep(min(5*time.Second, time.Until(limit)))
	}
}

func (s operation) reloadSetupModel(cfg *FolderConfig, endpoint, token string) bool {
	seconds, _ := strconv.Atoi(s.envValue(cfg.PlatformDir, "MCA_SETUP_PAUSE_RECHARGE", "10"))
	for i := 0; i < 3; i++ {
		input := strings.NewReader("header = \"Authorization: Bearer " + token + "\"\n")
		_ = s.captureCommand(65*time.Second, nil, input, "curl", "-s", "-m", "60", "-X", "POST", "-o", "/dev/null", "-K", "-", endpoint+"/admin/api/reload")
		if s.setupServesModel(cfg, endpoint) {
			return true
		}
		if i < 2 {
			time.Sleep(time.Duration(seconds) * time.Second)
		}
	}
	return false
}

func (s operation) ensureSetupModel(cfg *FolderConfig, endpoint, token, source, final string) error {
	if s.setupServesModel(cfg, endpoint) {
		return nil
	}
	if st, err := os.Stat(final); err == nil && st.IsDir() {
		if s.reloadSetupModel(cfg, endpoint, token) {
			return nil
		}
		a, aerr := setupModelFiles(source)
		b, berr := setupModelFiles(final)
		if aerr == nil && berr == nil && len(a) > 0 && maps.Equal(a, b) {
			return fmt.Errorf("modèle complet dans %s : rechargez ses modèles dans oMLX puis relancez setup", final)
		}
	}
	if err := s.copySetupModel(source, final); err != nil {
		return err
	}
	if !s.reloadSetupModel(cfg, endpoint, token) {
		return fmt.Errorf("modèle rangé dans %s mais non servi : rechargez les modèles dans oMLX puis relancez setup", final)
	}
	return nil
}

func (s operation) setupOMLX(cfg *FolderConfig, downloads string, out io.Writer) error {
	root := cfg.PlatformDir
	state := s.inspectSetupOMLX(cfg)
	if state.ready() {
		_, _ = fmt.Fprintln(out, "  ✔ oMLX et son modèle déjà prêts")
		return nil
	}
	endpoint, host := s.setupOMLXEndpoint(root)
	u, err := url.Parse(endpoint)
	if err != nil {
		return err
	}
	port, _ := strconv.Atoi(u.Port())
	mark := filepath.Join(root, ".local/state/omlx-preflight-ok")
	if err := os.Remove(mark); err != nil && !os.IsNotExist(err) {
		return err
	}
	app := filepath.Join(s.envValue(root, "MCA_APPLICATIONS_DIR", "/Applications"), "oMLX.app")
	cli := filepath.Join(app, "Contents/MacOS/omlx-cli")
	fresh := !state.app && !state.responds
	replace := state.app && state.version != "" && compareSetupVersion(state.version, "0.7.2") < 0
	source := filepath.Join(downloads, "models", setupModel)
	final := filepath.Join(modelStoragePathForHome(s.modelBasePath(root), s.getenv("HOME")), setupModel)
	if fresh || replace {
		if fresh && s.setupCommandOutput("lsof", "-nP", "-iTCP:"+u.Port(), "-sTCP:LISTEN") != "" {
			return fmt.Errorf("port %d déjà pris : lsof -nP -iTCP:%d -sTCP:LISTEN", port, port)
		}
		if replace {
			_ = s.captureCommand(time.Minute, nil, nil, cli, "stop")
		}
		if err := s.copySetupOMLXApp(app, downloads, state.version, out); err != nil {
			return fmt.Errorf("%w ; ouvrez le .dmg et copiez oMLX.app dans %s", err, filepath.Dir(app))
		}
	}
	if err := s.setupInitialOMLXSettings(cfg, host, port); err != nil {
		return err
	}
	if fresh {
		if err := s.copySetupModel(source, final); err != nil {
			return err
		}
	}
	if fresh || replace {
		if s.captureCommand(90*time.Second, nil, nil, cli, "start").Err != nil || !s.waitSetupOMLX(root, endpoint) {
			return fmt.Errorf("ouvrez %s, répondez à la fenêtre du premier lancement puis relancez setup", app)
		}
	}
	state = s.inspectSetupOMLX(cfg)
	if !state.responds {
		return fmt.Errorf("oMLX ne répond pas sur le port %d : ouvrez %s puis relancez setup", port, app)
	}
	if state.port != port {
		return fmt.Errorf("oMLX écoute sur le port %d, OMLX_BASE_URL dit %d", state.port, port)
	}
	token, err := s.ensureSetupOMLXKey(cfg, endpoint, port, out)
	if err != nil {
		return err
	}
	if !state.compatible {
		if err := s.addOMLXListenHost(root, state.host, host); err != nil {
			return err
		}
		if s.captureCommand(90*time.Second, nil, nil, cli, "restart").Err != nil || !s.waitSetupOMLX(root, endpoint) {
			return fmt.Errorf("redémarrez oMLX puis relancez setup pour vérifier son écoute sur %s", host)
		}
	}
	if err := s.ensureSetupModel(cfg, endpoint, token, source, final); err != nil {
		return err
	}
	var models []string
	for _, key := range []string{"OMLX_CODE_MODEL", "OMLX_UI_MODEL"} {
		if name := s.envValue(root, key, ""); name != "" {
			models = append(models, name)
		}
	}
	if len(models) == 0 {
		models = []string{filepath.Base(setupModel)}
	}
	p := llmpreflight.Preflight{BaseURL: endpoint + "/v1", APIKey: token, Models: models, Out: out, Timeout: 180 * time.Second}
	if p.Run() != 0 {
		return fmt.Errorf("le préflight local d’oMLX a échoué : corrigez le modèle puis relancez setup")
	}
	if err := os.MkdirAll(filepath.Dir(mark), 0755); err != nil {
		return err
	}
	return os.WriteFile(mark, nil, 0644)
}
