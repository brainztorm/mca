package day0

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestReinstallReplacesRegistrationBeforeForgejoRepository(t *testing.T) {
	for _, mode := range []string{"registered", "no-token", "refused"} {
		t.Run(mode, func(t *testing.T) {
			cfg := newTestDay0Config(t, setupFixtureRepo(t))
			cfg.AdminUser = "ci-admin"
			cfg.WoodpeckerTokenFile = filepath.Join(t.TempDir(), "fixture")
			if mode != "no-token" {
				if err := os.WriteFile(cfg.WoodpeckerTokenFile, []byte("fixture"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			r := newFakeInstallRunner()
			var calls []string
			removed, created, activated := false, false, false
			r.onCurl = func(args []string) (string, string, error) {
				u, err := url.Parse(args[len(args)-1])
				if err != nil {
					t.Fatal(err)
				}
				method := args[slices.Index(args, "-X")+1]
				op := method + " " + u.Path
				calls = append(calls, op)
				status := 200
				body := "{}"
				switch op {
				case "GET /api/user":
					body = `{"login":"ci-admin"}`
				case "GET /api/repos/lookup/ci-admin/infra-gitops":
					if activated {
						body = `{"id":8,"active":true,"forge_remote_id":"42"}`
					} else if removed {
						status = 404
					} else {
						body = `{"id":7,"active":true,"forge_remote_id":"11"}`
					}
				case "DELETE /api/repos/7":
					if mode == "refused" {
						status = 503
					}
					if u.Query().Get("remove") != "true" {
						t.Error("retrait incomplet")
					}
				case "DELETE /api/v1/repos/ci-admin/infra-gitops":
					removed = true
					status = 204
				case "GET /api/v1/repos/ci-admin/infra-gitops":
					if removed && !created {
						status = 404
					} else {
						body = `{"id":42}`
					}
				case "POST /api/v1/user/repos":
					created = true
					status = 201
				case "GET /api/v1/repos/ci-admin/infra-gitops/branches/main":
					status = 404
				case "POST /api/repos":
					activated = true
					status = 201
				case "GET /api/v1/repos/ci-admin/infra-gitops/hooks":
					body = fmt.Sprintf(`[{"active":true,"config":{"url":"http://%s/hook"}}]`, cfg.WoodpeckerHost)
				}
				return fmt.Sprintf("%s\n%d\n", body, status), "", nil
			}
			var log bytes.Buffer
			err := publishInfraGitOpsRepo(context.Background(), cfg, r, t.TempDir(), "10.42.0.0/16", true, &log)
			if mode == "refused" {
				if err == nil || removed || !strings.Contains(err.Error(), "503") {
					t.Errorf("refus Woodpecker ignoré : %v, suppression=%v", err, removed)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !removed || !created {
				t.Errorf("ancien dépôt encore présent : %v", calls)
			}
			if mode == "no-token" {
				if !strings.Contains(log.String(), "contrôle des PR du dépôt d'infra n'est pas activé") {
					t.Error("avertissement absent")
				}
				return
			}
			prior := -1
			for _, op := range []string{"DELETE /api/repos/7", "DELETE /api/v1/repos/ci-admin/infra-gitops", "POST /api/v1/user/repos", "POST /api/repos", "GET /api/v1/repos/ci-admin/infra-gitops/hooks"} {
				idx := slices.Index(calls, op)
				if idx <= prior || idx < 0 {
					t.Errorf("étape %s absente ou désordonnée : %v", op, calls)
				}
				prior = idx
			}
		})
	}
}
