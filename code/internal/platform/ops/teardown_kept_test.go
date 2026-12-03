package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTeardownReportsKeptSoftwareAndCaches(t *testing.T) {
	for _, mode := range []string{"check", "confirmed", "apple"} {
		t.Run(mode, func(t *testing.T) {
			root := teardownFixture(t)
			t.Setenv("CONFIRM_DESTROY", "test")
			t.Setenv("MODE", mode)
			t.Setenv("OMLX_BASE_PATH", filepath.Join(root, "model-base"))
			for _, d := range []string{"config", ".local/downloads", ".local/offline-images", ".local/venv-console", ".kiac", ".omlx", "oMLX.app", ".oMLX-installation.abc", "model-base", "external/mlx-community/Qwen3.5-9B-MLX-4bit"} {
				if err := os.MkdirAll(filepath.Join(root, d), 0700); err != nil {
					t.Fatal(err)
				}
			}
			for path, body := range map[string]string{
				"config/Brewfile": "brew \"helm\"\ncask \"vendor/tap/kiac\"\n",
				".zprofile":       "eval brew shellenv", "model-base/settings.json": `{"model":{"model_dirs":["~/external"]}}`,
				"model-base/settings.json.avant-mca": "", "key.avant-mca.hier": "", "uninstall-container": "",
			} {
				if err := os.WriteFile(filepath.Join(root, path), []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			teardownTool(t, root, "kubectl", "exit 0")
			teardownTool(t, root, "container", `[ "$1 $2" = "system status" ]`)
			teardownTool(t, root, "day0", `[ "$1" = --destroy ]`)
			teardownTool(t, root, "brew", `case "$*" in "list --versions helm") echo 'helm 4.1';; "list --cask --versions kiac") echo 'kiac 1.0';; "list --versions container") [ "$MODE" = apple ] || echo 'container 1.2';; *) echo unexpected > "$HOME/forbidden";; esac`)
			teardownTool(t, root, "du", "echo '5M folder'")
			t.Setenv("MCA_DAY0_SCRIPT", filepath.Join(root, "day0"))
			args := []string{"--platform", "mac-kiac"}
			if mode != "confirmed" {
				args = append(args, "--check")
			}
			var out bytes.Buffer
			if rc := RunTeardown(args, nil, &out, &out); rc != 0 {
				t.Fatal(rc, &out)
			}
			for _, s := range []string{"Ce qui reste sur le Mac", "helm 4.1", "brew uninstall helm", "kiac 1.0", "brew uninstall --cask vendor/tap/kiac", "23 Go", "container builder stop && container builder delete", "omlx-cli", "external/mlx-community/Qwen3.5-9B-MLX-4bit", "settings.json.avant-mca", ".oMLX-installation.abc", "Application Support/oMLX", "key.avant-mca.hier", "autres clusters kiac", "/brew shellenv/d", "Homebrew/install/HEAD/uninstall.sh", ".local/downloads/ (5M)", ".local/offline-images/ (5M)", ".local/venv-console/ (5M)"} {
				if !strings.Contains(out.String(), s) {
					t.Errorf("élément gardé sans indication : %s", s)
				}
			}
			if mode == "apple" && !strings.Contains(out.String(), "paquet d'Apple") || mode != "apple" && !strings.Contains(out.String(), "brew uninstall container") {
				t.Error("origine de container absente")
			}
			if _, err := os.Stat(filepath.Join(root, "forbidden")); !os.IsNotExist(err) {
				t.Error("appel inattendu à brew")
			}
		})
	}
}
