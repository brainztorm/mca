package day0

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenovateRepositoryEscapingMatchesJQ(t *testing.T) {
	cfg := newTestDay0Config(t, setupFixtureRepo(t))
	r := newFakeInstallRunner()
	r.onKubectl = func(_ []string, _ string) (string, string, error) {
		return `["app"]`, "", nil
	}
	repo := "owner/literal\\u2028-control\x7f-separators\u2028\u2029"
	config, err := RenderRenovateConfig(t.Context(), cfg, r, []Project{{Name: "app", Repo: repo}})
	if err != nil {
		t.Fatal(err)
	}
	want := `"owner/literal\\u2028-control\u007f-separators` + "\u2028\u2029" + `"`
	if !strings.Contains(config, want) {
		t.Errorf("les octets publiés pour le dépôt diffèrent de jq pour DEL et les séparateurs Unicode")
	}
}

func TestPublishedRenovateConfiguration(t *testing.T) {
	for _, mode := range []string{"normal", "fresh"} {
		t.Run(mode, func(t *testing.T) {
			cfg := newTestDay0Config(t, setupFixtureRepo(t))
			r := newFakeInstallRunner()
			r.setSecret("mca-system", "mca-forgejo-token", nil, map[string]string{"token": "test"})
			r.onKubectl = func(args []string, _ string) (string, string, error) {
				cmd := strings.Join(args, " ")
				switch {
				case strings.Contains(cmd, "get configmap mca-validated-projects"):
					if mode == "fresh" {
						return "", "", nil
					}
					return `["another-app","demo-app","demo-mcs-public"]`, "", nil
				}
				return "", "", nil
			}
			projects := []Project{
				{Name: "demo-app", Repo: "ci-admin/demo-app"},
				{Name: "unchecked", Repo: "ci-admin/unchecked"},
				{Name: "demo-mcs-public", Repo: "ci-admin/demo-mcs-public"},
				{Name: "another-app", Repo: "other/another-app"},
			}
			if err := deployMCASystem(context.Background(), cfg, r, projects); err != nil {
				t.Fatal(err)
			}
			var config, validated string
			for _, doc := range r.appliedDocs {
				var cm struct {
					Metadata struct{ Name string }
					Data     map[string]string
				}
				if err := json.Unmarshal([]byte(doc), &cm); err != nil {
					continue
				}
				switch cm.Metadata.Name {
				case "renovate-config":
					config = cm.Data["config.json"]
				case "mca-validated-projects":
					validated = cm.Data["projects"]
				}
			}
			for _, call := range r.calls {
				if strings.Contains(strings.Join(call.Args, " "), "create configmap mca-validated-projects --from-literal=projects=[]") {
					validated = "[]"
				}
			}
			if mode == "fresh" {
				var v struct{ Repositories []string }
				if validated != "[]" || json.Unmarshal([]byte(config), &v) != nil || v.Repositories == nil || len(v.Repositories) != 0 {
					t.Fatalf("validated %q, config %s", validated, config)
				}
				return
			}
			if validated != "" {
				t.Fatalf("liste validée écrasée : %s", validated)
			}
			want, err := os.ReadFile(filepath.Join("testdata", "renovate-"+mode+".json"))
			if err != nil {
				t.Fatal(err)
			}
			// Captures de renovate_config_live en Bash, dans l'ordre des contrats
			// et telles qu'elles sont publiées dans .data["config.json"].
			if config != string(want) {
				t.Fatalf("configuration différente du Bash en mode %s : reçu %q, attendu %q", mode, config, want)
			}
		})
	}
}

