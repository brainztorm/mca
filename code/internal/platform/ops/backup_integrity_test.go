package ops

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestDumpRejectsCorruptRepositoryEntry(t *testing.T) {
	t.Parallel()
	var archive bytes.Buffer
	writer := zip.NewWriter(&archive)
	for _, name := range []string{"forgejo-db.sql", "repos/team/service.git/HEAD"} {
		entry, err := writer.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte("fixture for " + name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	data := archive.Bytes()
	offset := bytes.Index(data, []byte("fixture for repos/"))
	if offset < 0 {
		t.Fatal("fixture payload missing")
	}
	data[offset] ^= 1
	path := filepath.Join(t.TempDir(), "dump.zip")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := inspectDumpZip(path); !errors.Is(err, zip.ErrChecksum) {
		t.Fatalf("damaged repository accepted or misdiagnosed: %v", err)
	}
}
