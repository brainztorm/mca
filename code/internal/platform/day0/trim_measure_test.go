package day0

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestTrimReportsNodeMeasurementsAndSnapshotDates(t *testing.T) {
	root := t.TempDir()
	disk := filepath.Join(root, "containers", "n1", "rootfs.ext4")
	if err := os.MkdirAll(filepath.Dir(disk), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(disk, nil, 0600); err != nil {
		t.Fatal(err)
	}
	trimmed := false
	r := &fakeOpsRunner{fn: func(name string, args ...string) (string, string, error) {
		switch {
		case name == "df":
			k := 1_000_000
			if trimmed {
				k *= 3
			}
			return fmt.Sprintf("Filesystem blocks used available\nfixture 0 0 %d\n", k), "", nil
		case name == "stat" && slices.Contains(args, disk):
			if trimmed {
				return "4194304", "", nil
			}
			return "8388608", "", nil
		case name == "tmutil" && slices.Equal(args, []string{"listlocalsnapshots", "/System/Volumes/Data"}):
			return "Snapshots:\ncom.apple.TimeMachine.2026-11-01-123456.local\ncom.apple.TimeMachine.2026-11-02-112233.local\ncom.apple.TimeMachine.ignored.dataless", "", nil
		case slices.Contains(args, "nodes"):
			return "n1", "", nil
		case slices.Contains(args, "debug"):
			trimmed = true
			return "/host: 2 GiB trimmed", "", nil
		case slices.Contains(args, "/api/v1/nodes/n1/proxy/stats/summary"):
			return `{"node":{"fs":{"usedBytes":1073741824}}}`, "", nil
		}
		return "", "", nil
	}}
	var out, warnings bytes.Buffer
	rc := RunTrimNodes(context.Background(), &Config{Env: map[string]string{"CONTAINER_DATA_DIR": root}}, r, &out, &warnings)
	if rc != 0 {
		t.Fatal(rc, warnings.String())
	}
	for _, want := range []string{"n1 : alloué sur le Mac 4 Go → 2 Go (utilisé dans la VM : 1 Go)", "/host: 2 GiB trimmed", "espace libre sur le Mac : 1 Go → 3 Go"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("H79 manque %q dans %s", want, &out)
		}
	}
	for _, want := range []string{"2 instantané(s) Time Machine", "tout le volume", "for d in 2026-11-01-123456 2026-11-02-112233; do sudo tmutil deletelocalsnapshots $d; done"} {
		if !strings.Contains(warnings.String(), want) {
			t.Errorf("H80 manque %q dans %s", want, &warnings)
		}
	}
}

type trimConcurrencyRunner struct {
	started chan string
	release chan struct{}
}

func (r trimConcurrencyRunner) Run(ctx context.Context, _ string, args ...string) (string, string, error) {
	if slices.Contains(args, "nodes") {
		return "n1 n2 n1", "", nil
	}
	for _, arg := range args {
		if node, ok := strings.CutPrefix(arg, "node/"); ok {
			select {
			case r.started <- node:
			case <-ctx.Done():
			}
			select {
			case <-r.release:
			case <-ctx.Done():
			}
			return "/host: 2 GiB trimmed", "", nil
		}
	}
	return "", "", nil
}

func (r trimConcurrencyRunner) RunStdin(ctx context.Context, _ io.Reader, name string, args ...string) (string, string, error) {
	return r.Run(ctx, name, args...)
}

func TestTrimNodesExactlyOnce(t *testing.T) {
	for _, sequential := range []bool{false, true} {
		t.Run(fmt.Sprint(sequential), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			r := trimConcurrencyRunner{started: make(chan string, 3), release: make(chan struct{})}
			cfg := &Config{Env: map[string]string{"CONTAINER_DATA_DIR": t.TempDir()}}
			if sequential {
				cfg.Env["MCA_RESET_SEQUENTIAL"] = "1"
			}
			done := make(chan int, 1)
			go func() { done <- TrimClusterNodes(ctx, cfg, r, io.Discard, io.Discard) }()
			readNode := func() string {
				select {
				case node := <-r.started:
					return node
				case <-ctx.Done():
					t.Fatal("trim did not start")
					return ""
				}
			}
			first := readNode()
			if sequential {
				if first != "n1" {
					t.Fatalf("first node = %s", first)
				}
				select {
				case node := <-r.started:
					t.Fatalf("node %s started before the first finished", node)
				case <-time.After(25 * time.Millisecond):
				}
				close(r.release)
			}
			second := readNode()
			if !sequential {
				close(r.release)
			}
			if first == second {
				t.Fatalf("duplicate trim of %s", first)
			}
			if rc := <-done; rc != 0 || len(r.started) != 0 {
				t.Fatalf("exit=%d, extra trims=%d", rc, len(r.started))
			}
		})
	}
}
