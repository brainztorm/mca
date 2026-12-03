package day0

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestVerifyRenovateReportsWitnessAndDatabase(t *testing.T) {
	for _, tc := range []struct{ name, witness, clock, tested, pending, failed, warning, absent string }{
		{name: "no witness", witness: "null", clock: "36000", absent: "témoin du contrôleur pas encore observé"},
		{name: "no database or date", witness: `{}`, clock: "36000", pending: "état de sa base de failles inconnu", absent: "sans date"},
		{name: "current", witness: `{"osv_db":{"status":"current","published":26000,"installed":0,"version":"v5"}}`, clock: "36000", tested: "version v5 (âge 2 h ; seuil d'alerte 12 h)"},
		{name: "updated", witness: `{"osv_db":{"status":"updated","installed":0,"alert_hours":0}}`, clock: "36000", tested: "version aucune (âge 10 h ; seuil d'alerte 0 h)"},
		{name: "kept", witness: `{"osv_db":{"status":"kept","installed":26000,"version":"v3","reason":"offline\nfixture"}}`, clock: "36000", tested: "base de failles utilisable, version v3 (âge 2 h ; seuil d'alerte 12 h ; gardée : offline fixture)", warning: "base de failles gardée sans mise à jour, version v3 (âge 2 h ; seuil d'alerte 12 h) : offline fixture"},
		{name: "no clock", witness: `{"checked":35000,"osv_db":{"status":"current","published":0}}`, tested: "âge ? h", absent: "horloge du contrôleur illisible"},
		{name: "absent", witness: `{"osv_db":{"status":"absent","reason":"indisponible"}}`, clock: "36000", pending: "aucune base de failles gardée (indisponible) : Renovate télécharge lui-même"},
		{name: "stale", witness: `{"checked":1,"osv_db":{"status":"current","version":"masquée"}}`, clock: "36000", failed: "la boucle du contrôleur est peut-être bloquée ; relancez dans une minute", absent: "masquée"},
		{name: "alert stale-db", witness: `{"alert":true,"detail":"périmée","last_status":"stale-db","last_success":300,"window_minutes":15,"osv_db":{"status":"absent"}}`, clock: "36000", failed: "aucun passage réussi depuis plus de 15 min (dernier : il y a 595 min)", absent: "aucune base"},
		{name: "alert recent", witness: `{"alert":true,"last_success":35880,"window_minutes":15}`, clock: "36000", failed: "dernier passage réussi il y a 2 min (seuil d'alerte : 15 min)", pending: "état de sa base de failles inconnu"},
		{name: "alert no success", witness: `{"alert":true}`, clock: "36000", failed: "aucun passage réussi retrouvé parmi les Jobs conservés (seuil d'alerte : ? min)"},
		{name: "alert no clock", witness: `{"alert":true,"last_success":35880,"window_minutes":15}`, failed: "heure du dernier passage réussi indisponible (seuil d'alerte : 15 min)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &Config{Env: map[string]string{"VERIFY_ATTENTE_TEMOIN_SECONDES": "0"}}
			r := newFakeInstallRunner()
			r.onKubectl = func(args []string, _ string) (string, string, error) {
				if strings.Contains(strings.Join(args, " "), "/api/state") {
					return familyOutput(fmt.Sprintf("{\"status\":\"ok\",\"signature_key\":true,\"woodpecker_token\":true}\n{\"renovate\":%s}\n7200\n60\n%s\n", tc.witness, tc.clock))
				}
				return familyOutput(`{"items":[]}`)
			}
			var s StatusSummary
			var w bytes.Buffer
			verifyOperations(t.Context(), cfg, r, &s, &w)
			for _, p := range []struct{ want, got string }{{tc.tested, strings.Join(s.Tested, "\n")}, {tc.pending, strings.Join(s.Pending, "\n")}, {tc.failed, strings.Join(s.Failed, "\n")}, {tc.warning, w.String()}} {
				if p.want != "" && !strings.Contains(p.got, p.want) {
					t.Errorf("manque %q dans %s", p.want, p.got)
				}
			}
			if tc.failed == "" && s.ExitCode() != 0 {
				t.Errorf("échec inattendu : %v", s.Failed)
			}
			if tc.absent != "" && strings.Contains(fmt.Sprint(s)+w.String(), tc.absent) {
				t.Errorf("présent à tort : %s", tc.absent)
			}
		})
	}
}
