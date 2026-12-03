package day0

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestC112_PublishPlatformValuesRequiresPrivateRepoAndReadAccess(t *testing.T) {
	const (
		repoPath        = "/api/v1/repos/test-admin/platform-values"
		collabPath      = repoPath + "/collaborators/test-controller"
		sonarPass       = "fake-sonar-password"
		controllerToken = "fake-controller-token"
	)
	for _, tc := range []struct {
		name                string
		exists              bool
		ignorePrivacy       bool
		permission          string
		wantErr             string
		wantCreate          int
		wantPatch           int
		wantPermissionCheck int
	}{
		{name: "new repository", permission: "read", wantCreate: 1, wantPermissionCheck: 1},
		{name: "existing public repository", exists: true, permission: "read", wantPatch: 1, wantPermissionCheck: 1},
		{name: "visibility change is not applied", exists: true, ignorePrivacy: true, wantErr: "visibilité", wantPatch: 1},
		{name: "read permission is not applied", exists: true, permission: "write", wantErr: "lecture", wantPatch: 1, wantPermissionCheck: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &Config{
				ClusterName: "test-cluster", ForgejoHost: "forgejo.test", TraefikLBIP: "192.0.2.1",
				AdminUser: "test-admin", AdminPass: "fake-admin-password", AdminEmail: "admin@example.test",
				ControllerUser: "test-controller", PlatformValuesRepo: "platform-values", SonarAdminPass: sonarPass,
			}
			r := newFakeInstallRunner()
			r.setSecret("mca-system", "mca-forgejo-token", nil, map[string]string{"token": controllerToken})
			exists, private := tc.exists, false
			var creates, patches, grants, permissionChecks int
			handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				switch req.Method + " " + req.URL.Path {
				case "GET " + repoPath:
					if !exists {
						w.WriteHeader(http.StatusNotFound)
						return
					}
					if _, err := fmt.Fprintf(w, `{"private":%t}`, private); err != nil {
						t.Errorf("writing privacy response: %v", err)
					}
				case "POST /api/v1/user/repos", "PATCH " + repoPath:
					var body struct {
						Private bool `json:"private"`
					}
					if err := json.NewDecoder(req.Body).Decode(&body); err != nil || !body.Private {
						t.Errorf("%s must request a private repository", req.Method)
					}
					if req.Method == "POST" {
						creates++
						exists = true
						w.WriteHeader(http.StatusCreated)
					} else {
						patches++
					}
					private = body.Private && !tc.ignorePrivacy
					// Forgejo can acknowledge a PATCH without the requested state being confirmed by GET.
					if _, err := fmt.Fprint(w, `{"private":true}`); err != nil {
						t.Errorf("writing updated privacy response: %v", err)
					}
				case "PUT " + collabPath:
					var body struct {
						Permission string `json:"permission"`
					}
					if err := json.NewDecoder(req.Body).Decode(&body); err != nil || body.Permission != "read" || !private {
						t.Error("must grant read access once the repository is private")
					}
					grants++
					w.WriteHeader(http.StatusNoContent)
				case "GET " + collabPath + "/permission":
					if grants != 1 {
						t.Error("permission verification must follow the grant")
					}
					permissionChecks++
					if _, err := fmt.Fprintf(w, `{"permission":%q}`, tc.permission); err != nil {
						t.Errorf("writing permission response: %v", err)
					}
				case "GET " + repoPath + "/branches/main":
					if permissionChecks != 1 || tc.wantErr != "" {
						t.Error("publication started before privacy and read access were confirmed")
					}
					w.WriteHeader(http.StatusNotFound)
				default:
					t.Errorf("unexpected Forgejo request %s %s", req.Method, req.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			})
			r.onCurl = func(args []string) (string, string, error) {
				method := args[slices.Index(args, "-X")+1]
				var body string
				if i := slices.Index(args, "-d"); i >= 0 {
					body = args[i+1]
				}
				response := httptest.NewRecorder()
				handler.ServeHTTP(response, httptest.NewRequest(method, args[len(args)-1], strings.NewReader(body)))
				return fmt.Sprintf("%s\n%d\n", response.Body, response.Code), "", nil
			}

			work := t.TempDir()
			err := publishPlatformValuesRepo(context.Background(), cfg, r, work, "10.42.0.0/16")
			pushes := 0
			for _, cmd := range r.calls {
				if cmd.Name == "git" && slices.Contains(cmd.Args, "push") {
					pushes++
				}
			}
			if creates != tc.wantCreate || patches != tc.wantPatch || grants != tc.wantPermissionCheck || permissionChecks != tc.wantPermissionCheck {
				t.Errorf("unexpected Forgejo calls: POST repo=%d, PATCH repo=%d, PUT collaborator=%d, GET permission=%d", creates, patches, grants, permissionChecks)
			}
			secret, hasSecret := r.getSecret("argocd", "repo-platform-values")
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) || pushes != 0 || hasSecret {
					t.Fatalf("want %q error before publication, got err=%v, pushes=%d, Argo CD secret=%t", tc.wantErr, err, pushes, hasSecret)
				}
				return
			}
			if err != nil || pushes != 1 {
				t.Fatalf("want one successful push, got err=%v, pushes=%d", err, pushes)
			}
			if !hasSecret || secret.Labels["argocd.argoproj.io/secret-type"] != "repository" || secret.Data["type"] != "git" ||
				secret.Data["url"] != "http://forgejo.test/test-admin/platform-values.git" ||
				secret.Data["username"] != cfg.ControllerUser || secret.Data["password"] != controllerToken {
				t.Fatal("Argo CD was not registered with the controller credentials for the private repository")
			}
			src, err := os.ReadFile(filepath.Join(work, "platform-values", "values-sonarqube.yaml"))
			if err != nil || !strings.Contains(string(src), sonarPass) {
				t.Fatalf("SonarQube values not rendered with the configured password: %v", err)
			}
		})
	}
}
