package ops

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func setupKeyRecoveryFile(t *testing.T, root, rel, data string) string {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestSetupRecoversOrRejectsRefusedOMLXKey(t *testing.T) {
	t.Parallel()
	backupPattern := regexp.MustCompile(`^mca\.key\.avant-mca\.[0-9]{8}-[0-9]{6}$`)

	type testCase struct {
		name           string
		checkOnly      bool
		serverKey      string
		mcaKey         string
		settingsAPIKey string
	}

	cases := []testCase{
		{
			name:           "dry-run-announces-copy",
			checkOnly:      true,
			serverKey:      "settings-valid-key-never-leak",
			mcaKey:         "stale-mca-key-never-leak",
			settingsAPIKey: "settings-valid-key-never-leak",
		},
		{
			name:           "accepted-key-untouched",
			serverKey:      "mca-valid-key-never-leak",
			mcaKey:         "mca-valid-key-never-leak",
			settingsAPIKey: "other-settings-key-never-leak",
		},
		{
			name:           "refused-copied-from-settings",
			serverKey:      "settings-valid-key-never-leak",
			mcaKey:         "stale-mca-key-never-leak",
			settingsAPIKey: "settings-valid-key-never-leak",
		},
		{
			name:           "refused-empty-settings-key",
			serverKey:      "unknown-dashboard-key-never-leak",
			mcaKey:         "stale-mca-key-never-leak",
			settingsAPIKey: "",
		},
		{
			name:           "refused-settings-key-also-rejected",
			serverKey:      "unknown-dashboard-key-never-leak",
			mcaKey:         "stale-mca-key-never-leak",
			settingsAPIKey: "stale-settings-key-never-leak",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := setupMacFixture(t)
			root := f.root
			if err := os.Remove(filepath.Join(root, ".local", "state", "omlx-preflight-ok")); err != nil {
				t.Fatal(err)
			}
			container := f.tools["container"]
			f.tools["container"] = func(call Command) error {
				if strings.Join(call.Args, " ") == "network inspect default" {
					return commandOutput(`[{"status":{"ipv4Gateway":"192.168.64.1"}}]`)(call)
				}
				return container(call)
			}
			f.env["MCA_STATE_FILE"] = filepath.Join(root, ".local", "state", "etat.json")
			f.env["MCA_MAC_HOSTS_FILE"] = filepath.Join(root, "hosts")
			f.env["MCA_SETUP_DISQUE"] = root
			f.env["MCA_SETUP_RAPPORT"] = filepath.Join(root, ".local", "state", "setup-report.txt")
			f.env["MCA_SETUP_ATTENTE_OMLX"] = "1"
			f.env["MCA_SETUP_PAUSE_RECHARGE"] = "0"
			f.env["CLUSTER_NAME"] = "mca-cluster"
			f.env["CONFIRM_SETUP"] = "1"
			f.env["MCA_APPLICATIONS_DIR"] = filepath.Join(root, "applications")
			f.env["MCA_DOWNLOADS_LIST"] = filepath.Join(root, "downloads.txt")
			f.env["MCA_DOWNLOADS_DIR"] = filepath.Join(root, "downloads")

			setupKeyRecoveryFile(t, root, "config/mca.env", "CLUSTER_NAME=mca-cluster\nOMLX_CODE_MODEL=Qwen3.5-9B-MLX-4bit\nOMLX_UI_MODEL=Qwen3.5-9B-MLX-4bit\n")
			setupKeyRecoveryFile(t, root, "config/Brewfile", "")
			setupKeyRecoveryFile(t, root, "config/projects.yaml", "projects: []\n")
			setupKeyRecoveryFile(t, root, "downloads.txt", "")
			setupKeyRecoveryFile(t, root, "hosts", "127.0.0.1 localhost\n")
			setupKeyRecoveryFile(t, root, "kernels/default.kernel-arm64", "kernel")

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer "+tc.serverKey {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				switch r.URL.Path {
				case "/v1/models":
					_, _ = fmt.Fprint(w, `{"data":[{"id":"Qwen3.5-9B-MLX-4bit"}]}`)
				case "/v1/chat/completions":
					_, _ = fmt.Fprint(w, `{"choices":[{"message":{"content":"pong","tool_calls":[{"id":"c1","type":"function","function":{"name":"mca_ping","arguments":"{\"value\":\"pong\"}"}}]}}]}`)
				default:
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer srv.Close()

			u, err := url.Parse(srv.URL)
			if err != nil {
				t.Fatal(err)
			}
			port, err := strconv.Atoi(u.Port())
			if err != nil {
				t.Fatal(err)
			}

			omlxDir := filepath.Join(root, "omlx-fixture")
			keyPath := filepath.Join(omlxDir, "mca.key")
			f.env["OMLX_BASE_URL"] = "http://192.168.64.1:" + u.Port() + "/v1"
			f.env["OMLX_BASE_PATH"] = omlxDir
			f.env["OMLX_API_KEY_FILE"] = keyPath

			setupKeyRecoveryFile(t, root, "omlx-fixture/mca.key", tc.mcaKey)
			setupKeyRecoveryFile(t, root, "omlx-fixture/settings.json", fmt.Sprintf(
				`{"auth":{"api_key":%q},"server":{"host":"127.0.0.1,192.168.64.1","port":%d},"model":{"model_dir":%q}}`,
				tc.settingsAPIKey, port, filepath.Join(omlxDir, "models"),
			))
			setupKeyRecoveryFile(t, root, "applications/oMLX.app/Contents/Info.plist", "fixture")

			f.env["MCA_SCRIPT1"] = filepath.Join(root, "later")
			f.tools[f.env["MCA_SCRIPT1"]] = func(Command) error {
				setupKeyRecoveryFile(t, root, "cache-ran", "")
				return commandFailure(1)
			}
			f.tools["plutil"] = commandOutput("0.7.2")
			f.tools["curl"] = func(call Command) error {
				if strings.Contains(strings.Join(call.Args, " "), "https://") {
					return nil
				}
				call.Name = "/usr/bin/curl"
				return (execRunner{}).Run(context.Background(), call)
			}
			args := []string{"--platform", "mac-kiac"}
			if tc.checkOnly {
				args = append(args, "--check")
			}
			var stdout, stderr bytes.Buffer
			rc := f.runSetup(args, strings.NewReader(""), &stdout, &stderr)
			combined := stdout.String() + "\n" + stderr.String()
			reportBytes, _ := os.ReadFile(filepath.Join(root, ".local", "state", "setup-report.txt"))
			allLogs := combined + "\n" + string(reportBytes)

			for _, secret := range []string{tc.serverKey, tc.mcaKey, tc.settingsAPIKey} {
				if secret != "" && strings.Contains(allLogs, secret) {
					t.Fatalf("fuite de clé dans la sortie ou le rapport (%s)", tc.name)
				}
			}

			entries, err := os.ReadDir(omlxDir)
			if err != nil {
				t.Fatal(err)
			}
			var backups []string
			for _, e := range entries {
				if backupPattern.MatchString(e.Name()) {
					backups = append(backups, e.Name())
				}
			}
			_, cacheErr := os.Stat(filepath.Join(root, "cache-ran"))
			_, markErr := os.Stat(filepath.Join(root, ".local", "state", "omlx-preflight-ok"))
			currentKey, _ := os.ReadFile(keyPath)
			keyStat, keyStatErr := os.Stat(keyPath)

			switch tc.name {
			case "dry-run-announces-copy":
				if rc != 0 {
					t.Fatalf("essai à blanc attendu GO (0), obtenu %d\n%s", rc, combined)
				}
				if !strings.Contains(stdout.String(), "la clé de ses réglages sera copiée dans le fichier de clé de MCA") {
					t.Errorf("annonce :338 absente de l'essai à blanc :\n%s", stdout.String())
				}
				if string(currentKey) != tc.mcaKey {
					t.Errorf("essai à blanc a modifié le fichier de clé")
				}
				if len(backups) != 0 {
					t.Errorf("essai à blanc a créé une sauvegarde : %v", backups)
				}
			case "accepted-key-untouched":
				if cacheErr != nil || markErr != nil {
					t.Fatalf("clé acceptée : étape 6 ou suite non atteinte\n%s", combined)
				}
				if !strings.Contains(stdout.String(), "la clé de MCA est acceptée par oMLX") {
					t.Errorf("ligne 'acceptée' absente :\n%s", stdout.String())
				}
				if string(currentKey) != tc.mcaKey || len(backups) != 0 {
					t.Errorf("clé acceptée modifiée ou renommée : backups=%v", backups)
				}
			case "refused-copied-from-settings":
				if cacheErr != nil || markErr != nil {
					t.Fatalf("reprise depuis auth.api_key : étape 6 ou suite non atteinte\n%s", combined)
				}
				if len(backups) != 1 {
					t.Fatalf("sauvegarde <fichier>.avant-mca.<AAAAMMJJ-HHMMSS> attendue, obtenu %v", backups)
				}
				oldContent, err := os.ReadFile(filepath.Join(omlxDir, backups[0]))
				if err != nil || string(oldContent) != tc.mcaKey {
					t.Errorf("contenu de la sauvegarde inattendu")
				}
				if keyStatErr != nil || keyStat.Mode().Perm() != 0600 {
					t.Errorf("permissions 0600 attendues sur le fichier de clé, obtenu %v (err=%v)", keyStat.Mode().Perm(), keyStatErr)
				}
				if string(currentKey) != tc.settingsAPIKey || strings.HasSuffix(string(currentKey), "\n") {
					t.Errorf("clé écrite inattendue ou avec saut de ligne")
				}
				wantLine := fmt.Sprintf("la clé d'oMLX (de ses réglages) est écrite dans %s (l'ancien fichier, s'il existait, est gardé : api_key.avant-mca.<date>)", keyPath)
				if !strings.Contains(stdout.String(), wantLine) {
					t.Errorf("message :758 absent :\n%s", stdout.String())
				}
			case "refused-empty-settings-key":
				if rc != 1 {
					t.Fatalf("attendu code 1, obtenu %d\n%s", rc, combined)
				}
				if !os.IsNotExist(cacheErr) {
					t.Errorf("étape 8 exécutée malgré auth.api_key vide")
				}
				wantMsg := fmt.Sprintf("oMLX refuse la clé de MCA (%s) et n'a aucune clé dans ses réglages (auth.api_key) : mettez dans %s la clé d'oMLX (tableau de bord d'oMLX, ou pbcopy), puis relancez mca-platform setup", keyPath, keyPath)
				if !strings.Contains(allLogs, wantMsg) {
					t.Errorf("message :753 absent :\n%s", allLogs)
				}
				if len(backups) != 0 || string(currentKey) != tc.mcaKey {
					t.Errorf("ancien fichier modifié malgré auth.api_key vide : backups=%v", backups)
				}
			case "refused-settings-key-also-rejected":
				if rc != 1 {
					t.Fatalf("attendu code 1, obtenu %d\n%s", rc, combined)
				}
				if !os.IsNotExist(cacheErr) {
					t.Errorf("étape 8 exécutée malgré clé des réglages refusée")
				}
				if len(backups) != 1 {
					t.Fatalf("sauvegarde attendue avant revérification, obtenu %v", backups)
				}
				if keyStatErr != nil || keyStat.Mode().Perm() != 0600 {
					t.Errorf("permissions 0600 attendues, obtenu %v (err=%v)", keyStat.Mode().Perm(), keyStatErr)
				}
				if string(currentKey) != tc.settingsAPIKey || strings.HasSuffix(string(currentKey), "\n") {
					t.Errorf("clé des réglages non écrite sans saut de ligne")
				}
				wantMsg := fmt.Sprintf("oMLX refuse aussi la clé principale de ses propres réglages : vérifiez la clé dans le tableau de bord d'oMLX et dans %s, puis relancez mca-platform setup", keyPath)
				if !strings.Contains(allLogs, wantMsg) {
					t.Errorf("message :757 absent :\n%s", allLogs)
				}
			}
		})
	}
}
