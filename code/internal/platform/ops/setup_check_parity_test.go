package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func setupCheckParityBase(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	binDir := filepath.Join(root, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, ".local", "state"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "config"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", root)
	t.Setenv("PATH", binDir)
	t.Setenv("MCA_PLATFORM_DIR", root)
	t.Setenv("MCA_BREW_PREFIX", root)
	t.Setenv("MCA_APPLICATIONS_DIR", filepath.Join(root, "apps"))
	t.Setenv("MCA_SETUP_DISQUE", root)
	t.Setenv("OMLX_BASE_PATH", filepath.Join(root, "omlx-base"))
	t.Setenv("OMLX_BASE_URL", "http://192.168.64.1:8000/v1")
	t.Setenv("OMLX_API_KEY_FILE", filepath.Join(root, ".local", "omlx.key"))
	t.Setenv("MCA_MAC_HOSTS_FILE", filepath.Join(root, "hosts"))
	t.Setenv("MCA_STATE_FILE", filepath.Join(root, "etat.json"))
	t.Setenv("KUBECONFIG", filepath.Join(root, "kubeconfig"))
	t.Setenv("CLUSTER_NAME", "mca-cluster")
	t.Setenv("KUBE_CONTEXT", "mca-cluster-context")
	t.Setenv("MCA_DOWNLOADS_LIST", filepath.Join(root, "downloads.txt"))
	t.Setenv("MCA_LAN_COMPUTERS", "")
	t.Setenv("MCA_LAN_PORT", "30080")
	if err := os.WriteFile(filepath.Join(root, "downloads.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".local", "omlx.key"), []byte("fixture-key"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".local", "state", "omlx-preflight-ok"), []byte("ok"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "omlx-base"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "omlx-base", "settings.json"),
		[]byte(`{"auth":{"api_key":"fixture-key"},"server":{"host":"127.0.0.1,192.168.64.1","port":8000}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	writeTool := func(name, body string) {
		if err := os.WriteFile(filepath.Join(binDir, name), []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	writeTool("uname", "echo arm64")
	writeTool("df", `printf 'disk size used avail\ndisk 5 1 200000000\n'`)
	writeTool("id", "echo 'staff admin'")
	writeTool("sw_vers", "echo '26.0'")
	writeTool("xcode-select", "exit 0")
	writeTool("brew", `exit 0`)
	writeTool("helm", "exit 0")
	writeTool("go", "echo 'go version go1.27.3 darwin/arm64'")
	writeTool("golangci-lint", "echo 'golangci-lint has version 2.15.0'")
	writeTool("crane", "exit 0")
	writeTool("arch", "exit 0")
	writeTool("plutil", "echo 0.7.2")
	writeTool("lsof", "exit 0")
	writeTool("curl", `case "$*" in
*https://*) exit 0;;
*"-K -"*) read -r h; case "$h" in *"Bearer fixture-key"*) case "$*" in *"%{http_code}"*) echo 200;; *) echo '{"data":[{"id":"Qwen3.5-9B-MLX-4bit"}]}';; esac;; *) echo 403;; esac;;
*) echo 401;;
esac`)
	writeTool("container", `case "$*" in
"system status") echo "paths.appRoot $HOME/engine";;
"system property list") printf '[build]\nrosetta = true\n';;
"network inspect default") echo '[{"status":{"ipv4Gateway":"192.168.64.1"}}]' ;;
esac`)
	if err := os.MkdirAll(filepath.Join(root, "engine", "kernels"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "engine", "kernels", "default.kernel-arm64"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	platScript := filepath.Join(binDir, "platform-status.sh")
	if err := os.WriteFile(platScript, []byte("#!/bin/sh\necho '{\"etat\":\"aucun-cluster\"}'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MCA_PLATEFORME_SCRIPT", platScript)
	return root
}

func TestSetupCheckParityH176H179(t *testing.T) {
	t.Run("H176_vm_gateway_mismatch_blocks", func(t *testing.T) {
		root := setupCheckParityBase(t)
		containerStub := filepath.Join(root, "bin", "container")
		if err := os.WriteFile(containerStub, []byte("#!/bin/sh\ncase \"$*\" in\n\"system status\") echo \"paths.appRoot $HOME/engine\";;\n\"system property list\") printf '[build]\\nrosetta = true\\n';;\n\"network inspect default\") echo '[{\"status\":{\"ipv4Gateway\":\"192.168.65.1\"}}]';;\nesac\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		rc := RunSetup([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out)
		got := out.String()
		if rc != 1 || !strings.Contains(got, "192.168.65.1") || !strings.Contains(got, "corrigez OMLX_BASE_URL") {
			t.Fatalf("H176: expected VM gateway blocker, rc=%d out=%s", rc, got)
		}
	})

	t.Run("H177_lan_port_free_and_taken", func(t *testing.T) {
		root := setupCheckParityBase(t)
		t.Setenv("MCA_LAN_COMPUTERS", "mca-cluster=aa:bb:cc:dd:ee:ff")
		t.Setenv("MCA_LAN_PORT", "30080")

		var out bytes.Buffer
		_ = RunSetup([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out)
		if !strings.Contains(out.String(), "le port 30080 du Mac est libre") {
			t.Fatalf("H177 (free): expected free LAN port notice, got:\n%s", out.String())
		}

		lsofStub := filepath.Join(root, "bin", "lsof")
		if err := os.WriteFile(lsofStub, []byte("#!/bin/sh\nprintf 'COMMAND PID USER\\nnginx 4242 root\\n'\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		out.Reset()
		rc := RunSetup([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out)
		got := out.String()
		if rc != 1 || !strings.Contains(got, "le port 30080 du Mac est pris par nginx (pid 4242)") || !strings.Contains(got, "MCA_LAN_PORT") {
			t.Fatalf("H177 (taken): expected LAN port blocker with proc/pid, rc=%d out=%s", rc, got)
		}
	})

	t.Run("H178_omlx_port_guidance_missing_dir_and_low_space", func(t *testing.T) {
		t.Run("port_guidance", func(t *testing.T) {
			root := setupCheckParityBase(t)
			if err := os.WriteFile(filepath.Join(root, "omlx-base", "settings.json"),
				[]byte(`{"auth":{"api_key":"fixture-key"},"server":{"host":"127.0.0.1","port":9999}}`), 0o600); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			rc := RunSetup([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out)
			got := out.String()
			if rc != 1 || !strings.Contains(got, "changez le port dans oMLX, ou OMLX_BASE_URL") || !strings.Contains(got, "MCA ne change pas le port") {
				t.Fatalf("H178 (port): expected port guidance blocker, rc=%d out=%s", rc, got)
			}
		})

		t.Run("missing_model_dir", func(t *testing.T) {
			root := setupCheckParityBase(t)
			absentDir := filepath.Join(root, "unmounted-disk", "models")
			if err := os.WriteFile(filepath.Join(root, "omlx-base", "settings.json"),
				[]byte(`{"auth":{"api_key":"fixture-key"},"server":{"host":"127.0.0.1","port":8000},"model":{"model_dirs":["`+absentDir+`"]}}`), 0o600); err != nil {
				t.Fatal(err)
			}
			// oMLX does not serve the model yet -> model is needed.
			curlStub := filepath.Join(root, "bin", "curl")
			if err := os.WriteFile(curlStub, []byte("#!/bin/sh\ncase \"$*\" in\n*https://*) exit 0;;\n*\"-K -\"*) read -r h; case \"$h\" in *\"Bearer fixture-key\"*) case \"$*\" in *\"%{http_code}\"*) echo 200;; *) echo '{\"data\":[]}';; esac;; *) echo 403;; esac;;\n*) echo 401;;\nesac\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			rc := RunSetup([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out)
			got := out.String()
			if rc != 1 || !strings.Contains(got, "dossier de modèles d'oMLX absent ou inaccessible") || !strings.Contains(got, "branchez le disque") {
				t.Fatalf("H178 (missing dir): expected unmounted model dir blocker, rc=%d out=%s", rc, got)
			}
		})

		t.Run("low_space_model_dir", func(t *testing.T) {
			root := setupCheckParityBase(t)
			extModels := filepath.Join(root, "ext-models")
			if err := os.MkdirAll(extModels, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "omlx-base", "settings.json"),
				[]byte(`{"auth":{"api_key":"fixture-key"},"server":{"host":"127.0.0.1","port":8000},"model":{"model_dir":"`+extModels+`"}}`), 0o600); err != nil {
				t.Fatal(err)
			}
			curlStub := filepath.Join(root, "bin", "curl")
			if err := os.WriteFile(curlStub, []byte("#!/bin/sh\ncase \"$*\" in\n*https://*) exit 0;;\n*\"-K -\"*) read -r h; case \"$h\" in *\"Bearer fixture-key\"*) case \"$*\" in *\"%{http_code}\"*) echo 200;; *) echo '{\"data\":[]}';; esac;; *) echo 403;; esac;;\n*) echo 401;;\nesac\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			dfStub := filepath.Join(root, "bin", "df")
			if err := os.WriteFile(dfStub, []byte("#!/bin/sh\ncase \"$*\" in\n*ext-models*) printf 'disk size used avail\\ndisk 5 1 3000000\\n';;\n*) printf 'disk size used avail\\ndisk 5 1 200000000\\n';;\nesac\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			rc := RunSetup([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out)
			got := out.String()
			if rc != 1 || !strings.Contains(got, "3 Go libres dans le dossier de modèles d'oMLX") || !strings.Contains(got, "7 exigés") {
				t.Fatalf("H178 (low space): expected model dir low space blocker, rc=%d out=%s", rc, got)
			}
		})
	})

	t.Run("H179_preserved_state_and_steps_11_12", func(t *testing.T) {
		root := setupCheckParityBase(t)
		platScript := filepath.Join(root, "bin", "platform-status.sh")
		if err := os.WriteFile(platScript, []byte("#!/bin/sh\necho '{\"etat\":\"production\"}'\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		_ = RunSetup([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out)
		got := out.String()
		for _, want := range []string{
			"11/13 Plateforme, phase 2",
			"12/13 Verdict",
			"13/13 Pause : non, laissée en Production (les mises à jour de sécurité continuent ; un test n'est pas interrompu)",
		} {
			if !strings.Contains(got, want) {
				t.Fatalf("H179: missing %q in output:\n%s", want, got)
			}
		}
	})
}

func TestSetupCheckOMLXDetailsF33(t *testing.T) {
	assertOrderedLines := func(t *testing.T, output string, wants ...string) {
		t.Helper()
		pos := 0
		for _, want := range wants {
			idx := strings.Index(output[pos:], want)
			if idx < 0 {
				t.Fatalf("ligne attendue absente ou hors ordre : %q\nsortie :\n%s", want, output)
			}
			pos += idx + len(want)
		}
	}

	t.Run("newer_app_all_compatible_before_step_6", func(t *testing.T) {
		root := setupCheckParityBase(t)
		if err := os.MkdirAll(filepath.Join(root, "apps", "oMLX.app", "Contents"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "bin", "plutil"), []byte("#!/bin/sh\necho 0.8.3\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "omlx-base", "settings.json"),
			[]byte(`{"auth":{"api_key":"fixture-key"},"server":{"host":"::","port":8000}}`), 0o600); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		rc := RunSetup([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out)
		if rc != 0 {
			t.Fatalf("rc=%d out=%s", rc, out.String())
		}
		assertOrderedLines(t, out.String(),
			"    ✔ déjà là, compatible : application oMLX 0.8.3 (plus récente que 0.7.2 : gardée, le préflight tranche)",
			"    ✔ déjà là, compatible : port 8000",
			"    ✔ déjà là, compatible : clé de MCA acceptée par oMLX",
			"    ✔ déjà là, compatible : écoute d'oMLX (::)",
			"    ✔ déjà là, compatible : modèle Qwen3.5-9B-MLX-4bit servi",
			"  ✔ prêt : 6/13 oMLX et son modèle",
		)
	})

	t.Run("exact_ref_and_missing_settings_stops_detail", func(t *testing.T) {
		root := setupCheckParityBase(t)
		if err := os.MkdirAll(filepath.Join(root, "apps", "oMLX.app", "Contents"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(filepath.Join(root, "omlx-base", "settings.json")); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		_ = RunSetup([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out)
		got := out.String()
		assertOrderedLines(t, got,
			"    ✔ déjà là, compatible : application oMLX 0.7.2",
			"    ✖ réglages d'oMLX absents : ils seront écrits (clé, adresse d'écoute, port)",
			"6/13 oMLX et son modèle",
		)
		if strings.Contains(got, "déjà là, compatible : port") || strings.Contains(got, "écoute d'oMLX") {
			t.Fatalf("détail poursuivi après réglages absents :\n%s", got)
		}
	})

	t.Run("older_app_port_mismatch_and_not_responding_stops_detail", func(t *testing.T) {
		root := setupCheckParityBase(t)
		if err := os.MkdirAll(filepath.Join(root, "apps", "oMLX.app", "Contents"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "bin", "plutil"), []byte("#!/bin/sh\necho 0.6.1\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "omlx-base", "settings.json"),
			[]byte(`{"auth":{"api_key":"fixture-key"},"server":{"host":"127.0.0.1","port":9999}}`), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "bin", "curl"), []byte("#!/bin/sh\ncase \"$*\" in *https://*) exit 0;; *) echo 000;; esac\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		_ = RunSetup([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out)
		got := out.String()
		assertOrderedLines(t, got,
			"    ✖ oMLX 0.6.1 est plus ancienne que 0.7.2 : elle sera remplacée (.dmg téléchargé, oMLX arrêté puis relancé, l'ancienne application gardée sous un autre nom)",
			"    ✖ port 9999 dans les réglages d'oMLX, 8000 dans OMLX_BASE_URL : à corriger par vous (MCA ne change pas le port d'oMLX)",
			"    ✖ oMLX ne répond pas sur le port 8000 : ouvrez-le",
			"6/13 oMLX et son modèle",
		)
		if strings.Contains(got, "écoute d'oMLX") || strings.Contains(got, "clé de MCA") {
			t.Fatalf("détail poursuivi alors qu'oMLX ne répond pas :\n%s", got)
		}
	})

	t.Run("installed_otherwise_key_copy_host_incompat_model_missing", func(t *testing.T) {
		root := setupCheckParityBase(t)
		keyPath := filepath.Join(root, ".local", "omlx.key")
		const secretSettingsKey = "settings-secret-f33-never-leak"
		const secretMCAKey = "stale-mca-secret-f33-never-leak"
		if err := os.WriteFile(keyPath, []byte(secretMCAKey), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "omlx-base", "settings.json"),
			[]byte(`{"auth":{"api_key":"`+secretSettingsKey+`"},"server":{"host":"127.0.0.1","port":8000}}`), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "downloads.txt"),
			[]byte("models/mlx-community/Qwen3.5-9B-MLX-4bit/model.safetensors 5700000000 sha256:0000000000000000000000000000000000000000000000000000000000000000 https://example.test/m\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "bin", "curl"), []byte("#!/bin/sh\ncase \"$*\" in\n*https://*) exit 0;;\n*\"-K -\"*) read -r h; case \"$h\" in *\"Bearer "+secretSettingsKey+"\"*) case \"$*\" in *\"%{http_code}\"*) echo 200;; *) echo '{\"data\":[]}';; esac;; *) echo 401;; esac;;\n*) echo 401;;\nesac\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		_ = RunSetup([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out)
		got := out.String()
		if strings.Contains(got, secretSettingsKey) || strings.Contains(got, secretMCAKey) {
			t.Fatalf("fuite de secret dans la sortie :\n%s", got)
		}
		modelDir := filepath.Join(root, "omlx-base", "models")
		assertOrderedLines(t, got,
			"    ✔ déjà là, compatible : oMLX installé autrement (il répond sur le port 8000)",
			"    ✔ déjà là, compatible : port 8000",
			"    ✖ clé de MCA absente ou refusée : la clé des réglages d'oMLX sera copiée dans "+keyPath+" (l'ancien fichier gardé sous un autre nom)",
			"    ✖ adresse des machines virtuelles ajoutée à l'écoute d'oMLX, qui sera redémarré une fois (copie de ses réglages gardée : settings.json.avant-mca)",
			"    ✖ modèle absent du dossier "+modelDir+" : il sera téléchargé (≈ 5,7 Go) et ajouté, sans redémarrer oMLX",
			"la clé de ses réglages sera copiée dans le fichier de clé de MCA",
			"6/13 oMLX et son modèle",
		)
	})

	t.Run("unprotected_and_refused_without_settings_key", func(t *testing.T) {
		t.Run("unprotected", func(t *testing.T) {
			root := setupCheckParityBase(t)
			if err := os.WriteFile(filepath.Join(root, "bin", "curl"), []byte("#!/bin/sh\ncase \"$*\" in *https://*) exit 0;; *\"%{http_code}\"*) echo 200;; *) echo '{\"data\":[{\"id\":\"Qwen3.5-9B-MLX-4bit\"}]}';; esac\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			_ = RunSetup([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out)
			assertOrderedLines(t, out.String(),
				"    ✖ oMLX n'a aucune clé (il accepte toute requête venue de ce Mac) : créez-en une dans son tableau de bord (http://127.0.0.1:8000/admin)",
				"6/13 oMLX et son modèle",
			)
		})

		t.Run("refused_no_settings_key", func(t *testing.T) {
			root := setupCheckParityBase(t)
			if err := os.WriteFile(filepath.Join(root, "omlx-base", "settings.json"),
				[]byte(`{"auth":{"api_key":""},"server":{"host":"127.0.0.1,192.168.64.1","port":8000}}`), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, "bin", "curl"), []byte("#!/bin/sh\ncase \"$*\" in *https://*) exit 0;; *\"-K -\"*) echo 401;; *) echo 401;; esac\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			_ = RunSetup([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out)
			assertOrderedLines(t, out.String(),
				"    ✖ clé de MCA refusée et aucune clé dans les réglages d'oMLX : à régler par vous",
				"6/13 oMLX et son modèle",
			)
		})
	})

	t.Run("compatible_but_preflight_unmarked", func(t *testing.T) {
		root := setupCheckParityBase(t)
		if err := os.MkdirAll(filepath.Join(root, "apps", "oMLX.app", "Contents"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(filepath.Join(root, ".local", "state", "omlx-preflight-ok")); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		rc := RunSetup([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out)
		if rc != 0 {
			t.Fatalf("rc=%d out=%s", rc, out.String())
		}
		assertOrderedLines(t, out.String(),
			"    ✔ déjà là, compatible : application oMLX 0.7.2",
			"    ✔ déjà là, compatible : port 8000",
			"    ✔ déjà là, compatible : clé",
			"    ✔ déjà là, compatible : écoute d'oMLX (127.0.0.1,192.168.64.1)",
			"    ✔ déjà là, compatible : modèle Qwen3.5-9B-MLX-4bit servi",
			"    ✖ préflight local oMLX non encore enregistré (.local/state/omlx-preflight-ok absent : lancer mca-llm-preflight ou mca-platform setup)",
			"  ✖ à faire : 6/13 oMLX et son modèle",
		)
	})

	t.Run("absent_omlx_emits_no_details", func(t *testing.T) {
		root := setupCheckParityBase(t)
		if err := os.WriteFile(filepath.Join(root, "bin", "curl"), []byte("#!/bin/sh\ncase \"$*\" in *https://*) exit 0;; *) echo 000;; esac\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		_ = RunSetup([]string{"--platform", "mac-kiac", "--check"}, nil, &out, &out)
		got := out.String()
		if strings.Contains(got, "déjà là, compatible") || strings.Contains(got, "réglages d'oMLX absents") {
			t.Fatalf("détail affiché alors qu'oMLX est absent :\n%s", got)
		}
	})
}
