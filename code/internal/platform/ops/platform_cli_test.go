package ops

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/brainztorm/mca/code/internal/platform/drivers"
)

func TestPlatformHelpExplainsOperatorActions(t *testing.T) {
	t.Parallel()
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

type platformTestDriver struct {
	drivers.Driver
	exists bool
}

func (d platformTestDriver) Name() string                 { return drivers.PlatformMacKiac }
func (d platformTestDriver) ClusterExists() (bool, error) { return d.exists, nil }

func newPlatformFixture(t *testing.T, exists bool) *operationFixture {
	t.Helper()
	f := newOperationFixture(t)
	f.env["KUBE_CONTEXT"] = "fixture-context"
	f.env["CLUSTER_NAME"] = "fixture"
	f.env["MCA_IN_DIAGNOSE"] = "1"
	f.driver = func(string, *FolderConfig) (drivers.Driver, error) {
		return platformTestDriver{exists: exists}, nil
	}
	return f
}

func TestPlatformStatusReadsPositionalOptions(t *testing.T) {
	t.Parallel()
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
			t.Parallel()
			f := newPlatformFixture(t, false)
			var out, stderr bytes.Buffer
			args := append([]string{"--platform", "mac-kiac", "status"}, strings.Fields(tc.args)...)
			if rc := f.platform(args, nil, &out, &stderr); rc != 0 || out.Len() == 0 {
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
