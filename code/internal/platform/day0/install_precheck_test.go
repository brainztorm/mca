package day0

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMacDay0RequiresInputsAndCacheBeforeClusterChanges(t *testing.T) {
	for _, tc := range []struct {
		name, url, diagnostic string
		missingKey            bool
	}{
		{"clé absente", "http://192.0.2.11:8080/v1", "OMLX_API_KEY_FILE", true},
		{"nom sans CIDR", "http://llm.example:8080/v1", "OMLX_ALLOW_CIDR", false},
		{"cache absent", "http://192.0.2.11:8080/v1", "images.txt", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newVerifyFamilyFixture(t)
			if err := os.Remove(f.cfg.Manifest); err != nil {
				t.Fatal(err)
			}
			keyFile := filepath.Join(f.cfg.RootDir, "key-fixture")
			if !tc.missingKey {
				writeVerifyFamilyFile(t, keyFile, []byte("fixture"))
			}
			r := &fakeOpsRunner{fn: func(tool string, args ...string) (string, string, error) {
				if tool != "kubectl" {
					t.Errorf("action entreprise avant précontrôle : %s", tool)
					return "", "", errors.New("action inattendue")
				}
				return f.run(tool, args...)
			}}
			env := map[string]string{
				"MCA_PLATFORM_DIR": f.cfg.RootDir, "HOME": f.cfg.RootDir, "KUBE_CONTEXT": familyContext,
				"OMLX_BASE_URL": tc.url, "OMLX_CODE_MODEL": "fixture", "OMLX_UI_MODEL": "fixture",
				"OMLX_API_KEY_FILE": keyFile, "MCA_DEMARRAGE_EN_COURS": "1",
			}
			var stderr bytes.Buffer
			rc := RunDay0Context(context.Background(), []string{"--platform", "macos-kiac"}, env, r, nil, io.Discard, &stderr)
			if rc != 1 || !strings.Contains(stderr.String(), tc.diagnostic) {
				t.Fatalf("rc=%d, diagnostic attendu=%q, diagnostic obtenu=%s", rc, tc.diagnostic, &stderr)
			}
		})
	}
}
