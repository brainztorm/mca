package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupStopsWhenBundleReportsSuccessWithoutInstallingTools(t *testing.T) {
	t.Parallel()
	f := setupMacFixture(t)
	root := f.root
	delete(f.tools, "helm")
	f.env["CONFIRM_SETUP"] = "1"
	f.env["MCA_SCRIPT1"] = filepath.Join(root, "next")
	f.tools[f.env["MCA_SCRIPT1"]] = func(Command) error {
		t.Error("cache démarré malgré la dépendance absente")
		return commandFailure(1)
	}
	var out bytes.Buffer
	rc := f.runSetup([]string{"--platform", "mac-kiac"}, nil, &out, &out)
	if rc != 1 || !strings.Contains(out.String(), "ROUGE") || !strings.Contains(out.String(), "manque après") {
		t.Errorf("dépendance non installée : %s", &out)
	}
	if _, err := os.Stat(filepath.Join(root, "cache-ran")); !os.IsNotExist(err) {
		t.Error("cache démarré malgré la dépendance absente")
	}
}
