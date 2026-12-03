package day0

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestVerifyReportsPlatformPause(t *testing.T) {
	date := time.Unix(12345, 0).Format("02/01 15:04")
	for _, tc := range []struct {
		name, mode, state        string
		pending, warning, absent []string
	}{
		{name: "controller pause", mode: "pause", state: `{"platform_pause":{"pose":12345}}`, pending: []string{"plateforme en pause depuis " + date}, warning: []string{"PLATEFORME EN PAUSE depuis " + date, "mca-platform platform production"}},
		{name: "unapplied pause", mode: "pause", state: `{}`, pending: []string{"Pause du contrôleur non posée (jeton Woodpecker absent ? --finalize"}},
		{name: "production normal", mode: "production", state: `{}`, absent: []string{"PLATEFORME EN PAUSE", "Pause du contrôleur non posée"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &Config{Env: map[string]string{}}
			r := newFakeInstallRunner()
			r.onKubectl = func(args []string, _ string) (string, string, error) {
				line := strings.Join(args, " ")
				switch {
				case strings.Contains(line, "/api/state"):
					return familyOutput(fmt.Sprintf("{\"status\":\"ok\",\"signature_key\":true,\"woodpecker_token\":true}\n%s\n7200\n60\n13000\n", tc.state))
				case strings.Contains(line, ".data.etat"):
					return familyOutput(tc.mode)
				default:
					return familyOutput(`{"items":[]}`)
				}
			}
			var s StatusSummary
			var w bytes.Buffer
			verifyOperations(t.Context(), cfg, r, &s, &w)
			pending := strings.Join(s.Pending, "\n")
			for _, p := range []struct {
				want []string
				got  string
			}{{tc.pending, pending}, {tc.warning, w.String()}} {
				for _, want := range p.want {
					if strings.Count(p.got, want) != 1 {
						t.Errorf("attendu une fois %q dans %s", want, p.got)
					}
				}
			}
			for _, want := range tc.absent {
				if strings.Contains(pending+w.String(), want) {
					t.Errorf("présent à tort : %s", want)
				}
			}
			if s.ExitCode() != 0 {
				t.Errorf("échec inattendu : %v", s.Failed)
			}
		})
	}
}
