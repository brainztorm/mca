package day0

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type credentialFailureRunner struct {
	*fakeInstallRunner
	command string
	marker  string
	reply   func(string) (string, string, error)
	called  bool
}

func (r *credentialFailureRunner) Run(ctx context.Context, name string, args ...string) (string, string, error) {
	if name == r.command && slices.Contains(args, r.marker) {
		r.called = true
		return r.reply(strings.Join(args, " "))
	}
	return r.fakeInstallRunner.Run(ctx, name, args...)
}

func TestDay0CommandFailuresKeepCredentialsPrivate(t *testing.T) {
	const user = "mca-a3-user"
	tests := []struct {
		name    string
		command string
		secret  string
	}{
		{name: "git", command: "git", secret: "fake-day0-pass:/+?@"},
		{name: "ctr", command: "container", secret: "fake-registry-token:/+?@"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			basic := base64.StdEncoding.EncodeToString([]byte(user + ":" + test.secret))
			encoded := base64.StdEncoding.EncodeToString([]byte(test.secret))
			escaped := url.QueryEscape(test.secret)
			failure := fmt.Errorf("runner: %w", errors.New(test.secret))
			runner := &credentialFailureRunner{
				fakeInstallRunner: newFakeInstallRunner(),
				command:           test.command,
				marker:            "push",
				reply: func(argv string) (string, string, error) {
					return encoded, fmt.Sprintf("%s\n%s\nAuthorization: Basic %s", argv, escaped, basic), failure
				},
			}
			cfg := &Config{AdminUser: user, ForgejoHost: "forgejo.mca.local"}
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
			if test.name == "git" {
				cfg.AdminPass = test.secret
				err = pushForgejoRepo(context.Background(), cfg, runner, user, "fixture", t.TempDir(), "initial", false)
			} else {
				runner.onKubectl = func(args []string, _ string) (string, string, error) {
					if slices.Contains(args, "mca-registry-token") {
						return encoded, "", nil
					}
					return "", "", nil
				}
				err = pushRegistryProbe(context.Background(), cfg, runner, []string{"mca-test-node"}, "forgejo.mca.local/fixture/mca-pulltest:fixture", log)
			}
			os.Stdout, os.Stderr = stdout, stderr
			if !runner.called || err == nil || !strings.Contains(err.Error(), "push") {
				t.Fatal("l'échec du push doit identifier l'opération")
			}
			written, logErr := os.ReadFile(logPath)
			if logErr != nil {
				t.Fatal(logErr)
			}
			diagnostic := string(written)
			for current := err; current != nil; current = errors.Unwrap(current) {
				diagnostic += current.Error()
			}
			for _, marker := range []string{test.secret, escaped, encoded, basic, "Authorization: Basic"} {
				if strings.Contains(diagnostic, marker) {
					t.Error("la sortie, l'erreur ou sa cause expose une donnée d'authentification fictive")
				}
			}
		})
	}
}

