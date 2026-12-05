package projects

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/tools/etatformat"
)

// Config rassemble les paramètres et points d'accès nécessaires aux opérations projet de recette.
type Config struct {
	Root               string
	RecetteDir         string
	ProjectsFile       string
	Day0Script         string
	ClusterName        string
	KubeContext        string
	AdminUser          string
	AdminEmail         string
	AdminPass          string
	ControllerUser     string
	ForgejoHost        string
	TraefikLBIP        string // si défini, résout ForgejoHost via cette IP sans dépendre de /etc/hosts
	ForgejoBaseURL     string // si défini, remplace http://<ForgejoHost> (utile pour httptest.Server)
	ForgejoToken       string
	WoodpeckerHost     string
	WoodpeckerBaseURL  string // si défini, remplace http://<WoodpeckerHost>
	WoodpeckerToken    string
	SonarHost          string
	SonarBaseURL       string // si défini, remplace http://<SonarHost>
	SonarAdminPass     string
	ControllerBaseURL  string // si défini, interroge le contrôleur par HTTP direct plutôt que kubectl exec
	ControllerAPIToken string
	GitOpsRemoteURL    string // si défini, clone apps-gitops depuis cette URL (ex. dépôt git bare local)
	ProjectRemoteBase  string // si défini, pousse le dépôt seedé vers <ProjectRemoteBase>/<N>.git
	PlatformValuesRepo string
	RenovateInterval   int
	SonarWaitSeconds   int
	SonarWaitSet       bool
}

// Deps permet d'injecter des doublures pour les tests unitaires sans cluster.
type Deps struct {
	Config            Config
	HTTPClient        *http.Client
	IsTTY             func(io.Reader) bool
	Sleep             func(time.Duration)
	EnsureCluster     func(forMutation bool, config *Config) error // met à jour la configuration utilisée par l'opération
	HasContext        func() bool
	Stderr            io.Writer
	CredentialsLoader CredentialsLoader
	Now               func() time.Time
	OwnerCheck        func(mode string, stderr io.Writer) int
	StartPlatform     func() error
	LoadWoodpeckerTok func() (string, error)
	RunKubectl        func(args ...string) (string, error)
	RunKubectlStdin   func(stdin string, args ...string) (string, error)
	RunDay0           func(localContract bool, args ...string) error
	TrimNodes         func() error
	ApplyLocalContr   func(projectsFile string) error
	RenovateConfig    func(projectsFile string) (string, error)
	PauseRenovate     func(stdout io.Writer) (resume func() error, err error)
}

func noRedirect(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

func defaultRoot() string {
	for _, key := range []string{"MCA_ROOT", "MCA_PLATFORM_DIR"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return v
		}
	}
	if wd, err := os.Getwd(); err == nil {
		if r := findRootUpward(wd); r != "" {
			return r
		}
	}
	if _, file, _, ok := runtime.Caller(0); ok {
		if r := findRootUpward(filepath.Dir(file)); r != "" {
			return r
		}
	}
	return "."
}

func findRootUpward(start string) string {
	dir, err := filepath.Abs(start)
	if err != nil {
		return ""
	}
	for {
		if info, err := os.Stat(filepath.Join(dir, "config", "projects.yaml")); err == nil && !info.IsDir() {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envIntOr(key string, fallback int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

// RecetteDirectory returns the directory of the locally declared acceptance projects.
func RecetteDirectory(root, override string) string {
	if override != "" {
		return override
	}
	return filepath.Join(root, ".local", "projects")
}

// DefaultConfig construit une Config à partir des variables d'environnement et du dépôt courant.
func DefaultConfig() Config {
	root := defaultRoot()
	envMap := loadPlatformEnv(root)
	clusterName := cfgEnvOr(envMap, "CLUSTER_NAME", "mca-cluster")
	kubeCtx := envOr("KUBE_CONTEXT", envOr("CTX", cfgEnvOr(envMap, "KUBE_CONTEXT", clusterName+"-context")))
	recetteDir := RecetteDirectory(root, os.Getenv("RECETTE_DIR"))
	projectsFile := envOr("PROJECTS_CONFIG_FILE", filepath.Join(root, "config", "projects.yaml"))
	day0 := envOr("MCA_DAY0_SCRIPT", filepath.Join(root, ".local", "bin", "mca", "darwin-arm64", "mca-platform"))
	return Config{
		Root:               root,
		RecetteDir:         recetteDir,
		ProjectsFile:       projectsFile,
		Day0Script:         day0,
		ClusterName:        clusterName,
		KubeContext:        kubeCtx,
		AdminUser:          cfgEnvOr(envMap, "ADMIN_USER", "ci-admin"),
		AdminEmail:         cfgEnvOr(envMap, "ADMIN_EMAIL", "ci-admin@example.local"),
		AdminPass:          cfgEnvOr(envMap, "FORGEJO_ADMIN_PASSWORD", ""),
		ControllerUser:     cfgEnvOr(envMap, "CONTROLLER_USER", "mca-controller"),
		ForgejoHost:        cfgEnvOr(envMap, "FORGEJO_HOST", "forgejo.mca.local"),
		ForgejoBaseURL:     os.Getenv("MCA_FORGEJO_URL"),
		ForgejoToken:       os.Getenv("MCA_FORGEJO_TOKEN"),
		WoodpeckerHost:     cfgEnvOr(envMap, "WOODPECKER_HOST", "woodpecker.mca.local"),
		WoodpeckerBaseURL:  os.Getenv("MCA_WOODPECKER_URL"),
		WoodpeckerToken:    os.Getenv("WOODPECKER_TOKEN"),
		SonarHost:          cfgEnvOr(envMap, "SONARQUBE_HOST", "sonarqube.mca.local"),
		SonarBaseURL:       os.Getenv("MCA_SONARQUBE_URL"),
		SonarAdminPass:     cfgEnvOr(envMap, "SONAR_ADMIN_PASSWORD", ""),
		ControllerBaseURL:  os.Getenv("MCA_CONTROLLER_URL"),
		ControllerAPIToken: os.Getenv("MCA_API_TOKEN"),
		GitOpsRemoteURL:    os.Getenv("MCA_GITOPS_REMOTE_URL"),
		ProjectRemoteBase:  os.Getenv("MCA_PROJECT_REMOTE_BASE"),
		PlatformValuesRepo: cfgEnvOr(envMap, "PLATFORM_VALUES_REPO", "platform-values"),
		RenovateInterval:   cfgIntOr(envMap, "RENOVATE_INTERVAL_MINUTES", 15),
		SonarWaitSeconds:   cfgIntOr(envMap, "MCA_SONAR_WAIT_SECONDS", 300),
	}
}

func (d *Deps) normalize() *Deps {
	out := &Deps{}
	if d != nil {
		*out = *d
	}
	def := DefaultConfig()
	if out.Config.Root == "" {
		out.Config.Root = def.Root
	}
	if out.Config.RecetteDir == "" {
		out.Config.RecetteDir = filepath.Join(out.Config.Root, ".local", "projects")
	}
	if out.Config.ProjectsFile == "" {
		out.Config.ProjectsFile = filepath.Join(out.Config.Root, "config", "projects.yaml")
	}
	if out.Config.Day0Script == "" {
		out.Config.Day0Script = filepath.Join(out.Config.Root, ".local", "bin", "mca", "darwin-arm64", "mca-platform")
	}
	if out.Config.ClusterName == "" {
		out.Config.ClusterName = def.ClusterName
	}
	if out.Config.KubeContext == "" {
		out.Config.KubeContext = def.KubeContext
	}
	if out.Stderr == nil {
		out.Stderr = os.Stderr
	}
	if out.Config.AdminUser == "" {
		out.Config.AdminUser = def.AdminUser
	}
	if out.Config.AdminEmail == "" {
		out.Config.AdminEmail = def.AdminEmail
	}
	if out.Config.ControllerUser == "" {
		out.Config.ControllerUser = def.ControllerUser
	}
	if out.Config.ForgejoHost == "" {
		out.Config.ForgejoHost = def.ForgejoHost
	}
	if out.Config.WoodpeckerHost == "" {
		out.Config.WoodpeckerHost = def.WoodpeckerHost
	}
	if out.Config.SonarHost == "" {
		out.Config.SonarHost = def.SonarHost
	}
	if out.Config.PlatformValuesRepo == "" {
		out.Config.PlatformValuesRepo = def.PlatformValuesRepo
	}
	if out.Config.RenovateInterval == 0 {
		out.Config.RenovateInterval = def.RenovateInterval
	}
	if out.Config.SonarWaitSeconds == 0 && !out.Config.SonarWaitSet {
		out.Config.SonarWaitSeconds = def.SonarWaitSeconds
	}
	if out.HTTPClient == nil {
		out.HTTPClient = &http.Client{Timeout: 30 * time.Second, CheckRedirect: noRedirect}
	}
	if out.IsTTY == nil {
		out.IsTTY = IsTerminal
	}
	if out.Sleep == nil {
		out.Sleep = time.Sleep
	}
	if out.RunKubectl == nil {
		out.RunKubectl = func(args ...string) (string, error) {
			full := append([]string{"--context", out.Config.KubeContext}, args...)
			cmd := exec.Command("kubectl", full...)
			raw, err := cmd.CombinedOutput()
			return string(raw), err
		}
		if out.RunKubectlStdin == nil {
			out.RunKubectlStdin = func(stdin string, args ...string) (string, error) {
				full := append([]string{"--context", out.Config.KubeContext}, args...)
				cmd := exec.Command("kubectl", full...)
				cmd.Stdin = strings.NewReader(stdin)
				raw, err := cmd.CombinedOutput()
				return string(raw), err
			}
		}
	}
	if out.HasContext == nil {
		out.HasContext = func() bool {
			if out.Config.ForgejoBaseURL != "" {
				return true
			}
			_, err := out.RunKubectl("config", "get-contexts", out.Config.KubeContext)
			return err == nil
		}
	}
	if out.OwnerCheck == nil {
		out.OwnerCheck = func(mode string, stderr io.Writer) int {
			return out.defaultOwnerCheck(mode, stderr)
		}
	}
	if out.EnsureCluster == nil {
		out.EnsureCluster = func(forMutation bool, config *Config) error {
			if config.ForgejoBaseURL != "" {
				return nil
			}
			if !out.HasContext() {
				return fmt.Errorf("contexte %s introuvable : la plateforme n'est pas installée (docs/manuals/administrator/quick-start.md)", out.Config.KubeContext)
			}
			if forMutation {
				if err := out.startPlatformIfNeeded(); err != nil {
					return err
				}
			}
			if _, err := out.RunKubectl("--request-timeout=5s", "get", "--raw", "/readyz"); err != nil {
				return errors.New("plateforme arrêtée : mca-platform platform start (état : mca-platform platform status)")
			}
			mode := "read"
			if forMutation {
				mode = "mutate"
			}
			if rc := out.OwnerCheck(mode, out.Stderr); rc != 0 {
				return &ExitCodeError{Code: rc, Printed: true, Err: errors.New("propriété de la plateforme refusée")}
			}
			if config.ForgejoToken == "" {
				raw, err := out.RunKubectl("-n", "mca-system", "get", "secret", "mca-forgejo-token", "-o", "jsonpath={.data.token}")
				if err == nil && strings.TrimSpace(raw) != "" {
					if dec, err := base64.StdEncoding.DecodeString(strings.TrimSpace(raw)); err == nil {
						config.ForgejoToken = strings.TrimSpace(string(dec))
					}
				}
			}
			if config.ForgejoToken == "" {
				return errors.New("jeton du contrôleur introuvable (Secret mca-system/mca-forgejo-token) : relancez --finalize")
			}
			return nil
		}
	}
	if out.LoadWoodpeckerTok == nil {
		out.LoadWoodpeckerTok = func() (string, error) {
			tok := strings.TrimSpace(out.Config.WoodpeckerToken)
			if tok == "" {
				tokFile := strings.TrimSpace(os.Getenv("WOODPECKER_TOKEN_FILE"))
				if tokFile == "" && out.Config.Root != "" {
					tokFile = filepath.Join(out.Config.Root, ".local", "secrets", "woodpecker-token.txt")
				}
				if tokFile != "" {
					if raw, err := os.ReadFile(tokFile); err == nil {
						tok = strings.TrimSpace(string(raw))
					}
				}
			}
			if tok == "" {
				return "", errors.New("jeton Woodpecker absent ou refusé")
			}
			code, _, err := out.wpRequest(tok, http.MethodGet, "/user")
			if err != nil || code != http.StatusOK {
				return "", errors.New("jeton Woodpecker absent ou refusé")
			}
			return tok, nil
		}
	}
	if out.RunDay0 == nil {
		out.RunDay0 = func(localContract bool, args ...string) error {
			cmd := exec.Command(out.Config.Day0Script, args...)
			env := os.Environ()
			lc := "0"
			if localContract {
				lc = "1"
			}
			env = append(env, "MCA_CONTRAT_LOCAL="+lc)
			cmd.Env = env
			raw, err := cmd.CombinedOutput()
			if err != nil {
				return fmt.Errorf("%w (%s)", err, strings.TrimSpace(string(raw)))
			}
			return nil
		}
	}
	if out.PauseRenovate == nil {
		out.PauseRenovate = func(stdout io.Writer) (func() error, error) {
			return out.defaultPauseRenovate(stdout)
		}
	}
	return out
}

func (d *Deps) forgejoURL(apiPath string) string {
	base := strings.TrimRight(d.Config.ForgejoBaseURL, "/")
	if base == "" {
		base = "http://" + d.Config.ForgejoHost
	}
	return base + "/api/v1" + apiPath
}

func (d *Deps) fjRequest(method, apiPath string, body any) (int, []byte, error) {
	var r io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		r = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, d.forgejoURL(apiPath), r)
	if err != nil {
		return 0, nil, err
	}
	if d.Config.AdminUser != "" && d.Config.AdminPass != "" {
		req.SetBasicAuth(d.Config.AdminUser, d.Config.AdminPass)
	} else if d.Config.ForgejoToken != "" {
		req.Header.Set("Authorization", "token "+d.Config.ForgejoToken)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := d.HTTPClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	return resp.StatusCode, data, err
}

func (d *Deps) wpURL(apiPath string) string {
	base := strings.TrimRight(d.Config.WoodpeckerBaseURL, "/")
	if base == "" {
		base = "http://" + d.Config.WoodpeckerHost
	}
	return base + "/api" + apiPath
}

func (d *Deps) wpRequest(token, method, apiPath string) (int, []byte, error) {
	req, err := http.NewRequest(method, d.wpURL(apiPath), nil)
	if err != nil {
		return 0, nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := d.HTTPClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	return resp.StatusCode, data, err
}

func (d *Deps) sonarURL(apiPath string) string {
	base := strings.TrimRight(d.Config.SonarBaseURL, "/")
	if base == "" {
		base = "http://" + d.Config.SonarHost
	}
	return base + apiPath
}

func (d *Deps) sonarUp() bool {
	req, err := http.NewRequest("GET", d.sonarURL("/api/system/status"), nil)
	if err != nil {
		return false
	}
	resp, err := d.HTTPClient.Do(req)
	if err != nil {
		return false
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	raw, _ := io.ReadAll(resp.Body)
	return strings.Contains(string(raw), `"status":"UP"`)
}

func (d *Deps) sonarWait(stdout io.Writer) error {
	if d.sonarUp() {
		return nil
	}
	limit := d.Config.SonarWaitSeconds
	if limit <= 0 && !d.Config.SonarWaitSet {
		limit = 300
	}
	if stdout != nil {
		_, _ = fmt.Fprintf(stdout, "  SonarQube ne répond pas encore (il redémarre en 1 à 3 min après une panne simulée) : attente de %d s au plus\n", limit)
	}
	deadline := time.Now().Add(time.Duration(limit) * time.Second)
	for attempts := 0; ; attempts++ {
		if d.sonarUp() {
			return nil
		}
		if time.Now().After(deadline) || attempts >= limit {
			return fmt.Errorf("délai dépassé en attendant : SonarQube (http://%s/api/system/status : UP)", d.Config.SonarHost)
		}
		d.Sleep(time.Second)
	}
}

func (d *Deps) sonarProjectKeys(name string) ([]string, error) {
	u := d.sonarURL("/api/projects/search?q=" + url.QueryEscape(name) + "&ps=500")
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth("admin", d.Config.SonarAdminPass)
	resp, err := d.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("liste des projets impossible (HTTP 000)")
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("liste des projets illisible")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("liste des projets impossible (HTTP %d)", resp.StatusCode)
	}
	var payload struct {
		Components []struct {
			Key string `json:"key"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("liste des projets illisible")
	}
	keys := make([]string, 0, len(payload.Components))
	for _, c := range payload.Components {
		keys = append(keys, c.Key)
	}
	return SonarProjectKeysForProject(keys, name), nil
}

func (d *Deps) sonarDeleteKey(key string, stdout io.Writer) error {
	form := url.Values{}
	form.Set("project", key)
	req, err := http.NewRequest("POST", d.sonarURL("/api/projects/delete"), strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.SetBasicAuth("admin", d.Config.SonarAdminPass)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := d.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("SonarQube : suppression du projet SonarQube %s refusée (HTTP 000) : retrait interrompu ; relancez la même commande une fois la cause corrigée", key)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, resp.Body)
	switch resp.StatusCode {
	case http.StatusOK, http.StatusNoContent, http.StatusNotFound:
		if stdout != nil {
			_, _ = fmt.Fprintf(stdout, "  ok  projet SonarQube %s supprimé\n", key)
		}
		return nil
	default:
		return fmt.Errorf("SonarQube : suppression du projet SonarQube %s refusée (HTTP %d) : retrait interrompu ; relancez la même commande une fois la cause corrigée", key, resp.StatusCode)
	}
}

func (d *Deps) controllerState() ([]byte, error) {
	return d.controllerStateContext(context.Background())
}

func (d *Deps) controllerStateContext(ctx context.Context) ([]byte, error) {
	if d.Config.ControllerBaseURL != "" {
		req, err := http.NewRequestWithContext(ctx, "GET", strings.TrimRight(d.Config.ControllerBaseURL, "/")+"/api/state", nil)
		if err != nil {
			return nil, err
		}
		if d.Config.ControllerAPIToken != "" {
			req.Header.Set("Authorization", "Bearer "+d.Config.ControllerAPIToken)
		}
		resp, err := d.HTTPClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer func() { _ = resp.Body.Close() }()
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, fmt.Errorf("controller /api/state HTTP %d", resp.StatusCode)
		}
		return raw, nil
	}
	args := []string{"-n", "mca-system", "exec", "deploy/mca-controller", "-c", "controller", "--",
		"sh", "-c", `wget -q -O - --header "Authorization: Bearer $MCA_API_TOKEN" http://127.0.0.1:8000/api/state`}
	if deadline, ok := ctx.Deadline(); ok {
		args = append([]string{"--request-timeout=" + min(10*time.Second, max(time.Millisecond, time.Until(deadline))).String()}, args...)
	}
	out, err := d.RunKubectl(args...)
	if err != nil {
		return nil, err
	}
	return []byte(strings.TrimSpace(out)), nil
}

func (d *Deps) controllerForget(name string) ([]byte, error) {
	body := map[string]string{
		"project": name,
		"reason":  "retrait du projet de recette",
	}
	rawBody, _ := json.Marshal(body)
	if d.Config.ControllerBaseURL != "" {
		req, err := http.NewRequest("POST", strings.TrimRight(d.Config.ControllerBaseURL, "/")+"/api/admin/forget-project", bytes.NewReader(rawBody))
		if err != nil {
			return nil, err
		}
		if d.Config.ControllerAPIToken != "" {
			req.Header.Set("Authorization", "Bearer "+d.Config.ControllerAPIToken)
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := d.HTTPClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer func() { _ = resp.Body.Close() }()
		raw, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return nil, fmt.Errorf("controller forget HTTP %d", resp.StatusCode)
		}
		return raw, nil
	}
	quotedBody := "'" + strings.ReplaceAll(string(rawBody), "'", `'"'"'`) + "'"
	out, err := d.RunKubectl("-n", "mca-system", "exec", "deploy/mca-controller", "-c", "controller", "--",
		"sh", "-c", `wget -q -O - --header "Authorization: Bearer $MCA_API_TOKEN" --header 'Content-Type: application/json' --post-data `+quotedBody+` http://127.0.0.1:8000/api/admin/forget-project`)
	if err != nil {
		return nil, err
	}
	return []byte(strings.TrimSpace(out)), nil
}

func (d *Deps) controllerHealthz() error {
	if d.Config.ControllerBaseURL != "" {
		req, err := http.NewRequest("GET", strings.TrimRight(d.Config.ControllerBaseURL, "/")+"/healthz", nil)
		if err != nil {
			return err
		}
		resp, err := d.HTTPClient.Do(req)
		if err != nil {
			return err
		}
		defer func() { _ = resp.Body.Close() }()
		_, _ = io.Copy(io.Discard, resp.Body)
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return fmt.Errorf("healthz HTTP %d", resp.StatusCode)
		}
		return nil
	}
	_, err := d.RunKubectl("-n", "mca-system", "exec", "deploy/mca-controller", "-c", "controller", "--",
		"sh", "-c", "wget -q -O - http://127.0.0.1:8000/healthz")
	return err
}

func (d *Deps) validatedProjects() ([]string, error) {
	raw, err := d.RunKubectl("-n", "mca-system", "get", "configmap", "mca-validated-projects", "-o", "jsonpath={.data.projects}")
	if err != nil {
		return nil, err
	}
	text := strings.TrimSpace(raw)
	if text == "" {
		return nil, nil
	}
	var list []string
	if err := json.Unmarshal([]byte(text), &list); err != nil {
		return nil, err
	}
	return list, nil
}

func (d *Deps) saveValidatedProjects(list []string) error {
	encoded, _ := json.Marshal(list)
	return d.applyConfigMapJSON("mca-system", "mca-validated-projects", map[string]string{
		"projects": string(encoded),
	})
}

func (d *Deps) defaultPauseRenovate(stdout io.Writer) (func() error, error) {
	if _, err := d.RunKubectl("-n", "mca-system", "patch", "cronjob", "renovate", "-p", `{"spec":{"suspend":true}}`); err != nil {
		return nil, errors.New("impossible de suspendre le CronJob Renovate : rien n'a été supprimé")
	}
	if stdout != nil {
		_, _ = fmt.Fprintln(stdout, "  ok  Renovate suspendu le temps du travail (réactivé à la fin, même en cas d'erreur)")
	}
	d.stopActiveRenovateJobs(stdout)
	resumed := false
	resume := func() error {
		if resumed {
			return nil
		}
		resumed = true
		d.resumeRenovateWithOutput(stdout)
		return nil
	}
	return resume, nil
}

func containsString(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}

// ProjectTraces relève toutes les traces restantes d'un projet (recette ou réel).
// Toute composante illisible est signalée comme trace (jamais un faux « rien »).
func ProjectTraces(deps *Deps, name string) []string {
	d := deps.normalize()
	var traces []string

	if has, err := ContractHas(name, d.Config.ProjectsFile); err == nil && has {
		traces = append(traces, "contrat dans config/projects.yaml")
	}
	repo := d.Config.AdminUser + "/" + name
	if code, _, err := d.fjRequest("GET", "/repos/"+repo, nil); err == nil && code == http.StatusOK {
		traces = append(traces, "dépôt Forgejo")
	}
	if code, _, err := d.fjRequest("GET", fmt.Sprintf("/repos/%s/apps-gitops/contents/bases/%s", d.Config.AdminUser, name), nil); err == nil && code == http.StatusOK {
		traces = append(traces, "base GitOps")
	}
	if validated, err := d.validatedProjects(); err == nil && containsString(validated, name) {
		traces = append(traces, "projet validé")
	}
	if _, err := d.RunKubectl("get", "ns", name+"-prod"); err == nil {
		traces = append(traces, fmt.Sprintf("namespace %s-prod", name))
	}
	if tok, err := d.LoadWoodpeckerTok(); err == nil && tok != "" {
		code, _, reqErr := d.wpRequest(tok, "GET", "/repos/lookup/"+repo)
		if reqErr != nil {
			traces = append(traces, "Woodpecker non vérifiable (HTTP 000)")
		} else {
			switch code {
			case http.StatusOK:
				traces = append(traces, "enregistrement Woodpecker")
			case http.StatusNotFound:
			default:
				traces = append(traces, fmt.Sprintf("Woodpecker non vérifiable (HTTP %d)", code))
			}
		}
	} else {
		traces = append(traces, "Woodpecker non vérifiable (jeton absent ou refusé)")
	}
	if keys, err := d.sonarProjectKeys(name); err == nil {
		for _, key := range keys {
			traces = append(traces, "projet SonarQube "+key)
		}
	} else {
		traces = append(traces, "SonarQube non vérifiable (liste des projets impossible)")
	}
	if rawState, err := d.controllerState(); err == nil && len(bytes.TrimSpace(rawState)) > 0 {
		var parsed struct {
			Tasks map[string]struct {
				Repo    string `json:"repo"`
				Project string `json:"project"`
			} `json:"tasks"`
			DemoHold json.RawMessage `json:"demo_hold"`
		}
		if err := json.Unmarshal(rawState, &parsed); err != nil {
			traces = append(traces, "état du contrôleur illisible")
		} else {
			count := 0
			for _, t := range parsed.Tasks {
				if t.Repo == repo || t.Project == name {
					count++
				}
			}
			if count > 0 {
				traces = append(traces, fmt.Sprintf("%d tâche(s) du contrôleur", count))
			}
			if name == "demo-public" {
				rawHold := bytes.TrimSpace(parsed.DemoHold)
				if len(rawHold) > 0 && !bytes.Equal(rawHold, []byte("null")) {
					var holdMap map[string]json.RawMessage
					if err := json.Unmarshal(rawHold, &holdMap); err != nil || holdMap == nil {
						traces = append(traces, "retenue de démonstration non vérifiable")
					} else if _, hasHold := holdMap[name]; hasHold {
						traces = append(traces, fmt.Sprintf("retenue de démonstration de %s dans le contrôleur", name))
					}
				}
			}
		}
	} else {
		traces = append(traces, "état du contrôleur illisible")
	}
	if name == "demo-public" {
		if jobs, err := d.publicWorkersJobs(); err == nil {
			for _, job := range jobs {
				traces = append(traces, "Job de démonstration "+job)
			}
		} else {
			traces = append(traces, "Jobs de démonstration non vérifiables")
		}
	}
	return traces
}

// ListProjects affiche la liste des projets de recette disponibles et leur présence dans Forgejo.
func ListProjects(deps *Deps, stdout io.Writer) error {
	d := deps.normalize()
	_, _ = fmt.Fprintln(stdout, "==> Projets de recette (.local/projects/)")
	names, err := RecetteProjects(d.Config.RecetteDir)
	if err != nil {
		return err
	}
	hasCtx := d.HasContext()
	for _, n := range names {
		present := false
		if hasCtx {
			if code, _, err := d.fjRequest("GET", "/repos/"+d.Config.AdminUser+"/"+n, nil); err == nil && code == http.StatusOK {
				present = true
			}
		}
		if present {
			_, _ = fmt.Fprintf(stdout, "  %s : en place (dépôt Forgejo présent)\n", n)
		} else {
			_, _ = fmt.Fprintf(stdout, "  %s : disponible\n", n)
		}
	}
	return nil
}

func runGit(dir, operation string, args ...string) error {
	return runConfiguredGit(dir, nil, operation, args...)
}

func runConfiguredGit(dir string, config []string, operation string, args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	argv := make([]string, 0, len(config)+1+len(args))
	argv = append(argv, config...)
	argv = append(argv, operation)
	argv = append(argv, args...)
	cmd := exec.CommandContext(ctx, "git", argv...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")
	if _, err := cmd.Output(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return fmt.Errorf("git %s : délai d'exécution dépassé", operation)
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr != nil && exitErr.ProcessState != nil {
			// Git peut répéter des identifiants. On restitue uniquement des diagnostics connus.
			stderr := string(exitErr.Stderr)
			var reason string
			switch {
			case strings.Contains(stderr, "Could not resolve host"):
				reason = "résolution DNS impossible"
			case strings.Contains(stderr, "Failed to connect"):
				reason = "connexion au dépôt impossible"
			case strings.Contains(stderr, "Authentication failed"), strings.Contains(stderr, "could not read Username"),
				strings.Contains(stderr, "The requested URL returned error: 401"):
				reason = "authentification Git refusée"
			case strings.Contains(stderr, "The requested URL returned error: 403"):
				reason = "accès Git interdit (HTTP 403)"
			case strings.Contains(stderr, "The requested URL returned error: 404"):
				reason = "dépôt Git introuvable (HTTP 404)"
			}
			if reason != "" {
				return fmt.Errorf("git %s : code de sortie %d (%s)", operation, exitErr.ExitCode(), reason)
			}
			return fmt.Errorf("git %s : code de sortie %d", operation, exitErr.ExitCode())
		}
		return fmt.Errorf("git %s : échec de la commande", operation)
	}
	return nil
}

func (d *Deps) gitOpsRemote() string {
	if d.Config.GitOpsRemoteURL != "" {
		return d.Config.GitOpsRemoteURL
	}
	host := d.Config.ForgejoHost
	if ip := strings.TrimSpace(d.Config.TraefikLBIP); ip != "" {
		host = ip
	}
	return fmt.Sprintf("http://%s/%s/apps-gitops.git", host, d.Config.AdminUser)
}

func (d *Deps) projectRemote(name string) string {
	if d.Config.ProjectRemoteBase != "" {
		return strings.TrimRight(d.Config.ProjectRemoteBase, "/") + "/" + name + ".git"
	}
	host := d.Config.ForgejoHost
	if ip := strings.TrimSpace(d.Config.TraefikLBIP); ip != "" {
		host = ip
	}
	return fmt.Sprintf("http://%s/%s/%s.git", host, d.Config.AdminUser, name)
}

func (d *Deps) gitRemoteOptions(override, user, password string) []string {
	if override != "" {
		return nil
	}
	var options []string
	ip := strings.TrimSpace(d.Config.TraefikLBIP)
	host := strings.TrimSpace(d.Config.ForgejoHost)
	if ip != "" && host != "" {
		options = append(options, "-c", "http.extraHeader=Host: "+host)
	}
	if password != "" {
		basic := base64.StdEncoding.EncodeToString([]byte(user + ":" + password))
		options = append(options, "-c", "http.extraHeader=Authorization: Basic "+basic)
	}
	return options
}

func (d *Deps) gitOpsClone(dest string) error {
	options := d.gitRemoteOptions(d.Config.GitOpsRemoteURL, d.Config.ControllerUser, d.Config.ForgejoToken)
	if err := runConfiguredGit("", options, "clone", "-q", d.gitOpsRemote(), dest); err != nil {
		return err
	}
	if err := runGit(dest, "config", "user.name", d.Config.ControllerUser); err != nil {
		return err
	}
	return runGit(dest, "config", "user.email", "mca-controller@example.local")
}

func (d *Deps) gitOpsPush(dir, msg string, stdout io.Writer) error {
	if err := runGit(dir, "add", "-A"); err != nil {
		return err
	}
	cmd := exec.Command("git", "diff", "--cached", "--quiet")
	cmd.Dir = dir
	if err := cmd.Run(); err == nil {
		if stdout != nil {
			_, _ = fmt.Fprintln(stdout, "  ok  apps-gitops : rien à changer")
		}
		return nil
	}
	if err := runGit(dir, "commit", "-q", "-m", msg); err != nil {
		return err
	}
	options := d.gitRemoteOptions(d.Config.GitOpsRemoteURL, d.Config.ControllerUser, d.Config.ForgejoToken)
	if err := runConfiguredGit(dir, options, "push", "-q", "origin", "main"); err != nil {
		return err
	}
	if stdout != nil {
		_, _ = fmt.Fprintf(stdout, "  ok  apps-gitops : %s\n", msg)
	}
	return nil
}

func copyProjectSeed(src, dst string) error {
	ignore := map[string]bool{
		"contract.yaml": true,
		"node_modules":  true,
		".git":          true,
	}
	return filepath.WalkDir(src, func(p string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		if rel == "." {
			return os.MkdirAll(dst, 0o755)
		}
		if ignore[entry.Name()] {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		target := filepath.Join(dst, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		return os.WriteFile(target, raw, info.Mode().Perm())
	})
}

func (d *Deps) isUIGitOpsProject(name string) bool {
	return name == "demo-ui" && d.Config.ClusterName == "clone-mca62"
}

// AddProject ajoute un projet de recette (idempotent : dépôt Forgejo, seed git, base GitOps, bloc de contrat, --add-project).
func AddProject(deps *Deps, name string, stdout, stderr io.Writer) error {
	d := deps.normalize()
	if !RecetteKnown(d.Config.RecetteDir, name) {
		avail, _ := RecetteProjects(d.Config.RecetteDir)
		return fmt.Errorf("projet de recette inconnu : %s (disponibles : %s)", name, strings.Join(avail, " "))
	}
	if err := d.EnsureCluster(true, &d.Config); err != nil {
		return err
	}
	localContract := !d.isUIGitOpsProject(name)
	repo := d.Config.AdminUser + "/" + name
	_, _ = fmt.Fprintf(stdout, "==> Projet de recette %s : dépôt Forgejo et code\n", name)

	code, body, err := d.fjRequest("GET", "/repos/"+repo, nil)
	if err != nil {
		return err
	}
	hasContract, _ := ContractHas(name, d.Config.ProjectsFile)
	validated, _ := d.validatedProjects()
	if code == http.StatusOK && (!localContract || hasContract) && containsString(validated, name) {
		_, _ = fmt.Fprintf(stdout, "  ok  %s est déjà en place (dépôt, contrat, validation de référence) : rien à faire\n", name)
		return nil
	}
	if code != http.StatusOK {
		type createRepoPayload struct {
			Name          string `json:"name"`
			Description   string `json:"description"`
			Private       bool   `json:"private"`
			DefaultBranch string `json:"default_branch"`
		}
		createCode, _, err := d.fjRequest("POST", "/user/repos", createRepoPayload{
			Name:          name,
			Description:   fmt.Sprintf("Projet de recette MCA (%s) : voir docs/testing/acceptance/user-acceptance-plan.md", name),
			Private:       false,
			DefaultBranch: "main",
		})
		if err != nil || (createCode != http.StatusCreated && createCode != http.StatusConflict) {
			return fmt.Errorf("création du dépôt Forgejo %s impossible (HTTP %d)", repo, createCode)
		}
		code, body, err = d.fjRequest("GET", "/repos/"+repo, nil)
		if err != nil || code != http.StatusOK {
			return fmt.Errorf("dépôt Forgejo %s illisible après création (HTTP %d)", repo, code)
		}
	}
	var repoMeta struct {
		Empty bool `json:"empty"`
	}
	_ = json.Unmarshal(body, &repoMeta)
	tmpRoot, err := os.MkdirTemp("", "mca-project-add-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmpRoot) }()

	if repoMeta.Empty {
		seedDir := filepath.Join(tmpRoot, "seed-"+name)
		if err := copyProjectSeed(filepath.Join(d.Config.RecetteDir, name), seedDir); err != nil {
			return err
		}
		if err := runGit(seedDir, "init", "-q", "-b", "main"); err != nil {
			return err
		}
		if err := runGit(seedDir, "config", "user.name", d.Config.AdminUser); err != nil {
			return err
		}
		if err := runGit(seedDir, "config", "user.email", d.Config.AdminEmail); err != nil {
			return err
		}
		if err := runGit(seedDir, "add", "-A"); err != nil {
			return err
		}
		if err := runGit(seedDir, "commit", "-q", "-m", fmt.Sprintf("feat: baseline du projet de recette %s (voir README.md)", name)); err != nil {
			return err
		}
		options := d.gitRemoteOptions(d.Config.ProjectRemoteBase, d.Config.AdminUser, d.Config.AdminPass)
		if err := runConfiguredGit(seedDir, options, "push", "-q", "-u", d.projectRemote(name), "main"); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(stdout, "  ok  %s : code poussé sur main (avant la pose des protections)\n", name)
	} else {
		_, _ = fmt.Fprintf(stdout, "  ok  %s : le dépôt contient déjà du code (conservé)\n", name)
	}

	_, _ = fmt.Fprintf(stdout, "==> Projet de recette %s : base GitOps (apps-gitops)\n", name)
	gitopsDir := filepath.Join(tmpRoot, "gitops-"+name)
	if err := d.gitOpsClone(gitopsDir); err != nil {
		return err
	}
	_, errBase := os.Stat(filepath.Join(gitopsDir, "bases", name))
	_, errProd := os.Stat(filepath.Join(gitopsDir, "production", name))
	if errBase == nil && errProd == nil {
		_, _ = fmt.Fprintf(stdout, "  ok  bases/%s et production/%s déjà présents\n", name, name)
	} else {
		if err := RenderGitOpsBase(d.Config.Root, name, gitopsDir); err != nil {
			return err
		}
		if err := d.gitOpsPush(gitopsDir, fmt.Sprintf("recette(%s): base Kustomize et production (0 réplica tant qu'aucune promotion)", name), stdout); err != nil {
			return err
		}
	}

	if localContract {
		_, _ = fmt.Fprintf(stdout, "==> Projet de recette %s : contrat dans %s\n", name, d.Config.ProjectsFile)
		if err := ContractInsert(d.Config.RecetteDir, name, d.Config.ProjectsFile); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(stdout, "  ok  contrat de %s présent (entre marqueurs # --- recette:%s ---)\n", name, name)
	}

	_, _ = fmt.Fprintf(stdout, "==> Projet de recette %s : enregistrement dans la chaîne (--add-project, jusqu'à 15 min)\n", name)
	if err := d.RunDay0(localContract, "--add-project", name); err != nil {
		return fmt.Errorf("--add-project %s en échec (voir ci-dessus) ; relancez la même commande une fois la cause corrigée", name)
	}
	validated, _ = d.validatedProjects()
	if !containsString(validated, name) {
		return fmt.Errorf("validation de référence de %s non enregistrée : surveillance Renovate non activée", name)
	}
	_, _ = fmt.Fprintf(stdout, "  ok  projet %s activé ; production à 0 réplica tant qu'aucune PR n'est validée\n", name)
	return nil
}

// RemoveProject retire un projet de recette après validation du nom et confirmation (avant tout appel cluster).
func RemoveProject(deps *Deps, name string, stdin io.Reader, stdout, stderr io.Writer) error {
	d := deps.normalize()
	if !RecetteKnown(d.Config.RecetteDir, name) {
		avail, _ := RecetteProjects(d.Config.RecetteDir)
		return fmt.Errorf("projet de recette inconnu : %s (disponibles : %s)", name, strings.Join(avail, " "))
	}
	if name == "demo-app" {
		return errors.New("demo-app n'est pas un projet de recette")
	}
	repo := d.Config.AdminUser + "/" + name
	reasons := []string{
		fmt.Sprintf("le dépôt Forgejo %s avec ses PR et ses issues, ses pipelines Woodpecker et ses analyses SonarQube", repo),
		fmt.Sprintf("sa base GitOps, sa production de démonstration (%s-prod) et son contrat dans config/projects.yaml", name),
	}
	if err := ConfirmRecette(name, reasons, stdin, stderr, d.IsTTY); err != nil {
		return err
	}
	return RemoveProjectBody(d, name, stdout, stderr)
}

// RemoveDeclaredProject correspond à la commande interne `project remove-declared NOM` appelée par Day-0.
func RemoveDeclaredProject(deps *Deps, name string, stdout, stderr io.Writer) error {
	d := deps.normalize()
	if os.Getenv("CONFIRM_MCA") != "1" {
		return errors.New("commande interne de mca-platform day0 --remove-project NOM, qui confirme avant de l'appeler : rien n'a été fait")
	}
	if name == "demo-app" {
		return errors.New("demo-app n'est pas un projet à retirer")
	}
	return RemoveProjectBody(d, name, stdout, stderr)
}

func (d *Deps) removeWoodpeckerRegistration(repo string, stdout io.Writer) error {
	tok, err := d.LoadWoodpeckerTok()
	if err != nil || tok == "" {
		return fmt.Errorf("jeton Woodpecker absent ou refusé : l'enregistrement de %s n'est pas retiré et rien n'est supprimé (mca-platform day0 --finalize, puis relancez)", repo)
	}
	code, body, err := d.wpRequest(tok, "GET", "/repos/lookup/"+repo)
	if err != nil {
		return fmt.Errorf("woodpecker ne répond pas pour %s (HTTP 000) : rien n'est supprimé", repo)
	}
	switch code {
	case http.StatusOK:
		var meta struct {
			ID int `json:"id"`
		}
		if err := json.Unmarshal(body, &meta); err != nil || meta.ID == 0 {
			return fmt.Errorf("enregistrement Woodpecker de %s illisible : rien n'est supprimé", repo)
		}
		delCode, _, err := d.wpRequest(tok, "DELETE", fmt.Sprintf("/repos/%d?remove=true", meta.ID))
		if err != nil || (delCode != http.StatusOK && delCode != http.StatusNotFound) {
			return fmt.Errorf("retrait de l'enregistrement Woodpecker %d de %s -> HTTP %d : rien d'autre n'est supprimé", meta.ID, repo, delCode)
		}
		checkCode, _, err := d.wpRequest(tok, "GET", "/repos/lookup/"+repo)
		if err != nil || checkCode != http.StatusNotFound {
			return fmt.Errorf("enregistrement Woodpecker de %s encore lisible (HTTP %d) après son retrait : rien d'autre n'est supprimé", repo, checkCode)
		}
		_, _ = fmt.Fprintf(stdout, "  ok  enregistrement Woodpecker %d de %s supprimé (pipelines compris, confirmé par un 404)\n", meta.ID, repo)
		return nil
	case http.StatusNotFound:
		_, _ = fmt.Fprintf(stdout, "  ok  aucun enregistrement Woodpecker pour %s\n", repo)
		return nil
	default:
		return fmt.Errorf("woodpecker ne répond pas pour %s (HTTP %d) : rien n'est supprimé", repo, code)
	}
}

// RemoveProjectBody retire intégralement un projet dans l'ordre strict MCA-340 / MCA-361 / MCA-188
// puis vérifie qu'il ne reste aucune trace (verdict GO / NO-GO).
func RemoveProjectBody(deps *Deps, name string, stdout, stderr io.Writer) (result error) {
	d := deps.normalize()
	if err := d.EnsureCluster(true, &d.Config); err != nil {
		return err
	}
	if d.isUIGitOpsProject(name) {
		liveYAML, err := d.readLiveProjectsYAML()
		if err != nil {
			return errors.New("retirez auparavant le contrat publié : mca-platform projects ui-governance disable SHA_DE_L_ACTIVATION")
		}
		hasDemoUI, err := yamlHasProject(liveYAML, "demo-ui")
		if err != nil || hasDemoUI {
			return errors.New("retirez auparavant le contrat publié : mca-platform projects ui-governance disable SHA_DE_L_ACTIVATION")
		}
	}

	repo := d.Config.AdminUser + "/" + name
	_, _ = fmt.Fprintf(stdout, "==> Retrait du projet %s\n", name)

	tmpRoot, err := os.MkdirTemp("", "mca-project-rm-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmpRoot) }()

	isPublic := name == "demo-public"
	var resumeRenovate func() error
	if isPublic {
		liveYAML, err := d.readLiveProjectsYAML()
		if err != nil {
			return errors.New(publicContractError)
		}
		if err := validateProjectsArrayYAML(liveYAML); err != nil {
			return err
		}
		publicContract := filepath.Join(tmpRoot, "projects-demo-public.yaml")
		if err := os.WriteFile(publicContract, liveYAML, 0o600); err != nil {
			return err
		}
		d.Config.ProjectsFile = publicContract
		if _, err := d.RunKubectl("-n", "mca-system", "delete", "job", "renovate-demo-public", "--ignore-not-found", "--cascade=foreground", "--timeout=120s"); err != nil {
			return err
		}
		if _, err := d.RunKubectl("-n", "mca-system", "delete", "configmap", "renovate-demo-public", "--ignore-not-found"); err != nil {
			return err
		}
	} else {
		resumeRenovate, err = d.PauseRenovate(stdout)
		if err != nil {
			return err
		}
		defer func() {
			if resumeRenovate != nil {
				_ = resumeRenovate()
			}
		}()
	}

	// 1. Woodpecker D'ABORD (MCA-361) : aucun retrait Forgejo sans confirmation 404.
	if err := d.removeWoodpeckerRegistration(repo, stdout); err != nil {
		return err
	}

	changed := false
	// 2. Dépôt Forgejo
	fjCode, _, err := d.fjRequest("GET", "/repos/"+repo, nil)
	if err != nil {
		return fmt.Errorf("accès Forgejo injoignable pour %s : %w", repo, err)
	}
	if fjCode == http.StatusOK {
		delCode, _, err := d.fjRequest("DELETE", "/repos/"+repo, nil)
		if err != nil || delCode != http.StatusNoContent {
			return fmt.Errorf("suppression du dépôt Forgejo %s refusée (HTTP %d)", repo, delCode)
		}
		_, _ = fmt.Fprintf(stdout, "  ok  dépôt Forgejo %s supprimé (PR et issues comprises)\n", repo)
		changed = true
	} else {
		_, _ = fmt.Fprintf(stdout, "  ok  dépôt Forgejo %s déjà absent\n", repo)
	}

	// 3. Base GitOps (bases/N, production/N, previews)
	gitopsDir := filepath.Join(tmpRoot, "gitops-rm-"+name)
	if err := d.gitOpsClone(gitopsDir); err != nil {
		return err
	}
	_ = os.RemoveAll(filepath.Join(gitopsDir, "bases", name))
	_ = os.RemoveAll(filepath.Join(gitopsDir, "production", name))
	if entries, err := os.ReadDir(filepath.Join(gitopsDir, "previews")); err == nil {
		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}
			if isPublic {
				if isPublicPreviewDir(entry.Name()) {
					_ = os.RemoveAll(filepath.Join(gitopsDir, "previews", entry.Name()))
				}
			} else if strings.Contains(entry.Name(), name) {
				_ = os.RemoveAll(filepath.Join(gitopsDir, "previews", entry.Name()))
			}
		}
	}
	if err := d.gitOpsPush(gitopsDir, fmt.Sprintf("recette(%s): retrait de la base, de la production et des préproductions", name), stdout); err != nil {
		return err
	}

	// 4. Projets validés
	if validated, err := d.validatedProjects(); err == nil && containsString(validated, name) {
		filtered := make([]string, 0, len(validated))
		for _, v := range validated {
			if v != name {
				filtered = append(filtered, v)
			}
		}
		if err := d.saveValidatedProjects(filtered); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(stdout, "  ok  %s retiré des projets validés\n", name)
		changed = true
	}

	// 5. SonarQube : attente UP, puis suppression stricte NOM et NOM-prN
	if err := d.sonarWait(stdout); err != nil {
		return err
	}
	sonarKeys, err := d.sonarProjectKeys(name)
	if err != nil {
		return fmt.Errorf("SonarQube : %s : les projets %s* ne sont pas supprimés ; relancez la même commande une fois SonarQube rétabli (http://%s, compte admin)", err.Error(), name, d.Config.SonarHost)
	}
	for _, key := range sonarKeys {
		if err := d.sonarDeleteKey(key, stdout); err != nil {
			return err
		}
	}

	// 6. Contrôleur : oubli complet du projet
	forgetConfirmed := false
	if rawForget, err := d.controllerForget(name); err == nil {
		var resp struct {
			Forgotten *struct {
				Tasks int `json:"tasks"`
				Files int `json:"files"`
			} `json:"forgotten"`
		}
		if json.Unmarshal(rawForget, &resp) == nil && resp.Forgotten != nil {
			forgetConfirmed = true
			_, _ = fmt.Fprintf(stdout, "  ok  contrôleur : projet %s oublié (%d tâche(s), %d copie(s) du code effacée(s), arrêt et dettes effacés)\n",
				name, resp.Forgotten.Tasks, resp.Forgotten.Files)
		} else {
			_, _ = fmt.Fprintf(stdout, "  !   contrôleur : impossible de faire oublier %s ; la vérification finale le dira\n", name)
		}
	} else {
		_, _ = fmt.Fprintf(stdout, "  !   contrôleur : impossible de faire oublier %s ; la vérification finale le dira\n", name)
	}

	// 7. Retrait immédiat et vérifié de la déclaration dans le fichier de contrat (H200)
	if !d.isUIGitOpsProject(name) {
		removed, _, err := ContractWithdrawDeclaration(name, d.Config.ProjectsFile, stdout)
		if err != nil {
			return err
		}
		if removed {
			_, _ = fmt.Fprintf(stdout, "  ok  déclaration de %s retirée de %s\n", name, d.Config.ProjectsFile)
			changed = true
		}
	}

	if isPublic && !changed {
		hasDebt, err := d.controllerSecurityDebtHas(name)
		if err != nil {
			return err
		}
		if hasDebt {
			changed = true
		}
	}

	// 8. Rechargement uniquement en cas de changement (H201, H203, H204)
	if changed {
		renovateSource := d.Config.ProjectsFile
		if d.isUIGitOpsProject(name) {
			liveYAML, err := d.readLiveProjectsYAML()
			if err != nil {
				return err
			}
			uiLivePath := filepath.Join(tmpRoot, "ui-contract.yaml")
			if err := os.WriteFile(uiLivePath, liveYAML, 0o600); err != nil {
				return err
			}
			renovateSource = uiLivePath
		}
		if !isPublic && d.RenovateConfig != nil {
			cfg, err := d.RenovateConfig(renovateSource)
			if err != nil {
				return fmt.Errorf("configuration Renovate non rendue : %w", err)
			}
			if err := d.applyConfigMapJSON("mca-system", "renovate-config", map[string]string{
				"config.json": cfg,
			}); err != nil {
				return fmt.Errorf("configuration Renovate non rechargée : %w", err)
			}
		}
		if !d.isUIGitOpsProject(name) {
			if name == "demo-mcs-ui" {
				if hasUI, err := contractFileHasAnyUI(d.Config.ProjectsFile); err == nil && !hasUI {
					if _, err := d.RunKubectl("-n", "mca-system", "set", "env", "deployment/mca-controller", "MCA_IMAGE_UI_RUNNER-"); err != nil {
						return err
					}
				}
			}
			if d.ApplyLocalContr != nil {
				if err := d.ApplyLocalContr(d.Config.ProjectsFile); err != nil {
					return err
				}
			}
		}
		if _, err := d.RunKubectl("-n", "mca-system", "rollout", "restart", "deployment/mca-controller"); err != nil {
			return err
		}
		if _, err := d.RunKubectl("-n", "mca-system", "rollout", "status", "deployment/mca-controller", "--timeout=300s"); err != nil {
			return errors.New("le contrôleur ne redevient pas prêt")
		}
		if err := d.waitControllerHealthz(); err != nil {
			return err
		}
		if isPublic {
			_, _ = fmt.Fprintln(stdout, "  ok  contrat des projets rechargé, contrôleur redémarré")
		} else {
			_, _ = fmt.Fprintln(stdout, "  ok  contrat des projets et configuration Renovate rechargés, contrôleur redémarré")
		}
	}

	if isPublic {
		if err := d.publicWorkersRemove(d.Config.ProjectsFile, stdout); err != nil {
			return err
		}
	}

	// 9. Attente de la disparition du namespace <nom>-prod (300 s, avertissement sans forcer Argo CD)
	d.waitNamespaceDisappear(name+"-prod", stdout)

	// 10. Reprise Renovate ou restauration du runner UI public
	if isPublic {
		if err := d.publicUIRunnerRestore(d.Config.ProjectsFile); err != nil {
			return err
		}
	} else if resumeRenovate != nil {
		_ = resumeRenovate()
		resumeRenovate = nil
	}

	// 11. Trim des nœuds sauf différé ou projet public (avertissement non bloquant)
	if !isPublic && os.Getenv("RECETTE_TRIM_DIFFERE") != "1" && d.TrimNodes != nil {
		if err := d.TrimNodes(); err != nil {
			_, _ = fmt.Fprintln(stdout, "  !   espace des VM non rendu au Mac (voir ci-dessus) ; à relancer : mca-platform day0 --trim-nodes")
		}
	}

	// 12. Vérification finale : il ne reste rien du projet (GO / NO-GO)
	traces := ProjectTraces(d, name)
	if isPublic && !forgetConfirmed {
		traces = append(traces, "oubli du projet par le contrôleur non confirmé")
	}
	if len(traces) > 0 {
		for _, t := range traces {
			_, _ = fmt.Fprintf(stderr, "  ✗ il reste : %s\n", t)
		}
		return fmt.Errorf("NO-GO : il reste des traces du projet %s (ci-dessus) ; relancez la même commande une fois la cause corrigée", name)
	}
	_, _ = fmt.Fprintf(stdout, "  ok  GO : il ne reste rien du projet %s (contrat, dépôt Forgejo, enregistrement Woodpecker, base GitOps, projets SonarQube, tâches du contrôleur, namespace). Contrôle conseillé : mca-platform day0 --verify\n", name)
	return nil
}

// ObserveStatus collecte l'état d'un projet (PRs, commentaires, Woodpecker, contrôleur, production, préproductions)
// et le met en forme via etatformat (texte lisible ou JSON).
func ObserveStatus(deps *Deps, name string, asJSON bool, stdout io.Writer) error {
	return deps.normalize().observeStatus(name, asJSON, stdout)
}

func (d *Deps) observeStatus(name string, asJSON bool, stdout io.Writer) error {
	if name == "" {
		name = "demo-app"
	}
	if err := d.EnsureCluster(false, &d.Config); err != nil {
		return err
	}
	if transport := d.statusGatewayTransport(); transport != nil {
		client := *d.HTTPClient
		client.Transport = transport
		d.HTTPClient = &client
		defer transport.CloseIdleConnections()
	}
	repo := d.Config.AdminUser + "/" + name
	when := time.Now().Format("02/01/2006 15:04:05")
	if !asJSON {
		_, _ = fmt.Fprintf(stdout, "==> État MCA : projet %s (%s)\n", name, when)
	}

	var warnings []*etatformat.Scalar
	var prs []etatformat.RawPR
	if code, raw, err := d.fjRequest("GET", fmt.Sprintf("/repos/%s/pulls?state=all&limit=30&sort=recentupdate", repo), nil); err == nil && code == http.StatusOK {
		_ = json.Unmarshal(raw, &prs)
	}

	// Commentaires des PR ouvertes ou fermées depuis < 30 min
	var comments []etatformat.RawComment
	for _, prNum := range etatformat.PRsToComment(prs, time.Now().Unix()) {
		code, raw, err := d.fjRequest("GET", fmt.Sprintf("/repos/%s/issues/%s/comments", repo, prNum.PyString()), nil)
		if err != nil || code != http.StatusOK {
			continue
		}
		var list []struct {
			Body      string `json:"body"`
			CreatedAt string `json:"created_at"`
		}
		if json.Unmarshal(raw, &list) != nil {
			continue
		}
		for _, c := range list {
			firstLine := strings.SplitN(c.Body, "\n", 2)[0]
			comments = append(comments, etatformat.RawComment{
				PR:        prNum,
				Body:      etatformat.NewScalarString(firstLine),
				CreatedAt: etatformat.NewScalarString(c.CreatedAt),
			})
		}
	}

	// Woodpecker (facultatif : ne fait jamais échouer l'observation)
	var wpData *etatformat.RawWoodpecker
	if tok, err := d.LoadWoodpeckerTok(); err != nil || tok == "" {
		warnings = append(warnings, etatformat.NewScalarString("jeton Woodpecker absent ou refusé : pipelines non relevés (mca-platform day0 --finalize)"))
	} else {
		code, body, err := d.wpRequest(tok, "GET", "/repos/lookup/"+repo)
		rid := 0
		if err == nil && code == http.StatusOK {
			var meta struct {
				ID     int  `json:"id"`
				Active bool `json:"active"`
			}
			if json.Unmarshal(body, &meta) == nil && meta.Active {
				rid = meta.ID
			}
		} else if code != http.StatusNotFound {
			warnings = append(warnings, etatformat.NewScalarString(fmt.Sprintf("Woodpecker : recherche du dépôt %s → HTTP %d", repo, code)))
		}
		if rid == 0 {
			emptyPipes := []etatformat.RawPipeline{}
			wpData = &etatformat.RawWoodpecker{
				Depot:     nil,
				Pipelines: &emptyPipes,
				Details:   map[string]*etatformat.RawPipelineDetail{},
			}
		} else {
			pipes := []etatformat.RawPipeline{}
			pCode, pBody, pErr := d.wpRequest(tok, "GET", fmt.Sprintf("/repos/%d/pipelines?perPage=20", rid))
			if pErr == nil && pCode == http.StatusOK {
				var rawPipes []etatformat.RawPipeline
				if json.Unmarshal(pBody, &rawPipes) == nil {
					if len(rawPipes) > 20 {
						rawPipes = rawPipes[:20]
					}
					pipes = rawPipes
				}
			} else {
				warnings = append(warnings, etatformat.NewScalarString(fmt.Sprintf("Woodpecker : liste des pipelines → HTTP %d", pCode)))
			}
			details := map[string]*etatformat.RawPipelineDetail{}
			failedCount := 0
			for _, p := range pipes {
				if p.Status == nil {
					continue
				}
				st := p.Status.PyString()
				if st != "failure" && st != "error" && st != "killed" {
					continue
				}
				if failedCount >= 3 {
					break
				}
				failedCount++
				numStr := p.Number.PyString()
				dCode, dBody, dErr := d.wpRequest(tok, "GET", fmt.Sprintf("/repos/%d/pipelines/%s", rid, numStr))
				if dErr != nil || dCode != http.StatusOK {
					continue
				}
				var det etatformat.RawPipelineDetail
				if json.Unmarshal(dBody, &det) == nil {
					detCopy := det
					details[numStr] = &detCopy
				}
			}
			wpData = &etatformat.RawWoodpecker{
				Depot:     etatformat.NewScalarInt(int64(rid)),
				Pipelines: &pipes,
				Details:   details,
			}
		}
	}

	var issues []etatformat.RawIssue
	if code, raw, err := d.fjRequest("GET", fmt.Sprintf("/repos/%s/issues?state=all&type=issues&limit=50", repo), nil); err == nil && code == http.StatusOK {
		_ = json.Unmarshal(raw, &issues)
	}

	stateRaw, err := d.controllerState()
	if err != nil {
		return fmt.Errorf("état du contrôleur illisible : %w", err)
	}
	var stateObj etatformat.RawState
	if err := json.Unmarshal(stateRaw, &stateObj); err != nil {
		return fmt.Errorf("état du contrôleur illisible : %w", err)
	}

	prodObj := &etatformat.RawProduction{}
	if img, err := d.RunKubectl("-n", name+"-prod", "get", "deploy", name, "-o", "jsonpath={.spec.template.spec.containers[0].image}"); err == nil {
		img = strings.TrimSpace(img)
		if img != "" {
			rrStr, _ := d.RunKubectl("-n", name+"-prod", "get", "deploy", name, "-o", "jsonpath={.status.readyReplicas}")
			rr, _ := strconv.Atoi(strings.TrimSpace(rrStr))
			imgCopy := img
			prodObj.Image = &imgCopy
			prodObj.Ready = etatformat.NewScalarInt(int64(rr))
		}
	}

	nodesObj := d.observeNodes()
	previews := d.observePreviews()
	plateformeObj := d.observePlateforme()
	renovateJobObj := d.observeRenovateJob(name)
	repairJobsStr := d.observeRepairJobs(name)
	nameCopy, repoCopy, whenCopy := name, repo, when
	doc := &etatformat.RawReleve{
		Name:        &nameCopy,
		Repo:        &repoCopy,
		When:        &whenCopy,
		PRs:         prs,
		State:       &stateObj,
		Production:  prodObj,
		Previews:    previews,
		RenovateJob: renovateJobObj,
		RepairJobs:  &repairJobsStr,
		Issues:      issues,
		Hosts: &etatformat.RawHosts{
			Forgejo:    etatformat.NewScalarString(d.Config.ForgejoHost),
			Woodpecker: etatformat.NewScalarString(d.Config.WoodpeckerHost),
			SonarQube:  etatformat.NewScalarString(d.Config.SonarHost),
		},
		Woodpecker: wpData,
		Comments:   comments,
		Nodes:      nodesObj,
		Plateforme: plateformeObj,
		Warnings:   warnings,
	}
	built := etatformat.Build(doc)
	if asJSON {
		out, err := built.MarshalJSONIndent()
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintln(stdout, out)
		return nil
	}
	_, _ = fmt.Fprintln(stdout, etatformat.Render(built))
	return nil
}

const projectUsage = `usage : mca-platform projects <status|remove-declared|test-pr> [NOM] [options]
  status [NOM] [--json]            observation complète du projet (texte ou JSON)
  remove-declared NOM [--yes]      retrait d'un projet déclaré dans config/projects.yaml
  test-pr NOM [--yes] [--json] [--watch [--timeout DURATION]]     ouvre une PR de régression volontaire pour valider la boucle IA
`

// RunProject exécute la gestion des projets MCA (alias de RunProjects).
func RunProject(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return RunProjects(args, stdin, stdout, stderr)
}

// RunProjects exécute la sous-commande `mca-platform projects`.
func RunProjects(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return runProjectWith(args, stdin, stdout, stderr, nil)
}

// RunProjectsWithLoader exécute `mca-platform projects` avec un chargeur de configuration/secrets (ex. day0.LoadConfig).
func RunProjectsWithLoader(args []string, stdin io.Reader, stdout, stderr io.Writer, loader CredentialsLoader) int {
	return runProjectWith(args, stdin, stdout, stderr, &Deps{CredentialsLoader: loader})
}

func runProjectWith(args []string, stdin io.Reader, stdout, stderr io.Writer, deps *Deps) int {
	d := deps.normalize()
	if stderr != nil && (deps == nil || deps.Stderr == nil) {
		d.Stderr = stderr
	}
	if len(args) == 0 {
		_, _ = fmt.Fprint(stderr, projectUsage)
		return 2
	}
	switch args[0] {
	case "-h", "--help", "help":
		_, _ = fmt.Fprint(stdout, projectUsage)
		return 0
	case "status":
		name := "demo-app"
		asJSON := false
		for _, a := range args[1:] {
			switch a {
			case "--json":
				asJSON = true
			case "":
			default:
				if strings.HasPrefix(a, "-") {
					_, _ = fmt.Fprintf(stderr, "Erreur : option inconnue %q\n%s", a, projectUsage)
					return 2
				}
				name = a
			}
		}
		if err := d.observeStatus(name, asJSON, stdout); err != nil {
			var ecErr *ExitCodeError
			if errors.As(err, &ecErr) {
				if !ecErr.Printed && ecErr.Error() != "" {
					_, _ = fmt.Fprintf(stderr, "Erreur : %s\n", ecErr.Error())
				}
				return ecErr.Code
			}
			_, _ = fmt.Fprintf(stderr, "Erreur : %s\n", err.Error())
			return 1
		}
		return 0
	case "remove-declared":
		name := ""
		yes := false
		for _, a := range args[1:] {
			switch a {
			case "--yes":
				yes = true
			case "":
			default:
				if strings.HasPrefix(a, "-") {
					_, _ = fmt.Fprintf(stderr, "Erreur : option inconnue %q\n%s", a, projectUsage)
					return 2
				}
				if name == "" {
					name = a
				}
			}
		}
		if name == "" {
			_, _ = fmt.Fprintln(stderr, "Erreur : nom de projet attendu : mca-platform projects remove-declared NOM [--yes]")
			return 1
		}
		if name == "demo-app" {
			_, _ = fmt.Fprintln(stderr, "Erreur : demo-app n'est pas un projet à retirer")
			return 1
		}
		if err := confirmProjectAction(yes, fmt.Sprintf("Retirer le projet déclaré %q ?", name), stdin, stdout, stderr); err != nil {
			_, _ = fmt.Fprintf(stderr, "%s\n", err.Error())
			return 1
		}
		if err := RemoveProjectBody(d, name, stdout, stderr); err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur : %s\n", err.Error())
			return 1
		}
		return 0
	case "test-pr":
		name := ""
		yes := false
		asJSON := false
		watch := false
		timeout, timeoutSet := 15*time.Minute, false
		for i := 1; i < len(args); i++ {
			a := args[i]
			switch a {
			case "--watch":
				watch = true
			case "--timeout":
				if i+1 == len(args) {
					_, _ = fmt.Fprintln(stderr, "Erreur : durée attendue après --timeout")
					return 2
				}
				i++
				var err error
				timeout, err = time.ParseDuration(args[i])
				if err != nil || timeout <= 0 {
					_, _ = fmt.Fprintln(stderr, "Erreur : --timeout exige une durée positive (ex. 15m)")
					return 2
				}
				timeoutSet = true
			case "--yes":
				yes = true
			case "--json":
				asJSON = true
			case "":
			default:
				if strings.HasPrefix(a, "-") {
					_, _ = fmt.Fprintf(stderr, "Erreur : option inconnue %q\n%s", a, projectUsage)
					return 2
				}
				if name == "" {
					name = a
				}
			}
		}
		if name == "" {
			_, _ = fmt.Fprintln(stderr, "Erreur : nom de projet attendu : mca-platform projects test-pr NOM [--yes] [--json] [--watch [--timeout DURATION]]")
			return 2
		}
		if !watch {
			if timeoutSet {
				_, _ = fmt.Fprintln(stderr, "Erreur : --timeout exige --watch")
				return 2
			}
			timeout = 0
		}
		if err := testPR(d, name, yes, asJSON, timeout, stdin, stdout, stderr); err != nil {
			var status testPRExitStatus
			if errors.As(err, &status) {
				return int(status)
			}
			_, _ = fmt.Fprintf(stderr, "%s\n", err.Error())
			return 1
		}
		return 0
	default:
		_, _ = fmt.Fprintf(stderr, "Erreur : sous-commande inconnue %q\n%s", args[0], projectUsage)
		return 2
	}
}
