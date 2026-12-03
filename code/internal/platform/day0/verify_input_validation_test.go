package day0

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifyChecksInputsBeforeTheReport(t *testing.T) {
	for _, test := range []string{"valid", "bad interval", "missing values", "missing executable", "unreadable projects"} {
		t.Run(test, func(t *testing.T) {
			f := newVerifyFamilyFixture(t)
			bin := t.TempDir()
			t.Setenv("PATH", bin)
			for _, cmd := range strings.Fields("kiac container helm kubectl jq curl openssl shasum tar git ruby base64") {
				if cmd == "helm" && test == "missing executable" {
					continue
				}
				if err := os.WriteFile(filepath.Join(bin, cmd), []byte("fixture"), 0700); err != nil {
					t.Fatal(err)
				}
			}
			env := f.cfg.Env
			env["OMLX_BASE_URL"] = "http://127.0.0.1:8000/v1"
			env["OMLX_CODE_MODEL"] = "fixture-code"
			env["OMLX_UI_MODEL"] = "fixture-ui"
			env["MCA_DEMARRAGE_EN_COURS"] = "1"
			env["INFRA_APPS"] = "mca-root"
			if test != "missing values" {
				writeVerifyFamilyFile(t, f.cfg.ValuesFile, []byte("{}"))
			}
			if test == "bad interval" {
				env["RENOVATE_INTERVAL_MINUTES"] = "oops"
				delete(env, "MCA_DEMARRAGE_EN_COURS")
			}
			if test == "unreadable projects" {
				writeVerifyFamilyFile(t, f.cfg.ProjectsConfigFile, []byte("projects: ["))
			}
			original := f.runner.fn
			f.runner.fn = func(name string, args ...string) (string, string, error) {
				command := strings.Join(args, " ")
				if name == "container" && command == "system status" {
					return familyOutput("running")
				}
				if test == "bad interval" {
					if name == "kubectl" && strings.Contains(command, "/readyz") || name == "env" {
						t.Error("le démarrage d'une plateforme a été tenté avant validation des entrées")
						return "", "", errors.New("plateforme arrêtée")
					}
				}
				return original(name, args...)
			}
			var out, errBuf bytes.Buffer
			rc := RunDay0Context(t.Context(), []string{"--platform", "macos-kiac", "--root", f.cfg.RootDir, "--verify"}, env, f.runner, nil, &out, &errBuf)
			all := out.String() + errBuf.String()
			if !strings.Contains(all, "Vérification des entrées et des prérequis") {
				t.Error("début du préflight absent")
			}
			if test == "valid" {
				if rc != 0 || !strings.Contains(all, "Entrées valides, prérequis présents.") {
					t.Errorf("validation absente ou code %d, %s", rc, errBuf.String())
				}
				return
			}
			cause := map[string]string{"bad interval": "RENOVATE_INTERVAL_MINUTES", "missing values": "forgejo-values.yaml", "missing executable": "helm", "unreadable projects": "projects.yaml"}[test]
			if rc != 1 || !strings.Contains(errBuf.String(), cause) || strings.Contains(all, "Contrôles non destructifs") {
				t.Errorf("refus requis avant vérification pour %s, code %d", cause, rc)
			}
		})
	}
}
