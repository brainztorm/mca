package projects

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type pruneHTTPTransport func(*http.Request) (*http.Response, error)

func (f pruneHTTPTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRemoveWaitsNamespaceWithoutArgoRefresh(t *testing.T) {
	root := t.TempDir()
	projects := filepath.Join(root, "projects.yaml")
	if err := os.WriteFile(projects, []byte("projects: []\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "git"), []byte(`#!/bin/sh
case " $* " in
  *" clone "*) for dest do :; done; /bin/mkdir -p "$dest" ;;
esac
`), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", root)
	client := &http.Client{Transport: pruneHTTPTransport(func(req *http.Request) (*http.Response, error) {
		code, body := http.StatusNotFound, `{}`
		switch req.URL.Path {
		case "/api/user":
			code, body = http.StatusOK, `{"login":"test"}`
		case "/api/system/status":
			code, body = http.StatusOK, `{"status":"UP"}`
		case "/api/projects/search":
			code, body = http.StatusOK, `{"components":[]}`
		}
		return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	refresh := ""
	namespaceReads := 0
	d := &Deps{
		Config: Config{
			Root: root, ProjectsFile: projects, AdminUser: "test-admin", ControllerUser: "test-controller",
			ForgejoHost: "forgejo.test", GitOpsRemoteURL: "https://git.test/apps-gitops", WoodpeckerHost: "woodpecker.test",
			WoodpeckerToken: "fake-wp-token", SonarHost: "sonar.test",
		},
		HTTPClient:    client,
		Sleep:         func(time.Duration) {},
		EnsureCluster: func(bool, *Config) error { return nil },
		PauseRenovate: func(io.Writer) (func() error, error) { return func() error { return nil }, nil },
		RunKubectl: func(args ...string) (string, error) {
			cmd := strings.Join(args, " ")
			switch {
			case cmd == "get ns sample-prod":
				namespaceReads++
				if namespaceReads == 1 {
					return "namespace/sample-prod", nil
				}
				return "", errors.New("namespace not found")
			case strings.HasPrefix(cmd, "-n argocd annotate application"):
				refresh = cmd
			case strings.Contains(cmd, "/api/state"):
				return `{"tasks":{}}`, nil
			case strings.Contains(cmd, "/api/admin/forget-project"):
				return `{"forgotten":{"tasks":0,"files":0}}`, nil
			}
			return "", nil
		},
	}
	if err := RemoveProjectBody(d, "sample", io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	if refresh != "" {
		t.Fatalf("H202 : aucun rafraîchissement forcé Argo CD attendu, obtenu %q", refresh)
	}
	if namespaceReads < 2 {
		t.Fatalf("H202 : attente de disparition du namespace attendue (>=2 lectures), obtenu %d", namespaceReads)
	}
}
