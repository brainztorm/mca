package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlatformActionRestartsInterruptedServices(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PATH", root)
	t.Setenv("HOME", root)
	t.Setenv("MCA_PLATFORM_DIR", root)
	t.Setenv("KUBE_CONTEXT", "fixture-context")
	state := filepath.Join(root, "state.json")
	t.Setenv("MCA_STATE_FILE", state)
	if err := os.WriteFile(state, []byte(`{"duree_demarrage_s":72}`), 0600); err != nil {
		t.Fatal(err)
	}
	statusStub(t, root, "kubectl", `case "$*" in
*"config get-contexts"*) echo fixture-context;;
*"get configmap mca-installation --ignore-not-found"*) exit 0;;

*"/readyz") exit 0;;
*"get configmap mca-plateforme-etat -o json") echo '{"data":{"replicas":"{}"}}';;
*) exit 1;;
esac`)
	for _, action := range []string{"pause", "production", "ensure-started"} {
		var out bytes.Buffer
		rc := RunPlatform([]string{"--platform", "mac-kiac", action}, nil, &out, &out)
		if rc != 1 || !strings.Contains(out.String(), "environ 2 min (dernière fois : 1 min 12 s)") || !strings.Contains(out.String(), "n'a pas été lancée") {
			t.Errorf("%s, rc=%d : %s", action, rc, &out)
		}
	}
}

func TestPlatformActionRequiresControllerCredential(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PATH", root)
	t.Setenv("HOME", root)
	t.Setenv("MCA_PLATFORM_DIR", root)
	t.Setenv("KUBE_CONTEXT", "fixture-context")
	t.Setenv("MCA_STATE_FILE", filepath.Join(root, "state.json"))
	statusStub(t, root, "kubectl", `case "$*" in
*"config get-contexts"*) echo fixture-context;;
*"get configmap mca-installation --ignore-not-found"*) exit 0;;

*"/readyz") exit 0;;
*"get nodes --no-headers") echo "node Ready";;
*) exit 1;;
esac`)
	for _, action := range []string{"pause", "production"} {
		var out bytes.Buffer
		rc := RunPlatform([]string{"--platform", "mac-kiac", action}, nil, &out, &out)
		if rc != 1 || !strings.Contains(out.String(), "jeton du contrôleur introuvable") || !strings.Contains(out.String(), "relancez --finalize") {
			t.Errorf("%s, rc=%d : %s", action, rc, &out)
		}
	}
}
