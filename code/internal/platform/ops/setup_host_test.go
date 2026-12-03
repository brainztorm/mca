package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupMacFixture(t *testing.T) string {
	root := teardownFixture(t)
	t.Setenv("CLUSTER_NAME", "mca-cluster")
	t.Setenv("OMLX_API_KEY_FILE", filepath.Join(root, ".local", "omlx.key"))
	if err := os.MkdirAll(filepath.Join(root, ".local"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MCA_SETUP_DISQUE", root)
	t.Setenv("OMLX_BASE_PATH", filepath.Join(root, "model-base"))
	t.Setenv("MCA_DOWNLOADS_LIST", filepath.Join(root, "downloads.txt"))
	if err := os.WriteFile(filepath.Join(root, "downloads.txt"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "kernels"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "kernels/default.kernel-arm64"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	for rel, data := range map[string]string{
		"model-base/settings.json": `{"auth":{"api_key":"fixture"},"server":{"host":"127.0.0.1,192.168.64.1","port":8000}}`,
		".local/omlx.key":          "fixture", ".local/state/omlx-preflight-ok": "ok",
	} {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	teardownTool(t, root, "omlx-probe", `case "$*" in *"-K -"*) read -r h; case "$h" in *"Bearer fixture"*) case "$*" in *"%{http_code}"*) echo 200;; *) echo '{"data":[{"id":"Qwen3.5-9B-MLX-4bit"}]}';; esac;; *) echo 403;; esac;; *) echo 401;; esac`)
	for name, body := range map[string]string{
		"uname": `echo "${MACHINE:-arm64}"`, "df": `printf 'disk size used avail\ndisk 5 1 %s\n' "${DISK_KB:-200000000}"`, "id": `echo "${GROUPS_FIXTURE:-staff admin}"`, "sw_vers": `echo "${MACOS:-26.0}"`,
		"xcode-select": `[ "$DEVTOOLS" != missing ]`, "curl": `case "$*" in *https://*) case "$*" in *quay.io*) [ "$NETWORK" != missing ];; esac;; *) exec "$HOME/omlx-probe" "$@";; esac`,
		"brew": `exit 0`, "helm": "exit 0", "go": "echo 'go version go1.27.3 darwin/arm64'", "golangci-lint": "echo 'golangci-lint has version 2.15.0'", "crane": "exit 0",
		"mca-console": "exit 0", "container": `case "$*" in "system status") echo "paths.appRoot $HOME";; "system property list") printf "[build]\nrosetta = false\n";; esac`, "kiac": "exit 0", "kubectl": "exit 0", "status": `echo '{"etat":"aucun-cluster"}'`,
	} {
		teardownTool(t, root, name, body)
	}
	t.Setenv("MCA_PLATEFORME_SCRIPT", filepath.Join(root, "status"))
	return root
}

func TestSetupReportsMacBlockersBeforeInstallation(t *testing.T) {
	root := setupMacFixture(t)
	t.Setenv("MACHINE", "x86_64")
	t.Setenv("DISK_KB", "10000000")
	t.Setenv("GROUPS_FIXTURE", "staff")
	t.Setenv("DEVTOOLS", "missing")
	t.Setenv("NETWORK", "missing")
	t.Setenv("MACOS", "27.5")
	var out bytes.Buffer
	if rc := RunSetup([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out); rc != 1 {
		t.Errorf("verdict du Mac incompatible : %d", rc)
	}
	for _, msg := range []string{"puce Intel", "10 Go libres, 100 exigés", "pas administrateur", "pas d'accès à : quay.io", "xcode-select --install", "macOS 27.5", "vérifié sous macOS 26"} {
		if !strings.Contains(out.String(), msg) {
			t.Errorf("constat absent : %s", msg)
		}
	}
	teardownTool(t, root, "status", `echo '{"etat":"pause"}'`)
	out.Reset()
	_ = RunSetup([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out)
	if strings.Contains(out.String(), "100 exigés") {
		t.Error("espace disque bloque une reprise")
	}
}

func TestSetupRejectsUnreadableFinalState(t *testing.T) {
	root := setupMacFixture(t)
	t.Setenv("CONFIRM_SETUP", "1")
	t.Setenv("MCA_SCRIPT1", filepath.Join(root, "step"))
	t.Setenv("MCA_DAY0_SCRIPT", filepath.Join(root, "step"))
	teardownTool(t, root, "step", `[ "$1" != --verify ] || : > "$HOME/verified"`)
	teardownTool(t, root, "status", `[ ! -f "$HOME/verified" ] || exit 1
echo '{"etat":"production"}'`)
	path := filepath.Join(root, ".local", "secrets", "woodpecker-token.txt")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	rc := RunSetup([]string{"--platform", "mac-kiac"}, nil, &out, &out)
	if rc != 1 || !strings.Contains(out.String(), "ROUGE") || !strings.Contains(out.String(), "inconnu") {
		t.Errorf("état final illisible : code %d, bilan %s", rc, &out)
	}
}
