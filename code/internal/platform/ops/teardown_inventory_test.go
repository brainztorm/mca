package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brainztorm/mca/code/internal/platform/drivers"
)

type teardownTestDriver struct {
	drivers.Driver
	mode string
}

func (d teardownTestDriver) Name() string { return drivers.PlatformMacKiac }
func (d teardownTestDriver) ClusterExists() (bool, error) {
	if d.mode == "silent" {
		return false, commandFailure(1)
	}
	return d.mode == "present", nil
}
func (d teardownTestDriver) AllNodes() ([]string, error) {
	if d.mode == "without-kiac" {
		return []string{"kiac-test-control-plane", "kiac-test-worker-12"}, nil
	}
	return nil, nil
}

func newTeardownFixture(t *testing.T, mode string) *operationFixture {
	t.Helper()
	f := newOperationFixture(t)
	f.env["CLUSTER_NAME"] = "test"
	f.env["OMLX_API_KEY_FILE"] = filepath.Join(f.root, "key")
	f.env["MCA_CONTAINER_UNINSTALL"] = filepath.Join(f.root, "uninstall-container")
	f.env["MCA_DAY0_SCRIPT"] = filepath.Join(f.root, "day0")
	f.driver = func(string, *FolderConfig) (drivers.Driver, error) {
		return teardownTestDriver{mode: mode}, nil
	}
	f.tools[f.env["MCA_DAY0_SCRIPT"]] = func(call Command) error {
		if strings.Join(call.Args, " ") != "--destroy" {
			t.Fatalf("commande inattendue : %q", call.Args)
		}
		return nil
	}
	return f
}

func TestTeardownDryRunListsClusterAndContexts(t *testing.T) {
	driverMode := os.Getenv("MCA_TEST_DRIVER_MODE")
	if driverMode == "" {
		t.Parallel()
	}
	for _, tc := range []struct{ mode, want string }{
		{"stopped", "moteur container est arrêté"},
		{"without-kiac", "kiac-test-control-plane, kiac-test-worker-12"},
		{"without-container", "container absent"},
		{"silent", "kiac ne répond pas"},
		{"present", "(kiac) et toutes ses données"},
	} {
		if driverMode == "teardown-inventory" && tc.mode != "without-kiac" {
			continue
		}
		t.Run(tc.mode, func(t *testing.T) {
			t.Parallel()
			if tc.mode == "without-kiac" && driverMode == "" {
				runMacDriverTest(t, "^TestTeardownDryRunListsClusterAndContexts$/^without-kiac$", "teardown-inventory", "container")
				return
			}
			f := newTeardownFixture(t, tc.mode)
			if driverMode == "teardown-inventory" {
				f.driver = nil
			}
			if tc.mode != "without-container" {
				f.tools["container"] = func(call Command) error {
					if strings.Join(call.Args, " ") != "system status" || tc.mode == "stopped" {
						return commandFailure(1)
					}
					return nil
				}
			}
			if tc.mode == "present" || tc.mode == "silent" {
				f.tools["kiac"] = commandOutput("")
			}
			f.tools["kubectl"] = func(call Command) error {
				if strings.Join(call.Args, " ") == "config get-contexts -o name" {
					return commandOutput("test-context\ntest-context-old\nkiac-test")(call)
				}
				return nil
			}
			var out bytes.Buffer
			if rc := f.teardown([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out); rc != 0 {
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
	t.Parallel()
	f := newTeardownFixture(t, "confirmed")
	root := f.root
	f.env["CONFIRM_DESTROY"] = "test"
	f.tools["kubectl"] = commandOutput("")
	deleted := false
	f.tools["container"] = func(call Command) error {
		switch strings.Join(call.Args, " ") {
		case "image delete sample:1":
			deleted = true
		case "system df":
			if deleted {
				return commandOutput("fixture 24GB")(call)
			}
		}
		return nil
	}
	dir := filepath.Join(root, ".local", "offline-images")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "images.txt"), []byte("sample:1\tsample.tar\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if rc := f.teardown([]string{"--platform", "mac-kiac", "--purge-images"}, nil, &out, &out); rc != 0 {
		t.Fatal(rc, &out)
	}
	if !strings.Contains(out.String(), "fixture 24GB") {
		t.Error("après la purge, la place occupée dans le moteur manque")
	}
}
