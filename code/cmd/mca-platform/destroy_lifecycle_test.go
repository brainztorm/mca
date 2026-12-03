package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDestroyVerifiesEngineAndInventory(t *testing.T) {
	if os.Getenv("MCA_DESTROY_SCENARIO") != "" {
		os.Args = []string{"mca-platform", "day0", "--destroy", "--platform", "mac-kiac"}
		main()
		return
	}
	for _, scenario := range []string{"started", "stopped", "still-present", "unknown-after-delete", "already-absent", "container-only"} {
		t.Run(scenario, func(t *testing.T) {
			root := t.TempDir()
			bin := t.TempDir()
			scripts := map[string]string{
				"kubectl":   "exit 0",
				"container": `case "$*" in
"system status") [ -f engine ];;
"system start") [ "$MCA_DESTROY_SCENARIO" = stopped ] || : > engine ;;
"list -a -q") [ -f removed ] || echo kiac-test-control-plane; echo kiac-test-other-control-plane ;;
"rm -f kiac-test-control-plane") : > removed ;;
*) exit 1 ;;
esac`,
				"kiac": `case "$*" in
"get clusters")
  [ -f engine ] || exit 1
  [ "$MCA_DESTROY_SCENARIO" != already-absent ] || exit 0
  if [ -f removed ]; then
    case "$MCA_DESTROY_SCENARIO" in unknown-after-delete) exit 1 ;; still-present) ;; *) exit 0 ;; esac
  fi
  echo test ;;
"delete cluster --name test") : > removed ;;
*) exit 1 ;;
esac`,
			}
			if scenario == "container-only" {
				delete(scripts, "kiac")
			}
			for name, script := range scripts {
				if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\necho \"${0##*/} $*\" >> calls\n"+script+"\n"), 0700); err != nil {
					t.Fatal(err)
				}
			}
			scratch := filepath.Join(root, ".local/test-tmp")
			state := filepath.Join(root, "state.json")
			for _, dir := range []string{scratch} {
				if err := os.MkdirAll(dir, 0700); err != nil {
					t.Fatal(err)
				}
			}
			for _, path := range []string{state} {
				if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestDestroyVerifiesEngineAndInventory$")
			cmd.Dir = root
			cmd.Env = []string{"PATH=" + bin, "HOME=" + root, "MCA_PLATFORM_DIR=" + root, "CLUSTER_NAME=test", "KUBE_CONTEXT=test-context", "CONFIRM_DESTROY=test", "MCA_STATE_FILE=" + state, "MCA_MAC_HOSTS_FILE=" + filepath.Join(root, "hosts"), "MCA_IN_DIAGNOSE=1", "MCA_DESTROY_SCENARIO=" + scenario}
			out, err := cmd.CombinedOutput()
			raw, readErr := os.ReadFile(filepath.Join(root, "calls"))
			if readErr != nil {
				t.Fatal(readErr)
			}
			calls := string(raw)
			success := scenario == "started" || scenario == "container-only" || scenario == "already-absent"
			if (err == nil) != success {
				t.Errorf("résultat inattendu : %v\n%s", err, out)
			}
			for _, path := range []string{scratch, state} {
				if _, err := os.Stat(path); os.IsNotExist(err) != success {
					t.Errorf("fichier %s : %v", path, err)
				}
			}
			if !strings.Contains(string(out), "Moteur container arrêté : démarrage") || !strings.Contains(calls, "container system start") {
				t.Errorf("démarrage manquant : %s\n%s", calls, out)
			}
			if scenario == "stopped" && (!strings.Contains(string(out), "kiac doctor") || strings.Contains(calls, "kiac get clusters")) {
				t.Errorf("moteur arrêté : %s\n%s", calls, out)
			}
			if scenario == "started" && (!strings.Contains(string(out), "Cluster 'test' supprimé") || strings.Count(calls, "kiac get clusters") != 2) {
				t.Errorf("suppression sans preuve : %s\n%s", calls, out)
			}
			if scenario == "already-absent" && !strings.Contains(string(out), "non trouvé (déjà supprimé)") {
				t.Errorf("inventaire vide : %s", out)
			}
			if scenario == "container-only" && (!strings.Contains(calls, "container rm -f kiac-test-control-plane\n") || strings.Count(calls, "container list -a -q") != 2) {
				t.Errorf("inventaire des VM : %s", calls)
			}
		})
	}
}
