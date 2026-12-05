package diagnostichelper

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestO01DiagnosticUsesResolvedFolderSettings(t *testing.T) {
	for _, mode := range []string{"défaut", "configuration publique"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			home := filepath.Join(root, "home")
			key := filepath.Join(home, ".omlx", "api_key")
			public := "CLUSTER_NAME=fixture\nKUBE_CONTEXT=fixture-context\nOMLX_BASE_URL=http://fixture.invalid/v1\nOMLX_CODE_MODEL=fixture-model\n"
			public += "WOODPECKER_TOKEN_FILE=${HOME}/wp-fixture\nIMAGES_DIR=${HOME}/cache-fixture\n"
			if mode == "configuration publique" {
				public += "OMLX_API_KEY_FILE=${HOME}/custom-key\n"
				key = filepath.Join(home, "custom-key")
			}
			writeO01File(t, root, "config/mca.env", public)
			if err := os.MkdirAll(filepath.Dir(key), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(key, []byte("clé factice\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			env := map[string]string{"MCA_DIAG_ROOT": root, "HOME": home}
			if err := loadReportSettings(env); err != nil {
				t.Fatal(err)
			}
			d := NewDiagnostic(env)
			if d.Name != "fixture" || d.Context != "fixture-context" {
				t.Errorf("identité lue dans le dossier incorrecte : %s / %s", d.Name, d.Context)
			}
			if env["WOODPECKER_TOKEN_FILE"] != filepath.Join(home, "wp-fixture") ||
				env["MANIFEST"] != filepath.Join(home, "cache-fixture", "images.txt") {
				t.Errorf("chemins résolus du dossier absents : jeton=%s manifeste=%s", env["WOODPECKER_TOKEN_FILE"], env["MANIFEST"])
			}
			var authorized bool
			d.HTTPFn = func(_, _, rawURL, _, _ string, _ *string, credential string, _ float64) (*int, json.RawMessage) {
				if rawURL != "http://fixture.invalid/v1/models" {
					t.Errorf("URL inattendue : %s", rawURL)
				}
				if credential == "" {
					code := 401
					return &code, nil
				}
				authorized = true
				if credential != key {
					t.Errorf("chemin de la clé : %q, attendu %q", credential, key)
				}
				code := 200
				return &code, json.RawMessage(`{"data":[{"id":"fixture-model"}]}`)
			}
			d.LocalAILayer()
			if !authorized || len(d.Report.Constats) != 0 {
				t.Fatalf("le modèle oMLX joignable a été déclaré indisponible : %+v", d.Report.Constats)
			}
		})
	}
}

func TestO01LocalDiskObservationWithoutScripts(t *testing.T) {
	root := t.TempDir()
	d := NewDiagnostic(map[string]string{
		"MCA_DIAG_ROOT": root, "CLUSTER_NAME": "local-fixture",
		"CONTAINER_DATA_DIR": root, "MAC_FREE_WARN_GB": "1000000000", "TMPDIR": root,
	})
	var usedDF bool
	d.RunFn = func(_, _ string, argv []string, _ float64, _ *string, _ bool, _ []string) CmdResult {
		switch filepath.Base(argv[0]) {
		case "scutil":
			return CmdResult{Out: "MacFactice\n"}
		case "df":
			usedDF = true
			return CmdResult{Out: "Filesystem 1024-blocks Used Available Capacity Mounted on\n/dev/fixture 20000000 10000000 10000000 50% /\n"}
		case "bash", "python", "python3":
			return CmdResult{Code: 127, Err: "interpréteur interdit"}
		default:
			return CmdResult{Code: 127}
		}
	}
	d.MachineLayer()

	if d.Report.Machine != "MacFactice" {
		t.Fatalf("identité locale non lue : %q", d.Report.Machine)
	}
	for _, item := range d.Report.Constats {
		if item.ID != "place-disque" || item.Statut != StatusPending {
			continue
		}
		if proof, ok := item.Preuve.(FreeDiskProof); !usedDF || !ok || float64(proof.GoLibres) != 10 {
			t.Fatalf("df indique 10 Go décimaux, preuve = %+v", item.Preuve)
		}
		return
	}
	t.Fatalf("la mesure de place disque manque : %+v", d.Report.NonReleves)
}

func writeO01File(t *testing.T, root, rel, body string) {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

// Le remède de « woodpecker-sans-agent » vise le seul agent déployé, celui de l'espace mca-ci (MCA-411).
func TestWoodpeckerAgentRestartCommandTargetsMCAAgent(t *testing.T) {
	t.Parallel()
	const want = "kubectl --context mca-cluster-context -n mca-ci rollout restart sts/woodpecker-mca-agent"
	if got := woodpeckerAgentRestartCommand("mca-cluster-context"); got != want {
		t.Fatalf("commande de redémarrage de l'agent = %q, attendu %q", got, want)
	}
}
