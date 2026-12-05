package ops

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestSetupChecksAndResumesVerifiedDownloads(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"check", "install", "corrupt", "invalid"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			f := setupMacFixture(t)
			root := f.root
			list := fmt.Sprintf("payload 4 sha256:%x https://fixture.invalid/payload\ngitfile 4 git:%x https://fixture.invalid/git\n", sha256.Sum256([]byte("good")), sha1.Sum([]byte("blob 4\x00good")))
			if mode == "invalid" {
				list = "incomplete line\n"
			}
			if err := os.WriteFile(f.env["MCA_DOWNLOADS_LIST"], []byte(list), 0600); err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(root, "downloads")
			f.env["MCA_DOWNLOADS_DIR"] = dir
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "payload"), []byte("oops"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "gitfile.part"), []byte("go"), 0600); err != nil {
				t.Fatal(err)
			}
			var logged strings.Builder
			f.tools["curl"] = func(call Command) error {
				args := strings.Join(call.Args, " ")
				if !strings.Contains(args, "fixture.invalid") {
					return f.curl(call)
				}
				logged.WriteString(args + "\n")
				i := slices.Index(call.Args, "-o")
				if i < 0 || i+1 == len(call.Args) {
					t.Fatalf("destination absente : %s", args)
				}
				payload := "good"
				if mode == "corrupt" {
					payload = "xxxx"
				}
				return os.WriteFile(call.Args[i+1], []byte(payload), 0o600)
			}
			f.env["CONFIRM_SETUP"] = "1"
			f.env["MCA_SCRIPT1"] = filepath.Join(root, "later")
			f.tools[f.env["MCA_SCRIPT1"]] = func(Command) error {
				writeOfflineTestFile(t, filepath.Join(root, "later-was-run"), "")
				return commandFailure(1)
			}
			var out bytes.Buffer
			args := []string{"--platform", "mac-kiac"}
			if mode == "check" || mode == "invalid" {
				args = append(args, "--check")
			}
			code := f.runSetup(args, nil, &out, &out)
			calls := logged.String()
			switch mode {
			case "invalid":
				if code != 1 || !strings.Contains(out.String(), "quatre champs") {
					t.Errorf("liste invalide acceptée : %s", &out)
				}
			case "check":
				if code != 0 || !strings.Contains(out.String(), "2 fichier(s)") || len(calls) != 0 {
					t.Errorf("inventaire sans téléchargement : %s", &out)
				}
			case "install":
				for _, f := range []string{"payload", "gitfile"} {
					b, _ := os.ReadFile(filepath.Join(dir, f))
					if string(b) != "good" {
						t.Errorf("%s non restauré", f)
					}
				}
				q, _ := filepath.Glob(filepath.Join(dir, ".rejetes/payload.*"))
				if len(q) != 1 || strings.Count(calls, "-C -") != 2 {
					t.Errorf("reprise ou quarantaine absente : %s", calls)
				}
			case "corrupt":
				if code != 1 || strings.Count(calls, "fixture.invalid") != 2 || !strings.Contains(out.String(), "empreinte") {
					t.Errorf("téléchargement corrompu : %s", &out)
				}
				if _, err := os.Stat(filepath.Join(root, "later-was-run")); !os.IsNotExist(err) {
					t.Error("cache lancé après empreinte fausse")
				}
			}
		})
	}
}
