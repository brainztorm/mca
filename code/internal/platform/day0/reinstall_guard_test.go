package day0

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestReinstallChecksCacheAndPushedSourceBeforeRepository(t *testing.T) {
	for _, tc := range []struct{ name, want string }{{"corrupt", "SHA256SUMS"}, {"empty-sums", "SHA256SUMS"}, {"stale", "image locale obsolète"}, {"dirty", "modifications non commitées"}, {"no-head", "dépôt git"}, {"unpushed", "branche distante"}, {"load-fails", "injection"}, {"missing-image", "image utilisée mais absente"}} {
		t.Run(tc.name, func(t *testing.T) {
			f := newVerifyFamilyFixture(t)
			switch tc.name {
			case "empty-sums":
				writeVerifyFamilyFile(t, filepath.Join(f.cfg.ImagesDir, "SHA256SUMS"), []byte("\n"))
			case "corrupt":
				writeVerifyFamilyFile(t, filepath.Join(f.cfg.ImagesDir, "controller-go.tar"), []byte("fixture"))
			case "stale":
				writeVerifyFamilyFile(t, filepath.Join(f.cfg.RootDir, "code", "controller-go.go"), []byte("different source"))
			case "missing-image":
				writeVerifyFamilyFile(t, filepath.Join(f.cfg.RootDir, "code", "gitops", "object.yaml"), []byte("image: docker.io/library/example:1"))
			}
			r := &fakeOpsRunner{fn: func(tool string, args ...string) (string, string, error) {
				switch {
				case tool == "git" && slices.Contains(args, "status"):
					if tc.name == "dirty" {
						return familyOutput(" M code/example")
					}
					return familyOutput("")
				case tool == "git" && slices.Contains(args, "rev-parse"):
					if tc.name == "no-head" {
						return "", "", errors.New("missing HEAD")
					}
					return familyOutput(familySHA)
				case tool == "git" && slices.Contains(args, "branch"):
					if tc.name == "unpushed" {
						return familyOutput("")
					}
					return familyOutput("origin/main")
				case tool == "kiac" && slices.Contains(args, "load") && tc.name == "load-fails":
					return "", "fixture", errors.New("not loaded")
				case tool == "container" && slices.Contains(args, "inspect"):
					return familyOutput("present")
				case tool == "kubectl" && slices.Contains(args, "get-contexts"):
					return familyOutput(familyContext)
				}
				return f.run(tool, args...)
			}}
			env := map[string]string{"MCA_PLATFORM_DIR": f.cfg.RootDir, "HOME": f.cfg.RootDir, "CONFIRM_REINSTALL_INFRA": familyCluster, "MCA_DEMARRAGE_EN_COURS": "1", "KUBE_CONTEXT": familyContext}
			var out bytes.Buffer
			rc := RunDay0Context(context.Background(), []string{"--reinstall-infra-repo"}, env, r, nil, &out, &out)
			if rc == 0 || !strings.Contains(out.String(), tc.want) {
				t.Errorf("refus %s manquant : %d %s", tc.want, rc, &out)
			}
			for _, call := range r.calls {
				if strings.Contains(call, "-X DELETE") {
					t.Errorf("suppression prématurée")
				}
			}
		})
	}
}
