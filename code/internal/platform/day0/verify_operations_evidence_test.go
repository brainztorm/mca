package day0

import (
	"io"
	"strings"
	"testing"
)

func TestVerifyShowsProbeStagesAndControllerEvidence(t *testing.T) {
	f := newVerifyFamilyFixture(t)
	_, report := f.verify()
	for _, want := range []string{"Registre : push puis pull réel depuis chaque nœud", "Isolation réseau d'un worker (test d'un worker « compromis »)"} {
		if !strings.Contains(report, want) {
			t.Errorf("étape absente : %s", want)
		}
	}
	r := newFakeInstallRunner()
	r.onKubectl = func(args []string, _ string) (string, string, error) {
		line := strings.Join(args, " ")
		switch {
		case strings.Contains(line, "get jobs"):
			return familyOutput("unreadable")
		case strings.Contains(line, "/api/state"):
			return familyOutput("{\"status\":\"degraded\",\"woodpecker_token\":false}\n{\"halted\":{\"demo\":\"incident sur la promotion\"}}\n7200\n60\n1000")
		case strings.Contains(line, ".data.etat"):
			return familyOutput("production")
		default:
			return familyOutput("{}")
		}
	}
	var s StatusSummary
	verifyOperations(t.Context(), &Config{}, r, &s, io.Discard)
	if !strings.Contains(strings.Join(s.Pending, "\n"), "aucune exécution encore") {
		t.Error("dernier Job inexploitable non signalé")
	}
	failed := strings.Join(s.Failed, "\n")
	for _, want := range []string{"degraded signature_key=null woodpecker_token=false", "suspendues) : incident sur la promotion ; voir --resume-project"} {
		if !strings.Contains(failed, want) {
			t.Errorf("preuve manquante %s dans %s", want, failed)
		}
	}
}
