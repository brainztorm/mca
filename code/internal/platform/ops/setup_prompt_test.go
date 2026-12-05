package ops

import (
	"bytes"
	"io"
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
	t.Parallel()
	for _, mode := range []string{"protected", "open", "pipe"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			f := setupMacFixture(t)
			root := f.root
			if err := os.Remove(f.env["OMLX_API_KEY_FILE"]); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			f.env["CONFIRM_SETUP"] = ""
			f.env["SERVICE_MODE"] = mode
			if err := os.MkdirAll(filepath.Join(root, "model-base"), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "model-base", "settings.json"), []byte("{}"), 0600); err != nil {
				t.Fatal(err)
			}
			f.tools["curl"] = func(call Command) error {
				args := strings.Join(call.Args, " ")
				if strings.Contains(args, "https://") {
					return nil
				}
				if !strings.Contains(args, "-K -") || mode == "open" {
					return commandOutput("200")(call)
				}
				data, err := io.ReadAll(call.Stdin)
				if err != nil {
					return err
				}
				if strings.Contains(string(data), "example-mca-token") {
					return commandOutput("200")(call)
				}
				return commandOutput("403")(call)
			}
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
				f.runSetup([]string{"--platform", "mac-kiac"}, nil, w, w)
			} else {
				f.runSetup([]string{"--platform", "mac-kiac"}, tty, w, w)
			}
			printed := w.buffer.String()
			path := f.env["OMLX_API_KEY_FILE"]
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
