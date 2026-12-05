package ops

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupCheckListsThirteenStepsAndActionsInOrder(t *testing.T) {
	t.Parallel()
	for _, state := range []string{"aucun-cluster", "production"} {
		t.Run(state, func(t *testing.T) {
			t.Parallel()
			f := setupMacFixture(t)
			root := f.root
			f.tools[f.env["MCA_PLATEFORME_SCRIPT"]] = commandOutput(fmt.Sprintf(`{"etat":%q}`, state))
			var out bytes.Buffer
			rc := f.runSetup([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out)
			wantRC := 0
			if state == "test" {
				wantRC = 1
				if !strings.Contains(out.String(), "installation refusée pendant un test Python") {
					t.Error("motif de refus absent")
				}
			}
			if rc != wantRC {
				t.Fatalf("rc=%d %s", rc, &out)
			}
			lines := strings.Split(out.String(), "\n")
			idx := 0
			for n, label := range []string{"Homebrew", "Outils", "Moteur", "Console", "Téléchargements", "oMLX", "Adresse", "Cache", "Plateforme", "Jeton", "Plateforme", "Verdict", "Pause"} {
				want := fmt.Sprintf("%d/13 %s", n+1, label)
				for idx < len(lines) && !strings.Contains(lines[idx], want) {
					idx++
				}
				if idx == len(lines) {
					t.Fatalf("étape absente ou désordonnée : %s\n%s", want, &out)
				}
				if !strings.Contains(lines[idx], "prêt") && !strings.Contains(lines[idx], "à faire") {
					t.Errorf("état absent de %q", lines[idx])
				}
				idx++
			}
			for _, cmd := range []string{"--finalize", "--verify", "offline", "Woodpecker"} {
				if !strings.Contains(out.String(), cmd) {
					t.Errorf("geste absent : %s", cmd)
				}
			}
			if state == "production" && !strings.Contains(out.String(), "mises à jour de sécurité continuent") || state == "test" && !strings.Contains(out.String(), "test n'est pas interrompu") {
				t.Error("conséquence de l’état gardé absente")
			}
			if _, err := os.Stat(filepath.Join(root, ".zprofile")); !os.IsNotExist(err) {
				t.Error("essai à blanc a modifié le profil")
			}
		})
	}
}
