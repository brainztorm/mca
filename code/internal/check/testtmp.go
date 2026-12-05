package check

import (
	"os"
	"path/filepath"
	"time"
)

// staleTestTmpAge : au-delà, un dossier de .local/test-tmp/ est un résidu d'essai (cache de compilation, lint).
const staleTestTmpAge = 7 * 24 * time.Hour

// purgeStaleTestTmp retire les dossiers obsolètes de .local/test-tmp/ et rend leurs noms.
// Les fichiers (carte des tests go-test-map.json) et les dossiers récents sont conservés.
func purgeStaleTestTmp(root string, now time.Time) []string {
	scratch := filepath.Join(root, ".local", "test-tmp")
	entries, err := os.ReadDir(scratch)
	if err != nil {
		return nil
	}
	var removed []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil || now.Sub(info.ModTime()) <= staleTestTmpAge {
			continue
		}
		if os.RemoveAll(filepath.Join(scratch, e.Name())) == nil {
			removed = append(removed, e.Name())
		}
	}
	return removed
}
