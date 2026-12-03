package day0

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPreflightRestartsLocalModelBeforeWorker(t *testing.T) {
	f := newVerifyFamilyFixture(t)
	f.cfg.OMLXBaseURL = "http://192.0.2.1:8000/v1"
	f.cfg.Env["OMLX_BASE_PATH"] = f.cfg.RootDir
	cli := filepath.Join(f.cfg.RootDir, "omlx-cli")
	f.cfg.Env["MCA_OMLX_CLI"] = cli
	if err := os.WriteFile(cli, []byte("fixture, never executed"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, host string
		start      bool
	}{{"already-reachable", "*", false}, {"stopped", "*", false}, {"loopback-only", "127.0.0.1", false}, {"restart", "::", true}} {
		t.Run(tc.name, func(t *testing.T) {
			writeVerifyFamilyFile(t, filepath.Join(f.cfg.RootDir, "settings.json"), []byte(`{"server":{"host":"`+tc.host+`"}}`))
			restarted, job := false, false
			f.runner.fn = func(tool string, args ...string) (string, string, error) {
				switch {
				case tool == "curl":
					if tc.name == "already-reachable" || restarted || (strings.Contains(args[len(args)-1], "127.0.0.1") && tc.name != "stopped") {
						return familyOutput("401")
					}
					return familyOutput("000")
				case tool == cli:
					if job || !slices.Equal(args, []string{"restart"}) {
						t.Error("relance hors séquence")
					}
					restarted = true
					return familyOutput("")
				case slices.Contains(args, "apply"):
					job = true
				}
				return f.run(tool, args...)
			}
			var out, diag bytes.Buffer
			PreflightLLM(t.Context(), f.cfg, f.runner, &out, &diag)
			if restarted != tc.start || !job {
				t.Errorf("relance=%v job=%v", restarted, job)
			}
			if tc.start && !strings.Contains(out.String(), "oMLX relancé : il répond sur "+f.cfg.OMLXBaseURL) {
				t.Error("réponse après relance absente")
			}
			if tc.name == "loopback-only" && !strings.Contains(diag.String(), "n'écoute pas sur l'adresse des machines virtuelles") {
				t.Error("écoute locale non signalée")
			}
		})
	}
}
