package check

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPurgeStaleTestTmpRemovesOnlyOldDirectories(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	scratch := filepath.Join(root, ".local", "test-tmp")
	now := time.Now()
	old := now.Add(-staleTestTmpAge - time.Hour)
	mkdir := func(name string, mtime time.Time) string {
		t.Helper()
		dir := filepath.Join(scratch, name)
		if err := os.MkdirAll(filepath.Join(dir, "ab"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "ab", "objet"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(dir, mtime, mtime); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	stale := mkdir("mca-256-go-build", old)
	recent := mkdir("essai-en-cours", now.Add(-time.Hour))
	testMap := filepath.Join(scratch, "go-test-map.json")
	if err := os.WriteFile(testMap, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(testMap, old, old); err != nil {
		t.Fatal(err)
	}

	removed := purgeStaleTestTmp(root, now)

	if len(removed) != 1 || removed[0] != "mca-256-go-build" {
		t.Fatalf("dossiers purgés = %v, attendu [mca-256-go-build]", removed)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("le dossier obsolète doit être retiré : %v", err)
	}
	for _, kept := range []string{recent, testMap} {
		if _, err := os.Stat(kept); err != nil {
			t.Fatalf("%s doit être conservé : %v", kept, err)
		}
	}
	if removed := purgeStaleTestTmp(filepath.Join(root, "absent"), now); len(removed) != 0 {
		t.Fatalf("sans dossier temporaire, rien à purger : %v", removed)
	}
}
