package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDestroyForgetsOnlyPlatformAccess(t *testing.T) {
	if os.Getenv("MCA_DESTROY_ACCESS_CHILD") == "1" {
		os.Args = []string{"mca-platform", "day0", "--destroy"}
		main()
		return
	}
	for _, current := range []string{"test-context", "kiac-test", "personal", ""} {
		t.Run("current="+current, func(t *testing.T) {
			root := t.TempDir()
			bin := t.TempDir()
			dir := filepath.Join(root, ".local", "secrets")
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			names := []string{"woodpecker-token.txt", "sonar-token.txt", "woodpecker_token"}
			for _, name := range names {
				if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
					t.Fatal(err)
				}
			}
			stub := "#!/bin/sh\n" + `case "$*" in
"config current-context") echo "$MCA_TEST_CURRENT";;
"config delete-"*|"config unset "*) echo "$*" >> changes;;
esac
`
			if err := os.WriteFile(filepath.Join(bin, "kubectl"), []byte(stub), 0700); err != nil {
				t.Fatal(err)
			}
			state := filepath.Join(root, "state.json")
			cmd := exec.Command(os.Args[0], "-test.run=^TestDestroyForgetsOnlyPlatformAccess$")
			cmd.Dir = root
			cmd.Env = []string{"PATH=" + bin, "HOME=" + root, "MCA_DESTROY_ACCESS_CHILD=1",
				"MCA_TEST_CURRENT=" + current, "MCA_PLATFORM_DIR=" + root, "CLUSTER_NAME=test",
				"KUBE_CONTEXT=test-context", "CONFIRM_DESTROY=test", "MCA_STATE_FILE=" + state,
				"MCA_MAC_HOSTS_FILE=" + filepath.Join(root, "hosts")}
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("destroy: %v\n%s", err, output)
			}
			raw, err := os.ReadFile(filepath.Join(root, "changes"))
			if err != nil {
				t.Fatal(err)
			}
			want := []string{"config delete-context test-context", "config delete-context kiac-test",
				"config delete-cluster kiac-test", "config delete-user kiac-test"}
			if current == "test-context" || current == "kiac-test" {
				want = append(want, "config unset current-context")
			}
			if strings.TrimSpace(string(raw)) != strings.Join(want, "\n") {
				t.Errorf("modifications kubeconfig :\n%s\nattendu :\n%s", raw, strings.Join(want, "\n"))
			}
			for _, name := range names {
				_, err := os.Stat(filepath.Join(dir, name))
				if name == "woodpecker_token" && err != nil || name != "woodpecker_token" && !os.IsNotExist(err) {
					t.Errorf("état inattendu de %s après destruction : %v", name, err)
				}
			}
		})
	}
}
