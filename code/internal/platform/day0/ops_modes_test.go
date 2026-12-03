package day0

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

type fakeOpsRunner struct {
	calls  []string
	inputs []recordedCmd
	fn     func(name string, args ...string) (string, string, error)
}

func (f *fakeOpsRunner) Run(_ context.Context, name string, args ...string) (string, string, error) {
	f.calls = append(f.calls, name+" "+strings.Join(args, " "))
	if f.fn != nil {
		return f.fn(name, args...)
	}
	return "", "", nil
}

func (f *fakeOpsRunner) RunStdin(ctx context.Context, stdin io.Reader, name string, args ...string) (string, string, error) {
	if stdin != nil {
		raw, err := io.ReadAll(stdin)
		if err != nil {
			return "", "", err
		}
		f.inputs = append(f.inputs, recordedCmd{Name: name, Args: slices.Clone(args), Stdin: string(raw)})
	}
	return f.Run(ctx, name, args...)
}

func TestCleanupNodeDebuggerPodsDeletesBothNamespaces(t *testing.T) {
	t.Parallel()

	r := &fakeOpsRunner{
		fn: func(name string, args ...string) (string, string, error) {
			joined := strings.Join(args, " ")
			if name == "kubectl" && strings.Contains(joined, "-n default get pods -o name") {
				return "pod/node-debugger-n1-abcde\npod/other\n", "", nil
			}
			if name == "kubectl" && strings.Contains(joined, "-n kube-system get pods -o name") {
				return "pod/node-debugger-n1-fghij\npod/coredns-1\n", "", nil
			}
			return "", "", nil
		},
	}
	cfg := &Config{KubeContext: "mca-cluster-context"}
	cleanupNodeDebuggerPods(context.Background(), cfg, r, "n1")

	deleted := 0
	for _, c := range r.calls {
		if strings.Contains(c, "delete pod/node-debugger-n1-") {
			deleted++
		}
		if strings.Contains(c, "delete pod/other") || strings.Contains(c, "delete pod/coredns-1") {
			t.Fatalf("pod non-debugger supprimé à tort : %s", c)
		}
	}
	if deleted != 2 {
		t.Fatalf("attendu 2 suppressions de pods node-debugger, obtenu %d (appels : %v)", deleted, r.calls)
	}
}

func TestRunReloadValidatesCacheAndRefreshesExistingMarker(t *testing.T) {
	const sourcePath = "controller.go"
	const source = "package controller\n"
	srcHash := fmt.Sprintf("%x", sha256.Sum256([]byte(sourcePath+"\n"+source)))[:16]
	ref := "docker.io/local/mca-controller-go:src-" + srcHash
	lock := []byte(strings.Join([]string{
		"LOCALIMAGE\tcontroller-go\t" + ref,
		"LOCALIMAGE\tci-tools\tdocker.io/local/mca-ci-tools:src-test",
		"LOCALIMAGE\trepair-node-go\tdocker.io/local/mca-worker-repair-go:src-test",
		"LOCALIMAGE\tsonar-scanner\tdocker.io/local/sonar-scanner-cli:src-test",
		"SRC\t" + ref + "\t" + srcHash,
		"SRCFILE\t" + ref + "\t" + sourcePath,
	}, "\n") + "\n")

	for _, tc := range []struct {
		name        string
		marker      bool
		badSum      bool
		staleSource bool
		platform    PlatformProfile
		arch        string
		wrongArch   bool
	}{
		{name: "existing-marker", marker: true},
		{name: "absent-marker"},
		{name: "linux-amd64", platform: PlatformLinuxK3s, arch: "amd64"},
		{name: "linux-reject-arm64", platform: PlatformLinuxK3s, arch: "arm64", wrongArch: true},
		{name: "mac-reject-amd64", platform: PlatformMacOSKiac, arch: "amd64", wrongArch: true},
		{name: "invalid-checksum", marker: true, badSum: true},
		{name: "stale-source", marker: true, staleSource: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			arch := firstNonEmpty(tc.arch, "arm64")
			archive, digest := cacheArchive(t, srcHash, arch)
			manifest := []byte(ref + "\tcontroller.tar\t" + digest + "\n")
			wantMarker := fmt.Sprintf("%x", sha256.Sum256(manifest))[:16]
			root := t.TempDir()
			images := filepath.Join(root, ".local", "offline-images")
			if err := os.MkdirAll(images, 0o700); err != nil {
				t.Fatal(err)
			}
			currentSource := source
			if tc.staleSource {
				currentSource += "// changed"
			}
			if err := os.WriteFile(filepath.Join(root, sourcePath), []byte(currentSource), 0o600); err != nil {
				t.Fatal(err)
			}
			archiveSum := fmt.Sprintf("%x", sha256.Sum256(archive))
			if tc.badSum {
				archiveSum = strings.Repeat("0", 64)
			}
			for name, content := range map[string][]byte{
				"controller.tar": archive,
				"images.txt":     manifest,
				"versions.lock":  lock,
				"SHA256SUMS": []byte(fmt.Sprintf("%s  controller.tar\n%x  images.txt\n%x  versions.lock\n",
					archiveSum, sha256.Sum256(manifest), sha256.Sum256(lock))),
			} {
				if err := os.WriteFile(filepath.Join(images, name), content, 0o600); err != nil {
					t.Fatal(err)
				}
			}

			cfg := &Config{
				RootDir: root, ImagesDir: images, Platform: PlatformMacOSKiac,
				ClusterName: "mca-cluster", KubeContext: "mca-cluster-context",
				KiacContext: "kiac-mca-cluster", StateFile: filepath.Join(root, "mca-state.json"),
			}
			if tc.platform != "" {
				cfg.Platform = tc.platform
			}
			runner := &fakeOpsRunner{fn: func(tool string, args ...string) (string, string, error) {
				command := strings.Join(args, " ")
				switch {
				case tool == "container" && strings.HasPrefix(command, "image list"):
					if strings.Contains(command, "json") {
						return fmt.Sprintf(`[{"configuration":{"name":%q},"variants":[{}]}]`, ref), "", nil
					}
					return ref + "\n", "", nil
				case tool == "kubectl" && strings.HasPrefix(command, "config "):
					return cfg.KubeContext + "\n", "", nil
				case tool == "kubectl" && strings.Contains(command, "get configmap mca-image-load"):
					if tc.marker && strings.Contains(command, "-n kube-system") {
						if strings.Contains(command, "-o json") {
							return `{"metadata":{"name":"mca-image-load","namespace":"kube-system"},"data":{"manifest":"previous"}}`, "", nil
						}
						return "configmap/mca-image-load\n", "", nil
					}
					return "", "", errors.New("ConfigMap absente")
				case tool == "kubectl" && strings.Contains(command, "get configmap mca-recette-"):
					return "", "", errors.New("ConfigMap absente")
				case tool == "kubectl" && strings.Contains(command, "get nodes"):
					return "kiac-mca-cluster-control-plane\n", "", nil
				case tool == "kubectl" && strings.Contains(command, "fstrim"):
					return "/host: 4096 bytes trimmed\n", "", nil
				}
				return "", "", nil
			}}
			var stderr bytes.Buffer
			rc := RunReload(context.Background(), cfg, runner, io.Discard, &stderr)
			if tc.wrongArch {
				if rc == 0 || !strings.Contains(stderr.String(), "manifeste") {
					t.Fatalf("mauvaise architecture %s acceptée ou diagnostic absent (%s, rc=%d): %s", arch, cfg.Platform, rc, &stderr)
				}
				return
			}
			if tc.badSum || tc.staleSource {
				want := "SHA"
				if tc.staleSource {
					want = "obsolète"
				}
				if rc == 0 || !strings.Contains(stderr.String(), want) {
					t.Errorf("somme invalide : refus SHA attendu, rc=%d, stderr=%s", rc, &stderr)
				}
				for _, call := range runner.calls {
					for _, mutation := range []string{"container image load", "kiac load", " apply ", " patch ", " create ", " delete ", " set image ", " rollout ", "platform-pause", " fstrim "} {
						if strings.Contains(" "+call+" ", mutation) {
							t.Errorf("mutation malgré la somme invalide : %s", call)
						}
					}
				}
				return
			}
			if rc != 0 {
				t.Fatalf("rechargement refusé : rc=%d, stderr=%s", rc, &stderr)
			}

			pause := slices.IndexFunc(runner.calls, func(s string) bool {
				return strings.Contains(s, "/api/admin/platform-pause") && strings.Contains(s, `"action":"poser"`)
			})
			trim := slices.IndexFunc(runner.calls, func(s string) bool { return strings.Contains(s, "fstrim -v /host") })
			if pause < 0 || trim <= pause {
				t.Errorf("Pause puis fstrim attendus : %v", runner.calls)
			}
			loaded, updates := false, 0
			for _, call := range runner.calls {
				if cfg.Platform == PlatformLinuxK3s && strings.Contains(call, "k3s ctr images import") {
					loaded = true
				}
				if strings.HasPrefix(call, "kiac load image ") && strings.Contains(call, ref) {
					loaded = true
				}
				if strings.HasPrefix(call, "kubectl ") && (strings.Contains(call, " set image ") || strings.Contains(call, " rollout ")) {
					t.Errorf("le Deployment doit rester intact : %s", call)
				}
				if strings.Contains(call, "patch configmap mca-image-load ") {
					updates++
					if !strings.Contains(call, "-n kube-system") || !strings.Contains(call, `"manifest":"`+wantMarker+`"`) {
						t.Errorf("patch du marqueur incorrect : %s", call)
					}
				}
			}
			if !loaded {
				t.Errorf("image du contrôleur non injectée : %v", runner.calls)
			}
			for _, cmd := range runner.inputs {
				if cmd.Name != "kubectl" || !slices.Contains(cmd.Args, "apply") || !strings.Contains(cmd.Stdin, "mca-image-load") {
					continue
				}
				var cm struct {
					Metadata struct {
						Name      string `yaml:"name"`
						Namespace string `yaml:"namespace"`
					} `yaml:"metadata"`
					Data map[string]string `yaml:"data"`
				}
				updates++
				if err := yaml.Unmarshal([]byte(cmd.Stdin), &cm); err != nil {
					t.Fatal(err)
				}
				if cm.Metadata.Name != "mca-image-load" || cm.Metadata.Namespace != "kube-system" || cm.Data["manifest"] != wantMarker {
					t.Errorf("mise à jour du marqueur incorrecte : %s", cmd.Stdin)
				}
			}
			wantUpdates := 0
			if tc.marker {
				wantUpdates = 1
			}
			if updates != wantUpdates {
				t.Errorf("mises à jour de kube-system/mca-image-load : %d, attendu %d", updates, wantUpdates)
			}
		})
	}
}
