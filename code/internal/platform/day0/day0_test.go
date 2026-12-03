package day0

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"
)

func writeExecutable(t *testing.T, dir, name, body string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatalf("write stub %s: %v", name, err)
	}
	return p
}

func setupFixtureRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, sub := range []string{
		"config",
		".local/secrets",
		".local/state",
		".local/offline-images",
		"code/gitops/infra-gitops/mca/services/templates",
		"code/gitops/infra-gitops/sonarqube/resources",
	} {
		if err := os.MkdirAll(filepath.Join(root, sub), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", sub, err)
		}
	}
	mcaEnv := `CLUSTER_NAME="mca-from-envfile"
OMLX_BASE_URL="http://192.168.64.1:8080/v1"
OMLX_CODE_MODEL="qwen-code"
OMLX_UI_MODEL="qwen-ui"
MAX_FIX_ATTEMPTS=4
`
	if err := os.WriteFile(filepath.Join(root, "config", "mca.env"), []byte(mcaEnv), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "config", "forgejo-values.yaml"), []byte("replicaCount: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	projectsYAML := `projects:
  - name: demo-app
    repo: ci-admin/demo-app
    gitops:
      production_namespace: demo-app-prod
      workload: demo-app
      port: 3000
    quality:
      sonar:
        enabled: true
`
	if err := os.WriteFile(filepath.Join(root, "config", "projects.yaml"), []byte(projectsYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".local", "secrets", "mca.secrets.env"),
		[]byte("FORGEJO_ADMIN_PASSWORD=\"SecretFromFile\"\nSONAR_ADMIN_PASSWORD=\"SonarSecret\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "code", "gitops", "infra-gitops", "mca", "services", "templates", "base.yaml"),
		[]byte("# base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	qualityGateFixture := "apiVersion: batch/v1\nkind: Job\nmetadata:\n  name: sonar-quality-gate\nspec:\n  template:\n    spec:\n      containers:\n        - name: apply-gate\n          image: __MCA_SONAR_GATE_IMAGE__\n"
	if err := os.WriteFile(filepath.Join(root, "code", "gitops", "infra-gitops", "sonarqube", "resources", "quality-gate.yaml"),
		[]byte(qualityGateFixture), 0o644); err != nil {
		t.Fatal(err)
	}
	versionsLock := strings.Join([]string{
		"LOCALIMAGE\tcontroller\tdocker.io/local/mca-controller:src-1111111111111111",
		"LOCALIMAGE\tci-tools\tdocker.io/local/mca-ci-tools:src-2222222222222222",
		"LOCALIMAGE\trepair-node\tdocker.io/local/mca-repair-node:src-3333333333333333",
		"LOCALIMAGE\tsonar-scanner\tdocker.io/local/sonar-scanner-cli:src-4444444444444444",
		"LOCALIMAGE\tcontroller-go\tdocker.io/local/mca-controller-go:src-aaaa1111aaaa1111",
		"LOCALIMAGE\tci-tools-go\tdocker.io/local/mca-ci-tools-go:src-bbbb2222bbbb2222",
		"LOCALIMAGE\tworker-go\tdocker.io/local/mca-worker-go:src-cccc3333cccc3333",
		"LOCALIMAGE\tui-worker-go\tdocker.io/local/mca-ui-worker-go:src-dddd4444dddd4444",
		"LOCALIMAGE\tsonar-scanner-go\tdocker.io/local/mca-sonar-scanner-go:src-eeee5555eeee5555",
		"LOCALIMAGE\trenovate-go\tdocker.io/local/mca-renovate-go:src-ffff6666ffff6666",
		"LOCALIMAGE\trestore-go\tdocker.io/local/mca-restore-go:src-7777888877778888",
		"LOCALIMAGE\tsonar-gate-go\tdocker.io/local/mca-sonar-gate-go:src-9999000099990000",
	}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(root, ".local", "offline-images", "versions.lock"), []byte(versionsLock), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// ==============================================================================
// C-112 : CLI, aide, usage code 2, MCA_SOURCE_ONLY, priorités env, contexte kube et --cache-dir
// ==============================================================================

func TestC112_CLIAndConfigPrecedence(t *testing.T) {
	root := setupFixtureRepo(t)

	// 1. --help renvoie 0 et affiche l'aide.
	var out, errBuf bytes.Buffer
	rc := RunDay0Context(context.Background(), []string{"--help"}, map[string]string{}, nil, nil, &out, &errBuf)
	if rc != 0 {
		t.Fatalf("--help rc=%d, want 0", rc)
	}
	if !strings.Contains(out.String(), "--verify") || !strings.Contains(out.String(), "--platform") {
		t.Fatalf("help text missing expected flags: %s", out.String())
	}

	// 2. Options inconnues / retirées / arguments manquants -> code 2.
	badCases := [][]string{
		{"--publish-governance"},
		{"--option-inexistante"},
		{"--add-project"},
		{"--resume-project", "demo-app"},
		{"--governance-diff", "only-one"},
		{"--governance-admin-check", "invalid"},
		{"--governance-status", "--invalid"},
		{"--platform", "windows-95"},
		{"--governance-align", "--cache-from"},
	}
	for _, args := range badCases {
		out.Reset()
		errBuf.Reset()
		rc := RunDay0Context(context.Background(), args, map[string]string{"MCA_PLATFORM_DIR": root}, nil, nil, &out, &errBuf)
		if rc != 2 {
			t.Errorf("args %v: rc=%d, want 2 (stderr=%q)", args, rc, errBuf.String())
		}
	}

	// 4. MCA_SOURCE_ONLY=1 ne déclenche aucun effet et renvoie 0.
	out.Reset()
	errBuf.Reset()
	rc = RunDay0Context(context.Background(), []string{}, map[string]string{
		"MCA_PLATFORM_DIR": root,
		"MCA_SOURCE_ONLY":  "1",
	}, nil, nil, &out, &errBuf)
	if rc != 0 || out.Len() != 0 {
		t.Fatalf("MCA_SOURCE_ONLY=1: rc=%d out=%q err=%q", rc, out.String(), errBuf.String())
	}

	// 5. Priorité environnement > config/mca.env > défauts, et SECRETS_FILE non lu pour --governance-diff.
	opts, err := ParseArgs([]string{"--root", root, "--verify"})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(opts, map[string]string{
		"HOME":         root,
		"CLUSTER_NAME": "env-override",
		"KUBE_CONTEXT": "env-override-context",
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ClusterName != "env-override" {
		t.Fatalf("ClusterName=%q, want env-override", cfg.ClusterName)
	}
	if cfg.MaxFixAttempts != 4 {
		t.Fatalf("MaxFixAttempts=%d, want 4 from mca.env", cfg.MaxFixAttempts)
	}
	if cfg.AdminPass != "SecretFromFile" {
		t.Fatalf("AdminPass=%q, want SecretFromFile", cfg.AdminPass)
	}
	if cfg.OMLXAllowCIDR != "192.168.64.1/32" {
		t.Fatalf("OMLXAllowCIDR=%q, want inferred 192.168.64.1/32", cfg.OMLXAllowCIDR)
	}
	kArgs := cfg.KubectlArgs("get", "pods")
	if len(kArgs) < 4 || kArgs[0] != "--context" || kArgs[1] != "env-override-context" || kArgs[2] != "--cache-dir" || !strings.Contains(kArgs[3], "mca-kubecache-env-override") {
		t.Fatalf("unexpected KubectlArgs: %v", kArgs)
	}


}

func TestC112_KubeContextNormalizeAndForget(t *testing.T) {
	stubDir := t.TempDir()
	stateFile := filepath.Join(stubDir, "kube-state.txt")
	logFile := filepath.Join(stubDir, "kubectl.log")

	// Stub kubectl gérant current-context, get-contexts, set-context, delete-context, use-context, unset.
	writeExecutable(t, stubDir, "kubectl", fmt.Sprintf(`
echo "$*" >> %q
STATE=%q
read_cur() { grep '^CURRENT=' "$STATE" 2>/dev/null | head -1 | cut -d= -f2-; }
has_ctx() { grep -Fx "CTX=$1" "$STATE" >/dev/null 2>&1; }
case "$1 $2" in
  "config current-context")
    CUR="$(read_cur)"
    [ -n "$CUR" ] || exit 1
    echo "$CUR"
    ;;
  "config get-contexts")
    grep '^CTX=' "$STATE" 2>/dev/null | cut -d= -f2-
    ;;
  "config set-context")
    has_ctx "$3" || echo "CTX=$3" >> "$STATE"
    ;;
  "config delete-context")
    grep -Fxv "CTX=$3" "$STATE" > "$STATE.tmp" 2>/dev/null || true
    mv "$STATE.tmp" "$STATE"
    ;;
  "config delete-cluster")
    grep -Fxv "CLUSTER=$3" "$STATE" > "$STATE.tmp" 2>/dev/null || true
    mv "$STATE.tmp" "$STATE"
    ;;
  "config delete-user")
    grep -Fxv "USER=$3" "$STATE" > "$STATE.tmp" 2>/dev/null || true
    mv "$STATE.tmp" "$STATE"
    ;;
  "config use-context")
    grep -v '^CURRENT=' "$STATE" > "$STATE.tmp" 2>/dev/null || true
    echo "CURRENT=$3" >> "$STATE.tmp"
    mv "$STATE.tmp" "$STATE"
    ;;
  "config unset")
    if [ "$3" = "current-context" ]; then
      grep -v '^CURRENT=' "$STATE" > "$STATE.tmp" 2>/dev/null || true
      mv "$STATE.tmp" "$STATE"
    fi
    ;;
esac
`, logFile, stateFile))

	t.Setenv("PATH", stubDir+":"+os.Getenv("PATH"))
	cfg := &Config{
		Platform:    PlatformMacOSKiac,
		ClusterName: "x",
		KiacContext: "kiac-x",
		KubeContext: "mca-cluster-context",
	}
	runner := &ExecRunner{}
	ctx := context.Background()

	// Cas 1 : kiac-x est courant -> renommé en mca-cluster-context et devient courant.
	_ = os.WriteFile(stateFile, []byte("CURRENT=kiac-x\nCTX=kiac-x\nCTX=perso\nCLUSTER=kiac-x\nUSER=kiac-x\n"), 0o644)
	if err := NormalizeContext(ctx, cfg, runner); err != nil {
		t.Fatal(err)
	}
	st, _ := os.ReadFile(stateFile)
	s := string(st)
	if !strings.Contains(s, "CURRENT=mca-cluster-context\n") || !strings.Contains(s, "CTX=mca-cluster-context\n") || strings.Contains(s, "CTX=kiac-x\n") {
		t.Fatalf("unexpected kube state after normalize: %s", s)
	}

	// Cas 2 : un autre contexte courant ("perso") n'est jamais écrasé.
	_ = os.WriteFile(stateFile, []byte("CURRENT=perso\nCTX=kiac-x\nCTX=perso\n"), 0o644)
	if err := NormalizeContext(ctx, cfg, runner); err != nil {
		t.Fatal(err)
	}
	st, _ = os.ReadFile(stateFile)
	if !strings.Contains(string(st), "CURRENT=perso\n") {
		t.Fatalf("user context 'perso' was overwritten: %s", string(st))
	}

	// Cas 3 : ForgetContext enlève la plateforme et current-context si pointait sur elle, sans toucher à perso.
	_ = os.WriteFile(stateFile, []byte("CURRENT=mca-cluster-context\nCTX=mca-cluster-context\nCTX=perso\nCLUSTER=kiac-x\nCLUSTER=perso-c\nUSER=kiac-x\n"), 0o644)
	ForgetContext(ctx, cfg, runner)
	st, _ = os.ReadFile(stateFile)
	s = string(st)
	if strings.Contains(s, "CURRENT=") || strings.Contains(s, "CTX=mca-cluster-context") || strings.Contains(s, "CLUSTER=kiac-x") || !strings.Contains(s, "CTX=perso\n") || !strings.Contains(s, "CLUSTER=perso-c\n") {
		t.Fatalf("unexpected state after ForgetContext: %s", s)
	}

	// Cas 4 : ForgetContext ne touche pas à CURRENT=perso.
	_ = os.WriteFile(stateFile, []byte("CURRENT=perso\nCTX=mca-cluster-context\nCTX=perso\n"), 0o644)
	ForgetContext(ctx, cfg, runner)
	st, _ = os.ReadFile(stateFile)
	if !strings.Contains(string(st), "CURRENT=perso\n") {
		t.Fatalf("ForgetContext touched unrelated current-context: %s", string(st))
	}
}

// ==============================================================================
// C-113 & linux-k3s : rendu manifestes, NetworkPolicy, netpol-gate, images Go, validation contrats
// ==============================================================================

func validateYAMLStream(t *testing.T, content string) []map[string]any {
	t.Helper()
	dec := yaml.NewDecoder(strings.NewReader(content))
	var docs []map[string]any
	for {
		var doc map[string]any
		err := dec.Decode(&doc)
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			t.Fatalf("invalid YAML: %v\n---\n%s", err, content)
		}
		if len(doc) > 0 {
			docs = append(docs, doc)
		}
	}
	if len(docs) == 0 {
		t.Fatalf("expected at least one YAML document")
	}
	return docs
}

func TestC113_RenderLinuxK3sNetworkPolicyAndGoImages(t *testing.T) {
	root := setupFixtureRepo(t)
	opts, err := ParseArgs([]string{"--platform", "linux-k3s", "--root", root})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(opts, map[string]string{
		"HOME":           root,
		"LLM_BASE_URL":   "https://api.openai.com/v1",
		"LLM_CODE_MODEL": "gpt-5-nano",
		"LLM_UI_MODEL":   "gpt-5-nano",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.LoadLocalImageRefs(); err != nil {
		t.Fatalf("LoadLocalImageRefs: %v", err)
	}
	if !strings.Contains(cfg.Images.Controller, "local/mca-controller") ||
		!strings.Contains(cfg.Images.RepairNode, "local/mca-repair-node") ||
		!strings.Contains(cfg.Images.UIRunner, "local/mca-ui-worker-go") ||
		!strings.Contains(cfg.Images.Renovate, "local/mca-renovate-go") ||
		!strings.Contains(cfg.Images.Restore, "local/mca-restore-go") {
		t.Fatalf("expected MCA images for linux-k3s, got: %+v", cfg.Images)
	}

	// 1. NetworkPolicy workers linux-k3s : autorise API OpenAI externe (443) et bloque plages privées / API K8s.
	netpol, err := RenderWorkerNetworkPolicies(cfg, "10.42.0.0/16")
	if err != nil {
		t.Fatalf("RenderWorkerNetworkPolicies: %v", err)
	}
	docs := validateYAMLStream(t, netpol)
	if len(docs) != 4 {
		t.Fatalf("expected 4 NetworkPolicy docs, got %d", len(docs))
	}
	if !strings.Contains(netpol, "name: default-deny") ||
		!strings.Contains(netpol, "name: workers-common-egress") ||
		!strings.Contains(netpol, "https://api.openai.com/v1") ||
		!strings.Contains(netpol, "except: [10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 169.254.0.0/16, 100.64.0.0/10, 10.42.0.0/16]") ||
		!strings.Contains(netpol, "port: 443, protocol: TCP") ||
		!strings.Contains(netpol, "port: 8000, protocol: TCP") {
		t.Fatalf("unexpected linux-k3s NetworkPolicy:\n%s", netpol)
	}
	if strings.Contains(netpol, "port: 6443") {
		t.Fatalf("workers NetworkPolicy must never allow K8s API port 6443:\n%s", netpol)
	}

	// Cas 2 : API LLM sur IP explicite -> CIDR exact autorisé avec except 10.43.0.1/32.
	cfgIP := *cfg
	cfgIP.LLMBaseURL = "http://198.51.100.10:8080/v1"
	cfgIP.LLMAllowCIDR = "198.51.100.10/32"
	netpolIP, err := RenderWorkerNetworkPolicies(&cfgIP, "10.42.0.0/16")
	if err != nil {
		t.Fatalf("RenderWorkerNetworkPolicies IP: %v", err)
	}
	validateYAMLStream(t, netpolIP)
	if !strings.Contains(netpolIP, `"198.51.100.10/32"`) || !strings.Contains(netpolIP, "except: [10.43.0.1/32]") || !strings.Contains(netpolIP, "port: 8080") {
		t.Fatalf("unexpected IP-based NetworkPolicy:\n%s", netpolIP)
	}

	// Cas 3 : refus si LLM_ALLOW_CIDR pointe sur l'API Kubernetes.
	cfgBad := *cfg
	cfgBad.LLMAllowCIDR = "10.43.0.1/32"
	if _, err := RenderWorkerNetworkPolicies(&cfgBad, "10.42.0.0/16"); err == nil {
		t.Fatalf("expected error when LLM_ALLOW_CIDR targets K8s API 10.43.0.1/32")
	}

	// 2. Job preflight LLM : initContainer netpol-gate + commande Go mca-llm-preflight + images Go (sans python3).
	preflightJob := RenderLLMPreflightJob(cfg)
	validateYAMLStream(t, preflightJob)
	if !strings.Contains(preflightJob, "name: netpol-gate") ||
		!strings.Contains(preflightJob, `command: ["/usr/local/bin/mca-netpol-gate"]`) ||
		!strings.Contains(preflightJob, `command: ["/usr/local/bin/mca-llm-preflight"]`) ||
		!strings.Contains(preflightJob, "local/mca-controller") ||
		!strings.Contains(preflightJob, "local/mca-repair-node") ||
		!strings.Contains(preflightJob, "automountServiceAccountToken: false") ||
		strings.Contains(preflightJob, "python3") {
		t.Fatalf("unexpected preflight Job:\n%s", preflightJob)
	}

	// 3. Arbre de gouvernance et valeurs publiées + valeurs plateforme.
	treeDst := filepath.Join(t.TempDir(), "infra-out")
	if err := RenderGovernanceTree(cfg, treeDst, "10.42.0.0/16"); err != nil {
		t.Fatalf("RenderGovernanceTree: %v", err)
	}
	pubBytes, err := os.ReadFile(filepath.Join(treeDst, "mca/services/values-published.yaml"))
	if err != nil {
		t.Fatalf("values-published.yaml missing: %v", err)
	}
	validateYAMLStream(t, string(pubBytes))
	if !strings.Contains(string(pubBytes), "local/mca-controller") {
		t.Fatalf("values-published.yaml missing Go controller image:\n%s", string(pubBytes))
	}
	if _, err := os.Stat(filepath.Join(treeDst, "mca/services/templates/networkpolicies-linux-k3s.yaml")); err != nil {
		t.Fatalf("expected networkpolicies-linux-k3s.yaml in linux-k3s governance tree")
	}

	// 4. Validation contrat projects.yaml via core.ValidateContractBlocks.
	projs, err := LoadAndValidateProjects(cfg.ProjectsConfigFile)
	if err != nil || len(projs) != 1 || projs[0].Name != "demo-app" {
		t.Fatalf("LoadAndValidateProjects: projs=%+v err=%v", projs, err)
	}
	badYAML := []byte("projects:\n  - name: bad\n    repo: ci-admin/bad\n    policy:\n      mode: yolo\n")
	if _, err := ParseAndValidateProjects(badYAML); err == nil {
		t.Fatalf("expected contract validation error for invalid policy.mode")
	}
}

func TestC113_InstallFinalizeAndReconcileWithStubs(t *testing.T) {
	root := setupFixtureRepo(t)
	t.Setenv("MCA_PLATFORM_DIR", root)
	if err := copyFile(filepath.Join("..", "..", "..", "..", "config", "projects.yaml"), filepath.Join(root, "config", "projects.yaml")); err != nil {
		t.Fatal(err)
	}
	demoDir := filepath.Join(root, "code", "demo-app")
	if err := os.MkdirAll(demoDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(demoDir, "README.md"), []byte("projet de démonstration du banc\n"), 0644); err != nil {
		t.Fatal(err)
	}
	stubDir := t.TempDir()
	logFile := filepath.Join(stubDir, "calls.log")

	writeExecutable(t, stubDir, "tmutil", "exit 0")
	writeExecutable(t, stubDir, "osascript", "exit 1")
	writeExecutable(t, stubDir, "dscacheutil", "exit 1")
	writeExecutable(t, stubDir, "sudo", "exit 1")
	writeExecutable(t, stubDir, "helm", fmt.Sprintf(`
echo "helm $*" >> %q
exit 0
`, logFile))
	writeExecutable(t, stubDir, "k3s", `
case "$*" in
  *"images push --local --plain-http"*) exit 0 ;;
  *) exit 1 ;;
esac
`)

	writeExecutable(t, stubDir, "git", fmt.Sprintf(`
echo "git $*" >> %q
case "$*" in
  *"rev-parse --short"*) echo "1234567" ;;
  *"rev-parse"*) echo "aaaaaaa1111111111111111111111111111111aa" ;;
  *"diff --name-only"*) ;;
esac
exit 0
`, logFile))

	writeExecutable(t, stubDir, "kubectl", fmt.Sprintf(`
echo "kubectl $*" >> %q
case "$*" in
  *"config get-contexts -o name"*) echo "default" ;;
  *"get service traefik"*"spec.clusterIP"*) echo "10.96.0.10" ;;
  *"get nodes -o jsonpath={.items[*].metadata.name}"*) echo "node-1" ;;
  *"get nodes --no-headers"*) echo "node-1 Ready control-plane 1d v1" ;;
  *"debug node/node-1"*) echo "/host: 2 GiB trimmed" ;;
  *"get nodes"*) echo "10.42.0.15" ;;
  *"get pod mca-pulltest-"*)
    if [ "$MCA_TEST_INSTALL_FAIL_CHECKS" = 1 ]; then
      echo '{"status":{"phase":"Failed"}}'
    else
      echo '{"status":{"phase":"Succeeded"}}'
    fi ;;
  *"get configmap mca-validated-projects"*) echo '["demo-app"]' ;;
  *"get configmap mca-recette-"*) exit 1 ;;
  *"get cronjob renovate -o json"*) echo '{"spec":{"jobTemplate":{"spec":{"template":{"spec":{"containers":[{"name":"renovate"}]}}}}}}' ;;
  *"get job renovate-preflight -o json"*) echo '{"metadata":{"uid":"job-11"},"status":{"succeeded":1,"conditions":[{"type":"Complete","status":"True"}]}}' ;;
  *"get pods -l job-name=renovate-preflight"*) echo '{"items":[{"metadata":{"ownerReferences":[{"uid":"job-11","controller":true}]},"status":{"phase":"Succeeded","containerStatuses":[{"state":{"terminated":{"exitCode":0}}}]}}]}' ;;
  *"get configmap mca-projects"*) cat "$MCA_PLATFORM_DIR/config/projects.yaml" ;;
  *"create secret generic"*) echo "apiVersion: v1\nkind: Secret\nmetadata:\n  name: stub" ;;
  *"get pod -l app.kubernetes.io/name=forgejo"*) echo "forgejo-0" ;;
  *"get secret mca-forgejo-token"*) printf 'ZmotdG9r' ;;
  *"get secret mca-api-token"*) printf 'YXBpLXRvaw==' ;;
  *"get secret mca-registry-token"*) printf 'cmVnLXRvaw==' ;;
  *"logs job/mca-netpol-test"*)
    if [ "$MCA_TEST_INSTALL_FAIL_CHECKS" = 1 ]; then echo "REACHABLE apiserver"; exit 0; fi
    printf 'BLOCKED apiserver\nBLOCKED forgejo\nBLOCKED argocd\nBLOCKED woodpecker\nREACHABLE controller-health\nNO-TOKEN\n' ;;
  *"get job mca-llm-preflight -o json"*) echo '{"status":{"succeeded":1}}' ;;
  *"logs job/mca-llm-preflight"*) echo "1. liste des modèles : ok" ;;
  *"exec deploy/mca-controller -- sh -c"*"/api/state"*)
    printf '{"status":"ok","signature_key":true,"woodpecker_token":true}\n{"halted":{}}\n7200\n60\n' ;;
  *"exec deploy/mca-controller -- sh -c"*"/api/admin/resume-project"*)
    echo '{"resumed":"demo-app"}' ;;
  *"apply -f -"*) cat >/dev/null ;;
esac
exit 0
`, logFile))

	writeExecutable(t, stubDir, "curl", fmt.Sprintf(`
echo "curl $*" >> %q
case "$*" in
  *"/api/healthz"*) printf '{"status":"pass"}\n200\n' ;;
  *"/api/v1/users/"*"/tokens"*) printf '{"sha1":"fj-test-tok"}\n201\n' ;;
  *"/api/v1/user/applications/oauth2"*) printf '{"client_id":"wp-cid","client_secret":"wp-csec"}\n201\n' ;;
  *"/api/system/status"*) printf '{"status":"UP"}\n200\n' ;;
  *"/api/authentication/validate"*) printf '{"valid":true}\n200\n' ;;
  *"/api/user_tokens/generate"*) printf '{"token":"squ-test-tok"}\n200\n' ;;
  *"/api/user"*) printf '{"login":"ci-admin"}\n200\n' ;;
  *"/api/signature/public-key"*) printf -- '-----BEGIN PUBLIC KEY-----\nMCow\n-----END PUBLIC KEY-----\n200\n' ;;
  *"/hooks"*) printf '[{"config":{"url":"http://woodpecker.mca.local/hook"}}]\n200\n' ;;
  *"/api/v1/repos/ci-admin/platform-values/collaborators/"*"/permission"*) printf '{"permission":"read"}\n200\n' ;;
  *"-X PUT"*"/collaborators/"*) printf '\n204\n' ;;
  *"/branches/main"*) printf '{}\n404\n' ;;
  *"/api/v1/repos/ci-admin/platform-values"*) printf '{"private":true}\n200\n' ;;
  *"-X GET"*"/labels?"*) printf '[]\n200\n' ;;
  *"-X POST"*"/labels"*) printf '{}\n201\n' ;;
  *"/api/repos/lookup/"*) printf '{"id":1,"active":true,"forge_remote_id":"1"}\n200\n' ;;
  *"/api/repos"*) printf '{"id":1}\n200\n' ;;
  *"/api/secrets/sonar_token"*) printf '{"name":"sonar_token"}\n200\n' ;;
  *"/api/secrets"*) printf '{"ok":true}\n200\n' ;;
  *"/api/v1/repos/ci-admin/"*) printf '{"id":1}\n200\n' ;;
  *) printf '{}\n200\n' ;;
esac
exit 0
`, logFile))

	if err := os.MkdirAll(filepath.Join(root, ".omlx"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".omlx", "api_key"), []byte("test-llm-key\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("PATH", stubDir+":"+os.Getenv("PATH"))
	baseEnv := map[string]string{
		"HOME":                    root,
		"MCA_PLATFORM_DIR":     root,
		"LLM_BASE_URL":            "https://api.openai.com/v1",
		"LLM_CODE_MODEL":          "gpt-5-nano",
		"LLM_UI_MODEL":            "gpt-5-nano",
		"TRAEFIK_LB_IP":           "10.0.0.10",
		"PLATEFORME_PAS_SECONDES": "0",
	}

	// 1. Install sans token Woodpecker -> installe Argo CD + mca-root + NetworkPolicy linux-k3s, laisse finalize en attente.
	var out, errBuf bytes.Buffer
	rc := RunDay0Context(context.Background(), []string{"--platform", "linux-k3s"}, baseEnv, &ExecRunner{}, nil, &out, &errBuf)
	if rc != 0 {
		t.Fatalf("install rc=%d stderr=%s stdout=%s", rc, errBuf.String(), out.String())
	}
	if !strings.Contains(out.String(), "NetworkPolicy workers linux-k3s") || !strings.Contains(out.String(), "en attente du token Woodpecker") {
		t.Fatalf("install output missing expected statuses:\n%s", out.String())
	}

	t.Run("installation attend les hôtes système", func(t *testing.T) {
		for _, mode := range []string{"mise à jour", "délai dépassé", "fichier illisible"} {
			t.Run(mode, func(t *testing.T) {
				hosts := filepath.Join(t.TempDir(), "system-hosts")
				if mode != "fichier illisible" {
					writeVerifyFamilyFile(t, hosts, []byte("127.0.0.1 localhost\n"))
				}
				env := maps.Clone(baseEnv)
				env["MCA_MAC_HOSTS_FILE"] = hosts
				var stdout, stderr bytes.Buffer
				output := &installHostsWitness{Buffer: &stdout, onWait: func() {
					if mode == "mise à jour" {
						writeVerifyFamilyFile(t, hosts, []byte("10.0.0.10 forgejo.mca.local woodpecker.mca.local sonarqube.mca.local argocd.mca.local\n"))
					}
				}}
				rc := RunDay0Context(context.Background(), []string{"--platform", "linux-k3s"}, env, &ExecRunner{}, nil, output, &stderr)
				phase2 := strings.Contains(stdout.String(), "Phase 2")
				forgejo := strings.Contains(stdout.String(), "=== Forgejo ===")
				switch mode {
				case "mise à jour":
					if rc != 0 || !output.waited || !phase2 {
						t.Errorf("installation après mise à jour : rc=%d attente=%t phase2=%t %s", rc, output.waited, phase2, &stderr)
					}
				case "délai dépassé":
					if rc != 1 || !output.waited || forgejo || !strings.Contains(stderr.String(), "non mis à jour") {
						t.Errorf("installation après expiration : rc=%d attente=%t forgejo=%t %s", rc, output.waited, forgejo, &stderr)
					}
				case "fichier illisible":
					if rc != 1 || output.waited || forgejo || !strings.Contains(stderr.String(), "non mis à jour") {
						t.Errorf("installation avec fichier illisible : rc=%d attente=%t forgejo=%t %s", rc, output.waited, forgejo, &stderr)
					}
				}
			})
		}
	})

	t.Run("contrôles en échec avant finalisation", func(t *testing.T) {
		t.Setenv("MCA_TEST_INSTALL_FAIL_CHECKS", "1")
		var stdout, stderr bytes.Buffer
		rc := RunDay0Context(context.Background(), []string{"--platform", "linux-k3s"}, baseEnv, &ExecRunner{}, nil, &stdout, &stderr)
		report := stdout.String()
		registry := strings.Index(report, "=== Registre : push puis pull")
		isolation := strings.Index(report, "=== Isolation réseau")
		finalize := strings.Index(report, "=== Phase 2")
		if rc != 1 || registry < 0 || isolation < registry || finalize < isolation ||
			!strings.Contains(report, "pull depuis le registre local en échec") ||
			!strings.Contains(report, "isolation réseau des workers non conforme") ||
			!strings.Contains(report, "en attente du token Woodpecker") {
			t.Errorf("ordre des contrôles ou récapitulatif : rc=%d\n%s\n%s", rc, report, &stderr)
		}
	})

	// 2. --finalize-check sans token -> code 1.
	out.Reset()
	errBuf.Reset()
	rc = RunDay0Context(context.Background(), []string{"--platform", "linux-k3s", "--finalize-check"}, baseEnv, &ExecRunner{}, nil, &out, &errBuf)
	if rc != 1 {
		t.Fatalf("--finalize-check without token rc=%d, want 1", rc)
	}

	// 3. Poser token Woodpecker + token Sonar -> --finalize réussit (0) puis --finalize-check renvoie 0.
	_ = os.WriteFile(filepath.Join(root, ".local", "secrets", "woodpecker-token.txt"), []byte("wp-tok-123\n"), 0o600)
	_ = os.WriteFile(filepath.Join(root, ".local", "secrets", "sonar-token.txt"), []byte("sonar-tok-123\n"), 0o600)

	out.Reset()
	errBuf.Reset()
	rc = RunDay0Context(context.Background(), []string{"--platform", "linux-k3s", "--finalize"}, baseEnv, &ExecRunner{}, nil, &out, &errBuf)
	if rc != 0 {
		t.Fatalf("--finalize rc=%d stderr=%s stdout=%s", rc, errBuf.String(), out.String())
	}
	rc = RunDay0Context(context.Background(), []string{"--platform", "linux-k3s", "--finalize-check"}, baseEnv, &ExecRunner{}, nil, &out, &errBuf)
	if rc != 0 {
		t.Fatalf("--finalize-check after finalize rc=%d, want 0", rc)
	}

	// 4. --add-project demo-app -> 0 ; --add-project inexistant -> 1.
	out.Reset()
	errBuf.Reset()
	rc = RunDay0Context(context.Background(), []string{"--platform", "linux-k3s", "--add-project", "demo-app"}, baseEnv, &ExecRunner{}, nil, &out, &errBuf)
	if rc != 0 {
		t.Fatalf("--add-project demo-app rc=%d stderr=%s", rc, errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	rc = RunDay0Context(context.Background(), []string{"--platform", "linux-k3s", "--add-project", "inexistant"}, baseEnv, &ExecRunner{}, nil, &out, &errBuf)
	if rc != 1 {
		t.Fatalf("--add-project inexistant rc=%d, want 1", rc)
	}

	// 5. --resume-project appelle mca-controller pod resume-project.
	out.Reset()
	errBuf.Reset()
	rc = RunDay0Context(context.Background(), []string{"--platform", "linux-k3s", "--resume-project", "demo-app", "fix ok"}, baseEnv, &ExecRunner{}, nil, &out, &errBuf)
	if rc != 0 {
		t.Fatalf("--resume-project rc=%d stderr=%s", rc, errBuf.String())
	}
	calls, _ := os.ReadFile(logFile)
	if !strings.Contains(string(calls), "/api/state") ||
		!strings.Contains(string(calls), "/api/admin/resume-project") {
		t.Fatalf("expected C-124 sh -c controller wget calls in log:\n%s", string(calls))
	}
}

// ==============================================================================
// C-114 : --verify distinguant 0 (succès), 1 (échec), 3 (seul LLM/oMLX indisponible)
// ==============================================================================

func runVerifyScenario(t *testing.T, llmMode string, opsJSON string) (int, string, string) {
	t.Helper()
	fixture := newVerifyFamilyFixture(t)
	cfg := fixture.cfg
	toolsDir := t.TempDir()
	t.Setenv("PATH", toolsDir)
	for _, cmd := range strings.Fields("kiac container helm kubectl jq curl openssl shasum tar git ruby base64") {
		writeExecutable(t, toolsDir, cmd, "exit 1")
	}
	writeVerifyFamilyFile(t, cfg.ValuesFile, []byte("{}"))
	cfg.Env["OMLX_CODE_MODEL"] = "fixture-code"
	cfg.Env["OMLX_UI_MODEL"] = "fixture-ui"
	cfg.Env["SKIP_LLM_PREFLIGHT"] = "0"
	cfg.Env["OMLX_BASE_URL"] = "http://127.0.0.1:1/v1"
	writeVerifyFamilyFile(t, cfg.ProjectsConfigFile, []byte(`projects:
  - name: demo-app
    repo: ci-admin/demo-app
    gitops:
      production_namespace: demo-app-prod
      workload: demo-app
      port: 3000
    quality:
      sonar:
        enabled: true
`))
	fixture.runner.fn = func(tool string, args ...string) (string, string, error) {
		command := strings.Join(args, " ")
		switch tool {
		case "container":
			if command == "system status" {
				return familyOutput("running")
			}
		case "kubectl":
			switch {
			case strings.Contains(command, "mca-controller") && strings.Contains(command, "/api/state"):
				if strings.Contains(command, "/healthz") {
					return familyOutput(fmt.Sprintf("%s\n%d\n", opsJSON, time.Now().Unix()))
				}
				return familyOutput(strings.SplitN(opsJSON, "\n", 3)[1])
			case strings.Contains(command, "get secret mca-sonar-token"):
				if strings.Contains(command, "-o json ") || strings.HasSuffix(command, "-o json") {
					return familyOutput(`{"data":{"token":"c29uYXItZml4dHVyZQ=="}}`)
				}
				return familyOutput("c29uYXItZml4dHVyZQ==")
			case strings.Contains(command, "get job mca-llm-preflight -o json"):
				if llmMode != "ok" {
					return familyOutput(`{"status":{"failed":1}}`)
				}
				return familyOutput(`{"status":{"succeeded":1}}`)
			case strings.Contains(command, "logs job/mca-llm-preflight"):
				switch llmMode {
				case "unavailable", "host-reaches":
					return familyOutput("oMLX INDISPONIBLE : arrêté ou injoignable")
				case "bad-key":
					return familyOutput("oMLX INDISPONIBLE : clé refusée ou absente")
				case "model-missing":
					return familyOutput("2. modèle qwen-code: ABSENT")
				default:
					return familyOutput("1. liste des modèles : ok")
				}
			case strings.Contains(command, "get pods -l job-name=mca-llm-preflight"):
				if llmMode == "model-missing" {
					return familyOutput("1")
				}
				return familyOutput("3")
			case strings.Contains(command, "get deploy demo-app") && strings.Contains(command, ".image}"):
				return familyOutput("forgejo.mca.local/ci-admin/demo-app@sha256:1234567890abcdef")
			case strings.Contains(command, "get deploy demo-app") && strings.Contains(command, ".readyReplicas}"):
				return familyOutput("1")
			}
		case "curl":
			switch {
			case strings.Contains(command, "/repos/ci-admin/demo-app/branch_protections/main"):
				return familyOutput("{\"enable_push\":false,\"enable_status_check\":true,\"status_check_contexts\":[\"mca/validated\"],\"block_on_outdated_branch\":true}\n200\n")
			case strings.Contains(command, "/api/system/status"):
				return familyOutput("{\"status\":\"UP\"}\n200\n")
			case strings.Contains(command, "/api/authentication/validate"):
				valid := strings.Contains(command, " -u sonar-fixture: ")
				return familyOutput(fmt.Sprintf("{\"valid\":%t}\n200\n", valid))
			case strings.Contains(command, "/api/secrets"):
				return familyOutput("[{\"name\":\"sonar_token\"}]\n200\n")
			case strings.Contains(command, "/models"):
				if llmMode == "host-reaches" {
					return familyOutput("200")
				}
				return familyOutput("000")
			}
		}
		return fixture.run(tool, args...)
	}
	var out, errBuf bytes.Buffer
	cfg.Env["INFRA_APPS"] = "mca-root"
	rc := RunDay0Context(context.Background(), []string{"--platform", "macos-kiac", "--root", cfg.RootDir, "--verify"},
		cfg.Env, fixture.runner, nil, &out, &errBuf)
	return rc, out.String(), errBuf.String()
}

func TestC114_VerifyExitCodes_0_1_3(t *testing.T) {
	goodOps := `{"status":"ok","signature_key":true,"woodpecker_token":true,"state_volume":{"used_pct":20,"state_json_bytes":4096,"free_mb":8000}}` + "\n" +
		fmt.Sprintf(`{"halted":{},"security_debt":{"demo-app":{"vulnerabilities":0,"quality_issues":0,"waiting_prs":[],"last_scan":"2026-11-25"}},"renovate":{"checked":%d,"alert":false,"osv_db":{"status":"current","version":"2026-11-23"}}}`, time.Now().Unix()) + "\n7200\n60"

	// Code 0 : tout passe.
	if rc, out, errStr := runVerifyScenario(t, "ok", goodOps); rc != 0 {
		t.Fatalf("verify ok: rc=%d, want 0\nout=%s\nerr=%s", rc, out, errStr)
	}

	// Code 3 : seul le préflight LLM/oMLX est indisponible (arrêté/injoignable des pods ET de l'hôte).
	if rc, out, errStr := runVerifyScenario(t, "unavailable", goodOps); rc != 3 {
		t.Fatalf("verify unavailable: rc=%d, want 3\nout=%s\nerr=%s", rc, out, errStr)
	}

	// Code 3 : clé LLM refusée ou absente.
	if rc, out, errStr := runVerifyScenario(t, "bad-key", goodOps); rc != 3 {
		t.Fatalf("verify bad-key: rc=%d, want 3\nout=%s\nerr=%s", rc, out, errStr)
	}

	// Code 1 : LLM répond à l'hôte mais pas aux pods -> défaut NetworkPolicy (jamais code 3).
	if rc, out, errStr := runVerifyScenario(t, "host-reaches", goodOps); rc != 1 {
		t.Fatalf("verify host-reaches: rc=%d, want 1\nout=%s\nerr=%s", rc, out, errStr)
	}

	// Code 1 : modèle absent (exitCode=1).
	if rc, out, errStr := runVerifyScenario(t, "model-missing", goodOps); rc != 1 {
		t.Fatalf("verify model-missing: rc=%d, want 1\nout=%s\nerr=%s", rc, out, errStr)
	}

	// Code 1 : contrôleur signale un projet arrêté (halted).
	haltedOps := `{"status":"ok","signature_key":true,"woodpecker_token":true}` + "\n" + `{"halted":{"demo-app":"rollback"}}` + "\n7200\n60"
	if rc, out, errStr := runVerifyScenario(t, "ok", haltedOps); rc != 1 {
		t.Fatalf("verify halted: rc=%d, want 1\nout=%s\nerr=%s", rc, out, errStr)
	}
}

// ==============================================================================
// C-115 : Gouvernance — statut, diff, suivi, bascule master/slave
// ==============================================================================

func TestC146_LoadLocalImageRefsMCA(t *testing.T) {
	root := setupFixtureRepo(t)
	lock := strings.Join([]string{
		"LOCALIMAGE\tcontroller\tdocker.io/local/mca-controller:src-1111",
		"LOCALIMAGE\tci-tools\tdocker.io/local/mca-ci-tools:src-2222",
		"LOCALIMAGE\trepair-node\tdocker.io/local/mca-repair-node:src-3333",
		"LOCALIMAGE\tsonar-scanner\tdocker.io/local/sonar-scanner-cli:src-4444",
		"LOCALIMAGE\tui-runner\tdocker.io/local/mca-ui-runner:src-5555",
		"LOCALIMAGE\trenovate\tdocker.io/local/mca-renovate:src-6666",
		"LOCALIMAGE\trestore\tdocker.io/local/mca-restore:src-7777",
		"LOCALIMAGE\tsonar-gate\tdocker.io/local/mca-sonar-gate:src-8888",
	}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(root, ".local", "offline-images", "versions.lock"), []byte(lock), 0o644); err != nil {
		t.Fatal(err)
	}
	opts, err := ParseArgs([]string{"--platform", "macos-kiac", "--root", root})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(opts, map[string]string{"HOME": root})
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.LoadLocalImageRefs(); err != nil {
		t.Fatalf("LoadLocalImageRefs: %v", err)
	}
	if cfg.Images.Controller != "docker.io/local/mca-controller:src-1111" ||
		cfg.Images.CITools != "docker.io/local/mca-ci-tools:src-2222" ||
		cfg.Images.RepairNode != "docker.io/local/mca-repair-node:src-3333" ||
		cfg.Images.SonarScanner != "docker.io/local/sonar-scanner-cli:src-4444" ||
		cfg.Images.UIRunner != "docker.io/local/mca-ui-runner:src-5555" ||
		cfg.Images.Renovate != "docker.io/local/mca-renovate:src-6666" ||
		cfg.Images.Restore != "docker.io/local/mca-restore:src-7777" ||
		cfg.Images.SonarGate != "docker.io/local/mca-sonar-gate:src-8888" {
		t.Fatalf("unexpected MCA image refs: %+v", cfg.Images)
	}
}

func TestC147_RenderGovernanceTreeAndValuesMCA(t *testing.T) {
	root := setupFixtureRepo(t)
	opts, err := ParseArgs([]string{"--platform", "macos-kiac", "--root", root})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(opts, map[string]string{"HOME": root})
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.LoadLocalImageRefs(); err != nil {
		t.Fatalf("LoadLocalImageRefs: %v", err)
	}
	dst := filepath.Join(t.TempDir(), "infra-out")
	if err := RenderGovernanceTree(cfg, dst, "10.42.0.0/16"); err != nil {
		t.Fatalf("RenderGovernanceTree: %v", err)
	}
	for _, rel := range []string{
		"mca/services/files/projects.yaml",
		"mca/services/values-published.yaml",
	} {
		if _, err := os.Stat(filepath.Join(dst, rel)); err != nil {
			t.Fatalf("missing rendered file %s: %v", rel, err)
		}
	}
	cfgGen := *cfg
	cfgGen.Images.Renovate = "ghcr.io/renovatebot/renovate:44.264.1"
	valsFromLock := RenderInfraRepoValues(&cfgGen)
	validateYAMLStream(t, valsFromLock)
	if !strings.Contains(valsFromLock, `renovate: "docker.io/local/mca-renovate-go:src-ffff6666ffff6666"`) {
		t.Fatalf("RenderInfraRepoValues should upgrade generic renovate image from versions.lock:\n%s", valsFromLock)
	}
	if err := os.Remove(filepath.Join(root, ".local", "offline-images", "versions.lock")); err != nil {
		t.Fatal(err)
	}
	refDir := filepath.Join(root, ".local", "bin", "mca")
	if err := os.MkdirAll(refDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(refDir, "renovate-image.ref"), []byte("local/mca-renovate:src-deadbeef00001111\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfgGen.Images.Renovate = ""
	valsFromRef := RenderInfraRepoValues(&cfgGen)
	validateYAMLStream(t, valsFromRef)
	if !strings.Contains(valsFromRef, `renovate: "local/mca-renovate:src-deadbeef00001111"`) {
		t.Fatalf("RenderInfraRepoValues should resolve renovate from renovate-image.ref:\n%s", valsFromRef)
	}
}

func TestRenderLLMPreflightJobAlwaysGo(t *testing.T) {
	cfg := &Config{RootDir: t.TempDir(), Platform: PlatformMacOSKiac, OMLXBaseURL: "http://192.168.64.1:8000/v1", OMLXCodeModel: "Qwen3.5-9B-MLX-4bit", OMLXUIModel: "Qwen3.5-9B-MLX-4bit"}
	cfg.Images.Controller = "docker.io/local/mca-controller:src-5aa9c5c4e593ac44"
	cfg.Images.RepairNode = "docker.io/local/mca-repair-node:src-c40a01053835d8b1"
	cfg.Images.CITools = "docker.io/local/mca-ci-tools:src-5ff87e700bb5d6ea"

	preflight := RenderLLMPreflightJob(cfg)
	validateYAMLStream(t, preflight)
	if !strings.Contains(preflight, "/usr/local/bin/mca-netpol-gate") ||
		!strings.Contains(preflight, `command: ["/usr/local/bin/mca-llm-preflight"]`) {
		t.Fatalf("unexpected preflight Job:\n%s", preflight)
	}
}

func TestRenderNetpolTestJobUsesMCACIStep(t *testing.T) {
	cfg := &Config{RootDir: t.TempDir(), Platform: PlatformMacOSKiac}
	cfg.Images.Controller = "docker.io/local/mca-controller:src-5aa9c5c4e593ac44"
	cfg.Images.CITools = "docker.io/local/mca-ci-tools:src-5ff87e700bb5d6ea"

	netpol := RenderNetpolTestJob(cfg)
	validateYAMLStream(t, netpol)
	for _, want := range []string{
		"name: mca-netpol-test",
		"namespace: mca-workers",
		"automountServiceAccountToken: false",
		`command: ["/usr/local/bin/mca-netpol-gate"]`,
		`command: ["/usr/local/bin/mca-ci-step", "netpol-probe"]`,
		"readOnlyRootFilesystem: true",
	} {
		if !strings.Contains(netpol, want) {
			t.Fatalf("RenderNetpolTestJob missing %q:\n%s", want, netpol)
		}
	}
	for _, forbidden := range []string{"bash", "curl", "GATE-WAIT", "args:"} {
		if strings.Contains(netpol, forbidden) {
			t.Fatalf("RenderNetpolTestJob must not contain %q:\n%s", forbidden, netpol)
		}
	}
}
