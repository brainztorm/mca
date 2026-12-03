package projects

import (
	"bytes"
	"encoding/base64"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGitOpsCommandFailuresKeepCredentialsPrivate(t *testing.T) {
	const token = "fake-project-token:/+?@"
	const user = "mca-a3-controller"
	bin := t.TempDir()
	git := `#!/bin/sh
for arg in "$@"; do
    if [ "$arg" = diff ]; then exit 1; fi
    if [ "$arg" = "$MCA_TEST_GIT_FAILURE" ]; then
        printf '%s\n' "$MCA_TEST_TOKEN_BASE64" "$MCA_TEST_BASIC" "$MCA_TEST_RAW_TOKEN"
        printf 'fatal: Could not resolve host: %s\n' "$MCA_TEST_RAW_TOKEN" >&2
        printf '%s\n' "$*" >&2
        if [ "$arg" = push ]; then
            while IFS= read -r line; do printf '%s\n' "$line" >&2; done < .git/config
        fi
        exit 23
    fi
done
`
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(git), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	escaped := url.QueryEscape(token)
	encoded := base64.StdEncoding.EncodeToString([]byte(token))
	basic := base64.StdEncoding.EncodeToString([]byte(user + ":" + token))
	t.Setenv("MCA_TEST_RAW_TOKEN", token)
	t.Setenv("MCA_TEST_TOKEN_BASE64", encoded)
	t.Setenv("MCA_TEST_BASIC", "Authorization: Basic "+basic)
	d := &Deps{Config: Config{ControllerUser: user, ForgejoToken: token, ForgejoHost: "fixture.invalid"}}

	for _, operation := range []string{"clone", "push"} {
		t.Run(operation, func(t *testing.T) {
			t.Setenv("MCA_TEST_GIT_FAILURE", operation)
			dir := t.TempDir()
			if operation == "push" {
				gitDir := filepath.Join(dir, ".git")
				if err := os.Mkdir(gitDir, 0o700); err != nil {
					t.Fatal(err)
				}
				config := "[remote \"origin\"]\n\turl = http://" + user + ":" + escaped + "@fixture.invalid/apps-gitops.git\n"
				if err := os.WriteFile(filepath.Join(gitDir, "config"), []byte(config), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			logPath := filepath.Join(t.TempDir(), "output")
			log, err := os.Create(logPath)
			if err != nil {
				t.Fatal(err)
			}
			stdout, stderr := os.Stdout, os.Stderr
			os.Stdout, os.Stderr = log, log
			defer func() {
				os.Stdout, os.Stderr = stdout, stderr
				_ = log.Close()
			}()
			var output bytes.Buffer
			if operation == "clone" {
				err = d.gitOpsClone(dir)
			} else {
				err = d.gitOpsPush(dir, "fixture", &output)
			}
			os.Stdout, os.Stderr = stdout, stderr
			if err == nil || !strings.Contains(err.Error(), operation) || !strings.Contains(err.Error(), "23") || !strings.Contains(err.Error(), "résolution DNS impossible") {
				t.Fatalf("l'échec de git doit donner le diagnostic DNS expurgé pour %s", operation)
			}
			processOutput, logErr := os.ReadFile(logPath)
			if logErr != nil {
				t.Fatal(logErr)
			}
			written := output.String() + string(processOutput)
			for cause := err; cause != nil; cause = errors.Unwrap(cause) {
				written += cause.Error()
			}
			for _, marker := range []string{token, escaped, encoded, basic, "Authorization: Basic"} {
				if strings.Contains(written, marker) {
					t.Error("le diagnostic Git expose un identifiant fictif")
				}
			}
		})
	}
}
