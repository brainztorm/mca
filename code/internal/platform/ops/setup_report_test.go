package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestSetupReportNamesHostVersionsAndElapsedSteps(t *testing.T) {
	root := setupMacFixture(t)
	t.Setenv("CONFIRM_SETUP", "1")
	t.Setenv("MCA_SCRIPT1", filepath.Join(root, "step"))
	t.Setenv("MCA_DAY0_SCRIPT", filepath.Join(root, "step"))
	teardownTool(t, root, "step", "exit 0")
	teardownTool(t, root, "scutil", "echo Mac-Fixture")
	teardownTool(t, root, "status", `echo '{"etat":"production"}'`)
	teardownTool(t, root, "brew", `case "$*" in "list --versions helm") echo 'helm 4.2.0';; "list --versions golangci-lint") echo 'golangci-lint 2.15.0';; esac`)
	teardownTool(t, root, "plutil", "echo 0.7.2")
	t.Setenv("MACOS", "26.3")
	for rel, data := range map[string]string{"config/Brewfile": "brew \"helm\" # ref 4.1.0\nbrew \"golangci-lint\" # ref 2.15.0\n", ".local/secrets/woodpecker-token.txt": "fixture"} {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var out bytes.Buffer
	if rc := RunSetup([]string{"--platform", "mac-kiac"}, nil, &out, &out); rc != 0 {
		t.Fatal(rc, &out)
	}
	path := filepath.Join(root, ".local/state/setup-report.txt")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	report := string(raw)
	for _, s := range []string{"Mac-Fixture", "macOS 26.3", "helm 4.2.0 (référence 4.1.0)", "golangci-lint 2.15.0", "oMLX 0.7.2", "Écarts avec le MacBook Pro de référence : helm", "1 Homebrew", "7 adresse", "8 cache d'images", "13 Pause", "total", "VERT"} {
		if !strings.Contains(report, s) {
			t.Errorf("information absente du compte rendu : %s", s)
		}
	}
	for _, s := range []string{"8 cache d'images", "9 Day-0", "10 jeton", "11 phase 2", "12 verdict", "13 Pause"} {
		if !regexp.MustCompile(regexp.QuoteMeta(s) + ` [0-9]+ s`).MatchString(report) {
			t.Errorf("durée absente : %s", s)
		}
	}
	if !strings.Contains(out.String(), report) {
		t.Error("compte rendu affiché différent du fichier")
	}
}
