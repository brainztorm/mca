package ops

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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
	"time"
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
	operation       operation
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
	fjUserReads     []int
	fjUserDeletes   []string
	fjUserListError string
	fjUserDisappear string
	fjUserDelCodes  map[string]int
	packagePages    []int
	packageDeletes  int
	packageError    string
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

	for _, rel := range []string{
		"config",
		".local/secrets",
		".local/state",
		".local/projects/demo-break",
	} {
		if err := os.MkdirAll(filepath.Join(root, rel), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, ".local/projects/demo-break/contract.yaml"), []byte("name: demo-break\n"), 0o644); err != nil {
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

	day0Name := filepath.Join(root, "fake-day0")
	fp.operation = operation{env: map[string]string{
		"HOME": root, "MCA_PLATFORM_DIR": root, "MCA_DAY0_SCRIPT": day0Name, "MCA_STATE_FILE": fp.stateFile,
		"RECETTE_ATTENTE_SECONDES": "0", "MCA_JALONS": "1", "PANNE_WAIT_SECONDS": "1",
		"RECETTE_ARRET_RENOVATE_SECONDES": "2", "RECETTE_ATTENTE_NS_SECONDES": "2",
	}, commands: commands{runner: commandRunnerFunc(fp.run)}}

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
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		if page < 1 || r.URL.Query().Get("limit") != "50" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		fp.fjUserReads = append(fp.fjUserReads, page)
		if page == 2 {
			switch fp.fjUserListError {
			case "http":
				w.WriteHeader(http.StatusBadGateway)
				return
			case "json":
				_, _ = io.WriteString(w, "[broken")
				return
			}
		}
		start := min(len(fp.fjUsers), (page-1)*50)
		end := min(len(fp.fjUsers), start+50)
		out := make([]usr, 0, end-start)
		for _, u := range fp.fjUsers[start:end] {
			out = append(out, usr{Login: u})
		}
		_ = json.NewEncoder(w).Encode(out)
		return
	}
	if strings.HasPrefix(p, "/api/v1/admin/users/") && r.Method == http.MethodDelete {
		u := strings.TrimPrefix(p, "/api/v1/admin/users/")
		if r.URL.Query().Get("purge") != "true" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		fp.fjUserDeletes = append(fp.fjUserDeletes, u)
		code, simulated := fp.fjUserDelCodes[u]
		if !simulated || code == http.StatusNotFound {
			fp.fjUsers = slices.DeleteFunc(fp.fjUsers, func(login string) bool {
				return login == u || login == fp.fjUserDisappear
			})
		}
		if !simulated {
			code = http.StatusNoContent
		}
		w.WriteHeader(code)
		return
	}
	if strings.HasPrefix(p, "/api/v1/packages/") {
		rest := strings.TrimPrefix(p, "/api/v1/packages/")
		if r.Method == http.MethodGet {
			owner := rest
			list := fp.fjPackages[owner]
			page, _ := strconv.Atoi(r.URL.Query().Get("page"))
			fp.packagePages = append(fp.packagePages, page)
			if page == 2 && fp.packageError == "http" {
				w.WriteHeader(http.StatusBadGateway)
				return
			}
			if page == 2 && fp.packageError == "json" {
				_, _ = io.WriteString(w, "[broken")
				return
			}
			start := min(len(list), max(0, page-1)*50)
			list = list[start:min(len(list), start+50)]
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
			if len(fp.packagePages) < 3 {
				fp.t.Error("suppression avant la fin de l'inventaire")
			}
			fp.packageDeletes++
			if fp.packageError == "delete" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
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
	case strings.HasPrefix(joined, "get nodes"):
		return 0, "fixture-node fixture-node"
	case strings.HasPrefix(joined, "debug node/fixture-node"):
		return 0, "/host: 2 GiB trimmed"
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

func (fp *stopResetFakePlatform) run(ctx context.Context, call Command) error {
	switch call.Name {
	case "kubectl":
		fp.mu.Lock()
		code, out := fp.handleKubectlLocked(call.Args)
		fp.mu.Unlock()
		if code != 0 {
			return commandFailure(code)
		}
		return commandOutput(out)(call)
	case "git":
		file, err := os.OpenFile(fp.gitLog, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
		if err != nil {
			return err
		}
		_, writeErr := fmt.Fprintln(file, strings.Join(call.Args, " "))
		if err := errors.Join(writeErr, file.Close()); err != nil {
			return err
		}
		repo, sub, args := parseFakeGit(call.Args)
		switch sub {
		case "clone":
			if len(args) < 2 {
				return commandFailure(1)
			}
			url, dest := args[len(args)-2], args[len(args)-1]
			if err := os.MkdirAll(filepath.Join(dest, ".git"), 0700); err != nil {
				return err
			}
			for rel, data := range map[string]map[string]string{
				"demo-app.git":        {"package.json": "{\"name\":\"demo-app\"}\n"},
				"infra-gitops.git":    {"README.md": "infra\n", ".mca-trailer": "Mca-Commit: 1234567abcdef\n"},
				"apps-gitops.git":     {"bases/demo-break/kustomization.yaml": "kind: Kustomization\n"},
				"platform-values.git": {"values.yaml": "secret: ok\n"},
			} {
				if strings.HasSuffix(url, rel) {
					for name, content := range data {
						writeOfflineTestFile(fp.t, filepath.Join(dest, name), content)
					}
				}
			}
		case "log":
			if repo != "" {
				if data, err := os.ReadFile(filepath.Join(repo, ".mca-trailer")); err == nil {
					_, err = io.WriteString(call.Stdout, "infra update\n\n"+string(data))
					return err
				}
			}
		case "diff":
			return commandFailure(1)
		}
	case "ps":
		return commandOutput("Thu Jan  1 12:00:00 2026")(call)
	case "curl":
		for _, arg := range call.Args {
			if strings.HasPrefix(arg, fp.server.URL+"/") {
				call.Name = "/usr/bin/curl"
				return (execRunner{}).Run(ctx, call)
			}
		}
		return commandFailure(1)
	case "tar":
		call.Name = "/usr/bin/tar"
		return (execRunner{}).Run(ctx, call)
	default:
		if call.Name != fp.operation.env["MCA_DAY0_SCRIPT"] {
			return commandFailure(127)
		}
		if slices.Contains(call.Args, "--verify") {
			return commandOutput("fixture: day0 --verify GO\n")(call)
		}
	}
	return nil
}

func parseFakeGit(args []string) (repo string, subcommand string, rest []string) {
	for len(args) > 1 {
		switch args[0] {
		case "-C":
			repo = args[1]
		case "-c":
		default:
			return repo, args[0], args[1:]
		}
		args = args[2:]
	}
	if len(args) == 1 {
		subcommand = args[0]
	}
	return repo, subcommand, nil
}

func (fp *stopResetFakePlatform) folderConfig() *FolderConfig {
	return &FolderConfig{
		PlatformDir: fp.root,
		ClusterName: "mca-cluster",
		KubeContext: "mca-cluster-context",
	}
}

func TestResetUsesConfiguredHTTPHostForBothClients(t *testing.T) {
	t.Parallel()
	fp := newStopResetFakePlatform(t)
	host := strings.TrimPrefix(fp.server.URL, "http://")
	cfg := buildDay0ConfigForReset(fp.folderConfig())
	if cfg.ForgejoHost != host || cfg.WoodpeckerHost != host || cfg.SonarQubeHost != host {
		t.Fatalf("les deux clients de remise à zéro doivent utiliser les services du dossier : Forgejo=%s, Woodpecker=%s, SonarQube=%s, attendu=%s", cfg.ForgejoHost, cfg.WoodpeckerHost, cfg.SonarQubeHost, host)
	}
}

func TestStopResetParityH185ToH196FullFlow(t *testing.T) {
	t.Parallel()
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

	// H194 : 51 paquets sous EVIDENCE_OWNER personnalisé + 2 comptes de test (204 et 404)
	fp.operation.env["EVIDENCE_OWNER"] = "custom-evidence"
	for i := 1; i <= 51; i++ {
		fp.fjPackages["custom-evidence"] = append(fp.fjPackages["custom-evidence"], struct{ Name, Version string }{
			Name: "mca-evidence-demo-app", Version: fmt.Sprintf("1.0.%d", i),
		})
	}
	fp.fjUsers = append(fp.fjUsers, "test-ok", "test-absent")
	fp.fjUserDelCodes["test-absent"] = http.StatusNotFound

	// H195 : job Renovate actif + renovate-preflight (à préserver)
	fp.activeJobs = []string{"renovate-29900", "renovate-preflight"}
	fp.mu.Unlock()

	// H196 : durée mémorisée 135 s (2 min 15 s -> environ 3 min)
	if err := os.WriteFile(fp.stateFile, []byte(`{"duree_remise_recette_s": 135}`), 0o600); err != nil {
		t.Fatal(err)
	}

	var out, errBuf bytes.Buffer
	rc := fp.operation.runInternalStopResetTransaction(fp.folderConfig(), false, &out, &errBuf)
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

	if proofs, verdict := strings.Index(stdoutStr, "preuves de pipelines supprimées"), strings.Index(stdoutStr, "Verdict : GO"); proofs < 0 || verdict <= proofs {
		t.Errorf("la vérification doit suivre le nettoyage des preuves : %s", stdoutStr)
	}

	// H193
	if !strings.Contains(stdoutStr, "Verdict : GO — Forgejo, Woodpecker, SonarQube et le contrôleur ne gardent aucune trace") {
		t.Errorf("H193 : verdict GO final attendu :\n%s", stdoutStr)
	}

	// H194
	if !strings.Contains(stdoutStr, "preuves de pipelines supprimées : 51 version(s)") {
		t.Errorf("H194 : 51 versions de preuves attendues :\n%s", stdoutStr)
	}
	if !strings.Contains(stdoutStr, "compte de test test-ok supprimé") || slices.Contains(fp.fjUsers, "test-absent") {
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

	if !strings.Contains(stdoutStr, "fixture: day0 --verify GO") {
		t.Errorf("vérification finale day0 absente : %s", stdoutStr)
	}

	if strings.Count(klog, "fstrim -v /host") != 1 {
		t.Errorf("reset acceptance doit lancer exactement un fstrim par nœud : %s", klog)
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
	t.Parallel()
	fp := newStopResetFakePlatform(t)
	fp.mu.Lock()
	fp.controllerTasks = []fakeControllerTask{
		{Repo: "ci-admin/demo-app", PR: 42, State: "fixing", Created: 1000},
	}
	fp.mu.Unlock()
	var out, errBuf bytes.Buffer
	rc := fp.operation.runInternalStopReset(fp.folderConfig(), &out, &errBuf)
	if rc == 0 {
		t.Fatalf("H193 : une tâche résiduelle du contrôleur doit déclencher un NO-GO (rc=0)\nstdout:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "Verdict : NO-GO") || !strings.Contains(out.String(), "tâche du contrôleur antérieure") {
		t.Fatalf("H193 : verdict NO-GO détaillé attendu :\n%s\nstderr:\n%s", out.String(), errBuf.String())
	}
}

func TestStopResetParityH189PublicPreviewsAndCommitFailure(t *testing.T) {
	t.Parallel()
	commitAttempted := false
	client := &resetHTTPClient{
		forgejoHost: "forgejo.example:30080", adminUser: "ci-admin", adminPass: "pass", controllerUsr: "controller",
	}
	client.runner = commandRunnerFunc(func(_ context.Context, call Command) error {
		if call.Name != "git" {
			return commandFailure(1)
		}
		repo, sub, args := parseFakeGit(call.Args)
		switch sub {
		case "clone":
			dest := args[len(args)-1]
			for _, name := range []string{"demo-mcs-public-pr7-r1", "demo-mcs-public-unrelated"} {
				if err := os.MkdirAll(filepath.Join(dest, "previews", name), 0700); err != nil {
					return err
				}
			}
		case "diff":
			return commandFailure(1)
		case "commit":
			commitAttempted = true
			if !isDirFollow(filepath.Join(repo, "previews", "demo-mcs-public-unrelated")) ||
				pathExists(filepath.Join(repo, "previews", "demo-mcs-public-pr7-r1")) {
				t.Error("H189 : seules les previews ^demo-mcs-public-pr[0-9]+-r[0-9]+$ doivent être retirées")
			}
			return commandFailure(7)
		}
		return nil
	})
	err := removeProjectFromAppsGitops("fake-ctx", client, "demo-mcs-public")
	if err == nil {
		t.Fatalf("H189 : un échec de git commit doit être propagé comme erreur")
	}
	if !commitAttempted {
		t.Fatal("H189 : git commit non atteint")
	}
}

func TestPanneOSVWaitUpNoPythonAndStates(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name      string
		outputs   []string
		limit     int
		wantState string
	}{
		{name: "up_immediate", outputs: []string{"up"}, limit: 2},
		{name: "down_then_up", outputs: []string{"down", "up"}, limit: 5},
		{name: "down_timeout", outputs: []string{"down"}, wantState: "down"},
		{name: "partiel_timeout", outputs: []string{"partiel"}, wantState: "partiel"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var count int
			c := commands{runner: commandRunnerFunc(func(_ context.Context, cmd Command) error {
				name, args := cmd.Name, cmd.Args
				stdout := cmd.Stdout
				call := strings.Join(args, " ")
				if name != "kubectl" || !strings.HasPrefix(call, "--context fake-ctx ") || strings.Contains(strings.ToLower(call), "python") {
					t.Fatalf("sonde DNS inattendue : %s %s", name, call)
				}
				for _, want := range []string{"sh -c", "mca-controller pod dns-probe", "getent hosts", "nslookup"} {
					if !strings.Contains(call, want) {
						t.Errorf("sonde DNS attendue contenant %q, obtenu : %s", want, call)
					}
				}
				if count >= len(tc.outputs) {
					t.Fatal("sonde DNS supplémentaire")
				}
				_, err := io.WriteString(stdout, tc.outputs[count])
				count++
				return err
			})}
			var stderr bytes.Buffer
			c.waitForOSV("fake-ctx", tc.limit, 0, &stderr)
			if count != len(tc.outputs) {
				t.Errorf("appels de sonde DNS : %d, attendu %d", count, len(tc.outputs))
			}
			if tc.wantState == "" {
				if stderr.Len() != 0 {
					t.Errorf("avertissement inattendu : %s", &stderr)
				}
				return
			}
			want := "api.osv.dev et github.com ne sont toujours pas 'up' vus du cluster après 0 s (état : " + tc.wantState + ")"
			if !strings.Contains(stderr.String(), want) {
				t.Errorf("avertissement attendu %q, obtenu : %s", want, &stderr)
			}
		})
	}

	t.Run("probe_script_executes_without_python", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			name   string
			tools  []string
			accept string
			want   string
		}{
			{"controller_precedes_getent", []string{"mca-controller", "getent"}, "", "up"},
			{"getent_up", []string{"getent"}, "all", "up"},
			{"getent_down", []string{"getent"}, "", "down"},
			{"getent_partiel_osv", []string{"getent"}, "api.osv.dev", "partiel"},
			{"getent_partiel_gh", []string{"getent"}, "github.com", "partiel"},
			{"nslookup_up", []string{"nslookup"}, "all", "up"},
			{"nslookup_down", []string{"nslookup"}, "", "down"},
			{"nslookup_partiel", []string{"nslookup"}, "github.com", "partiel"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				self, err := os.Executable()
				if err != nil {
					t.Fatal(err)
				}
				dir := t.TempDir()
				for _, tool := range tc.tools {
					if err := os.Symlink(self, filepath.Join(dir, tool)); err != nil {
						t.Fatal(err)
					}
				}
				cmd := exec.Command("/bin/sh", "-c", osvDNSProbeScript)
				cmd.Env = []string{"PATH=" + dir, "MCA_TEST_OSV_PROBE=1", "MCA_TEST_OSV_ACCEPT=" + tc.accept}
				out, err := cmd.CombinedOutput()
				if err != nil || strings.TrimSpace(string(out)) != tc.want {
					t.Fatalf("sonde DNS : %v, résultat %q, attendu %q", err, out, tc.want)
				}
			})
		}
	})
}

func fakeOSVProbeTool(tool string, args []string, accept string) int {
	switch tool {
	case "mca-controller":
		if slices.Equal(args, []string{"pod", "dns-probe"}) {
			fmt.Println("up")
			return 0
		}
	case "getent":
		if len(args) == 2 && args[0] == "hosts" && (accept == "all" || args[1] == accept) {
			return 0
		}
	case "nslookup":
		if len(args) == 1 && (accept == "all" || args[0] == accept) {
			return 0
		}
	}
	return 1
}

func TestResetEvidenceKeepsProtectedPackagesAcrossPages(t *testing.T) {
	for _, protectedOnFirstPage := range []int{0, 25, 50} {
		t.Run(strconv.Itoa(protectedOnFirstPage), func(t *testing.T) {
			fp := newStopResetFakePlatform(t)
			fp.operation.env["EVIDENCE_OWNER"] = "custom-evidence"
			fp.mu.Lock()
			for i := range 101 {
				name := "mca-evidence-demo-app"
				if i < protectedOnFirstPage || i == 100 {
					name = []string{"mca-evidence-mca", "mca-evidence-third-party", "coverage-third-party"}[i%3]
				}
				fp.fjPackages["custom-evidence"] = append(fp.fjPackages["custom-evidence"],
					struct{ Name, Version string }{name, strconv.Itoa(i)})
			}
			fp.mu.Unlock()
			client, err := fp.operation.newResetHTTPClient(fp.folderConfig())
			if err != nil {
				t.Fatal(err)
			}
			if err := client.preuvesSupprimer(fp.root, io.Discard); err != nil {
				t.Fatal(err)
			}
			fp.mu.Lock()
			defer fp.mu.Unlock()
			if len(fp.packagePages) < 6 || !slices.Equal(fp.packagePages[:4], []int{1, 2, 3, 4}) {
				t.Fatalf("pagination initiale ou relecture absente : %v", fp.packagePages)
			}
			remaining := fp.fjPackages["custom-evidence"]
			if len(remaining) != protectedOnFirstPage+1 {
				t.Fatalf("remaining packages: %v", remaining)
			}
			for _, pkg := range remaining {
				if pkg.Name == "mca-evidence-demo-app" {
					t.Fatalf("retained acceptance package: %v", pkg)
				}
			}
		})
	}
}

func TestResetRunsIndependentStepsInParallelUnlessRequested(t *testing.T) {
	for _, sequential := range []bool{false, true} {
		t.Run(strconv.FormatBool(sequential), func(t *testing.T) {
			started := make(chan string, 2)
			release := make(chan struct{})
			defer func() {
				select {
				case <-release:
				default:
					close(release)
				}
			}()
			step := func(label string) func(io.Writer) error {
				return func(w io.Writer) error {
					started <- label
					<-release
					_, err := io.WriteString(w, label)
					return err
				}
			}
			var output bytes.Buffer
			done := make(chan error, 1)
			go func() { done <- runIndependentResetSteps(sequential, &output, step("sonar"), step("proofs")) }()
			select {
			case <-started:
			case <-time.After(2 * time.Second):
				t.Fatal("no step started")
			}
			if sequential {
				select {
				case stage := <-started:
					t.Fatalf("%s started during the sequential step", stage)
				case <-time.After(25 * time.Millisecond):
				}
			} else {
				select {
				case <-started:
				case <-time.After(2 * time.Second):
					t.Fatal("second step did not start concurrently")
				}
			}
			close(release)
			if err := <-done; err != nil || output.String() != "sonarproofs" {
				t.Fatalf("output=%q, err=%v", &output, err)
			}
		})
	}
}

func TestResetEvidencePropagatesInventoryAndDeleteFailures(t *testing.T) {
	for _, tc := range []struct {
		mode    string
		want    string
		deletes int
	}{
		{mode: "http", want: "HTTP 502"},
		{mode: "json", want: "illisible"},
		{mode: "delete", want: "HTTP 403", deletes: 1},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			fp := newStopResetFakePlatform(t)
			fp.operation.env["EVIDENCE_OWNER"] = "custom-evidence"
			fp.mu.Lock()
			fp.packageError = tc.mode
			for i := range 51 {
				fp.fjPackages["custom-evidence"] = append(fp.fjPackages["custom-evidence"],
					struct{ Name, Version string }{"mca-evidence-demo-app", strconv.Itoa(i)})
			}
			fp.mu.Unlock()
			client, err := fp.operation.newResetHTTPClient(fp.folderConfig())
			if err != nil {
				t.Fatal(err)
			}
			err = client.preuvesSupprimer(fp.root, io.Discard)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want %q, got %v", tc.want, err)
			}
			fp.mu.Lock()
			defer fp.mu.Unlock()
			if fp.packageDeletes != tc.deletes {
				t.Fatalf("DELETE requests = %d, want %d", fp.packageDeletes, tc.deletes)
			}
		})
	}
}

func TestResetAcceptanceAccountsAcrossPages(t *testing.T) {
	for _, protectedOnFirstPage := range []int{0, 25, 50} {
		t.Run(strconv.Itoa(protectedOnFirstPage), func(t *testing.T) {
			fp := newStopResetFakePlatform(t)
			fp.operation.env["ADMIN_USER"] = "test-admin"
			fp.operation.env["CONTROLLER_USER"] = "recette-controller"
			fp.operation.env["RENOVATE_USER"] = "test-renovate"
			protected := []string{"test-admin", "recette-controller", "test-renovate", "dev1"}
			fp.mu.Lock()
			fp.fjUsers = nil
			var deleted []string
			for i := range 101 {
				if i < protectedOnFirstPage {
					login := fmt.Sprintf("dev-%d", i)
					if i < len(protected) {
						login = protected[i]
					}
					fp.fjUsers = append(fp.fjUsers, login)
					continue
				}
				prefix := []string{"test-", "recette-"}[i%2]
				login := prefix + strconv.Itoa(i)
				fp.fjUsers = append(fp.fjUsers, login)
				deleted = append(deleted, login)
			}
			if protectedOnFirstPage == 0 {
				fp.fjUsers = append(fp.fjUsers, protected...)
			}
			fp.mu.Unlock()
			client, err := fp.operation.newResetHTTPClient(fp.folderConfig())
			if err != nil {
				t.Fatal(err)
			}
			if err := client.comptesDeTestSupprimer(io.Discard); err != nil {
				t.Fatal(err)
			}
			fp.mu.Lock()
			defer fp.mu.Unlock()
			if len(fp.fjUserReads) < 6 || !slices.Equal(fp.fjUserReads[:5], []int{1, 2, 3, 4, 1}) {
				t.Fatalf("inventaire et relecture : %v", fp.fjUserReads)
			}
			if !slices.Equal(fp.fjUserDeletes, deleted) {
				t.Errorf("suppressions = %v, attendu %v", fp.fjUserDeletes, deleted)
			}
			for _, login := range protected {
				if !slices.Contains(fp.fjUsers, login) {
					t.Errorf("compte protégé absent : %s", login)
				}
			}
		})
	}
}

func TestResetAcceptanceAccountsFailures(t *testing.T) {
	for _, tc := range []struct {
		name, listError, disappear, want string
		deleteCode                       int
		wantDeletes                      int
	}{
		{name: "liste HTTP", listError: "http", want: "HTTP 502"},
		{name: "liste JSON", listError: "json", want: "illisible"},
		{name: "suppression refusée", deleteCode: http.StatusForbidden, want: "HTTP 403", wantDeletes: 1},
		{name: "cible résiduelle", deleteCode: http.StatusNoContent, want: "test-target subsiste", wantDeletes: 1},
		{name: "tiers disparu", disappear: "dev1", want: "dev1 a disparu", wantDeletes: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fp := newStopResetFakePlatform(t)
			fp.mu.Lock()
			fp.fjUsers = append(fp.fjUsers, "test-target", "dev1")
			fp.fjUserListError = tc.listError
			fp.fjUserDisappear = tc.disappear
			if tc.deleteCode != 0 {
				fp.fjUserDelCodes["test-target"] = tc.deleteCode
			}
			fp.mu.Unlock()
			client, err := fp.operation.newResetHTTPClient(fp.folderConfig())
			if err != nil {
				t.Fatal(err)
			}
			err = client.comptesDeTestSupprimer(io.Discard)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("erreur = %v, attendu %q", err, tc.want)
			}
			fp.mu.Lock()
			defer fp.mu.Unlock()
			if len(fp.fjUserDeletes) != tc.wantDeletes {
				t.Errorf("suppressions = %v, attendu %d", fp.fjUserDeletes, tc.wantDeletes)
			}
		})
	}
}
