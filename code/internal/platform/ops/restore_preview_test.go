package ops

import (
	"archive/zip"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRestorePreviewsProductionBeforeConfirmation(t *testing.T) {
	root := t.TempDir()
	t.Setenv("MCA_PLATFORM_DIR", root)
	t.Setenv("MCA_PLATEFORME_ASSUREE", "1")
	t.Setenv("GITOPS_REPO", "team/deploy")
	t.Setenv("CLUSTER_NAME", "mca-fixture")
	bin := t.TempDir()
	kube := `#!/bin/sh
case "$*" in
  *"get configmap"*) exit 0 ;;
  *"get pods"*) echo forgejo-test ;;
  *"ls-tree"*) echo widget ;;
  *"git "*"show "*) echo "sha256:111111111111 count: 2" ;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "kubectl"), []byte(kube), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	source := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = source
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s, %v", args, out, err)
		}
	}
	git("init", "-q")
	app := filepath.Join(source, "production", "widget")
	if err := os.MkdirAll(app, 0700); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(app, "kustomization.yaml")
	for _, tc := range []struct{ name, old, want string }{
		{"changed", "sha256:222222222222 count: 1", "widget : en production aujourd'hui sha256:111111111111, 2 réplica(s) → après restauration sha256:222222222222, 1 réplica(s)"},
		{"unchanged", "sha256:111111111111 count: 2", "production : aucune application ne change de version"},
		{"missing", "", "dépôt de déploiement team/deploy absent de la sauvegarde"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var data bytes.Buffer
			w := zip.NewWriter(&data)
			if _, err := w.Create("forgejo-db.sql"); err != nil {
				t.Fatal(err)
			}
			if tc.old != "" {
				if err := os.WriteFile(manifest, []byte(tc.old), 0600); err != nil {
					t.Fatal(err)
				}
				git("add", "production")
				git("-c", "user.name=fixture", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "commit", "-qm", "fixture")
				repos := t.TempDir()
				git("clone", "-q", "--bare", "--no-hardlinks", source, filepath.Join(repos, "repos", "team", "deploy.git"))
				if err := w.AddFS(os.DirFS(repos)); err != nil {
					t.Fatal(err)
				}
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, "fixture.zip")
			if err := os.WriteFile(path, data.Bytes(), 0600); err != nil {
				t.Fatal(err)
			}
			var out, stderr bytes.Buffer
			if rc := RunRestore([]string{path}, nil, &out, &stderr); rc != 1 || !strings.Contains(stderr.String(), "confirmation requise") {
				t.Fatalf("expected confirmation refusal, got %d: %s", rc, stderr.String())
			}
			for _, want := range []string{tc.want, "quelques minutes"} {
				if !strings.Contains(out.String(), want) {
					t.Errorf("preview missing %q: %s", want, out.String())
				}
			}
			if tc.name == "changed" && !strings.Contains(out.String(), "Renovate rouvrira la PR") {
				t.Error("missing security consequence")
			}
		})
	}
}
