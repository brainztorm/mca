package ops

import (
	"bytes"
	"crypto/sha1"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupChecksAndResumesVerifiedDownloads(t *testing.T) {
	for _, mode := range []string{"check", "install", "corrupt", "invalid"} {
		t.Run(mode, func(t *testing.T) {
			root := setupMacFixture(t)
			list := fmt.Sprintf("payload 4 sha256:%x https://fixture.invalid/payload\ngitfile 4 git:%x https://fixture.invalid/git\n", sha256.Sum256([]byte("good")), sha1.Sum([]byte("blob 4\x00good")))
			if mode == "invalid" {
				list = "incomplete line\n"
			}
			if err := os.WriteFile(os.Getenv("MCA_DOWNLOADS_LIST"), []byte(list), 0600); err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(root, "downloads")
			t.Setenv("MCA_DOWNLOADS_DIR", dir)
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "payload"), []byte("oops"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "gitfile.part"), []byte("go"), 0600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("DOWNLOAD_MODE", mode)
			teardownTool(t, root, "curl", `case "$*" in *fixture.invalid*)
 printf '%s\n' "$*" >> "$HOME/download.log"
 while [ "$1" != -o ]; do shift; done; shift
 if [ "$DOWNLOAD_MODE" = corrupt ]; then printf xxxx > "$1"; else printf good > "$1"; fi;;
 *https://*) exit 0;; *) exec "$HOME/omlx-probe" "$@";; esac`)
			t.Setenv("CONFIRM_SETUP", "1")
			t.Setenv("MCA_SCRIPT1", filepath.Join(root, "later"))
			teardownTool(t, root, "later", ": > \"$HOME/later-was-run\"; exit 1")
			var out bytes.Buffer
			args := []string{"--platform", "mac-kiac"}
			if mode == "check" || mode == "invalid" {
				args = append(args, "--check")
			}
			code := RunSetup(args, nil, &out, &out)
			calls, _ := os.ReadFile(filepath.Join(root, "download.log"))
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
				if len(q) != 1 || strings.Count(string(calls), "-C -") != 2 {
					t.Errorf("reprise ou quarantaine absente : %s", calls)
				}
			case "corrupt":
				if code != 1 || strings.Count(string(calls), "fixture.invalid") != 2 || !strings.Contains(out.String(), "empreinte") {
					t.Errorf("téléchargement corrompu : %s", &out)
				}
				if _, err := os.Stat(filepath.Join(root, "later-was-run")); !os.IsNotExist(err) {
					t.Error("cache lancé après empreinte fausse")
				}
			}
		})
	}
}
