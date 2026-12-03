package osvrefresh

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEncodeSpacedJSONMatchesContractFormat(t *testing.T) {
	checked := int64(1700000000)
	ver := "1-2026112710"
	rec := LogRecord{
		AlertHours:       12,
		CheckMinutes:     0,
		Checked:          &checked,
		Installed:        &checked,
		Latest:           &ver,
		Previous:         nil,
		Published:        nil,
		Reason:           "échec: a,b",
		RenovateDownload: false,
		Status:           "updated",
		Version:          &ver,
	}
	got, err := encodeSpacedJSON(rec)
	if err != nil {
		t.Fatalf("encodeSpacedJSON: %v", err)
	}
	want := `{"alert_hours": 12, "check_minutes": 0, "checked": 1700000000, "installed": 1700000000, "latest": "1-2026112710", "previous": null, "published": null, "reason": "échec: a,b", "renovate_download": false, "status": "updated", "version": "1-2026112710"}`
	if got != want {
		t.Fatalf("encodeSpacedJSON mismatch:\n got: %s\nwant: %s", got, want)
	}
}

func TestQuoteDisplay(t *testing.T) {
	if got := quoteDisplay("abc"); got != "'abc'" {
		t.Fatalf("got %s", got)
	}
	if got := quoteDisplay("it's"); got != `"it's"` {
		t.Fatalf("got %s", got)
	}
}

func TestParsePythonIntAndWriteJSONFileC140(t *testing.T) {
	cases := []struct {
		in   string
		want int
		ok   bool
	}{
		{"1_0", 10, true},
		{" 1_000 ", 1000, true},
		{"+4_2", 42, true},
		{"-3_5", -35, true},
		{"_10", 0, false},
		{"10_", 0, false},
		{"1__0", 0, false},
		{"", 0, false},
	}
	for _, tc := range cases {
		got, err := parsePythonInt(tc.in)
		if tc.ok && (err != nil || got != tc.want) {
			t.Fatalf("parsePythonInt(%q) = (%d, %v), want (%d, nil)", tc.in, got, err, tc.want)
		}
		if !tc.ok && err == nil {
			t.Fatalf("parsePythonInt(%q) succeeded with %d, want error", tc.in, got)
		}
	}

	dst := filepath.Join(t.TempDir(), "state.json")
	errMsg := "échec"
	if err := writeJSONFile(dst, lastCheckMeta{Error: &errMsg}); err != nil {
		t.Fatalf("writeJSONFile: %v", err)
	}
	raw, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	if s != `{"checked": null, "latest": null, "error": "\u00e9chec"}` {
		t.Fatalf("writeJSONFile C-140 format mismatch: %s", s)
	}
}
