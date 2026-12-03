package projects

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRemoveProjectRenovateResumeGuards(t *testing.T) {
	for _, tc := range []struct {
		name, state                     string
		stateUnreadable, resumeRejected bool
		wantResume                      bool
		wantMsg                         string
	}{
		{name: "production", state: "production", wantResume: true, wantMsg: "Renovate réactivé"},
		{name: "pause", state: "pause", wantMsg: "plateforme en pause"},
		{name: "etat vide", wantMsg: "plateforme en pause"},
		{name: "etat en erreur", stateUnreadable: true, wantMsg: "plateforme en pause"},
		{name: "reprise refusee", state: "production", resumeRejected: true, wantResume: true, wantMsg: "Renovate n'a pas pu être réactivé"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var actions []string
			var out bytes.Buffer
			d := &Deps{RunKubectl: func(args ...string) (string, error) {
				cmd := strings.Join(args, " ")
				switch {
				case strings.Contains(cmd, "get configmap mca-plateforme-etat"):
					if tc.stateUnreadable {
						return "", errors.New("etat illisible")
					}
					return tc.state, nil
				case strings.Contains(cmd, `"suspend":true`):
					actions = append(actions, "suspend")
				case strings.Contains(cmd, `"suspend":false`):
					actions = append(actions, "resume")
					if tc.resumeRejected {
						return "", errors.New("patch refusé")
					}
				}
				return "", nil
			}}
			resume, err := d.defaultPauseRenovate(&out)
			if err != nil {
				t.Fatal(err)
			}
			first, second := resume(), resume()
			if first != nil || second != nil {
				t.Errorf("H198 : la reprise ne doit jamais faire échouer l'appelant, obtenu %v puis %v", first, second)
			}
			want := "suspend"
			if tc.wantResume {
				want += ",resume"
			}
			if got := strings.Join(actions, ","); got != want {
				t.Errorf("ordre des écritures : %s, attendu %s", got, want)
			}
			if !strings.Contains(out.String(), tc.wantMsg) {
				t.Errorf("message attendu %q absent de : %s", tc.wantMsg, out.String())
			}
		})
	}
}

func TestWithdrawDeclarationImmediateAndBackedUp(t *testing.T) {
	path := filepath.Join(t.TempDir(), "projects.yaml")
	const original = "version: 1\nprojects:\n  - name: demo-app\n\n# --- recette:demo-vuln ---\n  - name: demo-vuln\n# --- fin recette:demo-vuln ---\n"
	const remaining = "version: 1\nprojects:\n  - name: demo-app\n"
	if err := os.WriteFile(path, []byte(original), 0o640); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	removed, backup, err := ContractWithdrawDeclaration("demo-vuln", path, &out)
	if err != nil {
		t.Fatal(err)
	}
	if !removed {
		t.Fatal("attendu removed=true")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != remaining {
		t.Fatalf("contrat retiré inattendu : %q, %v", data, err)
	}
	if data, err := os.ReadFile(backup); err != nil || string(data) != original {
		t.Fatalf("sauvegarde inattendue : %q, %v", data, err)
	}
}
