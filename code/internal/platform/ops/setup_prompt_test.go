package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/creack/pty"
)

type setupPromptWriter struct {
	buffer   bytes.Buffer
	terminal *os.File
}

func (w *setupPromptWriter) Write(data []byte) (int, error) {
	s := string(data)
	if strings.Contains(s, "Clé oMLX (saisie masquée)") {
		time.AfterFunc(50*time.Millisecond, func() { _, _ = w.terminal.WriteString("example-mca-token\n") })
	}
	if strings.Contains(s, "Installer ? [o/N]") {
		_, _ = w.terminal.WriteString("n\n")
	}
	return w.buffer.Write(data)
}
func TestSetupAcceptsOperatorKeyOnlyAfterCheckingAuthentication(t *testing.T) {
	for _, mode := range []string{"protected", "open", "pipe"} {
		t.Run(mode, func(t *testing.T) {
			root := setupMacFixture(t)
			if err := os.Remove(os.Getenv("OMLX_API_KEY_FILE")); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			t.Setenv("CONFIRM_SETUP", "")
			t.Setenv("SERVICE_MODE", mode)
			if err := os.MkdirAll(filepath.Join(root, "model-base"), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "model-base", "settings.json"), []byte("{}"), 0600); err != nil {
				t.Fatal(err)
			}
			teardownTool(t, root, "curl", `case "$*" in *https://*) exit 0;; *"-K -"*) read -r h; case "$h" in *example-mca-token*) echo 200;; *) if [ "$SERVICE_MODE" = open ]; then echo 200; else echo 403; fi;; esac;; *) echo 200;; esac`)
			master, tty, err := pty.Open()
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = master.Close() }()
			defer func() { _ = tty.Close() }()
			abort := time.AfterFunc(8*time.Second, func() { _ = master.Close() })
			defer abort.Stop()
			w := &setupPromptWriter{terminal: master}
			if mode == "pipe" {
				RunSetup([]string{"--platform", "mac-kiac"}, nil, w, w)
			} else {
				RunSetup([]string{"--platform", "mac-kiac"}, tty, w, w)
			}
			printed := w.buffer.String()
			path := os.Getenv("OMLX_API_KEY_FILE")
			st, err := os.Stat(path)
			if strings.Contains(printed, "example-mca-token") {
				t.Fatal("clé dans la sortie")
			}
			if mode == "protected" {
				raw, _ := os.ReadFile(path)
				if err != nil || st.Mode().Perm() != 0600 || string(raw) != "example-mca-token" || !strings.Contains(printed, "Installer ? [o/N]") {
					t.Fatalf("clé opérateur ou confirmation absente : %s", printed)
				}
			} else if !os.IsNotExist(err) || strings.Contains(printed, "Installer ? [o/N]") {
				t.Error("clé non authentifiée enregistrée ou installation proposée")
			}
			if mode == "open" && strings.Count(printed, "Clé oMLX (saisie masquée)") != 3 {
				t.Error("les trois essais de vérification manquent")
			}
		})
	}
}
