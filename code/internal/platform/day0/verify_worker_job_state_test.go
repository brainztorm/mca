package day0

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestPreflightRequiresACompletedJobBeforeSkipping(t *testing.T) {
	for _, tc := range []struct {
		name, job, log string
		want           int
	}{
		{"timeout", `{"status":{"active":1}}`, "oMLX INDISPONIBLE : clé refusée ou absente", 1},
		{"unrelated failure", `{"status":{"failed":1}}`, "un autre outil : clé refusée ou absente", 1},
		{"key refused", `{"status":{"failed":1}}`, "oMLX INDISPONIBLE : clé refusée ou absente", 3},
		{"worker path", `{"status":{"failed":1}}`, "oMLX INDISPONIBLE : arrêté ou injoignable", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newVerifyFamilyFixture(t)
			f.cfg.OMLXBaseURL = "http://fixture.invalid/v1"
			f.runner.fn = func(tool string, args ...string) (string, string, error) {
				line := strings.Join(args, " ")
				switch {
				case tool == "curl":
					return familyOutput("401")
				case strings.Contains(line, "wait --for=condition=Complete"):
					return "", "", errors.New("timeout")
				case strings.Contains(line, "get job mca-llm-preflight"):
					return familyOutput(tc.job)
				case strings.Contains(line, "get pods -l job-name"):
					return familyOutput("3")
				case strings.Contains(line, "logs job/mca-llm-preflight"):
					return familyOutput("old-line\n" + strings.Repeat("retry\n", 14) + tc.log)
				default:
					return familyOutput("")
				}
			}
			var o, w bytes.Buffer
			rc, _ := PreflightLLM(t.Context(), f.cfg, f.runner, &o, &w)
			if rc != tc.want {
				t.Errorf("verdict %d, attendu %d", rc, tc.want)
			}
			if !strings.Contains(o.String(), "Préflight oMLX depuis un pod worker") {
				t.Error("nature de la sonde absente")
			}
			if strings.Contains(w.String(), "old-line") {
				t.Error("plus que les 15 dernières lignes")
			}
			if tc.name == "worker path" && !strings.Contains(w.String(), "OMLX_ALLOW_CIDR") {
				t.Error("réglage réseau à examiner absent")
			}
		})
	}
}
