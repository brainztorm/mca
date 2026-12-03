package controller

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"

	"github.com/brainztorm/mca/code/internal/core"
	"github.com/brainztorm/mca/code/internal/store"
)

const testProjectsYAML = `defaults:
  protected_paths:
    - ".woodpecker*"
projects:
  - name: demo-app
    repo: mca/demo-app
    enabled: true
    default_branch: main
    auto_merge: false
    manifests:
      - package.json
    lockfiles:
      - package-lock.json
    build:
      install: npm ci
      test: npm test
    paths:
      agent_modifiable:
        - "src/**"
    limits:
      repair_timeout_seconds: 300
      repair_cpu: "1"
      repair_memory: 2Gi
      ui_timeout_seconds: 180
    runtime:
      readiness_timeout_seconds: 60
      health_path: /health
      port: 3000
      workload: demo-app
      production_namespace: demo-app
    security:
      osv:
        mode: progressive
        lockfile: package-lock.json
`

func newTestApp(t *testing.T, forgejoURL string) *App {
	t.Helper()
	t.Setenv("MCA_IMAGE_CI_TOOLS", "registry.mca.local/ci-tools:test")
	t.Setenv("MCA_IMAGE_REPAIR_NODE", "registry.mca.local/repair-node:test")
	t.Setenv("MCA_IMAGE_SONAR_SCANNER", "registry.mca.local/sonar-scanner:test")
	t.Setenv("MCA_IMAGE_UI_RUNNER", "registry.mca.local/ui-runner:test")
	tmp := t.TempDir()
	projFile := filepath.Join(tmp, "projects.yaml")
	if err := os.WriteFile(projFile, []byte(testProjectsYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := LoadConfig()
	cfg.StateDir = tmp
	cfg.ProjectsFile = projFile
	cfg.APIToken = "test-secret-token"
	cfg.ForgejoAPI = forgejoURL
	cfg.ForgejoToken = "fj-token"
	cfg.MergeRetries = 1
	cfg.InfraRetryDelaySeconds = 1
	cfg.PromotionRetryMaxSeconds = 10
	app, err := NewApp(cfg)
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	return app
}

func doReq(t *testing.T, app *App, method, target, token string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, bytes.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)
	return rec
}

func TestHealthzAndStateView(t *testing.T) {
	app := newTestApp(t, "http://127.0.0.1:1")

	rec := doReq(t, app, http.MethodGet, "/healthz", "", nil)
	if rec.Code != 200 {
		t.Fatalf("GET /healthz: code=%d body=%s", rec.Code, rec.Body.String())
	}
	var hz HealthzResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &hz); err != nil {
		t.Fatalf("unmarshal healthz: %v", err)
	}
	if hz.Status != "ok" {
		t.Fatalf("unexpected healthz: %+v", hz)
	}

	// GET /api/state sans authentification -> 401
	unauth := doReq(t, app, http.MethodGet, "/api/state", "", nil)
	if unauth.Code != 401 {
		t.Fatalf("GET /api/state unauth: got %d want 401", unauth.Code)
	}

	// Crée une tâche avec workers + jobs_spec et vérifie qu'ils sont retirés de /api/state
	app.S.Mu.Lock()
	task := app.S.Task("mca/demo-app", 7)
	task.Workers = map[string]*store.WorkerRecord{
		"repair-demo-app-7-abc": {Kind: "repair", TokenSHA: "deadbeef", Expires: 9999999999},
	}
	task.JobsSpec = map[string]*store.JobSpec{
		"repair-demo-app-7-abc": {Repo: "mca/demo-app", PR: 7, SHA: "abc"},
	}
	if err := app.S.Save(); err != nil {
		t.Fatalf("save: %v", err)
	}
	app.S.Mu.Unlock()

	auth := doReq(t, app, http.MethodGet, "/api/state", "test-secret-token", nil)
	if auth.Code != 200 {
		t.Fatalf("GET /api/state: code=%d body=%s", auth.Code, auth.Body.String())
	}
	bodyStr := auth.Body.String()
	if strings.Contains(bodyStr, `"workers"`) || strings.Contains(bodyStr, `"jobs_spec"`) {
		t.Fatalf("GET /api/state must strip workers and jobs_spec: %s", bodyStr)
	}
	for _, nullField := range []string{`"head_sha":null`, `"pipeline":null`, `"active_job":null`, `"preview":null`, `"merge":null`, `"promotion":null`} {
		if !strings.Contains(bodyStr, nullField) {
			t.Fatalf("GET /api/state missing explicit null field %s in %s", nullField, bodyStr)
		}
	}
}

func TestRouterHTTPContracts(t *testing.T) {
	app := newTestApp(t, "http://127.0.0.1:1")

	// 404 Not Found
	r404 := doReq(t, app, http.MethodGet, "/api/does-not-exist", "", nil)
	if r404.Code != 404 || !strings.Contains(r404.Body.String(), `"Not Found"`) {
		t.Fatalf("404 contract failed: code=%d body=%s", r404.Code, r404.Body.String())
	}

	// 405 Method Not Allowed + Allow header
	r405 := doReq(t, app, http.MethodDelete, "/healthz", "", nil)
	if r405.Code != 405 || !strings.Contains(r405.Header().Get("Allow"), "GET") {
		t.Fatalf("405 contract failed: code=%d Allow=%q body=%s", r405.Code, r405.Header().Get("Allow"), r405.Body.String())
	}

	// 307 trailing slash redirect
	r307 := doReq(t, app, http.MethodGet, "/healthz/", "", nil)
	if r307.Code != 307 || !strings.HasSuffix(r307.Header().Get("Location"), "/healthz") {
		t.Fatalf("307 contract failed: code=%d Location=%q", r307.Code, r307.Header().Get("Location"))
	}

	// C-043 : validation du corps JSON avant authentification (422 même sans Bearer)
	r422 := doReq(t, app, http.MethodPost, "/api/candidate/policy", "", []byte(`["not-an-object"]`))
	if r422.Code != 422 {
		t.Fatalf("C-043 validation-before-auth failed: got %d want 422 body=%s", r422.Code, r422.Body.String())
	}
}

func TestWoodpeckerExtensionSignatureRefusal(t *testing.T) {
	app := newTestApp(t, "http://127.0.0.1:1")
	payload := []byte(`{"repo":{"full_name":"mca/demo-app"},"pipeline":{"event":"pull_request","number":1}}`)
	rec := doReq(t, app, http.MethodPost, "/extension/woodpecker", "", payload)
	if rec.Code != 403 {
		t.Fatalf("expected 403 without valid HTTP signature, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestMainVerifyContracts(t *testing.T) {
	app := newTestApp(t, "http://127.0.0.1:1")

	app.S.Mu.Lock()
	app.S.Data.EnsureMergedSHAs().Set("aaaa111122223333", "mca/demo-app#1")
	app.S.Data.Baselines["demo-app"] = &store.Baseline{SHA: "bbbb111122223333", Validated: store.Some(true), T: store.Timestamp(time.Now().Unix())}
	app.S.Mu.Unlock()

	// 1. SHA fusionné par MCA -> 200
	r1 := doReq(t, app, http.MethodPost, "/api/main/verify", "test-secret-token",
		[]byte(`{"repo":"mca/demo-app","sha":"aaaa111122223333","pipeline":10}`))
	if r1.Code != 200 || !strings.Contains(r1.Body.String(), `"commit issu d'une validation MCA"`) {
		t.Fatalf("merged_shas verify failed: code=%d body=%s", r1.Code, r1.Body.String())
	}

	// 2. SHA baseline initiale -> 200
	r2 := doReq(t, app, http.MethodPost, "/api/main/verify", "test-secret-token",
		[]byte(`{"repo":"mca/demo-app","sha":"bbbb111122223333","pipeline":11}`))
	if r2.Code != 200 || !strings.Contains(r2.Body.String(), `"baseline initiale (non promue, non validée)"`) {
		t.Fatalf("baseline verify failed: code=%d body=%s", r2.Code, r2.Body.String())
	}

	// 3. SHA inconnu -> 409 + violation enregistrée + projet stoppé (halted)
	r3 := doReq(t, app, http.MethodPost, "/api/main/verify", "test-secret-token",
		[]byte(`{"repo":"mca/demo-app","sha":"cccc999988887777","pipeline":12}`))
	if r3.Code != 409 {
		t.Fatalf("unknown sha expected 409, got %d body=%s", r3.Code, r3.Body.String())
	}
	app.S.Mu.Lock()
	nViol := len(app.S.Data.Violations)
	app.S.Mu.Unlock()
	if nViol != 1 {
		t.Fatalf("expected 1 violation, got %d", nViol)
	}
}

func TestWorkerJobAndLockRefreshJobTypedK8s(t *testing.T) {
	job := workerJob("repair-demo-1-abcdef", "repair", "registry.mca.local/repair:latest",
		[]string{"/usr/local/bin/mca-worker-repair"},
		[]corev1.EnvVar{{Name: "MCA_JOB_NAME", Value: "repair-demo-1-abcdef"}},
		"1", "2Gi", 300)
	if job.Namespace != workersNS || job.Spec.BackoffLimit == nil || *job.Spec.BackoffLimit != 0 {
		t.Fatalf("unexpected job spec: %+v", job)
	}
	if len(job.Spec.Template.Spec.InitContainers) != 1 || job.Spec.Template.Spec.InitContainers[0].Name != "netpol-gate" {
		t.Fatalf("missing netpol-gate init container")
	}
	sc := job.Spec.Template.Spec.Containers[0].SecurityContext
	if sc == nil || sc.RunAsNonRoot == nil || !*sc.RunAsNonRoot || sc.ReadOnlyRootFilesystem == nil || !*sc.ReadOnlyRootFilesystem {
		t.Fatalf("invalid worker securityContext: %+v", sc)
	}

	cj := &batchv1.CronJob{
		ObjectMeta: metav1.ObjectMeta{Name: "renovate", UID: types.UID("uid-123")},
		Spec: batchv1.CronJobSpec{
			JobTemplate: batchv1.JobTemplateSpec{
				Spec: batchv1.JobSpec{
					Template: corev1.PodTemplateSpec{
						ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app": "renovate"}},
						Spec: corev1.PodSpec{
							Containers: []corev1.Container{
								{Name: "renovate", Env: []corev1.EnvVar{{Name: "KEEP_ME", Value: "1"}}},
							},
						},
					},
				},
			},
		},
	}
	lrJob := lockRefreshJob(cj, "mca/demo-app", "demo-app")
	if lrJob == nil {
		t.Fatal("lockRefreshJob returned nil")
	}
	if lrJob.Labels["mca.io/lock-refresh"] != "demo-app" || len(lrJob.OwnerReferences) != 1 || lrJob.OwnerReferences[0].UID != types.UID("uid-123") {
		t.Fatalf("unexpected lockRefreshJob metadata: %+v", lrJob.ObjectMeta)
	}
	foundRepos, foundLock, foundKeep := false, false, false
	for _, ev := range lrJob.Spec.Template.Spec.Containers[0].Env {
		switch ev.Name {
		case "RENOVATE_REPOSITORIES":
			foundRepos = ev.Value == `["mca/demo-app"]`
		case "RENOVATE_LOCK_FILE_MAINTENANCE":
			foundLock = strings.Contains(ev.Value, `"enabled": true`)
		case "KEEP_ME":
			foundKeep = ev.Value == "1"
		}
	}
	if !foundRepos || !foundLock || !foundKeep {
		t.Fatalf("missing expected env vars in lockRefreshJob: repos=%v lock=%v keep=%v", foundRepos, foundLock, foundKeep)
	}
}

func TestC141RecoveryCheckpoints(t *testing.T) {
	// Serveur Forgejo factice minimal : renvoie une PR fermée/fusionnée pour vérifier le jalon 2 (merge_accepted)
	doneCh := make(chan string, 32)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case doneCh <- r.Method + " " + r.URL.Path:
		default:
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/branches/main"):
			_, _ = w.Write([]byte(`{"commit":{"id":"main-before"}}`))
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/pulls/"):
			_, _ = w.Write([]byte(`{"number":42,"state":"closed","merged":false,"head":{"sha":"deadbeef1234","ref":"renovate/x"}}`))
		case strings.Contains(r.URL.Path, "/raw/"):
			w.WriteHeader(503)
			_, _ = w.Write([]byte(`{"message":"unavailable"}`))
		default:
			w.WriteHeader(200)
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer srv.Close()

	app := newTestApp(t, srv.URL)

	// Jalon 2 (C-141) : auto_merge=false ET platform_pause, MAIS merge_accepted présent -> reconcileMerges DOIT reprendre
	app.S.Mu.Lock()
	app.S.Data.PlatformPause = &store.PlatformPause{Pose: store.Timestamp(time.Now().Unix()), Par: "test"}
	task := app.S.Task("mca/demo-app", 42)
	task.State = store.TaskStateValidated
	task.HeadSHA = strPtr("deadbeef1234")
	task.Digest = strPtr("sha256:1111")
	task.MergeAccepted = &store.MergeAccepted{SHA: "deadbeef1234", PreviousMain: strPtr("main-before"), T: store.Timestamp(time.Now().Unix())}
	app.S.Mu.Unlock()

	app.reconcileMerges(task)
	select {
	case req := <-doneCh:
		if !strings.Contains(req, "/pulls/42") && !strings.Contains(req, "/branches/main") {
			t.Fatalf("unexpected Forgejo call during merge_accepted resume: %s", req)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("C-141 checkpoint 2 failed: merge_accepted did not bypass auto_merge=false and platform_pause")
	}

	// Attendre la fin du vol en cours pour éviter toute course avec la fermeture du serveur factice
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		app.S.Mu.Lock()
		busy := app.inFlight[store.TaskKey("mca/demo-app", 42)]
		app.S.Mu.Unlock()
		if !busy {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	// Jalon 5 (C-141) : promotion.state == rolling-back DOIT contourner halted
	app.S.Mu.Lock()
	app.S.Data.EnsureHalted()["demo-app"] = store.NewHaltedEntry("violation précédente")
	tRB := app.S.Task("mca/demo-app", 43)
	tRB.State = store.TaskStateMerged
	tRB.HeadSHA = strPtr("aaaa5555")
	tRB.Digest = strPtr("sha256:2222")
	tRB.Promotion = &store.Promotion{
		State:          store.PromotionStateRollingBack,
		PreviousDigest: store.Some("sha256:0000"),
		Reason:         "crash au démarrage",
	}
	// Empêcher la goroutine de toucher git/Forgejo en revendiquant temporairement ou en vérifiant la décision :
	// Si reconcileMerges contourne halted, il revendique inFlight puis appelle resumeStuck.
	app.S.Mu.Unlock()

	app.reconcileMerges(tRB)
	// resumeStuck pour rolling-back s'exécute en goroutine et échoue proprement (pas de dépôt gitops configuré) -> planifie promotion_retry !
	deadline = time.Now().Add(3 * time.Second)
	var gotRetry bool
	for time.Now().Before(deadline) {
		app.S.Mu.Lock()
		busy := app.inFlight[store.TaskKey("mca/demo-app", 43)]
		if !busy && (tRB.PromotionRetry != nil || tRB.State == store.TaskStateEscalated) {
			gotRetry = true
			app.S.Mu.Unlock()
			break
		}
		app.S.Mu.Unlock()
		time.Sleep(10 * time.Millisecond)
	}
	if !gotRetry {
		t.Fatal("C-141 checkpoint 5 failed: rolling-back did not bypass halted")
	}
}

func TestA3UIAgentReportPrefixEvidenceCheckAndFullArchive(t *testing.T) {
	var upMu sync.Mutex
	uploaded := map[string][]byte{}
	forge := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/generic/") {
			parts := strings.Split(r.URL.Path, "/")
			name := parts[len(parts)-1]
			if r.Method == http.MethodPut {
				data, _ := io.ReadAll(r.Body)
				upMu.Lock()
				uploaded[name] = data
				upMu.Unlock()
				w.WriteHeader(http.StatusCreated)
				return
			}
			if r.Method == http.MethodGet {
				upMu.Lock()
				data, ok := uploaded[name]
				upMu.Unlock()
				if ok {
					w.WriteHeader(http.StatusOK)
					_, _ = w.Write(data)
					return
				}
			}
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer forge.Close()

	app := newTestApp(t, forge.URL)
	origYAML, err := os.ReadFile(app.Cfg.ProjectsFile)
	if err != nil {
		t.Fatalf("read projects.yaml: %v", err)
	}
	uiAddon := "\n    ui:\n      ai:\n        enabled: true\n        required: true\n        journeys:\n          - id: j1\n            description: check\n"
	if err := os.WriteFile(app.Cfg.ProjectsFile, append(origYAML, []byte(uiAddon)...), 0o600); err != nil {
		t.Fatalf("write projects.yaml: %v", err)
	}
	pf, err := core.LoadProjectsYAML(append(origYAML, []byte(uiAddon)...))
	if err != nil {
		t.Fatalf("LoadProjectsYAML: %v", err)
	}
	app.Projects = pf

	tok := "tok-ui-a3"
	sum := sha256.Sum256([]byte(tok))
	tokSHA := hex.EncodeToString(sum[:])

	app.S.Mu.Lock()
	task := app.S.Task("mca/demo-app", 12)
	sha := "abc1234"
	pipe := int64(5)
	task.HeadSHA = &sha
	task.Pipeline = &pipe
	task.UIJob = "ui-job-1"
	task.Workers = map[string]*store.WorkerRecord{
		"ui-job-1": {
			Kind:     "ui",
			TokenSHA: tokSHA,
			Expires:  nowF() + 3600,
			SHA:      store.Some(sha),
		},
	}
	app.S.Mu.Unlock()

	// 1. Téléverser une capture via /api/worker/ui-artifact
	reqArt := httptest.NewRequest(http.MethodPost, "/api/worker/ui-artifact?name=home.png", bytes.NewReader([]byte("PNGDATA")))
	reqArt.Header.Set("Authorization", "Bearer "+tok)
	wArt := httptest.NewRecorder()
	app.ServeHTTP(wArt, reqArt)
	if wArt.Code != http.StatusOK {
		t.Fatalf("ui-artifact status = %d body=%s", wArt.Code, wArt.Body.String())
	}

	// 2. Rapport citant une capture absente ("missing.png") + clé supplémentaire + non-ASCII
	reportBody := `{"extra_meta":"vérifié","status":"pass","candidate":{"sha":"abc1234","digest":"","url":"https://pr-12.local"},"journeys":[{"id":"j1","executed":true,"screenshots":["home.png","missing.png"]}],"console_errors":[]}`
	reqRep := httptest.NewRequest(http.MethodPost, "/api/worker/ui-report", strings.NewReader(reportBody))
	reqRep.Header.Set("Authorization", "Bearer "+tok)
	wRep := httptest.NewRecorder()
	app.ServeHTTP(wRep, reqRep)
	if wRep.Code != http.StatusOK {
		t.Fatalf("ui-report status = %d body=%s", wRep.Code, wRep.Body.String())
	}

	// R2 : capture manquante -> verdict forcé inconclusive avec raison exacte
	app.S.Mu.Lock()
	uiRes := task.Results.UIAI
	app.S.Mu.Unlock()
	if uiRes == nil {
		t.Fatalf("expected task.Results.UI populated")
	}
	if uiRes.Verdict != "inconclusive" {
		t.Errorf("verdict = %q, want inconclusive", uiRes.Verdict)
	}
	wantWhy := "capture citée dans le rapport mais absente des preuves du job"
	if uiRes.Why != wantWhy {
		t.Errorf("why = %q, want %q", uiRes.Why, wantWhy)
	}

	// R1 : capture archivée sous préfixe ui-ai- ; R3 : ui-ai-report.json conserve toutes les clés et l'ordre
	upMu.Lock()
	defer upMu.Unlock()
	if string(uploaded["ui-ai-home.png"]) != "PNGDATA" {
		t.Errorf("expected uploaded ui-ai-home.png, got keys %v", uploaded)
	}
	repData, ok := uploaded["ui-ai-report.json"]
	if !ok {
		t.Fatalf("expected uploaded ui-ai-report.json, got keys %v", uploaded)
	}
	s := string(repData)
	if !strings.Contains(s, `"extra_meta": "v\u00e9rifi\u00e9"`) {
		t.Errorf("ui-ai-report.json truncated or not ASCII:\n%s", s)
	}
	if strings.Index(s, `"extra_meta"`) > strings.Index(s, `"status"`) {
		t.Errorf("ui-ai-report.json sorted keys unexpectedly:\n%s", s)
	}
}

func TestA3KubeCreateJobExplicitHostIsolation(t *testing.T) {
	// C-069 : hostNetwork: false et hostPID: false doivent figurer explicitement dans le JSON soumis à Kubernetes
	job := &batchv1.Job{
		TypeMeta:   metav1.TypeMeta{APIVersion: "batch/v1", Kind: "Job"},
		ObjectMeta: metav1.ObjectMeta{Name: "worker-test", Namespace: "mca-workers"},
		Spec: batchv1.JobSpec{
			Template: corev1.PodTemplateSpec{
				Spec: corev1.PodSpec{
					HostNetwork:   false,
					HostPID:       false,
					RestartPolicy: corev1.RestartPolicyNever,
					Containers: []corev1.Container{
						{Name: "worker", Image: "mca/worker:latest"},
					},
				},
			},
		},
	}
	payload, err := marshalJobWithExplicitIsolation(job)
	if err != nil {
		t.Fatalf("marshalJobWithExplicitIsolation: %v", err)
	}
	s := string(payload)
	if !strings.Contains(s, `"hostNetwork":false`) {
		t.Errorf("expected explicit hostNetwork:false in payload:\n%s", s)
	}
	if !strings.Contains(s, `"hostPID":false`) {
		t.Errorf("expected explicit hostPID:false in payload:\n%s", s)
	}
}

func TestKubeClientNeverSendsTimeoutQueryParamAndRenovateJobParity(t *testing.T) {
	var mu sync.Mutex
	var urls []string
	var postedBodies []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		urls = append(urls, r.Method+" "+r.URL.RequestURI())
		if r.Method == http.MethodPost {
			postedBodies = append(postedBodies, string(body))
		}
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/log"):
			_, _ = w.Write([]byte("hello-log\n"))
		case strings.Contains(r.URL.Path, "/applications/"):
			_, _ = w.Write([]byte(`{"apiVersion":"argoproj.io/v1alpha1","kind":"Application","metadata":{"name":"prod-demo-app","namespace":"argocd"}}`))
		case strings.Contains(r.URL.Path, "/cronjobs/"):
			_, _ = w.Write([]byte(`{"apiVersion":"batch/v1","kind":"CronJob","metadata":{"name":"renovate","uid":"uid-renovate"}}`))
		case strings.HasSuffix(r.URL.Path, "/jobs") && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"apiVersion":"batch/v1","kind":"JobList","items":[]}`))
		case strings.Contains(r.URL.Path, "/jobs/") && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"apiVersion":"batch/v1","kind":"Job","metadata":{"name":"j1"}}`))
		case strings.HasSuffix(r.URL.Path, "/pods") && r.Method == http.MethodGet:
			_, _ = w.Write([]byte(`{"apiVersion":"v1","kind":"PodList","items":[]}`))
		default:
			_, _ = w.Write([]byte(`{"apiVersion":"batch/v1","kind":"Job","metadata":{"name":"created"}}`))
		}
	}))
	defer srv.Close()

	cfg := &rest.Config{Host: srv.URL}
	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		t.Fatalf("NewForConfig: %v", err)
	}
	dyn, err := dynamic.NewForConfig(cfg)
	if err != nil {
		t.Fatalf("dynamic.NewForConfig: %v", err)
	}
	k := &KubeClient{Client: cs, Dynamic: dyn}

	if _, err := k.ListJobs("mca-system", "app.kubernetes.io/name=renovate"); err != nil {
		t.Fatalf("ListJobs: %v", err)
	}
	if _, err := k.GetJob("mca-workers", "j1"); err != nil {
		t.Fatalf("GetJob: %v", err)
	}
	if _, err := k.GetCronJob("mca-system", "renovate"); err != nil {
		t.Fatalf("GetCronJob: %v", err)
	}
	if _, err := k.ListPods("mca-system", "job-name=renovate-1"); err != nil {
		t.Fatalf("ListPods: %v", err)
	}
	lim := int64(65536)
	if _, err := k.GetPodLog("mca-system", "p1", nil, &lim); err != nil {
		t.Fatalf("GetPodLog: %v", err)
	}
	if _, err := k.GetArgoApp("argocd", "prod-demo-app"); err != nil {
		t.Fatalf("GetArgoApp: %v", err)
	}
	k.PatchArgoRefresh("argocd", "prod-demo-app")
	backoff := int32(0)
	cj := &batchv1.CronJob{
		ObjectMeta: metav1.ObjectMeta{Name: "renovate", UID: types.UID("uid-renovate")},
		Spec: batchv1.CronJobSpec{
			JobTemplate: batchv1.JobTemplateSpec{
				Spec: batchv1.JobSpec{
					BackoffLimit: &backoff,
					Template: corev1.PodTemplateSpec{
						ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app.kubernetes.io/name": "renovate"}},
						Spec: corev1.PodSpec{
							RestartPolicy: corev1.RestartPolicyNever,
							Containers: []corev1.Container{{
								Name:  "renovate",
								Image: "local/mca-renovate:src-test",
								Env:   []corev1.EnvVar{{Name: "LOG_LEVEL", Value: "info"}},
							}},
						},
					},
				},
			},
		},
	}
	lrJob := lockRefreshJob(cj, "ci-admin/demo-app", "demo-app")
	if err := k.CreateRenovateJob("mca-system", lrJob); err != nil {
		t.Fatalf("CreateRenovateJob: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	for _, u := range urls {
		if strings.Contains(u, "timeout=") {
			t.Fatalf("forbidden timeout= query param in K8s URL: %s", u)
		}
	}
	if len(postedBodies) != 1 {
		t.Fatalf("expected 1 POST body, got %d", len(postedBodies))
	}
	for _, forbidden := range []string{`"resources":{}`, `"hostNetwork":false`, `"hostPID":false`} {
		if strings.Contains(postedBodies[0], forbidden) {
			t.Fatalf("CreateRenovateJob injected %s: %s", forbidden, postedBodies[0])
		}
	}
	if !strings.Contains(postedBodies[0], `"{\"enabled\": true, \"schedule\": [\"at any time\"]`) {
		t.Fatalf("RENOVATE_LOCK_FILE_MAINTENANCE missing Python spacing: %s", postedBodies[0])
	}
}

func TestC011NonStringExpiresAndC023EmptyBaselineProgressiveAndC043InvalidJSONAndC050(t *testing.T) {
	// C-043 : corps JSON invalide -> 422 avec loc ["body", 0] et ctx.error "Expecting value"
	app := newTestApp(t, "http://127.0.0.1:1")
	r422 := doReq(t, app, http.MethodPost, "/api/candidate/policy", "test-secret-token", []byte("not-json"))
	if r422.Code != 422 {
		t.Fatalf("C-043 status=%d body=%s", r422.Code, r422.Body.String())
	}
	want422 := `{"detail":[{"type":"json_invalid","loc":["body",0],"msg":"JSON decode error","input":{},"ctx":{"error":"Expecting value"}}]}`
	if r422.Body.String() != want422 {
		t.Fatalf("C-043 body=%s, want %s", r422.Body.String(), want422)
	}

	// C-050 : contrat projects.yaml illisible -> l'erreur cite le chemin projects.yaml
	dir := t.TempDir()
	badPath := filepath.Join(dir, "projects.yaml")
	if err := os.WriteFile(badPath, []byte("projects: [unclosed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := LoadConfig()
	cfg.ProjectsFile = badPath
	cfg.StateDir = dir
	_, err := NewApp(cfg)
	if err == nil || !strings.Contains(err.Error(), "projects.yaml") {
		t.Fatalf("C-050 error=%v, want mention of projects.yaml", err)
	}

	// C-023 : vuln_baseline["demo-app"] == [] (connue sans faille) vs clé absente (inconnue)
	dirProg := t.TempDir()
	progYAML := `projects:
  - name: demo-app
    repo: mca/demo-app
    default_branch: main
    image: local/demo-app
    policy:
      mode: security-first
    security:
      osv:
        enabled: true
`
	pProg := filepath.Join(dirProg, "projects.yaml")
	if err := os.WriteFile(pProg, []byte(progYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	cfgProg := LoadConfig()
	cfgProg.ProjectsFile = pProg
	cfgProg.StateDir = dirProg
	cfgProg.APIToken = "test-secret-token"
	appProg, err := NewApp(cfgProg)
	if err != nil {
		t.Fatalf("NewApp C-023: %v", err)
	}
	osvHit := []byte(`{"results":[{"packages":[{"package":{"name":"marked","version":"4.0.10"},"vulnerabilities":[{"id":"GHSA-new"}]}]}]}`)
	appProg.S.Mu.Lock()
	task3 := appProg.S.Task("mca/demo-app", 3)
	task3.Actor = core.PolicyActorRenovate
	appProg.S.Data.VulnBaseline = map[string]store.VulnBaselineEntry{"demo-app": store.NewVulnBaselineEntry(nil)}
	appProg.S.Mu.Unlock()
	rProg := doReq(t, appProg, http.MethodPost, "/api/candidate/security-gate?repo=mca/demo-app&pr=3&osv_rc=1", "test-secret-token", osvHit)
	if rProg.Code != 409 || !strings.Contains(rProg.Body.String(), `"mode":"progressive"`) {
		t.Fatalf("C-023 empty baseline status=%d body=%s", rProg.Code, rProg.Body.String())
	}
	appProg.S.Mu.Lock()
	delete(appProg.S.Data.VulnBaseline, "demo-app")
	appProg.S.Mu.Unlock()
	rAbs := doReq(t, appProg, http.MethodPost, "/api/candidate/security-gate?repo=mca/demo-app&pr=3&osv_rc=1", "test-secret-token", osvHit)
	if rAbs.Code != 409 || !strings.Contains(rAbs.Body.String(), `"mode":"absolute"`) {
		t.Fatalf("C-023 absent baseline status=%d body=%s", rAbs.Code, rAbs.Body.String())
	}

	// C-011 : reason: on (bool YAML 1.1) et expires: 2099-12-31 (date nue) -> HTTP 500 text/plain
	dir2 := t.TempDir()
	c011YAML := `projects:
  - name: demo-app
    repo: mca/demo-app
    default_branch: main
    image: local/demo-app
    security:
      osv:
        enabled: true
        allowed_vulnerabilities:
          - id: GHSA-1
            reason: on
            expires: 2099-12-31
`
	p2 := filepath.Join(dir2, "projects.yaml")
	if err := os.WriteFile(p2, []byte(c011YAML), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg2 := LoadConfig()
	cfg2.ProjectsFile = p2
	cfg2.StateDir = dir2
	cfg2.APIToken = "test-secret-token"
	app2, err := NewApp(cfg2)
	if err != nil {
		t.Fatalf("NewApp C-011: %v", err)
	}
	r500 := doReq(t, app2, http.MethodPost, "/api/candidate/security-gate?repo=mca/demo-app&pr=3&osv_rc=0", "test-secret-token", []byte(`{"results":[]}`))
	if r500.Code != 500 || r500.Header().Get("Content-Type") != "text/plain; charset=utf-8" || r500.Body.String() != "Internal Server Error" {
		t.Fatalf("C-011 status=%d ct=%q body=%q", r500.Code, r500.Header().Get("Content-Type"), r500.Body.String())
	}
}

func TestC028AndC052PyErrTypeAndC055C056DebtFormatting(t *testing.T) {
	// C-028 : transport error -> ConnectionError
	connErr := &url.Error{Op: "Get", URL: "http://127.0.0.1:1", Err: io.EOF}
	if got := pyErrType(connErr); got != "ConnectionError" {
		t.Fatalf("pyErrType(url.Error) = %q, want ConnectionError", got)
	}
	if got := pyErrType(errors.New("boom")); got != "RuntimeError" {
		t.Fatalf("pyErrType(generic) = %q, want RuntimeError", got)
	}

	// C-052 : kustomization.yaml invalide -> ParserError exact du golden
	_, kerr := core.ParseKustomizationYAML([]byte("images: [ ce n'est pas du yaml\n"))
	if kerr == nil {
		t.Fatal("expected ParseKustomizationYAML error")
	}
	if got := pyErrType(kerr); got != "ParserError" {
		t.Fatalf("pyErrType(kerr) = %q, want ParserError", got)
	}
	reason := pyErrType(kerr) + ": " + core.SliceRunes(kerr.Error(), 160)
	wantReason := "ParserError: while parsing a flow sequence\n  in \"<unicode string>\", line 1, column 9:\n    images: [ ce n'est pas du yaml\n            ^\nexpected ',' or ']', but got '<stream "
	if reason != wantReason {
		t.Fatalf("C-052 reason = %q, want %q", reason, wantReason)
	}

	// C-056 : osvDBRecord avec published ISO string -> âge inconnu (pas stale-db)
	var rec osvDBRecord
	if err := json.Unmarshal([]byte(`{"version":"1-2026010100","published":"2026-01-01T00:00:00Z","installed":0,"status":"kept","reason":"github.com injoignable","alert_hours":12,"checked":0,"latest":null}`), &rec); err != nil {
		t.Fatalf("unmarshal osvDBRecord: %v", err)
	}
	if _, ok := osvDBAgeSeconds(&rec, 1800000000); ok {
		t.Fatal("expected unknown age when published is ISO string")
	}
	// C-056 : seuil None min quand WindowMinutes absent
	appRen := newTestApp(t, "http://127.0.0.1:1")
	appRen.S.Mu.Lock()
	appRen.S.Data.Renovate = &store.RenovateState{Alert: store.Some(true), LastStatus: "failed", Detail: "état précédent conservé"}
	appRen.S.Mu.Unlock()
	line := appRen.renovateAlertLine()
	if !strings.Contains(line, "(seuil None min)") {
		t.Fatalf("renovateAlertLine = %q, want (seuil None min)", line)
	}

	// C-055 : syncDebtIssue rend Version corrigée et Connue depuis
	var postedBody string
	fjSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/issues"):
			_, _ = w.Write([]byte("[]"))
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/issues"):
			b, _ := io.ReadAll(r.Body)
			var payload struct {
				Body string `json:"body"`
			}
			_ = json.Unmarshal(b, &payload)
			postedBody = payload.Body
			_, _ = w.Write([]byte(`{"number":101}`))
		default:
			_, _ = w.Write([]byte("[]"))
		}
	}))
	defer fjSrv.Close()

	app := newTestApp(t, fjSrv.URL)
	now := time.Now().Unix()
	fixed := []string{"4.0.11"}
	app.S.Mu.Lock()
	app.S.Data.VulnBaseline = map[string]store.VulnBaselineEntry{
		"demo-app": store.NewVulnBaselineEntry([]core.OSVFinding{{
			ID: "GHSA-mmmm", IDs: []string{"CVE-2026-1", "GHSA-mmmm"},
			Package: "marked", Version: "4.0.10", Fixed: &fixed,
		}}),
	}
	app.S.Data.VulnFirstSeen = map[string]map[string]store.Timestamp{
		"demo-app": {"GHSA-mmmm|marked": store.Timestamp(now)},
	}
	app.S.Data.SecurityScan = map[string]*store.SecurityScan{
		"demo-app": {T: store.TimestampPtr(now), LastTry: store.Some(store.Timestamp(now)), Found: int64Ptr(1), New: []string{}},
	}
	app.S.Mu.Unlock()

	_ = app.syncDebtIssue(app.projectByName("demo-app"))
	if !strings.Contains(postedBody, "| GHSA-mmmm | marked | 4.0.10 | 4.0.11 | 0 h |") {
		t.Fatalf("C-055 debt issue body missing fixed/age row:\n%s", postedBody)
	}
}

func TestA5C042SonarNoneFormattingAndC038LegacySyncAbort(t *testing.T) {
	// C-042 : champs absents d'une QualityIssue formatés en None comme Python.
	rule := "r"
	got := formatQualityIssueLine(store.QualityIssue{Rule: &rule})
	want := "- `None:None` r (None) : None"
	if got != want {
		t.Fatalf("C-042 formatQualityIssueLine(minimal) = %q, want %q", got, want)
	}
	file, sev, msg := "index.js", "MAJOR", "problème"
	line := 3
	gotFull := formatQualityIssueLine(store.QualityIssue{
		Rule: &rule, File: &file, Line: &line, Severity: &sev, Message: &msg,
	})
	wantFull := "- `index.js:3` r (MAJOR) : problème"
	if gotFull != wantFull {
		t.Fatalf("C-042 formatQualityIssueLine(full) = %q, want %q", gotFull, wantFull)
	}

	// C-038 : vuln_baseline hérité non-tableau interrompt reconcileOnce avant Forgejo/Woodpecker.
	var fjCalls int
	fjSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fjCalls++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("[]"))
	}))
	defer fjSrv.Close()

	app := newTestApp(t, fjSrv.URL)
	var legacy store.VulnBaselineEntry
	if err := json.Unmarshal([]byte(`{"marque": 1}`), &legacy); err != nil {
		t.Fatalf("unmarshal legacy: %v", err)
	}
	var legacyBase store.Baseline
	if err := json.Unmarshal([]byte(`{"marque": 1}`), &legacyBase); err != nil {
		t.Fatalf("unmarshal legacy baseline: %v", err)
	}
	var legacyLock store.LockRefresh
	if err := json.Unmarshal([]byte(`{"marque": 1}`), &legacyLock); err != nil {
		t.Fatalf("unmarshal legacy lock_refresh: %v", err)
	}
	app.S.Mu.Lock()
	app.S.Data.PlatformPause = &store.PlatformPause{Pose: store.Timestamp(time.Now().Unix() - 60), Par: "test"}
	app.S.Data.Baselines = map[string]*store.Baseline{"demo-app": &legacyBase}
	app.S.Data.VulnBaseline = map[string]store.VulnBaselineEntry{"demo-app": legacy}
	app.S.Data.LockRefresh = map[string]*store.LockRefresh{"demo-app": &legacyLock}
	app.S.Mu.Unlock()

	err := app.reconcileOnce()
	if err == nil {
		t.Fatalf("C-038 expected reconcileOnce error on legacy vuln_baseline, got nil")
	}
	if fjCalls != 0 {
		t.Fatalf("C-038 expected 0 Forgejo calls during reconcileOnce, got %d", fjCalls)
	}
	if len(app.S.Data.LockRefresh) != 0 {
		t.Fatalf("C-038 expected lock_refresh cleared by lockRefreshDue, got %+v", app.S.Data.LockRefresh)
	}
}

func TestA6RichSeedHaltedObjectAndSecurityDebt(t *testing.T) {
	t.Setenv("MCA_IMAGE_CI_TOOLS", "registry.mca.local/ci-tools:test")
	t.Setenv("MCA_IMAGE_REPAIR_NODE", "registry.mca.local/repair-node:test")
	t.Setenv("MCA_IMAGE_SONAR_SCANNER", "registry.mca.local/sonar-scanner:test")
	t.Setenv("MCA_IMAGE_UI_RUNNER", "registry.mca.local/ui-runner:test")

	tmp := t.TempDir()
	projFile := filepath.Join(tmp, "projects.yaml")
	if err := os.WriteFile(projFile, []byte(testProjectsYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	seed := `{
  "tasks": {
    "ci-admin/demo-app#7": {"repo": "ci-admin/demo-app", "pr": 7, "state": "merged", "attempts": 1, "promotion": {"state": "committing"}, "history": []}
  },
  "security_debt": {"demo-app": {"issue": 4, "count": 2}},
  "renovate": {"osv_db": {"published": 1700000000}},
  "reference": {"demo-app": {"sha": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}},
  "halted": {"demo-app": {"reason": "test"}}
}`
	stateFile := filepath.Join(tmp, "state.json")
	if err := os.WriteFile(stateFile, []byte(seed), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := LoadConfig()
	cfg.StateDir = tmp
	cfg.ProjectsFile = projFile
	cfg.APIToken = "test-secret-token"
	cfg.ForgejoAPI = "http://127.0.0.1:1"
	cfg.ForgejoToken = "fj-token"
	app, err := NewApp(cfg)
	if err != nil {
		t.Fatalf("NewApp with _rich_seed: %v", err)
	}

	// 1. GET /api/state retourne halted sous forme d'objet ET security_debt pour demo-app sans muter state.json.
	beforeBytes, err := os.ReadFile(stateFile)
	if err != nil {
		t.Fatal(err)
	}
	rec := doReq(t, app, http.MethodGet, "/api/state", "test-secret-token", nil)
	if rec.Code != 200 {
		t.Fatalf("GET /api/state: code=%d body=%s", rec.Code, rec.Body.String())
	}
	var view StateViewResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &view); err != nil {
		t.Fatalf("unmarshal StateViewResponse: %v", err)
	}
	if _, ok := view.SecurityDebt["demo-app"]; !ok {
		t.Fatalf("GET /api/state missing security_debt for demo-app: %s", rec.Body.String())
	}
	h, ok := view.Halted["demo-app"]
	if !ok || !h.IsHalted() || h.Reason() != "test" || string(h.RawObject()) != `{"reason":"test"}` {
		t.Fatalf("GET /api/state halted[demo-app] = %+v raw=%s", h, string(h.RawObject()))
	}
	afterReadBytes, err := os.ReadFile(stateFile)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(beforeBytes, afterReadBytes) {
		t.Fatalf("read-only GET /api/state mutated state.json")
	}

	// 2. POST /api/admin/resume-project retourne was == {"reason":"test"} et persiste admin_log rechargeable.
	resRec := doReq(t, app, http.MethodPost, "/api/admin/resume-project", "test-secret-token",
		[]byte(`{"project":"demo-app","reason":"reprise-test"}`))
	if resRec.Code != 200 {
		t.Fatalf("POST /api/admin/resume-project: code=%d body=%s", resRec.Code, resRec.Body.String())
	}
	var resBody struct {
		Resumed string            `json:"resumed"`
		Was     store.HaltedEntry `json:"was"`
	}
	if err := json.Unmarshal(resRec.Body.Bytes(), &resBody); err != nil {
		t.Fatalf("unmarshal resume response: %v", err)
	}
	if resBody.Resumed != "demo-app" || resBody.Was.Reason() != "test" || string(resBody.Was.RawObject()) != `{"reason":"test"}` {
		t.Fatalf("unexpected resume response: %s", resRec.Body.String())
	}
	reloaded, err := store.NewStore(stateFile)
	if err != nil {
		t.Fatalf("reload state after resume-project: %v", err)
	}
	if _, ok := reloaded.Data.ExtraRaw("security_debt"); !ok {
		t.Fatalf("security_debt extra key lost after Save")
	}
	if len(reloaded.Data.AdminLog) != 1 || reloaded.Data.AdminLog[0].Was.Reason() != "test" {
		t.Fatalf("unexpected reloaded admin_log: %+v", reloaded.Data.AdminLog)
	}

	// 3. POST /api/admin/forget-project sur halted objet -> forgotten.halted == true.
	var objHalted store.HaltedEntry
	if err := json.Unmarshal([]byte(`{"reason":"test"}`), &objHalted); err != nil {
		t.Fatal(err)
	}
	app.S.Mu.Lock()
	app.S.Data.EnsureHalted()["demo-app"] = objHalted
	app.S.Mu.Unlock()

	forgetRec := doReq(t, app, http.MethodPost, "/api/admin/forget-project", "test-secret-token",
		[]byte(`{"project":"demo-app","reason":"retrait"}`))
	if forgetRec.Code != 200 {
		t.Fatalf("POST /api/admin/forget-project: code=%d body=%s", forgetRec.Code, forgetRec.Body.String())
	}
	var forgetBody struct {
		Project   string                 `json:"project"`
		Forgotten store.ForgottenSummary `json:"forgotten"`
	}
	if err := json.Unmarshal(forgetRec.Body.Bytes(), &forgetBody); err != nil {
		t.Fatalf("unmarshal forget response: %v", err)
	}
	if !forgetBody.Forgotten.Halted {
		t.Fatalf("expected forgotten.halted=true for object halted entry, got %s", forgetRec.Body.String())
	}
}

func TestPlatformPauseIntact(t *testing.T) {
	wp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/repos/lookup/"):
			w.WriteHeader(200)
			_, _ = w.Write([]byte(`{"id":7,"require_approval":"forks"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/repos/7":
			w.WriteHeader(200)
			_, _ = w.Write([]byte(`{"id":7,"require_approval":"all_events"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/repos/7/pipelines":
			w.WriteHeader(200)
			_, _ = w.Write([]byte(`[]`))
		default:
			w.WriteHeader(200)
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer wp.Close()

	app := newTestApp(t, "http://127.0.0.1:1")
	app.Cfg.WoodpeckerAPI = wp.URL
	app.Cfg.WoodpeckerToken = "wp-tok"

	// Vérifier que les seules routes /api/admin/* sont resume-project, forget-project et platform-pause.
	var adminRoutes []string
	for _, rt := range app.Router.routes {
		if strings.HasPrefix(rt.Pattern, "/api/admin/") {
			adminRoutes = append(adminRoutes, rt.Pattern)
		}
	}
	if len(adminRoutes) != 3 {
		t.Fatalf("expected exactly 3 admin routes (without removed hold route), got %v", adminRoutes)
	}

	// Poser puis lever la Pause doit rester 100 % fonctionnel.
	rPoser := doReq(t, app, http.MethodPost, "/api/admin/platform-pause", "test-secret-token", []byte(`{"action":"poser","par":"test"}`))
	if rPoser.Code != 200 || !app.platformPaused() {
		t.Fatalf("pause poser failed: code=%d paused=%v body=%s", rPoser.Code, app.platformPaused(), rPoser.Body.String())
	}
	rLever := doReq(t, app, http.MethodPost, "/api/admin/platform-pause", "test-secret-token", []byte(`{"action":"lever"}`))
	if rLever.Code != 200 || app.platformPaused() {
		t.Fatalf("pause lever failed: code=%d paused=%v body=%s", rLever.Code, app.platformPaused(), rLever.Body.String())
	}
}
