package day0

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

func TestVerifyExplainsItsVerdictAndEachFailure(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(fmt.Sprintf("failure=%t", fail), func(t *testing.T) {
			f := newVerifyFamilyFixture(t)
			if fail {
				f.neighbor = true
				f.npmDown = true
				f.drift = "pod"
			}
			rc, result := f.verify()
			if !strings.Contains(result, "ne pas lire « installé » comme « validé de bout en bout »") {
				t.Error("titre du résumé incomplet")
			}
			if fail {
				if rc != 1 {
					t.Errorf("code %d", rc)
				}
				for _, expected := range []string{"À faire : mca-platform day0 --platforms-check", "À faire : mca-platform offline-images && mca-platform day0 --reinstall-infra-repo", "Reconstruisez le cache d'images", "À faire : Consultez le détail de ce contrôle dans le journal de vérification."} {
					if !strings.Contains(result, expected) {
						t.Errorf("action ou précision absente : %s", expected)
					}
				}
				if strings.Contains(result, "ÉCHECS / NON CONCLUANT") {
					t.Error("échecs répétés entre le résumé et le verdict")
				}
			} else {
				if rc != 0 {
					t.Errorf("code %d", rc)
				}
				if !regexp.MustCompile(`VERDICT : (TOUT FONCTIONNE|CONTRÔLES RÉUSSIS AVEC RÉSERVES) — [0-9]+ contrôles réussis, aucun échec`).MatchString(result) {
					t.Error("nombre de réussites absent du verdict")
				}
				if !strings.Contains(result, "conformes au code ("+f.controllerRef+")") {
					t.Error("référence de l’image du contrôleur absente du succès")
				}
			}
		})
	}
}
