package day0

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Les familles étrangères au sous-cas reçoivent une erreur de lecture simulée.
// Chaque cas vérifie la ligne ou la requête de sa famille, le verdict global pouvant rester en échec.
const verifyFamiliesGateway = "192.168.64.20"
const verifyFamiliesNode = "kiac-mca-cluster-control-plane"

func verifyFamiliesConfig(t *testing.T) *Config {
	t.Helper()
	root := setupFixtureRepo(t)
	return &Config{
		RootDir: root, Platform: PlatformMacOSKiac,
		ClusterName: "mca-cluster", KubeContext: "mca-cluster-context", GatewayNS: "kiac-gateway",
		AdminUser: "ci-admin", SonarAdminPass: "admin-test", DemoEnabled: true, SkipLLMPreflight: true,
		ForgejoHost: "forgejo.mca.local", WoodpeckerHost: "woodpecker.mca.local",
		SonarQubeHost: "sonarqube.mca.local", ArgoCDHost: "argocd.mca.local",
		ImagesDir:           filepath.Join(root, ".local", "offline-images"),
		ProjectsConfigFile:  filepath.Join(root, "config", "projects.yaml"),
		WoodpeckerTokenFile: filepath.Join(root, ".local", "secrets", "woodpecker-token.txt"),
		MacHostsFile:        filepath.Join(root, "system-hosts"),
		Env:                 map[string]string{"HOME": root, "VERIFY_ATTENTE_TEMOIN_SECONDES": "0"},
	}
}

func verifyFamiliesWrite(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
}

func runVerifyFamilies(t *testing.T, cfg *Config, reply func(string, []string) string) (string, string, []string) {
	t.Helper()
	fixtureProjects, err := os.ReadFile(cfg.ProjectsConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	runner := &fakeOpsRunner{fn: func(tool string, args ...string) (string, string, error) {
		if out := reply(tool, args); out != "" {
			return out, "", nil
		}
		command := strings.Join(args, " ")
		switch {
		case tool == "kubectl" && strings.HasPrefix(command, "config get-contexts "):
			return cfg.KubeContext + "\n", "", nil
		case tool == "kubectl" && strings.Contains(command, "get configmap mca-projects"):
			return string(fixtureProjects), "", nil
		case tool == "kubectl" && strings.Contains(command, "traefik") && strings.Contains(command, ".status.loadBalancer.ingress"):
			return verifyFamiliesGateway + "\n", "", nil
		default:
			return "", "", errors.New("appel hors du périmètre simulé")
		}
	}}
	var stdout, stderr bytes.Buffer
	Verify(context.Background(), cfg, runner, &stdout, &stderr)
	return stdout.String(), stderr.String(), runner.calls
}

func verifyFamiliesLine(output, mark string, fragments ...string) bool {
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if mark == "✖" && strings.HasPrefix(trimmed, "✗ ÉCHEC — ") {
			trimmed = "✖ " + strings.TrimPrefix(trimmed, "✗ ÉCHEC — ")
		}
		if !strings.HasPrefix(trimmed, mark) {
			continue
		}
		if !slices.ContainsFunc(fragments, func(fragment string) bool {
			return !strings.Contains(strings.ToLower(trimmed), strings.ToLower(fragment))
		}) {
			return true
		}
	}
	return false
}

func requireVerifyFamiliesLine(t *testing.T, output, mark string, fragments ...string) {
	t.Helper()
	if !verifyFamiliesLine(output, mark, fragments...) {
		t.Errorf("ligne %s contenant %q absente :\n%s", mark, fragments, output)
	}
}

func TestC114VerifyRepositoryChainsV01(t *testing.T) {
	for _, tc := range []struct {
		name, mark, detail string
		withoutToken       bool
	}{
		{name: "nominal", mark: "✔", detail: "webhook"},
		{name: "webhook-inactif", mark: "✖", detail: "webhook"},
		{name: "id-distant-divergent", mark: "✖", detail: "forge_remote_id"},
		{name: "sans-jeton", mark: "⏳", detail: "jeton", withoutToken: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := verifyFamiliesConfig(t)
			if !tc.withoutToken {
				verifyFamiliesWrite(t, cfg.WoodpeckerTokenFile, "wp-test\n")
			}
			out, _, calls := runVerifyFamilies(t, cfg, func(tool string, args []string) string {
				if tool != "curl" || len(args) == 0 {
					return ""
				}
				endpoint := args[len(args)-1]
				switch {
				case strings.HasSuffix(endpoint, "/api/user"):
					return "{\"login\":\"ci-admin\"}\n200\n"
				case strings.HasSuffix(endpoint, "/hooks"):
					active := !strings.Contains(endpoint, "/demo-app/") || tc.name != "webhook-inactif"
					return fmt.Sprintf("[{\"active\":%t,\"config\":{\"url\":\"http://woodpecker.mca.local/hook\"}}]\n200\n", active)
				case strings.Contains(endpoint, "/api/repos/lookup/ci-admin/"):
					id := "41"
					if strings.HasSuffix(endpoint, "/demo-app") && tc.name == "id-distant-divergent" {
						id = "73"
					}
					return fmt.Sprintf("{\"id\":1,\"active\":true,\"forge_remote_id\":%q}\n200\n", id)
				case strings.Contains(endpoint, "/api/v1/repos/ci-admin/"):
					return "{\"id\":41}\n200\n"
				default:
					return ""
				}
			})
			requireVerifyFamiliesLine(t, out, tc.mark, "ci-admin/demo-app", tc.detail)
			mark := "✔"
			if tc.withoutToken {
				mark = "⏳"
				if strings.Contains(strings.Join(calls, "\n"), "/api/repos/lookup/") {
					t.Error("rattachement Woodpecker interrogé sans jeton")
				}
			}
			for _, repo := range []string{"apps-gitops", "infra-gitops"} {
				requireVerifyFamiliesLine(t, out, mark, "ci-admin/"+repo, "webhook")
			}
		})
	}
}

func TestVerifyV01ChainDiagnosticsAndTokenIdentity(t *testing.T) {
	const repo = "ci-admin/demo-app"
	const activeHook = "[{\"active\":true,\"config\":{\"url\":\"http://woodpecker.mca.local/hook\"}}]\n200\n"
	for _, tc := range []struct {
		name, user, hooks, lookup, mark, detail string
		managed                                 bool
	}{
		{name: "webhooks illisibles", hooks: "{}\n503\n", mark: "✖", detail: "webhooks illisibles (HTTP 503)"},
		{name: "aucun webhook actif", hooks: "[]\n200\n", mark: "✖", detail: "aucun webhook actif"},
		{name: "dépôt inconnu", lookup: "{}\n404\n", mark: "✖", detail: "inconnu de Woodpecker"},
		{name: "Woodpecker injoignable", lookup: "{}\n503\n", mark: "✖", detail: "Woodpecker injoignable (HTTP 503)"},
		{name: "dépôt orphelin", lookup: "{\"active\":true}\n200\n", mark: "✖", detail: "orphelin (forge_remote_id absent"},
		{name: "utilisateur absent", user: "{}\n200\n", mark: "⏳", detail: "rattachement Woodpecker non contrôlé"},
		{name: "autre utilisateur géré", user: "{\"login\":\"bob\"}\n200\n", mark: "⏳", detail: "rattachement Woodpecker non contrôlé", managed: true},
		{name: "administrateur géré", managed: true, mark: "✔", detail: "rattaché au dépôt Forgejo"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := verifyFamiliesConfig(t)
			cfg.GitOpsManaged = tc.managed
			verifyFamiliesWrite(t, cfg.WoodpeckerTokenFile, "w p-test\n")
			out, _, calls := runVerifyFamilies(t, cfg, func(tool string, args []string) string {
				if tool != "curl" || len(args) == 0 {
					return ""
				}
				endpoint := args[len(args)-1]
				switch {
				case strings.HasSuffix(endpoint, "/api/user"):
					if !slices.Contains(args, "Authorization: Bearer wp-test") {
						t.Error("le jeton Woodpecker a conservé des blancs")
					}
					return firstNonEmpty(tc.user, "{\"login\":\"ci-admin\"}\n200\n")
				case strings.HasSuffix(endpoint, "/repos/"+repo+"/hooks"):
					return firstNonEmpty(tc.hooks, activeHook)
				case strings.HasSuffix(endpoint, "/hooks"):
					return activeHook
				case strings.HasSuffix(endpoint, "/api/repos/lookup/"+repo):
					return firstNonEmpty(tc.lookup, "{\"active\":true,\"forge_remote_id\":\"41\"}\n200\n")
				case strings.Contains(endpoint, "/api/v1/repos/"):
					return "{\"id\":41}\n200\n"
				default:
					return ""
				}
			})
			requireVerifyFamiliesLine(t, out, tc.mark, repo, tc.detail)
			if tc.mark == "⏳" && strings.Contains(strings.Join(calls, "\n"), "/api/repos/lookup/") {
				t.Error("un jeton refusé a servi à contrôler les rattachements")
			}
		})
	}
}

func TestC114VerifySonarV02(t *testing.T) {
	for _, tc := range []struct {
		name, status, gate, token, mark, detail string
		noSonar                                 bool
	}{
		{name: "nominal", status: "UP", gate: "MCA", token: "k8s-valid", mark: "✔", detail: "jeton du contrôleur"},
		{name: "secret-kubernetes-perime", status: "UP", gate: "MCA", token: "k8s-expired", mark: "✖", detail: "jeton du contrôleur"},
		{name: "sonar-down", status: "DOWN", gate: "MCA", token: "k8s-valid", mark: "✖", detail: "indisponible"},
		{name: "porte-par-defaut-differente", status: "UP", gate: "Other", token: "k8s-valid", mark: "✖", detail: "porte"},
		{name: "aucun-projet-sonar", noSonar: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := verifyFamiliesConfig(t)
			verifyFamiliesWrite(t, cfg.WoodpeckerTokenFile, "wp-test\n")
			verifyFamiliesWrite(t, filepath.Join(cfg.RootDir, ".local", "secrets", "sonar-token.txt"), "local-valid\n")
			if tc.noSonar {
				verifyFamiliesWrite(t, cfg.ProjectsConfigFile, "projects: []\n")
			}
			out, _, calls := runVerifyFamilies(t, cfg, func(tool string, args []string) string {
				command := strings.Join(args, " ")
				switch {
				case tool == "kubectl" && strings.Contains(command, "get secret mca-sonar-token"):
					encoded := base64.StdEncoding.EncodeToString([]byte(tc.token))
					if slices.Contains(args, "json") {
						return fmt.Sprintf(`{"data":{"token":%q}}`, encoded)
					}
					return encoded
				case tool == "curl" && strings.Contains(command, "/api/system/status"):
					if !strings.Contains(command, "-m 15") || slices.Contains(args, "-u") {
						t.Error("le statut Sonar doit être lu sans authentification et dans un délai de 15 s")
					}
					return fmt.Sprintf("{\"status\":%q}\n200\n", tc.status)
				case tool == "curl" && strings.Contains(command, "/api/qualitygates/list"):
					if !strings.Contains(command, "-m 15") || !slices.Contains(args, "admin:"+cfg.SonarAdminPass) {
						t.Error("la porte Sonar doit être lue en administrateur et dans un délai de 15 s")
					}
					return fmt.Sprintf("{\"qualitygates\":[{\"name\":%q,\"isDefault\":true}]}\n200\n", tc.gate)
				case tool == "curl" && strings.Contains(command, "/api/authentication/validate"):
					valid := slices.Contains(args, "k8s-valid:") || slices.Contains(args, "local-valid:")
					return fmt.Sprintf("{\"valid\":%t}\n200\n", valid)
				case tool == "curl" && strings.Contains(command, "/api/user"):
					return "{\"login\":\"ci-admin\"}\n200\n"
				case tool == "curl" && strings.Contains(command, "/api/secrets"):
					return "[{\"name\":\"sonar_token\"}]\n200\n"
				default:
					return ""
				}
			})
			trace := strings.Join(calls, "\n")
			if tc.noSonar {
				if strings.Contains(trace, "/api/system/status") || strings.Contains(trace, "get secret mca-sonar-token") {
					t.Error("contrôle Sonar joué sans projet Sonar")
				}
				return
			}
			requireVerifyFamiliesLine(t, out, tc.mark, "SonarQube", tc.detail)
			if tc.name == "nominal" {
				requireVerifyFamiliesLine(t, out, "✔", "Woodpecker", "sonar_token")
			}
			if tc.name == "secret-kubernetes-perime" && (!strings.Contains(trace, "k8s-expired:") || strings.Contains(trace, "local-valid:")) {
				t.Error("la validation doit utiliser le Secret Kubernetes, malgré le fichier local valide")
			}
		})
	}
}

func TestVerifyV01V02UseTheFolderContract(t *testing.T) {
	cfg := verifyFamiliesConfig(t)
	out, _, calls := runVerifyFamilies(t, cfg, func(tool string, args []string) string {
		command := strings.Join(args, " ")
		switch {
		case tool == "kubectl" && strings.Contains(command, "get configmap mca-projects"):
			return "projects: []\n"
		case tool == "curl" && strings.Contains(command, "/repos/ci-admin/demo-app/hooks"):
			return "[{\"active\":true,\"config\":{\"url\":\"http://woodpecker.mca.local/hook\"}}]\n200\n"
		case tool == "curl" && strings.Contains(command, "/repos/ci-admin/demo-app"):
			return "{\"id\":41}\n200\n"
		case tool == "curl" && strings.Contains(command, "/api/system/status"):
			return "{\"status\":\"UP\"}\n200\n"
		default:
			return ""
		}
	})
	requireVerifyFamiliesLine(t, out, "⏳", "ci-admin/demo-app", "webhook présent")
	requireVerifyFamiliesLine(t, out, "✔", "SonarQube disponible")
	if slices.ContainsFunc(calls, func(call string) bool { return strings.Contains(call, "get configmap mca-projects") }) {
		t.Error("la vérification des projets a lu le contrat du cluster à la place du contrat local")
	}
}

func TestC114VerifySecurityDebtV03(t *testing.T) {
	for _, tc := range []struct {
		name, state, mark, detail string
	}{
		{name: "aucune-dette", state: `{"vulnerabilities":0,"quality_issues":0,"waiting_prs":[],"last_scan":"2026-11-29"}`, mark: "✔", detail: "aucune"},
		{name: "dette-ouverte", state: `{"vulnerabilities":2,"quality_issues":1,"waiting_prs":[41],"last_scan":"2026-11-29"}`, mark: "⚠", detail: "faille"},
		{name: "exception", state: `{"vulnerabilities":0,"quality_issues":0,"waiting_prs":[],"excepted":3,"last_scan":"2026-11-29"}`, mark: "⚠", detail: "allowed_vulnerabilities"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := verifyFamiliesConfig(t)
			state := `{"security_debt":{"demo-app":` + tc.state + `}}`
			out, warnings, calls := runVerifyFamilies(t, cfg, func(tool string, args []string) string {
				command := strings.Join(args, " ")
				if tool != "kubectl" || !strings.Contains(command, "/api/state") {
					return ""
				}
				if strings.Contains(command, "/healthz") {
					return "{\"status\":\"ok\",\"signature_key\":true,\"woodpecker_token\":true}\n" + state + "\n7200\n60\n1764460800\n"
				}
				return state + "\n"
			})
			requireVerifyFamiliesLine(t, out+"\n"+warnings, tc.mark, "dette de sécurité", "demo-app", tc.detail)
			if verifyFamiliesLine(out, "✖", "dette de sécurité", "demo-app") {
				t.Errorf("le constat de dette ne doit pas compter comme échec :\n%s", out)
			}
			if !slices.ContainsFunc(calls, func(call string) bool {
				return strings.Contains(call, "exec deploy/mca-controller -- sh -c") && strings.Contains(call, "/api/state")
			}) {
				t.Error("dette non lue par la commande C-124 du pod contrôleur")
			}
		})
	}
}

func TestVerifySecurityDebtF31Parity(t *testing.T) {
	run := func(t *testing.T, debtJSON string) string {
		t.Helper()
		cfg := verifyFamiliesConfig(t)
		runner := &fakeOpsRunner{fn: func(tool string, args ...string) (string, string, error) {
			if tool == "kubectl" && strings.Contains(strings.Join(args, " "), "/api/state") {
				return `{"security_debt":{"demo-app":` + debtJSON + `}}` + "\n", "", nil
			}
			return "", "", errors.New("unexpected")
		}}
		var out bytes.Buffer
		var summary StatusSummary
		verifySecurityDebt(context.Background(), cfg, runner, &summary, &out)
		return out.String()
	}

	t.Run("no-waiting-prs-omits-empty-suffix-and-cites-issue", func(t *testing.T) {
		got := run(t, `{"vulnerabilities":21,"quality_issues":0,"waiting_prs":[],"last_scan":"2026-12-01"}`)
		want := "  ⚠ dette de sécurité de demo-app : 21 faille(s) de dépendances connue(s), 0 problème(s) Sonar non corrigé(s) (voir l'issue « MCA — dette de sécurité »)\n"
		if got != want {
			t.Fatalf("F3-1 (sans PR en attente) :\ngot:  %q\nwant: %q", got, want)
		}
		if strings.Contains(got, "PR en attente") || strings.Contains(got, "PR de sécurité en attente") {
			t.Fatalf("F3-1 : suffixe PR vide affiché à tort : %q", got)
		}
	})

	t.Run("with-waiting-prs-includes-list-and-cites-issue", func(t *testing.T) {
		got := run(t, `{"vulnerabilities":1,"quality_issues":2,"waiting_prs":[42,43],"last_scan":"2026-12-01"}`)
		want := "  ⚠ dette de sécurité de demo-app : 1 faille(s) de dépendances connue(s), 2 problème(s) Sonar non corrigé(s), PR de sécurité en attente de décision : #42 #43 (voir l'issue « MCA — dette de sécurité »)\n"
		if got != want {
			t.Fatalf("F3-1 (avec PR en attente) :\ngot:  %q\nwant: %q", got, want)
		}
	})

	t.Run("excepted-cites-issue", func(t *testing.T) {
		got := run(t, `{"vulnerabilities":0,"quality_issues":0,"waiting_prs":[],"excepted":3,"last_scan":"2026-12-01"}`)
		if !strings.Contains(got, "allowed_vulnerabilities") || !strings.Contains(got, "(voir l'issue « MCA — dette de sécurité »)") {
			t.Fatalf("F3-1 (excepted) : renvoi issue manquant : %q", got)
		}
	})

	t.Run("scan-en-échec-et-correctif-prioritaire", func(t *testing.T) {
		got := run(t, `{"vulnerabilities":2,"last_scan":null,"scan_error":"registre indisponible","overdue_fixable":1}`)
		requireVerifyFamiliesLine(t, got, "⚠", "scan périodique de la production de demo-app", "registre indisponible", "la dette affichée peut être périmée")
		requireVerifyFamiliesLine(t, got, "⚠", "scan périodique de la production de demo-app", "aucun encore effectué")
		requireVerifyFamiliesLine(t, got, "⚠", "1 faille(s) de demo-app", "plus de 24 h", "à traiter en priorité", "PR Renovate ouvertes ou escaladées")
	})

	for _, tc := range []struct {
		cause     string
		fragments []string
	}{
		{"retry", []string{"fusionnée dans main mais pas encore en production", "nouvel essai automatique", "10 min au plus entre deux essais", "vérifiez Forgejo et le dépôt apps-gitops"}},
		{"rollback-pending", []string{"ne démarre pas en production", "retour arrière n'a pas encore pu être écrit", "projet arrêté", "retenté automatiquement", "vérifiez Forgejo et le dépôt apps-gitops"}},
		{"rollback", []string{"fusionnée dans main mais NON déployée", "retour arrière", "production est en retard sur main"}},
	} {
		t.Run(tc.cause, func(t *testing.T) {
			got := run(t, fmt.Sprintf(`{"last_scan":1,"undeployed_pr":42,"undeployed_cause":%q}`, tc.cause))
			requireVerifyFamiliesLine(t, got, "⚠", append([]string{"PR #42", "demo-app"}, tc.fragments...)...)
		})
	}
}

func TestC114VerifyVMDisksV04(t *testing.T) {
	for _, tc := range []struct{ name, blocks, mark, detail string }{
		{name: "normal", blocks: "40000000", mark: "✔", detail: "écart"},
		{name: "ecart-fantome-eleve", blocks: "145000000", mark: "⚠", detail: "fantôme"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := verifyFamiliesConfig(t)
			containerData := filepath.Join(cfg.RootDir, "container-data")
			cfg.Env["CONTAINER_DATA_DIR"] = containerData
			t.Setenv("CONTAINER_DATA_DIR", containerData)
			disk := filepath.Join(containerData, "containers", verifyFamiliesNode, "rootfs.ext4")
			if err := os.MkdirAll(filepath.Dir(disk), 0o700); err != nil {
				t.Fatal(err)
			}
			verifyFamiliesWrite(t, disk, "fixture")
			out, warnings, calls := runVerifyFamilies(t, cfg, func(tool string, args []string) string {
				command := strings.Join(args, " ")
				switch {
				case tool == "df" && strings.Contains(command, containerData):
					return "Filesystem 1024-blocks Used Available Capacity Mounted on\n/dev/disk 268000000 134000000 134000000 50% /\n"
				case tool == "stat" && strings.Contains(command, disk):
					return tc.blocks + "\n"
				case tool == "kubectl" && strings.Contains(command, "/api/v1/nodes/"+verifyFamiliesNode+"/proxy/stats/summary"):
					return `{"node":{"fs":{"usedBytes":8589934592}}}`
				case tool == "kubectl" && strings.Contains(command, "get nodes"):
					return verifyFamiliesNode + "\n"
				default:
					return ""
				}
			})
			requireVerifyFamiliesLine(t, out, "✔", "espace libre du Mac")
			requireVerifyFamiliesLine(t, out+"\n"+warnings, tc.mark, verifyFamiliesNode, tc.detail)
			if verifyFamiliesLine(out, "✖", "disque", verifyFamiliesNode) {
				t.Error("l’écart de disque doit rester une alerte informative")
			}
			for _, call := range calls {
				if strings.Contains(call, "fstrim") || strings.Contains(call, " debug node/") || strings.HasPrefix(call, "tmutil deletelocalsnapshots ") {
					t.Errorf("mutation pendant le contrôle des disques : %s", call)
				}
			}
		})
	}
}

func TestC114VerifyMacHostsV05(t *testing.T) {
	for _, tc := range []struct {
		name, mark string
		stale      bool
		private    bool
	}{
		{name: "quatre-noms-alignes", mark: "✔"},
		{name: "systeme-hors-terminal", mark: "⏳", stale: true},
		{name: "prive-en-retard", mark: "✖", stale: true, private: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := verifyFamiliesConfig(t)
			if tc.private {
				cfg.MacHostsFile = filepath.Join(cfg.RootDir, ".local", "hosts")
			}
			argoIP := verifyFamiliesGateway
			if tc.stale {
				argoIP = "192.168.64.99"
			}
			hosts := fmt.Sprintf("%s forgejo.mca.local\n%s woodpecker.mca.local\n%s sonarqube.mca.local\n%s argocd.mca.local\n", verifyFamiliesGateway, verifyFamiliesGateway, verifyFamiliesGateway, argoIP)
			verifyFamiliesWrite(t, cfg.MacHostsFile, hosts)
			out, _, _ := runVerifyFamilies(t, cfg, func(string, []string) string { return "" })
			requireVerifyFamiliesLine(t, out, tc.mark, cfg.MacHostsFile)
		})
	}
}

func TestVerifyV05ReportsObservedHostAndHonorsGatewayOverride(t *testing.T) {
	for _, current := range []string{"192.168.64.99", ""} {
		t.Run(firstNonEmpty(current, "absent"), func(t *testing.T) {
			cfg := verifyFamiliesConfig(t)
			cfg.TraefikLBIP = "192.168.64.21"
			hosts := "192.168.64.21 woodpecker.mca.local sonarqube.mca.local argocd.mca.local\n"
			if current != "" {
				hosts += current + " forgejo.mca.local\n"
			}
			verifyFamiliesWrite(t, cfg.MacHostsFile, hosts)
			out, _, _ := runVerifyFamilies(t, cfg, func(string, []string) string { return "" })
			requireVerifyFamiliesLine(t, out, "⏳", cfg.MacHostsFile, cfg.TraefikLBIP, "aujourd'hui : forgejo.mca.local → "+firstNonEmpty(current, "absent"))
		})
	}
}
