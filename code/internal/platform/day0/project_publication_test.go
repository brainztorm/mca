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

func TestInstallRecalculatesRenovateSuspension(t *testing.T) {
	cfg := newTestDay0Config(t, setupFixtureRepo(t))
	r := newFakeInstallRunner()
	r.setSecret("mca-system", "mca-forgejo-token", nil, map[string]string{"token": "forgejo-fixture"})
	r.onKubectl = func(args []string, _ string) (string, string, error) {
		command := strings.Join(args, " ")
		switch {
		case strings.Contains(command, "get configmap mca-validated-projects"):
			return familyOutput(`["demo-app"]`)
		case strings.Contains(command, "get configmap mca-plateforme-etat"):
			return familyOutput("pause")
		case strings.Contains(command, "get cronjob renovate"):
			return familyOutput("false")
		case strings.Contains(command, "get configmap mca-recette-"):
			return "", "", errors.New("absent")
		}
		return familyOutput("")
	}
	if err := deployMCASystem(context.Background(), cfg, r, []Project{{Name: "demo-app", Repo: "ci-admin/demo-app"}}); err != nil {
		t.Fatal(err)
	}
	for _, doc := range r.appliedDocs {
		if strings.Contains(doc, "kind: CronJob") {
			if !strings.Contains(doc, "suspend: true") {
				t.Fatal("le CronJob est resté actif alors que la plateforme est en Pause")
			}
			return
		}
	}
	t.Fatal("CronJob manquant")
}

func TestProjectPublicationPreservesValidationOnReadFailure(t *testing.T) {
	cfg := newTestDay0Config(t, setupFixtureRepo(t))
	p := Project{Name: "demo-app", Repo: "ci-admin/demo-app"}
	r := &fakeOpsRunner{fn: func(_ string, args ...string) (string, string, error) {
		command := strings.Join(args, " ")
		switch {
		case strings.Contains(command, "/repos/lookup/"):
			return familyOutput("{\"id\":1,\"active\":true}\n200")
		case strings.Contains(command, "get configmap mca-validated-projects"):
			return "", "InternalError", errors.New("API indisponible")
		case strings.Contains(command, "POST") && strings.Contains(command, "/pipelines"):
			t.Error("un pipeline a été lancé alors que les validations existantes ne sont pas connues")
		}
		return familyOutput("")
	}}
	err := validateProjectReference(context.Background(), cfg, r, "fixture", p, []Project{p})
	if err == nil || !strings.Contains(err.Error(), "mca-validated-projects") {
		t.Fatalf("diagnostic de lecture absent : %v", err)
	}
}

func TestManagedReconcileRejectsWoodpeckerTokenOfAnotherUser(t *testing.T) {
	cfg := newTestDay0Config(t, setupFixtureRepo(t))
	cfg.GitOpsManaged = true
	cfg.WoodpeckerTokenFile = filepath.Join(t.TempDir(), "wp-fixture")
	if err := os.WriteFile(cfg.WoodpeckerTokenFile, []byte("fixture-token\n"), 0600); err != nil {
		t.Fatal(err)
	}
	repo := "ci-admin/application"
	served := `projects:
  - name: application
    repo: ` + repo + `
    default_branch: main
    profile: node
    image: test/application:main
    dockerfile: Dockerfile
    build: {install: npm ci, test: npm test}
    runtime: {port: 3000, health_path: /health}
    gitops: {base: base, production: production, workload: application}
    security: {osv: {lockfile: package-lock.json}}
    paths: {forbidden: [], agent_modifiable: []}
`
	r := newFakeInstallRunner()
	r.onKubectl = func(args []string, _ string) (string, string, error) {
		command := strings.Join(args, " ")
		switch {
		case strings.Contains(command, "config get-contexts"):
			return familyOutput(cfg.KubeContext)
		case strings.Contains(command, "get configmap mca-projects"):
			return familyOutput(served)
		}
		return familyOutput("")
	}
	r.onCurl = func(args []string) (string, string, error) {
		request := strings.Join(args, " ")
		switch {
		case strings.HasSuffix(request, "/api/user"):
			return familyOutput("{\"login\":\"autre-utilisateur\"}\n200")
		case strings.Contains(request, "/api/repos/lookup/"):
			t.Error("un jeton d'une autre identité a servi à la réconciliation")
		case strings.Contains(request, "/collaborators/"):
			return familyOutput("\n204")
		case strings.Contains(request, "/labels"):
			return familyOutput("[{\"name\":\"renovate\"},{\"name\":\"security\"}]\n200")
		}
		return familyOutput("{\"id\":41}\n200")
	}
	var errOut bytes.Buffer
	if rc := runReconcile(context.Background(), cfg, r, "application", io.Discard, &errOut); rc != 1 || !strings.Contains(errOut.String(), "jeton Woodpecker") {
		t.Fatalf("rc=%d, diagnostic=%s", rc, &errOut)
	}
}
