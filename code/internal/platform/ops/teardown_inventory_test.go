package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func teardownFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range []string{"HOME", "PATH", "MCA_PLATFORM_DIR", "MCA_BREW_PREFIX", "MCA_APPLICATIONS_DIR"} {
		t.Setenv(name, root)
	}
	for name, file := range map[string]string{"KUBECONFIG": "kubeconfig", "OMLX_API_KEY_FILE": "key", "MCA_MAC_HOSTS_FILE": "hosts", "MCA_CONTAINER_UNINSTALL": "uninstall-container", "MCA_STATE_FILE": "state.json"} {
		t.Setenv(name, filepath.Join(root, file))
	}
	t.Setenv("CLUSTER_NAME", "test")
	t.Setenv("KUBE_CONTEXT", "test-context")
	return root
}

func teardownTool(t *testing.T, root, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, name), []byte("#!/bin/sh\n"+body+"\n"), 0700); err != nil {
		t.Fatal(err)
	}
}

func TestTeardownDryRunListsClusterAndContexts(t *testing.T) {
	for _, tc := range []struct{ mode, want string }{
		{"stopped", "moteur container est arrêté"},
		{"without-kiac", "kiac-test-control-plane, kiac-test-worker-12"},
		{"without-container", "container absent"},
		{"silent", "kiac ne répond pas"},
		{"present", "(kiac) et toutes ses données"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			root := teardownFixture(t)
			t.Setenv("MODE", tc.mode)
			if tc.mode != "without-container" {
				teardownTool(t, root, "container", `case "$*" in
"system status") [ "$MODE" != stopped ];;
"list -a -q") printf '%s\n' kiac-test-control-plane kiac-test-worker-12 kiac-test-backup;;
*) exit 1;;
esac`)
			}
			if tc.mode == "present" || tc.mode == "silent" {
				teardownTool(t, root, "kiac", `[ "$1 $2" = "get clusters" ] && [ "$MODE" = present ] && echo test`)
			}
			teardownTool(t, root, "kubectl", `case "$*" in "config get-contexts -o name") printf '%s\n' test-context test-context-old kiac-test;; esac`)
			var out bytes.Buffer
			if rc := RunTeardown([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out); rc != 0 {
				t.Fatal(rc, &out)
			}
			for _, term := range []string{tc.want, "contextes kubectl : test-context, kiac-test"} {
				if !strings.Contains(out.String(), term) {
					t.Errorf("information absente : %s", term)
				}
			}
			for _, foreign := range []string{"kiac-test-backup", "test-context-old", "Rien à enlever"} {
				if strings.Contains(out.String(), foreign) {
					t.Errorf("inventaire inexact : %s", foreign)
				}
			}
		})
	}
}

func TestTeardownShowsDiskUsageAfterPurgingImages(t *testing.T) {
	root := teardownFixture(t)
	t.Setenv("CONFIRM_DESTROY", "test")
	teardownTool(t, root, "kubectl", "exit 0")
	teardownTool(t, root, "day0", `[ "$1" = --destroy ]`)
	t.Setenv("MCA_DAY0_SCRIPT", filepath.Join(root, "day0"))
	teardownTool(t, root, "container", `case "$*" in "image delete sample:1") echo done > "$HOME/deleted";; "system df") [ -f "$HOME/deleted" ] && echo 'fixture 24GB';; esac`)
	dir := filepath.Join(root, ".local", "offline-images")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "images.txt"), []byte("sample:1\tsample.tar\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if rc := RunTeardown([]string{"--platform", "mac-kiac", "--purge-images"}, nil, &out, &out); rc != 0 {
		t.Fatal(rc, &out)
	}
	if !strings.Contains(out.String(), "fixture 24GB") {
		t.Error("après la purge, la place occupée dans le moteur manque")
	}
}
