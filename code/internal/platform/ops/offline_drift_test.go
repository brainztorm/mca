package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOfflineChecksRequiredImagesBeforeBuilding(t *testing.T) {
	for _, mode := range []string{"strict", "warn", "latest", "empty-chart", "render-failure", "covered"} {
		t.Run(mode, func(t *testing.T) {
			root := teardownFixture(t)
			t.Setenv("MCA_GO_DIR", filepath.Join(root, "empty-kit"))
			t.Setenv("MODE", mode)
			t.Setenv("BUILD_UI_RUNNER", "0")
			t.Setenv("STRICT_DRIFT", "1")
			if mode == "warn" {
				t.Setenv("STRICT_DRIFT", "0")
			}
			for _, tool := range []string{"container", "kiac", "crane"} {
				teardownTool(t, root, tool, `exit 0`)
			}
			teardownTool(t, root, "helm", `case "$1" in
template) case "$MODE" in empty-chart) exit 0;; render-failure) exit 3;; covered) echo 'image: alpine:3.19.1';; *) echo 'image: ghcr.io/example/chart:0.2';; esac;;
esac`)
			resource := "image: ghcr.io/example/pipeline:9"
			dockerfile := "FROM quay.io/example/base:1\nCOPY --from=ghcr.io/example/source:3 /bin/x /bin/x"
			if mode == "latest" {
				resource = "image: ghcr.io/example/tool:latest\nimage: source@latest"
			}
			if mode == "covered" {
				resource = "image: ghcr.io/renovatebot/renovate:44.264.1"
				dockerfile = "FROM alpine:3.19.1"
			}
			for rel, data := range map[string]string{
				"config/projects.yaml": "projects: []", "config/forgejo-values.yaml": "{}", "code/demo-app/package-lock.json": "{}", "code/gitops/apps-gitops/README.md": "sample", "code/gitops/infra-gitops/pipeline.yaml": resource,
				"code/images/Dockerfile.fixture": dockerfile, "code/mca/acceptance/test.json": "update to uuid@latest",
			} {
				path := filepath.Join(root, rel)
				if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			var out bytes.Buffer
			_ = RunOfflineImages([]string{"--platform", "mac-kiac"}, nil, &out, &out)
			var want []string
			switch mode {
			case "strict", "warn":
				for _, ref := range []string{"ghcr.io/example/chart:0.2", "ghcr.io/example/pipeline:9", "quay.io/example/base:1", "ghcr.io/example/source:3"} {
					want = append(want, "ABSENTE de la liste : "+ref)
				}
			case "latest":
				want = []string{"tag 'latest'", "pipeline.yaml:1", "pipeline.yaml:2"}
			case "empty-chart":
				want = []string{"rendu Helm vide pour argocd"}
			case "render-failure":
				want = []string{"rendu Helm", "argocd"}
			case "covered":
				want = []string{"Aucune dérive"}
			}
			for _, s := range want {
				if !strings.Contains(out.String(), s) {
					t.Errorf("constat absent : %s", s)
				}
			}
			if strings.Contains(out.String(), "uuid@latest") {
				t.Error("la ressource de recette a été incluse")
			}
			next := strings.Contains(out.String(), "Dockerfile manquant pour le rôle sonar-scanner")
			if (mode == "warn" || mode == "covered") != next {
				t.Errorf("suite du contrôle de dérive inattendue : %s", &out)
			}
		})
	}
}
