package ops

import (
	"archive/zip"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func restoreRecoveryOperation(t *testing.T, root, source, fault string) operation {
	t.Helper()
	f := newOperationFixture(t)
	f.env["MCA_PLATFORM_DIR"] = root
	f.env["MCA_PLATEFORME_ASSUREE"] = "1"
	f.env["CLUSTER_NAME"] = "fixture"
	f.env["KUBE_CONTEXT"] = "fixture-context"
	f.env["FORGEJO_NAMESPACE"] = "forge"
	f.env["RESTORE_HELPER_IMAGE"] = "local/helper:fixture"
	f.env["MCA_PLATFORM"] = "macos-kiac"
	f.env["PLATEFORME_PAS_SECONDES"] = "0"
	f.tools["container"] = commandOutput("docker.io/local/helper:fixture")
	f.tools["kubectl"] = func(call Command) error {
		args := strings.Join(call.Args, " ")
		switch {
		case strings.Contains(args, "--field-selector=status.phase=Running"):
			return commandOutput("forgejo-pod")(call)
		case strings.Contains(args, " cp ") && strings.Contains(args, "forgejo-pod:/tmp/forgejo-dump.zip"):
			raw, err := os.ReadFile(source)
			if err != nil {
				return err
			}
			return os.WriteFile(call.Args[len(call.Args)-1], raw, 0600)
		case strings.Contains(args, "get deploy forgejo"):
			return commandOutput("volume")(call)
		case strings.Contains(args, "get nodes"):
			return commandOutput(`{"items":[{"metadata":{"name":"n"},"status":{"conditions":[{"type":"Ready","status":"True"}]}}]}`)(call)
		case strings.Contains(args, "scale deploy/forgejo --replicas=0") && fault == "signal":
			if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
				t.Fatal(err)
			}
			return commandFailure(1)
		case strings.Contains(args, "preparer ") && fault == "exchange":
			return commandFailure(1)
		case strings.Contains(args, "rollout status") && (fault == "rollback" || fault == "exchange"):
			return commandFailure(1)
		case strings.Contains(args, "wget "):
			return commandOutput(`{"status":"pass"}`)(call)
		case strings.Contains(args, "regenerate hooks"):
			return commandFailure(1)
		case strings.Contains(args, "find "):
			return commandOutput("/data/git/gitea-repositories/team/demo.git")(call)
		}
		return nil
	}
	return f.operation
}

func TestRestoreRecoveryMessages(t *testing.T) {
	if path := os.Getenv("MCA_TEST_RESTORE_RECOVERY_INPUT"); path != "" {
		o := restoreRecoveryOperation(t, filepath.Dir(path), path, "signal")
		os.Exit(o.restore([]string{path, "--oui"}, nil, os.Stdout, os.Stderr))
	}
	t.Parallel()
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
	for _, tc := range []struct{ fault, stage, advice string }{
		{"signal", "arret", ""},
		{"exchange", "echange", ""},
		{"rollback", "redemarrage", "kubectl --context fixture-context -n forge get pods"},
		{"hooks", "", "kubectl --context fixture-context -n forge exec deploy/forgejo -- forgejo admin regenerate hooks -c /data/gitea/conf/app.ini"},
	} {
		t.Run(tc.fault, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			path := filepath.Join(root, "source.zip")
			if err := os.WriteFile(path, data.Bytes(), 0600); err != nil {
				t.Fatal(err)
			}
			var out string
			var success bool
			if tc.fault == "signal" {
				// Garder le vrai SIGINT dans un sous-processus, loin des autres tests.
				cmd := exec.Command(os.Args[0], "-test.run=^TestRestoreRecoveryMessages$")
				cmd.Env = append(os.Environ(), "MCA_TEST_RESTORE_RECOVERY_INPUT="+path)
				result, err := cmd.CombinedOutput()
				out, success = string(result), err == nil
			} else {
				o := restoreRecoveryOperation(t, root, path, tc.fault)
				var result bytes.Buffer
				success = o.restore([]string{path, "--oui"}, nil, &result, &result) == 0
				out = result.String()
			}
			if success != (tc.stage == "") {
				t.Fatalf("résultat inattendu : %s", out)
			}
			wants := []string{tc.advice}
			if tc.stage != "" {
				wants = append(wants, "Restauration interrompue (étape : "+tc.stage+")", filepath.Join(root, ".local/backups/forgejo-dump-avant-restauration-"), "kubectl --context fixture-context -n forge delete pod forgejo-restauration", "kubectl --context fixture-context -n forge scale deploy/forgejo --replicas=1")
			}
			for _, want := range wants {
				if !strings.Contains(out, want) {
					t.Errorf("information manquante %q\n%s", want, out)
				}
			}
		})
	}
}
