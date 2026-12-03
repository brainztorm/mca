package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupStopsWhenBundleReportsSuccessWithoutInstallingTools(t *testing.T) {
	root := setupMacFixture(t)
	if err := os.Remove(filepath.Join(root, "helm")); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	t.Setenv("CONFIRM_SETUP", "1")
	t.Setenv("MCA_SCRIPT1", filepath.Join(root, "next"))
	teardownTool(t, root, "next", ": > \"$HOME/cache-ran\"; exit 1")
	var out bytes.Buffer
	rc := RunSetup([]string{"--platform", "mac-kiac"}, nil, &out, &out)
	if rc != 1 || !strings.Contains(out.String(), "ROUGE") || !strings.Contains(out.String(), "manque après") {
		t.Errorf("dépendance non installée : %s", &out)
	}
	if _, err := os.Stat(filepath.Join(root, "cache-ran")); !os.IsNotExist(err) {
		t.Error("cache démarré malgré la dépendance absente")
	}
}
