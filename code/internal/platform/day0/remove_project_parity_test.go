package day0

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type removeParityRunner struct {
	runFn func(name string, args []string) (string, string, error)
}

func (r *removeParityRunner) Run(_ context.Context, name string, args ...string) (string, string, error) {
	return r.runFn(name, args)
}

func (r *removeParityRunner) RunStdin(_ context.Context, _ io.Reader, name string, args ...string) (string, string, error) {
	return r.runFn(name, args)
}

func TestRunRemoveProjectParityH197AndH199(t *testing.T) {
	t.Run("H197_starts_or_blocks_when_cluster_stopped", func(t *testing.T) {
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, "config"), 0o755); err != nil {
			t.Fatal(err)
		}
		projFile := filepath.Join(root, "config", "projects.yaml")
		if err := os.WriteFile(projFile, []byte("version: 1\nprojects:\n  - name: demo-app\n  - name: app-z\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		stateFile := filepath.Join(root, "state.json")
		if err := os.WriteFile(stateFile, []byte(`{"arretee":true}`), 0o644); err != nil {
			t.Fatal(err)
		}
		cfg := &Config{
			RootDir:            root,
			ProjectsConfigFile: projFile,
			StateFile:          stateFile,
			ClusterName:        "mca-cluster",
			KubeContext:        "mca-cluster-context",
			AdminUser:          "ci-admin",
			ForgejoHost:        "forgejo.mca.local",
			WoodpeckerHost:     "woodpecker.mca.local",
			SonarQubeHost:      "sonarqube.mca.local",
			Env: map[string]string{
				"MCA_SANS_DEMARRAGE":  "1",
				"CONFIRM_REMOVE_PROJECT": "app-z",
			},
		}
		runner := &removeParityRunner{
			runFn: func(name string, args []string) (string, string, error) {
				joined := strings.Join(args, " ")
				switch {
				case name == "kubectl" && strings.Contains(joined, "config get-contexts"):
					return "mca-cluster-context", "", nil
				case name == "kubectl" && strings.Contains(joined, "/readyz"):
					return "", "connection refused", errors.New("exit 1")
				}
				return "", "", nil
			},
		}
		var out, errBuf bytes.Buffer
		rc := RunRemoveProject(context.Background(), cfg, cfg.Env, runner, "app-z", strings.NewReader(""), &out, &errBuf)
		if rc == 0 {
			t.Fatalf("H197 : échec attendu quand le cluster est arrêté sous MCA_SANS_DEMARRAGE=1")
		}
		if !strings.Contains(errBuf.String(), "cluster injoignable : rien n'est démarré") {
			t.Fatalf("H197 : RunRemoveProject devait passer par le démarrage auto (MCA_SANS_DEMARRAGE=1), stderr=%q", errBuf.String())
		}
	})

	t.Run("H199_reads_RECETTE_SONAR_ATTENTE_SECONDES_default_300", func(t *testing.T) {
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, "config"), 0o755); err != nil {
			t.Fatal(err)
		}
		projFile := filepath.Join(root, "config", "projects.yaml")
		if err := os.WriteFile(projFile, []byte("version: 1\nprojects:\n  - name: demo-app\n  - name: app-z\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		tokFile := filepath.Join(root, "wp.tok")
		if err := os.WriteFile(tokFile, []byte("wp-tok\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		// Stub git so gitops clone fails right after we don't need it, wait — sonar runs AFTER gitops push!
		// Create a fake git bare repo and make git clone/push succeed quickly via stub git in PATH.
		binDir := t.TempDir()
		gitStub := filepath.Join(binDir, "git")
		if err := os.WriteFile(gitStub, []byte("#!/bin/sh\ncase \" $* \" in\n  *\" clone \"*) for d do :; done; /bin/mkdir -p \"$d\" ;;\nesac\nexit 0\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", binDir+":"+os.Getenv("PATH"))

		sonarStatusCalls := 0
		cfg := &Config{
			RootDir:             root,
			ProjectsConfigFile:  projFile,
			StateFile:           filepath.Join(root, "state.json"),
			ClusterName:         "mca-cluster",
			KubeContext:         "mca-cluster-context",
			AdminUser:           "ci-admin",
			ForgejoHost:         "forgejo.mca.local",
			WoodpeckerHost:      "woodpecker.mca.local",
			SonarQubeHost:       "sonarqube.mca.local",
			WoodpeckerTokenFile: tokFile,
			Env: map[string]string{
				"CONFIRM_REMOVE_PROJECT":         "app-z",
				"RECETTE_ATTENTE_SECONDES":       "1",
				"RECETTE_SONAR_ATTENTE_SECONDES": "42",
				"WOODPECKER_TOKEN_FILE":          tokFile,
			},
		}
		runner := &removeParityRunner{
			runFn: func(name string, args []string) (string, string, error) {
				joined := strings.Join(args, " ")
				switch {
				case name == "kubectl" && strings.Contains(joined, "config get-contexts"):
					return "mca-cluster-context", "", nil
				case name == "kubectl" && strings.Contains(joined, "/readyz"):
					return "ok", "", nil
				case name == "kubectl" && strings.Contains(joined, "get nodes --no-headers"):
					return "node1 Ready control-plane 1d v1.30", "", nil
				case name == "kubectl" && strings.Contains(joined, "get configmap mca-plateforme-etat"):
					return "", "", nil
				case name == "kubectl" && strings.Contains(joined, "get cronjob renovate"):
					return "false", "", nil
				case name == "kubectl" && strings.Contains(joined, "get jobs -o json"):
					return `{"items":[]}`, "", nil
				case name == "curl" && strings.Contains(joined, "/api/system/status"):
					sonarStatusCalls++
					if sonarStatusCalls <= 2 {
						return `{"status":"STARTING"}` + "\n200", "", nil
					}
					return `{"status":"UP"}` + "\n200", "", nil
				case name == "curl" && strings.Contains(joined, "/api/projects/search"):
					return "500\n500", "", nil
				case name == "curl":
					return "{}\n404", "", nil
				}
				return "", "", nil
			},
		}
		var out, errBuf bytes.Buffer
		_ = RunRemoveProject(context.Background(), cfg, cfg.Env, runner, "app-z", strings.NewReader(""), &out, &errBuf)
		if !strings.Contains(out.String(), "attente de 42 s au plus") {
			t.Fatalf("H199 : RunRemoveProject devait lire RECETTE_SONAR_ATTENTE_SECONDES=42 (pas RECETTE_ATTENTE_SECONDES=1 ni 30), stdout=%q stderr=%q", out.String(), errBuf.String())
		}
	})
}

func TestRunRemoveProjectGitUsesForgejoGateway(t *testing.T) {
	const project = "demo-vuln"
	const gateway = "192.0.2.42"
	root := t.TempDir()
	cfg := &Config{
		RootDir:             root,
		ProjectsConfigFile:  filepath.Join(root, "projects.yaml"),
		StateFile:           filepath.Join(root, "state.json"),
		ClusterName:         "mca-cluster",
		KubeContext:         "mca-cluster-context",
		AdminUser:           "ci-admin",
		ForgejoHost:         "forgejo.mca.local",
		WoodpeckerHost:      "woodpecker.mca.local",
		SonarQubeHost:       "sonarqube.mca.local",
		WoodpeckerTokenFile: filepath.Join(root, "woodpecker-token.txt"),
	}
	for path, contents := range map[string]string{
		cfg.ProjectsConfigFile:  "version: 1\nprojects:\n  - name: " + project + "\n",
		cfg.WoodpeckerTokenFile: "fixture-woodpecker\n",
	} {
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// Git reste hors réseau. Le nom .local ne mène pas au nouveau Forgejo après un redémarrage.
	stub := `#!/bin/sh
case " $* " in
  *" clone "* | *" push "*)
    case " $* " in
      *"http.extraHeader=Host: forgejo.mca.local"*) ;;
      *) echo "fatal: unable to access Forgejo: Could not resolve host" >&2; exit 128 ;;
    esac
    case " $* " in
      *"http.extraHeader=Authorization: Basic $FIXTURE_BASIC"*) ;;
      *) echo "fatal: Authentication failed" >&2; exit 128 ;;
    esac ;;
esac
case " $* " in
  *" clone "*)
    case " $* " in
      *" http://192.0.2.42/ci-admin/apps-gitops.git "*) ;;
      *) echo "fatal: unable to access Forgejo: Could not resolve host" >&2; exit 128 ;;
    esac
    for dest do :; done
    /bin/mkdir -p "$dest"
    echo clone >> "$FIXTURE_GIT_STEPS" ;;
  *" diff "*) exit 1 ;;
  *" push "*) echo push >> "$FIXTURE_GIT_STEPS" ;;
esac
`
	if err := os.WriteFile(filepath.Join(root, "git"), []byte(stub), 0o700); err != nil {
		t.Fatal(err)
	}
	gitSteps := filepath.Join(root, "git-steps")
	t.Setenv("PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FIXTURE_BASIC", base64.StdEncoding.EncodeToString([]byte("mca-controller:fixture-controller")))
	t.Setenv("FIXTURE_GIT_STEPS", gitSteps)

	var woodpeckerRemoved, forgejoRemoved bool
	runner := &removeParityRunner{runFn: func(name string, args []string) (string, string, error) {
		joined := strings.Join(args, " ")
		switch name {
		case "kubectl":
			switch {
			case strings.Contains(joined, "config get-contexts"):
				return cfg.KubeContext, "", nil
			case strings.Contains(joined, "/readyz"):
				return "ok", "", nil
			case strings.Contains(joined, "get nodes --no-headers"):
				return "node1 Ready control-plane 1d v1.30", "", nil
			case strings.Contains(joined, "get svc traefik"):
				return gateway, "", nil
			case strings.Contains(joined, "get secret mca-forgejo-token"):
				return base64.StdEncoding.EncodeToString([]byte("fixture-controller")), "", nil
			case strings.Contains(joined, "get cronjob renovate"):
				return "false", "", nil
			case strings.Contains(joined, "get jobs -o json"):
				return `{"items":[]}`, "", nil
			}
		case "curl":
			switch {
			case strings.Contains(joined, "/api/repos/lookup/"):
				if !strings.Contains(joined, "--resolve woodpecker.mca.local:80:"+gateway) {
					t.Error("l'API Woodpecker ne cible pas la passerelle")
				}
				if !woodpeckerRemoved {
					return "{\"id\":12}\n200", "", nil
				}
			case strings.Contains(joined, "/api/repos/12?remove=true"):
				woodpeckerRemoved = true
				return "{}\n200", "", nil
			case strings.Contains(joined, "/api/v1/repos/ci-admin/"+project):
				if !strings.Contains(joined, "--resolve forgejo.mca.local:80:"+gateway) {
					t.Error("l'API Forgejo ne cible pas la passerelle")
				}
				if strings.Contains(joined, "-X DELETE") {
					forgejoRemoved = true
					return "\n204", "", nil
				}
				return "{}\n200", "", nil
			case strings.Contains(joined, "/api/system/status"):
				return "{\"status\":\"UP\"}\n200", "", nil
			}
			return "{}\n404", "", nil
		}
		return "", "", nil
	}}
	var stderr bytes.Buffer
	RunRemoveProject(context.Background(), cfg, map[string]string{
		"CONFIRM_REMOVE_PROJECT": project,
	}, runner, project, nil, io.Discard, &stderr)
	if !woodpeckerRemoved || !forgejoRemoved {
		t.Fatal("le scénario doit suivre le retrait Woodpecker et Forgejo par leur API")
	}
	if got, _ := os.ReadFile(gitSteps); string(got) != "clone\npush\n" {
		t.Fatalf("clone et push doivent atteindre le même Forgejo que son API, étapes %q, diagnostic %q", got, stderr.String())
	}
}
