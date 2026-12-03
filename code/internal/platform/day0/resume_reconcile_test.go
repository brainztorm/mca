package day0

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestPostControllerJSONSupportsInstalledBusyBox(t *testing.T) {
	cfg := newTestDay0Config(t, setupFixtureRepo(t))
	var posts int
	r := &fakeOpsRunner{fn: func(_ string, args ...string) (string, string, error) {
		cmd := strings.Join(args, " ")
		if strings.Contains(cmd, "wget --help") {
			return "", "BusyBox v1.36 multi-call binary", nil
		}
		if strings.Contains(cmd, "--post-data") {
			posts++
			if strings.Contains(cmd, "--content-on-error") {
				return "", "wget: unrecognized option: content-on-error", errors.New("unsupported flag")
			}
			return "ok", "", nil
		}
		return "", "", errors.New("unexpected command")
	}}
	body, _, err := postControllerJSON(t.Context(), cfg, r, "/api/admin/resume-project", []byte("{}"), 10)
	if err != nil || body != "ok" || posts != 1 {
		t.Fatalf("le contrôleur BusyBox installé doit recevoir un seul POST compatible : corps=%q POST=%d erreur=%v", body, posts, err)
	}
}

func TestResumePreservesHTTPErrorBodyWithoutRetry(t *testing.T) {
	cfg := newTestDay0Config(t, setupFixtureRepo(t))
	var posts int
	r := &fakeOpsRunner{fn: func(_ string, args ...string) (string, string, error) {
		cmd := strings.Join(args, " ")
		switch {
		case strings.Contains(cmd, "config get-contexts"):
			return cfg.KubeContext, "", nil
		case strings.Contains(cmd, "/api/admin/resume-project"):
			posts++
			for _, flag := range []string{"--tries=1", "--max-redirect=0", "--no-proxy", "Bearer $MCA_API_TOKEN"} {
				if !strings.Contains(cmd, flag) {
					t.Errorf("protection du POST absente : %s", flag)
				}
			}
			body := ""
			if strings.Contains(cmd, "--content-on-error") {
				body = `{"error":"le projet n'est pas arrêté"}`
			}
			return body, "", errors.New("HTTP 409")
		case strings.Contains(cmd, "/api/state"):
			t.Error("re-promotion surveillée après un refus")
		}
		return "", "", nil
	}}
	var out, errs bytes.Buffer
	if rc := runResume(t.Context(), cfg, r, "demo-app", "correction de MCA", &out, &errs); rc != 1 || posts != 1 ||
		!strings.Contains(out.String(), "le projet n'est pas arrêté") || !strings.Contains(errs.String(), "reprise refusée") {
		t.Fatalf("rc=%d, POST=%d, sortie %s, erreur %s", rc, posts, &out, &errs)
	}
}

func TestReapplyPausePreservesHTTPErrorBodyWithoutRetry(t *testing.T) {
	cfg := newTestDay0Config(t, setupFixtureRepo(t))
	var posts int
	r := &fakeOpsRunner{fn: func(_ string, args ...string) (string, string, error) {
		cmd := strings.Join(args, " ")
		switch {
		case strings.Contains(cmd, "jsonpath={.data.etat}"):
			return "pause", "", nil
		case strings.Contains(cmd, "/api/admin/platform-pause"):
			posts++
			body := ""
			if strings.Contains(cmd, "--content-on-error") {
				body = `{"error":"le dépôt est indisponible"}`
			}
			return body, "", errors.New("HTTP 503")
		case strings.Contains(cmd, "/healthz"):
			return `{"woodpecker_token":true}`, "", nil
		}
		return "", "", nil
	}}
	var errs bytes.Buffer
	reapplyPause(t.Context(), cfg, r, io.Discard, &errs)
	if posts != 1 || !strings.Contains(errs.String(), "Pause du contrôleur non posée (le dépôt est indisponible)") {
		t.Fatalf("POST=%d, avertissement : %s", posts, &errs)
	}
}

func TestResumeWaitsForRequestedPullRequest(t *testing.T) {
	for _, tc := range []struct {
		state     string
		rc, reads int
	}{{"", 0, 0}, {"rolled-back", 1, 1}, {"promoted", 0, 1}, {"escalated", 1, 1}, {"merged", 0, 40}} {
		t.Run(tc.state, func(t *testing.T) {
			cfg := newTestDay0Config(t, setupFixtureRepo(t))
			var reads int
			r := &fakeOpsRunner{fn: func(tool string, args ...string) (string, string, error) {
				cmd := strings.Join(args, " ")
				switch {
				case strings.Contains(cmd, "config get-contexts"):
					return cfg.KubeContext, "", nil
				case strings.Contains(cmd, "/api/admin/resume-project"):
					if tc.state == "" {
						return "{}", "", nil
					}
					return `{"repromoting":{"repo":"owner/application","pr":12}}`, "", nil
				case strings.Contains(cmd, "/api/state"):
					reads++
					return fmt.Sprintf(`{"tasks":{"owner/application#1":{"state":"promoted"},"owner/application#12":{"state":%q}}}`, tc.state), "", nil
				}
				return "", "", nil
			}}
			var out bytes.Buffer
			rc := runResume(context.Background(), cfg, r, "application", "ready", &out, io.Discard)
			if rc != tc.rc || reads != tc.reads || tc.state == "" && !strings.Contains(out.String(), "rien à redéployer") {
				t.Fatalf("rc=%d, lectures=%d, sortie=%s", rc, reads, out.String())
			}
			if tc.state != "" && !strings.Contains(out.String(), "en cours (le démarrage") {
				t.Error("progression initiale de la re-promotion absente")
			}
			switch tc.state {
			case "promoted":
				if len(cfg.summary.Tested) != 1 || !strings.Contains(cfg.summary.Tested[0], "la correction est en production") {
					t.Errorf("résultat de production absent du résumé : %v", cfg.summary.Tested)
				}
			case "escalated", "rolled-back":
				if len(cfg.summary.Failed) != 1 || !strings.Contains(cfg.summary.Failed[0], "projet de nouveau arrêté") || !strings.Contains(cfg.summary.Failed[0], "dette de sécurité") || !strings.Contains(cfg.summary.Failed[0], "journaux du contrôleur") {
					t.Errorf("cause de l'arrêt ou geste de reprise absent du résumé : %v", cfg.summary.Failed)
				}
			case "merged":
				if len(cfg.summary.Pending) != 1 || !strings.Contains(cfg.summary.Pending[0], "400 s") {
					t.Errorf("re-promotion en attente absente du résumé : %v", cfg.summary.Pending)
				}
			}

		})
	}
}

func TestReconcileRequiresCompleteProject(t *testing.T) {
	cfg := newTestDay0Config(t, setupFixtureRepo(t))
	r := &fakeOpsRunner{fn: func(tool string, args ...string) (string, string, error) {
		cmd := strings.Join(args, " ")
		if strings.Contains(cmd, "config get-contexts") {
			return cfg.KubeContext, "", nil
		}
		if strings.Contains(cmd, "get configmap mca-projects") {
			return "projects:\n  - name: application\n    repo: owner/application\n", "", nil
		}
		return "", "", nil
	}}
	var out, errs bytes.Buffer
	rc := runReconcile(context.Background(), cfg, r, "application", &out, &errs)
	if rc == 0 || !strings.Contains(out.String()+errs.String(), "contrat invalide") {
		t.Fatalf("rc %d, sortie %s %s", rc, &out, &errs)
	}
}

func TestManagedReferenceResumesPublication(t *testing.T) {
	cfg := newTestDay0Config(t, setupFixtureRepo(t))
	cfg.GitOpsManaged = true
	project := Project{Name: "demo-app", Repo: "ci-admin/demo-app"}
	r := &fakeOpsRunner{}
	applies := 0
	r.fn = func(name string, args ...string) (string, string, error) {
		line := strings.Join(args, " ")
		switch {
		case strings.Contains(line, "/repos/lookup/"):
			return "{\"id\":12,\"active\":true}\n200", "", nil
		case strings.Contains(line, "get configmap mca-validated-projects"):
			return `["demo-app"]`, "", nil
		case strings.Contains(line, "apply -f -"):
			if strings.Contains(r.inputs[len(r.inputs)-1].Stdin, `"name":"renovate-config"`) {
				applies++
				if applies == 1 {
					return "", "", fmt.Errorf("interruption simulée")
				}
			}
		case strings.Contains(line, "/pipelines"):
			t.Fatal("second pipeline après validation de la référence")
		}
		return "", "", nil
	}
	for attempt := 1; attempt <= 2; attempt++ {
		err := validateProjectReference(context.Background(), cfg, r, "test", project, []Project{project})
		if (err != nil) != (attempt == 1) || applies != attempt {
			t.Fatalf("essai %d : %v, publications %d", attempt, err, applies)
		}
	}
}
