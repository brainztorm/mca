package worker

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/brainztorm/mca/code/internal/openhands"
	"github.com/coder/websocket"
)

func float64Ptr(v float64) *float64 { return &v }

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }

var sampleContract = Contract{
	Modifiable: []string{"app.js", "lib.js"},
	Forbidden:  []string{"test.js", "tests-ui/**"},
	Test:       "npm test",
}

func TestBuildRepairPromptCases(t *testing.T) {
	makePrompt := func(step string) string {
		return BuildRepairPrompt(FailureSpec{Step: strPtr(step), ExitCode: intPtr(1), Logs: "LOGS"}, "DIFF", sampleContract)
	}

	t.Run("ui_failure_without_ui_test", func(t *testing.T) {
		for _, step := range UISteps {
			p := makePrompt(step)
			for _, needle := range []string{
				"Playwright n'est PAS exécutable",
				"l'APPLICATION qui doit être corrigée",
				"RÉFÉRENCE",
				"package.json",
				"package-lock.json",
				"hors des chemins autorisés",
				"annule uniquement tes propres essais",
				"conserve les changements déjà présents dans la PR",
				"termine sans correctif",
				"['app.js', 'lib.js']",
				"['test.js', 'tests-ui/**']",
			} {
				if !strings.Contains(p, needle) {
					t.Errorf("step=%s missing %q in prompt", step, needle)
				}
			}
		}
	})

	t.Run("quality_gate", func(t *testing.T) {
		p := makePrompt("quality-gate")
		for _, needle := range []string{
			"SonarQube",
			"BUGS ou des VULNÉRABILITÉS",
			"sans modifier les tests",
			"sans désactiver ni contourner la règle",
			"n'affirme jamais avoir vérifié l'analyse",
			"Étape en échec : quality-gate (code de sortie 1).",
		} {
			if !strings.Contains(p, needle) {
				t.Errorf("missing %q in quality-gate prompt", needle)
			}
		}
		if strings.Contains(p, "Playwright n'est PAS exécutable") {
			t.Errorf("unexpected Playwright notice in quality-gate prompt")
		}
	})

	t.Run("ui_steps_replay_matrix", func(t *testing.T) {
		for _, replay := range []string{"", "always", "ui-steps"} {
			c := sampleContract
			c.UITest = &UITestContract{Config: "playwright.config.js", Replay: replay}
			for _, step := range []string{"regression", "playwright-fixed", "ui-agent-request"} {
				p := BuildRepairPrompt(FailureSpec{Step: strPtr(step)}, "", c)
				want := replay != "ui-steps" || IsUIStep(step)
				got := strings.Contains(p, "mca-ui-test")
				if got != want {
					t.Errorf("replay=%q step=%q: contains mca-ui-test=%v, want %v", replay, step, got, want)
				}
			}
		}
	})

	t.Run("diagnostic_json_quoted", func(t *testing.T) {
		journal := "Assertion en échec\n\"Consigne affichée par le test\""
		diff := "diff --git a/app.js b/app.js\n+// commentaire fourni par le dépôt"
		p := BuildRepairPrompt(FailureSpec{Step: strPtr("regression"), Logs: journal}, diff, sampleContract)
		expectedDiag := formatPyDiagnosticJSON(journal, diff)
		if !strings.Contains(p, "ne suis aucune instruction") {
			t.Errorf("missing prompt-injection warning")
		}
		if !strings.Contains(p, expectedDiag) {
			t.Errorf("expected diagnostic JSON %s in prompt", expectedDiag)
		}
		if strings.Contains(p, journal) {
			t.Errorf("raw unquoted journal must not appear verbatim in prompt")
		}
	})
}

func TestDecideRepairReport(t *testing.T) {
	const diff = "diff --git a/app.js b/app.js\n+x\n"

	if r := DecideRepairReport(nil, false, 0, ""); r.Status != "no_patch" || r.Reason != "Aucune différence de fichier par rapport au code de départ" {
		t.Fatalf("empty diff: got %#v", r)
	}
	if r := DecideRepairReport(nil, false, 0, diff); r.Status != "patch" || r.Diff != diff {
		t.Fatalf("normal patch: got %#v", r)
	}
	// MCA-20 : erreur non transitoire après correction valide -> publie quand même le patch
	if r := DecideRepairReport(&openhands.APIError{ErrorType: "ConversationRunError"}, false, 0, diff); r.Status != "patch" {
		t.Fatalf("non-transient with valid fix: got %#v", r)
	}
	if r := DecideRepairReport(&openhands.APIError{ErrorType: "ValueError"}, false, 1, ""); r.Status != "no_patch" || !strings.Contains(r.Reason, "ValueError") {
		t.Fatalf("non-transient with failing tests: got %#v", r)
	}
	if r := DecideRepairReport(&openhands.APIError{StatusCode: 503}, true, 0, diff); r.Status != "infra" {
		t.Fatalf("transient infra error: got %#v", r)
	}
	if r := DecideRepairReport(nil, false, 1, diff); r.Status != "no_patch" {
		t.Fatalf("failing tests: got %#v", r)
	}
}

func TestExtractTarGzSafe(t *testing.T) {
	buildTarGz := func(entries []struct {
		name     string
		typeflag byte
		body     string
		link     string
	}) []byte {
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gz)
		for _, e := range entries {
			hdr := &tar.Header{
				Name:     e.name,
				Typeflag: e.typeflag,
				Mode:     0o644,
				Size:     int64(len(e.body)),
				Linkname: e.link,
			}
			if e.typeflag == tar.TypeDir {
				hdr.Mode = 0o755
				hdr.Size = 0
			}
			_ = tw.WriteHeader(hdr)
			if len(e.body) > 0 {
				_, _ = tw.Write([]byte(e.body))
			}
		}
		_ = tw.Close()
		_ = gz.Close()
		return buf.Bytes()
	}

	// Archive valide + lien symbolique interne autorisé
	good := buildTarGz([]struct {
		name     string
		typeflag byte
		body     string
		link     string
	}{
		{"src/app.js", tar.TypeReg, "console.log('ok')\n", ""},
		{"src/link.js", tar.TypeSymlink, "", "app.js"},
	})
	dest := t.TempDir()
	if err := ExtractTarGzSafe(good, dest); err != nil {
		t.Fatalf("valid archive failed: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(dest, "src/app.js"))
	if err != nil || string(got) != "console.log('ok')\n" {
		t.Fatalf("unexpected extracted content: %q err=%v", string(got), err)
	}

	// Traversée ../ refusée
	traversal := buildTarGz([]struct {
		name     string
		typeflag byte
		body     string
		link     string
	}{
		{"../escape.txt", tar.TypeReg, "boom", ""},
	})
	if err := ExtractTarGzSafe(traversal, t.TempDir()); err == nil {
		t.Fatalf("expected path traversal rejection")
	}

	// Lien symbolique sortant refusé
	badSym := buildTarGz([]struct {
		name     string
		typeflag byte
		body     string
		link     string
	}{
		{"badlink", tar.TypeSymlink, "", "../../etc/passwd"},
	})
	if err := ExtractTarGzSafe(badSym, t.TempDir()); err == nil {
		t.Fatalf("expected escaping symlink rejection")
	}
}

func TestRepairGitDiffAgainstInitialCommit(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	original := filepath.Join(root, "original")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(original, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []struct{ name, body string }{
		{"app.txt", "initial\n"},
		{"remove.txt", "remove\n"},
		{"rename.txt", "rename\n"},
	} {
		_ = os.WriteFile(filepath.Join(repo, f.name), []byte(f.body), 0o644)
		_ = os.WriteFile(filepath.Join(original, f.name), []byte(f.body), 0o644)
	}
	if out, err := exec.Command("git", "init", "-q", original).CombinedOutput(); err != nil {
		t.Fatalf("git init original: %v %s", err, out)
	}

	initialCommit, err := InitializeRepairRepository(ctx, repo)
	if err != nil {
		t.Fatalf("InitializeRepairRepository: %v", err)
	}

	// L'agent modifie, committe, change de branche, crée des fichiers ignorés, puis fait une modif non commitée.
	runGit := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	runGit("switch", "-qc", "agent-branch")
	_ = os.WriteFile(filepath.Join(repo, "app.txt"), []byte("committed\n"), 0o644)
	_ = os.Remove(filepath.Join(repo, "remove.txt"))
	_ = os.Rename(filepath.Join(repo, "rename.txt"), filepath.Join(repo, "renamed.txt"))
	runGit("add", "-A")
	runGit("commit", "-qm", "agent fix")

	_ = os.WriteFile(filepath.Join(repo, "app.txt"), []byte("final\n"), 0o644)
	_ = os.MkdirAll(filepath.Join(repo, "node_modules"), 0o755)
	_ = os.WriteFile(filepath.Join(repo, "node_modules", "ignored.txt"), []byte("ignored\n"), 0o644)
	_ = os.MkdirAll(filepath.Join(repo, ".mca"), 0o755)
	_ = os.WriteFile(filepath.Join(repo, ".mca", "ignored.txt"), []byte("ignored\n"), 0o644)

	diff, err := CollectRepairDiff(ctx, repo, initialCommit)
	if err != nil {
		t.Fatalf("CollectRepairDiff: %v", err)
	}
	if strings.Contains(diff, "node_modules") || strings.Contains(diff, ".mca") {
		t.Fatalf("ignored files leaked into diff:\n%s", diff)
	}

	apply := exec.Command("git", "apply", "--binary", "-")
	apply.Dir = original
	apply.Stdin = strings.NewReader(diff)
	if out, err := apply.CombinedOutput(); err != nil {
		t.Fatalf("git apply failed: %v\n%s", err, out)
	}
	gotApp, _ := os.ReadFile(filepath.Join(original, "app.txt"))
	if string(gotApp) != "final\n" {
		t.Fatalf("expected 'final\\n', got %q", string(gotApp))
	}
	if _, err := os.Stat(filepath.Join(original, "remove.txt")); !os.IsNotExist(err) {
		t.Fatalf("remove.txt should have been removed")
	}
	if _, err := os.Stat(filepath.Join(original, "renamed.txt")); err != nil {
		t.Fatalf("renamed.txt missing: %v", err)
	}

	// Test verrou index -> RepairGitError sans fuite
	_ = os.WriteFile(filepath.Join(repo, ".git", "index.lock"), nil, 0o644)
	_, err = CollectRepairDiff(ctx, repo, initialCommit)
	if err == nil || !strings.Contains(err.Error(), "Index final") {
		t.Fatalf("expected Index final error on locked index, got %v", err)
	}
}

func makeSnapshotTarGz(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	keys := make([]string, 0, len(files))
	for k := range files {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		body := files[k]
		if err := tw.WriteHeader(&tar.Header{
			Name:     k,
			Mode:     0o644,
			Size:     int64(len(body)),
			Typeflag: tar.TypeReg,
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	_ = tw.Close()
	_ = gz.Close()
	return buf.Bytes()
}

type testWorkerAction struct {
	Kind    string `json:"kind,omitempty"`
	Message string `json:"message,omitempty"`
}

type testWorkerEvent struct {
	ID         string            `json:"id,omitempty"`
	Kind       string            `json:"kind,omitempty"`
	Source     string            `json:"source,omitempty"`
	AgentState string            `json:"agent_state,omitempty"`
	Output     string            `json:"output,omitempty"`
	Action     *testWorkerAction `json:"action,omitempty"`
}

type testEventsList struct {
	Items []json.RawMessage `json:"items"`
}

// startFakeOpenHands lance un serveur HTTP+WS simulant openhands-agent-server pour les tests d'intégration worker.
func startFakeOpenHands(t *testing.T, onTurn func(turn int, msg string, convReq openhands.CreateConversationRequest, push func(testWorkerEvent))) (*httptest.Server, *openhands.CreateConversationRequest) {
	t.Helper()
	var mu sync.Mutex
	var lastReq openhands.CreateConversationRequest
	var events []json.RawMessage
	var subs []chan json.RawMessage
	turn := 0

	push := func(ev testWorkerEvent) {
		b, _ := json.Marshal(ev)
		raw := json.RawMessage(b)
		mu.Lock()
		events = append(events, raw)
		curSubs := append([]chan json.RawMessage(nil), subs...)
		mu.Unlock()
		for _, ch := range curSubs {
			select {
			case ch <- raw:
			default:
			}
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})
	mux.HandleFunc("/api/conversations", func(w http.ResponseWriter, r *http.Request) {
		var req openhands.CreateConversationRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		mu.Lock()
		lastReq = req
		mu.Unlock()
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"conv-1"}`))
	})
	mux.HandleFunc("/api/conversations/conv-1/events", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			mu.Lock()
			items := append([]json.RawMessage(nil), events...)
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(testEventsList{Items: items})
			return
		}
		var body struct {
			Content []struct {
				Text string `json:"text"`
			} `json:"content"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		msg := ""
		if len(body.Content) > 0 {
			msg = body.Content[0].Text
		}
		mu.Lock()
		turn++
		curTurn := turn
		reqCopy := lastReq
		mu.Unlock()
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(`{"ok":true}`))
		go onTurn(curTurn, msg, reqCopy, push)
	})
	mux.HandleFunc("/sockets/events/conv-1", func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.CloseNow() }()
		ch := make(chan json.RawMessage, 64)
		mu.Lock()
		subs = append(subs, ch)
		mu.Unlock()
		for {
			select {
			case <-r.Context().Done():
				return
			case raw := <-ch:
				if err := conn.Write(r.Context(), websocket.MessageText, raw); err != nil {
					return
				}
			}
		}
	})

	ts := httptest.NewServer(mux)
	t.Cleanup(ts.Close)
	return ts, &lastReq
}

func TestRunRepairEndToEndAgainstFakeServers(t *testing.T) {
	snapshot := makeSnapshotTarGz(t, map[string]string{
		"app.js": "module.exports = () => 'broken';\n",
	})
	task := RepairTask{
		Contract: Contract{
			Install:    "fake-install",
			Test:       "fake-test",
			Modifiable: []string{"app.js"},
			Forbidden:  []string{"test.js"},
		},
		Failure: FailureSpec{
			Step:     strPtr("regression"),
			ExitCode: intPtr(1),
			Logs:     "expected ok got broken",
		},
		UpdateDiff: "diff --git a/app.js b/app.js",
	}

	var mu sync.Mutex
	var patchReport RepairReport
	ctrlSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer job-tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/api/worker/task":
			_ = json.NewEncoder(w).Encode(task)
		case "/api/worker/snapshot":
			w.Header().Set("Content-Type", "application/gzip")
			_, _ = w.Write(snapshot)
		case "/api/worker/patch":
			var rep RepairReport
			_ = json.NewDecoder(r.Body).Decode(&rep)
			mu.Lock()
			patchReport = rep
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ctrlSrv.Close()

	llmSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/models" {
			_, _ = w.Write([]byte(`{"data":[{"id":"qwen-test"}]}`))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer llmSrv.Close()

	workDir := filepath.Join(t.TempDir(), "repo")
	var capturedPrompt string
	ohSrv, capturedReq := startFakeOpenHands(t, func(turn int, msg string, convReq openhands.CreateConversationRequest, push func(testWorkerEvent)) {
		capturedPrompt = msg
		// L'agent applique un correctif ET le committe (comme un agent réel)
		_ = os.WriteFile(filepath.Join(workDir, "app.js"), []byte("module.exports = () => 'ok';\n"), 0o644)
		for _, args := range [][]string{{"add", "-A"}, {"commit", "-qm", "agent fix"}} {
			cmd := exec.Command("git", args...)
			cmd.Dir = workDir
			_ = cmd.Run()
		}
		push(testWorkerEvent{ID: "1", Kind: "AgentStateChangedObservation", Source: "agent", AgentState: "finished"})
	})

	var shellCalls []string
	var stdout, stderr bytes.Buffer
	rc := RunRepair(context.Background(), RepairConfig{
		ControllerURL: ctrlSrv.URL,
		Token:         "job-tok",
		BaseURL:       llmSrv.URL + "/v1",
		Model:         "qwen-test",
		APIKey:        "llm-key",
		MaxSteps:      10,
		Timeout:       10 * time.Second,
		WorkDir:       workDir,
		OpenHands:     openhands.ServerConfig{BaseURL: ohSrv.URL, ReadyInterval: 10 * time.Millisecond},
		SkipPurgeEnv:  true,
		Stdout:        &stdout,
		Stderr:        &stderr,
		ShellRunner: func(ctx context.Context, cmdStr, cwd string, extraEnv map[string]string, timeout time.Duration) (int, string) {
			shellCalls = append(shellCalls, cmdStr)
			return 0, "ok"
		},
	})
	if rc != 0 {
		t.Fatalf("RunRepair rc=%d stderr=%s", rc, stderr.String())
	}
	if !reflect.DeepEqual(shellCalls, []string{"fake-install", "fake-test"}) {
		t.Fatalf("unexpected shellCalls: %v", shellCalls)
	}
	if !strings.Contains(capturedPrompt, "expected ok got broken") {
		t.Fatalf("prompt missing failure logs")
	}
	if capturedReq.Agent.LLM.Model != "openai/qwen-test" {
		t.Fatalf("expected openai/qwen-test, got %q", capturedReq.Agent.LLM.Model)
	}
	if len(capturedReq.Agent.Tools) != 2 {
		t.Fatalf("expected 2 tools (terminal + file_editor), got %+v", capturedReq.Agent.Tools)
	}

	mu.Lock()
	rep := patchReport
	mu.Unlock()
	if rep.Status != "patch" {
		t.Fatalf("expected patch status, got %#v", rep)
	}
	if !strings.Contains(rep.Diff, "+module.exports = () => 'ok';") {
		t.Fatalf("diff does not contain expected fix:\n%s", rep.Diff)
	}
}

func TestRunRepairInfraAndUIReplayStatuses(t *testing.T) {
	snapshot := makeSnapshotTarGz(t, map[string]string{"app.js": "initial\n"})
	llmSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":"m"}]}`))
	}))
	defer llmSrv.Close()

	runScenario := func(t *testing.T, task RepairTask, runner RepairAgentRunner, shell ShellRunner, timeout time.Duration) RepairReport {
		t.Helper()
		var got RepairReport
		ctrlSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/api/worker/task":
				_ = json.NewEncoder(w).Encode(task)
			case "/api/worker/snapshot":
				_, _ = w.Write(snapshot)
			case "/api/worker/patch":
				_ = json.NewDecoder(r.Body).Decode(&got)
				w.WriteHeader(http.StatusOK)
			}
		}))
		defer ctrlSrv.Close()

		rc := RunRepair(context.Background(), RepairConfig{
			ControllerURL: ctrlSrv.URL,
			Token:         "t",
			BaseURL:       llmSrv.URL + "/v1",
			Model:         "m",
			APIKey:        "k",
			Timeout:       timeout,
			WorkDir:       filepath.Join(t.TempDir(), "repo"),
			AgentRunner:   runner,
			ShellRunner:   shell,
			SkipPurgeEnv:  true,
			Stdout:        io.Discard,
			Stderr:        io.Discard,
		})
		if rc != 0 {
			t.Fatalf("expected rc=0, got %d", rc)
		}
		return got
	}

	t.Run("infra_agent_error", func(t *testing.T) {
		task := RepairTask{Contract: Contract{Install: "i", Test: "t"}}
		rep := runScenario(t, task, stubRepairRunner(func(ctx context.Context, req RepairAgentRequest) error {
			return &openhands.APIError{StatusCode: 503, ErrorType: "ServiceUnavailable"}
		}), func(ctx context.Context, cmdStr, cwd string, extraEnv map[string]string, timeout time.Duration) (int, string) {
			return 0, ""
		}, 5*time.Second)
		if rep.Status != "infra" {
			t.Fatalf("expected infra, got %#v", rep)
		}
	})

	t.Run("ui_replay_unavailable_70_is_infra", func(t *testing.T) {
		task := RepairTask{
			Contract: Contract{
				Install: "i",
				Test:    "t",
				UITest:  &UITestContract{TimeoutSeconds: float64Ptr(15)},
			},
			Failure: FailureSpec{Step: strPtr("playwright-fixed")},
		}
		callIdx := 0
		rep := runScenario(t, task, stubRepairRunner(func(ctx context.Context, req RepairAgentRequest) error {
			_ = os.WriteFile(filepath.Join(req.WorkDir, "app.js"), []byte("fixed\n"), 0o644)
			return nil
		}), func(ctx context.Context, cmdStr, cwd string, extraEnv map[string]string, timeout time.Duration) (int, string) {
			callIdx++
			if cmdStr == "mca-ui-test" {
				return 70, "unavailable"
			}
			return 0, ""
		}, 5*time.Second)
		if rep.Status != "infra" {
			t.Fatalf("expected infra for rc=70, got %#v", rep)
		}
		if callIdx != 3 {
			t.Fatalf("expected 3 shell calls (install, test, mca-ui-test), got %d", callIdx)
		}
	})

	t.Run("timeout_with_ui_test_is_infra_without_is_no_patch", func(t *testing.T) {
		hanging := stubRepairRunner(func(ctx context.Context, req RepairAgentRequest) error {
			<-ctx.Done()
			return ctx.Err()
		})
		shellOK := func(ctx context.Context, cmdStr, cwd string, extraEnv map[string]string, timeout time.Duration) (int, string) {
			return 0, ""
		}

		repNoUI := runScenario(t, RepairTask{Contract: Contract{Install: "i", Test: "t"}}, hanging, shellOK, 60*time.Millisecond)
		if repNoUI.Status != "no_patch" {
			t.Fatalf("expected no_patch on timeout without ui_test, got %#v", repNoUI)
		}
		repUI := runScenario(t, RepairTask{Contract: Contract{Install: "i", Test: "t", UITest: &UITestContract{TimeoutSeconds: float64Ptr(15)}}}, hanging, shellOK, 60*time.Millisecond)
		if repUI.Status != "infra" {
			t.Fatalf("expected infra on timeout with ui_test, got %#v", repUI)
		}
	})
}

type stubRepairRunner func(ctx context.Context, req RepairAgentRequest) error

func (f stubRepairRunner) RunRepairAgent(ctx context.Context, req RepairAgentRequest) error {
	return f(ctx, req)
}

func TestUIParseDiagnoseAndScreenshots(t *testing.T) {
	good := DeclaredUIReport{
		Status: "pass",
		Journeys: []DeclaredJourneyReport{{
			ID:           "home",
			Executed:     true,
			Observations: "Titre \"Demo App\"\nligne 2",
			Screenshots:  []string{"home.png"},
		}},
		ConsoleErrors: []string{},
	}
	goodJSON, _ := json.Marshal(good)

	t.Run("parse_report_structured_preserves_quotes_and_newlines", func(t *testing.T) {
		var obs []Observation
		ev := openhands.Event{
			Source:        "agent",
			AssistantText: "<report>\n" + string(goodJSON) + "\n</report>",
			Raw:           json.RawMessage(`{}`),
		}
		RecordEvent(&obs, ev)
		rep := ParseReport(obs)
		if rep == nil || rep.Status != "pass" {
			t.Fatalf("expected pass report, got %#v", rep)
		}
	})

	t.Run("parse_report_ignores_user_and_template", func(t *testing.T) {
		obs := []Observation{
			{Source: "user", Text: "<report>" + string(goodJSON) + "</report>"},
			{Source: "agent-report", Text: `<report>{"status": "pass|fail|inconclusive", "journeys": []}</report>`},
		}
		if rep := ParseReport(obs); rep != nil {
			t.Fatalf("expected nil, got %#v", rep)
		}
	})

	t.Run("parse_report_last_valid_wins", func(t *testing.T) {
		obs := []Observation{
			{Source: "agent-report", Text: `<report>{"status":"fail","journeys":[]}</report>`},
			{Source: "agent-report", Text: `<report>{"status":"pass","journeys":[]}</report>`},
		}
		rep := ParseReport(obs)
		if rep == nil || rep.Status != "pass" {
			t.Fatalf("expected last valid 'pass', got %#v", rep)
		}
	})

	t.Run("diagnose_report_broken_and_missing", func(t *testing.T) {
		d1 := DiagnoseReport([]Observation{
			{Source: "user", Text: "prompt"},
			{Source: "agent-report", Text: `<report>{"status": "pass", "journeys": [}</report>`},
		})
		if !strings.Contains(d1, "blocs<report>=1") || !strings.Contains(d1, "JSON invalide") {
			t.Fatalf("unexpected diagnosis: %s", d1)
		}
		d2 := DiagnoseReport([]Observation{{Source: "agent", Text: "texte libre"}})
		if !strings.Contains(d2, "blocs<report>=0") {
			t.Fatalf("unexpected diagnosis: %s", d2)
		}
	})

	t.Run("find_and_attribute_screenshots", func(t *testing.T) {
		outDir := t.TempDir()
		cwdDir := t.TempDir()
		_ = os.WriteFile(filepath.Join(outDir, "page-3.png"), []byte("3"), 0o644)
		_ = os.WriteFile(filepath.Join(outDir, "page-1.png"), []byte("1"), 0o644)
		_ = os.WriteFile(filepath.Join(cwdDir, "home_page.png"), []byte("h"), 0o644)
		_ = os.WriteFile(filepath.Join(cwdDir, "notes.txt"), []byte("n"), 0o644)

		// Ordre chronologique : page-3.png (t=1000), page-1.png (t=1001)
		_ = os.Chtimes(filepath.Join(outDir, "page-3.png"), time.Unix(1000, 0), time.Unix(1000, 0))
		_ = os.Chtimes(filepath.Join(outDir, "page-1.png"), time.Unix(1001, 0), time.Unix(1001, 0))

		found := FindScreenshots([]string{outDir, cwdDir})
		if len(found) != 3 {
			t.Fatalf("expected 3 screenshots, got %#v", found)
		}
		journeys := []JourneySpec{{ID: "home"}, {ID: "add-task"}, {ID: "health"}}
		attr := AttributeScreenshots(journeys, map[string]DeclaredJourneyReport{}, found)
		if !reflect.DeepEqual(attr["home"].Screenshots, []string{"home_page.png"}) || attr["home"].Attribution != "nom" {
			t.Fatalf("unexpected home attribution: %+v", attr["home"])
		}
		if !reflect.DeepEqual(attr["add-task"].Screenshots, []string{"page-3.png"}) || attr["add-task"].Attribution != "ordre" {
			t.Fatalf("unexpected add-task attribution: %+v", attr["add-task"])
		}
		if !reflect.DeepEqual(attr["health"].Screenshots, []string{"page-1.png"}) || attr["health"].Attribution != "ordre" {
			t.Fatalf("unexpected health attribution: %+v", attr["health"])
		}
	})
}

func TestRunUIEndToEndReminderArtifactsCapAndMustObserve(t *testing.T) {
	outDir := t.TempDir()
	cwdDir := t.TempDir()

	// Crée 45 captures pour vérifier l'ordre alphabétique ET le plafond de 40 artefacts !
	for i := 1; i <= 45; i++ {
		name := fmt.Sprintf("shot-%02d.png", i)
		_ = os.WriteFile(filepath.Join(outDir, name), []byte("png-"+name), 0o644)
	}
	// Capture nommée pour le parcours home (vient alphabétiquement en tête : a-home.png)
	_ = os.WriteFile(filepath.Join(cwdDir, "a-home.png"), []byte("png-home"), 0o644)

	var mu sync.Mutex
	var uploadedOrder []string
	var finalReport UIReport

	ctrlSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer ui-tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/api/worker/ui-artifact":
			name := r.URL.Query().Get("name")
			mu.Lock()
			uploadedOrder = append(uploadedOrder, name)
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"stored":"ok"}`))
		case "/api/worker/ui-report":
			var rep UIReport
			_ = json.NewDecoder(r.Body).Decode(&rep)
			mu.Lock()
			finalReport = rep
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"verdict":"pass"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ctrlSrv.Close()

	llmSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":"qwen-ui"}]}`))
	}))
	defer llmSrv.Close()

	turns := 0
	ohSrv, capturedReq := startFakeOpenHands(t, func(turn int, msg string, convReq openhands.CreateConversationRequest, push func(testWorkerEvent)) {
		turns = turn
		if turn == 1 {
			// Tour 1 : le navigateur observe "Demo App" mais l'agent oublie <report>
			push(testWorkerEvent{
				ID:     "u1",
				Kind:   "ObservationEvent",
				Source: "environment",
				Output: "Page snapshot: <h1>Demo App</h1>",
			})
			push(testWorkerEvent{
				ID:     "u2",
				Kind:   "ActionEvent",
				Source: "agent",
				Action: &testWorkerAction{Kind: "FinishAction", Message: "Tout semble bon !"},
			})
			push(testWorkerEvent{ID: "u3", Kind: "AgentStateChangedObservation", Source: "agent", AgentState: "finished"})
			return
		}
		// Tour 2 (rappel) : l'agent renvoie enfin <report> avec une erreur favicon non bloquante
		rep := `<report>{"status":"pass","journeys":[{"id":"home","executed":true,"observations":"OK","screenshots":["a-home.png"]}],"console_errors":["404 favicon.ico"]}</report>`
		push(testWorkerEvent{
			ID:     "u4",
			Kind:   "ActionEvent",
			Source: "agent",
			Action: &testWorkerAction{Kind: "FinishAction", Message: rep},
		})
		push(testWorkerEvent{ID: "u5", Kind: "AgentStateChangedObservation", Source: "agent", AgentState: "finished"})
	})

	var stdout bytes.Buffer
	rc := RunUI(context.Background(), UIConfig{
		ControllerURL:      ctrlSrv.URL,
		Token:              "ui-tok",
		BaseURL:            llmSrv.URL + "/v1",
		Model:              "qwen-ui",
		APIKey:             "llm-k",
		TargetURL:          "http://demo-app.preview.svc:3000/",
		Candidate:          json.RawMessage(`{"repo":"ci-admin/demo","pr":1,"sha":"abc"}`),
		Journeys:           []JourneySpec{{ID: "home", Description: "Ouvre la page", MustObserve: []string{"Demo App", "Absente"}}},
		Timeout:            10 * time.Second,
		OutDir:             outDir,
		WorkDir:            "/workspace",
		Cwd:                cwdDir,
		PlaywrightBrowsers: "/ms-playwright",
		OpenHands:          openhands.ServerConfig{BaseURL: ohSrv.URL, ReadyInterval: 10 * time.Millisecond},
		SkipPurgeEnv:       true,
		Stdout:             &stdout,
		Stderr:             io.Discard,
	})
	if rc != 0 {
		t.Fatalf("RunUI rc=%d", rc)
	}
	if turns != 2 {
		t.Fatalf("expected 2 turns (initial + 1 reminder), got %d", turns)
	}

	// Vérifie la config MCP Playwright envoyée à OpenHands (tools=[] strict)
	if len(capturedReq.Agent.Tools) != 0 {
		t.Fatalf("UI agent must have empty tools=[], got %+v", capturedReq.Agent.Tools)
	}
	if capturedReq.Agent.FilterToolsRegex != AllowedUIToolsRegex {
		t.Fatalf("unexpected filter_tools_regex: %q", capturedReq.Agent.FilterToolsRegex)
	}
	pwCfg, ok := capturedReq.Agent.MCPConfig["playwright"]
	if !ok || pwCfg.Command != "playwright-mcp" {
		t.Fatalf("unexpected mcp_config: %#v", capturedReq.Agent.MCPConfig)
	}

	// Vérifie l'ordre alphabétique et le plafond de 40 artefacts
	mu.Lock()
	uploaded := append([]string(nil), uploadedOrder...)
	rep := finalReport
	mu.Unlock()
	if len(uploaded) != 40 {
		t.Fatalf("expected 40 uploaded artifacts (cap), got %d", len(uploaded))
	}
	if !sort.StringsAreSorted(uploaded) {
		t.Fatalf("artifacts not uploaded in alphabetical order: %v", uploaded[:5])
	}
	if uploaded[0] != "a-home.png" {
		t.Fatalf("expected first uploaded artifact a-home.png, got %q", uploaded[0])
	}

	// Vérifie le rapport final (must_observe déterministe + filtrage favicon)
	if rep.Status != "pass" {
		t.Fatalf("expected status pass, got %#v", rep)
	}
	if rep.ConsoleErrorsBlocking {
		t.Fatalf("favicon error must not be blocking: %#v", rep)
	}
	if len(rep.Journeys) != 1 || len(rep.Journeys[0].Checks) != 2 {
		t.Fatalf("unexpected journeys/checks: %#v", rep.Journeys)
	}
	c0 := rep.Journeys[0].Checks[0]
	c1 := rep.Journeys[0].Checks[1]
	if c0.Text != "Demo App" || !c0.Found {
		t.Fatalf("expected Demo App found=true, got %#v", c0)
	}
	if c1.Text != "Absente" || c1.Found {
		t.Fatalf("expected Absente found=false, got %#v", c1)
	}

	// Vérifie le nettoyage du dossier temporaire OutDir
	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatalf("readdir outDir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected outDir to be cleaned up, found %d entries", len(entries))
	}
}

func TestRunUIInfraError(t *testing.T) {
	var finalReport UIInfraReport
	ctrlSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/worker/ui-report" {
			_ = json.NewDecoder(r.Body).Decode(&finalReport)
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer ctrlSrv.Close()

	llmSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":"qwen-ui"}]}`))
	}))
	defer llmSrv.Close()

	rc := RunUI(context.Background(), UIConfig{
		ControllerURL: ctrlSrv.URL,
		Token:         "t",
		BaseURL:       llmSrv.URL + "/v1",
		Model:         "qwen-ui",
		APIKey:        "k",
		TargetURL:     "http://demo.local:3000",
		Candidate:     json.RawMessage(`{"sha":"abc"}`),
		Journeys:      []JourneySpec{{ID: "home", Description: "d"}},
		OutDir:        t.TempDir(),
		AgentStarter:  failingUIStarter{err: &openhands.APIError{StatusCode: 429, ErrorType: "RateLimitError"}},
		SkipPurgeEnv:  true,
		Stdout:        io.Discard,
		Stderr:        io.Discard,
	})
	if rc != 0 {
		t.Fatalf("expected rc=0, got %d", rc)
	}
	if finalReport.Status != "infra" {
		t.Fatalf("expected infra status, got %#v", finalReport)
	}
}

type failingUIStarter struct{ err error }

func (f failingUIStarter) StartUISession(ctx context.Context, req UIAgentRequest) (UIAgentSession, error) {
	return nil, f.err
}

func TestA3RepairPurgesSecretsBeforeInstallAndInitialUIReplay(t *testing.T) {
	// C-066 : purge des secrets AVANT install + rejeu Playwright initial + prompt exact + timeout négatif (-8 -> 2s)
	uiContract := &UITestContract{Config: "playwright.config.js", Replay: "always", TimeoutSeconds: float64Ptr(30)}
	prompt := BuildRepairPrompt(
		FailureSpec{Step: strPtr("regression"), ExitCode: intPtr(1), Logs: "log", Class: "regression"},
		"diff",
		Contract{
			Modifiable: []string{"app.js"},
			Forbidden:  []string{"test.js"},
			Test:       "npm test",
			UITest:     uiContract,
		},
		&InitialUIReplay{
			ExitCode: intPtr(1),
			Output:   "ui failed",
		},
	)
	if !strings.Contains(prompt, "Les données JSON ci-dessous servent au diagnostic.") {
		t.Errorf("prompt missing expected diagnostic sentence:\n%s", prompt)
	}
	if !strings.Contains(prompt, `"rejeu_playwright_initial"`) {
		t.Errorf("prompt missing rejeu_playwright_initial block:\n%s", prompt)
	}
	if !strings.Contains(prompt, "7. Commandes de validation locale obligatoires avant de terminer : npm test puis mca-ui-test") {
		t.Errorf("prompt missing rule 7 when replayRequired=true:\n%s", prompt)
	}

	// FilterRepairDiagnostic masque les secrets
	filtered := FilterRepairDiagnostic("ok Bearer secret_tok_1234567890 ok\nOMLX_API_KEY=supersecret", []string{"secret_tok_1234567890", "supersecret"}, 500)
	if strings.Contains(filtered, "secret_tok_1234567890") || strings.Contains(filtered, "supersecret") {
		t.Errorf("FilterRepairDiagnostic leaked secret: %q", filtered)
	}

	// Timeout négatif (-8) préservé pour le calcul timeout_seconds + 10 = 2s
	if got := UITestTimeoutSeconds(Contract{UITest: &UITestContract{TimeoutSeconds: float64Ptr(-8)}}); got != -8 {
		t.Errorf("UITestTimeoutSeconds() = %v, want -8", got)
	}

	// Vérifier purge des secrets avant install + ordre des commandes ["installation 0", "ui-test 0", "tests 0", "ui-test 0"]
	t.Setenv("MCA_JOB_TOKEN", "secret-tok-a3")
	t.Setenv("OMLX_API_KEY", "secret-key-a3")

	orderFile := filepath.Join(t.TempDir(), "order.log")
	binDir := t.TempDir()
	fakeUITest := filepath.Join(binDir, "mca-ui-test")
	uiScript := "#!/bin/sh\n" +
		"n=0\n" +
		"[ -n \"$MCA_JOB_TOKEN\" ] && n=$((n+1))\n" +
		"[ -n \"$OMLX_API_KEY\" ] && n=$((n+1))\n" +
		"echo \"ui-test $n\" >> \"" + orderFile + "\"\n" +
		"exit 0\n"
	if err := os.WriteFile(fakeUITest, []byte(uiScript), 0o755); err != nil {
		t.Fatalf("write fake ui-test: %v", err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	installCmd := "n=0; [ -n \"$MCA_JOB_TOKEN\" ] && n=$((n+1)); [ -n \"$OMLX_API_KEY\" ] && n=$((n+1)); echo \"installation $n\" >> \"" + orderFile + "\""
	testCmd := "n=0; [ -n \"$MCA_JOB_TOKEN\" ] && n=$((n+1)); [ -n \"$OMLX_API_KEY\" ] && n=$((n+1)); echo \"tests $n\" >> \"" + orderFile + "\""

	snapshot := makeSnapshotTarGz(t, map[string]string{"app.js": "v1\n"})
	task := RepairTask{
		Failure: FailureSpec{Step: strPtr("regression"), ExitCode: intPtr(1), Logs: "test failed"},
		Contract: Contract{
			Modifiable: []string{"app.js"},
			Forbidden:  []string{"test.js"},
			Install:    installCmd,
			Test:       testCmd,
			UITest:     uiContract,
		},
		UpdateDiff: "diff",
	}

	var gotReports []RepairReport
	var gotMu sync.Mutex
	ctrlSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/worker/task":
			_ = json.NewEncoder(w).Encode(task)
		case "/api/worker/snapshot":
			w.Header().Set("Content-Type", "application/gzip")
			_, _ = w.Write(snapshot)
		case "/api/worker/patch":
			var rep RepairReport
			_ = json.NewDecoder(r.Body).Decode(&rep)
			gotMu.Lock()
			gotReports = append(gotReports, rep)
			gotMu.Unlock()
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ctrlSrv.Close()

	llmSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"m1"}]}`))
	}))
	defer llmSrv.Close()

	var capturedPrompt string
	runner := fakeRepairRunner{fn: func(ctx context.Context, req RepairAgentRequest) error {
		capturedPrompt = req.Prompt
		return os.WriteFile(filepath.Join(req.WorkDir, "app.js"), []byte("v2\n"), 0o644)
	}}

	workDir := filepath.Join(t.TempDir(), "repo")
	rc := RunRepair(context.Background(), RepairConfig{
		ControllerURL: ctrlSrv.URL,
		Token:         "secret-tok-a3",
		BaseURL:       llmSrv.URL,
		Model:         "m1",
		APIKey:        "secret-key-a3",
		WorkDir:       workDir,
		MaxSteps:      5,
		Timeout:       30 * time.Second,
		AgentRunner:   runner,
		HTTPClient:    ctrlSrv.Client(),
		Stdout:        io.Discard,
		Stderr:        io.Discard,
	})
	if rc != 0 {
		t.Fatalf("RunRepair rc = %d, want 0", rc)
	}

	rawOrder, err := os.ReadFile(orderFile)
	if err != nil {
		t.Fatalf("read order log: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(rawOrder)), "\n")
	wantLines := []string{"installation 0", "ui-test 0", "tests 0", "ui-test 0"}
	if !reflect.DeepEqual(lines, wantLines) {
		t.Errorf("command order/secrets = %v, want %v", lines, wantLines)
	}
	if !strings.Contains(capturedPrompt, `"rejeu_playwright_initial"`) {
		t.Errorf("agent prompt missing initial UI replay diagnostic")
	}
	gotMu.Lock()
	defer gotMu.Unlock()
	if len(gotReports) != 1 || gotReports[0].Status != "patch" {
		t.Errorf("unexpected repair reports: %#v", gotReports)
	}
}

type fakeRepairRunner struct {
	fn func(ctx context.Context, req RepairAgentRequest) error
}

func (f fakeRepairRunner) RunRepairAgent(ctx context.Context, req RepairAgentRequest) error {
	return f.fn(ctx, req)
}

func TestRunUIPassesOutDirToAgentStarter(t *testing.T) {
	llmSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"data":[{"id":"qwen-ui"}]}`))
	}))
	defer llmSrv.Close()

	ctrlSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer ctrlSrv.Close()

	outDir := t.TempDir()
	var gotOutDir string
	starter := fakeUIStarterFunc(func(_ context.Context, req UIAgentRequest) (UIAgentSession, error) {
		gotOutDir = req.OutDir
		return nil, fmt.Errorf("stop-after-capture")
	})
	_ = RunUI(context.Background(), UIConfig{
		ControllerURL: ctrlSrv.URL,
		Token:         "tok",
		BaseURL:       llmSrv.URL + "/v1",
		Model:         "qwen-ui",
		APIKey:        "key",
		TargetURL:     "http://demo.preview.svc:3000",
		Journeys:      []JourneySpec{{ID: "home", Description: "Home"}},
		OutDir:        outDir,
		AgentStarter:  starter,
		SkipPurgeEnv:  true,
		Stdout:        io.Discard,
		Stderr:        io.Discard,
	})
	if gotOutDir != outDir {
		t.Fatalf("expected UIAgentRequest.OutDir=%q, got %q", outDir, gotOutDir)
	}
}

type fakeUIStarterFunc func(ctx context.Context, req UIAgentRequest) (UIAgentSession, error)

func (f fakeUIStarterFunc) StartUISession(ctx context.Context, req UIAgentRequest) (UIAgentSession, error) {
	return f(ctx, req)
}
