package ops

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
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

const setupModel = "mlx-community/Qwen3.5-9B-MLX-4bit"

type setupDownload struct {
	rel, url, digest string
	size             int64
}
type setupDownloads struct {
	dir        string
	missing    []setupDownload
	bytes      int64
	modelBytes int64
}

func (d setupDownload) matches(path string) bool {
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() || st.Size() != d.size {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	alg, digest, _ := strings.Cut(d.digest, ":")
	h := sha256.New()
	if alg == "git" {
		h = sha1.New()
		_, _ = fmt.Fprintf(h, "blob %d%c", d.size, 0)
	}
	_, err = io.Copy(h, f)
	return err == nil && hex.EncodeToString(h.Sum(nil)) == digest
}

func (s operation) setupOMLXEndpoint(root string) (endpoint, vmHost string) {
	u, err := url.Parse(s.envValue(root, "OMLX_BASE_URL", "http://192.168.64.1:8000/v1"))
	if err != nil {
		return "http://127.0.0.1:8000", "192.168.64.1"
	}
	port := u.Port()
	if port == "" {
		port = "80"
	}
	return "http://127.0.0.1:" + port, u.Hostname()
}

func (s operation) setupOMLXResponds(endpoint string) bool {
	status := s.setupCommandOutput("curl", "-s", "-m", "5", "-o", "/dev/null", "-w", "%{http_code}", endpoint+"/v1/models")
	return status == "200" || status == "401"
}

func (s operation) setupServesModelWithKey(endpoint, token string) bool {
	if token == "" || strings.ContainsAny(token, "\r\n\"\\") {
		return false
	}
	input := strings.NewReader("header = \"Authorization: Bearer " + token + "\"\n")
	res := s.captureCommand(10*time.Second, nil, input, "curl", "-fsS", "-m", "8", "-K", "-", endpoint+"/v1/models")
	var result struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if res.Err != nil || json.Unmarshal([]byte(res.Stdout), &result) != nil {
		return false
	}
	for _, m := range result.Data {
		if m.ID == filepath.Base(setupModel) {
			return true
		}
	}
	return false
}

func (s operation) setupServesModel(cfg *FolderConfig, endpoint string) bool {
	if token := readSetupKeyFile(s.setupKeyPath(cfg)); s.setupServesModelWithKey(endpoint, token) {
		return true
	}
	if settingsKey := s.readOMLXSettingsAPIKey(cfg.PlatformDir); settingsKey != "" {
		return s.setupServesModelWithKey(endpoint, settingsKey)
	}
	return false
}

func (s operation) setupDownloadNeeds(cfg *FolderConfig) (app, model bool) {
	endpoint, _ := s.setupOMLXEndpoint(cfg.PlatformDir)
	responds := s.setupOMLXResponds(endpoint)
	appPath := filepath.Join(s.envValue(cfg.PlatformDir, "MCA_APPLICATIONS_DIR", "/Applications"), "oMLX.app")
	if st, err := os.Stat(appPath); err == nil && st.IsDir() {
		v := s.setupCommandOutput("plutil", "-extract", "CFBundleShortVersionString", "raw", filepath.Join(appPath, "Contents", "Info.plist"))
		app = v != "" && compareSetupVersion(v, "0.7.2") < 0
	} else {
		app = !responds
	}
	if responds {
		return app, !s.setupServesModel(cfg, endpoint)
	}
	return app, !fileNonEmpty(filepath.Join(modelStoragePathForHome(s.modelBasePath(cfg.PlatformDir), s.getenv("HOME")), setupModel, "config.json"))
}

func compareSetupVersion(a, b string) int {
	left, right := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < max(len(left), len(right)); i++ {
		var l, r int
		if i < len(left) {
			l, _ = strconv.Atoi(left[i])
		}
		if i < len(right) {
			r, _ = strconv.Atoi(right[i])
		}
		if l < r {
			return -1
		}
		if l > r {
			return 1
		}
	}
	return 0
}

func (s operation) inspectSetupDownloads(cfg *FolderConfig) (setupDownloads, error) {
	root := cfg.PlatformDir
	d := setupDownloads{dir: s.envValue(root, "MCA_DOWNLOADS_DIR", filepath.Join(root, ".local", "downloads"))}
	file := s.envValue(root, "MCA_DOWNLOADS_LIST", filepath.Join(root, "config", "downloads.txt"))
	raw, err := os.ReadFile(file)
	if err != nil {
		return d, err
	}
	var needsKnown, app, model bool
	for i, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Fields(line)
		if len(f) != 4 {
			return d, fmt.Errorf("%s, ligne %d : quatre champs attendus", file, i+1)
		}
		alg, digest, _ := strings.Cut(f[2], ":")
		hashBytes, e := hex.DecodeString(digest)
		size, err := strconv.ParseInt(f[1], 10, 64)
		validDigest := alg == "git" && len(hashBytes) == 20 || alg == "sha256" && len(hashBytes) == 32
		if !filepath.IsLocal(f[0]) || filepath.Clean(f[0]) != f[0] || size < 0 || err != nil || e != nil || !validDigest {
			return d, fmt.Errorf("%s, ligne %d : chemin, taille ou empreinte invalide", file, i+1)
		}
		isApp, isModel := strings.HasPrefix(f[0], "omlx/"), strings.HasPrefix(f[0], "models/")
		if isModel {
			d.modelBytes += size
		}
		if !needsKnown && (isApp || isModel) {
			app, model = s.setupDownloadNeeds(cfg)
			needsKnown = true
		}
		if isApp && !app || isModel && !model {
			continue
		}
		entry := setupDownload{rel: f[0], url: f[3], digest: f[2], size: size}
		if !entry.matches(filepath.Join(d.dir, entry.rel)) {
			d.missing = append(d.missing, entry)
			d.bytes += size
		}
	}
	return d, nil
}

func (d setupDownloads) quarantine(path, rel string) error {
	p := filepath.Join(d.dir, ".rejetes", rel+"."+time.Now().Format("20060102-150405.000000000"))
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return err
	}
	return os.Rename(path, p)
}

func (d setupDownloads) fetch(runtime operation, stdout, stderr io.Writer) error {
	for _, file := range d.missing {
		path := filepath.Join(d.dir, file.rel)
		part := path + ".part"
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		if _, err := os.Lstat(path); err == nil {
			if file.matches(path) {
				continue
			}
			if err := d.quarantine(path, file.rel); err != nil {
				return err
			}
		} else if !os.IsNotExist(err) {
			return err
		}
		for attempt := 1; attempt <= 2; attempt++ {
			if st, err := os.Lstat(part); err == nil && !st.Mode().IsRegular() {
				return fmt.Errorf("fichier partiel irrégulier : %s", part)
			}
			if rc := runtime.stream(2*time.Hour, nil, nil, stdout, stderr, "curl", "-fL", "--retry", "3", "--retry-delay", "5", "-C", "-", "-sS", "-o", part, "--", file.url); rc != 0 {
				return fmt.Errorf("%s : téléchargement interrompu ; relancez setup pour reprendre", file.rel)
			}
			if file.matches(part) {
				if err := os.Rename(part, path); err != nil {
					return err
				}
				break
			}
			if err := d.quarantine(part, file.rel); err != nil {
				return err
			}
			if attempt == 2 {
				return fmt.Errorf("%s : taille ou empreinte fausse après un second téléchargement", file.rel)
			}
		}
	}
	return nil
}
