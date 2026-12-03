package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAdoptReadsTraceBeforeWriting(t *testing.T) {
	if os.Getenv("MCA_ADOPT_TEST") != "" {
		os.Args = []string{"mca-platform", "day0", "--adopt-platform"}
		main()
		return
	}
	bin := t.TempDir()
	testExe := filepath.Join(bin, "adopt.test")
	// The kit resolves its platform executable next to the running binary.
	if err := os.Link(os.Args[0], testExe); err != nil {
		t.Fatal(err)
	}
	scripts := map[string]string{
		"mca-platform": `[ "$*" = "platform start" ] && [ "$MCA_ADOPT_START" = fixture ] || exit 2
: > started
exit 1`,
		"kubectl": `case "$*" in
*"get configmap"*)
 if [ "$WAIT_API" = yes ] && [ ! -f started ]; then exit 1; fi
 [ "$MCA_ADOPT_TEST" != unreachable ] || exit 1
 /bin/cat trace ;;
*"apply -f -"*) /bin/cat >> namespace ;;
*"create -f -"*) /bin/cat >> applied ;;
esac`,
		"container": "exit 0",
		"kiac": `case "$MCA_ADOPT_TEST" in
inventory) exit 1 ;;
other) echo fixture-other ;;
*) echo fixture ;;
esac`,
	}
	for name, script := range scripts {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+script+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name                     string
		wait, foreign, empty, ok bool
		msg                      string
	}{
		{"match", false, false, false, true, ""}, {"other-owner", false, true, false, false, "déjà installée depuis /autre"},
		{"start-match", true, false, false, true, ""}, {"start-foreign", true, true, false, false, "reste démarrée"},
		{"unreachable", true, false, true, false, "API injoignable après le démarrage (code 1)"},
		{"inventory", true, false, true, false, "inventaire kiac indisponible"}, {"other", true, false, true, false, "aucune plateforme de ce nom"},
		{"unclaimed", false, false, true, true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			dir := root
			if tc.foreign {
				dir = "/autre"
			}
			data := map[string]string{"installation_id": "existing-id", "context": "fixture-context", "platform": "fixture", "source_commit": "fixture-commit", "created_at": "fixture-date", "state": "ready", "extra": "opaque", "directory": dir}
			trace, err := json.Marshal(map[string]map[string]string{"data": data})
			if err != nil {
				t.Fatal(err)
			}
			if tc.empty {
				trace = nil
			}
			if err := os.WriteFile(filepath.Join(root, "trace"), trace, 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(testExe, "-test.run=^TestAdoptReadsTraceBeforeWriting$")
			cmd.Dir = root
			cmd.Env = []string{"MCA_PLATFORM_DIR=" + root, "PATH=" + bin, "HOME=" + root, "CLUSTER_NAME=fixture", "KUBE_CONTEXT=fixture-context", "CONFIRM_ADOPT=fixture", "MCA_ADOPT_TEST=" + tc.name, "MCA_STATE_FILE=" + filepath.Join(root, "state.json")}
			if tc.wait {
				cmd.Env = append(cmd.Env, "WAIT_API=yes")
			}
			out, err := cmd.CombinedOutput()
			if (err == nil) != tc.ok || !strings.Contains(string(out), tc.msg) {
				t.Errorf("résultat %v : %s", err, out)
			}
			receipt, err := os.ReadFile(filepath.Join(root, ".local/state/platform-installation.json"))
			switch {
			case !tc.ok:
				if !os.IsNotExist(err) {
					t.Errorf("reçu inattendu : %s", receipt)
				}
			case tc.empty:
				if !strings.Contains(string(receipt), `"state":"adopted"`) {
					t.Errorf("réservation non publiée : %s", receipt)
				}
			default:
				var saved map[string]string
				if err := json.Unmarshal(receipt, &saved); err != nil || saved["installation_id"] != data["installation_id"] || saved["state"] != "ready" || saved["extra"] != "opaque" {
					t.Errorf("trace non conservée : %s", receipt)
				}
			}
			if _, err := os.Stat(filepath.Join(root, "applied")); (err == nil) != (tc.ok && tc.empty) {
				t.Errorf("publication inattendue : %v", err)
			}
			wantStart := tc.wait && tc.name != "inventory" && tc.name != "other"
			if _, err := os.Stat(filepath.Join(root, "started")); (err == nil) != wantStart {
				t.Errorf("démarrage attendu=%v : %v", wantStart, err)
			}
		})
	}
}
