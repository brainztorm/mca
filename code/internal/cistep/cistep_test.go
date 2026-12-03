package cistep

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func newTestRunner(t *testing.T, baseURL string) (*Runner, *bytes.Buffer, *bytes.Buffer, *[]time.Duration) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	var sleeps []time.Duration
	r := &Runner{
		Cfg: Config{
			MCAURL:           baseURL,
			MCAToken:         "tok-secret-test",
			CIRepo:           "ci-admin/demo-app",
			CICommitSHA:      "deadbeef1234",
			CICommitPR:       "42",
			CIPipelineNumber: "7",
			CIPipelineStatus: "success",
			CIWorkspace:      "/workspace",
		},
		WorkDir: t.TempDir(),
		Stdout:  &stdout,
		Stderr:  &stderr,
		Sleep: func(d time.Duration) {
			sleeps = append(sleeps, d)
		},
	}
	return r, &stdout, &stderr, &sleeps
}

type failingTransport struct {
	calls atomic.Int32
	err   error
}

func (f *failingTransport) RoundTrip(*http.Request) (*http.Response, error) {
	f.calls.Add(1)
	return nil, f.err
}

func TestCallSuccessAndPayload(t *testing.T) {
	var gotAuth, gotCT, gotPath string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		gotAuth = req.Header.Get("Authorization")
		gotCT = req.Header.Get("Content-Type")
		gotPath = req.URL.Path
		b, _ := io.ReadAll(req.Body)
		_ = json.Unmarshal(b, &gotBody)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	r, stdout, _, sleeps := newTestRunner(t, srv.URL)
	r.Cfg.CICommitPR = "" // vide -> 0 attendu

	code := r.Run([]string{"call", "/api/main/verify"})
	if code != ExitOK {
		t.Fatalf("code=%d, attendu 0", code)
	}
	if len(*sleeps) != 0 {
		t.Fatalf("aucun sleep attendu, got %v", *sleeps)
	}
	if gotAuth != "Bearer tok-secret-test" || gotCT != "application/json" || gotPath != "/api/main/verify" {
		t.Fatalf("requête inattendue: auth=%q ct=%q path=%q", gotAuth, gotCT, gotPath)
	}
	if gotBody["repo"] != "ci-admin/demo-app" || gotBody["sha"] != "deadbeef1234" ||
		gotBody["pr"] != float64(0) || gotBody["pipeline"] != float64(7) || gotBody["status"] != "success" {
		t.Fatalf("corps JSON inattendu: %#v", gotBody)
	}
	if strings.TrimSpace(stdout.String()) != `{"ok":true}` {
		t.Fatalf("stdout inattendu: %q", stdout.String())
	}
	respFile, err := os.ReadFile(filepath.Join(r.WorkDir, ".mca", "resp.json"))
	if err != nil || string(respFile) != `{"ok":true}` {
		t.Fatalf("resp.json inattendu: %q err=%v", string(respFile), err)
	}
}

func TestCallRetriesAndExitCodes(t *testing.T) {
	cases := []struct {
		name      string
		statuses  []int
		wantCode  int
		wantCalls int
	}{
		{"retry_503_then_200", []int{503, 502, 200}, ExitOK, 3},
		{"retry_408_429_500_504_exhausted", []int{408, 429, 500, 504}, ExitInfra, 4},
		{"retry_429_exhausted_returns_1", []int{429, 429, 429, 429}, ExitFail, 4},
		{"no_retry_400", []int{400}, ExitFail, 1},
		{"no_retry_409", []int{409}, ExitFail, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				idx := int(calls.Add(1)) - 1
				st := tc.statuses[len(tc.statuses)-1]
				if idx < len(tc.statuses) {
					st = tc.statuses[idx]
				}
				w.WriteHeader(st)
				_, _ = w.Write([]byte(`{"status":"test"}`))
			}))
			defer srv.Close()

			r, _, _, sleeps := newTestRunner(t, srv.URL)
			code := r.Run([]string{"call", "/api/candidate/policy"})
			if code != tc.wantCode {
				t.Fatalf("code=%d, attendu %d", code, tc.wantCode)
			}
			if int(calls.Load()) != tc.wantCalls {
				t.Fatalf("calls=%d, attendu %d", calls.Load(), tc.wantCalls)
			}
			if len(*sleeps) != tc.wantCalls-1 {
				t.Fatalf("sleeps=%d, attendu %d", len(*sleeps), tc.wantCalls-1)
			}
		})
	}

	t.Run("network_error_4_attempts_returns_70", func(t *testing.T) {
		tr := &failingTransport{err: errors.New("dial tcp refused")}
		r, _, _, sleeps := newTestRunner(t, "http://unreachable.local")
		r.Transport = tr
		code := r.Run([]string{"call", "/api/candidate-result"})
		if code != ExitInfra {
			t.Fatalf("code=%d, attendu 70", code)
		}
		if tr.calls.Load() != 4 {
			t.Fatalf("calls=%d, attendu 4", tr.calls.Load())
		}
		if len(*sleeps) != 3 {
			t.Fatalf("sleeps=%d, attendu 3", len(*sleeps))
		}
	})
}

func TestSecurityGate(t *testing.T) {
	cases := []struct {
		name      string
		writeOSV  bool
		osvRC     string
		osvJSON   string
		statuses  []int
		wantCode  int
		wantCalls int
		wantRC    string
		wantBody  string
	}{
		{"defaults_missing_files_200", false, "", "", []int{200}, ExitOK, 1, "127", "null"},
		{"empty_osv_json_409", true, "1", "", []int{409}, ExitFail, 1, "1", "null"},
		{"payload_422_verdict", true, "0", `{"results":[]}`, []int{422}, ExitVerdictFail, 1, "0", `{"results":[]}`},
		{"transient_503_then_200", true, "0", `{"ok":1}`, []int{503, 200}, ExitOK, 2, "0", `{"ok":1}`},
		{"transient_500_exhausted_70", true, "0", `{}`, []int{500, 500, 500, 500}, ExitInfra, 4, "0", `{}`},
		{"unexpected_400_returns_70", true, "0", `{}`, []int{400}, ExitInfra, 1, "0", `{}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			var gotQuery string
			var gotBody string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				idx := int(calls.Add(1)) - 1
				gotQuery = req.URL.RawQuery
				b, _ := io.ReadAll(req.Body)
				gotBody = string(b)
				st := tc.statuses[len(tc.statuses)-1]
				if idx < len(tc.statuses) {
					st = tc.statuses[idx]
				}
				w.WriteHeader(st)
				_, _ = w.Write([]byte(`{"verdict":"checked"}`))
			}))
			defer srv.Close()

			r, _, _, _ := newTestRunner(t, srv.URL)
			if tc.writeOSV {
				dir := filepath.Join(r.WorkDir, ".mca")
				if err := os.MkdirAll(dir, 0o777); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "osv.rc"), []byte(tc.osvRC+"\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "osv.json"), []byte(tc.osvJSON), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			code := r.Run([]string{"security-gate"})
			if code != tc.wantCode {
				t.Fatalf("code=%d, attendu %d", code, tc.wantCode)
			}
			if int(calls.Load()) != tc.wantCalls {
				t.Fatalf("calls=%d, attendu %d", calls.Load(), tc.wantCalls)
			}
			if gotBody != tc.wantBody {
				t.Fatalf("body=%q, attendu %q", gotBody, tc.wantBody)
			}
			if !strings.Contains(gotQuery, "osv_rc="+tc.wantRC) || !strings.Contains(gotQuery, "pr=42") {
				t.Fatalf("query inattendue: %q", gotQuery)
			}
		})
	}
}

func TestSecurityReferenceRetriesAllNon2xx(t *testing.T) {
	t.Run("retries_400_then_succeeds", func(t *testing.T) {
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if calls.Add(1) < 3 {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"err":"retry"}`))
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
		}))
		defer srv.Close()

		r, _, _, sleeps := newTestRunner(t, srv.URL)
		code := r.Run([]string{"security-reference"})
		if code != ExitOK {
			t.Fatalf("code=%d, attendu 0", code)
		}
		if calls.Load() != 3 || len(*sleeps) != 2 {
			t.Fatalf("calls=%d sleeps=%d", calls.Load(), len(*sleeps))
		}
	})

	t.Run("exhausted_4xx_returns_1", func(t *testing.T) {
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			calls.Add(1)
			w.WriteHeader(http.StatusConflict)
		}))
		defer srv.Close()

		r, _, _, _ := newTestRunner(t, srv.URL)
		code := r.Run([]string{"security-reference"})
		if code != ExitFail || calls.Load() != 4 {
			t.Fatalf("code=%d calls=%d, attendu 1 et 4", code, calls.Load())
		}
	})

	t.Run("exhausted_5xx_returns_70", func(t *testing.T) {
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			calls.Add(1)
			w.WriteHeader(http.StatusBadGateway)
		}))
		defer srv.Close()

		r, _, _, _ := newTestRunner(t, srv.URL)
		code := r.Run([]string{"security-reference"})
		if code != ExitInfra || calls.Load() != 4 {
			t.Fatalf("code=%d calls=%d, attendu 70 et 4", code, calls.Load())
		}
	})
}

func TestQualityGateNoRetry(t *testing.T) {
	cases := []struct {
		status   int
		wantCode int
	}{
		{200, ExitOK},
		{409, ExitFail},
		{422, ExitVerdictFail},
		{503, ExitInfra},
	}

	for _, tc := range cases {
		var calls atomic.Int32
		var gotScanRC, gotCETask string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			calls.Add(1)
			gotScanRC = req.URL.Query().Get("scan_rc")
			gotCETask = req.URL.Query().Get("ce_task")
			w.WriteHeader(tc.status)
			_, _ = w.Write([]byte(`{"gate":"MCA"}`))
		}))

		r, stdout, _, sleeps := newTestRunner(t, srv.URL)
		dir := filepath.Join(r.WorkDir, ".mca")
		if err := os.MkdirAll(dir, 0o777); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "sonar.rc"), []byte("0\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		report := "projectKey=demo-app-pr42\nceTaskId=AY12345\nceTaskId=SECOND\n"
		if err := os.WriteFile(filepath.Join(dir, "report-task.txt"), []byte(report), 0o644); err != nil {
			t.Fatal(err)
		}

		code := r.Run([]string{"quality-gate"})
		srv.Close()

		if code != tc.wantCode {
			t.Fatalf("status=%d: code=%d, attendu %d", tc.status, code, tc.wantCode)
		}
		if calls.Load() != 1 || len(*sleeps) != 0 {
			t.Fatalf("quality-gate ne doit faire aucune reprise: calls=%d sleeps=%d", calls.Load(), len(*sleeps))
		}
		if gotScanRC != "0" || gotCETask != "AY12345" {
			t.Fatalf("params inattendus: scan_rc=%q ce_task=%q", gotScanRC, gotCETask)
		}
		if strings.TrimSpace(stdout.String()) != `{"gate":"MCA"}` {
			t.Fatalf("stdout=%q", stdout.String())
		}
		b, err := os.ReadFile(filepath.Join(dir, "sonar.json"))
		if err != nil || string(b) != `{"gate":"MCA"}` {
			t.Fatalf("sonar.json=%q err=%v", string(b), err)
		}
	}

	t.Run("default_scan_rc_127_and_missing_report", func(t *testing.T) {
		var gotScanRC, gotCETask string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			gotScanRC = req.URL.Query().Get("scan_rc")
			gotCETask = req.URL.Query().Get("ce_task")
			w.WriteHeader(200)
			_, _ = w.Write([]byte(`{}`))
		}))
		defer srv.Close()

		r, _, _, _ := newTestRunner(t, srv.URL)
		if code := r.Run([]string{"quality-gate"}); code != ExitOK {
			t.Fatalf("code=%d", code)
		}
		if gotScanRC != "127" || gotCETask != "" {
			t.Fatalf("scan_rc=%q ce_task=%q", gotScanRC, gotCETask)
		}
	})
}

func TestPreviewRequestAndReady(t *testing.T) {
	t.Run("preview_request_retries_202_and_5xx_then_writes_files", func(t *testing.T) {
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			n := calls.Add(1)
			var body map[string]any
			_ = json.NewDecoder(req.Body).Decode(&body)
			if body["digest"] != "sha256:abc123" {
				t.Errorf("digest inattendu: %v", body["digest"])
			}
			switch n {
			case 1:
				w.WriteHeader(http.StatusAccepted)
			case 2:
				w.WriteHeader(http.StatusInternalServerError)
			case 3:
				w.WriteHeader(http.StatusBadGateway)
			default:
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"url":"http://demo-pr42.mca.local","preview_id":"pv-42"}`))
			}
		}))
		defer srv.Close()

		r, _, _, sleeps := newTestRunner(t, srv.URL)
		dir := filepath.Join(r.WorkDir, ".mca")
		_ = os.MkdirAll(dir, 0o777)
		_ = os.WriteFile(filepath.Join(dir, "image.digest"), []byte("sha256:abc123\n"), 0o644)

		code := r.Run([]string{"preview-request"})
		if code != ExitOK {
			t.Fatalf("code=%d, attendu 0", code)
		}
		if calls.Load() != 4 || len(*sleeps) != 3 {
			t.Fatalf("calls=%d sleeps=%d", calls.Load(), len(*sleeps))
		}
		for _, d := range *sleeps {
			if d != 10*time.Second {
				t.Fatalf("sleep=%v, attendu 10s", d)
			}
		}
		u, _ := os.ReadFile(filepath.Join(dir, "preview.url"))
		pid, _ := os.ReadFile(filepath.Join(dir, "preview.id"))
		if strings.TrimSpace(string(u)) != "http://demo-pr42.mca.local" || strings.TrimSpace(string(pid)) != "pv-42" {
			t.Fatalf("url=%q pid=%q", string(u), string(pid))
		}
	})

	t.Run("preview_request_4xx_stops_with_1", func(t *testing.T) {
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			calls.Add(1)
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"error":"conflict"}`))
		}))
		defer srv.Close()

		r, _, _, _ := newTestRunner(t, srv.URL)
		dir := filepath.Join(r.WorkDir, ".mca")
		_ = os.MkdirAll(dir, 0o777)
		_ = os.WriteFile(filepath.Join(dir, "image.digest"), []byte("sha256:abc"), 0o644)

		if code := r.Run([]string{"preview-request"}); code != ExitFail || calls.Load() != 1 {
			t.Fatalf("code=%d calls=%d", code, calls.Load())
		}
	})

	t.Run("preview_request_exhaustion_120_returns_70", func(t *testing.T) {
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			calls.Add(1)
			w.WriteHeader(http.StatusAccepted)
		}))
		defer srv.Close()

		r, _, _, sleeps := newTestRunner(t, srv.URL)
		dir := filepath.Join(r.WorkDir, ".mca")
		_ = os.MkdirAll(dir, 0o777)
		_ = os.WriteFile(filepath.Join(dir, "image.digest"), []byte("sha256:abc"), 0o644)

		if code := r.Run([]string{"preview-request"}); code != ExitInfra {
			t.Fatalf("code=%d, attendu 70", code)
		}
		if calls.Load() != 120 || len(*sleeps) != 119 {
			t.Fatalf("calls=%d sleeps=%d", calls.Load(), len(*sleeps))
		}
	})

	t.Run("preview_ready_200_409_and_timeout", func(t *testing.T) {
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.URL.Path != "/api/preview/pv-42/status" || req.URL.Query().Get("digest") != "sha256:abc" {
				t.Errorf("requête inattendue: %s?%s", req.URL.Path, req.URL.RawQuery)
			}
			if calls.Add(1) < 3 {
				w.WriteHeader(http.StatusAccepted)
				_, _ = w.Write([]byte(`{"ready":false}`))
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ready":true}`))
		}))
		defer srv.Close()

		r, _, _, sleeps := newTestRunner(t, srv.URL)
		dir := filepath.Join(r.WorkDir, ".mca")
		_ = os.MkdirAll(dir, 0o777)
		_ = os.WriteFile(filepath.Join(dir, "image.digest"), []byte("sha256:abc"), 0o644)
		_ = os.WriteFile(filepath.Join(dir, "preview.id"), []byte("pv-42"), 0o644)

		if code := r.Run([]string{"preview-ready", "--loops", "5"}); code != ExitOK {
			t.Fatalf("code=%d, attendu 0", code)
		}
		if calls.Load() != 3 || len(*sleeps) != 2 || (*sleeps)[0] != 5*time.Second {
			t.Fatalf("calls=%d sleeps=%v", calls.Load(), *sleeps)
		}

		// Cas 409
		srv409 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"ready":false}`))
		}))
		defer srv409.Close()
		r.Cfg.MCAURL = srv409.URL
		if code := r.Run([]string{"preview-ready", "--loops", "3"}); code != ExitFail {
			t.Fatalf("409: code=%d, attendu 1", code)
		}

		// Cas épuisement -> 70 + message exact
		srv202 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusAccepted)
		}))
		defer srv202.Close()
		r2, out2, _, sleeps2 := newTestRunner(t, srv202.URL)
		dir2 := filepath.Join(r2.WorkDir, ".mca")
		_ = os.MkdirAll(dir2, 0o777)
		_ = os.WriteFile(filepath.Join(dir2, "image.digest"), []byte("sha256:abc"), 0o644)
		_ = os.WriteFile(filepath.Join(dir2, "preview.id"), []byte("pv-42"), 0o644)
		if code := r2.Run([]string{"preview-ready", "--loops", "4"}); code != ExitInfra {
			t.Fatalf("timeout: code=%d, attendu 70", code)
		}
		if !strings.Contains(out2.String(), "délai de readiness dépassé") || len(*sleeps2) != 3 {
			t.Fatalf("stdout=%q sleeps=%d", out2.String(), len(*sleeps2))
		}
	})
}

func TestUIAgentRequest(t *testing.T) {
	setupFiles := func(r *Runner) {
		dir := filepath.Join(r.WorkDir, ".mca")
		_ = os.MkdirAll(dir, 0o777)
		_ = os.WriteFile(filepath.Join(dir, "image.digest"), []byte("sha256:ui"), 0o644)
		_ = os.WriteFile(filepath.Join(dir, "preview.url"), []byte("http://pv.mca.local"), 0o644)
	}

	t.Run("null_job_skips_poll", func(t *testing.T) {
		var pollCalls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.Method == http.MethodPost {
				w.WriteHeader(200)
				_, _ = w.Write([]byte(`{"job":null}`))
				return
			}
			pollCalls.Add(1)
		}))
		defer srv.Close()

		r, _, _, _ := newTestRunner(t, srv.URL)
		setupFiles(r)
		if code := r.Run([]string{"ui-agent-request"}); code != ExitOK || pollCalls.Load() != 0 {
			t.Fatalf("code=%d pollCalls=%d", code, pollCalls.Load())
		}
	})

	cases := []struct {
		name       string
		pollStatus int
		pollBody   string
		wantCode   int
	}{
		{"poll_200", 200, `{"verdict":"pass"}`, ExitOK},
		{"poll_409", 409, `{"verdict":"superseded"}`, ExitFail},
		{"poll_422_fail", 422, `{"verdict":"fail"}`, ExitVerdictFail},
		{"poll_422_infra", 422, `{"verdict":"infra"}`, ExitInfra},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var polls atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if req.Method == http.MethodPost {
					w.WriteHeader(200)
					_, _ = w.Write([]byte(`{"job":"ui-job-1"}`))
					return
				}
				if polls.Add(1) == 1 {
					w.WriteHeader(http.StatusAccepted)
					return
				}
				w.WriteHeader(tc.pollStatus)
				_, _ = w.Write([]byte(tc.pollBody))
			}))
			defer srv.Close()

			r, _, _, _ := newTestRunner(t, srv.URL)
			setupFiles(r)
			if code := r.Run([]string{"ui-agent-request"}); code != tc.wantCode {
				t.Fatalf("code=%d, attendu %d", code, tc.wantCode)
			}
		})
	}

	t.Run("poll_exhaustion_180_returns_70", func(t *testing.T) {
		var polls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if req.Method == http.MethodPost {
				w.WriteHeader(200)
				_, _ = w.Write([]byte(`{"job":"ui-job-slow"}`))
				return
			}
			polls.Add(1)
			w.WriteHeader(http.StatusAccepted)
		}))
		defer srv.Close()

		r, _, _, sleeps := newTestRunner(t, srv.URL)
		setupFiles(r)
		if code := r.Run([]string{"ui-agent-request"}); code != ExitInfra {
			t.Fatalf("code=%d, attendu 70", code)
		}
		if polls.Load() != 180 || len(*sleeps) != 179 {
			t.Fatalf("polls=%d sleeps=%d", polls.Load(), len(*sleeps))
		}
	})
}

func TestPublishEvidenceArchiveAndHeaders(t *testing.T) {
	var gotHeaders http.Header
	var gotBody []byte
	var calls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		gotHeaders = req.Header.Clone()
		gotBody, _ = io.ReadAll(req.Body)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"stored":true}`))
	}))
	defer srv.Close()

	r, _, _, _ := newTestRunner(t, srv.URL)
	dir := filepath.Join(r.WorkDir, ".mca")
	_ = os.MkdirAll(filepath.Join(dir, "playwright"), 0o777)
	_ = os.WriteFile(filepath.Join(dir, "regression.log"), []byte("ok\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "playwright", "trace.txt"), []byte("trace"), 0o644)
	// Un ancien evidence.tgz doit être exclu de l'archive produite.
	_ = os.WriteFile(filepath.Join(dir, "evidence.tgz"), []byte("stale"), 0o644)

	code := r.Run([]string{"publish-evidence"})
	if code != ExitOK {
		t.Fatalf("code=%d, attendu 0", code)
	}
	if calls.Load() != 2 {
		t.Fatalf("calls=%d, attendu 2", calls.Load())
	}
	if gotHeaders.Get("X-Mca-Repo") != "ci-admin/demo-app" ||
		gotHeaders.Get("X-Mca-Pr") != "42" ||
		gotHeaders.Get("X-Mca-Pipeline") != "7" ||
		gotHeaders.Get("X-Mca-Sha") != "deadbeef1234" {
		t.Fatalf("en-têtes X-Mca-* invalides: %v", gotHeaders)
	}
	if ct := gotHeaders.Get("Content-Type"); ct != "" {
		t.Fatalf("Content-Type ne doit pas être imposé, got %q", ct)
	}

	// Vérifier le contenu du tar.gz reçu.
	gr, err := gzip.NewReader(bytes.NewReader(gotBody))
	if err != nil {
		t.Fatalf("gzip invalide: %v", err)
	}
	defer func() { _ = gr.Close() }()
	tr := tar.NewReader(gr)
	entries := map[string]string{}
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("tar invalide: %v", err)
		}
		if hdr.Name == "evidence.tgz" {
			t.Fatalf("evidence.tgz ne doit jamais être inclus dans l'archive")
		}
		if hdr.Typeflag == tar.TypeReg {
			b, _ := io.ReadAll(tr)
			entries[hdr.Name] = string(b)
		}
	}
	if entries["regression.log"] != "ok\n" || entries["playwright/trace.txt"] != "trace" {
		t.Fatalf("entrées tar inattendues: %#v", entries)
	}

	// Vérifier échec final 4xx -> 1 après 4 envois.
	var failCalls atomic.Int32
	srv400 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		failCalls.Add(1)
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv400.Close()
	r.Cfg.MCAURL = srv400.URL
	if code := r.Run([]string{"publish-evidence"}); code != ExitFail || failCalls.Load() != 4 {
		t.Fatalf("4xx final: code=%d calls=%d", code, failCalls.Load())
	}
}

func TestInfraCheck(t *testing.T) {
	var recorded [][]string
	var syntheticContent string

	r, stdout, _, _ := newTestRunner(t, "")
	r.RunCmd = func(_ context.Context, _ string, name string, args ...string) ([]byte, []byte, error) {
		cmdLine := append([]string{name}, args...)
		recorded = append(recorded, cmdLine)
		if len(args) >= 2 && args[0] == "template" && args[1] == "mca-services" {
			tmpPath := args[len(args)-1]
			b, err := os.ReadFile(tmpPath)
			if err != nil {
				return nil, nil, err
			}
			syntheticContent = string(b)
		}
		return []byte("kind: ConfigMap\n"), nil, nil
	}

	if code := r.Run([]string{"infra-check"}); code != ExitOK {
		t.Fatalf("code=%d, attendu 0", code)
	}
	if !strings.Contains(stdout.String(), "infra-check : les deux graphiques se rendent") {
		t.Fatalf("stdout inattendu: %q", stdout.String())
	}
	if len(recorded) != 3 {
		t.Fatalf("3 appels helm attendus, got %d", len(recorded))
	}
	rootCmd := strings.Join(recorded[1], " ")
	if !strings.Contains(rootCmd, "helm template mca-root argocd-apps") ||
		!strings.Contains(rootCmd, "services.repoURL=http://forgejo.mca.local/ci-admin/infra-gitops.git") ||
		!strings.Contains(rootCmd, "services.revision=main") ||
		!strings.Contains(rootCmd, "platformValues.repoURL=http://forgejo.mca.local/ci-admin/platform-values.git") {
		t.Fatalf("commande mca-root inattendue: %s", rootCmd)
	}
	svcCmd := strings.Join(recorded[2], " ")
	if !strings.Contains(svcCmd, "helm template mca-services mca/services -f mca/services/values.yaml -f mca/services/values-published.yaml -f ") {
		t.Fatalf("commande mca-services inattendue: %s", svcCmd)
	}
	if strings.Contains(svcCmd, "witness.yaml") {
		t.Fatalf("witness.yaml ne doit plus être présent: %s", svcCmd)
	}
	for _, key := range []string{"platformName:", "omlxBaseUrl:", "omlxAllowCidr:", "nodeNet:", "gatewayNs:"} {
		if !strings.Contains(syntheticContent, key) {
			t.Fatalf("clé %s absente de platform-values synthétique:\n%s", key, syntheticContent)
		}
	}

	// Sortie helm vide -> échec 1
	r.RunCmd = func(_ context.Context, _ string, _ string, args ...string) ([]byte, []byte, error) {
		if len(args) > 0 && args[0] == "version" {
			return []byte("v3.16.0"), nil, nil
		}
		return []byte("   \n"), nil, nil
	}
	if code := r.Run([]string{"infra-check"}); code != ExitFail {
		t.Fatalf("sortie vide: code=%d, attendu 1", code)
	}
}

func TestAppsGitopsValidate(t *testing.T) {
	setupTree := func(t *testing.T) *Runner {
		t.Helper()
		r, _, _, _ := newTestRunner(t, "")
		for _, d := range []string{"bases/demo", "production/demo", "previews/pr1"} {
			if err := os.MkdirAll(filepath.Join(r.WorkDir, d), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		_ = os.WriteFile(filepath.Join(r.WorkDir, "bases/demo/deploy.yaml"), []byte("image: forgejo.mca.local/ci-admin/demo:v1\n"), 0o644)
		_ = os.WriteFile(filepath.Join(r.WorkDir, "production/demo/kustomization.yaml"), []byte("images:\n  - digest: sha256:1234\n"), 0o644)
		_ = os.WriteFile(filepath.Join(r.WorkDir, "previews/pr1/kustomization.yaml"), []byte("images:\n  - name: demo\n"), 0o644)
		return r
	}

	t.Run("valid_with_digest_warning", func(t *testing.T) {
		r := setupTree(t)
		var out bytes.Buffer
		r.Stdout = &out
		if code := r.Run([]string{"apps-gitops-validate"}); code != ExitOK {
			t.Fatalf("code=%d, attendu 0", code)
		}
		if !strings.Contains(out.String(), "avertissement: previews/pr1/kustomization.yaml sans digest") {
			t.Fatalf("avertissement digest absent: %q", out.String())
		}
	})

	t.Run("rejects_latest", func(t *testing.T) {
		r := setupTree(t)
		_ = os.WriteFile(filepath.Join(r.WorkDir, "bases/demo/deploy.yaml"), []byte("image: foo:latest\n"), 0o644)
		if code := r.Run([]string{"apps-gitops-validate"}); code != ExitFail {
			t.Fatalf("code=%d, attendu 1", code)
		}
	})

	t.Run("rejects_placeholder", func(t *testing.T) {
		r := setupTree(t)
		_ = os.WriteFile(filepath.Join(r.WorkDir, "production/demo/extra.yaml"), []byte("value: {{APP_NAME}}\n"), 0o644)
		if code := r.Run([]string{"apps-gitops-validate"}); code != ExitFail {
			t.Fatalf("code=%d, attendu 1", code)
		}
	})

	t.Run("rejects_missing_dir", func(t *testing.T) {
		r, _, _, _ := newTestRunner(t, "")
		if code := r.Run([]string{"apps-gitops-validate"}); code != ExitFail {
			t.Fatalf("code=%d, attendu 1", code)
		}
	})
}

func TestNoop(t *testing.T) {
	r, stdout, _, _ := newTestRunner(t, "")
	if code := r.Run([]string{"noop"}); code != ExitOK {
		t.Fatalf("code=%d, attendu 0", code)
	}
	want := "push hors branche principale : la validation MCA se fait sur la pull request\n"
	if stdout.String() != want {
		t.Fatalf("stdout=%q, attendu %q", stdout.String(), want)
	}
}

func TestNetpolProbe(t *testing.T) {
	// Vérifier d'abord la liste des 5 cibles par défaut (contrat B2).
	defaults := DefaultProbeTargets()
	if len(defaults) != 5 {
		t.Fatalf("5 cibles attendues, got %d", len(defaults))
	}
	if defaults[0].Name != "apiserver" || !defaults[0].InsecureSkipVerify ||
		defaults[4].Name != "controller-health" || !strings.Contains(defaults[4].URL, "mca-controller.mca-system.svc.cluster.local:8000/healthz") {
		t.Fatalf("cibles par défaut inattendues: %#v", defaults)
	}

	tlsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized) // Même un 401 signifie REACHABLE (comportement curl -sk)
	}))
	defer tlsSrv.Close()

	httpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer httpSrv.Close()

	// Ouvrir puis fermer un port local pour obtenir une cible immédiatement refusée.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closedAddr := ln.Addr().String()
	_ = ln.Close()

	r, stdout, _, _ := newTestRunner(t, "")
	r.ProbeTargets = []ProbeTarget{
		{Name: "apiserver", URL: tlsSrv.URL, InsecureSkipVerify: true},
		{Name: "forgejo", URL: "http://" + closedAddr},
		{Name: "controller-health", URL: httpSrv.URL + "/healthz"},
	}
	r.TokenPath = filepath.Join(r.WorkDir, "no-token-here")

	if code := r.Run([]string{"netpol-probe"}); code != ExitOK {
		t.Fatalf("code=%d, attendu 0", code)
	}
	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	want := []string{
		"REACHABLE apiserver",
		"BLOCKED forgejo",
		"REACHABLE controller-health",
		"NO-TOKEN",
	}
	if strings.Join(lines, "|") != strings.Join(want, "|") {
		t.Fatalf("sortie inattendue:\n%s", stdout.String())
	}

	// Cas TOKEN-MOUNTED
	tokenFile := filepath.Join(r.WorkDir, "sa-token")
	_ = os.WriteFile(tokenFile, []byte("jwt"), 0o600)
	stdout.Reset()
	r.TokenPath = tokenFile
	if code := r.Run([]string{"netpol-probe"}); code != ExitOK {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(stdout.String(), "TOKEN-MOUNTED") {
		t.Fatalf("TOKEN-MOUNTED attendu:\n%s", stdout.String())
	}
}
