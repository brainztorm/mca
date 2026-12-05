package ops

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestOwnerWithoutReceiptOrAPI(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, mode, clusters, want string
		kiacPresent                bool
	}{
		{name: "inventory unavailable", mode: "mutate", kiacPresent: true, want: "impossible de vérifier les plateformes existantes"},
		{name: "kiac absent", mode: "mutate"},
		{name: "adoption with another platform", mode: "start", kiacPresent: true, clusters: "mca-other\nmca-third", want: "mca-other\nmca-third"},
		{name: "adoption without inventory", mode: "start", kiacPresent: true, want: "inventaire indisponible"},
		{name: "adoption of only platform", mode: "start", kiacPresent: true, clusters: "mca-test"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newOperationFixture(t)
			cfg := &FolderConfig{PlatformDir: filepath.Join(f.root, "mca"), ClusterName: "mca-test", KubeContext: "test-context"}
			f.env["MCA_ADOPT_START"] = cfg.ClusterName
			f.tools["container"] = commandOutput("")
			f.tools["kubectl"] = func(Command) error { return commandFailure(1) }
			if tc.kiacPresent {
				f.tools["kiac"] = func(call Command) error {
					if tc.clusters == "" {
						return commandFailure(1)
					}
					return commandOutput(tc.clusters)(call)
				}
			}
			var stderr bytes.Buffer
			_, code := f.ownerCheck(cfg, tc.mode, &stderr)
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
