package ops

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func TestSetupAndTeardownExplainWhatWillHappen(t *testing.T) {
	for _, tc := range []struct {
		name  string
		run   func([]string, io.Reader, io.Writer, io.Writer) int
		terms []string
	}{
		{"installation", RunSetup, []string{"Homebrew", "Brewfile", "oMLX", "Woodpecker", "Production", "interruption", "CONFIRM_SETUP=1", "/etc/hosts", "1 =", "2 ="}},
		{"désinstallation", RunTeardown, []string{"CONFIRM_DESTROY", "MCA_TEARDOWN_SANS_RESTE", "cp -p", ".avant-mca.", "OMLX_API_KEY_FILE", "mca.secrets.env", "Forgejo", "code 1", "moteur", "kiac"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			if code := tc.run([]string{"--help"}, nil, &out, io.Discard); code != 0 {
				t.Fatalf("aide : code %d", code)
			}
			for _, term := range tc.terms {
				if !strings.Contains(out.String(), term) {
					t.Errorf("information absente : %s", term)
				}
			}
		})
	}
}
