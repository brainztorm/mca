package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestProductionResumesRenovate(t *testing.T) {
	for _, scenario := range []string{"already-running", "fault", "creation-error", "normal"} {
		t.Run(scenario, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv("PATH", root)
			t.Setenv("HOME", root)
			t.Setenv("MCA_PLATFORM_DIR", root)
			t.Setenv("MCA_STATE_FILE", filepath.Join(root, "state.json"))
			t.Setenv("KUBE_CONTEXT", "fixture-context")
			t.Setenv("SCENARIO", scenario)
			t.Setenv("CALLS", filepath.Join(root, "calls"))
			t.Setenv("RENOVATE_INTERVAL_MINUTES", "23")
			t.Setenv("PUBLISHED", strconv.FormatInt(time.Now().Add(-13*time.Hour).Unix(), 10))
			statusStub(t, root, "kubectl", `echo "$*" >> "$CALLS"
case "$*" in
*"config get-contexts"*) echo fixture-context;;
*"get configmap mca-installation"*|*"/readyz") exit 0;;
*"get nodes --no-headers") echo "node Ready";;
*"get secret mca-forgejo-token"*) echo present;;
*"get configmap mca-plateforme-etat"*) echo '{"data":{"etat":"production"}}';;
*"/healthz"*) echo '{"paused":true}';;
*"api/admin/platform-pause"*) echo '{"erreurs":["repo-a","repo-b"]}';;
*"get configmap mca-recette-pannes"*) [ "$SCENARIO" != fault ] || echo yes;;
*"get cronjob renovate -o"*) [ "$SCENARIO" != fault ] || echo true;;
*"get jobs -o json") [ "$SCENARIO" != already-running ] || echo '{"items":[{"metadata":{"name":"renovate-pending"}}]}';;
*"create job"*) [ "$SCENARIO" != creation-error ];;
*"patch "*|*"apply -f"*) exit 0;;
*"/api/state"*) printf '{"renovate":{"osv_db":{"published":%s}}}' "$PUBLISHED";;
*) exit 1;;
esac`)
			var out, warnings bytes.Buffer
			if rc := RunPlatform([]string{"--platform", "mac-kiac", "production"}, nil, &out, &warnings); rc != 0 {
				t.Fatalf("production %d : %s", rc, &warnings)
			}
			calls, err := os.ReadFile(os.Getenv("CALLS"))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(warnings.String(), "Pause levée avec des erreurs : repo-a ; repo-b") {
				t.Errorf("erreurs de levée absentes : %s", &warnings)
			}
			if !strings.Contains(out.String(), "a 13 h : elle est renouvelée au premier passage (si github.com répond)") {
				t.Errorf("âge absent : %s", &out)
			}
			creation := strings.Contains(string(calls), "create job --from=")
			switch scenario {
			case "already-running":
				if creation || !strings.Contains(out.String(), "(renovate-pending) : il tient lieu de premier passage") {
					t.Errorf("passage existant : %s", &out)
				}
			case "fault":
				if creation || strings.Contains(string(calls), "patch cronjob renovate") || !strings.Contains(out.String(), "panne simulée « renovate »") {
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
