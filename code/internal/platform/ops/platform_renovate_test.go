package ops

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestProductionResumesRenovate(t *testing.T) {
	t.Parallel()
	for _, scenario := range []string{"already-running", "fault", "creation-error", "normal"} {
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()
			f := newPlatformFixture(t, true)
			f.env["RENOVATE_INTERVAL_MINUTES"] = "23"
			published := time.Now().Add(-13 * time.Hour).Unix()
			var calls strings.Builder
			f.tools["kubectl"] = func(call Command) error {
				args := strings.Join(call.Args, " ")
				calls.WriteString(args + "\n")
				switch {
				case strings.Contains(args, "config get-contexts"):
					return commandOutput("fixture-context")(call)
				case strings.Contains(args, "get configmap mca-installation"), strings.HasSuffix(args, "/readyz"):
					return nil
				case strings.HasSuffix(args, "get nodes --no-headers"):
					return commandOutput("node Ready")(call)
				case strings.Contains(args, "get secret mca-forgejo-token"):
					return commandOutput("present")(call)
				case strings.Contains(args, "get configmap mca-plateforme-etat"):
					return commandOutput(`{"data":{"etat":"production"}}`)(call)
				case strings.Contains(args, "/healthz"):
					return commandOutput(`{"paused":true}`)(call)
				case strings.Contains(args, "api/admin/platform-pause"):
					return commandOutput(`{"erreurs":["repo-a","repo-b"]}`)(call)
				case strings.Contains(args, "get configmap mca-recette-pannes"):
					if scenario == "fault" {
						return commandOutput("yes")(call)
					}
					return nil
				case strings.Contains(args, "get cronjob renovate -o"):
					return commandOutput(fmt.Sprint(scenario == "fault"))(call)
				case strings.HasSuffix(args, "get jobs -o json"):
					if scenario == "already-running" {
						return commandOutput(`{"items":[{"metadata":{"name":"renovate-pending"}}]}`)(call)
					}
					return nil
				case strings.Contains(args, "create job"):
					if scenario != "creation-error" {
						return nil
					}
				case strings.Contains(args, "patch "), strings.Contains(args, "apply -f"):
					return nil
				case strings.Contains(args, "/api/state"):
					return commandOutput(fmt.Sprintf(`{"renovate":{"osv_db":{"published":%d}}}`, published))(call)
				}
				return commandFailure(1)
			}
			var out, warnings bytes.Buffer
			if rc := f.platform([]string{"--platform", "mac-kiac", "production"}, nil, &out, &warnings); rc != 0 {
				t.Fatalf("production %d : %s", rc, &warnings)
			}

			if !strings.Contains(warnings.String(), "Pause levée avec des erreurs : repo-a ; repo-b") {
				t.Errorf("erreurs de levée absentes : %s", &warnings)
			}
			if !strings.Contains(out.String(), "a 13 h : elle est renouvelée au premier passage (si github.com répond)") {
				t.Errorf("âge absent : %s", &out)
			}
			creation := strings.Contains(calls.String(), "create job --from=")
			switch scenario {
			case "already-running":
				if creation || !strings.Contains(out.String(), "(renovate-pending) : il tient lieu de premier passage") {
					t.Errorf("passage existant : %s", &out)
				}
			case "fault":
				if creation || strings.Contains(calls.String(), "patch cronjob renovate") || !strings.Contains(out.String(), "panne simulée « renovate »") {
					t.Errorf("suspension : %s", &out)
				}
			default:
				if !creation || !strings.Contains(out.String(), "un passage tous les 23 min") || !strings.Contains(out.String(), "Renovate réactivé") {
					t.Errorf("lancement : %s", &out)
				}
				if strings.Contains(warnings.String(), "passage de Renovate non lancé") != (scenario == "creation-error") {
					t.Errorf("avertissement : %s", &warnings)
				}
			}
		})
	}
}
