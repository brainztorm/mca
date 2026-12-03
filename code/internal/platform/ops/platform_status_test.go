package ops

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func statusStub(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0700); err != nil {
		t.Fatal(err)
	}
}

func TestStatusDuringInstallation(t *testing.T) {
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	statusStub(t, bin, "kubectl", `case "$*" in
*"get cronjob renovate") [ "$CRON" = yes ];;
*"get configmap mca-validated-projects"*) echo "$PROJECTS";;
*) exit 1;;
esac`)
	for _, tc := range []struct{ cron, projects, state, reason string }{
		{"no", `["demo"]`, "pause", "installation"},
		{"yes", "[]", "pause", "installation"},
		{"yes", `["demo"]`, "production", "production"},
	} {
		t.Setenv("CRON", tc.cron)
		t.Setenv("PROJECTS", tc.projects)
		state, reason := deducePlatformState("fixture")
		if state != tc.state || reason != tc.reason {
			t.Errorf("cron=%s projets=%s : %s %s", tc.cron, tc.projects, state, reason)
		}
	}
}

func TestStatusWorkIncludesPendingRenovateAndDisk(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PATH", root)
	t.Setenv("CONTAINER_DATA_DIR", root)
	for _, node := range []string{"a", "b"} {
		dir := filepath.Join(root, "containers", node)
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "rootfs.ext4"), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	statusStub(t, root, "stat", "echo 6291456")
	statusStub(t, root, "kubectl", `case "$*" in
*"mca-system get jobs -o json") echo '{"items":[{"metadata":{"name":"renovate-pending"}},{"metadata":{"name":"renovate-finished"},"status":{"completionTime":"yesterday"}},{"metadata":{"name":"renovate-failed"},"status":{"conditions":[{"type":"Failed","status":"True"}]}},{"metadata":{"name":"unrelated"},"status":{"active":1}}]}' ;;
*"get nodes --no-headers -o custom-columns=NAME:.metadata.name") echo 'a b';;
*"nodes/a/proxy/stats/summary") echo '{"node":{"fs":{"usedBytes":1073741824}}}';;
*"nodes/b/proxy/stats/summary") echo '{"node":{"fs":{"usedBytes":4294967296}}}';;
*) exit 1;;
esac`)
	work, place := probeActiveWork("fixture")
	if strings.Join(work, ",") != "passage de Renovate en cours (renovate-pending)" {
		t.Errorf("passages en cours : %v", work)
	}
	if place != 2 {
		t.Errorf("place à rendre : %d Go, attendu 2", place)
	}
}
