package ops

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunSetupLinuxCheckWritesVerdictOnStdout(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MCA_PLATFORM_DIR", dir)
	t.Setenv("HOME", dir)
	t.Setenv("PATH", dir)
	t.Setenv("KUBECONFIG", filepath.Join(dir, "kubeconfig"))
	t.Setenv("MCA_STATE_FILE", filepath.Join(dir, "etat.json"))

	var out, errBuf bytes.Buffer
	rc := RunSetup([]string{"--platform", "linux-k3s", "--check"}, strings.NewReader(""), &out, &errBuf)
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
