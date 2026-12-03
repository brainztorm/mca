package day0

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"go.yaml.in/yaml/v3"
)

type recordedCmd struct {
	Name  string
	Args  []string
	Stdin string
}

type storedSecret struct {
	Labels map[string]string
	Data   map[string]string
}

type fakeInstallRunner struct {
	mu          sync.Mutex
	calls       []recordedCmd
	secrets     map[string]storedSecret // key: "ns/name"
	appliedDocs []string
	onHelm      func(args []string) (string, string, error)
	onKubectl   func(args []string, stdin string) (string, string, error)
	onCurl      func(args []string) (string, string, error)
}

func newFakeInstallRunner() *fakeInstallRunner {
	return &fakeInstallRunner{
		secrets: map[string]storedSecret{},
	}
}

func (f *fakeInstallRunner) setSecret(ns, name string, labels, data map[string]string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	copiedData := make(map[string]string, len(data))
	for k, v := range data {
		copiedData[k] = v
	}
	copiedLabels := make(map[string]string, len(labels))
	for k, v := range labels {
		copiedLabels[k] = v
	}
	f.secrets[ns+"/"+name] = storedSecret{Labels: copiedLabels, Data: copiedData}
}

func (f *fakeInstallRunner) getSecret(ns, name string) (storedSecret, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	s, ok := f.secrets[ns+"/"+name]
	return s, ok
}

func (f *fakeInstallRunner) Run(ctx context.Context, name string, args ...string) (string, string, error) {
	return f.RunStdin(ctx, nil, name, args...)
}

func (f *fakeInstallRunner) RunStdin(_ context.Context, stdin io.Reader, name string, args ...string) (string, string, error) {
	stdinStr := ""
	if stdin != nil {
		b, err := io.ReadAll(stdin)
		if err != nil {
			return "", "", err
		}
		stdinStr = string(b)
	}

	f.mu.Lock()
	f.calls = append(f.calls, recordedCmd{
		Name:  name,
		Args:  append([]string(nil), args...),
		Stdin: stdinStr,
	})
	f.mu.Unlock()

	switch name {
	case "helm":
		if f.onHelm != nil {
			return f.onHelm(args)
		}
		return "", "", nil
	case "curl":
		if f.onCurl != nil {
			return f.onCurl(args)
		}
		return "{}\n200\n", "", nil
	case "kubectl":
		if f.onKubectl != nil {
			if out, serr, err := f.onKubectl(args, stdinStr); out != "" || serr != "" || err != nil {
				return out, serr, err
			}
		}
		return f.defaultKubectl(args, stdinStr)
	default:
		return "", "", nil
	}
}

func (f *fakeInstallRunner) defaultKubectl(args []string, stdin string) (string, string, error) {
	// Intercepter `kubectl ... apply -f -` pour mémoriser les manifests et secrets.
	if slices.Contains(args, "apply") && slices.Contains(args, "-") && strings.TrimSpace(stdin) != "" {
		f.mu.Lock()
		f.appliedDocs = append(f.appliedDocs, stdin)
		f.mu.Unlock()
		f.captureSecretsFromYAML(stdin)
		return "", "", nil
	}

	// Intercepter `kubectl ... -n <ns> get secret <name> -o jsonpath={.data.<key>}`.
	ns, secretName, key, ok := parseKubectlGetSecretKey(args)
	if ok {
		f.mu.Lock()
		s, exists := f.secrets[ns+"/"+secretName]
		f.mu.Unlock()
		if !exists {
			return "", "NotFound", errors.New("not found")
		}
		val, hasKey := s.Data[key]
		if !hasKey {
			return "", "", nil
		}
		return base64.StdEncoding.EncodeToString([]byte(val)), "", nil
	}

	return "", "", nil
}

func (f *fakeInstallRunner) captureSecretsFromYAML(raw string) {
	dec := yaml.NewDecoder(strings.NewReader(raw))
	for {
		var doc kubeSecretManifest
		err := dec.Decode(&doc)
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			return
		}
		if doc.Kind != "Secret" || doc.Metadata.Name == "" {
			continue
		}
		decoded := make(map[string]string, len(doc.Data))
		for k, v := range doc.Data {
			b, decErr := base64.StdEncoding.DecodeString(v)
			if decErr == nil {
				decoded[k] = string(b)
			}
		}
		f.setSecret(doc.Metadata.Namespace, doc.Metadata.Name, doc.Metadata.Labels, decoded)
	}
}

func parseKubectlGetSecretKey(args []string) (ns, name, key string, ok bool) {
	for i := 0; i < len(args); i++ {
		if args[i] == "-n" && i+1 < len(args) {
			ns = args[i+1]
		}
		if args[i] == "get" && i+2 < len(args) && args[i+1] == "secret" {
			name = args[i+2]
		}
		arg := strings.TrimPrefix(args[i], "-o=")
		if strings.HasPrefix(arg, "jsonpath={.data.") && strings.HasSuffix(arg, "}") {
			inner := strings.TrimPrefix(arg, "jsonpath={.data.")
			inner = strings.TrimSuffix(inner, "}")
			key = strings.ReplaceAll(inner, `\.`, ".")
		}
	}
	return ns, name, key, ns != "" && name != "" && key != ""
}

func newTestDay0Config(t *testing.T, root string) *Config {
	t.Helper()
	cfg, err := LoadConfig(&Options{Platform: PlatformMacOSKiac}, map[string]string{
		"HOME":                    root,
		"MCA_PLATFORM_DIR":     root,
		"TRAEFIK_LB_IP":           "10.0.0.10",
		"PLATEFORME_PAS_SECONDES": "0",
	})
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if err := cfg.LoadLocalImageRefs(); err != nil {
		t.Fatalf("LoadLocalImageRefs: %v", err)
	}
	return cfg
}

func TestC112_DeployForgejo_HelmRouteHealthzAndAdminFallback(t *testing.T) {
	root := setupFixtureRepo(t)
	cfg := newTestDay0Config(t, root)
	r := newFakeInstallRunner()

	healthzCalls := 0
	userCreateCalls := 0
	userChangePassCalls := 0
	var helmArgs []string

	r.onHelm = func(args []string) (string, string, error) {
		helmArgs = append([]string(nil), args...)
		return "Release forgejo installed", "", nil
	}
	r.onCurl = func(args []string) (string, string, error) {
		urlArg := args[len(args)-1]
		if strings.HasSuffix(urlArg, "/api/healthz") {
			healthzCalls++
			if healthzCalls == 1 {
				return "{\"status\":\"starting\"}\n503\n", "", nil
			}
			return "{\"status\":\"pass\"}\n200\n", "", nil
		}
		return "{}\n200\n", "", nil
	}
	r.onKubectl = func(args []string, _ string) (string, string, error) {
		joined := strings.Join(args, " ")
		if strings.Contains(joined, "get pod -l app.kubernetes.io/name=forgejo") {
			return "", "", nil // force le repli app.kubernetes.io/instance=forgejo (compat cluster_cli.py)
		}
		if strings.Contains(joined, "get pod -l app.kubernetes.io/instance=forgejo") {
			return "forgejo-0\n", "", nil
		}
		if strings.Contains(joined, "forgejo admin user create") {
			userCreateCalls++
			if !slices.Contains(args, "--admin") {
				t.Errorf("admin user create missing --admin flag: %v", args)
			}
			return "", "user already exists", errors.New("exit status 1")
		}
		if strings.Contains(joined, "forgejo admin user change-password") {
			userChangePassCalls++
			return "password updated", "", nil
		}
		return "", "", nil
	}

	var stdout bytes.Buffer
	summary := &StatusSummary{}
	if err := deployForgejo(context.Background(), cfg, r, summary, &stdout); err != nil {
		t.Fatalf("deployForgejo: %v", err)
	}

	// 1. Vérifier les arguments Helm exacts.
	wantHelm := []string{
		"--kube-context", cfg.KubeContext,
		"upgrade", "--install", "forgejo", "oci://code.forgejo.org/forgejo-helm/forgejo",
		"--version", cfg.ForgejoChartVersion,
		"--namespace", "forgejo", "--create-namespace",
		"--values", cfg.ValuesFile,
		"--set", "ingress.enabled=false",
		"--set", "test.enabled=false",
		"--set-string", "image.fullOverride=" + cfg.ForgejoImage,
		"--set", "image.rootless=true",
		"--set", "image.pullPolicy=IfNotPresent",
		"--wait", "--timeout", "10m",
	}
	if !slices.Equal(helmArgs, wantHelm) {
		t.Fatalf("helm args mismatch:\n got: %v\nwant: %v", helmArgs, wantHelm)
	}

	// 2. Vérifier le HTTPRoute Forgejo appliqué via YAML typé.
	type httpRouteDoc struct {
		APIVersion string `yaml:"apiVersion"`
		Kind       string `yaml:"kind"`
		Metadata   struct {
			Name      string `yaml:"name"`
			Namespace string `yaml:"namespace"`
		} `yaml:"metadata"`
		Spec struct {
			ParentRefs []struct {
				Name      string `yaml:"name"`
				Namespace string `yaml:"namespace"`
			} `yaml:"parentRefs"`
			Hostnames []string `yaml:"hostnames"`
			Rules     []struct {
				BackendRefs []struct {
					Name string `yaml:"name"`
					Port int    `yaml:"port"`
				} `yaml:"backendRefs"`
			} `yaml:"rules"`
		} `yaml:"spec"`
	}
	if len(r.appliedDocs) != 1 {
		t.Fatalf("expected 1 applied doc (HTTPRoute), got %d", len(r.appliedDocs))
	}
	var route httpRouteDoc
	if err := yaml.Unmarshal([]byte(r.appliedDocs[0]), &route); err != nil {
		t.Fatalf("unmarshal HTTPRoute: %v", err)
	}
	if route.Kind != "HTTPRoute" || route.Metadata.Name != "forgejo" || route.Metadata.Namespace != "forgejo" {
		t.Fatalf("unexpected HTTPRoute metadata: %+v", route)
	}
	wantHosts := []string{cfg.ForgejoHost}
	if !slices.Equal(route.Spec.Hostnames, wantHosts) {
		t.Fatalf("HTTPRoute hostnames=%v want %v", route.Spec.Hostnames, wantHosts)
	}
	if len(route.Spec.ParentRefs) != 1 || route.Spec.ParentRefs[0].Name != cfg.GatewayName || route.Spec.ParentRefs[0].Namespace != cfg.GatewayNS {
		t.Fatalf("HTTPRoute parentRefs=%+v", route.Spec.ParentRefs)
	}
	if len(route.Spec.Rules) != 1 || len(route.Spec.Rules[0].BackendRefs) != 1 ||
		route.Spec.Rules[0].BackendRefs[0].Name != "forgejo-http" || route.Spec.Rules[0].BackendRefs[0].Port != 3000 {
		t.Fatalf("HTTPRoute backendRefs=%+v", route.Spec.Rules)
	}

	// 3. Polling /api/healthz + repli change-password + résumé + non-fuite mot de passe.
	if healthzCalls != 2 {
		t.Fatalf("expected 2 /api/healthz polls (503 then 200), got %d", healthzCalls)
	}
	if userCreateCalls != 1 || userChangePassCalls != 1 {
		t.Fatalf("expected 1 create + 1 change-password fallback, got create=%d change=%d", userCreateCalls, userChangePassCalls)
	}
	wantSummary := fmt.Sprintf("Forgejo (chart %s)", cfg.ForgejoChartVersion)
	if !slices.Contains(summary.Installed, wantSummary) {
		t.Fatalf("summary.Installed=%v missing %q", summary.Installed, wantSummary)
	}
	if strings.Contains(stdout.String(), cfg.AdminPass) {
		t.Fatalf("Forgejo admin password leaked into stdout!")
	}
}

func TestC112_SetupAccountsAndWoodpecker_TokensSecretsIdempotenceAndNoLeak(t *testing.T) {
	root := setupFixtureRepo(t)
	llmSecret := "sk-live-super-secret-llm-key-987654321"
	omlxDir := filepath.Join(root, ".omlx")
	if err := os.MkdirAll(omlxDir, 0o700); err != nil {
		t.Fatal(err)
	}
	// Inclut \r et \n pour vérifier le nettoyage MCA-313.
	if err := os.WriteFile(filepath.Join(omlxDir, "api_key"), []byte(llmSecret+"\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := newTestDay0Config(t, root)
	r := newFakeInstallRunner()

	var createdUsers []string
	var createdPasswords []string
	tokenPostCount := map[string]int{}
	tokenReqScopes := map[string][]string{}
	oauthPostCount := 0
	var oauthReqSeen forgejoOAuth2Req
	tokenCounter := 0
	userCheckStatus := 200

	r.onKubectl = func(args []string, _ string) (string, string, error) {
		joined := strings.Join(args, " ")
		if strings.Contains(joined, "get pod -l app.kubernetes.io/name=forgejo") {
			return "forgejo-0", "", nil
		}
		if strings.Contains(joined, "forgejo admin user create") {
			if slices.Contains(args, "--admin") {
				t.Errorf("service user must NOT be created with --admin: %v", args)
			}
			for i := 0; i+1 < len(args); i++ {
				if args[i] == "--username" {
					createdUsers = append(createdUsers, args[i+1])
				}
				if args[i] == "--password" {
					createdPasswords = append(createdPasswords, args[i+1])
				}
			}
			return "created", "", nil
		}
		return "", "", nil
	}

	r.onCurl = func(args []string) (string, string, error) {
		urlArg := args[len(args)-1]
		method := "GET"
		bodyArg := ""
		for i := 0; i+1 < len(args); i++ {
			if args[i] == "-X" {
				method = args[i+1]
			}
			if args[i] == "-d" {
				bodyArg = args[i+1]
			}
		}
		if strings.HasSuffix(urlArg, "/api/v1/user") {
			return fmt.Sprintf("{\"login\":\"ok\"}\n%d\n", userCheckStatus), "", nil
		}
		if method == "DELETE" && strings.Contains(urlArg, "/api/v1/users/") && strings.Contains(urlArg, "/tokens/") {
			return "\n204\n", "", nil
		}
		if method == "POST" && strings.Contains(urlArg, "/api/v1/users/") && strings.HasSuffix(urlArg, "/tokens") {
			var req forgejoTokenReq
			if err := json.Unmarshal([]byte(bodyArg), &req); err != nil {
				t.Fatalf("invalid token JSON payload %q: %v", bodyArg, err)
			}
			tokenPostCount[req.Name]++
			tokenReqScopes[req.Name] = req.Scopes
			tokenCounter++
			return fmt.Sprintf("{\"sha1\":\"real-fj-sha1-%s-%d\"}\n201\n", req.Name, tokenCounter), "", nil
		}
		if method == "POST" && strings.HasSuffix(urlArg, "/api/v1/user/applications/oauth2") {
			oauthPostCount++
			if err := json.Unmarshal([]byte(bodyArg), &oauthReqSeen); err != nil {
				t.Fatalf("invalid oauth2 payload %q: %v", bodyArg, err)
			}
			return "{\"client_id\":\"wp-client-01\",\"client_secret\":\"wp-secret-01\"}\n201\n", "", nil
		}
		return "{}\n200\n", "", nil
	}

	var stdout bytes.Buffer
	summary := &StatusSummary{}
	if err := setupAccounts(context.Background(), cfg, r, summary, &stdout); err != nil {
		t.Fatalf("setupAccounts: %v", err)
	}
	if err := setupWoodpeckerCredentials(context.Background(), cfg, r, summary, &stdout); err != nil {
		t.Fatalf("setupWoodpeckerCredentials: %v", err)
	}

	// 1. Comptes controller et renovate créés avec mots de passe aléatoires distincts.
	if !slices.Equal(createdUsers, []string{cfg.ControllerUser, cfg.RenovateUser}) {
		t.Fatalf("createdUsers=%v want [%s %s]", createdUsers, cfg.ControllerUser, cfg.RenovateUser)
	}
	if len(createdPasswords) != 2 || createdPasswords[0] == createdPasswords[1] {
		t.Fatalf("expected 2 distinct generated passwords, got %d", len(createdPasswords))
	}
	for _, pw := range createdPasswords {
		if !strings.HasSuffix(pw, "A1!") || len(pw) != 35 {
			t.Fatalf("unexpected generated password format (len=%d)", len(pw))
		}
	}

	// 2. Scopes et valeurs des 3 jetons Forgejo.
	wantScopes := map[string][]string{
		"mca_controller": {"write:repository", "write:issue", "write:package", "read:user"},
		"renovate":          {"write:repository", "write:issue", "read:user", "read:organization"},
		"mca_registry":   {"write:package", "read:package"},
	}
	for name, want := range wantScopes {
		if tokenPostCount[name] != 1 {
			t.Fatalf("expected 1 POST for token %s, got %d", name, tokenPostCount[name])
		}
		if !slices.Equal(tokenReqScopes[name], want) {
			t.Fatalf("token %s scopes=%v want %v", name, tokenReqScopes[name], want)
		}
	}

	fjSec, ok := r.getSecret("mca-system", "mca-forgejo-token")
	if !ok || fjSec.Data["token"] != "real-fj-sha1-mca_controller-1" {
		t.Fatalf("unexpected mca-forgejo-token secret: %+v", fjSec)
	}
	renSec, ok := r.getSecret("mca-system", "renovate-forgejo-token")
	if !ok || renSec.Data["token"] != "real-fj-sha1-renovate-2" {
		t.Fatalf("unexpected renovate-forgejo-token secret: %+v", renSec)
	}
	regSec, ok := r.getSecret("mca-system", "mca-registry-token")
	if !ok || regSec.Data["token"] != "real-fj-sha1-mca_registry-3" {
		t.Fatalf("unexpected mca-registry-token secret: %+v", regSec)
	}

	// 3. mca-api-token généré aléatoirement (32 octets = 64 hex).
	apiSec, ok := r.getSecret("mca-system", "mca-api-token")
	if !ok || len(apiSec.Data["token"]) != 64 {
		t.Fatalf("expected 64-hex mca-api-token, got ok=%v len=%d", ok, len(apiSec.Data["token"]))
	}
	if _, err := hex.DecodeString(apiSec.Data["token"]); err != nil {
		t.Fatalf("mca-api-token is not valid hex: %v", err)
	}
	initialAPIToken := apiSec.Data["token"]

	// 4. omlx-credentials nettoyé de \r\n dans mca-system ET mca-workers.
	for _, ns := range []string{"mca-system", "mca-workers"} {
		s, ok := r.getSecret(ns, "omlx-credentials")
		if !ok || s.Data["api-key"] != llmSecret {
			t.Fatalf("namespace %s omlx-credentials mismatch: ok=%v got=%q", ns, ok, s.Data["api-key"])
		}
	}

	// 5. OAuth2 Woodpecker + synchronisation agent secret.
	if oauthPostCount != 1 {
		t.Fatalf("expected 1 OAuth2 POST, got %d", oauthPostCount)
	}
	if oauthReqSeen.Name != "Woodpecker CI" || !oauthReqSeen.ConfidentialClient ||
		!slices.Equal(oauthReqSeen.RedirectURIs, []string{"http://" + cfg.WoodpeckerHost + "/authorize"}) {
		t.Fatalf("unexpected OAuth2 request: %+v", oauthReqSeen)
	}
	wpSec, ok := r.getSecret("woodpecker", "woodpecker-credentials")
	if !ok || wpSec.Data["WOODPECKER_FORGEJO_CLIENT"] != "wp-client-01" ||
		wpSec.Data["WOODPECKER_FORGEJO_SECRET"] != "wp-secret-01" ||
		len(wpSec.Data["WOODPECKER_AGENT_SECRET"]) != 64 {
		t.Fatalf("unexpected woodpecker/woodpecker-credentials: %+v", wpSec)
	}
	agentSec, ok := r.getSecret("mca-ci", "woodpecker-agent-credentials")
	if !ok || agentSec.Data["WOODPECKER_AGENT_SECRET"] != wpSec.Data["WOODPECKER_AGENT_SECRET"] {
		t.Fatalf("agent secret not synchronized between woodpecker and mca-ci")
	}

	// 6. Idempotence : relance avec GET /api/v1/user = 200 puis 403 -> aucune rotation ni nouvel OAuth2.
	for _, statusCode := range []int{200, 403} {
		userCheckStatus = statusCode
		if err := setupAccounts(context.Background(), cfg, r, summary, &stdout); err != nil {
			t.Fatalf("setupAccounts idempotent (HTTP %d): %v", statusCode, err)
		}
		if err := setupWoodpeckerCredentials(context.Background(), cfg, r, summary, &stdout); err != nil {
			t.Fatalf("setupWoodpeckerCredentials idempotent (HTTP %d): %v", statusCode, err)
		}
		for name := range wantScopes {
			if tokenPostCount[name] != 1 {
				t.Fatalf("token %s rotated unexpectedly on HTTP %d (count=%d)", name, statusCode, tokenPostCount[name])
			}
		}
		if oauthPostCount != 1 {
			t.Fatalf("OAuth2 app recreated unexpectedly on re-run (count=%d)", oauthPostCount)
		}
		apiAfter, _ := r.getSecret("mca-system", "mca-api-token")
		if apiAfter.Data["token"] != initialAPIToken {
			t.Fatalf("mca-api-token rotated unexpectedly")
		}
	}

	// 7. Rotation quand GET /api/v1/user renvoie 401.
	userCheckStatus = 401
	if err := ensureForgejoToken(context.Background(), cfg, r,
		cfg.ControllerUser, createdPasswords[0],
		"write:repository,write:issue,write:package,read:user",
		"mca-system", "mca-forgejo-token", "token", "mca_controller",
	); err != nil {
		t.Fatalf("ensureForgejoToken rotate on 401: %v", err)
	}
	if tokenPostCount["mca_controller"] != 2 {
		t.Fatalf("expected rotation on HTTP 401, got POST count=%d", tokenPostCount["mca_controller"])
	}

	// 8. Zéro fuite de secret dans stdout ou dans les arguments CLI kubectl apply.
	allSecrets := []string{
		llmSecret,
		cfg.AdminPass,
		createdPasswords[0],
		createdPasswords[1],
		initialAPIToken,
		wpSec.Data["WOODPECKER_AGENT_SECRET"],
		"wp-secret-01",
		"real-fj-sha1-mca_controller-1",
	}
	for _, secretVal := range allSecrets {
		if strings.Contains(stdout.String(), secretVal) {
			t.Fatalf("secret value leaked into stdout")
		}
	}
	for _, c := range r.calls {
		if c.Name == "kubectl" && slices.Contains(c.Args, "apply") {
			argLine := strings.Join(c.Args, " ")
			for _, secretVal := range allSecrets {
				if strings.Contains(argLine, secretVal) {
					t.Fatalf("secret value leaked into kubectl CLI args: %s", argLine)
				}
			}
		}
	}
}

func TestC112_SetupAccounts_MissingOrEmptyLLMKeyFileFails(t *testing.T) {
	root := setupFixtureRepo(t)
	cfg := newTestDay0Config(t, root)
	r := newFakeInstallRunner()
	r.onKubectl = func(args []string, _ string) (string, string, error) {
		if strings.Contains(strings.Join(args, " "), "get pod") {
			return "forgejo-0", "", nil
		}
		return "", "", nil
	}
	r.onCurl = func(args []string) (string, string, error) {
		if strings.HasSuffix(args[len(args)-1], "/tokens") {
			return "{\"sha1\":\"tok\"}\n201\n", "", nil
		}
		return "{}\n200\n", "", nil
	}

	// Fichier absent -> erreur explicite.
	if err := setupAccounts(context.Background(), cfg, r, nil, nil); err == nil {
		t.Fatalf("expected error when LLM API key file is missing")
	}

	// Fichier vide (uniquement des sauts de ligne) -> erreur explicite.
	omlxDir := filepath.Join(root, ".omlx")
	if err := os.MkdirAll(omlxDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(omlxDir, "api_key"), []byte("\r\n\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := setupAccounts(context.Background(), cfg, r, nil, nil); err == nil {
		t.Fatalf("expected error when LLM API key file is empty")
	}
	if _, ok := r.getSecret("mca-system", "omlx-credentials"); ok {
		t.Fatalf("omlx-credentials must not be created when key file is empty")
	}
}

func TestC112_DeployMCASystem_FullManifestsAndSecrets(t *testing.T) {
	root := setupFixtureRepo(t)
	cfg := newTestDay0Config(t, root)
	projects, err := LoadAndValidateProjects(cfg.ProjectsConfigFile)
	if err != nil {
		t.Fatalf("LoadAndValidateProjects: %v", err)
	}

	r := newFakeInstallRunner()
	r.setSecret("mca-system", "mca-forgejo-token", nil, map[string]string{
		"token": "real-controller-fj-token-xyz",
	})
	r.onKubectl = func(args []string, _ string) (string, string, error) {
		joined := strings.Join(args, " ")
		switch {
		case strings.Contains(joined, "get cronjob renovate -o jsonpath={.spec.suspend}"):
			return "false", "", nil
		case strings.Contains(joined, "get configmap mca-plateforme-etat"):
			return "production", "", nil
		case strings.Contains(joined, "get configmap mca-validated-projects"):
			return `["demo-app"]`, "", nil
		case strings.Contains(joined, "get configmap mca-recette-retenue"):
			return "", "NotFound", errors.New("not found")
		}
		return "", "", nil
	}

	if err := deployMCASystem(context.Background(), cfg, r, projects); err != nil {
		t.Fatalf("deployMCASystem: %v", err)
	}

	// 1. Vérifier les secrets argocd/repo-apps-gitops et sonarqube/sonar-admin-credentials.
	repoSec, ok := r.getSecret("argocd", "repo-apps-gitops")
	if !ok {
		t.Fatalf("missing argocd/repo-apps-gitops secret")
	}
	if repoSec.Labels["argocd.argoproj.io/secret-type"] != "repository" {
		t.Fatalf("missing Argo CD repository label: %+v", repoSec.Labels)
	}
	wantAppsURL := fmt.Sprintf("http://%s/%s/apps-gitops.git", cfg.ForgejoHost, cfg.AdminUser)
	if repoSec.Data["type"] != "git" || repoSec.Data["url"] != wantAppsURL ||
		repoSec.Data["username"] != cfg.ControllerUser || repoSec.Data["password"] != "real-controller-fj-token-xyz" {
		t.Fatalf("unexpected argocd/repo-apps-gitops data: %+v", repoSec.Data)
	}

	sonarSec, ok := r.getSecret("sonarqube", "sonar-admin-credentials")
	if !ok || sonarSec.Data["password"] != cfg.SonarAdminPass {
		t.Fatalf("unexpected sonarqube/sonar-admin-credentials: %+v", sonarSec)
	}

	// 2. Décoder tous les manifests appliqués et vérifier chaque ressource clé.
	type docHeader struct {
		APIVersion string `yaml:"apiVersion"`
		Kind       string `yaml:"kind"`
		Metadata   struct {
			Name      string `yaml:"name"`
			Namespace string `yaml:"namespace"`
		} `yaml:"metadata"`
	}
	type deploySpec struct {
		Spec struct {
			Strategy struct {
				Type string `yaml:"type"`
			} `yaml:"strategy"`
			Template struct {
				Spec struct {
					ServiceAccountName string `yaml:"serviceAccountName"`
					SecurityContext    struct {
						RunAsNonRoot bool  `yaml:"runAsNonRoot"`
						RunAsUser    int64 `yaml:"runAsUser"`
					} `yaml:"securityContext"`
					InitContainers []struct {
						Name  string `yaml:"name"`
						Image string `yaml:"image"`
					} `yaml:"initContainers"`
					Containers []struct {
						Name  string `yaml:"name"`
						Image string `yaml:"image"`
						Ports []struct {
							ContainerPort int `yaml:"containerPort"`
						} `yaml:"ports"`
						ReadinessProbe struct {
							HTTPGet struct {
								Path string `yaml:"path"`
								Port int    `yaml:"port"`
							} `yaml:"httpGet"`
						} `yaml:"readinessProbe"`
						LivenessProbe struct {
							HTTPGet struct {
								Path string `yaml:"path"`
								Port int    `yaml:"port"`
							} `yaml:"httpGet"`
						} `yaml:"livenessProbe"`
						Env []struct {
							Name      string `yaml:"name"`
							Value     string `yaml:"value"`
							ValueFrom *struct {
								SecretKeyRef *struct {
									Name     string `yaml:"name"`
									Key      string `yaml:"key"`
									Optional *bool  `yaml:"optional"`
								} `yaml:"secretKeyRef"`
							} `yaml:"valueFrom"`
						} `yaml:"env"`
						VolumeMounts []struct {
							Name      string `yaml:"name"`
							MountPath string `yaml:"mountPath"`
						} `yaml:"volumeMounts"`
					} `yaml:"containers"`
					Volumes []struct {
						Name string `yaml:"name"`
					} `yaml:"volumes"`
				} `yaml:"spec"`
			} `yaml:"template"`
		} `yaml:"spec"`
	}
	type cronJobSpec struct {
		Spec struct {
			Suspend     bool `yaml:"suspend"`
			JobTemplate struct {
				Spec struct {
					Template struct {
						Spec struct {
							Containers []struct {
								Name    string   `yaml:"name"`
								Image   string   `yaml:"image"`
								Command []string `yaml:"command"`
								Env     []struct {
									Name      string `yaml:"name"`
									ValueFrom *struct {
										SecretKeyRef *struct {
											Name string `yaml:"name"`
											Key  string `yaml:"key"`
										} `yaml:"secretKeyRef"`
									} `yaml:"valueFrom"`
								} `yaml:"env"`
							} `yaml:"containers"`
							Volumes []struct {
								Name                  string `yaml:"name"`
								PersistentVolumeClaim *struct {
									ClaimName string `yaml:"claimName"`
								} `yaml:"persistentVolumeClaim"`
							} `yaml:"volumes"`
						} `yaml:"spec"`
					} `yaml:"template"`
				} `yaml:"spec"`
			} `yaml:"jobTemplate"`
		} `yaml:"spec"`
	}
	type appSetSpec struct {
		Spec struct {
			Generators []struct {
				Git *struct {
					RepoURL             string `yaml:"repoURL"`
					Revision            string `yaml:"revision"`
					RequeueAfterSeconds int    `yaml:"requeueAfterSeconds"`
					Directories         []struct {
						Path string `yaml:"path"`
					} `yaml:"directories"`
				} `yaml:"git"`
			} `yaml:"generators"`
			Template struct {
				Metadata struct {
					Name string `yaml:"name"`
				} `yaml:"metadata"`
				Spec struct {
					Source struct {
						RepoURL string `yaml:"repoURL"`
						Path    string `yaml:"path"`
					} `yaml:"source"`
					Destination struct {
						Namespace string `yaml:"namespace"`
					} `yaml:"destination"`
				} `yaml:"spec"`
			} `yaml:"template"`
		} `yaml:"spec"`
	}

	foundResources := map[string]bool{}
	var ctrlDeploy deploySpec
	var renCron cronJobSpec
	appSets := map[string]appSetSpec{}

	allApplied := strings.Join(r.appliedDocs, "\n---\n")
	for _, forbidden := range []string{
		"mca-forgejo-day0-token",
		"mca-api-day0-token",
		"mca-registry-day0-token",
		"squ_mca_day0_token",
	} {
		if strings.Contains(allApplied, forbidden) {
			t.Fatalf("hardcoded fake token %q found in applied manifests", forbidden)
		}
	}

	dec := yaml.NewDecoder(strings.NewReader(allApplied))
	for {
		var node yaml.Node
		err := dec.Decode(&node)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("invalid YAML in applied manifests: %v", err)
		}
		var hdr docHeader
		if err := node.Decode(&hdr); err != nil {
			t.Fatalf("decode header: %v", err)
		}
		if hdr.Kind == "" {
			continue
		}
		key := fmt.Sprintf("%s/%s/%s", hdr.Kind, hdr.Metadata.Namespace, hdr.Metadata.Name)
		foundResources[key] = true

		switch hdr.Kind {
		case "Deployment":
			if hdr.Metadata.Name == "mca-controller" {
				if err := node.Decode(&ctrlDeploy); err != nil {
					t.Fatalf("decode controller Deployment: %v", err)
				}
			}
		case "CronJob":
			if hdr.Metadata.Name == "renovate" {
				if err := node.Decode(&renCron); err != nil {
					t.Fatalf("decode renovate CronJob: %v", err)
				}
			}
		case "ApplicationSet":
			var as appSetSpec
			if err := node.Decode(&as); err != nil {
				t.Fatalf("decode ApplicationSet %s: %v", hdr.Metadata.Name, err)
			}
			appSets[hdr.Metadata.Name] = as
		}
	}

	for _, reqRes := range []string{
		"ServiceAccount/mca-system/mca-controller-sa",
		"ServiceAccount/mca-workers/mca-worker-sa",
		"Role/mca-workers/mca-controller-workers",
		"RoleBinding/mca-workers/mca-controller-workers",
		"Role/mca-system/mca-controller-self",
		"RoleBinding/mca-system/mca-controller-self",
		"Role/mca-system/mca-controller-renovate-logs",
		"RoleBinding/mca-system/mca-controller-renovate-logs",
		"Role/argocd/mca-controller-argocd",
		"RoleBinding/argocd/mca-controller-argocd",
		"ClusterRole//mca-controller-read-pods",
		"ClusterRoleBinding//mca-controller-read-pods",
		"PersistentVolumeClaim/mca-system/mca-state-pvc",
		"PersistentVolumeClaim/mca-system/renovate-cache-w1",
		"Service/mca-system/mca-controller",
		"Deployment/mca-system/mca-controller",
		"CronJob/mca-system/renovate",
		"ApplicationSet/argocd/apps-previews",
		"ApplicationSet/argocd/apps-production",
	} {
		if !foundResources[reqRes] {
			t.Errorf("missing expected Kubernetes resource %s", reqRes)
		}
	}

	// Vérifier le Deployment mca-controller.
	podSpec := ctrlDeploy.Spec.Template.Spec
	if ctrlDeploy.Spec.Strategy.Type != "Recreate" {
		t.Errorf("controller strategy=%q want Recreate", ctrlDeploy.Spec.Strategy.Type)
	}
	if podSpec.ServiceAccountName != "mca-controller-sa" || !podSpec.SecurityContext.RunAsNonRoot || podSpec.SecurityContext.RunAsUser != 10001 {
		t.Errorf("unexpected controller pod security/SA: %+v", podSpec)
	}
	if len(podSpec.InitContainers) != 1 || podSpec.InitContainers[0].Name != "state-perms" {
		t.Errorf("expected initContainer state-perms, got %+v", podSpec.InitContainers)
	}
	if len(podSpec.Containers) != 1 || podSpec.Containers[0].Name != "controller" {
		t.Fatalf("expected controller container, got %+v", podSpec.Containers)
	}
	c := podSpec.Containers[0]
	if c.ReadinessProbe.HTTPGet.Path != "/healthz" || c.ReadinessProbe.HTTPGet.Port != 8000 ||
		c.LivenessProbe.HTTPGet.Path != "/healthz" || c.LivenessProbe.HTTPGet.Port != 8000 {
		t.Errorf("unexpected controller probes: ready=%+v live=%+v", c.ReadinessProbe, c.LivenessProbe)
	}
	envNames := map[string]bool{}
	for _, e := range c.Env {
		envNames[e.Name] = true
		if e.Name == "WOODPECKER_TOKEN" || e.Name == "SONAR_TOKEN" {
			if e.ValueFrom == nil || e.ValueFrom.SecretKeyRef == nil || e.ValueFrom.SecretKeyRef.Optional == nil || !*e.ValueFrom.SecretKeyRef.Optional {
				t.Errorf("env %s must be optional secretKeyRef", e.Name)
			}
		}
	}
	for _, mustEnv := range []string{
		"MCA_IMAGE_CI_TOOLS", "MCA_IMAGE_REPAIR_NODE", "MCA_IMAGE_SONAR_SCANNER",
		"MCA_IMAGE_UI_RUNNER", "MCA_STATE_DIR", "PROJECTS_CONFIG_FILE", "HOME",
		"MAX_FIX_ATTEMPTS", "MAX_AGENT_STEPS", "AGENT_TIMEOUT_SECONDS", "INFRA_RETRY_LIMIT",
		"CONTROLLER_POLL_SECONDS", "RENOVATE_INTERVAL_MINUTES", "MAX_CONCURRENT_FIXES",
		"MAX_CONCURRENT_PREVIEWS", "ARTIFACT_RETENTION_DAYS",
		"OMLX_BASE_URL", "OMLX_CODE_MODEL", "OMLX_UI_MODEL",
		"FORGEJO_TOKEN", "MCA_API_TOKEN", "WOODPECKER_TOKEN",
		"SONAR_URL", "SONAR_TOKEN", "OMLX_API_KEY",
	} {
		if !envNames[mustEnv] {
			t.Errorf("controller missing env %s", mustEnv)
		}
	}
	if len(c.VolumeMounts) != 4 || len(podSpec.Volumes) != 4 {
		t.Errorf("expected 4 volumeMounts & 4 volumes, got mounts=%d vols=%d", len(c.VolumeMounts), len(podSpec.Volumes))
	}

	// Vérifier le CronJob renovate (suspend=false préservé, binaire Go OSV, PVC renovate-cache-w1, secret renovate-forgejo-token).
	if renCron.Spec.Suspend {
		t.Errorf("expected renovate suspend=false to be preserved")
	}
	rc := renCron.Spec.JobTemplate.Spec.Template.Spec.Containers[0]
	if len(rc.Command) == 0 || rc.Command[0] != "/usr/local/bin/mca-osv-refresh" {
		t.Errorf("expected Go OSV refresh command, got %v", rc.Command)
	}
	if !strings.Contains(rc.Image, "mca-renovate-go") {
		t.Errorf("expected renovate-go image, got %q", rc.Image)
	}
	hasRenTokenRef := false
	for _, e := range rc.Env {
		if e.Name == "RENOVATE_TOKEN" && e.ValueFrom != nil && e.ValueFrom.SecretKeyRef != nil &&
			e.ValueFrom.SecretKeyRef.Name == "renovate-forgejo-token" {
			hasRenTokenRef = true
		}
	}
	if !hasRenTokenRef {
		t.Errorf("renovate missing RENOVATE_TOKEN secretKeyRef renovate-forgejo-token")
	}
	hasCachePVC := false
	for _, v := range renCron.Spec.JobTemplate.Spec.Template.Spec.Volumes {
		if v.PersistentVolumeClaim != nil && v.PersistentVolumeClaim.ClaimName == "renovate-cache-w1" {
			hasCachePVC = true
		}
	}
	if !hasCachePVC {
		t.Errorf("renovate missing PVC renovate-cache-w1")
	}

	// Vérifier les vrais générateurs git des ApplicationSets.
	for name, wantDir := range map[string]string{
		"apps-previews":   "previews/*",
		"apps-production": "production/*",
	} {
		as, exists := appSets[name]
		if !exists {
			t.Fatalf("missing ApplicationSet %s", name)
		}
		if len(as.Spec.Generators) != 1 || as.Spec.Generators[0].Git == nil {
			t.Fatalf("ApplicationSet %s must have 1 git generator, got %+v", name, as.Spec.Generators)
		}
		g := as.Spec.Generators[0].Git
		if g.RepoURL != wantAppsURL || g.Revision != "HEAD" || g.RequeueAfterSeconds != 30 {
			t.Errorf("ApplicationSet %s git generator mismatch: %+v", name, g)
		}
		if len(g.Directories) != 1 || g.Directories[0].Path != wantDir {
			t.Errorf("ApplicationSet %s directories=%+v want %q", name, g.Directories, wantDir)
		}
		if as.Spec.Template.Spec.Source.RepoURL != wantAppsURL || as.Spec.Template.Spec.Source.Path != "{{path}}" {
			t.Errorf("ApplicationSet %s template source mismatch: %+v", name, as.Spec.Template.Spec.Source)
		}
	}
}

func TestC112_InitSonarQube_WaitReadyQualityGateTokenAndFailure(t *testing.T) {
	root := setupFixtureRepo(t)
	cfg := newTestDay0Config(t, root)
	r := newFakeInstallRunner()

	statusCalls := 0
	validateCalls := 0
	gateCreated := false
	gateDefaultSet := false
	createdMetrics := map[string]bool{}
	generateCalls := 0

	r.onCurl = func(args []string) (string, string, error) {
		urlArg := args[len(args)-1]
		bodyArg := ""
		for i := 0; i+1 < len(args); i++ {
			if args[i] == "-d" {
				bodyArg = args[i+1]
			}
		}
		switch {
		case strings.Contains(urlArg, "/api/system/status"):
			statusCalls++
			if statusCalls == 1 {
				return "{\"status\":\"STARTING\"}\n200\n", "", nil
			}
			return "{\"status\":\"UP\"}\n200\n", "", nil
		case strings.Contains(urlArg, "/api/authentication/validate"):
			validateCalls++
			if validateCalls == 1 {
				return "{\"valid\":false}\n200\n", "", nil
			}
			return "{\"valid\":true}\n200\n", "", nil
		case strings.Contains(urlArg, "/api/qualitygates/show"):
			if !gateCreated {
				return "{\"errors\":[]}\n404\n", "", nil
			}
			return "{\"conditions\":[]}\n200\n", "", nil
		case strings.Contains(urlArg, "/api/qualitygates/create_condition"):
			if strings.Contains(bodyArg, "metric=bugs") {
				createdMetrics["bugs"] = true
			}
			if strings.Contains(bodyArg, "metric=vulnerabilities") {
				createdMetrics["vulnerabilities"] = true
			}
			return "{}\n200\n", "", nil
		case strings.Contains(urlArg, "/api/qualitygates/create"):
			gateCreated = true
			return "{}\n200\n", "", nil
		case strings.Contains(urlArg, "/api/qualitygates/set_as_default"):
			gateDefaultSet = true
			return "{}\n200\n", "", nil
		case strings.Contains(urlArg, "/api/user_tokens/generate"):
			generateCalls++
			return "{\"name\":\"mca-day0\",\"token\":\"squ_real_generated_token_123\"}\n200\n", "", nil
		default:
			return "{}\n200\n", "", nil
		}
	}

	var stdout bytes.Buffer
	if err := initSonarQube(context.Background(), cfg, r, &stdout); err != nil {
		t.Fatalf("initSonarQube: %v", err)
	}
	if statusCalls != 2 || validateCalls != 2 {
		t.Fatalf("expected 2 status polls + 2 validate polls, got status=%d validate=%d", statusCalls, validateCalls)
	}
	if !gateCreated || !gateDefaultSet || !createdMetrics["bugs"] || !createdMetrics["vulnerabilities"] {
		t.Fatalf("quality gate setup incomplete: created=%v default=%v metrics=%+v", gateCreated, gateDefaultSet, createdMetrics)
	}
	if generateCalls != 1 {
		t.Fatalf("expected 1 token generation, got %d", generateCalls)
	}

	tokPath := filepath.Join(cfg.SecretsDir, "sonar-token.txt")
	rawTok, err := os.ReadFile(tokPath)
	if err != nil {
		t.Fatalf("read sonar-token.txt: %v", err)
	}
	if strings.TrimSpace(string(rawTok)) != "squ_real_generated_token_123" {
		t.Fatalf("unexpected sonar-token.txt content: %q", string(rawTok))
	}
	info, err := os.Stat(tokPath)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("expected 0600 on sonar-token.txt, got %v err=%v", info.Mode().Perm(), err)
	}
	sonarTokSec, ok := r.getSecret("mca-system", "mca-sonar-token")
	if !ok || sonarTokSec.Data["token"] != "squ_real_generated_token_123" {
		t.Fatalf("unexpected mca-sonar-token secret: %+v", sonarTokSec)
	}

	// Idempotence : le jeton local déjà présent et valide n'est pas régénéré.
	if err := initSonarQube(context.Background(), cfg, r, &stdout); err != nil {
		t.Fatalf("initSonarQube idempotent: %v", err)
	}
	if generateCalls != 1 {
		t.Fatalf("expected existing valid sonar token to be reused, generateCalls=%d", generateCalls)
	}

	// Cas d'échec : aucune valeur factice ne doit être écrite si /api/user_tokens/generate échoue.
	if err := os.Remove(tokPath); err != nil {
		t.Fatal(err)
	}
	rFail := newFakeInstallRunner()
	rFail.onCurl = func(args []string) (string, string, error) {
		urlArg := args[len(args)-1]
		switch {
		case strings.Contains(urlArg, "/api/system/status"):
			return "{\"status\":\"UP\"}\n200\n", "", nil
		case strings.Contains(urlArg, "/api/authentication/validate"):
			return "{\"valid\":true}\n200\n", "", nil
		case strings.Contains(urlArg, "/api/user_tokens/generate"):
			return "{\"errors\":[{\"msg\":\"boom\"}]}\n500\n", "", nil
		default:
			return "{}\n200\n", "", nil
		}
	}
	if err := initSonarQube(context.Background(), cfg, rFail, nil); err == nil {
		t.Fatalf("expected explicit error when /api/user_tokens/generate fails")
	}
	if _, err := os.Stat(tokPath); !os.IsNotExist(err) {
		t.Fatalf("sonar-token.txt must NOT be written on generation failure")
	}
	if _, ok := rFail.getSecret("mca-system", "mca-sonar-token"); ok {
		t.Fatalf("mca-sonar-token secret must NOT be created on generation failure")
	}
}

func TestEnsureForgejoTokenRotatesWhenOrgScopeMissing(t *testing.T) {
	root := setupFixtureRepo(t)
	cfg := newTestDay0Config(t, root)
	r := newFakeInstallRunner()

	// Pré-installer deux secrets existants dans le faux cluster.
	if err := applyKubeSecretData(context.Background(), cfg, r, "mca-system", "renovate-forgejo-token", nil, map[string]string{
		"token": "old-renovate-token",
	}); err != nil {
		t.Fatalf("seed renovate secret: %v", err)
	}
	if err := applyKubeSecretData(context.Background(), cfg, r, "mca-system", "mca-forgejo-token", nil, map[string]string{
		"token": "old-controller-token",
	}); err != nil {
		t.Fatalf("seed controller secret: %v", err)
	}

	deleteCount := map[string]int{}
	postCount := map[string]int{}
	postScopes := map[string][]string{}
	orgsChecks := 0

	r.onCurl = func(args []string) (string, string, error) {
		urlArg := args[len(args)-1]
		method := "GET"
		bodyArg := ""
		for i := 0; i+1 < len(args); i++ {
			if args[i] == "-X" {
				method = args[i+1]
			}
			if args[i] == "-d" {
				bodyArg = args[i+1]
			}
		}
		if strings.HasSuffix(urlArg, "/api/v1/user") {
			return "{\"login\":\"ok\"}\n200\n", "", nil
		}
		if strings.HasSuffix(urlArg, "/api/v1/user/orgs") {
			orgsChecks++
			return "{\"message\":\"forbidden\"}\n403\n", "", nil
		}
		if method == "DELETE" && strings.Contains(urlArg, "/tokens/") {
			name := urlArg[strings.LastIndex(urlArg, "/")+1:]
			deleteCount[name]++
			return "\n204\n", "", nil
		}
		if method == "POST" && strings.HasSuffix(urlArg, "/tokens") {
			var req forgejoTokenReq
			if err := json.Unmarshal([]byte(bodyArg), &req); err != nil {
				t.Fatalf("invalid token payload %q: %v", bodyArg, err)
			}
			postCount[req.Name]++
			postScopes[req.Name] = req.Scopes
			return fmt.Sprintf("{\"sha1\":\"rotated-%s-sha1\"}\n201\n", req.Name), "", nil
		}
		return "{}\n200\n", "", nil
	}

	// 1. Jeton demandant read:organization mais répondant 403 sur /api/v1/user/orgs -> doit être recréé.
	if err := ensureForgejoToken(context.Background(), cfg, r,
		cfg.RenovateUser, "pw-ren",
		"write:repository,write:issue,read:user,read:organization",
		"mca-system", "renovate-forgejo-token", "token", "renovate",
	); err != nil {
		t.Fatalf("ensureForgejoToken renovate rotate: %v", err)
	}
	if orgsChecks != 1 {
		t.Fatalf("expected 1 GET /api/v1/user/orgs check, got %d", orgsChecks)
	}
	if deleteCount["renovate"] != 1 || postCount["renovate"] != 1 {
		t.Fatalf("expected DELETE=1 POST=1 for renovate, got DELETE=%d POST=%d", deleteCount["renovate"], postCount["renovate"])
	}
	if !slices.Contains(postScopes["renovate"], "read:organization") {
		t.Fatalf("rotated renovate token missing read:organization scope: %v", postScopes["renovate"])
	}
	renSec, ok := r.getSecret("mca-system", "renovate-forgejo-token")
	if !ok || renSec.Data["token"] != "rotated-renovate-sha1" {
		t.Fatalf("expected updated renovate secret, got ok=%v data=%v", ok, renSec.Data)
	}

	// 2. Jeton NE demandant PAS read:organization -> doit être conservé même si /api/v1/user/orgs répond 403.
	if err := ensureForgejoToken(context.Background(), cfg, r,
		cfg.ControllerUser, "pw-ctrl",
		"write:repository,write:issue,write:package,read:user",
		"mca-system", "mca-forgejo-token", "token", "mca_controller",
	); err != nil {
		t.Fatalf("ensureForgejoToken controller keep: %v", err)
	}
	if orgsChecks != 1 {
		t.Fatalf("controller token without read:organization should not query /api/v1/user/orgs (checks=%d)", orgsChecks)
	}
	if deleteCount["mca_controller"] != 0 || postCount["mca_controller"] != 0 {
		t.Fatalf("controller token rotated unexpectedly: DELETE=%d POST=%d", deleteCount["mca_controller"], postCount["mca_controller"])
	}
	ctrlSec, ok := r.getSecret("mca-system", "mca-forgejo-token")
	if !ok || ctrlSec.Data["token"] != "old-controller-token" {
		t.Fatalf("controller secret changed unexpectedly: ok=%v data=%v", ok, ctrlSec.Data)
	}
}
