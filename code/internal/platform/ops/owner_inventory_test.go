package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOwnerWithoutReceiptOrAPI(t *testing.T) {
	for _, tc := range []struct {
		name, mode, kiac, want string
	}{
		{"inventory unavailable", "mutate", "exit 1", "impossible de vérifier les plateformes existantes"},
		{"kiac absent", "mutate", "", ""},
		{"adoption with another platform", "start", "echo mca-other; echo mca-third", "mca-other\nmca-third"},
		{"adoption without inventory", "start", "exit 1", "inventaire indisponible"},
		{"adoption of only platform", "start", "echo mca-test", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bin := t.TempDir()
			cfg := &FolderConfig{PlatformDir: filepath.Join(t.TempDir(), "mca"), ClusterName: "mca-test", KubeContext: "test-context"}
			t.Setenv("PATH", bin)
			t.Setenv("MCA_LAN_DIRS", "")
			t.Setenv("MCA_ADOPT_START", cfg.ClusterName)
			for name, body := range map[string]string{"container": "exit 0", "kubectl": "exit 1", "kiac": tc.kiac} {
				if body != "" {
					if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+body+"\n"), 0700); err != nil {
						t.Fatal(err)
					}
				}
			}
			var stderr bytes.Buffer
			_, code := OwnerCheck(cfg, tc.mode, &stderr)
			wantCode := 0
			if tc.want != "" {
				wantCode = 2
			}
			if code != wantCode || !strings.Contains(stderr.String(), tc.want) {
				t.Fatalf("exit %d, stderr %q; want exit %d containing %q", code, stderr.String(), wantCode, tc.want)
			}
		})
	}
}
