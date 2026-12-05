package ops

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupInstallsHomebrewBeforeBundle(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"new", "refused", "preinstalled", "old-local"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			f := setupMacFixture(t)
			root := f.root
			delete(f.tools, "brew")
			delete(f.tools, "helm")
			f.env["CONFIRM_SETUP"] = "1"
			f.env["MCA_SCRIPT1"] = filepath.Join(root, "later")
			f.tools[f.env["MCA_SCRIPT1"]] = func(Command) error { return commandFailure(1) }
			if err := os.MkdirAll(filepath.Join(root, "config"), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "config/Brewfile"), []byte("brew \"helm\" # ref 4.0.0\ncask \"tap/kiac\" # min 0.9.0\n"), 0600); err != nil {
				t.Fatal(err)
			}
			var trace strings.Builder
			brew := func(call Command) error {
				args := strings.Join(call.Args, " ")
				trace.WriteString("brew " + args + "\n")
				if args == "list --cask --versions kiac" && mode != "old-local" {
					return commandOutput("kiac 0.8.0")(call)
				}
				return nil
			}
			if mode == "preinstalled" || mode == "old-local" {
				f.tools["brew"] = brew
			}
			f.tools["kiac"] = func(call Command) error {
				if strings.Join(call.Args, " ") == "version" {
					return commandOutput("kiac 0.8.0")(call)
				}
				return nil
			}
			f.tools["sudo"] = func(call Command) error {
				trace.WriteString("sudo " + strings.Join(call.Args, " ") + "\n")
				if mode == "refused" {
					return commandFailure(1)
				}
				return nil
			}
			f.tools["curl"] = func(call Command) error {
				if strings.Contains(strings.Join(call.Args, " "), "Homebrew/install/HEAD/install.sh") {
					trace.WriteString("install-script\n")
					return commandOutput("fixture-install-script")(call)
				}
				return f.curl(call)
			}
			f.tools["/bin/bash"] = func(call Command) error {
				raw, err := io.ReadAll(call.Stdin)
				if err != nil || strings.TrimSpace(string(raw)) != "fixture-install-script" {
					t.Fatalf("installeur transmis au shell : %q, %v", raw, err)
				}
				f.tools["brew"] = brew
				return nil
			}
			var out bytes.Buffer
			f.runSetup([]string{"--platform", "mac-kiac"}, nil, &out, &out)
			traceText := trace.String()
			profile, _ := os.ReadFile(filepath.Join(root, ".zprofile"))
			switch mode {
			case "new", "preinstalled":
				resolved, err := filepath.EvalSymlinks(root)
				if err != nil {
					t.Fatal(err)
				}
				bundle := strings.Index(traceText, "brew bundle --file "+filepath.Join(resolved, "config/Brewfile")+" --no-upgrade")
				if bundle < 0 || !strings.Contains(traceText, "brew upgrade --cask tap/kiac") || strings.Contains(traceText, "brew install container") || strings.Count(string(profile), "brew shellenv zsh") != 1 {
					t.Errorf("dépendances, moteur existant ou profil : %s ; %s", traceText, profile)
				}
				if mode == "new" && (!strings.Contains(traceText, "sudo -v") || !strings.Contains(traceText, "install-script") || strings.Index(traceText, "install-script") > bundle) {
					t.Error("installation Homebrew absente ou dans le désordre")
				}
				if mode == "preinstalled" && strings.Contains(traceText, "sudo") {
					t.Error("Homebrew installé deux fois")
				}
			case "old-local":
				if !strings.Contains(out.String(), "hors Homebrew") || !strings.Contains(out.String(), "brew install --cask tap/kiac") || strings.Contains(traceText, "brew upgrade") {
					t.Errorf("outil ancien non géré : %s", &out)
				}
			case "refused":
				if !strings.Contains(traceText, "sudo -v") || strings.Contains(traceText, "install-script") || !strings.Contains(out.String(), "mot de passe") {
					t.Errorf("refus mal traité : %s %s", traceText, &out)
				}
			}
		})
	}
}

func TestInspectSetupToolsRequiresGoAndGolangciLint(t *testing.T) {
	t.Parallel()
	f := setupMacFixture(t)
	root := f.root
	if err := os.MkdirAll(filepath.Join(root, "config"), 0o700); err != nil {
		t.Fatal(err)
	}
	brewfile := "brew \"go\" # ref 1.27.3\nbrew \"golangci-lint\" # ref 2.15.0\n"
	if err := os.WriteFile(filepath.Join(root, "config", "Brewfile"), []byte(brewfile), 0o600); err != nil {
		t.Fatal(err)
	}
	if s := f.inspectSetupTools(root); s.bundle {
		t.Fatalf("all MCA tools are present without python/shellcheck, expected bundle=false: %+v", s)
	}
	for _, missing := range []string{"go", "golangci-lint"} {
		t.Run("missing_"+missing, func(t *testing.T) {
			t.Parallel()
			f := setupMacFixture(t)
			r := f.root
			delete(f.tools, missing)
			if s := f.inspectSetupTools(r); !s.bundle {
				t.Fatalf("expected bundle=true when %s is missing", missing)
			}
		})
	}
}
