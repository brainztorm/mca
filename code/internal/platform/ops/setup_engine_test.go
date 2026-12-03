package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupPreparesEngineConsoleAndVerifiesGateway(t *testing.T) {
	for _, mode := range []string{"install", "wrong", "no-kernel", "no-console"} {
		t.Run(mode, func(t *testing.T) {
			root := setupMacFixture(t)
			t.Setenv("MODE", mode)
			t.Setenv("CONFIRM_SETUP", "1")
			t.Setenv("MCA_SCRIPT1", filepath.Join(root, "later"))
			teardownTool(t, root, "later", `echo cache >> "$HOME/trace";exit 1`)
			t.Setenv("MCA_CONSOLE_SCRIPT", filepath.Join(root, "console"))
			teardownTool(t, root, "console", `case "$1" in --verify) [ "$MODE" != no-console ];; *) echo "unexpected:$1" >> "$HOME/trace"; exit 2;; esac`)
			teardownTool(t, root, "container", `case "$*" in
 "system status") echo "paths.appRoot $HOME/engine";;
 "system property list") printf '[build]\nrosetta = true\n';;
 "system start --enable-kernel-install") echo moteur >> "$HOME/trace"; /bin/mkdir -p "$HOME/engine/kernels"; [ "$MODE" = no-kernel ] || : > "$HOME/engine/kernels/default.kernel-arm64";;
 "network inspect default") if [ "$MODE" = wrong ]; then echo '[{"status":{"ipv4Gateway":"192.168.65.1"}}]';else echo '[{"status":{"ipv4Gateway":"192.168.64.1"}}]';fi;;
 esac`)
			teardownTool(t, root, "arch", `[ -f "$HOME/rosetta" ]`)
			teardownTool(t, root, "softwareupdate", `echo "$*" >> "$HOME/trace"; : > "$HOME/rosetta"`)
			var out bytes.Buffer
			rc := RunSetup([]string{"--platform", "mac-kiac"}, nil, &out, &out)
			trace, _ := os.ReadFile(filepath.Join(root, "trace"))
			if rc != 1 {
				t.Errorf("étape suivante en échec ou prérequis absent : code %d", rc)
			}
			switch mode {
			case "install":
				if string(trace) != "moteur\n--install-rosetta --agree-to-license\ncache\n" {
					t.Errorf("séquence réelle %q", trace)
				}
			case "wrong":
				if len(trace) != 0 || !strings.Contains(out.String(), "192.168.65.1") || !strings.Contains(out.String(), "OMLX_BASE_URL") {
					t.Errorf("passerelle incompatible : %q %s", trace, &out)
				}
			case "no-kernel":
				if strings.Contains(string(trace), "cache") || !strings.Contains(out.String(), "noyau") {
					t.Errorf("absence du noyau après installation : %q %s", trace, &out)
				}
			case "no-console":
				if strings.Contains(string(trace), "cache") || strings.Contains(string(trace), "unexpected:") || !strings.Contains(out.String(), "console") {
					t.Errorf("console indisponible : %q %s", trace, &out)
				}
			}
		})
	}
}
