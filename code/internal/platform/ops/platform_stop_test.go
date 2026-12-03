package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlatformStopExplainsConsequences(t *testing.T) {
	root := t.TempDir()
	t.Setenv("MCA_STATE_FILE", filepath.Join(root, "state.json"))
	t.Setenv("MCA_PLATFORM_DIR", root)
	t.Setenv("CONFIRM_PLATEFORME", "")
	t.Setenv("PATH", root)
	for _, tc := range []struct {
		action    string
		fragments []string
	}{
		{"stop", []string{"pipeline", "Un test en cours est d'abord quitté", "Rien n'est effacé d'autre", "L'IA locale n'est pas touchée"}},
		{"stop-and-reset", []string{"projets de démonstration retirés", "preuves et comptes de test effacés", "environ 2 min", "production de demo-app sont gardées"}},
		{"force-stop", []string{"Forgejo, CI, SonarQube", "coupure de courant", "en Pause au prochain Démarrer"}},
	} {
		var out bytes.Buffer
		rc := RunPlatform([]string{"--platform", "mac-kiac", tc.action}, nil, &out, &out)
		if rc != 1 {
			t.Fatalf("%s : %d", tc.action, rc)
		}
		for _, f := range tc.fragments {
			if !strings.Contains(out.String(), f) {
				t.Errorf("%s : %q manquant", tc.action, f)
			}
		}
	}
}

func TestForcedStopReportsNodeFailureAndDeferredDisk(t *testing.T) {
	root := t.TempDir()
	t.Setenv("MCA_PLATFORM_DIR", root)
	t.Setenv("MCA_STATE_FILE", filepath.Join(root, "state.json"))
	t.Setenv("HOME", root)
	t.Setenv("PATH", root)
	t.Setenv("CONFIRM_PLATEFORME", "1")
	t.Setenv("CLUSTER_NAME", "fixture")
	t.Setenv("STOP_ATTEMPT", filepath.Join(root, "attempt"))
	statusStub(t, root, "kubectl", "exit 0")
	statusStub(t, root, "kiac", `echo stop > "$STOP_ATTEMPT"; exit 1`)
	statusStub(t, root, "container", `[ -f "$STOP_ATTEMPT" ] || echo kiac-fixture-worker-0`)
	var out, stderr bytes.Buffer
	if rc := RunPlatform([]string{"--platform", "mac-kiac", "force-stop"}, nil, &out, &stderr); rc != 0 {
		t.Fatal(rc, stderr.String())
	}
	if _, err := os.Stat(os.Getenv("STOP_ATTEMPT")); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stderr.String(), "arrêt de kiac-fixture-worker-0 en échec") {
		t.Errorf("avertissement absent : %s", &stderr)
	}
	if !strings.Contains(out.String(), "place non rendue : elle le sera au prochain Arrêter") {
		t.Errorf("bilan incomplet : %s", &out)
	}
}
