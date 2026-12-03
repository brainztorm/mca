package day0

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestUnreadableValidationRecordIsNotReinitialized(t *testing.T) {
	cfg := newTestDay0Config(t, setupFixtureRepo(t))
	r := newFakeInstallRunner()
	r.onKubectl = func(args []string, input string) (string, string, error) {
		command := strings.Join(args, " ")
		if strings.Contains(command, "get configmap mca-validated-projects") {
			return "", "InternalError", errors.New("API indisponible")
		}
		if strings.Contains(command, "create configmap mca-validated-projects") || strings.Contains(input, `"name":"mca-validated-projects"`) {
			t.Fatal("la liste des projets validés a été réinitialisée après une erreur de lecture")
		}
		return "", "", nil
	}
	err := deployMCASystem(context.Background(), cfg, r, nil)
	if err == nil || !strings.Contains(err.Error(), "mca-validated-projects") {
		t.Fatalf("échec de lecture sans diagnostic de la ConfigMap : %v", err)
	}
}

func TestInstallRejectsInvalidServedContract(t *testing.T) {
	cfg := newTestDay0Config(t, setupFixtureRepo(t))
	r := &fakeOpsRunner{fn: func(_ string, args ...string) (string, string, error) {
		if strings.Contains(strings.Join(args, " "), "get configmap mca-projects") {
			return "projects:\n  - name: governed\n    policy: invalid\n", "", nil
		}
		return "", "", nil
	}}
	if projects, err := selectProjects(context.Background(), cfg, r, false); err == nil || !strings.Contains(err.Error(), "mca-projects") {
		t.Fatalf("le contrat local a remplacé le contrat en service invalide : projets=%+v, erreur=%v", projects, err)
	}
}

func TestInstallRequiresProjectRepositoryAndGitOpsPaths(t *testing.T) {
	for _, tc := range []struct {
		name       string
		missing    string
		diagnostic string
	}{
		{"dépôt applicatif", "/repos/owner/application", "dépôt Forgejo owner/application introuvable"},
		{"base", "/contents/base?ref=main", "apps-gitops/base"},
		{"production", "/contents/production?ref=main", "apps-gitops/production"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := newTestDay0Config(t, setupFixtureRepo(t))
			projects, err := ParseAndValidateProjects([]byte(`projects:
  - name: application
    repo: owner/application
    default_branch: main
    profile: node
    image: test/application:main
    dockerfile: Dockerfile
    build: {install: npm ci, test: npm test}
    runtime: {port: 3000, health_path: /health}
    gitops: {base: base, production: production, workload: application}
    security: {osv: {lockfile: package-lock.json}}
    paths: {forbidden: [], agent_modifiable: []}
`))
			if err != nil {
				t.Fatal(err)
			}
			r := &fakeOpsRunner{fn: func(_ string, args ...string) (string, string, error) {
				command := strings.Join(args, " ")
				switch {
				case strings.Contains(command, "POST") && strings.Contains(command, "/user/repos"):
					t.Fatal("création d'un dépôt applicatif sans code")
				case strings.HasSuffix(command, tc.missing):
					return "{}\n404", "", nil
				case strings.Contains(command, "/collaborators/"):
					return "\n204", "", nil
				case strings.Contains(command, "/labels"):
					return "[{\"name\":\"renovate\"},{\"name\":\"security\"}]\n200", "", nil
				}
				return "{}\n200", "", nil
			}}
			err = reconcileProjectRepositories(context.Background(), cfg, r, projects)
			if err == nil || !strings.Contains(err.Error(), tc.diagnostic) {
				t.Fatalf("installation poursuivie malgré le défaut %s : %v", tc.name, err)
			}
		})
	}
}
