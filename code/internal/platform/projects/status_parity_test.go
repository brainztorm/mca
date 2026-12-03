package projects

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStatusParityH171H173(t *testing.T) {
	t.Run("H171_observe_status_populates_all_fields", func(t *testing.T) {
		fjSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte("[]"))
		}))
		defer fjSrv.Close()

		wpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Path {
			case "/api/user":
				_, _ = w.Write([]byte(`{"login":"ci-admin"}`))
			case "/api/repos/lookup/ci-admin/demo-app":
				_, _ = w.Write([]byte(`{"id":7,"active":true}`))
			case "/api/repos/7/pipelines":
				_, _ = w.Write([]byte(`[]`))
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		defer wpSrv.Close()

		ctrlSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Path {
			case "/api/state":
				_, _ = w.Write([]byte(`{"tasks":{},"halted":{},"demo_hold":{},"security_debt":{}}`))
			case "/healthz":
				_, _ = w.Write([]byte(`{"status":"ok","accelerated":true}`))
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		defer ctrlSrv.Close()

		deps := &Deps{
			Config: Config{
				Root:              t.TempDir(),
				AdminUser:         "ci-admin",
				ForgejoHost:       "forgejo.mca.local",
				ForgejoBaseURL:    fjSrv.URL,
				WoodpeckerHost:    "woodpecker.mca.local",
				WoodpeckerBaseURL: wpSrv.URL,
				WoodpeckerToken:   "wp-tok",
				SonarHost:         "sonarqube.mca.local",
				ControllerBaseURL: ctrlSrv.URL,
			},
			HTTPClient:    fjSrv.Client(),
			EnsureCluster: func(bool, *Config) error { return nil },
			RunKubectl: func(args ...string) (string, error) {
				joined := strings.Join(args, " ")
				switch {
				case strings.Contains(joined, "get configmap mca-recette-accelere"):
					return `{"data":{"env":"[]","schedule":"*/15 * * * *"}}`, nil
				case strings.Contains(joined, "get cronjob renovate"):
					return "*/1 * * * *", nil
				case strings.Contains(joined, "get deploy mca-controller"):
					return `{"spec":{"template":{"spec":{"containers":[{"env":[` +
						`{"name":"RENOVATE_INTERVAL_MINUTES","value":"1"},` +
						`{"name":"CONTROLLER_POLL_SECONDS","value":"5"},` +
						`{"name":"READINESS_TIMEOUT_OVERRIDE_SECONDS","value":"90"},` +
						`{"name":"INFRA_RETRY_DELAY_SECONDS","value":"10"},` +
						`{"name":"PROD_SCAN_INTERVAL_SECONDS","value":"120"},` +
						`{"name":"SECURITY_REMINDER_SECONDS","value":"120"},` +
						`{"name":"PREVIEW_MAX_AGE_SECONDS","value":"600"},` +
						`{"name":"MCA_ACCELERATED","value":"1"}` +
						`]}]}}}}`, nil
				case strings.Contains(joined, "get configmap renovate-config"):
					return `{"prHourlyLimit":0,"lockFileMaintenance":{"schedule":["at any time"]}}`, nil
				case strings.Contains(joined, "get configmap mca-recette-pannes"):
					return `{"data":{"osv":"1700000000"}}`, nil
				case strings.Contains(joined, "get nodes"):
					return `{"items":[` +
						`{"status":{"conditions":[{"type":"Ready","status":"True"}]}},` +
						`{"status":{"conditions":[{"type":"Ready","status":"False"}]}}` +
						`]}`, nil
				case strings.Contains(joined, "get ns -o name"):
					return "namespace/default\nnamespace/demo-app-preview-pr42\nnamespace/mca-system\n", nil
				case strings.Contains(joined, "get configmap mca-plateforme-etat"):
					return `{"data":{"etat":"production","depuis":"1700000000"}}`, nil
				case strings.Contains(joined, "-n mca-system get jobs"):
					return `{"items":[{"metadata":{"name":"renovate-28901"},"status":{"succeeded":1,"completionTime":"2026-11-30T10:00:00Z"}}]}`, nil
				case strings.Contains(joined, "-n mca-workers get jobs"):
					return "repair-demo-app-42-abc   1/1   20s   2m\nrepair-other-1-def       1/1   10s   5m\n", nil
				case strings.Contains(joined, "get deploy demo-app"):
					if strings.Contains(joined, "readyReplicas") {
						return "1", nil
					}
					return "registry.local/demo-app:v1", nil
				default:
					return "", nil
				}
			},
		}

		var jsonBuf bytes.Buffer
		if err := ObserveStatus(deps, "demo-app", true, &jsonBuf); err != nil {
			t.Fatalf("ObserveStatus json : %v", err)
		}
		var doc struct {
			Tempo         string   `json:"tempo"`
			Pannes        string   `json:"pannes"`
			PannesActives []string `json:"pannes_actives"`
			Preprods      []string `json:"preproductions"`
			Noeuds        *struct {
				Prets int `json:"prets"`
				Total int `json:"total"`
			} `json:"noeuds"`
			Plateforme *struct {
				Etat          string `json:"etat"`
				Depuis        int64  `json:"depuis"`
				FinTestPrevue int64  `json:"fin_test_prevue"`
			} `json:"plateforme"`
			RenovateJob *struct {
				Name   string `json:"name"`
				Status string `json:"status"`
				Time   string `json:"time"`
			} `json:"renovate_job"`
			JobsReparation []string `json:"jobs_reparation"`
		}
		if err := json.Unmarshal(jsonBuf.Bytes(), &doc); err != nil {
			t.Fatalf("json invalide : %v\n%s", err, jsonBuf.String())
		}
		if len(doc.Preprods) != 1 || doc.Preprods[0] != "demo-app-preview-pr42" {
			t.Errorf("preproductions attendu [demo-app-preview-pr42], obtenu %v", doc.Preprods)
		}
		if doc.Noeuds == nil || doc.Noeuds.Prets != 1 || doc.Noeuds.Total != 2 {
			t.Errorf("noeuds attendu {1,2}, obtenu %+v", doc.Noeuds)
		}
		if doc.Plateforme == nil || doc.Plateforme.Etat != "production" || doc.Plateforme.Depuis != 1700000000 {
			t.Errorf("plateforme attendue production/1700000000, obtenu %+v", doc.Plateforme)
		}
		if doc.RenovateJob == nil || doc.RenovateJob.Name != "renovate-28901" || doc.RenovateJob.Status != "réussi" {
			t.Errorf("renovate_job attendu renovate-28901/réussi, obtenu %+v", doc.RenovateJob)
		}
		if len(doc.JobsReparation) != 1 || !strings.Contains(doc.JobsReparation[0], "repair-demo-app-42-abc") {
			t.Errorf("jobs_reparation inattendu : %q", doc.JobsReparation)
		}

		var txtBuf bytes.Buffer
		if err := ObserveStatus(deps, "demo-app", false, &txtBuf); err != nil {
			t.Fatalf("ObserveStatus text : %v", err)
		}
		txt := txtBuf.String()
		for _, want := range []string{
			"Plateforme : EN PRODUCTION",
			"Préproductions actives : 1",
			"renovate-28901",
			"repair-demo-app-42-abc",
		} {
			if !strings.Contains(txt, want) {
				t.Errorf("sortie texte sans %q :\n%s", want, txt)
			}
		}
	})

	t.Run("H172_need_cluster_read_prechecks", func(t *testing.T) {
		t.Run("stopped_platform", func(t *testing.T) {
			d := (&Deps{
				Config: Config{
					Root:        t.TempDir(),
					ClusterName: "mca-cluster",
					KubeContext: "mca-cluster-context",
				},
				HasContext: func() bool { return true },
				RunKubectl: func(args ...string) (string, error) {
					if strings.Contains(strings.Join(args, " "), "/readyz") {
						return "", errors.New("connection refused")
					}
					return "", nil
				},
			}).normalize()
			err := d.EnsureCluster(false, &d.Config)
			if err == nil || !strings.Contains(err.Error(), "plateforme arrêtée : mca-platform platform start") {
				t.Fatalf("erreur plateforme arrêtée attendue, obtenu : %v", err)
			}
		})

		t.Run("missing_controller_token_refused", func(t *testing.T) {
			d := (&Deps{
				Config: Config{
					Root:        t.TempDir(),
					ClusterName: "mca-cluster",
					KubeContext: "mca-cluster-context",
				},
				HasContext: func() bool { return true },
				RunKubectl: func(args ...string) (string, error) {
					joined := strings.Join(args, " ")
					switch {
					case strings.Contains(joined, "/readyz"):
						return "ok", nil
					case strings.Contains(joined, "mca-installation"):
						return "", nil
					case strings.Contains(joined, "mca-forgejo-token"):
						return "", errors.New("not found")
					default:
						return "", nil
					}
				},
			}).normalize()
			err := d.EnsureCluster(false, &d.Config)
			if err == nil || !strings.Contains(err.Error(), "jeton du contrôleur introuvable (Secret mca-system/mca-forgejo-token) : relancez --finalize") {
				t.Fatalf("erreur jeton contrôleur absent attendue, obtenu : %v", err)
			}
		})

		t.Run("owner_mismatch_warns_on_read", func(t *testing.T) {
			root := t.TempDir()
			tokB64 := base64.StdEncoding.EncodeToString([]byte("ctrl-secret-tok"))
			var outBuf, errBuf bytes.Buffer
			d := &Deps{
				Config: Config{
					Root:        root,
					ClusterName: "mca-cluster",
					KubeContext: "mca-cluster-context",
					AdminUser:   "ci-admin",
				},
				HasContext: func() bool { return true },
				RunKubectl: func(args ...string) (string, error) {
					joined := strings.Join(args, " ")
					switch {
					case strings.Contains(joined, "/readyz"):
						return "ok", nil
					case strings.Contains(joined, "mca-installation"):
						return `{"data":{"directory":"/autre/dossier-mca","platform":"mca-cluster","context":"mca-cluster-context","installation_id":"id-1","source_commit":"abc","created_at":"2026-11-30T00:00:00Z"}}`, nil
					case strings.Contains(joined, "mca-forgejo-token"):
						return tokB64, nil
					default:
						return "", errors.New("stop-after-need-cluster")
					}
				},
			}
			_ = runProjectWith([]string{"status", "demo-app", "--json"}, nil, &outBuf, &errBuf, d)
			if !strings.Contains(errBuf.String(), "Attention : plateforme installée depuis /autre/dossier-mca") {
				t.Fatalf("avertissement de propriété en lecture absent de stderr : %q", errBuf.String())
			}
		})
	})

	t.Run("H173_loads_platform_config_and_validates_woodpecker_token", func(t *testing.T) {
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, "config"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(root, ".local", "secrets"), 0o700); err != nil {
			t.Fatal(err)
		}
		envContent := "CLUSTER_NAME=\"mca-cluster\"\nKUBE_CONTEXT=\"mca-cluster-context\"\nRENOVATE_INTERVAL_MINUTES=22\n"
		if err := os.WriteFile(filepath.Join(root, "config", "mca.env"), []byte(envContent), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("MCA_ROOT", root)
		t.Setenv("MCA_PLATFORM_DIR", root)
		t.Setenv("CLUSTER_NAME", "")
		t.Setenv("KUBE_CONTEXT", "")
		t.Setenv("CTX", "")
		t.Setenv("RENOVATE_INTERVAL_MINUTES", "")
		t.Setenv("WOODPECKER_TOKEN", "")
		t.Setenv("WOODPECKER_TOKEN_FILE", "")

		cfg := DefaultConfig()
		if cfg.ClusterName != "mca-cluster" || cfg.KubeContext != "mca-cluster-context" || cfg.RenovateInterval != 22 {
			t.Fatalf("config/mca.env non chargé : %+v", cfg)
		}


		// Jeton Woodpecker lu depuis .local/secrets/woodpecker-token.txt et vérifié par GET /api/user.
		wpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/api/user" && r.Header.Get("Authorization") == "Bearer valid-wp-tok" {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"login":"ci-admin"}`))
				return
			}
			w.WriteHeader(http.StatusUnauthorized)
		}))
		defer wpSrv.Close()

		tokPath := filepath.Join(root, ".local", "secrets", "woodpecker-token.txt")
		if err := os.WriteFile(tokPath, []byte("valid-wp-tok\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		dGood := (&Deps{
			Config: Config{
				Root:              root,
				WoodpeckerBaseURL: wpSrv.URL,
			},
			HTTPClient: wpSrv.Client(),
		}).normalize()
		tok, err := dGood.LoadWoodpeckerTok()
		if err != nil || tok != "valid-wp-tok" {
			t.Fatalf("jeton Woodpecker par défaut non chargé/validé : tok=%q err=%v", tok, err)
		}

		// Jeton refusé (HTTP 401 sur /api/user) : doit être rejeté.
		if err := os.WriteFile(tokPath, []byte("stale-wp-tok\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if gotTok, err := dGood.LoadWoodpeckerTok(); err == nil {
			t.Fatalf("jeton Woodpecker refusé (401) aurait dû être rejeté, obtenu %q", gotTok)
		}
	})
}
