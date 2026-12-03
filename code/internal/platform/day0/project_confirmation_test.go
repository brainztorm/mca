package day0

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/creack/pty"
)

func TestDay0DestructiveModeConfirmation(t *testing.T) {
	root := t.TempDir()
	config := filepath.Join(root, "projects.yaml")
	if err := os.WriteFile(config, []byte("projects:\n  - name: app-test\n    repo: ci-admin/app-test\n    language: node\n    port: 3000\n    namespace: app-test-prod\n"), 0600); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"PROJECTS_CONFIG_FILE": config, "MCA_PLATFORM_DIR": root, "CLUSTER_NAME": "mca-example", "HOME": root}
	for _, tc := range []struct {
		name  string
		args  []string
		wants []string
	}{
		{"H81-H82", []string{"--remove-project", "app-test"}, []string{"tapez le nom du projet", "app-test", "PR", "issues", "Woodpecker", "bases/app-test", "production/app-test", "app-test-prN", "tâches, dettes, scans", "copie du fichier", "différente"}},
		{"H83", []string{"--remove-project", "absent"}, []string{"déclarés : app-test", "Rien n'a été fait"}},
		{"H87", []string{"--reinstall-infra-repo"}, []string{"efface l'historique", "tapez le nom du cluster", "mca-example", "Rien n'a été fait"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			master, terminal, err := pty.Open()
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = master.Close(); _ = terminal.Close() }()
			if _, err := master.WriteString("mauvais\n"); err != nil {
				t.Fatal(err)
			}
			r := &fakeOpsRunner{}
			var out bytes.Buffer
			rc := RunDay0Context(context.Background(), tc.args, env, r, terminal, &out, &out)
			if rc != 1 || len(r.calls) > 0 {
				t.Errorf("refus avant tout appel attendu : rc=%d appels=%v", rc, r.calls)
			}
			for _, want := range tc.wants {
				if !strings.Contains(out.String(), want) {
					t.Errorf("manque %q dans %s", want, &out)
				}
			}
		})
	}
}
