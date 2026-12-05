package ops

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunSetupLinuxCheckWritesVerdictOnStdout(t *testing.T) {
	t.Parallel()
	f := newOperationFixture(t)
	f.tools[f.env["MCA_PLATEFORME_SCRIPT"]] = commandOutput(`{"etat":"aucun-cluster"}`)
	var out, errBuf bytes.Buffer
	rc := f.runSetup([]string{"--platform", "linux-k3s", "--check"}, strings.NewReader(""), &out, &errBuf)
	if rc != 1 {
		t.Fatalf("attendu code 1 (NO-GO) sur répertoire vide, obtenu %d\nstdout=%s\nstderr=%s", rc, out.String(), errBuf.String())
	}
	if !strings.Contains(out.String(), "config/projects.yaml introuvable") {
		t.Fatal("le contrôle doit constater le contrat manquant dans le dossier vide du test")
	}
	var verdicts []string
	for _, line := range strings.Split(out.String(), "\n") {
		if strings.HasPrefix(line, "GO :") || strings.HasPrefix(line, "NO-GO :") {
			verdicts = append(verdicts, line)
		}
	}
	if len(verdicts) != 1 || !strings.HasPrefix(verdicts[0], "NO-GO :") {
		t.Fatalf("attendu exactement une ligne 'NO-GO :' sur stdout, obtenu %v\nstdout=%s\nstderr=%s", verdicts, out.String(), errBuf.String())
	}
}
