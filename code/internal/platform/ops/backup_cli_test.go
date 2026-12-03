package ops

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBackupHelp(t *testing.T) {
	t.Setenv("MCA_PLATFORM_DIR", t.TempDir())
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
	root := t.TempDir()
	t.Setenv("MCA_PLATFORM_DIR", root)
	t.Setenv("MCA_PLATEFORME_ASSUREE", "")
	stub := filepath.Join(root, "refuse")
	if err := os.WriteFile(stub, []byte("#!/bin/sh\nexit 2\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MCA_PLATEFORME_SCRIPT", stub)
	for _, args := range [][]string{nil, {"first.zip", "--unused"}} {
		if rc := RunDump(args, nil, io.Discard, io.Discard); rc != 2 {
			t.Errorf("args %v: expected refusal from platform, got %d", args, rc)
		}
	}
	if _, err := os.Stat(filepath.Join(root, ".local", "backups")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("backup directory after refusal: %v", err)
	}
}
