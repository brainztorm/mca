package ops

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveProjectFromAppsGitopsAuthenticatesWithoutCredentialsInURL(t *testing.T) {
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
			binDir := t.TempDir()
			callsFile := filepath.Join(binDir, "git-calls")
			for _, stub := range []struct{ name, script string }{
				{"kubectl", `printf '%s' "$MCA_TEST_TOKEN"`},
				{"git", `
set -eu
repo=
if [ "$1" = -C ]; then
    repo=$2
    shift 2
fi
case "$1" in config|add|commit) exit 0 ;; esac
test "$1" = -c && test "$2" = "$MCA_TEST_GIT_HEADER" || exit 98
test "$4" = -q && test "$5" = 'http://forgejo.example:30080/ci-admin/apps-gitops.git' || exit 98
printf '%s\n' "$3" >> "$MCA_TEST_GIT_CALLS"
if [ "$3" = "$MCA_TEST_GIT_FAIL" ]; then
    printf 'Git arguments: %s\n' "$*"
    printf 'Git arguments: %s\n' "$*" >&2
    exit 42
fi
case "$3" in
    clone) /bin/mkdir -p "$6/bases/demo" ;;
    push) test -d "$repo/bases" && test ! -e "$repo/bases/demo" && test "$6" = main ;;
    *) exit 98 ;;
esac`},
			} {
				if err := os.WriteFile(filepath.Join(binDir, stub.name), []byte("#!/bin/sh\n"+stub.script+"\n"), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("PATH", binDir)
			t.Setenv("MCA_TEST_TOKEN", base64.StdEncoding.EncodeToString([]byte(tc.token)))
			t.Setenv("MCA_TEST_GIT_FAIL", tc.fail)
			t.Setenv("MCA_TEST_GIT_CALLS", callsFile)
			client := &resetHTTPClient{
				forgejoHost: "forgejo.example:30080", adminUser: "ci-admin", adminPass: pass, controllerUsr: "controller",
			}
			credentials := "ci-admin:" + pass
			if tc.token != "" {
				credentials = "controller:" + tc.token
			}
			t.Setenv("MCA_TEST_GIT_HEADER", "http.extraHeader=Authorization: Basic "+base64.StdEncoding.EncodeToString([]byte(credentials)))

			err := removeProjectFromAppsGitops("fake-context", client, "demo")
			if tc.wantErr == "" && err != nil || tc.wantErr != "" && (err == nil || err.Error() != tc.wantErr) {
				t.Fatalf("error = %v, want %q", err, tc.wantErr)
			}
			calls, err := os.ReadFile(callsFile)
			if err != nil {
				t.Fatal(err)
			}
			wantCalls := "clone\npush\n"
			if tc.fail == "clone" {
				wantCalls = "clone\n"
			}
			if string(calls) != wantCalls {
				t.Fatalf("remote calls = %q, want %q", calls, wantCalls)
			}
		})
	}
}
