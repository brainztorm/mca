package ops

import (
	"bytes"
	"strings"
	"testing"
)

func TestDestroyWarnsBeforeConfirmation(t *testing.T) {
	t.Parallel()
	f := newOperationFixture(t)
	f.env["CLUSTER_NAME"] = "mca-example"
	var out bytes.Buffer
	rc := f.runDay0([]string{"--destroy", "--platform", "mac-kiac"}, f.environment(), nil, &out, &out)
	warning, refusal, found := strings.Cut(out.String(), "pas de terminal")
	if rc != 1 || !found || !strings.Contains(refusal, "Rien n'a été fait") {
		t.Fatalf("expected refusal without terminal: %d %q", rc, out.String())
	}
	for _, want := range []string{"mca-example", "SUPPRIMÉ", "dépôts Forgejo", "PR", "issues", "historique des pipelines", "analyses SonarQube", "productions", "Sauvegarde conseillée"} {
		if !strings.Contains(warning, want) {
			t.Errorf("missing %q before confirmation in %q", want, warning)
		}
	}
}
