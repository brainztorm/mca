package ops

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestSetupInstallsOrResumesOMLXAndVerifiesLocalModel(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"new", "existing", "bad-preflight", "port-in-use"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			f := setupMacFixture(t)
			root := f.root
			f.env["TMPDIR"] = root
			setupFile := func(rel, data string) {
				t.Helper()
				p := filepath.Join(root, rel)
				if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Remove(filepath.Join(root, ".local/state/omlx-preflight-ok")); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			base := "omlx-fixture"
			f.env["OMLX_BASE_PATH"] = filepath.Join(root, base)
			f.env["OMLX_API_KEY_FILE"] = filepath.Join(root, base, "mca.key")
			app := "applications/oMLX.app"
			f.env["MCA_APPLICATIONS_DIR"] = filepath.Join(root, "applications")
			downloads := "incoming"
			f.env["MCA_DOWNLOADS_DIR"] = filepath.Join(root, downloads)
			model := "mlx-community/Qwen3.5-9B-MLX-4bit"
			setupFile(downloads+"/omlx/oMLX-0.7.2-macos26-27.dmg", "dummy")
			setupFile(downloads+"/models/"+model+"/config.json", "model-data")
			f.env["CONFIRM_SETUP"] = "1"
			f.env["MCA_SETUP_ATTENTE_OMLX"] = "1"
			f.env["MCA_SETUP_PAUSE_RECHARGE"] = "0"
			f.env["MCA_SCRIPT1"] = filepath.Join(root, "later")
			f.tools[f.env["MCA_SCRIPT1"]] = func(Command) error {
				setupFile("cache-ran", "")
				return commandFailure(1)
			}
			f.tools["cp"] = func(call Command) error {
				call.Name = "/bin/cp"
				return (execRunner{}).Run(context.Background(), call)
			}
			f.tools["lsof"] = func(call Command) error {
				if mode == "port-in-use" {
					return commandOutput("busy")(call)
				}
				return nil
			}
			cli := func(call Command) error {
				setupFile("omlx-commands", call.Args[0]+"\n")
				setupFile("server-started", "")
				return nil
			}
			setupFile("media/oMLX.app/Contents/Info.plist", "fixture")
			setupFile("media/oMLX.app/Contents/MacOS/omlx-cli", "fixture")
			f.tools["hdiutil"] = func(call Command) error {
				if len(call.Args) == 0 || call.Args[0] != "attach" {
					return nil
				}
				mount := slices.Index(call.Args, "-mountpoint")
				if mount < 0 || mount+1 == len(call.Args) {
					t.Fatalf("point de montage absent : %q", call.Args)
				}
				return (execRunner{}).Run(context.Background(), Command{
					Name: "/bin/cp", Args: []string{"-R", filepath.Join(root, "media/oMLX.app"), call.Args[mount+1] + "/"},
				})
			}
			f.tools["plutil"] = commandOutput("0.7.2")
			// The fake service validates the disposable MCA credential, including for its model reload route.
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if _, err := os.Stat(filepath.Join(root, "server-started")); err != nil {
					w.WriteHeader(503)
					return
				}
				token, _ := os.ReadFile(filepath.Join(root, base, "mca.key"))
				if len(token) == 0 || r.Header.Get("Authorization") != "Bearer "+string(token) {
					w.WriteHeader(401)
					return
				}
				switch r.URL.Path {
				case "/v1/models":
					if _, err := os.Stat(filepath.Join(root, base, "models", model, "config.json")); err == nil {
						_, _ = fmt.Fprint(w, `{"data":[{"id":"Qwen3.5-9B-MLX-4bit"}]}`)
					} else {
						_, _ = fmt.Fprint(w, `{"data":[]}`)
					}
				case "/admin/api/reload":
					_, _ = fmt.Fprint(w, "{}")
				case "/v1/chat/completions":
					if mode == "bad-preflight" {
						w.WriteHeader(500)
					} else {
						_, _ = fmt.Fprint(w, `{"choices":[{"message":{"tool_calls":[{}]}}]}`)
					}
				default:
					w.WriteHeader(404)
				}
			}))
			defer srv.Close()
			endpoint, _ := url.Parse(srv.URL)
			port, _ := strconv.Atoi(endpoint.Port())
			f.env["OMLX_BASE_URL"] = "http://192.168.64.1:" + endpoint.Port() + "/v1"
			f.tools["curl"] = func(call Command) error {
				if strings.Contains(strings.Join(call.Args, " "), "https://") {
					return nil
				}
				call.Name = "/usr/bin/curl"
				return (execRunner{}).Run(context.Background(), call)
			}
			finalCLI, err := filepath.EvalSymlinks(filepath.Dir(root))
			if err != nil {
				t.Fatal(err)
			}
			f.tools[filepath.Join(finalCLI, filepath.Base(root), app, "Contents/MacOS/omlx-cli")] = cli
			f.tools[filepath.Join(root, app, "Contents/MacOS/omlx-cli")] = cli
			if mode == "existing" {
				setupFile("server-started", "yes")
				setupFile(base+"/mca.key", "fixture-key")
				setupFile(base+"/settings.json", fmt.Sprintf(`{"auth":{"api_key":"different-example"},"server":{"host":"127.0.0.1","port":%d},"foreign":{"keep":true}}`, port))
				setupFile(app+"/Contents/Info.plist", "fixture")
				if err := os.MkdirAll(filepath.Join(root, app, "Contents/MacOS"), 0700); err != nil {
					t.Fatal(err)
				}
				setupFile(app+"/Contents/MacOS/omlx-cli", "fixture")
			}
			var out bytes.Buffer
			f.runSetup([]string{"--platform", "mac-kiac"}, nil, &out, &out)
			_, cacheErr := os.Stat(filepath.Join(root, "cache-ran"))
			_, markErr := os.Stat(filepath.Join(root, ".local/state/omlx-preflight-ok"))
			raw, _ := os.ReadFile(filepath.Join(root, base, "settings.json"))
			if mode == "port-in-use" {
				if !os.IsNotExist(cacheErr) || !strings.Contains(out.String(), "déjà pris") || len(raw) != 0 {
					t.Errorf("port occupé : %s", &out)
				}
				return
			}
			if mode == "bad-preflight" {
				if !os.IsNotExist(cacheErr) || !os.IsNotExist(markErr) || !strings.Contains(out.String(), "préflight local") {
					t.Errorf("préflight échoué : %s", &out)
				}
				return
			}
			if cacheErr != nil || markErr != nil {
				t.Fatalf("préflight ou cache absent : %s", &out)
			}
			var doc struct {
				Server struct {
					Host string
					Port int
				}
				Foreign struct{ Keep bool }
			}
			if json.Unmarshal(raw, &doc) != nil || doc.Server.Port != port || doc.Server.Host != "127.0.0.1,192.168.64.1" {
				t.Fatal("réglages du service incompatibles")
			}
			key, _ := os.ReadFile(filepath.Join(root, base, "mca.key"))
			if len(key) == 0 || strings.Contains(out.String(), string(key)) {
				t.Fatal("clé manquante ou affichée")
			}
			data, _ := os.ReadFile(filepath.Join(root, base, "models", model, "config.json"))
			if string(data) != "model-data" {
				t.Fatal("modèle non copié")
			}
			trace, _ := os.ReadFile(filepath.Join(root, "omlx-commands"))
			if mode == "existing" {
				backup, _ := os.ReadFile(filepath.Join(root, base, "settings.json.avant-mca"))
				if len(backup) == 0 || !doc.Foreign.Keep || string(key) != "fixture-key" || string(trace) != "restart\n" {
					t.Errorf("reprise : réglages, clé autorisée, sauvegarde ou redémarrage incorrect")
				}
			} else if string(trace) != "start\n" {
				t.Error("service neuf non démarré")
			}
		})
	}
}
