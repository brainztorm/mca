package day0

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strings"
	"testing"
)

type reinstallParityRunner struct {
	*fakeInstallRunner
	mcaFull  string
	mcaShort string
}

func (r *reinstallParityRunner) Run(ctx context.Context, name string, args ...string) (string, string, error) {
	if name == "git" && slices.Contains(args, "rev-parse") {
		if slices.Contains(args, "--short") {
			return r.mcaShort + "\n", "", nil
		}
		return r.mcaFull + "\n", "", nil
	}
	return r.fakeInstallRunner.Run(ctx, name, args...)
}

func (r *reinstallParityRunner) RunStdin(ctx context.Context, stdin io.Reader, name string, args ...string) (string, string, error) {
	return r.fakeInstallRunner.RunStdin(ctx, stdin, name, args...)
}

func TestReinstallInfraRepoParityH247H248H249(t *testing.T) {
	const (
		wantFull  = "0123456789abcdef0123456789abcdef01234567"
		wantShort = "0123456"
		wantDesc  = "Dépôt d'infra GitOps de cette plateforme MCA : créé par l'installation, ensuite à l'administrateur"
		masterURL = "http://forgejo.mca.local/ci-admin/infra-gitops.git"
	)

	cfg := newTestDay0Config(t, setupFixtureRepo(t))
	cfg.AdminUser = "ci-admin"
	cfg.ClusterName = "slave-plat"

	base := newFakeInstallRunner()
	r := &reinstallParityRunner{
		fakeInstallRunner: base,
		mcaFull:           wantFull,
		mcaShort:          wantShort,
	}

	var deletedRepo bool
	var createdBody string
	var createdRepo bool
	base.onCurl = func(args []string) (string, string, error) {
		u, err := url.Parse(args[len(args)-1])
		if err != nil {
			t.Fatal(err)
		}
		method := args[slices.Index(args, "-X")+1]
		op := method + " " + u.Path
		switch op {
		case "DELETE /api/v1/repos/ci-admin/infra-gitops":
			deletedRepo = true
			return "\n204\n", "", nil
		case "GET /api/v1/repos/ci-admin/infra-gitops":
			if deletedRepo && !createdRepo {
				return "{}\n404\n", "", nil
			}
			return `{"id":42}` + "\n200\n", "", nil
		case "POST /api/v1/user/repos":
			createdRepo = true
			if idx := slices.Index(args, "-d"); idx >= 0 && idx+1 < len(args) {
				createdBody = args[idx+1]
			}
			return `{"id":43}` + "\n201\n", "", nil
		case "GET /api/v1/repos/ci-admin/infra-gitops/branches/main":
			return "{}\n404\n", "", nil
		default:
			return "{}\n200\n", "", nil
		}
	}

	// H249 : le slave suit déjà le dépôt du master dans mca-root.
	base.onKubectl = func(args []string, _ string) (string, string, error) {
		if slices.Contains(args, "get") && slices.Contains(args, "application") && slices.Contains(args, "mca-root") {
			return fmt.Sprintf(`{"spec":{"source":{"repoURL":%q,"helm":{"parameters":[{"name":"services.repoURL","value":%q}]}}}}`, masterURL, masterURL), "", nil
		}
		return "", "", nil
	}

	var out bytes.Buffer
	if err := publishInfraGitOpsRepo(context.Background(), cfg, r, t.TempDir(), "10.42.0.0/16", true, &out); err != nil {
		t.Fatalf("publishInfraGitOpsRepo: %v", err)
	}

	// H247 : suppression Forgejo avant recréation, et aucun git push --force.
	if !deletedRepo {
		t.Errorf("H247 : le dépôt Forgejo ci-admin/infra-gitops n'a pas été supprimé avant recréation")
	}
	for _, c := range base.calls {
		if c.Name == "git" && slices.Contains(c.Args, "push") && slices.Contains(c.Args, "--force") {
			t.Errorf("H247 : git push --force ne doit pas être utilisé : %v", c.Args)
		}
	}

	// H248 : description Forgejo + titre avec SHA MCA court + trailer Mca-Commit.
	var created struct {
		Description string `json:"description"`
	}
	if err := json.Unmarshal([]byte(createdBody), &created); err != nil {
		t.Errorf("H248 : corps POST /user/repos illisible (%q): %v", createdBody, err)
	} else if created.Description != wantDesc {
		t.Errorf("H248 : description Forgejo = %q, attendu %q", created.Description, wantDesc)
	}
	var commitArgs []string
	for _, c := range base.calls {
		if c.Name == "git" && slices.Contains(c.Args, "commit") {
			commitArgs = c.Args
			break
		}
	}
	wantTitle := fmt.Sprintf("mca: création du dépôt d'infra (mca %s)", wantShort)
	wantTrailer := "Mca-Commit: " + wantFull
	if !slices.Contains(commitArgs, wantTitle) {
		t.Errorf("H248 : titre du commit absent (%q) dans %v", wantTitle, commitArgs)
	}
	if !slices.Contains(commitArgs, wantTrailer) {
		t.Errorf("H248 : trailer Mca-Commit absent (%q) dans %v", wantTrailer, commitArgs)
	}

	// H249 : l'Application mca-root réappliquée conserve la source suivie (master), pas l'URL locale du slave.
	var appliedRoot string
	for _, doc := range base.appliedDocs {
		if strings.Contains(doc, "name: mca-root") {
			appliedRoot = doc
		}
	}
	if appliedRoot == "" {
		t.Fatalf("H249 : manifeste mca-root non appliqué")
	}
	if !strings.Contains(appliedRoot, masterURL) {
		t.Errorf("H249 : mca-root ne conserve pas la source suivie %q :\n%s", masterURL, appliedRoot)
	}
	if strings.Contains(appliedRoot, "forgejo.slave-plat.mca") {
		t.Errorf("H249 : mca-root a remplacé le dépôt suivi par l'URL locale du slave :\n%s", appliedRoot)
	}
}
