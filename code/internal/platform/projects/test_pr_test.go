package projects

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const fixtureProjectsYAML = `version: 1
defaults:
  forge_owner: ci-admin
  registry: forgejo.mca.local
projects:
  - name: demo-app
    repo: ci-admin/demo-app
    default_branch: main
    enabled: true
    paths:
      agent_modifiable: ["package.json", "app.js"]
  - name: paused-app
    repo: ci-admin/paused-app
    default_branch: main
    enabled: false
    paths:
      agent_modifiable: ["app.js"]
`

const fixtureAppJS = `'use strict';
function createApp() {
  app.get('/health', (req, res) => res.json({ status: 'ok' }));
  return app;
}
module.exports = { createApp };
`

func writeFixtureProjectsFile(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "projects.yaml")
	if err := os.WriteFile(path, []byte(fixtureProjectsYAML), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTestPRRejectsUnknownAndDisabledProjects(t *testing.T) {
	projectsFile := writeFixtureProjectsFile(t)
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	const secret = "TopSecretPass-9988"
	deps := &Deps{
		Config: Config{
			ProjectsFile:   projectsFile,
			ForgejoBaseURL: srv.URL,
		},
		CredentialsLoader: func(string) (ForgeCredentials, error) {
			return ForgeCredentials{AdminUser: "ci-admin", AdminPass: secret, ForgejoBaseURL: srv.URL}, nil
		},
	}

	for _, tc := range []struct {
		name string
		want string
	}{
		{"unknown-app", "non déclaré"},
		{"paused-app", "désactivé"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, errBuf bytes.Buffer
			rc := runProjectWith([]string{"test-pr", tc.name, "--yes"}, strings.NewReader(""), &out, &errBuf, deps)
			if rc == 0 {
				t.Fatalf("expected failure for %s", tc.name)
			}
			if called {
				t.Fatalf("HTTP server must not be called for invalid project %s", tc.name)
			}
			if strings.Contains(out.String(), secret) || strings.Contains(errBuf.String(), secret) {
				t.Fatalf("secret leaked in output")
			}
			if !strings.Contains(errBuf.String(), tc.want) && !strings.Contains(errBuf.String(), "n'est pas déclaré") {
				t.Fatalf("expected %q in stderr, got %q", tc.want, errBuf.String())
			}
		})
	}
}

func TestTestPRRequiresYesWithoutTTY(t *testing.T) {
	projectsFile := writeFixtureProjectsFile(t)
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	const secret = "TopSecretPass-7766"
	deps := &Deps{
		Config: Config{
			ProjectsFile:   projectsFile,
			ForgejoBaseURL: srv.URL,
		},
		CredentialsLoader: func(string) (ForgeCredentials, error) {
			return ForgeCredentials{AdminUser: "ci-admin", AdminPass: secret, ForgejoBaseURL: srv.URL}, nil
		},
	}

	var out, errBuf bytes.Buffer
	rc := runProjectWith([]string{"test-pr", "demo-app"}, strings.NewReader("o\n"), &out, &errBuf, deps)
	if rc == 0 {
		t.Fatalf("expected refusal without --yes on non-TTY")
	}
	if called {
		t.Fatalf("HTTP server must not be called without --yes")
	}
	if !strings.Contains(errBuf.String(), "--yes") {
		t.Fatalf("expected --yes guidance in stderr, got %q", errBuf.String())
	}
	if strings.Contains(out.String(), secret) || strings.Contains(errBuf.String(), secret) {
		t.Fatalf("secret leaked in output")
	}
}

func TestTestPRSuccessAndNoSecretLeak(t *testing.T) {
	projectsFile := writeFixtureProjectsFile(t)
	const secret = "UltraSecretForgejoPass!42"
	fixedTime := time.Date(2026, 12, 2, 18, 30, 45, 0, time.UTC)
	wantBranch := "test-repair-20261202-183045"

	var steps []string
	var committedContent string
	var prTitleSeen string
	var prHeadSeen string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "ci-admin" || pass != secret {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/repos/ci-admin/demo-app/branches":
			steps = append(steps, "branch")
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode branch payload: %v", err)
			}
			if body["new_branch_name"] != wantBranch || body["old_branch_name"] != "main" {
				t.Errorf("unexpected branch payload: %+v", body)
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"name":"` + wantBranch + `"}`))

		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/repos/ci-admin/demo-app/contents/app.js":
			steps = append(steps, "get-content")
			if r.URL.Query().Get("ref") != wantBranch {
				t.Errorf("unexpected ref query: %q", r.URL.Query().Get("ref"))
			}
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"sha":     "abc123sha",
				"content": base64.StdEncoding.EncodeToString([]byte(fixtureAppJS)),
			})

		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/repos/ci-admin/demo-app/contents/app.js":
			steps = append(steps, "put-content")
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode put payload: %v", err)
			}
			if body["branch"] != wantBranch || body["sha"] != "abc123sha" {
				t.Errorf("unexpected put payload: %+v", body)
			}
			decoded, err := base64.StdEncoding.DecodeString(body["content"])
			if err != nil {
				t.Errorf("decode base64 content: %v", err)
			}
			committedContent = string(decoded)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"commit":{"sha":"def456"}}`))

		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/repos/ci-admin/demo-app/pulls":
			steps = append(steps, "open-pr")
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode pull payload: %v", err)
			}
			prTitleSeen = body["title"]
			prHeadSeen = body["head"]
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"number":   42,
				"html_url": "http://forgejo.mca.local/ci-admin/demo-app/pulls/42",
			})

		default:
			t.Errorf("unexpected HTTP request: %s %s", r.Method, r.URL.String())
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	deps := &Deps{
		Config: Config{
			ProjectsFile:   projectsFile,
			ForgejoBaseURL: srv.URL,
		},
		CredentialsLoader: func(string) (ForgeCredentials, error) {
			return ForgeCredentials{
				AdminUser:      "ci-admin",
				AdminPass:      secret,
				ForgejoBaseURL: srv.URL,
			}, nil
		},
		Now: func() time.Time { return fixedTime },
	}

	// 1. Mode texte
	var out, errBuf bytes.Buffer
	rc := runProjectWith([]string{"test-pr", "demo-app", "--yes"}, strings.NewReader(""), &out, &errBuf, deps)
	if rc != 0 {
		t.Fatalf("expected rc=0, got %d (stderr=%q)", rc, errBuf.String())
	}
	if strings.TrimSpace(out.String()) != "#42 http://forgejo.mca.local/ci-admin/demo-app/pulls/42" {
		t.Fatalf("unexpected text output: %q", out.String())
	}
	if strings.Join(steps, ",") != "branch,get-content,put-content,open-pr" {
		t.Fatalf("unexpected API sequence: %v", steps)
	}
	if !strings.Contains(committedContent, "broken-for-mca-test") {
		t.Fatalf("expected deterministic regression in app.js, got:\n%s", committedContent)
	}
	if prTitleSeen != testPRTitle || prHeadSeen != wantBranch {
		t.Fatalf("unexpected PR title=%q head=%q", prTitleSeen, prHeadSeen)
	}
	if strings.Contains(out.String(), secret) || strings.Contains(errBuf.String(), secret) {
		t.Fatalf("secret leaked in stdout/stderr")
	}

	// 2. Mode JSON
	steps = nil
	out.Reset()
	errBuf.Reset()
	rc = runProjectWith([]string{"test-pr", "demo-app", "--yes", "--json"}, strings.NewReader(""), &out, &errBuf, deps)
	if rc != 0 {
		t.Fatalf("expected rc=0 in JSON mode, got %d (stderr=%q)", rc, errBuf.String())
	}
	var got TestPRResult
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON output %q: %v", out.String(), err)
	}
	if got.Project != "demo-app" || got.Repo != "ci-admin/demo-app" || got.Branch != wantBranch ||
		got.PR != 42 || got.URL != "http://forgejo.mca.local/ci-admin/demo-app/pulls/42" {
		t.Fatalf("unexpected JSON result: %+v", got)
	}
	if strings.Contains(out.String(), secret) || strings.Contains(errBuf.String(), secret) {
		t.Fatalf("secret leaked in JSON stdout/stderr")
	}
}

func TestTestPRNeverLeaksSecretOnHTTPError(t *testing.T) {
	projectsFile := writeFixtureProjectsFile(t)
	const secret = "NeverPrintThisSecret-5511"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("invalid credentials: " + secret))
	}))
	defer srv.Close()

	deps := &Deps{
		Config: Config{
			ProjectsFile:   projectsFile,
			ForgejoBaseURL: srv.URL,
		},
		CredentialsLoader: func(string) (ForgeCredentials, error) {
			return ForgeCredentials{
				AdminUser:      "ci-admin",
				AdminPass:      secret,
				ForgejoBaseURL: srv.URL,
			}, nil
		},
	}

	var out, errBuf bytes.Buffer
	rc := runProjectWith([]string{"test-pr", "demo-app", "--yes"}, strings.NewReader(""), &out, &errBuf, deps)
	if rc == 0 {
		t.Fatalf("expected failure on HTTP 401")
	}
	if strings.Contains(out.String(), secret) || strings.Contains(errBuf.String(), secret) {
		t.Fatalf("secret leaked on HTTP error: stdout=%q stderr=%q", out.String(), errBuf.String())
	}
}
