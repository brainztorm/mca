package projects

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type parityHTTPFunc func(*http.Request) (*http.Response, error)

func (f parityHTTPFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func initBareAppsGitOps(t *testing.T, files map[string]string) string {
	t.Helper()
	bare := filepath.Join(t.TempDir(), "apps-gitops.git")
	work := filepath.Join(t.TempDir(), "apps-work")
	run := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=test",
			"GIT_AUTHOR_EMAIL=test@example.local",
			"GIT_COMMITTER_NAME=test",
			"GIT_COMMITTER_EMAIL=test@example.local",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v (%s)", args, err, string(out))
		}
	}
	if err := os.MkdirAll(bare, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(work, 0o755); err != nil {
		t.Fatal(err)
	}
	run(bare, "init", "--bare", "-b", "main")
	run(work, "init", "-b", "main")
	for rel, content := range files {
		full := filepath.Join(work, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run(work, "add", "-A")
	run(work, "commit", "-m", "init")
	run(work, "remote", "add", "origin", bare)
	run(work, "push", "-u", "origin", "main")
	return bare
}

func bareRepoTree(t *testing.T, bare string) []string {
	t.Helper()
	cmd := exec.Command("git", "--git-dir="+bare, "ls-tree", "-r", "--name-only", "main")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-tree: %v", err)
	}
	var res []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line != "" {
			res = append(res, line)
		}
	}
	return res
}

func makeCleanHTTPClient(repoPresent bool) *http.Client {
	present := repoPresent
	return &http.Client{Transport: parityHTTPFunc(func(req *http.Request) (*http.Response, error) {
		code, body := http.StatusNotFound, `{}`
		switch {
		case req.URL.Path == "/api/user":
			code, body = http.StatusOK, `{"login":"ci-admin"}`
		case req.URL.Path == "/api/system/status":
			code, body = http.StatusOK, `{"status":"UP"}`
		case req.URL.Path == "/api/projects/search":
			code, body = http.StatusOK, `{"components":[]}`
		case strings.HasPrefix(req.URL.Path, "/api/v1/repos/") && !strings.Contains(req.URL.Path, "/apps-gitops/"):
			if req.Method == http.MethodGet && present {
				code, body = http.StatusOK, `{"full_name":"ci-admin/app"}`
			} else if req.Method == http.MethodDelete {
				present = false
				code, body = http.StatusNoContent, ``
			}
		}
		return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
}

func TestRemoveProjectParityH197DefaultEnsureClusterChecksReadyz(t *testing.T) {
	t.Setenv("MCA_SANS_DEMARRAGE", "1")
	d := (&Deps{
		Config: Config{
			Root:        t.TempDir(),
			KubeContext: "mca-cluster-context",
			ForgejoHost: "forgejo.mca.local",
		},
		HasContext: func() bool { return true },
		RunKubectl: func(args ...string) (string, error) {
			return "", errors.New("connection refused")
		},
	}).normalize()
	err := d.EnsureCluster(true, &d.Config)
	if err == nil {
		t.Fatalf("H197 : EnsureCluster(true) doit détecter le cluster arrêté et tenter le démarrage (ou refuser sous MCA_SANS_DEMARRAGE=1)")
	}
}

func TestRemoveProjectParityH198RenovateStopsActiveJobsAndNonBlockingResume(t *testing.T) {
	bare := initBareAppsGitOps(t, map[string]string{"bases/demo-app/kustomization.yaml": "kind: Kustomization\n"})
	projectsFile := filepath.Join(t.TempDir(), "projects.yaml")
	if err := os.WriteFile(projectsFile, []byte("version: 1\nprojects:\n  - name: demo-app\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var deletedJobs []string
	var resumeAttempted bool
	var out, errBuf bytes.Buffer
	d := &Deps{
		Config: Config{
			Root:            t.TempDir(),
			ProjectsFile:    projectsFile,
			AdminUser:       "ci-admin",
			ControllerUser:  "mca-controller",
			KubeContext:     "mca-cluster-context",
			ForgejoHost:     "forgejo.test",
			GitOpsRemoteURL: bare,
			WoodpeckerHost:  "woodpecker.test",
			WoodpeckerToken: "tok",
			SonarHost:       "sonar.test",
		},
		HTTPClient:    makeCleanHTTPClient(false),
		Sleep:         func(time.Duration) {},
		EnsureCluster: func(bool, *Config) error { return nil },
		RunKubectl: func(args ...string) (string, error) {
			cmd := strings.Join(args, " ")
			switch {
			case strings.Contains(cmd, "get cronjob renovate"):
				return "true", nil
			case strings.Contains(cmd, "get jobs -o json"):
				return `{"items":[{"metadata":{"name":"renovate-1234"},"status":{}},{"metadata":{"name":"renovate-preflight"},"status":{}},{"metadata":{"name":"renovate-done"},"status":{"completionTime":"2026-11-30T10:00:00Z"}}]}`, nil
			case strings.Contains(cmd, "delete job"):
				deletedJobs = append(deletedJobs, cmd)
				return "", nil
			case strings.Contains(cmd, "get configmap mca-plateforme-etat"):
				return "production", nil
			case strings.Contains(cmd, `"suspend":false`):
				resumeAttempted = true
				return "", errors.New("patch refusé")
			case strings.Contains(cmd, "/api/state"):
				return `{"tasks":{}}`, nil
			case strings.Contains(cmd, "/api/admin/forget-project"):
				return `{"forgotten":{"tasks":0,"files":0}}`, nil
			case strings.HasPrefix(cmd, "get ns "):
				return "", errors.New("not found")
			}
			return "", nil
		},
	}
	if err := RemoveProjectBody(d, "app-x", &out, &errBuf); err != nil {
		t.Fatalf("H198 : un échec de réactivation Renovate ne doit pas faire échouer le retrait : %v", err)
	}
	joinedDel := strings.Join(deletedJobs, "\n")
	if !strings.Contains(joinedDel, "renovate-1234") {
		t.Fatalf("H198 : le Job Renovate actif renovate-1234 devait être arrêté, appels=%v", deletedJobs)
	}
	if strings.Contains(joinedDel, "renovate-preflight") {
		t.Fatalf("H198 : renovate-preflight ne devait pas être supprimé, appels=%v", deletedJobs)
	}
	if !strings.Contains(out.String(), "renovate-preflight") {
		t.Fatalf("H198 : avertissement renovate-preflight absent : %s", out.String())
	}
	if !resumeAttempted {
		t.Fatalf("H198 : la réactivation Renovate devait être tentée en production même si suspend était true")
	}
	if !strings.Contains(out.String(), "Renovate n'a pas pu être réactivé") {
		t.Fatalf("H198 : avertissement d'échec de reprise absent : %s", out.String())
	}
}

func TestRemoveProjectParityH200H201H202WithdrawReloadAndOrder(t *testing.T) {
	t.Run("H200_withdraw_before_reload_failure", func(t *testing.T) {
		bare := initBareAppsGitOps(t, map[string]string{"bases/demo-app/kustomization.yaml": "kind: Kustomization\n"})
		projectsFile := filepath.Join(t.TempDir(), "projects.yaml")
		orig := "version: 1\nprojects:\n  - name: demo-app\n\n  - name: app-x\n    repo: ci-admin/app-x\n"
		if err := os.WriteFile(projectsFile, []byte(orig), 0o644); err != nil {
			t.Fatal(err)
		}
		var out, errBuf bytes.Buffer
		d := &Deps{
			Config: Config{
				Root:            t.TempDir(),
				ProjectsFile:    projectsFile,
				AdminUser:       "ci-admin",
				ControllerUser:  "mca-controller",
				ForgejoHost:     "forgejo.test",
				GitOpsRemoteURL: bare,
				WoodpeckerHost:  "woodpecker.test",
				WoodpeckerToken: "tok",
				SonarHost:       "sonar.test",
			},
			HTTPClient:    makeCleanHTTPClient(false),
			Sleep:         func(time.Duration) {},
			EnsureCluster: func(bool, *Config) error { return nil },
			PauseRenovate: func(io.Writer) (func() error, error) { return func() error { return nil }, nil },
			ApplyLocalContr: func(string) error {
				return errors.New("échec tardif simulé")
			},
			RunKubectl: func(args ...string) (string, error) {
				cmd := strings.Join(args, " ")
				if strings.Contains(cmd, "/api/admin/forget-project") {
					return `{"forgotten":{"tasks":0,"files":0}}`, nil
				}
				return "", nil
			},
		}
		if err := RemoveProjectBody(d, "app-x", &out, &errBuf); err == nil {
			t.Fatal("erreur attendue sur ApplyLocalContr")
		}
		after, err := os.ReadFile(projectsFile)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(after), "app-x") {
			t.Fatalf("H200 : la déclaration de app-x devait déjà être retirée de projects.yaml avant le rechargement, contenu=%q", string(after))
		}
	})

	t.Run("H201_no_reload_when_unchanged", func(t *testing.T) {
		bare := initBareAppsGitOps(t, map[string]string{"bases/demo-app/kustomization.yaml": "kind: Kustomization\n"})
		projectsFile := filepath.Join(t.TempDir(), "projects.yaml")
		if err := os.WriteFile(projectsFile, []byte("version: 1\nprojects:\n  - name: demo-app\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		reloaded := false
		d := &Deps{
			Config: Config{
				Root:            t.TempDir(),
				ProjectsFile:    projectsFile,
				AdminUser:       "ci-admin",
				ControllerUser:  "mca-controller",
				ForgejoHost:     "forgejo.test",
				GitOpsRemoteURL: bare,
				WoodpeckerHost:  "woodpecker.test",
				WoodpeckerToken: "tok",
				SonarHost:       "sonar.test",
			},
			HTTPClient:      makeCleanHTTPClient(false),
			Sleep:           func(time.Duration) {},
			EnsureCluster:   func(bool, *Config) error { return nil },
			PauseRenovate:   func(io.Writer) (func() error, error) { return func() error { return nil }, nil },
			ApplyLocalContr: func(string) error { reloaded = true; return nil },
			RenovateConfig:  func(string) (string, error) { reloaded = true; return "{}", nil },
			RunKubectl: func(args ...string) (string, error) {
				cmd := strings.Join(args, " ")
				switch {
				case strings.Contains(cmd, "rollout restart"):
					reloaded = true
				case strings.Contains(cmd, "/api/state"):
					return `{"tasks":{}}`, nil
				case strings.Contains(cmd, "/api/admin/forget-project"):
					return `{"forgotten":{"tasks":0,"files":0}}`, nil
				case strings.HasPrefix(cmd, "get ns "):
					return "", errors.New("not found")
				}
				return "", nil
			},
		}
		if err := RemoveProjectBody(d, "app-absent", io.Discard, io.Discard); err != nil {
			t.Fatal(err)
		}
		if reloaded {
			t.Fatal("H201 : aucun rechargement ni redémarrage ne doit avoir lieu quand rien n'a changé")
		}
	})

	t.Run("H201_H202_order_apply_healthz_retry_and_nonblocking_trim", func(t *testing.T) {
		bare := initBareAppsGitOps(t, map[string]string{"bases/demo-app/kustomization.yaml": "kind: Kustomization\n"})
		projectsFile := filepath.Join(t.TempDir(), "projects.yaml")
		orig := "version: 1\nprojects:\n  - name: demo-app\n\n  - name: app-y\n    repo: ci-admin/app-y\n"
		if err := os.WriteFile(projectsFile, []byte(orig), 0o644); err != nil {
			t.Fatal(err)
		}
		var seq []string
		var patchedRenovate bool
		var appliedRenovate bool
		var argoAnnotated bool
		healthzCalls := 0
		nsChecks := 0
		var out, errBuf bytes.Buffer
		d := &Deps{
			Config: Config{
				Root:            t.TempDir(),
				ProjectsFile:    projectsFile,
				AdminUser:       "ci-admin",
				ControllerUser:  "mca-controller",
				ForgejoHost:     "forgejo.test",
				GitOpsRemoteURL: bare,
				WoodpeckerHost:  "woodpecker.test",
				WoodpeckerToken: "tok",
				SonarHost:       "sonar.test",
			},
			HTTPClient:    makeCleanHTTPClient(true),
			Sleep:         func(time.Duration) {},
			EnsureCluster: func(bool, *Config) error { return nil },
			PauseRenovate: func(io.Writer) (func() error, error) {
				return func() error {
					seq = append(seq, "resume-renovate")
					return nil
				}, nil
			},
			RenovateConfig: func(string) (string, error) {
				seq = append(seq, "renovate-config")
				return `{"repositories":["ci-admin/demo-app"]}`, nil
			},
			ApplyLocalContr: func(string) error {
				seq = append(seq, "apply-contract")
				return nil
			},
			TrimNodes: func() error {
				seq = append(seq, "trim-nodes")
				return errors.New("trim indisponible")
			},
			RunKubectl: func(args ...string) (string, error) {
				cmd := strings.Join(args, " ")
				switch {
				case strings.Contains(cmd, "patch configmap renovate-config"):
					patchedRenovate = true
				case strings.Contains(cmd, "apply -f"):
					appliedRenovate = true
				case strings.Contains(cmd, "annotate application"):
					argoAnnotated = true
				case strings.Contains(cmd, "/healthz"):
					healthzCalls++
					if healthzCalls < 3 {
						return "", errors.New("starting")
					}
					return `{"ok":true}`, nil
				case cmd == "get ns app-y-prod":
					nsChecks++
					if nsChecks == 1 {
						seq = append(seq, "ns-wait")
						return "namespace/app-y-prod", nil
					}
					return "", errors.New("not found")
				case strings.Contains(cmd, "/api/state"):
					return `{"tasks":{}}`, nil
				case strings.Contains(cmd, "/api/admin/forget-project"):
					return `{"forgotten":{"tasks":0,"files":0}}`, nil
				}
				return "", nil
			},
		}
		if err := RemoveProjectBody(d, "app-y", &out, &errBuf); err != nil {
			t.Fatalf("H201/H202 : retrait attendu vert malgré healthz lent et trim en échec : %v", err)
		}
		if patchedRenovate {
			t.Fatal("H201 : renovate-config ne doit pas être mis à jour par patch")
		}
		if !appliedRenovate {
			t.Fatal("H201 : renovate-config doit être appliqué via kubectl apply -f")
		}
		if healthzCalls != 3 {
			t.Fatalf("H201 : healthz devait être retenté jusqu'à succès (3 appels), obtenu %d", healthzCalls)
		}
		if argoAnnotated {
			t.Fatal("H202 : aucun rafraîchissement forcé Argo CD ne doit être posé")
		}
		idxReno := slices.Index(seq, "renovate-config")
		idxContr := slices.Index(seq, "apply-contract")
		if idxReno < 0 || idxContr < 0 || idxReno >= idxContr {
			t.Fatalf("H201 : renovate-config doit précéder apply-contract, ordre=%v", seq)
		}
		idxNS := slices.Index(seq, "ns-wait")
		idxResume := slices.Index(seq, "resume-renovate")
		idxTrim := slices.Index(seq, "trim-nodes")
		if idxNS < 0 || idxResume < 0 || idxTrim < 0 || idxNS >= idxResume || idxResume >= idxTrim {
			t.Fatalf("H202 : ordre attendu ns-wait -> resume-renovate -> trim-nodes, obtenu %v", seq)
		}
		if !strings.Contains(out.String(), "espace des VM non rendu au Mac") {
			t.Fatalf("H202 : avertissement d'échec trim absent : %s", out.String())
		}
	})
}

func TestRemoveProjectParityH203UIGitOpsAndDemoMcsUI(t *testing.T) {
	t.Run("clone_mca62_refuses_demo_ui_when_published", func(t *testing.T) {
		var wpCalled bool
		d := &Deps{
			Config: Config{
				Root:           t.TempDir(),
				ClusterName:    "clone-mca62",
				AdminUser:      "ci-admin",
				ForgejoHost:    "forgejo.test",
				WoodpeckerHost: "woodpecker.test",
				SonarHost:      "sonar.test",
			},
			EnsureCluster: func(bool, *Config) error { return nil },
			LoadWoodpeckerTok: func() (string, error) {
				wpCalled = true
				return "tok", nil
			},
			RunKubectl: func(args ...string) (string, error) {
				cmd := strings.Join(args, " ")
				if strings.Contains(cmd, "get configmap mca-projects") {
					return "version: 1\nprojects:\n  - name: demo-app\n  - name: demo-ui\n", nil
				}
				return "", nil
			},
		}
		err := RemoveProjectBody(d, "demo-ui", io.Discard, io.Discard)
		if err == nil || !strings.Contains(err.Error(), "ui-governance disable") {
			t.Fatalf("H203 : refus attendu tant que demo-ui est dans le contrat publié, obtenu %v", err)
		}
		if wpCalled {
			t.Fatal("H203 : le contrôle du contrat publié doit intervenir avant Woodpecker")
		}
	})

	t.Run("demo_mcs_ui_unsets_ui_runner_when_last_ui_project_removed", func(t *testing.T) {
		bare := initBareAppsGitOps(t, map[string]string{"bases/demo-app/kustomization.yaml": "kind: Kustomization\n"})
		projectsFile := filepath.Join(t.TempDir(), "projects.yaml")
		orig := "version: 1\nprojects:\n  - name: demo-app\n    repo: ci-admin/demo-app\n\n  - name: demo-mcs-ui\n    repo: ci-admin/demo-mcs-ui\n    ui:\n      command: npm run test:ui\n"
		if err := os.WriteFile(projectsFile, []byte(orig), 0o644); err != nil {
			t.Fatal(err)
		}
		var unsetCalled bool
		d := &Deps{
			Config: Config{
				Root:            t.TempDir(),
				ProjectsFile:    projectsFile,
				AdminUser:       "ci-admin",
				ControllerUser:  "mca-controller",
				ForgejoHost:     "forgejo.test",
				GitOpsRemoteURL: bare,
				WoodpeckerHost:  "woodpecker.test",
				WoodpeckerToken: "tok",
				SonarHost:       "sonar.test",
			},
			HTTPClient:      makeCleanHTTPClient(true),
			Sleep:           func(time.Duration) {},
			EnsureCluster:   func(bool, *Config) error { return nil },
			PauseRenovate:   func(io.Writer) (func() error, error) { return func() error { return nil }, nil },
			ApplyLocalContr: func(string) error { return nil },
			RunKubectl: func(args ...string) (string, error) {
				cmd := strings.Join(args, " ")
				switch {
				case strings.Contains(cmd, "set env deployment/mca-controller MCA_IMAGE_UI_RUNNER-"):
					unsetCalled = true
				case strings.Contains(cmd, "/api/state"):
					return `{"tasks":{}}`, nil
				case strings.Contains(cmd, "/api/admin/forget-project"):
					return `{"forgotten":{"tasks":0,"files":0}}`, nil
				case strings.HasPrefix(cmd, "get ns "):
					return "", errors.New("not found")
				}
				return "", nil
			},
		}
		if err := RemoveProjectBody(d, "demo-mcs-ui", io.Discard, io.Discard); err != nil {
			t.Fatal(err)
		}
		if !unsetCalled {
			t.Fatal("H203 : MCA_IMAGE_UI_RUNNER- devait être retirée après suppression du dernier projet UI")
		}
	})
}

func TestRemoveProjectParityH204DemoMcsPublic(t *testing.T) {
	t.Run("full_public_removal_path", func(t *testing.T) {
		bare := initBareAppsGitOps(t, map[string]string{
			"bases/demo-app/kustomization.yaml":             "kind: Kustomization\n",
			"bases/demo-public/kustomization.yaml":      "kind: Kustomization\n",
			"production/demo-public/kustomization.yaml": "kind: Kustomization\n",
			"previews/demo-public-pr4-r1/app.yaml":      "kind: ConfigMap\n",
			"previews/demo-public-notes/keep.yaml":      "kind: ConfigMap\n",
		})
		localProjects := filepath.Join(t.TempDir(), "projects.yaml")
		if err := os.WriteFile(localProjects, []byte("version: 1\nprojects:\n  - name: demo-app\n    repo: ci-admin/demo-app\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		liveProjectsYAML := "version: 1\nprojects:\n  - name: demo-app\n    repo: ci-admin/demo-app\n\n  - name: demo-public\n    repo: ci-admin/demo-public\n    ui:\n      command: npm test\n"

		var (
			pauseCalled      bool
			renovateCfgUsed  bool
			trimCalled       bool
			deletedRenoJob   bool
			deletedRenoCM    bool
			deletedWorkerJob bool
			unsetUIRunner    bool
			deletedPublicCM  bool
			appliedContent   string
			workerDeleted    bool
		)
		var out, errBuf bytes.Buffer
		d := &Deps{
			Config: Config{
				Root:            t.TempDir(),
				ProjectsFile:    localProjects,
				AdminUser:       "ci-admin",
				ControllerUser:  "mca-controller",
				ForgejoHost:     "forgejo.test",
				GitOpsRemoteURL: bare,
				WoodpeckerHost:  "woodpecker.test",
				WoodpeckerToken: "tok",
				SonarHost:       "sonar.test",
			},
			HTTPClient:    makeCleanHTTPClient(false),
			Sleep:         func(time.Duration) {},
			EnsureCluster: func(bool, *Config) error { return nil },
			PauseRenovate: func(io.Writer) (func() error, error) {
				pauseCalled = true
				return func() error { return nil }, nil
			},
			RenovateConfig: func(string) (string, error) {
				renovateCfgUsed = true
				return "{}", nil
			},
			ApplyLocalContr: func(path string) error {
				raw, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				appliedContent = string(raw)
				return nil
			},
			TrimNodes: func() error {
				trimCalled = true
				return nil
			},
			RunKubectl: func(args ...string) (string, error) {
				cmd := strings.Join(args, " ")
				switch {
				case strings.Contains(cmd, "get configmap mca-projects"):
					return liveProjectsYAML, nil
				case strings.Contains(cmd, "delete job renovate-demo-public"):
					deletedRenoJob = true
				case strings.Contains(cmd, "delete configmap renovate-demo-public"):
					deletedRenoCM = true
				case strings.Contains(cmd, "-n mca-workers get jobs"):
					if workerDeleted {
						return "", nil
					}
					return "repair-demo-public-4-abcdef012345\trepair\nrepair-other-4-abcdef012345\trepair\n", nil
				case strings.Contains(cmd, "-n mca-workers delete job repair-demo-public-4-abcdef012345"):
					deletedWorkerJob = true
					workerDeleted = true
				case strings.Contains(cmd, "get configmap mca-demo-public"):
					return "local/ui-runner:1", nil
				case strings.Contains(cmd, "MCA_IMAGE_UI_RUNNER:-"):
					return "local/ui-runner:1", nil
				case strings.Contains(cmd, "set env deployment/mca-controller MCA_IMAGE_UI_RUNNER-"):
					unsetUIRunner = true
				case strings.Contains(cmd, "delete configmap mca-demo-public"):
					deletedPublicCM = true
				case strings.Contains(cmd, "/api/state"):
					return `{"tasks":{},"security_debt":{},"demo_hold":{}}`, nil
				case strings.Contains(cmd, "/api/admin/forget-project"):
					return `{"forgotten":{"tasks":1,"files":0}}`, nil
				case strings.HasPrefix(cmd, "get ns "):
					return "", errors.New("not found")
				}
				return "", nil
			},
		}

		if err := RemoveProjectBody(d, "demo-public", &out, &errBuf); err != nil {
			t.Fatalf("H204 : retrait public attendu vert, obtenu %v (stderr=%s)", err, errBuf.String())
		}
		if pauseCalled {
			t.Fatal("H204 : demo-public ne doit pas suspendre le CronJob Renovate global")
		}
		if !deletedRenoJob || !deletedRenoCM {
			t.Fatalf("H204 : job/cm renovate-demo-public devaient être supprimés (job=%v cm=%v)", deletedRenoJob, deletedRenoCM)
		}
		if renovateCfgUsed {
			t.Fatal("H204 : renovate-config ne doit pas être réécrit pour demo-public")
		}
		if trimCalled {
			t.Fatal("H204 : trim_nodes ne doit pas être lancé pour demo-public")
		}
		if !strings.Contains(appliedContent, "demo-app") || strings.Contains(appliedContent, "demo-public") {
			t.Fatalf("H204 : le contrat appliqué devait venir du contrat live sans demo-public : %q", appliedContent)
		}
		if !deletedWorkerJob {
			t.Fatal("H204 : le Job worker repair-demo-public-4-abcdef012345 devait être retiré")
		}
		if !unsetUIRunner || !deletedPublicCM {
			t.Fatalf("H204 : restauration du runner UI attendue (unset=%v delCM=%v)", unsetUIRunner, deletedPublicCM)
		}
		files := bareRepoTree(t, bare)
		if slices.Contains(files, "previews/demo-public-pr4-r1/app.yaml") {
			t.Fatalf("H204 : preview exacte demo-public-pr4-r1 devait être supprimée : %v", files)
		}
		if !slices.Contains(files, "previews/demo-public-notes/keep.yaml") {
			t.Fatalf("H204 : répertoire hors motif exact devait être conservé : %v", files)
		}
	})

	t.Run("public_traces_and_unconfirmed_forget", func(t *testing.T) {
		bare := initBareAppsGitOps(t, map[string]string{"bases/demo-app/kustomization.yaml": "kind: Kustomization\n"})
		localProjects := filepath.Join(t.TempDir(), "projects.yaml")
		if err := os.WriteFile(localProjects, []byte("version: 1\nprojects:\n  - name: demo-app\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		var out, errBuf bytes.Buffer
		d := &Deps{
			Config: Config{
				Root:            t.TempDir(),
				ProjectsFile:    localProjects,
				AdminUser:       "ci-admin",
				ControllerUser:  "mca-controller",
				ForgejoHost:     "forgejo.test",
				GitOpsRemoteURL: bare,
				WoodpeckerHost:  "woodpecker.test",
				WoodpeckerToken: "tok",
				SonarHost:       "sonar.test",
			},
			HTTPClient:    makeCleanHTTPClient(false),
			Sleep:         func(time.Duration) {},
			EnsureCluster: func(bool, *Config) error { return nil },
			RunKubectl: func(args ...string) (string, error) {
				cmd := strings.Join(args, " ")
				switch {
				case strings.Contains(cmd, "get configmap mca-projects"):
					return "version: 1\nprojects:\n  - name: demo-app\n", nil
				case strings.Contains(cmd, "-n mca-workers get jobs"):
					return "", nil
				case strings.Contains(cmd, "/api/state"):
					return `{"tasks":{},"security_debt":{},"demo_hold":{"demo-public":{"pipelines":"retenus"}}}`, nil
				case strings.Contains(cmd, "/api/admin/forget-project"):
					return `{}`, nil
				case strings.HasPrefix(cmd, "get ns "):
					return "", errors.New("not found")
				}
				return "", nil
			},
		}
		err := RemoveProjectBody(d, "demo-public", &out, &errBuf)
		if err == nil {
			t.Fatal("H204 : NO-GO attendu sur oubli non confirmé et demo_hold résiduel")
		}
		errOut := errBuf.String()
		if !strings.Contains(errOut, "oubli du projet par le contrôleur non confirmé") {
			t.Fatalf("H204 : trace d'oubli non confirmé absente : %s", errOut)
		}
		if !strings.Contains(errOut, "retenue de démonstration de demo-public dans le contrôleur") {
			t.Fatalf("H204 : trace demo_hold absente : %s", errOut)
		}
	})
}
