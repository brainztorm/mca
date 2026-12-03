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

func TestRestoreRecoveryMessages(t *testing.T) {
	if path := os.Getenv("MCA_TEST_RESTORE_RECOVERY_INPUT"); path != "" {
		os.Exit(RunRestore([]string{path, "--oui"}, nil, os.Stdout, os.Stderr))
	}
	root := t.TempDir()
	t.Setenv("MCA_PLATFORM_DIR", root)
	t.Setenv("MCA_PLATEFORME_ASSUREE", "1")
	t.Setenv("CLUSTER_NAME", "fixture")
	t.Setenv("KUBE_CONTEXT", "fixture-context")
	t.Setenv("FORGEJO_NAMESPACE", "forge")
	t.Setenv("RESTORE_HELPER_IMAGE", "local/helper:fixture")
	t.Setenv("MCA_PLATFORM", "macos-kiac")
	t.Setenv("PLATEFORME_PAS_SECONDES", "0")
	if err := os.MkdirAll(filepath.Join(root, ".local", "backups"), 0700); err != nil {
		t.Fatal(err)
	}
	var data bytes.Buffer
	z := zip.NewWriter(&data)
	for _, name := range []string{"forgejo-db.sql", "repos/team/demo.git/HEAD"} {
		if _, err := z.Create(name); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "source.zip")
	if err := os.WriteFile(path, data.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MCA_TEST_RESTORE_RECOVERY_INPUT", path)
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	kube := `#!/bin/sh
case "$*" in
*"get configmap"*) ;;
*"--field-selector=status.phase=Running"*) echo forgejo-pod ;;
*"get pods "*) ;;
*" cp "*"forgejo-pod:/tmp/forgejo-dump.zip"*) for last do :; done; /bin/cp "$MCA_TEST_RESTORE_RECOVERY_INPUT" "$last" ;;
*"get deploy forgejo"*) echo volume ;;
*"get nodes"*) echo '{"items":[{"metadata":{"name":"n"},"status":{"conditions":[{"type":"Ready","status":"True"}]}}]}' ;;
*"scale deploy/forgejo --replicas=0"*) if [ "$FAULT" = signal ]; then kill -INT "$PPID"; exit 1; fi ;;
*" apply -f -"*) /bin/cat >/dev/null ;;
*"preparer "*) if [ "$FAULT" = exchange ]; then exit 1; fi ;;
*"rollout status"*) if [ "$FAULT" = rollback ] || [ "$FAULT" = exchange ]; then exit 1; fi ;;
*"wget "*) echo '{"status":"pass"}' ;;
*"regenerate hooks"*) exit 1 ;;
*"find "*) echo /data/git/gitea-repositories/team/demo.git ;;
esac
exit 0
`
	for tool, script := range map[string]string{"kubectl": kube, "container": "#!/bin/sh\necho docker.io/local/helper:fixture\n"} {
		if err := os.WriteFile(filepath.Join(bin, tool), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct{ fault, stage, advice string }{
		{"signal", "arret", ""},
		{"exchange", "echange", ""},
		{"rollback", "redemarrage", "kubectl --context fixture-context -n forge get pods"},
		{"hooks", "", "kubectl --context fixture-context -n forge exec deploy/forgejo -- forgejo admin regenerate hooks -c /data/gitea/conf/app.ini"},
	} {
		t.Run(tc.fault, func(t *testing.T) {
			t.Setenv("FAULT", tc.fault)
			cmd := exec.Command(os.Args[0], "-test.run=^TestRestoreRecoveryMessages$")
			out, err := cmd.CombinedOutput()
			if (err == nil) != (tc.stage == "") {
				t.Fatalf("résultat inattendu : %v\n%s", err, out)
			}
			wants := []string{tc.advice}
			if tc.stage != "" {
				wants = append(wants, "Restauration interrompue (étape : "+tc.stage+")", filepath.Join(root, ".local/backups/forgejo-dump-avant-restauration-"), "kubectl --context fixture-context -n forge delete pod forgejo-restauration", "kubectl --context fixture-context -n forge scale deploy/forgejo --replicas=1")
			}
			for _, want := range wants {
				if !strings.Contains(string(out), want) {
					t.Errorf("information manquante %q\n%s", want, out)
				}
			}
		})
	}
}
