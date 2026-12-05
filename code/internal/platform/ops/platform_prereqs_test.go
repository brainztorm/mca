package ops

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestPlatformActionRestartsInterruptedServices(t *testing.T) {
	t.Parallel()
	f := newPlatformFixture(t, false)
	if err := os.WriteFile(f.env["MCA_STATE_FILE"], []byte(`{"duree_demarrage_s":72}`), 0600); err != nil {
		t.Fatal(err)
	}
	f.tools["kubectl"] = func(call Command) error {
		args := strings.Join(call.Args, " ")
		switch {
		case strings.Contains(args, "config get-contexts"):
			return commandOutput("fixture-context")(call)
		case strings.Contains(args, "get configmap mca-installation --ignore-not-found"), strings.HasSuffix(args, "/readyz"):
			return nil
		case strings.Contains(args, "get configmap mca-plateforme-etat -o json"):
			return commandOutput(`{"data":{"replicas":"{}"}}`)(call)
		}
		return commandFailure(1)
	}
	for _, action := range []string{"pause", "production", "ensure-started"} {
		var out bytes.Buffer
		rc := f.platform([]string{"--platform", "mac-kiac", action}, nil, &out, &out)
		if rc != 1 || !strings.Contains(out.String(), "environ 2 min (dernière fois : 1 min 12 s)") || !strings.Contains(out.String(), "n'a pas été lancée") {
			t.Errorf("%s, rc=%d : %s", action, rc, &out)
		}
	}
}

func TestPlatformActionRequiresControllerCredential(t *testing.T) {
	t.Parallel()
	f := newPlatformFixture(t, true)
	f.tools["kubectl"] = func(call Command) error {
		args := strings.Join(call.Args, " ")
		switch {
		case strings.Contains(args, "config get-contexts"):
			return commandOutput("fixture-context")(call)
		case strings.Contains(args, "get configmap mca-installation --ignore-not-found"), strings.HasSuffix(args, "/readyz"):
			return nil
		case strings.HasSuffix(args, "get nodes --no-headers"):
			return commandOutput("node Ready")(call)
		}
		return commandFailure(1)
	}
	for _, action := range []string{"pause", "production"} {
		var out bytes.Buffer
		rc := f.platform([]string{"--platform", "mac-kiac", action}, nil, &out, &out)
		if rc != 1 || !strings.Contains(out.String(), "jeton du contrôleur introuvable") || !strings.Contains(out.String(), "relancez --finalize") {
			t.Errorf("%s, rc=%d : %s", action, rc, &out)
		}
	}
}
