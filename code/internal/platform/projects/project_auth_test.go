package projects

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFjRequestPrefersAdminBasicAuthOverToken(t *testing.T) {
	t.Parallel()

	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	deps := (&Deps{
		Config: Config{
			ForgejoBaseURL: srv.URL,
			AdminUser:      "ci-admin",
			AdminPass:      "secret-pass",
			ForgejoToken:   "bot-token",
		},
		HTTPClient: srv.Client(),
	}).normalize()

	code, _, err := deps.fjRequest(http.MethodDelete, "/repos/ci-admin/demo-vuln", nil)
	if err != nil {
		t.Fatalf("fjRequest erreur : %v", err)
	}
	if code != http.StatusNoContent {
		t.Fatalf("code attendu 204, obtenu %d", code)
	}
	wantBasic := "Basic " + base64.StdEncoding.EncodeToString([]byte("ci-admin:secret-pass"))
	if gotAuth != wantBasic {
		t.Fatalf("Authorization attendu %q, obtenu %q", wantBasic, gotAuth)
	}

	// Sans mot de passe admin, repli sur le jeton.
	deps.Config.AdminPass = ""
	_, _, err = deps.fjRequest(http.MethodGet, "/repos/ci-admin/demo-vuln", nil)
	if err != nil {
		t.Fatalf("fjRequest fallback erreur : %v", err)
	}
	if gotAuth != "token bot-token" {
		t.Fatalf("Authorization fallback attendu %q, obtenu %q", "token bot-token", gotAuth)
	}
}

func TestDefaultPauseRenovateRespectsPauseState(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name           string
		prevSuspend    string
		platformState  string
		wantUnsuspends bool
	}{
		{name: "pause_deja_suspendu", prevSuspend: "true", platformState: "pause", wantUnsuspends: false},
		{name: "pause_non_suspendu", prevSuspend: "false", platformState: "pause", wantUnsuspends: false},
		{name: "production_actif", prevSuspend: "false", platformState: "production", wantUnsuspends: true},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var calls []string
			deps := (&Deps{
				RunKubectl: func(args ...string) (string, error) {
					joined := strings.Join(args, " ")
					calls = append(calls, joined)
					switch {
					case strings.Contains(joined, "get cronjob renovate"):
						return tc.prevSuspend, nil
					case strings.Contains(joined, "mca-plateforme-etat"):
						return tc.platformState, nil
					case strings.Contains(joined, "mca-recette-pannes"):
						return "", nil
					default:
						return "", nil
					}
				},
			}).normalize()

			var out bytes.Buffer
			resume, err := deps.defaultPauseRenovate(&out)
			if err != nil {
				t.Fatalf("defaultPauseRenovate erreur : %v", err)
			}
			if err := resume(); err != nil {
				t.Fatal(err)
			}

			unsuspended := false
			for _, c := range calls {
				if strings.Contains(c, `"suspend":false`) {
					unsuspended = true
				}
			}
			if unsuspended != tc.wantUnsuspends {
				t.Fatalf("unsuspend=%v attendu=%v (appels: %v)", unsuspended, tc.wantUnsuspends, calls)
			}
		})
	}
}

func TestGitRemotesUseTraefikLBIP(t *testing.T) {
	t.Parallel()

	deps := (&Deps{
		Config: Config{
			AdminUser:      "ci-admin",
			AdminPass:      "pass",
			ControllerUser: "mca-controller",
			ForgejoHost:    "forgejo.mca.local",
			ForgejoToken:   "tok",
			TraefikLBIP:    "192.168.64.174",
		},
	}).normalize()

	if got := deps.gitOpsRemote(); got != "http://192.168.64.174/ci-admin/apps-gitops.git" {
		t.Fatalf("gitOpsRemote inattendu : %s", got)
	}
	if got := deps.projectRemote("demo-vuln"); got != "http://192.168.64.174/ci-admin/demo-vuln.git" {
		t.Fatalf("projectRemote inattendu : %s", got)
	}
	options := strings.Join(deps.gitRemoteOptions("", "mca-controller", "tok"), " ")
	basic := base64.StdEncoding.EncodeToString([]byte("mca-controller:tok"))
	if options != "-c http.extraHeader=Host: forgejo.mca.local -c http.extraHeader=Authorization: Basic "+basic {
		t.Fatal("les en-têtes de routage et d'authentification doivent être fournis séparément de l'URL")
	}
}
