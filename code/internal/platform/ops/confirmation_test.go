package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/creack/pty"
)

func TestConfirmationRequiresTerminal(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "answer")
	if err := os.WriteFile(path, []byte("RESTAURER\n"), 0600); err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	var out bytes.Buffer
	if answer, ok := readConfirmation(file, &out, "Confirmer ? "); ok || answer != "" || out.Len() != 0 {
		t.Errorf("regular file accepted or prompted: %q, %t, %q", answer, ok, out.String())
	}
	master, terminal, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = master.Close() }()
	defer func() { _ = terminal.Close() }()
	if _, err := master.WriteString("RESTAURER\n"); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if answer, ok := readConfirmation(terminal, &out, "Confirmer ? "); !ok || answer != "RESTAURER" || out.String() != "Confirmer ? " {
		t.Fatalf("terminal confirmation: %q, %t, %q", answer, ok, out.String())
	}
}
