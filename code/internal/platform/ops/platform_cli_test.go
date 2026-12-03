package ops

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestPlatformHelpExplainsOperatorActions(t *testing.T) {
	var out bytes.Buffer
	if rc := RunPlatform([]string{"--help"}, nil, &out, &out); rc != 0 {
		t.Fatalf("help exit %d", rc)
	}
	for _, want := range []string{"pipelines attendent une approbation", "refusée pendant un test", "services avec données", "CONFIRM_PLATEFORME=1", "Mot de passe du Mac", "sans confirmation", "GO / NO-GO"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("information absente : %s", want)
		}
	}
}

func TestPlatformStatusReadsPositionalOptions(t *testing.T) {
	root := t.TempDir()
	t.Setenv("PATH", root)
	t.Setenv("MCA_PLATFORM_DIR", root)
	t.Setenv("MCA_STATE_FILE", filepath.Join(root, "state.json"))
	for _, tc := range []struct {
		args       string
		json, work bool
	}{
		{"unexpected", false, false},
		{"--work --json", false, false},
		{"--json unexpected --work", true, false},
		{"--json --work unexpected", true, true},
	} {
		t.Run(tc.args, func(t *testing.T) {
			var out, stderr bytes.Buffer
			args := append([]string{"--platform", "mac-kiac", "status"}, strings.Fields(tc.args)...)
			if rc := RunPlatform(args, nil, &out, &stderr); rc != 0 || out.Len() == 0 {
				t.Fatalf("status %d : %s", rc, &stderr)
			}
			var result PlatformStatus
			isJSON := json.Unmarshal(out.Bytes(), &result) == nil
			if isJSON != tc.json || (result.PlaceARendreGo != nil) != tc.work {
				t.Fatalf("format inattendu : %s", &out)
			}
		})
	}
}
