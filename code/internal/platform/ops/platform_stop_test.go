package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlatformStopExplainsConsequences(t *testing.T) {
	t.Parallel()
	f := newPlatformFixture(t, true)
	for _, tc := range []struct {
		action    string
		fragments []string
	}{
		{"stop", []string{"pipeline", "Un test en cours est d'abord quitté", "Rien n'est effacé d'autre", "L'IA locale n'est pas touchée"}},
		{"stop-and-reset", []string{"projets de démonstration retirés", "preuves et comptes de test effacés", "environ 2 min", "production de demo-app sont gardées"}},
		{"force-stop", []string{"Forgejo, CI, SonarQube", "coupure de courant", "en Pause au prochain Démarrer"}},
	} {
		var out bytes.Buffer
		rc := f.platform([]string{"--platform", "mac-kiac", tc.action}, nil, &out, &out)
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
	root := os.Getenv("MCA_TEST_DRIVER_ROOT")
	if root == "" {
		t.Parallel()
		runMacDriverTest(t, "^TestForcedStopReportsNodeFailureAndDeferredDisk$", "forced-stop", "kiac", "container")
		return
	}
	f := newPlatformFixture(t, true)
	f.driver = nil
	f.env["CONFIRM_PLATEFORME"] = "1"
	var out, stderr bytes.Buffer
	if rc := f.platform([]string{"--platform", "mac-kiac", "force-stop"}, nil, &out, &stderr); rc != 0 {
		t.Fatal(rc, stderr.String())
	}
	if !pathExists(filepath.Join(root, "attempt")) {
		t.Fatal("arrêt forcé non tenté")
	}
	if !strings.Contains(stderr.String(), "arrêt de kiac-fixture-worker-0 en échec") {
		t.Errorf("avertissement absent : %s", &stderr)
	}
	if !strings.Contains(out.String(), "place non rendue : elle le sera au prochain Arrêter") {
		t.Errorf("bilan incomplet : %s", &out)
	}
}
