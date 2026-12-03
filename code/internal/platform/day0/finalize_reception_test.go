package day0

import (
	"context"
	"errors"
	"io"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFinalizeChecksCredentialsBeforeWrites(t *testing.T) {
	cfg := newTestDay0Config(t, setupFixtureRepo(t))
	cfg.WoodpeckerTokenFile = filepath.Join(t.TempDir(), "wp-fixture")
	if err := os.WriteFile(cfg.WoodpeckerTokenFile, []byte("fixture-token\n"), 0600); err != nil {
		t.Fatal(err)
	}
	r := newFakeInstallRunner()
	r.setSecret("mca-system", "mca-api-token", nil, map[string]string{"token": "api-fixture"})
	r.setSecret("mca-system", "mca-registry-token", nil, map[string]string{"token": "registry-fixture"})
	r.onCurl = func(args []string) (string, string, error) {
		endpoint := args[len(args)-1]
		if strings.HasSuffix(endpoint, "/signature/public-key") {
			return "BEGIN PUBLIC KEY\n200", "", nil
		}
		return "{\"login\":\"ci-admin\"}\n200", "", nil
	}
	r.onKubectl = func(args []string, _ string) (string, string, error) {
		line := strings.Join(args, " ")
		if strings.Contains(line, "config get-contexts") {
			return cfg.KubeContext, "", nil
		}
		if strings.Contains(line, "create secret ") || strings.Contains(line, "rollout restart ") {
			t.Fatal("la finalisation a modifié les identifiants avant de vérifier les trois Secrets requis")
		}
		return "", "", nil
	}
	var errOut bytes.Buffer
	if rc := runFinalize(context.Background(), cfg, r, nil, io.Discard, &errOut); rc != 1 || !strings.Contains(errOut.String(), "mca-forgejo-token") {
		t.Fatalf("rc=%d, diagnostic=%s", rc, &errOut)
	}
}

func TestManagedFinalizeRequiresActualMountedCredentials(t *testing.T) {
	cfg := newTestDay0Config(t, setupFixtureRepo(t))
	cfg.GitOpsManaged = true
	cfg.WoodpeckerTokenFile = filepath.Join(t.TempDir(), "wp-fixture")
	if err := os.WriteFile(cfg.WoodpeckerTokenFile, []byte("fixture-token\n"), 0600); err != nil {
		t.Fatal(err)
	}
	r := newFakeInstallRunner()
	for _, name := range []string{"mca-api-token", "mca-registry-token", "mca-forgejo-token"} {
		r.setSecret("mca-system", name, nil, map[string]string{"token": "fixture"})
	}
	r.onCurl = func(args []string) (string, string, error) {
		switch {
		case strings.HasSuffix(args[len(args)-1], "/signature/public-key"):
			return "BEGIN PUBLIC KEY\n200", "", nil
		case strings.HasSuffix(args[len(args)-1], "/api/user"):
			return "{\"login\":\"ci-admin\"}\n200", "", nil
		default:
			t.Fatal("activation d'un dépôt après un contrôle incomplet des identifiants")
			return "", "", nil
		}
	}
	fingerprintChecked := false
	r.onKubectl = func(args []string, _ string) (string, string, error) {
		command := strings.Join(args, " ")
		switch {
		case strings.Contains(command, "config get-contexts"):
			return cfg.KubeContext, "", nil
		case strings.Contains(command, "sha256sum"):
			fingerprintChecked = true
			return "", "", errors.New("le pod conserve les anciens identifiants")
		case strings.Contains(command, "/healthz"):
			return "{\"signature_key\":true,\"woodpecker_token\":true}\n{}\n7200\n60\n", "", nil
		}
		return "", "", nil
	}
	var errOut bytes.Buffer
	if rc := runFinalize(context.Background(), cfg, r, nil, io.Discard, &errOut); rc != 1 || !fingerprintChecked || !strings.Contains(errOut.String(), "identifiants Woodpecker chargés") {
		t.Fatalf("rc=%d, empreintes comparées=%v, diagnostic=%s", rc, fingerprintChecked, &errOut)
	}
}

func TestReapplyPauseReportsControllerPausedInProduction(t *testing.T) {
	cfg := newTestDay0Config(t, setupFixtureRepo(t))
	r := &fakeOpsRunner{fn: func(_ string, args ...string) (string, string, error) {
		path := strings.Join(args, " ")
		if strings.Contains(path, "jsonpath={.data.etat}") {
			return "production", "", nil
		}
		if strings.Contains(path, "/healthz") {
			return "{\"paused\":true}", "", nil
		}
		return "", "", nil
	}}
	var errOut bytes.Buffer
	reapplyPause(context.Background(), cfg, r, io.Discard, &errOut)
	if messages := errOut.String(); !strings.Contains(messages, "contrôleur en pause") || !strings.Contains(messages, "production") {
		t.Fatalf("divergence non annoncée : %s", messages)
	}
}

func TestFinalizeWoodpeckerRefusalAndTransportAreDistinct(t *testing.T) {
	for _, tc := range []struct {
		name      string
		code      string
		managed   bool
		wantSaved bool
	}{
		{"jeton obsolète", "401", false, false},
		{"service indisponible", "503", false, true},
		{"recette gérée", "403", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := newTestDay0Config(t, setupFixtureRepo(t))
			cfg.GitOpsManaged = tc.managed
			cfg.WoodpeckerTokenFile = filepath.Join(t.TempDir(), "wp-fixture")
			if err := os.WriteFile(cfg.WoodpeckerTokenFile, []byte("fixture-token\n"), 0600); err != nil {
				t.Fatal(err)
			}
			r := newFakeInstallRunner()
			r.onCurl = func(_ []string) (string, string, error) {
				return "{}\n" + tc.code, "", nil
			}
			_, _, err := finalizationWoodpeckerToken(context.Background(), cfg, r, nil, io.Discard, io.Discard)
			if !errors.Is(err, errWoodpeckerPending) {
				t.Fatalf("absence de verdict en attente : %v", err)
			}
			_, statErr := os.Stat(cfg.WoodpeckerTokenFile)
			if tc.wantSaved && statErr != nil || !tc.wantSaved && !os.IsNotExist(statErr) {
				t.Fatalf("état du fichier après HTTP %s : %v", tc.code, statErr)
			}
		})
	}
}

func TestManagedFinalizeNormalizesPublicKeyBeforeComparingMountedBytes(t *testing.T) {
	const publicKey = "-----BEGIN PUBLIC KEY-----\nfixture\n-----END PUBLIC KEY-----"
	for _, initial := range []struct {
		stored    string
		wantWrite bool
	}{{publicKey, false}, {publicKey + "\n", true}} {
		t.Run(fmt.Sprintf("réécriture=%v", initial.wantWrite), func(t *testing.T) {
			cfg := newTestDay0Config(t, setupFixtureRepo(t))
			cfg.GitOpsManaged = true
			cfg.WoodpeckerTokenFile = filepath.Join(t.TempDir(), "wp-fixture")
			if err := os.WriteFile(cfg.WoodpeckerTokenFile, []byte("fixture-token\n"), 0600); err != nil {
				t.Fatal(err)
			}
			r := newFakeInstallRunner()
			for _, name := range []string{"mca-api-token", "mca-registry-token", "mca-forgejo-token", "mca-woodpecker-api"} {
				r.setSecret("mca-system", name, nil, map[string]string{"token": "fixture-token"})
			}
			r.setSecret("mca-system", "woodpecker-signature-key", nil, map[string]string{"woodpecker-public-key.pem": initial.stored})
			r.onCurl = func(args []string) (string, string, error) {
				switch {
				case strings.HasSuffix(args[len(args)-1], "/signature/public-key"):
					return publicKey + "\n\n200", "", nil
				case strings.HasSuffix(args[len(args)-1], "/api/user"):
					return "{\"login\":\"ci-admin\"}\n200", "", nil
				}
				return "{}\n503", "", nil
			}
			wroteKey, checked := false, false
			mounted := initial.stored
			r.onKubectl = func(args []string, _ string) (string, string, error) {
				line := strings.Join(args, " ")
				switch {
				case strings.Contains(line, "config get-contexts"):
					return cfg.KubeContext, "", nil
				case strings.Contains(line, "create secret generic woodpecker-signature-key"):
					wroteKey = true
					for _, arg := range args {
						if value, ok := strings.CutPrefix(arg, "--from-literal=woodpecker-public-key.pem="); ok {
							mounted = value
						}
					}
				case strings.Contains(line, "sha256sum"):
					checked = true
					if got := args[len(args)-1]; got != credentialSHA256(mounted) || mounted != publicKey {
						t.Errorf("empreinte différente des octets normalisés réellement montés")
					}
				case strings.Contains(line, "/healthz"):
					return "{\"signature_key\":true,\"woodpecker_token\":true}\n{}\n7200\n60\n", "", nil
				}
				return "", "", nil
			}
			_ = runFinalize(context.Background(), cfg, r, nil, io.Discard, io.Discard)
			if !checked || wroteKey != initial.wantWrite {
				t.Fatalf("vérification=%v, écriture de la clé=%v, attendue=%v", checked, wroteKey, initial.wantWrite)
			}
		})
	}
}

