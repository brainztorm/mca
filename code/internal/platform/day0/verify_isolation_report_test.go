package day0

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

func TestVerifyIsolationReportsJobOutputAndEveryCause(t *testing.T) {
	f := newVerifyFamilyFixture(t)
	for _, passing := range []bool{false, true} {
		logs := "GATE-WAIT 2\nBLOCKED forgejo\nBLOCKED woodpecker\n"
		if passing {
			logs += "BLOCKED apiserver\nBLOCKED argocd\nREACHABLE controller-health\nNO-TOKEN\n"
		}
		f.runner.fn = func(tool string, args ...string) (string, string, error) {
			if slices.Contains(args, "logs") {
				return familyOutput(logs)
			}
			return f.run(tool, args...)
		}
		var out, diag bytes.Buffer
		if got := verifyNetworkIsolation(t.Context(), f.cfg, f.runner, &out, &diag); got != passing {
			t.Fatalf("verdict %v, attendu %v", got, passing)
		}
		for _, line := range strings.Split(strings.TrimSuffix(logs, "\n"), "\n") {
			if !strings.Contains(out.String(), "  "+line+"\n") {
				t.Errorf("H117 : ligne absente : %s", line)
			}
		}
		if passing {
			if diag.Len() != 0 {
				t.Errorf("avertissement : %s", &diag)
			}
			continue
		}
		for _, cause := range []string{"le worker atteint apiserver (NetworkPolicy non appliquée ?)", "le worker atteint argocd (NetworkPolicy non appliquée ?)", "le worker n'atteint pas le contrôleur (nécessaire pour ses rapports)", "un token de ServiceAccount est monté"} {
			if !strings.Contains(diag.String(), cause) {
				t.Errorf("H118 : cause absente : %s", cause)
			}
		}
	}
}
