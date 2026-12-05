package ops

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestBackupHelp(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		run  func([]string, io.Reader, io.Writer, io.Writer) int
		want []string
	}{
		{"dump", RunDump, []string{"reste en service", "secrets", "vérifiée"}},
		{"restore", RunRestore, []string{"aperçu", "confirmation", "sauvegarde de sécurité", "export SQL", "automatiquement", "indisponible", "même installation"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			if rc := tc.run([]string{"--help"}, nil, &out, &out); rc != 0 {
				t.Fatalf("help: %d, %s", rc, out.String())
			}
			for _, word := range tc.want {
				if !strings.Contains(out.String(), word) {
					t.Errorf("help missing %q", word)
				}
			}
		})
	}
}

func TestDumpRefusedBeforeCreatingBackupDirectory(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	script := filepath.Join(root, "refuse")
	c := operation{commands: commands{runner: commandRunnerFunc(func(_ context.Context, call Command) error {
		name, args := call.Name, call.Args
		if name != script || !slices.Equal(args, []string{"ensure-started", "sauvegarde de Forgejo"}) {
			t.Fatalf("unexpected command: %s %q", name, args)
		}
		return commandFailure(2)
	})}}
	for _, args := range [][]string{nil, {"first.zip", "--unused"}} {
		if rc := c.dump(root, false, script, args, nil, io.Discard, io.Discard); rc != 2 {
			t.Errorf("args %v: expected refusal from platform, got %d", args, rc)
		}
	}
	if _, err := os.Stat(filepath.Join(root, ".local", "backups")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("backup directory after refusal: %v", err)
	}
}
