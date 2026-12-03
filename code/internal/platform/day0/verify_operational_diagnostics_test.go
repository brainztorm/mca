package day0

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestVerifyExplainsOperationalFailures(t *testing.T) {
	for _, tc := range []struct {
		name, pause, limit, preview string
		paused                      bool
	}{
		{"expired production", "null", "10", "préproduction(s) active(s) depuis plus de 10 s : demo#2 (elles bloquent les autres PR ; voir le manuel administrateur)", false},
		{"expired pause", `{"pose":123}`, "10", "préproduction(s) gardée(s) pendant la Pause (plus de 10 s) : la fusion attend la Production : demo#2", true},
		{"no age limit", "null", "0", "aucune préproduction active depuis plus de 0 s", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newFakeInstallRunner()
			r.onKubectl = func(args []string, _ string) (string, string, error) {
				line := strings.Join(args, " ")
				switch {
				case strings.Contains(line, "/api/state"):
					return familyOutput(fmt.Sprintf("{\"status\":\"ok\",\"signature_key\":true,\"woodpecker_token\":true,\"state_volume\":{\"used_pct\":70,\"free_mb\":42,\"state_json_bytes\":1024}}\n"+`{"platform_pause":%s,"tasks":{"demo#1":{"relaunch_failed":true},"demo#2":{"preview":{"state":"active","created":80.5}},"demo#3":{"preview":{"state":"active","created":90}},"demo#4":{"preview":{"state":"closed","created":10}}}}`+"\n%s\n60\n100\n", tc.pause, tc.limit))
				case strings.Contains(line, "get jobs"):
					return familyOutput(`{"items":[{"metadata":{"name":"renovate-42"},"status":{"failed":1}}]}`)
				case strings.Contains(line, ".data.etat"):
					return familyOutput("production")
				default:
					return familyOutput(`{}`)
				}
			}
			var s StatusSummary
			var w bytes.Buffer
			verifyOperations(t.Context(), &Config{}, r, &s, &w)
			failed := strings.Join(s.Failed, "\n")
			for _, want := range []string{"renovate-42) est en échec (kubectl -n mca-system logs job/<nom>)", "demo#1 ; rouvrez-la dans Forgejo (bouton « Rouvrir »), son pipeline repartira"} {
				if !strings.Contains(failed, want) {
					t.Errorf("manque %q dans %s", want, failed)
				}
			}
			if !strings.Contains(w.String(), "archives de code et journaux s'y accumulent (purge quotidienne après ARTIFACT_RETENTION_DAYS jours)") {
				t.Errorf("cause du volume absente : %s", w.String())
			}
			list := failed
			if tc.paused {
				list = strings.Join(s.Pending, "\n")
			} else if tc.limit == "0" {
				list = strings.Join(s.Tested, "\n")
			}
			if !strings.Contains(list, tc.preview) || strings.Contains(list, "demo#3") || strings.Contains(list, "demo#4") {
				t.Errorf("préproductions attendues %q dans %s", tc.preview, list)
			}
		})
	}
}
