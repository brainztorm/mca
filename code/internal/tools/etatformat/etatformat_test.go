package etatformat

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestBuildPullRequestHeadSHA(t *testing.T) {
	raw := []byte(`{
		"name": "demo-app",
		"repo": "ci-admin/demo-app",
		"prs": [
			{"number": 7, "state": "open", "title": "Fix CVE", "head": {"sha": "deadbeef1234567890"}},
			{"number": 8, "state": "open", "title": "No head"},
			{"number": 9, "state": "open", "title": "Empty sha", "head": {"sha": ""}}
		]
	}`)
	data, err := ParseReleve(raw)
	if err != nil {
		t.Fatalf("ParseReleve failed: %v", err)
	}
	rep := Build(data)
	if len(rep.PullRequests) != 3 {
		t.Fatalf("got %d PRs, want 3", len(rep.PullRequests))
	}
	if rep.PullRequests[0].SHA != "deadbeef1234567890" {
		t.Fatalf("PR #7 sha = %q, want deadbeef1234567890", rep.PullRequests[0].SHA)
	}
	if rep.PullRequests[1].SHA != "" || rep.PullRequests[2].SHA != "" {
		t.Fatalf("unexpected sha on PR #8/%#v or #9/%#v", rep.PullRequests[1].SHA, rep.PullRequests[2].SHA)
	}

	encoded, err := rep.MarshalJSONIndent()
	if err != nil {
		t.Fatalf("MarshalJSONIndent failed: %v", err)
	}
	if !strings.Contains(encoded, `"sha": "deadbeef1234567890"`) {
		t.Fatalf("expected sha field in JSON output:\n%s", encoded)
	}
	var decoded struct {
		PullRequests []map[string]json.RawMessage `json:"pull_requests"`
	}
	if err := json.Unmarshal([]byte(encoded), &decoded); err != nil {
		t.Fatalf("unmarshal encoded JSON: %v", err)
	}
	if _, ok := decoded.PullRequests[0]["sha"]; !ok {
		t.Fatalf("PR #7 missing sha key")
	}
	if _, ok := decoded.PullRequests[1]["sha"]; ok {
		t.Fatalf("PR #8 should omit sha key when head is absent")
	}
	if _, ok := decoded.PullRequests[2]["sha"]; ok {
		t.Fatalf("PR #9 should omit sha key when head.sha is empty")
	}
}
