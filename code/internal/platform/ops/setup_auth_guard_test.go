package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupRejectsUnauthenticatedServerWithExistingKeyAndMarker(t *testing.T) {
	for _, check := range []bool{false, true} {
		root := setupMacFixture(t)
		t.Setenv("CONFIRM_SETUP", "1")
		t.Setenv("MCA_SCRIPT1", filepath.Join(root, "later"))
		teardownTool(t, root, "later", ": > \"$HOME/cache-ran\";exit 1")
		teardownTool(t, root, "curl", `case "$*" in *https://*) exit 0;; *"%{http_code}"*) echo 200;; *) echo '{"data":[{"id":"Qwen3.5-9B-MLX-4bit"}]}';; esac`)
		var out bytes.Buffer
		args := []string{"--platform", "mac-kiac"}
		if check {
			args = append(args, "--check")
		}
		if rc := RunSetup(args, nil, &out, &out); rc != 1 || !strings.Contains(out.String(), "NO-GO") || !strings.Contains(out.String(), "accepte toute clé") {
			t.Errorf("serveur sans authentification : %s", &out)
		}
		if _, err := os.Stat(filepath.Join(root, "cache-ran")); !os.IsNotExist(err) {
			t.Error("suite de setup exécutée malgré l’absence d’authentification")
		}
	}
}
