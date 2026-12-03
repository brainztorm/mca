package day0

import (
	"bytes"
	"strings"
	"testing"
)

func TestVerifyIncludesDiskThresholdsAndPurgeableCapacity(t *testing.T) {
	for _, tc := range []struct {
		name, free, finder string
		low                bool
	}{
		{"low", "20000000", "35", true}, {"healthy", "60000000", "62", false}, {"purgeable", "60000000", "90", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &Config{Env: map[string]string{"CONTAINER_DATA_DIR": t.TempDir(), "MAC_FREE_WARN_GB": "50", "PHANTOM_WARN_GB": "7"}}
			r := &fakeOpsRunner{fn: func(name string, args ...string) (string, string, error) {
				switch name {
				case "df":
					return familyOutput("fs total used available\nfixture 0 0 " + tc.free)
				case "osascript":
					return familyOutput(tc.finder)
				case "kubectl":
					if strings.Contains(strings.Join(args, " "), "get nodes") {
						return familyOutput("test-node")
					}
				case "tmutil":
					return familyOutput("com.apple.TimeMachine.2026-11-02-112233.local")
				}
				return familyOutput("")
			}}
			var s StatusSummary
			var w bytes.Buffer
			verifyVMDisks(t.Context(), cfg, r, &s, &w)
			result := strings.Join(s.Tested, "\n") + w.String()
			if !strings.Contains(result, "(≤ 7 Go)") {
				t.Error("seuil du disque VM absent")
			}
			switch {
			case tc.low:
				for _, want := range []string{"20 Go (macOS en affiche 35 : il y ajoute 15 Go « purgeables »", "(< 50 Go)", "1 instantané(s)", "2026-11-02-112233"} {
					if !strings.Contains(w.String(), want) {
						t.Errorf("avertissement incomplet : %q absent de %s", want, w.String())
					}
				}
			case tc.name == "healthy":
				if strings.Contains(result, "purgeables") {
					t.Error("un Go d’écart ne doit pas être annoncé")
				}
			default:
				if !strings.Contains(result, "61 Go (macOS en affiche 90 : il y ajoute 29 Go « purgeables »") {
					t.Errorf("capacité absente : %s", result)
				}
			}
		})
	}
}
