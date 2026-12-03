package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupInstallsHomebrewBeforeBundle(t *testing.T) {
	for _, mode := range []string{"new", "refused", "preinstalled", "old-local"} {
		t.Run(mode, func(t *testing.T) {
			root := setupMacFixture(t)
			for _, name := range []string{"brew", "helm"} {
				if err := os.Remove(filepath.Join(root, name)); err != nil && !os.IsNotExist(err) {
					t.Fatal(err)
				}
			}
			t.Setenv("CONFIRM_SETUP", "1")
			t.Setenv("MODE", mode)
			t.Setenv("MCA_SCRIPT1", filepath.Join(root, "later"))
			teardownTool(t, root, "later", "exit 1")
			if err := os.MkdirAll(filepath.Join(root, "config"), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "config/Brewfile"), []byte("brew \"helm\" # ref 4.0.0\ncask \"tap/kiac\" # min 0.9.0\n"), 0600); err != nil {
				t.Fatal(err)
			}
			brewBody := `printf 'brew %s\n' "$*" >> "$HOME/trace"
case "$*" in "list --cask --versions kiac") [ "$MODE" = old-local ] || echo 'kiac 0.8.0';; esac`
			if mode == "preinstalled" || mode == "old-local" {
				teardownTool(t, root, "brew", brewBody)
			} else {
				teardownTool(t, root, "future-brew", brewBody)
			}
			teardownTool(t, root, "kiac", `[ "$1" != version ] || echo 'kiac 0.8.0'`)
			teardownTool(t, root, "sudo", `echo "sudo $*" >> "$HOME/trace"; [ "$MODE" != refused ]`)
			teardownTool(t, root, "curl", `case "$*" in *Homebrew/install/HEAD/install.sh*) echo 'install-script' >> "$HOME/trace"; printf '%s\n' '/bin/mv "$HOME/future-brew" "$HOME/brew"';; *https://*) exit 0;; *) exec "$HOME/omlx-probe" "$@";; esac`)
			var out bytes.Buffer
			RunSetup([]string{"--platform", "mac-kiac"}, nil, &out, &out)
			raw, _ := os.ReadFile(filepath.Join(root, "trace"))
			trace := string(raw)
			profile, _ := os.ReadFile(filepath.Join(root, ".zprofile"))
			switch mode {
			case "new", "preinstalled":
				resolved, err := filepath.EvalSymlinks(root)
				if err != nil {
					t.Fatal(err)
				}
				bundle := strings.Index(trace, "brew bundle --file "+filepath.Join(resolved, "config/Brewfile")+" --no-upgrade")
				if bundle < 0 || !strings.Contains(trace, "brew upgrade --cask tap/kiac") || strings.Contains(trace, "brew install container") || strings.Count(string(profile), "brew shellenv zsh") != 1 {
					t.Errorf("dépendances, moteur existant ou profil : %s ; %s", trace, profile)
				}
				if mode == "new" && (!strings.Contains(trace, "sudo -v") || !strings.Contains(trace, "install-script") || strings.Index(trace, "install-script") > bundle) {
					t.Error("installation Homebrew absente ou dans le désordre")
				}
				if mode == "preinstalled" && strings.Contains(trace, "sudo") {
					t.Error("Homebrew installé deux fois")
				}
			case "old-local":
				if !strings.Contains(out.String(), "hors Homebrew") || !strings.Contains(out.String(), "brew install --cask tap/kiac") || strings.Contains(trace, "brew upgrade") {
					t.Errorf("outil ancien non géré : %s", &out)
				}
			case "refused":
				if !strings.Contains(trace, "sudo -v") || strings.Contains(trace, "install-script") || !strings.Contains(out.String(), "mot de passe") {
					t.Errorf("refus mal traité : %s %s", trace, &out)
				}
			}
		})
	}
}

func TestInspectSetupToolsRequiresGoAndGolangciLint(t *testing.T) {
	root := setupMacFixture(t)
	if err := os.MkdirAll(filepath.Join(root, "config"), 0o700); err != nil {
		t.Fatal(err)
	}
	brewfile := "brew \"go\" # ref 1.27.3\nbrew \"golangci-lint\" # ref 2.15.0\n"
	if err := os.WriteFile(filepath.Join(root, "config", "Brewfile"), []byte(brewfile), 0o600); err != nil {
		t.Fatal(err)
	}
	if s := inspectSetupTools(root); s.bundle {
		t.Fatalf("all MCA tools are present without python/shellcheck, expected bundle=false: %+v", s)
	}
	for _, missing := range []string{"go", "golangci-lint"} {
		t.Run("missing_"+missing, func(t *testing.T) {
			r := setupMacFixture(t)
			if err := os.Remove(filepath.Join(r, missing)); err != nil {
				t.Fatal(err)
			}
			if s := inspectSetupTools(r); !s.bundle {
				t.Fatalf("expected bundle=true when %s is missing", missing)
			}
		})
	}
}
