package day0

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Fabrique une petite archive avec un manifeste et une configuration de même architecture.
func cacheArchive(t *testing.T, srcHash, arch string) ([]byte, string) {
	t.Helper()
	cfg := fmt.Sprintf(`{"os":"linux","architecture":%q,"config":{"Labels":{"org.mca.src-hash":%q}}}`, arch, srcHash)
	cfgHash := fmt.Sprintf("%x", sha256.Sum256([]byte(cfg)))
	manifest := fmt.Sprintf(`{"schemaVersion":2,"config":{"digest":"sha256:%s"}}`, cfgHash)
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(manifest)))
	index := fmt.Sprintf(`{"schemaVersion":2,"manifests":[{"digest":"sha256:%s","platform":{"os":"linux","architecture":%q}}]}`, hash, arch)
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, member := range [][2]string{{"index.json", index}, {"blobs/sha256/" + hash, manifest}, {"blobs/sha256/" + cfgHash, cfg}} {
		if err := tw.WriteHeader(&tar.Header{Name: member[0], Mode: 0600, Size: int64(len(member[1]))}); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(tw, member[1]); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes(), "sha256:" + hash
}

func TestGovernanceAlignLocalCache(t *testing.T) {
	archive, digest := cacheArchive(t, "", "arm64")
	for _, tc := range []struct {
		name     string
		valid    bool
		existing string
	}{
		{"verified", true, ""}, {"checksum-mismatch", false, ""}, {"conflict", true, "previous archive"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src, dst := t.TempDir(), t.TempDir()
			cache := filepath.Join(src, ".local", "offline-images")
			if err := os.MkdirAll(cache, 0700); err != nil {
				t.Fatal(err)
			}
			sum := fmt.Sprintf("%x", sha256.Sum256(archive))
			if !tc.valid {
				sum = strings.Repeat("0", 64)
			}
			files := map[string][]byte{
				"local.tar": archive, "extra.tar": archive,
				"images.txt": []byte("docker.io/local/example:src-1\tlocal.tar\t" + digest + "\n"),
				"SHA256SUMS": []byte(sum + "  ./local.tar\n"),
			}
			for name, data := range files {
				if err := os.WriteFile(filepath.Join(cache, name), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			destFile := filepath.Join(dst, "local.tar")
			if tc.existing != "" {
				if err := os.WriteFile(destFile, []byte(tc.existing), 0600); err != nil {
					t.Fatal(err)
				}
			}
			alignErr := alignCacheFrom(src, dst, "arm64", io.Discard)
			data, err := os.ReadFile(destFile)
			switch {
			case tc.existing != "":
				if string(data) != tc.existing || alignErr == nil {
					t.Fatalf("archive remplacée ou conflit accepté : %v", alignErr)
				}
			case !tc.valid:
				if !os.IsNotExist(err) || alignErr == nil {
					t.Fatalf("somme invalide acceptée : %v", alignErr)
				}
			default:
				if alignErr != nil || err != nil || !bytes.Equal(data, archive) {
					t.Fatalf("archive attendue : alignErr=%v err=%v", alignErr, err)
				}
			}
			entries, err := os.ReadDir(dst)
			if err != nil {
				t.Fatal(err)
			}
			for _, entry := range entries {
				if entry.Name() != "local.tar" {
					t.Errorf("entrée hors manifeste copiée : %s", entry.Name())
				}
			}
		})
	}
}
