package ops

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOfflineRegeneratesOnlyAnExistingEmptyNPMLock(t *testing.T) {
	for _, present := range []bool{false, true} {
		root := t.TempDir()
		t.Setenv("PATH", root)
		t.Setenv("HOME", root)
		demo := filepath.Join(root, "code", "demo-app")
		if err := os.MkdirAll(demo, 0700); err != nil {
			t.Fatal(err)
		}
		lock := filepath.Join(demo, "package-lock.json")
		if present {
			if err := os.WriteFile(lock, nil, 0600); err != nil {
				t.Fatal(err)
			}
		}
		teardownTool(t, root, "npm", `[ "$*" = "install --package-lock-only --ignore-scripts --no-audit --no-fund" ] || exit 1
printf '{}' > package-lock.json`)
		err := buildResourcesArchive(root, "unused", filepath.Join(root, "assets.tar.gz"), io.Discard, io.Discard)
		raw, readErr := os.ReadFile(lock)
		if present && (string(raw) != "{}" || err == nil || !strings.Contains(err.Error(), "invalide")) {
			t.Errorf("verrou vide non régénéré puis validé : %s, %v", raw, err)
		}
		if !present && (!os.IsNotExist(readErr) || err == nil) {
			t.Error("verrou absent créé")
		}
	}
}

func TestOfflineReportsBuilderAlreadyReleased(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PATH", root)
	teardownTool(t, root, "container", "exit 1")
	for _, tc := range []struct {
		remove bool
		want   string
	}{{false, "builder déjà arrêté"}, {true, "builder déjà absent"}} {
		var out bytes.Buffer
		releaseContainerBuilder("mac-kiac", tc.remove, &out)
		if !strings.Contains(out.String(), tc.want) {
			t.Errorf("constat absent : %s", tc.want)
		}
	}
}
