package ops

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type operationFixture struct {
	operation
	tools map[string]func(Command) error
	root  string
}

func newOperationFixture(t *testing.T) *operationFixture {
	t.Helper()
	root := t.TempDir()
	f := &operationFixture{
		root:  root,
		tools: make(map[string]func(Command) error),
		operation: operation{env: map[string]string{
			"HOME": root, "MCA_PLATFORM_DIR": root, "MCA_BREW_PREFIX": root, "MCA_APPLICATIONS_DIR": root,
			"CLUSTER_NAME": "mca-cluster", "KUBE_CONTEXT": "test-context", "KUBECONFIG": filepath.Join(root, "kubeconfig"),
			"MCA_STATE_FILE": filepath.Join(root, "state.json"), "MCA_MAC_HOSTS_FILE": filepath.Join(root, "hosts"),
			"OMLX_API_KEY_FILE": filepath.Join(root, ".local", "omlx.key"), "MCA_SETUP_DISQUE": root,
			"OMLX_BASE_PATH": filepath.Join(root, "model-base"), "MCA_DOWNLOADS_LIST": filepath.Join(root, "downloads.txt"),
			"MCA_PLATEFORME_SCRIPT": filepath.Join(root, "status"),
		}},
	}
	f.lookup = func(name string) (string, error) {
		if _, ok := f.tools[name]; ok {
			return name, nil
		}
		return "", commandFailure(127)
	}
	f.runner = commandRunnerFunc(func(_ context.Context, call Command) error {
		run := f.tools[call.Name]
		if run == nil {
			return commandFailure(127)
		}
		return run(call)
	})
	return f
}

func commandOutput(value string) func(Command) error {
	return func(call Command) error {
		if value == "" {
			return nil
		}
		_, err := fmt.Fprintln(call.Stdout, value)
		return err
	}
}

func (f *operationFixture) curl(call Command) error {
	args := strings.Join(call.Args, " ")
	if strings.Contains(args, "https://") {
		if strings.Contains(args, "quay.io") && f.env["NETWORK"] == "missing" {
			return commandFailure(1)
		}
		return nil
	}
	if strings.Contains(args, "-K -") {
		raw, err := io.ReadAll(call.Stdin)
		if err != nil {
			return err
		}
		if strings.Contains(string(raw), "Bearer fixture") {
			if strings.Contains(args, "%{http_code}") {
				return commandOutput("200")(call)
			}
			return commandOutput(`{"data":[{"id":"Qwen3.5-9B-MLX-4bit"}]}`)(call)
		}
		return commandOutput("403")(call)
	}
	return commandOutput("401")(call)
}

func setupMacFixture(t *testing.T) *operationFixture {
	t.Helper()
	f := newOperationFixture(t)
	root := f.root
	if err := os.MkdirAll(filepath.Join(root, ".local"), 0700); err != nil {
		t.Fatal(err)
	}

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
	for name, out := range map[string]string{
		"brew": "", "helm": "", "go": "go version go1.27.3 darwin/arm64",
		"golangci-lint": "golangci-lint has version 2.15.0", "crane": "",
		"mca-console": "", "kiac": "", "kubectl": "",
		f.env["MCA_PLATEFORME_SCRIPT"]: `{"etat":"aucun-cluster"}`,
	} {
		f.tools[name] = commandOutput(out)
	}
	for name, setting := range map[string][2]string{
		"uname": {"MACHINE", "arm64"}, "id": {"GROUPS_FIXTURE", "staff admin"}, "sw_vers": {"MACOS", "26.0"},
	} {
		f.tools[name] = func(call Command) error {
			return commandOutput(firstNonemptyFixture(f.env[setting[0]], setting[1]))(call)
		}
	}
	f.tools["df"] = func(call Command) error {
		return commandOutput("disk size used avail\ndisk 5 1 " + firstNonemptyFixture(f.env["DISK_KB"], "200000000"))(call)
	}
	f.tools["xcode-select"] = func(Command) error {
		if f.env["DEVTOOLS"] == "missing" {
			return commandFailure(1)
		}
		return nil
	}
	f.tools["container"] = func(call Command) error {
		switch strings.Join(call.Args, " ") {
		case "system status":
			return commandOutput("paths.appRoot " + root)(call)
		case "system property list":
			return commandOutput("[build]\nrosetta = false")(call)
		}
		return nil
	}
	f.tools["curl"] = f.curl
	return f
}

func firstNonemptyFixture(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}

func TestSetupReportsMacBlockersBeforeInstallation(t *testing.T) {
	t.Parallel()
	f := setupMacFixture(t)
	f.env["MACHINE"] = "x86_64"
	f.env["DISK_KB"] = "10000000"
	f.env["GROUPS_FIXTURE"] = "staff"
	f.env["DEVTOOLS"] = "missing"
	f.env["NETWORK"] = "missing"
	f.env["MACOS"] = "27.5"
	var out bytes.Buffer
	if rc := f.runSetup([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out); rc != 1 {
		t.Errorf("verdict du Mac incompatible : %d", rc)
	}
	for _, msg := range []string{"puce Intel", "10 Go libres, 100 exigés", "pas administrateur", "pas d'accès à : quay.io", "xcode-select --install", "macOS 27.5", "vérifié sous macOS 26"} {
		if !strings.Contains(out.String(), msg) {
			t.Errorf("constat absent : %s", msg)
		}
	}
	f.tools[f.env["MCA_PLATEFORME_SCRIPT"]] = commandOutput(`{"etat":"pause"}`)
	out.Reset()
	_ = f.runSetup([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out)
	if strings.Contains(out.String(), "100 exigés") {
		t.Error("espace disque bloque une reprise")
	}
}

func TestSetupRejectsUnreadableFinalState(t *testing.T) {
	t.Parallel()
	f := setupMacFixture(t)
	root := f.root
	f.env["CONFIRM_SETUP"] = "1"
	f.env["MCA_SCRIPT1"] = filepath.Join(root, "step")
	f.env["MCA_DAY0_SCRIPT"] = filepath.Join(root, "step")
	verified := false
	f.tools[f.env["MCA_DAY0_SCRIPT"]] = func(call Command) error {
		verified = verified || len(call.Args) > 0 && call.Args[0] == "--verify"
		return nil
	}
	f.tools[f.env["MCA_PLATEFORME_SCRIPT"]] = func(call Command) error {
		if verified {
			return commandFailure(1)
		}
		return commandOutput(`{"etat":"production"}`)(call)
	}
	path := filepath.Join(root, ".local", "secrets", "woodpecker-token.txt")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	rc := f.runSetup([]string{"--platform", "mac-kiac"}, nil, &out, &out)
	if rc != 1 || !strings.Contains(out.String(), "ROUGE") || !strings.Contains(out.String(), "inconnu") {
		t.Errorf("état final illisible : code %d, bilan %s", rc, &out)
	}
}
