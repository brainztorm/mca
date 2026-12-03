package day0

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderGovernanceTree_InjectsSonarGateImage(t *testing.T) {
	root := setupFixtureRepo(t)
	cfg := newTestDay0Config(t, root)
	const wantImg = "docker.io/local/mca-sonar-gate:src-07e46248d94a48ad"
	cfg.Images.SonarGate = wantImg

	dst := filepath.Join(t.TempDir(), "infra-out")
	if err := RenderGovernanceTree(cfg, dst, "10.42.0.0/16"); err != nil {
		t.Fatalf("RenderGovernanceTree: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(dst, "sonarqube", "resources", "quality-gate.yaml"))
	if err != nil {
		t.Fatalf("read rendered quality-gate.yaml: %v", err)
	}
	got := string(raw)
	validateYAMLStream(t, got)
	if !strings.Contains(got, "image: "+wantImg) {
		t.Fatalf("expected rendered image %q, got:\n%s", wantImg, got)
	}
	if strings.Contains(got, sonarGateImagePlaceholder) {
		t.Fatalf("placeholder %s still present:\n%s", sonarGateImagePlaceholder, got)
	}
	if strings.Contains(got, ":latest") {
		t.Fatalf("unexpected :latest tag in rendered quality-gate.yaml:\n%s", got)
	}

	// Cas d'erreur : images.sonarGate vide.
	cfgEmpty := *cfg
	cfgEmpty.Images.SonarGate = ""
	if err := RenderGovernanceTree(&cfgEmpty, filepath.Join(t.TempDir(), "infra-empty"), "10.42.0.0/16"); err == nil {
		t.Fatalf("expected error when cfg.Images.SonarGate is empty")
	}

	// Cas d'erreur : marqueur absent du manifeste source.
	if err := os.WriteFile(
		filepath.Join(root, "code", "gitops", "infra-gitops", "sonarqube", "resources", "quality-gate.yaml"),
		[]byte("apiVersion: batch/v1\nkind: Job\nmetadata:\n  name: sonar-quality-gate\n"),
		0o644,
	); err != nil {
		t.Fatal(err)
	}
	if err := RenderGovernanceTree(cfg, filepath.Join(t.TempDir(), "infra-nomarker"), "10.42.0.0/16"); err == nil {
		t.Fatalf("expected error when %s placeholder is missing", sonarGateImagePlaceholder)
	}
}
