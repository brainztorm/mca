package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDestroyKeepsLocalStateWhenKiacFails(t *testing.T) {
	if os.Getenv("MCA_TEST_DESTROY_DISPATCH") == "1" {
		os.Args = []string{"mca-platform", "day0", "--platform", "macos-kiac", "--destroy", "--root", os.Getenv("MCA_FIXTURE_DIR")}
		main()
		return
	}
	root := t.TempDir()
	bin := t.TempDir()
	for name, body := range map[string]string{
		"kiac": `case "$*" in
"get clusters") echo fixture ;;
"delete cluster --name fixture") echo delete >> "$MCA_FIXTURE_DIR/calls"; exit 1 ;;
esac`,
		"kubectl": "exit 0",
	} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+body+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	state := filepath.Join(root, "state.json")
	if err := os.WriteFile(state, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestDestroyKeepsLocalStateWhenKiacFails$")
	cmd.Env = []string{"PATH=" + bin, "HOME=" + root, "MCA_FIXTURE_DIR=" + root, "MCA_TEST_DESTROY_DISPATCH=1", "CLUSTER_NAME=fixture", "KUBE_CONTEXT=fixture-context", "CONFIRM_DESTROY=fixture", "MCA_MAC_HOSTS_FILE=" + filepath.Join(root, "hosts"), "MCA_STATE_FILE=" + state}
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	calls, _ := os.ReadFile(filepath.Join(root, "calls"))
	if strings.TrimSpace(string(calls)) != "delete" {
		t.Fatalf("la doublure de suppression devait être appelée : %s", out)
	}
	if _, statErr := os.Stat(state); err == nil || statErr != nil {
		t.Fatalf("suppression en échec : sortie=%v état=%v\n%s", err, statErr, out)
	}
}
