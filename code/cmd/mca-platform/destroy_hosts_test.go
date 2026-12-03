package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDestroyReportsRemainingHosts(t *testing.T) {
	if os.Getenv("MCA_HOSTS_SCENARIO") != "" {
		os.Args = []string{"mca-platform", "day0", "--destroy"}
		main()
		return
	}
	for _, scenario := range []string{"private", "approved", "refused", "empty-result"} {
		t.Run(scenario, func(t *testing.T) {
			root := t.TempDir()
			bin := t.TempDir()
			local := filepath.Join(root, ".local")
			if err := os.Mkdir(local, 0700); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, "Mac's hosts")
			if scenario == "private" {
				path = filepath.Join(local, "hosts")
			}
			const keep = "127.0.0.1 localhost\n# 10.0.0.1 forgejo.mca.local\n"
			original := keep + "10.0.0.1 forgejo.mca.local\n"
			if scenario == "empty-result" {
				original = "10.0.0.1 forgejo.mca.local\n"
			}
			if err := os.WriteFile(path, []byte(original), 0600); err != nil {
				t.Fatal(err)
			}
			fake := `#!/bin/sh
[ "$MCA_HOSTS_SCENARIO" != refused ] || exit 1
if [ "$1" = -n ]; then exit 0; fi
[ "$1" = -p ] || exit 1
shift 2
exec "$@"
`
			for tool, body := range map[string]string{"sudo": fake, "kubectl": "#!/bin/sh\nexit 0\n"} {
				if err := os.WriteFile(filepath.Join(bin, tool), []byte(body), 0700); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestDestroyReportsRemainingHosts$")
			cmd.Env = []string{"PATH=" + bin, "HOME=" + root, "MCA_PLATFORM_DIR=" + root, "CLUSTER_NAME=fixture", "CONFIRM_DESTROY=fixture", "MCA_STATE_FILE=" + filepath.Join(root, "state"), "MCA_MAC_HOSTS_FILE=" + path, "MCA_HOSTS_SCENARIO=" + scenario}
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%v : %s", err, out)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			backup, backupErr := os.ReadFile(path + ".avant-mca")
			if scenario == "approved" {
				if backupErr != nil || string(backup) != original {
					t.Errorf("sauvegarde absente ou altérée : %v", backupErr)
				}
			} else if !os.IsNotExist(backupErr) {
				t.Errorf("sauvegarde inattendue : %v", backupErr)
			}
			expected, verdict := keep, "Système remis à l'état originel sans laisser de trace"
			if scenario == "refused" || scenario == "empty-result" {
				expected, verdict = original, "Cluster supprimé, mais des lignes MCA restent"
			}
			if string(got) != expected || !strings.Contains(string(out), verdict) {
				t.Fatalf("hosts=%q, sortie=%s", got, out)
			}
		})
	}
}
