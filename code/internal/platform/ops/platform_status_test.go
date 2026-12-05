package ops

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStatusDuringInstallation(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, cron, projects, state, reason string }{
		{"missing-cron", "no", `["demo"]`, "pause", "installation"},
		{"missing-projects", "yes", "[]", "pause", "installation"},
		{"configured", "yes", `["demo"]`, "production", "production"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			c := commands{runner: commandRunnerFunc(func(_ context.Context, cmd Command) error {
				name, args := cmd.Name, cmd.Args
				stdout := cmd.Stdout
				call := name + " " + strings.Join(args, " ")
				switch {
				case strings.HasSuffix(call, "get cronjob renovate"):
					if tc.cron == "yes" {
						return nil
					}
				case strings.Contains(call, "get configmap mca-validated-projects"):
					_, err := io.WriteString(stdout, tc.projects)
					return err
				}
				return commandFailure(1)
			})}
			state, reason := c.deducePlatformState("fixture")
			if state != tc.state || reason != tc.reason {
				t.Errorf("cron=%s projets=%s : %s %s", tc.cron, tc.projects, state, reason)
			}
		})
	}
}

func TestStatusWorkIncludesPendingRenovateAndDisk(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for _, node := range []string{"a", "b"} {
		dir := filepath.Join(root, "containers", node)
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "rootfs.ext4"), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	c := commands{runner: commandRunnerFunc(func(_ context.Context, cmd Command) error {
		name, args := cmd.Name, cmd.Args
		stdout := cmd.Stdout
		call := strings.Join(args, " ")
		var result string
		switch {
		case name == "stat":
			result = "6291456"
		case name != "kubectl":
			t.Fatalf("commande inattendue : %s %s", name, call)
		case strings.HasSuffix(call, "mca-system get jobs -o json"):
			result = `{"items":[{"metadata":{"name":"renovate-pending"}},{"metadata":{"name":"renovate-finished"},"status":{"completionTime":"yesterday"}},{"metadata":{"name":"renovate-failed"},"status":{"conditions":[{"type":"Failed","status":"True"}]}},{"metadata":{"name":"unrelated"},"status":{"active":1}}]}`
		case strings.HasSuffix(call, "get nodes --no-headers -o custom-columns=NAME:.metadata.name"):
			result = "a b"
		case strings.HasSuffix(call, "nodes/a/proxy/stats/summary"):
			result = `{"node":{"fs":{"usedBytes":1073741824}}}`
		case strings.HasSuffix(call, "nodes/b/proxy/stats/summary"):
			result = `{"node":{"fs":{"usedBytes":4294967296}}}`
		default:
			return commandFailure(1)
		}
		_, err := io.WriteString(stdout, result)
		return err
	})}
	work, place := c.probeActiveWork("fixture", root)
	if strings.Join(work, ",") != "passage de Renovate en cours (renovate-pending)" {
		t.Errorf("passages en cours : %v", work)
	}
	if place != 2 {
		t.Errorf("place à rendre : %d Go, attendu 2", place)
	}
}
