package day0

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
)

func TestC112_PublicationFailsIfForgejoSettingsFail(t *testing.T) {
	for _, tc := range []struct {
		name, method, suffix string
		status               int
		appsRepo             bool
	}{
		{name: "apps collaborator denied", method: "PUT", suffix: "/collaborators/test-controller", status: 403, appsRepo: true},
		{name: "renovate collaborator denied", method: "PUT", suffix: "/collaborators/test-renovate", status: 403},
		{name: "controller collaborator denied", method: "PUT", suffix: "/collaborators/test-controller", status: 403},
		{name: "existing labels unreadable", method: "GET", suffix: "/labels", status: 503},
		{name: "label creation refused", method: "POST", suffix: "/labels", status: 422},
		{name: "fast-forward settings refused", method: "PATCH", status: 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &Config{
				AdminUser: "test-admin", ForgejoHost: "forgejo.test", TraefikLBIP: "192.0.2.1",
				ControllerUser: "test-controller", RenovateUser: "test-renovate",
			}
			r := newFakeInstallRunner()
			repoPath := "/api/v1/repos/test-admin/test-project"
			if tc.appsRepo {
				repoPath = "/api/v1/repos/test-admin/apps-gitops"
			}
			injected, protected := false, false
			r.onCurl = func(args []string) (string, string, error) {
				req, err := url.Parse(args[len(args)-1])
				if err != nil {
					t.Fatal(err)
				}
				method := args[slices.Index(args, "-X")+1]
				if method == tc.method && req.Path == repoPath+tc.suffix {
					injected = true
					return fmt.Sprintf("\n%d\n", tc.status), "", nil
				}
				if strings.Contains(req.Path, "/branch_protections") && (method == "POST" || method == "PATCH") {
					protected = true
				}
				body, code := `{}`, 200
				if method == "GET" && req.Path == repoPath+"/labels" {
					body = `[]`
				}
				if method == "PUT" && strings.Contains(req.Path, "/collaborators/") {
					code = 204
				}
				if method == "POST" && req.Path == repoPath+"/labels" {
					code = 201
				}
				return fmt.Sprintf("%s\n%d\n", body, code), "", nil
			}
			var err error
			if tc.appsRepo {
				err = publishAppsGitOpsRepo(context.Background(), cfg, r, t.TempDir(), nil)
			} else {
				err = configureProjectRepository(context.Background(), cfg, r, "test-admin/test-project")
			}
			if !injected || err == nil || !strings.Contains(err.Error(), fmt.Sprintf("HTTP %d", tc.status)) || protected {
				t.Fatalf("got err=%v, injected=%t, branch protection=%t; want HTTP %d reported and publication stopped", err, injected, protected, tc.status)
			}
		})
	}
}
