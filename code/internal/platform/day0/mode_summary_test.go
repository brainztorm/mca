package day0

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func TestDay0TrimPrintsMeasuredSummaryAndDefaultCredentialReminder(t *testing.T) {
	for _, mode := range []string{"defaults", "custom", "failed"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			env := map[string]string{"MCA_PLATFORM_DIR": root, "HOME": root, "MCA_DEMARRAGE_EN_COURS": "1"}
			if mode == "custom" {
				env["FORGEJO_ADMIN_PASSWORD"] = "fixture"
				env["SONAR_ADMIN_PASSWORD"] = "fixture"
			}
			r := &fakeOpsRunner{fn: func(name string, args ...string) (string, string, error) {
				line := strings.Join(args, " ")
				switch {
				case strings.Contains(line, "get nodes"):
					return "test-node", "", nil
				case strings.Contains(line, "debug node"):
					if mode == "failed" {
						return "", "fixture", errors.New("trim failed")
					}
					return "/host: bytes trimmed", "", nil
				case name == "df":
					return "fs total used available\nfixture 0 0 2000000", "", nil
				}
				return "", "", nil
			}}
			var out bytes.Buffer
			rc := RunDay0Context(context.Background(), []string{"--trim-nodes"}, env, r, nil, &out, &out)
			_, summary, found := strings.Cut(out.String(), "=== Résumé ===")
			if !found {
				t.Errorf("résumé final absent")
			}
			for _, want := range []string{"INSTALLÉ", "CONFIGURÉ", "TESTÉ", "http://forgejo.mca.local", "http://woodpecker.mca.local", "http://sonarqube.mca.local", "Non testé", "promotion et rollback", "concurrence"} {
				if !strings.Contains(summary, want) {
					t.Errorf("absent du résumé : %s", want)
				}
			}
			if mode == "failed" {
				if rc != 1 || !strings.Contains(summary, "fstrim en échec") {
					t.Error("échec absent")
				}
			} else if rc != 0 || !strings.Contains(summary, "2 Go → 2 Go") {
				t.Error("espace libre absent")
			}
			if strings.Contains(summary, "PAR DÉFAUT") != (mode != "custom") {
				t.Error("rappel des identifiants par défaut incorrect")
			}
		})
	}
}
