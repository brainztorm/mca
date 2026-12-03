package ops

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOfflineSummaryExplainsRemainingNetworkAndDisk(t *testing.T) {
	root := teardownFixture(t)
	t.Setenv("BUILD_UI_RUNNER", "0")
	bins := filepath.Join(root, "kit")
	t.Setenv("MCA_GO_DIR", bins)
	write := func(file, data string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	outdir := filepath.Join(root, ".local", "offline-images")
	if err := os.MkdirAll(outdir, 0700); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"config/projects.yaml", "config/forgejo-values.yaml", "code/gitops/apps-gitops/README.md", "code/gitops/infra-gitops/README.md"} {
		write(filepath.Join(root, rel), "sample")
	}
	packages := make(map[string]map[string]string)
	for i := range 11 {
		packages[fmt.Sprintf("node_modules/t%d", i)] = map[string]string{"version": "1"}
	}
	for _, name := range []string{"express", "lodash"} {
		packages["node_modules/"+name] = map[string]string{"version": "1"}
	}
	lock, err := json.Marshal(struct {
		Version  int                          `json:"lockfileVersion"`
		Packages map[string]map[string]string `json:"packages"`
	}{3, packages})
	if err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(root, "code/demo-app/package-lock.json"), string(lock))
	var store []containerImageListEntry
	for _, spec := range offlineLocalSpecs(false) {
		write(filepath.Join(root, spec.dockerfileRel), "FROM alpine:3.19.1")
		for _, b := range spec.binaries {
			write(filepath.Join(bins, "linux-arm64", b), b)
		}
		for _, extra := range spec.extraFiles {
			write(filepath.Join(root, extra.srcRel), "sample")
		}
		image, err := resolveLocalImage(root, "arm64", spec)
		if err != nil {
			t.Fatal(err)
		}
		store = append(store, containerImageListEntry{Reference: image.ref, Labels: map[string]string{"org.mca.src-hash": image.hash}})
		writeMinimalOCITarForTest(t, filepath.Join(outdir, slugImage(image.ref)+".tar"), "arm64", image.hash)
	}
	for _, ref := range offlineBaseRemoteImages {
		writeMinimalOCITarForTest(t, filepath.Join(outdir, slugImage(ref)+".tar"), "arm64", "")
	}
	raw, err := json.Marshal(store)
	if err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(root, "inventory.json"), string(raw))
	teardownTool(t, root, "container", `case "$*" in
"image list --format json") /bin/cat "$HOME/inventory.json";;
"image save --platform "*" --output "*) /bin/cp "${6%.tmp}" "$6";;
esac`)
	for _, name := range []string{"kiac", "crane"} {
		teardownTool(t, root, name, "exit 0")
	}
	teardownTool(t, root, "helm", `[ "$1" != template ] || echo 'image: alpine:3.19.1'`)
	teardownTool(t, root, "du", `printf '43M\t%s\n' "$2"`)
	for _, args := range [][]string{{"--platform", "mac-kiac"}, {"--platform", "mac-kiac", "--only", "controller"}} {
		var out bytes.Buffer
		if rc := RunOfflineImages(args, nil, &out, &out); rc != 0 {
			t.Fatal(rc, &out)
		}
		_, summary, ok := strings.Cut(out.String(), "=== CACHE PRÊT ===")
		if !ok {
			t.Errorf("%v : résumé absent", args)
		}
		for _, s := range []string{"43M", outdir, "Renovate, OSV, npm et pip", "accès réseau", "mca.env"} {
			if !strings.Contains(summary, s) {
				t.Errorf("%v : information absente du résumé : %s", args, s)
			}
		}
	}
}
