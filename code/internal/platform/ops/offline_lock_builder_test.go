package ops

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type commandRunnerFunc func(context.Context, Command) error

func (f commandRunnerFunc) Run(ctx context.Context, command Command) error { return f(ctx, command) }

func TestOfflineRegeneratesOnlyAnExistingEmptyNPMLock(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		present bool
	}{{"absent", false}, {"vide", true}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			demo := filepath.Join(root, "code", "demo-app")
			if err := os.MkdirAll(demo, 0700); err != nil {
				t.Fatal(err)
			}
			lock := filepath.Join(demo, "package-lock.json")
			if tc.present {
				if err := os.WriteFile(lock, nil, 0600); err != nil {
					t.Fatal(err)
				}
			}
			c := commands{runner: commandRunnerFunc(func(_ context.Context, call Command) error {
				wantArgs := []string{"install", "--package-lock-only", "--ignore-scripts", "--no-audit", "--no-fund"}
				if !tc.present || call.Name != "npm" || call.Dir != demo || !slices.Equal(call.Args, wantArgs) {
					t.Fatalf("commande inattendue : %s %q dans %s", call.Name, call.Args, call.Dir)
				}
				return os.WriteFile(lock, []byte("{}"), 0600)
			})}
			err := c.buildResourcesArchive(root, "unused", filepath.Join(root, "assets.tar.gz"), io.Discard, io.Discard)
			raw, readErr := os.ReadFile(lock)
			if tc.present && (string(raw) != "{}" || err == nil || !strings.Contains(err.Error(), "invalide")) {
				t.Errorf("verrou vide non régénéré puis validé : %s, %v", raw, err)
			}
			if !tc.present && (!os.IsNotExist(readErr) || err == nil) {
				t.Error("verrou absent créé")
			}
		})
	}
}

func TestOfflineReportsBuilderAlreadyReleased(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		remove bool
		want   string
	}{{false, "builder déjà arrêté"}, {true, "builder déjà absent"}} {
		t.Run(tc.want, func(t *testing.T) {
			t.Parallel()
			var calls []string
			c := commands{runner: commandRunnerFunc(func(_ context.Context, call Command) error {
				calls = append(calls, call.Name+" "+strings.Join(call.Args, " "))
				return commandFailure(1)
			})}
			var out bytes.Buffer
			c.releaseBuilder(tc.remove, &out)
			if !strings.Contains(out.String(), tc.want) {
				t.Errorf("constat absent : %s", tc.want)
			}
			want := []string{"container builder stop"}
			if tc.remove {
				want = append(want, "container builder delete")
			}
			if !slices.Equal(calls, want) {
				t.Errorf("appels : %q, attendu : %q", calls, want)
			}
		})
	}
}
