package ops

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupPreparesEngineConsoleAndVerifiesGateway(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"install", "wrong", "no-kernel", "no-console"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			f := setupMacFixture(t)
			root := f.root
			f.env["CONFIRM_SETUP"] = "1"
			f.env["MCA_SCRIPT1"] = filepath.Join(root, "later")
			var trace strings.Builder
			f.tools[f.env["MCA_SCRIPT1"]] = func(Command) error {
				trace.WriteString("cache\n")
				return commandFailure(1)
			}
			f.env["MCA_CONSOLE_SCRIPT"] = filepath.Join(root, "console")
			f.tools[f.env["MCA_CONSOLE_SCRIPT"]] = func(call Command) error {
				if args := strings.Join(call.Args, " "); args != "--verify" {
					trace.WriteString("unexpected:" + args + "\n")
					return commandFailure(2)
				}
				if mode == "no-console" {
					return commandFailure(1)
				}
				return nil
			}
			f.tools["container"] = func(call Command) error {
				switch strings.Join(call.Args, " ") {
				case "system status":
					return commandOutput("paths.appRoot " + filepath.Join(root, "engine"))(call)
				case "system property list":
					return commandOutput("[build]\nrosetta = true")(call)
				case "system start --enable-kernel-install":
					trace.WriteString("moteur\n")
					if mode != "no-kernel" {
						writeOfflineTestFile(t, filepath.Join(root, "engine", "kernels", "default.kernel-arm64"), "")
					}
				case "network inspect default":
					ip := "192.168.64.1"
					if mode == "wrong" {
						ip = "192.168.65.1"
					}
					return commandOutput(fmt.Sprintf(`[{"status":{"ipv4Gateway":%q}}]`, ip))(call)
				}
				return nil
			}
			rosetta := false
			f.tools["arch"] = func(Command) error {
				if !rosetta {
					return commandFailure(1)
				}
				return nil
			}
			f.tools["softwareupdate"] = func(call Command) error {
				trace.WriteString(strings.Join(call.Args, " ") + "\n")
				rosetta = true
				return nil
			}
			var out bytes.Buffer
			rc := f.runSetup([]string{"--platform", "mac-kiac"}, nil, &out, &out)
			traceText := trace.String()
			if rc != 1 {
				t.Errorf("étape suivante en échec ou prérequis absent : code %d", rc)
			}
			switch mode {
			case "install":
				if traceText != "moteur\n--install-rosetta --agree-to-license\ncache\n" {
					t.Errorf("séquence réelle %q", traceText)
				}
			case "wrong":
				if len(traceText) != 0 || !strings.Contains(out.String(), "192.168.65.1") || !strings.Contains(out.String(), "OMLX_BASE_URL") {
					t.Errorf("passerelle incompatible : %q %s", traceText, &out)
				}
			case "no-kernel":
				if strings.Contains(traceText, "cache") || !strings.Contains(out.String(), "noyau") {
					t.Errorf("absence du noyau après installation : %q %s", traceText, &out)
				}
			case "no-console":
				if strings.Contains(traceText, "cache") || strings.Contains(traceText, "unexpected:") || !strings.Contains(out.String(), "console") {
					t.Errorf("console indisponible : %q %s", traceText, &out)
				}
			}
		})
	}
}
