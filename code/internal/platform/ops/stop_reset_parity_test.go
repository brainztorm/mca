package ops

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

type fakeRepoMeta struct {
	Name        string `json:"name"`
	Private     bool   `json:"private"`
	Description string `json:"description"`
}

type fakeCommitItem struct {
	Commit struct {
		Committer struct {
			Date string `json:"date"`
		} `json:"committer"`
	} `json:"commit"`
}

type fakeDatedItem struct {
	CreatedAt string `json:"created_at"`
}

type fakeControllerTask struct {
	Repo    string `json:"repo"`
	PR      int    `json:"pr"`
	State   string `json:"state"`
	Created int64  `json:"created"`
}

type stopResetFakePlatform struct {
	t               *testing.T
	root            string
	binDir          string
	stateFile       string
	kubectlLog      string
	gitLog          string
	server          *httptest.Server
	mu              sync.Mutex
	fjDateHeader    string
	fjRepos         map[string]fakeRepoMeta
	fjCommits       map[string][]fakeCommitItem
	fjPulls         map[string][]fakeDatedItem
	fjIssues        map[string][]fakeDatedItem
	fjUsers         []string
	fjUserDelCodes  map[string]int
	fjPackages      map[string][]struct{ Name, Version string }
	wpRepos         map[string]int64
	sonarProjects   map[string]string
	sonarDeleted    []string
	fjDeleted       []string
	fjCreated       []fakeRepoMeta
	wpLookups       []string
	pannesCM        map[string]string
	activeJobs      []string
	nsPresent       map[string]int
	controllerTasks []fakeControllerTask
	platformState   string
	forgetTasks     int
	forgetFiles     int
}

func makeFakeCommit(date string) fakeCommitItem {
	var c fakeCommitItem
	c.Commit.Committer.Date = date
	return c
}

func newStopResetFakePlatform(t *testing.T) *stopResetFakePlatform {
	t.Helper()
	rawRoot := t.TempDir()
	root := rawRoot
	if r, err := filepath.EvalSymlinks(rawRoot); err == nil {
		root = r
	}
	binDir := filepath.Join(root, "fake-bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{
		"config",
		".local/secrets",
		".local/state",
		"code/mca/acceptance/demo-break",
	} {
		if err := os.MkdirAll(filepath.Join(root, rel), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "code/mca/acceptance/demo-break/contract.yaml"), []byte("name: demo-break\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".local/secrets/woodpecker-token.txt"), []byte("tok-wp-test\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	receipt := fmt.Sprintf(`{"directory":%q,"platform":"mca-cluster","context":"mca-cluster-context","installation_id":"11111111-1111-4111-8111-111111111111","source_commit":"0000000000000000000000000000000000000000","created_at":"2026-01-01T00:00:00Z","state":"installed"}`, root)
	if err := os.WriteFile(filepath.Join(root, ".local/state/platform-installation.json"), []byte(receipt), 0o600); err != nil {
		t.Fatal(err)
	}
	defaultProjects := `projects:
  - name: demo-app
    repo: ci-admin/demo-app
    language: node
    runtime: node20
    branch: main
    build:
      install: npm ci
      test: npm test
    security:
      osv: true
    deploy:
      strategy: gitops
    port: 3000
    namespace: demo-app-prod
  - name: client-prod # projet réel déclaré avec commentaire
    repo: ci-admin/client-prod
    language: node
    port: 3000
    namespace: client-prod-prod
`
	if err := os.WriteFile(filepath.Join(root, "config/projects.yaml"), []byte(defaultProjects), 0o644); err != nil {
		t.Fatal(err)
	}

	fp := &stopResetFakePlatform{
		t:            t,
		root:         root,
		binDir:       binDir,
		stateFile:    filepath.Join(root, ".local/state/mca-state.json"),
		kubectlLog:   filepath.Join(root, "kubectl.log"),
		gitLog:       filepath.Join(root, "git.log"),
		fjDateHeader: "Thu, 01 Jan 2026 12:00:00 GMT",
		fjRepos: map[string]fakeRepoMeta{
			"ci-admin/demo-app":        {Name: "demo-app", Private: false, Description: "demo"},
			"ci-admin/infra-gitops":    {Name: "infra-gitops", Private: false, Description: "infra"},
			"ci-admin/apps-gitops":     {Name: "apps-gitops", Private: false, Description: "apps"},
			"ci-admin/platform-values": {Name: "platform-values", Private: true, Description: "valeurs secrètes"},
		},
		fjCommits: map[string][]fakeCommitItem{
			"ci-admin/demo-app":        {makeFakeCommit("2026-01-01T12:00:05Z")},
			"ci-admin/infra-gitops":    {makeFakeCommit("2026-01-01T12:00:05Z")},
			"ci-admin/apps-gitops":     {makeFakeCommit("2026-01-01T12:00:05Z")},
			"ci-admin/platform-values": {makeFakeCommit("2026-01-01T12:00:05Z")},
		},
		fjPulls:        map[string][]fakeDatedItem{},
		fjIssues:       map[string][]fakeDatedItem{},
		fjUsers:        []string{"ci-admin", "mca-controller", "renovate-bot"},
		fjUserDelCodes: map[string]int{},
		fjPackages:     map[string][]struct{ Name, Version string }{},
		wpRepos:        map[string]int64{"ci-admin/demo-app": 10},
		sonarProjects:  map[string]string{},
		pannesCM:       map[string]string{},
		nsPresent:      map[string]int{},
		platformState:  "production",
		forgetTasks:    3,
		forgetFiles:    2,
	}

	fp.server = httptest.NewServer(http.HandlerFunc(fp.handleHTTP))
	t.Cleanup(fp.server.Close)

	host := strings.TrimPrefix(fp.server.URL, "http://")
	envContent := fmt.Sprintf("CLUSTER_NAME=mca-cluster\nKUBE_CONTEXT=mca-cluster-context\nFORGEJO_HOST=%s\nWOODPECKER_HOST=%s\nSONARQUBE_HOST=%s\n", host, host, host)
	if err := os.WriteFile(filepath.Join(root, "config/mca.env"), []byte(envContent), 0o644); err != nil {
		t.Fatal(err)
	}

	day0Stub := filepath.Join(binDir, "fake-day0.sh")
	if err := os.WriteFile(day0Stub, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MCA_DAY0_SCRIPT", day0Stub)
	t.Setenv("MCA_STATE_FILE", fp.stateFile)
	t.Setenv("RECETTE_ATTENTE_SECONDES", "0")
	t.Setenv("MCA_JALONS", "1")
	t.Setenv("PANNE_WAIT_SECONDS", "1")
	t.Setenv("RECETTE_ARRET_RENOVATE_SECONDES", "2")
	t.Setenv("RECETTE_ATTENTE_NS_SECONDES", "2")

	fp.installStubs()
	return fp
}

func (fp *stopResetFakePlatform) handleHTTP(w http.ResponseWriter, r *http.Request) {
	fp.mu.Lock()
	defer fp.mu.Unlock()
	if fp.fjDateHeader != "" {
		w.Header().Set("Date", fp.fjDateHeader)
	}
	p := r.URL.Path

	if p == "/api/healthz" {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"pass"}`))
		return
	}
	if p == "/api/system/status" {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"UP"}`))
		return
	}
	if p == "/api/projects/search" {
		q := r.URL.Query().Get("q")
		type comp struct {
			Key              string `json:"key"`
			LastAnalysisDate string `json:"lastAnalysisDate"`
		}
		var resp struct {
			Components []comp `json:"components"`
		}
		for k, dt := range fp.sonarProjects {
			if q == "" || strings.Contains(k, q) {
				resp.Components = append(resp.Components, comp{Key: k, LastAnalysisDate: dt})
			}
		}
		_ = json.NewEncoder(w).Encode(resp)
		return
	}
	if p == "/api/projects/delete" && r.Method == http.MethodPost {
		_ = r.ParseForm()
		k := r.FormValue("project")
		fp.sonarDeleted = append(fp.sonarDeleted, k)
		delete(fp.sonarProjects, k)
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if p == "/api/user" {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"login":"ci-admin"}`))
		return
	}
	if strings.HasPrefix(p, "/api/repos/lookup/") {
		full := strings.TrimPrefix(p, "/api/repos/lookup/")
		fp.wpLookups = append(fp.wpLookups, full)
		if id, ok := fp.wpRepos[full]; ok {
			_ = json.NewEncoder(w).Encode(struct {
				ID       int64  `json:"id"`
				FullName string `json:"full_name"`
			}{ID: id, FullName: full})
			return
		}
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if strings.HasPrefix(p, "/api/repos/") && r.Method == http.MethodDelete {
		idStr := strings.TrimPrefix(p, "/api/repos/")
		id, _ := strconv.ParseInt(idStr, 10, 64)
		for k, v := range fp.wpRepos {
			if v == id {
				delete(fp.wpRepos, k)
			}
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if strings.HasPrefix(p, "/api/repos/") && strings.HasSuffix(p, "/pipelines") {
		_, _ = w.Write([]byte(`[]`))
		return
	}

	if p == "/api/v1/user/repos" && r.Method == http.MethodPost {
		var body fakeRepoMeta
		_ = json.NewDecoder(r.Body).Decode(&body)
		fp.fjCreated = append(fp.fjCreated, body)
		full := "ci-admin/" + body.Name
		fp.fjRepos[full] = body
		fp.fjCommits[full] = []fakeCommitItem{makeFakeCommit("2026-01-01T12:00:05Z")}
		fp.fjPulls[full] = nil
		fp.fjIssues[full] = nil
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(body)
		return
	}
	if p == "/api/v1/admin/users" && r.Method == http.MethodGet {
		type usr struct {
			Login string `json:"login"`
		}
		out := make([]usr, 0, len(fp.fjUsers))
		for _, u := range fp.fjUsers {
			out = append(out, usr{Login: u})
		}
		_ = json.NewEncoder(w).Encode(out)
		return
	}
	if strings.HasPrefix(p, "/api/v1/admin/users/") && r.Method == http.MethodDelete {
		u := strings.TrimPrefix(p, "/api/v1/admin/users/")
		if code, ok := fp.fjUserDelCodes[u]; ok {
			w.WriteHeader(code)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if strings.HasPrefix(p, "/api/v1/packages/") {
		rest := strings.TrimPrefix(p, "/api/v1/packages/")
		if r.Method == http.MethodGet {
			owner := rest
			list := fp.fjPackages[owner]
			if len(list) > 50 {
				list = list[:50]
			}
			type pkgOut struct {
				Name    string `json:"name"`
				Version string `json:"version"`
			}
			out := make([]pkgOut, 0, len(list))
			for _, pk := range list {
				out = append(out, pkgOut{Name: pk.Name, Version: pk.Version})
			}
			_ = json.NewEncoder(w).Encode(out)
			return
		}
		if r.Method == http.MethodDelete {
			parts := strings.Split(rest, "/")
			if len(parts) == 4 {
				owner, name, ver := parts[0], parts[2], parts[3]
				cur := fp.fjPackages[owner]
				next := cur[:0]
				for _, pk := range cur {
					if pk.Name == name && pk.Version == ver {
						continue
					}
					next = append(next, pk)
				}
				fp.fjPackages[owner] = next
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	if strings.HasPrefix(p, "/api/v1/users/") && strings.HasSuffix(p, "/activities/feeds") {
		_, _ = w.Write([]byte(`[]`))
		return
	}
	if strings.HasPrefix(p, "/api/v1/repos/") {
		rest := strings.TrimPrefix(p, "/api/v1/repos/")
		parts := strings.Split(rest, "/")
		if len(parts) < 2 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		full := parts[0] + "/" + parts[1]
		if len(parts) == 2 {
			switch r.Method {
			case http.MethodGet:
				if repo, ok := fp.fjRepos[full]; ok {
					_ = json.NewEncoder(w).Encode(repo)
					return
				}
				w.WriteHeader(http.StatusNotFound)
				return
			case http.MethodDelete:
				fp.fjDeleted = append(fp.fjDeleted, full)
				delete(fp.fjRepos, full)
				delete(fp.fjCommits, full)
				delete(fp.fjPulls, full)
				delete(fp.fjIssues, full)
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		sub := strings.Join(parts[2:], "/")
		switch {
		case sub == "branches/main":
			if _, ok := fp.fjRepos[full]; ok {
				_, _ = w.Write([]byte(`{"name":"main"}`))
				return
			}
			w.WriteHeader(http.StatusNotFound)
		case sub == "commits":
			if cm, ok := fp.fjCommits[full]; ok {
				_ = json.NewEncoder(w).Encode(cm)
				return
			}
			_, _ = w.Write([]byte(`[]`))
		case sub == "pulls":
			if pl := fp.fjPulls[full]; len(pl) > 0 {
				_ = json.NewEncoder(w).Encode(pl)
				return
			}
			_, _ = w.Write([]byte(`[]`))
		case sub == "issues":
			if is := fp.fjIssues[full]; len(is) > 0 {
				_ = json.NewEncoder(w).Encode(is)
				return
			}
			_, _ = w.Write([]byte(`[]`))
		case strings.HasPrefix(sub, "contents/bases/"):
			w.WriteHeader(http.StatusNotFound)
		case strings.HasPrefix(sub, "collaborators/") && r.Method == http.MethodPut:
			w.WriteHeader(http.StatusNoContent)
		case strings.HasSuffix(sub, "/permission") && strings.HasPrefix(sub, "collaborators/"):
			_, _ = w.Write([]byte(`{"permission":"read"}`))
		case strings.HasPrefix(sub, "branch_protections") || strings.HasPrefix(sub, "collaborators") || strings.HasPrefix(sub, "hooks"):
			if r.Method == http.MethodGet {
				_, _ = w.Write([]byte(`[]`))
				return
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":1}`))
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}
		return
	}

	if p == "/_fake/kubectl" && r.Method == http.MethodPost {
		raw, _ := io.ReadAll(r.Body)
		var args []string
		if len(raw) > 0 {
			for _, part := range bytes.Split(bytes.TrimSuffix(raw, []byte{0}), []byte{0}) {
				args = append(args, string(part))
			}
		}
		code, out := fp.handleKubectlLocked(args)
		w.Header().Set("X-Exit-Code", strconv.Itoa(code))
		_, _ = w.Write([]byte(out))
		return
	}

	w.WriteHeader(http.StatusNotFound)
}

func (fp *stopResetFakePlatform) handleKubectlLocked(args []string) (int, string) {
	line := strings.Join(args, " ")
	f, err := os.OpenFile(fp.kubectlLog, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err == nil {
		_, _ = fmt.Fprintln(f, line)
		_ = f.Close()
	}

	var clean []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--context" || args[i] == "--cache-dir" || args[i] == "-n" {
			i++
			continue
		}
		if strings.HasPrefix(args[i], "--request-timeout") {
			continue
		}
		clean = append(clean, args[i])
	}
	if len(clean) == 0 {
		return 0, ""
	}

	joined := strings.Join(clean, " ")
	type cmPayload struct {
		Data map[string]string `json:"data"`
	}
	switch {
	case strings.HasPrefix(joined, "get configmap mca-installation"):
		raw, _ := os.ReadFile(filepath.Join(fp.root, ".local/state/platform-installation.json"))
		var rec map[string]string
		_ = json.Unmarshal(raw, &rec)
		b, _ := json.Marshal(cmPayload{Data: rec})
		return 0, string(b)
	case strings.HasPrefix(joined, "get configmap mca-plateforme-etat"):
		b, _ := json.Marshal(cmPayload{Data: map[string]string{"etat": fp.platformState}})
		return 0, string(b)
	case strings.HasPrefix(joined, "get configmap mca-recette-pannes"):
		if len(fp.pannesCM) == 0 {
			return 1, ""
		}
		b, _ := json.Marshal(cmPayload{Data: fp.pannesCM})
		return 0, string(b)
	case strings.HasPrefix(joined, "patch configmap mca-recette-pannes"):
		for i := 0; i < len(clean)-1; i++ {
			if clean[i] == "-p" {
				var ops []struct {
					Op   string `json:"op"`
					Path string `json:"path"`
				}
				if json.Unmarshal([]byte(clean[i+1]), &ops) == nil {
					for _, op := range ops {
						if op.Op == "remove" && strings.HasPrefix(op.Path, "/data/") {
							delete(fp.pannesCM, strings.TrimPrefix(op.Path, "/data/"))
						}
					}
				}
			}
		}
		return 0, ""
	case strings.HasPrefix(joined, "get configmap mca-recette-retenue"),
		strings.HasPrefix(joined, "get configmap mca-recette-accelere"),
		strings.HasPrefix(joined, "get configmap mca-validated-projects"):
		if slices.Contains(clean, "--ignore-not-found") {
			return 0, ""
		}
		return 1, ""
	case strings.HasPrefix(joined, "get jobs"):
		type jobMeta struct {
			Name string `json:"name"`
		}
		type jobItem struct {
			Metadata jobMeta `json:"metadata"`
		}
		items := make([]jobItem, 0, len(fp.activeJobs))
		for _, j := range fp.activeJobs {
			items = append(items, jobItem{Metadata: jobMeta{Name: j}})
		}
		b, _ := json.Marshal(struct {
			Items []jobItem `json:"items"`
		}{Items: items})
		return 0, string(b)
	case strings.HasPrefix(joined, "get pods"):
		return 0, ""
	case strings.HasPrefix(joined, "get ns "):
		ns := clean[2]
		if fp.nsPresent[ns] > 0 {
			fp.nsPresent[ns]--
			return 0, ns
		}
		return 1, ""
	case strings.HasPrefix(joined, "get application mca-root"):
		return 1, ""
	case strings.HasPrefix(joined, "exec deploy/mca-controller"):
		if strings.Contains(joined, "/healthz") {
			return 0, `{"paused":false}`
		}
		if strings.Contains(joined, "/api/state") {
			tasks := map[string]fakeControllerTask{}
			for i, t := range fp.controllerTasks {
				tasks[strconv.Itoa(i+1)] = t
			}
			b, _ := json.Marshal(struct {
				Tasks map[string]fakeControllerTask `json:"tasks"`
			}{Tasks: tasks})
			return 0, string(b)
		}
		if strings.Contains(joined, "/api/admin/forget-project") {
			return 0, fmt.Sprintf(`{"forgotten":{"tasks":%d,"files":%d}}`, fp.forgetTasks, fp.forgetFiles)
		}
		if strings.Contains(joined, "dns-probe") {
			return 0, "up"
		}
		return 0, "{}"
	case strings.HasPrefix(joined, "config get-contexts"):
		return 0, "mca-cluster-context"
	default:
		return 0, ""
	}
}

func (fp *stopResetFakePlatform) installStubs() {
	kubectlScript := fmt.Sprintf(`#!/bin/sh
set -eu
hdr=$(mktemp %q)
trap 'rm -f "$hdr"' EXIT
if [ "$#" -gt 0 ]; then
  printf '%%s\0' "$@" | curl -sS -X POST -D "$hdr" --data-binary @- %q
else
  curl -sS -X POST -D "$hdr" --data-binary "" %q
fi
cr=$(printf '\r')
code=0
while IFS= read -r line; do
  line="${line%%"$cr"}"
  case "$line" in
    X-Exit-Code:*|x-exit-code:*)
      code="${line#*:}"
      code="${code# }"
      ;;
  esac
done < "$hdr"
exit "$code"
`, filepath.Join(fp.root, "khdr.XXXXXX"), fp.server.URL+"/_fake/kubectl", fp.server.URL+"/_fake/kubectl")
	if err := os.WriteFile(filepath.Join(fp.binDir, "kubectl"), []byte(kubectlScript), 0o755); err != nil {
		fp.t.Fatal(err)
	}

	gitScript := fmt.Sprintf(`#!/bin/sh
set -eu
log_path=%q
printf '%%s\n' "$*" >> "$log_path"
repo_dir=""
while [ "$#" -gt 0 ]; do
  case "$1" in
    -C)
      repo_dir="$2"
      shift 2
      ;;
    -c)
      shift 2
      ;;
    *)
      break
      ;;
  esac
done
sub="${1:-}"
if [ "$#" -gt 0 ]; then
  shift
fi
case "$sub" in
  clone)
    url=""
    dest=""
    for arg in "$@"; do
      url="$dest"
      dest="$arg"
    done
    mkdir -p "$dest/.git"
    case "$url" in
      *demo-app.git*)
        printf '{"name":"demo-app"}\n' > "$dest/package.json"
        ;;
      *infra-gitops.git*)
        printf 'infra\n' > "$dest/README.md"
        printf 'Mca-Commit: 1234567abcdef\n' > "$dest/.mca-trailer"
        ;;
      *apps-gitops.git*)
        mkdir -p "$dest/bases/demo-break"
        printf 'kind: Kustomization\n' > "$dest/bases/demo-break/kustomization.yaml"
        ;;
      *platform-values.git*)
        printf 'secret: ok\n' > "$dest/values.yaml"
        ;;
    esac
    exit 0
    ;;
  log)
    if [ -n "$repo_dir" ] && [ -f "$repo_dir/.mca-trailer" ]; then
      printf 'infra update\n\n'
      cat "$repo_dir/.mca-trailer"
    fi
    exit 0
    ;;
  diff)
    exit 1
    ;;
esac
exit 0
`, fp.gitLog)
	if err := os.WriteFile(filepath.Join(fp.binDir, "git"), []byte(gitScript), 0o755); err != nil {
		fp.t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(fp.binDir, "ps"), []byte("#!/bin/sh\necho \"Thu Jan  1 12:00:00 2026\"\n"), 0o755); err != nil {
		fp.t.Fatal(err)
	}
	fp.t.Setenv("PATH", fp.binDir+":"+os.Getenv("PATH"))
}

func (fp *stopResetFakePlatform) folderConfig() *FolderConfig {
	return &FolderConfig{
		PlatformDir: fp.root,
		ClusterName: "mca-cluster",
		KubeContext: "mca-cluster-context",
	}
}

func TestResetUsesConfiguredHTTPHostForBothClients(t *testing.T) {
	fp := newStopResetFakePlatform(t)
	host := strings.TrimPrefix(fp.server.URL, "http://")
	cfg := buildDay0ConfigForReset(fp.folderConfig())
	if cfg.ForgejoHost != host || cfg.WoodpeckerHost != host || cfg.SonarQubeHost != host {
		t.Fatalf("les deux clients de remise à zéro doivent utiliser les services du dossier : Forgejo=%s, Woodpecker=%s, SonarQube=%s, attendu=%s", cfg.ForgejoHost, cfg.WoodpeckerHost, cfg.SonarQubeHost, host)
	}
}

func TestStopResetParityH185ToH196FullFlow(t *testing.T) {
	fp := newStopResetFakePlatform(t)

	fp.mu.Lock()
	// H185 : 5 pannes simulées actives
	fp.pannesCM = map[string]string{
		"osv":      "1700000000",
		"sonar":    "selfHeal=false",
		"omlx":     `{"egress":[]}`,
		"renovate": "1700000000",
		"prod":     "demo-app",
	}
	// H186 + H187 : demo-break présent sans marqueurs recette + marqueur orphelin ghost-marker
	projPath := filepath.Join(fp.root, "config/projects.yaml")
	rawProj, _ := os.ReadFile(projPath)
	extra := `  - name: demo-break
    repo: ci-admin/demo-break
    language: node
    port: 3000
    namespace: demo-break-prod
# --- recette:ghost-marker ---
  - name: ghost-marker
    repo: ci-admin/ghost-marker
# --- fin recette:ghost-marker ---
`
	if err := os.WriteFile(projPath, append(rawProj, []byte(extra)...), 0o644); err != nil {
		t.Fatal(err)
	}
	fp.fjRepos["ci-admin/demo-break"] = fakeRepoMeta{Name: "demo-break"}
	fp.wpRepos["ci-admin/demo-break"] = 22
	fp.sonarProjects["demo-break"] = "2025-01-01T00:00:00+0000"
	// H188 : namespace demo-break-prod présent puis retiré par Argo CD
	fp.nsPresent["demo-break-prod"] = 2

	// H191 : infra-gitops (2 commits avant T0) et platform-values (1 PR avant T0) à recréer, apps-gitops vierge
	fp.fjCommits["ci-admin/infra-gitops"] = []fakeCommitItem{
		makeFakeCommit("2025-12-01T00:00:00Z"),
		makeFakeCommit("2025-12-02T00:00:00Z"),
	}
	fp.fjPulls["ci-admin/platform-values"] = []fakeDatedItem{
		{CreatedAt: "2025-12-01T00:00:00Z"},
	}

	// H192 : analyse à l'heure exacte de Forgejo (2026-01-01T12:00:00Z == T0 -> protégée) et projet réel avec commentaire YAML
	fp.sonarProjects["fresh-at-t0"] = "2026-01-01T12:00:00+0000"
	fp.sonarProjects["client-prod"] = "2025-01-01T00:00:00+0000"
	fp.sonarProjects["old-orphan"] = "2025-01-01T00:00:00+0000"

	// H194 : 51 paquets sous EVIDENCE_OWNER personnalisé + 2 comptes de test (204 et 403)
	t.Setenv("EVIDENCE_OWNER", "custom-evidence")
	for i := 1; i <= 51; i++ {
		fp.fjPackages["custom-evidence"] = append(fp.fjPackages["custom-evidence"], struct{ Name, Version string }{
			Name: "mca-evidence-demo", Version: fmt.Sprintf("1.0.%d", i),
		})
	}
	fp.fjUsers = append(fp.fjUsers, "test-ok", "test-deny")
	fp.fjUserDelCodes["test-deny"] = http.StatusForbidden

	// H195 : job Renovate actif + renovate-preflight (à préserver)
	fp.activeJobs = []string{"renovate-29900", "renovate-preflight"}
	fp.mu.Unlock()

	// H196 : durée mémorisée 135 s (2 min 15 s -> environ 3 min)
	if err := os.WriteFile(fp.stateFile, []byte(`{"duree_remise_recette_s": 135}`), 0o600); err != nil {
		t.Fatal(err)
	}

	var out, errBuf bytes.Buffer
	rc := runInternalStopReset(fp.folderConfig(), &out, &errBuf)
	if rc != 0 {
		t.Fatalf("rc=%d, attendu 0\nstdout:\n%s\nstderr:\n%s", rc, out.String(), errBuf.String())
	}

	fp.mu.Lock()
	defer fp.mu.Unlock()
	stdoutStr := out.String()
	stderrStr := errBuf.String()
	klogBytes, _ := os.ReadFile(fp.kubectlLog)
	klog := string(klogBytes)
	glogBytes, _ := os.ReadFile(fp.gitLog)
	glog := string(glogBytes)

	// H185
	for _, want := range []string{
		"coredns-custom",
		"scale statefulset sonarqube-sonarqube --replicas=1",
		"selfHeal\":false",
		"patch networkpolicy workers-common-egress",
		"delete quota mca-recette-prod",
	} {
		if !strings.Contains(klog, want) {
			t.Errorf("H185 : réparation manquante dans kubectl log (%q)\nlog:\n%s", want, klog)
		}
	}
	if strings.Contains(klog, "delete configmap mca-recette-pannes") {
		t.Errorf("H185 : mca-recette-pannes ne doit pas être supprimée en bloc")
	}

	// H186 + H187
	afterProj, _ := os.ReadFile(projPath)
	if strings.Contains(string(afterProj), "name: demo-break") {
		t.Errorf("H187 : demo-break non retiré de projects.yaml :\n%s", string(afterProj))
	}
	if !strings.Contains(string(afterProj), "name: client-prod") || !strings.Contains(string(afterProj), "name: ghost-marker") {
		t.Errorf("H186/H187 : client-prod et ghost-marker doivent rester intacts :\n%s", string(afterProj))
	}
	for _, w := range fp.wpLookups {
		if strings.Contains(w, "ghost-marker") {
			t.Errorf("H186 : ghost-marker ne doit pas être ciblé comme projet de recette")
		}
	}

	// H188
	if strings.Contains(klog, "delete namespace demo-break-prod") {
		t.Errorf("H188 : le namespace demo-break-prod ne doit jamais être supprimé directement")
	}
	if !strings.Contains(stdoutStr, "3 tâche(s), 2 copie(s)") || !strings.Contains(stdoutStr, "GO : il ne reste rien du projet demo-break") {
		t.Errorf("H188 : bilan d'oubli et verdict GO du projet attendus :\n%s", stdoutStr)
	}
	if !strings.Contains(klog, "rollout restart deployment/mca-controller") {
		t.Errorf("H188 : redémarrage du contrôleur attendu après retrait du projet")
	}

	// H190
	if !strings.Contains(stdoutStr, "demo-app recréé : un seul commit, même code") ||
		!strings.Contains(stdoutStr, "demo-app réenregistré dans la chaîne") {
		t.Errorf("H190 : remise à neuf de demo-app manquante :\n%s", stdoutStr)
	}

	// H191
	if !strings.Contains(glog, "Mca-Commit: 1234567abcdef") {
		t.Errorf("H191 : trailer Mca-Commit perdu lors de la recréation d'infra-gitops :\n%s", glog)
	}
	foundPV := false
	for _, c := range fp.fjCreated {
		if c.Name == "platform-values" && c.Private && c.Description == "valeurs secrètes" {
			foundPV = true
		}
	}
	if !foundPV {
		t.Errorf("H191 : platform-values doit être recréé en conservant private=true et sa description : %+v", fp.fjCreated)
	}
	for _, d := range fp.fjDeleted {
		if d == "ci-admin/apps-gitops" {
			t.Errorf("H191 : apps-gitops vierge ne devait pas être supprimé")
		}
	}

	// H192
	if _, ok := fp.sonarProjects["fresh-at-t0"]; !ok {
		t.Errorf("H192 : fresh-at-t0 (date == T0 Forgejo) ne devait pas être supprimé")
	}
	if _, ok := fp.sonarProjects["client-prod"]; !ok {
		t.Errorf("H192 : client-prod (commentaire YAML) ne devait pas être supprimé")
	}
	if _, ok := fp.sonarProjects["old-orphan"]; ok {
		t.Errorf("H192 : old-orphan devait être supprimé")
	}

	// H193
	if !strings.Contains(stdoutStr, "Verdict : GO — Forgejo, Woodpecker, SonarQube et le contrôleur ne gardent aucune trace") {
		t.Errorf("H193 : verdict GO final attendu :\n%s", stdoutStr)
	}

	// H194
	if !strings.Contains(stdoutStr, "preuves de pipelines supprimées : 51 version(s)") {
		t.Errorf("H194 : 51 versions de preuves attendues :\n%s", stdoutStr)
	}
	if !strings.Contains(stdoutStr, "compte de test test-ok supprimé") || !strings.Contains(stderrStr, "compte test-deny non supprimé (HTTP 403)") {
		t.Errorf("H194 : rapport des comptes manquant\nstdout:\n%s\nstderr:\n%s", stdoutStr, stderrStr)
	}

	// H195
	if !strings.Contains(klog, "delete job renovate-29900 --ignore-not-found --cascade=foreground") {
		t.Errorf("H195 : arrêt du job renovate-29900 attendu :\n%s", klog)
	}
	if strings.Contains(klog, "delete job renovate-preflight") {
		t.Errorf("H195 : renovate-preflight ne doit pas être tué :\n%s", klog)
	}
	if !strings.Contains(stderrStr, "renovate-preflight") {
		t.Errorf("H195 : avertissement attendu pour renovate-preflight :\n%s", stderrStr)
	}
	if !strings.Contains(klog, `patch cronjob renovate -p {"spec":{"suspend":false}}`) {
		t.Errorf("H195 : réactivation finale de Renovate attendue :\n%s", klog)
	}

	// H196
	for _, want := range []string{
		"Durée : environ 3 min (dernière fois : 2 min 15 s).",
		"::jalon:: fin Remise à zéro terminée",
		"L'installation, les images et la production de demo-app (même image) n'ont pas été touchées.",
	} {
		if !strings.Contains(stdoutStr, want) {
			t.Errorf("H196 : mention attendue %q absente de stdout :\n%s", want, stdoutStr)
		}
	}
}

func TestStopResetParityH193FinalCheckDetectsResidualControllerTask(t *testing.T) {
	fp := newStopResetFakePlatform(t)
	fp.mu.Lock()
	fp.controllerTasks = []fakeControllerTask{
		{Repo: "ci-admin/demo-app", PR: 42, State: "fixing", Created: 1000},
	}
	fp.mu.Unlock()
	var out, errBuf bytes.Buffer
	rc := runInternalStopReset(fp.folderConfig(), &out, &errBuf)
	if rc == 0 {
		t.Fatalf("H193 : une tâche résiduelle du contrôleur doit déclencher un NO-GO (rc=0)\nstdout:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "Verdict : NO-GO") || !strings.Contains(out.String(), "tâche du contrôleur antérieure") {
		t.Fatalf("H193 : verdict NO-GO détaillé attendu :\n%s\nstderr:\n%s", out.String(), errBuf.String())
	}
}

func TestStopResetParityH189PublicPreviewsAndCommitFailure(t *testing.T) {
	binDir := t.TempDir()
	keepMarker := filepath.Join(binDir, "kept.txt")
	gitStub := `#!/bin/sh
set -eu
repo=""
while [ "$#" -gt 0 ]; do
  case "$1" in
    -C)
      repo="$2"
      shift 2
      ;;
    -c)
      shift 2
      ;;
    *)
      break
      ;;
  esac
done
sub="${1:-}"
if [ "$#" -gt 0 ]; then
  shift
fi
case "$sub" in
  clone)
    dest=""
    for arg in "$@"; do
      dest="$arg"
    done
    mkdir -p "$dest/previews/demo-mcs-public-pr7-r1" "$dest/previews/demo-mcs-public-unrelated"
    exit 0
    ;;
  diff)
    exit 1
    ;;
  commit)
    kept="False"
    gone="False"
    if [ -d "$repo/previews/demo-mcs-public-unrelated" ]; then
      kept="True"
    fi
    if [ ! -e "$repo/previews/demo-mcs-public-pr7-r1" ]; then
      gone="True"
    fi
    printf 'kept=%s gone=%s\n' "$kept" "$gone" > "$H189_CHECK"
    if [ "${H189_FAIL_COMMIT:-}" = "1" ]; then
      exit 7
    fi
    exit 0
    ;;
esac
exit 0
`
	if err := os.WriteFile(filepath.Join(binDir, "git"), []byte(gitStub), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, "kubectl"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+":"+os.Getenv("PATH"))
	t.Setenv("H189_CHECK", keepMarker)
	t.Setenv("H189_FAIL_COMMIT", "1")

	client := &resetHTTPClient{
		forgejoHost: "forgejo.example:30080", adminUser: "ci-admin", adminPass: "pass", controllerUsr: "controller",
	}
	err := removeProjectFromAppsGitops("fake-ctx", client, "demo-mcs-public")
	if err == nil {
		t.Fatalf("H189 : un échec de git commit doit être propagé comme erreur")
	}
	checkBytes, rErr := os.ReadFile(keepMarker)
	if rErr != nil {
		t.Fatalf("H189 : git commit non atteint : %v", rErr)
	}
	if strings.TrimSpace(string(checkBytes)) != "kept=True gone=True" {
		t.Fatalf("H189 : seules les previews ^demo-mcs-public-pr[0-9]+-r[0-9]+$ doivent être retirées, obtenu : %q", string(checkBytes))
	}
}

func TestPanneOSVWaitUpNoPythonAndStates(t *testing.T) {
	installKubectlProbeStub := func(t *testing.T, outputs []string) (argsLogPath, countPath string) {
		t.Helper()
		dir := t.TempDir()
		argsLogPath = filepath.Join(dir, "kubectl-args.log")
		countPath = filepath.Join(dir, "count.txt")
		seqPath := filepath.Join(dir, "seq.txt")
		if err := os.WriteFile(seqPath, []byte(strings.Join(outputs, "\n")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		stub := fmt.Sprintf(`#!/bin/sh
set -eu
printf '%%s\n' "$*" >> %q
n=0
if [ -f %q ]; then
  n=$(cat %q)
fi
n=$((n + 1))
printf '%%s' "$n" > %q
line=$(sed -n "${n}p" %q)
if [ -z "$line" ]; then
  line=$(tail -n 1 %q)
fi
printf '%%s\n' "$line"
`, argsLogPath, countPath, countPath, countPath, seqPath, seqPath)
		if err := os.WriteFile(filepath.Join(dir, "kubectl"), []byte(stub), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
		return argsLogPath, countPath
	}

	assertNoPythonArgs := func(t *testing.T, argsLogPath string) {
		t.Helper()
		raw, err := os.ReadFile(argsLogPath)
		if err != nil {
			t.Fatalf("lecture du journal kubectl impossible : %v", err)
		}
		text := string(raw)
		if strings.Contains(strings.ToLower(text), "python") {
			t.Fatalf("panneOSVWaitUp ne doit jamais invoquer Python, obtenu :\n%s", text)
		}
		for _, want := range []string{"sh -c", "mca-controller pod dns-probe", "getent hosts", "nslookup"} {
			if !strings.Contains(text, want) {
				t.Errorf("sonde DNS attendue contenant %q, obtenu :\n%s", want, text)
			}
		}
	}

	t.Run("up_immediate", func(t *testing.T) {
		argsLog, countPath := installKubectlProbeStub(t, []string{"up"})
		t.Setenv("PANNE_WAIT_SECONDS", "2")
		t.Setenv("RECETTE_ATTENTE_SECONDES", "0")
		var errBuf bytes.Buffer
		panneOSVWaitUp("fake-ctx", &errBuf)
		if errBuf.Len() != 0 {
			t.Fatalf("aucun avertissement attendu sur up, obtenu : %q", errBuf.String())
		}
		countBytes, err := os.ReadFile(countPath)
		if err != nil {
			t.Fatal(err)
		}
		if strings.TrimSpace(string(countBytes)) != "1" {
			t.Fatalf("1 seul appel attendu sur up immédiat, obtenu : %q", string(countBytes))
		}
		assertNoPythonArgs(t, argsLog)
	})

	t.Run("down_then_up", func(t *testing.T) {
		argsLog, countPath := installKubectlProbeStub(t, []string{"down", "up"})
		t.Setenv("PANNE_WAIT_SECONDS", "5")
		t.Setenv("RECETTE_ATTENTE_SECONDES", "0")
		var errBuf bytes.Buffer
		panneOSVWaitUp("fake-ctx", &errBuf)
		if errBuf.Len() != 0 {
			t.Fatalf("aucun avertissement attendu après rétablissement, obtenu : %q", errBuf.String())
		}
		countBytes, err := os.ReadFile(countPath)
		if err != nil {
			t.Fatal(err)
		}
		if strings.TrimSpace(string(countBytes)) != "2" {
			t.Fatalf("2 appels attendus (down puis up), obtenu : %q", string(countBytes))
		}
		assertNoPythonArgs(t, argsLog)
	})

	t.Run("down_timeout", func(t *testing.T) {
		argsLog, _ := installKubectlProbeStub(t, []string{"down"})
		t.Setenv("PANNE_WAIT_SECONDS", "0")
		t.Setenv("RECETTE_ATTENTE_SECONDES", "0")
		var errBuf bytes.Buffer
		panneOSVWaitUp("fake-ctx", &errBuf)
		want := "api.osv.dev et github.com ne sont toujours pas 'up' vus du cluster après 0 s (état : down)"
		if !strings.Contains(errBuf.String(), want) {
			t.Fatalf("avertissement délai dépassé down attendu (%q), obtenu : %q", want, errBuf.String())
		}
		assertNoPythonArgs(t, argsLog)
	})

	t.Run("partiel_timeout", func(t *testing.T) {
		argsLog, _ := installKubectlProbeStub(t, []string{"partiel"})
		t.Setenv("PANNE_WAIT_SECONDS", "0")
		t.Setenv("RECETTE_ATTENTE_SECONDES", "0")
		var errBuf bytes.Buffer
		panneOSVWaitUp("fake-ctx", &errBuf)
		want := "api.osv.dev et github.com ne sont toujours pas 'up' vus du cluster après 0 s (état : partiel)"
		if !strings.Contains(errBuf.String(), want) {
			t.Fatalf("avertissement délai dépassé partiel attendu (%q), obtenu : %q", want, errBuf.String())
		}
		assertNoPythonArgs(t, argsLog)
	})

	t.Run("probe_script_executes_without_python", func(t *testing.T) {
		runProbe := func(t *testing.T, tools map[string]string) string {
			t.Helper()
			dir := t.TempDir()
			for name, body := range tools {
				if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command("/bin/sh", "-c", osvDNSProbeScript)
			cmd.Env = []string{"PATH=" + dir}
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("exécution de osvDNSProbeScript en échec : %v\nsortie : %s", err, string(out))
			}
			return strings.TrimSpace(string(out))
		}

		// Image Go : mca-controller pod dns-probe prioritaire
		got := runProbe(t, map[string]string{
			"mca-controller": `if [ "$1" = "pod" ] && [ "$2" = "dns-probe" ]; then echo up; exit 0; fi; exit 2`,
			"getent":            `exit 9`,
		})
		if got != "up" {
			t.Fatalf("mca-controller pod dns-probe attendu -> up, obtenu : %q", got)
		}

		// Repli getent hosts (coexistence C-145 sans binaire mca-controller)
		for _, tc := range []struct {
			name   string
			script string
			want   string
		}{
			{"getent_up", `exit 0`, "up"},
			{"getent_down", `exit 2`, "down"},
			{"getent_partiel_osv", `if [ "$2" = "api.osv.dev" ]; then exit 0; fi; exit 2`, "partiel"},
			{"getent_partiel_gh", `if [ "$2" = "github.com" ]; then exit 0; fi; exit 2`, "partiel"},
		} {
			if got := runProbe(t, map[string]string{"getent": tc.script}); got != tc.want {
				t.Errorf("%s : attendu %q, obtenu %q", tc.name, tc.want, got)
			}
		}

		// Repli nslookup (sans mca-controller ni getent)
		for _, tc := range []struct {
			name   string
			script string
			want   string
		}{
			{"nslookup_up", `exit 0`, "up"},
			{"nslookup_down", `exit 1`, "down"},
			{"nslookup_partiel", `if [ "$1" = "github.com" ]; then exit 0; fi; exit 1`, "partiel"},
		} {
			if got := runProbe(t, map[string]string{"nslookup": tc.script}); got != tc.want {
				t.Errorf("%s : attendu %q, obtenu %q", tc.name, tc.want, got)
			}
		}
	})
}
