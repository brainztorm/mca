package ops

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRestoreDateMatchesUnzip(t *testing.T) {
	loc, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	old := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = old })
	t.Setenv("TZ", loc.String())
	for _, extended := range []bool{false, true} {
		dir := t.TempDir()
		sql := filepath.Join(dir, "forgejo-db.sql")
		if err := os.WriteFile(sql, []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
		stamp := time.Date(2025, 7, 2, 12, 10, 0, 0, time.UTC)
		if err := os.Chtimes(sql, stamp, stamp); err != nil {
			t.Fatal(err)
		}
		args := []string{"-q"}
		want := "02/07/2025 à 14:10"
		if !extended {
			args = append(args, "-X")
			want = "02/07/2025 à 12:10"
		}
		path := filepath.Join(dir, "dump.zip")
		cmd := exec.Command("zip", append(args, path, "forgejo-db.sql")...)
		cmd.Dir = dir
		cmd.Env = append(cmd.Environ(), "TZ=UTC")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("zip: %v, %s", err, out)
		}
		list, err := exec.Command("unzip", "-l", path).Output()
		if err != nil || !strings.Contains(string(list), want[len(want)-5:]+"   forgejo-db.sql") {
			t.Fatalf("reference date: %v, %s", err, list)
		}
		info, err := inspectDumpZip(path)
		if err != nil || info.DumpDate != want {
			t.Fatalf("extended=%t, want %s, got %+v (%v)", extended, want, info, err)
		}
	}
}
