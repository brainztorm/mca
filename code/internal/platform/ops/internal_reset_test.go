package ops

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type commandFailure int

func (e commandFailure) ExitCode() int { return int(e) }
func (e commandFailure) Error() string { return fmt.Sprintf("exit status %d", e) }

func TestRemoveProjectFromAppsGitopsAuthenticatesWithoutCredentialsInURL(t *testing.T) {
	t.Parallel()
	const (
		token = "token@:/?#%+!"
		pass  = "admin @:/?#%+!"
	)
	for _, tc := range []struct {
		name, token, fail, wantErr string
	}{
		{name: "controller token", token: token},
		{name: "admin fallback"},
		{name: "clone failure", token: token, fail: "clone", wantErr: "git clone apps-gitops : code de sortie 42"},
		{name: "push failure", fail: "push", wantErr: "git push apps-gitops : code de sortie 42"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			client := &resetHTTPClient{
				forgejoHost: "forgejo.example:30080", adminUser: "ci-admin", adminPass: pass, controllerUsr: "controller",
			}
			credentials := "ci-admin:" + pass
			if tc.token != "" {
				credentials = "controller:" + tc.token
			}
			header := "http.extraHeader=Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte(credentials))
			var remoteCalls []string
			client.runner = commandRunnerFunc(func(_ context.Context, call Command) error {
				name, args := call.Name, call.Args
				stdout := call.Stdout
				stderr := call.Stderr
				switch name {
				case "kubectl":
					if !slices.Equal(args, []string{"--context", "fake-context", "-n", "mca-system", "get", "secret", "mca-forgejo-token", "-o", "jsonpath={.data.token}"}) {
						t.Fatalf("unexpected kubectl call: %q", args)
					}
					_, err := io.WriteString(stdout, base64.StdEncoding.EncodeToString([]byte(tc.token)))
					return err
				case "git":
					return fakeRemovalGit(t, header, tc.fail, &remoteCalls, stdout, stderr, args)
				default:
					t.Fatalf("unexpected command: %s %q", name, args)
					return nil
				}
			})

			err := removeProjectFromAppsGitops("fake-context", client, "demo")
			if tc.wantErr == "" && err != nil || tc.wantErr != "" && (err == nil || err.Error() != tc.wantErr) {
				t.Fatalf("error = %v, want %q", err, tc.wantErr)
			}
			wantCalls := []string{"clone", "push"}
			if tc.fail == "clone" {
				wantCalls = []string{"clone"}
			}
			if !slices.Equal(remoteCalls, wantCalls) {
				t.Fatalf("remote calls = %q, want %q", remoteCalls, wantCalls)
			}
		})
	}
}

func fakeRemovalGit(t *testing.T, header, fail string, calls *[]string, stdout, stderr io.Writer, args []string) error {
	t.Helper()
	var repo string
	if len(args) >= 3 && args[0] == "-C" {
		repo = args[1]
		args = args[2:]
	}
	switch args[0] {
	case "config", "add", "commit":
		return nil
	case "diff":
		return commandFailure(1)
	}
	if len(args) != 6 || args[0] != "-c" || args[1] != header || args[3] != "-q" || args[4] != "http://forgejo.example:30080/ci-admin/apps-gitops.git" {
		t.Fatal("git invocation does not match the expected authentication and URL")
	}
	action := args[2]
	*calls = append(*calls, action)
	if action == fail {
		_, _ = fmt.Fprintln(stdout, "Git arguments:", strings.Join(args, " "))
		_, _ = fmt.Fprintln(stderr, "Git arguments:", strings.Join(args, " "))
		return commandFailure(42)
	}
	switch action {
	case "clone":
		return os.MkdirAll(filepath.Join(args[5], "bases", "demo"), 0o700)
	case "push":
		if args[5] != "main" || !pathExists(filepath.Join(repo, "bases")) || pathExists(filepath.Join(repo, "bases", "demo")) {
			t.Fatal("push must target main with the project base removed")
		}
	default:
		t.Fatalf("unexpected remote git action %q", action)
	}
	return nil
}
