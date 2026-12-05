package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupRejectsUnauthenticatedServerWithExistingKeyAndMarker(t *testing.T) {
	t.Parallel()
	for _, check := range []bool{false, true} {
		f := setupMacFixture(t)
		root := f.root
		f.env["CONFIRM_SETUP"] = "1"
		f.env["MCA_SCRIPT1"] = filepath.Join(root, "later")
		f.tools[f.env["MCA_SCRIPT1"]] = func(Command) error {
			t.Error("cache démarré malgré l’absence d’authentification")
			return commandFailure(1)
		}
		f.tools["curl"] = func(call Command) error {
			args := strings.Join(call.Args, " ")
			if strings.Contains(args, "https://") {
				return nil
			}
			if strings.Contains(args, "%{http_code}") {
				return commandOutput("200")(call)
			}
			return commandOutput(`{"data":[{"id":"Qwen3.5-9B-MLX-4bit"}]}`)(call)
		}
		var out bytes.Buffer
		args := []string{"--platform", "mac-kiac"}
		if check {
			args = append(args, "--check")
		}
		if rc := f.runSetup(args, nil, &out, &out); rc != 1 || !strings.Contains(out.String(), "NO-GO") || !strings.Contains(out.String(), "accepte toute clé") {
			t.Errorf("serveur sans authentification : %s", &out)
		}
		if _, err := os.Stat(filepath.Join(root, "cache-ran")); !os.IsNotExist(err) {
			t.Error("suite de setup exécutée malgré l’absence d’authentification")
		}
	}
}
