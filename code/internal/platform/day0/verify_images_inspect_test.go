package day0

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestStoreMatchesArchiveUsesManifestForExactPlatform(t *testing.T) {
	const ref = "local/mca-controller:test"
	arm := "sha256:" + strings.Repeat("a", 64)
	amd := "sha256:" + strings.Repeat("b", 64)
	var items []storeImage
	if err := json.Unmarshal([]byte(`[{"configuration":{"name":"`+ref+`"},"variants":[{}]}]`), &items); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name       string
		wantDigest string
		extra      string
		wantMatch  bool
		wantExport bool
	}{
		{name: "linux arm64", wantDigest: arm, wantMatch: true},
		{name: "reject amd64 digest", wantDigest: amd},
		{name: "ambiguous platform falls back", wantDigest: arm, extra: fmt.Sprintf(`,{"digest":%q,"platform":{"os":"linux","architecture":"arm64"}}`, arm), wantExport: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var exported bool
			r := &fakeOpsRunner{fn: func(_ string, args ...string) (string, string, error) {
				if args[1] == "inspect" {
					return fmt.Sprintf(`[{"variants":[{"digest":%q,"platform":{"os":"linux","architecture":"amd64"}},{"digest":%q,"platform":{"os":"linux","architecture":"arm64"}}%s]}]`, amd, arm, tc.extra), "", nil
				}
				exported = true
				return "", "", errors.New("simulate unavailable export")
			}}
			got := storeMatchesArchive(context.Background(), r, items, cacheArchiveEntry{ref: ref, digest: tc.wantDigest})
			if got != tc.wantMatch || exported != tc.wantExport {
				t.Fatalf("match=%t export=%t, want match=%t export=%t", got, exported, tc.wantMatch, tc.wantExport)
			}
		})
	}
}

func TestRuntimeImageListExcludesBuildBases(t *testing.T) {
	refs := []string{
		"ghcr.io/renovatebot/renovate:44.264.1",
		"docker.io/library/python:3.12-bookworm",
		"mcr.microsoft.com/playwright:v1.64.0-noble",
		"local/mca-renovate:src-0000000000000000",
		"local/mca-worker-ui:src-0000000000000000",
	}
	if got := runtimeOfflineImages(refs); len(got) != 2 || got[0] != refs[3] || got[1] != refs[4] {
		t.Fatalf("images for K3s: %v", got)
	}
}
