package day0

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

type fakeOpsRunner struct {
	mu     sync.Mutex
	calls  []string
	inputs []recordedCmd
	fn     func(name string, args ...string) (string, string, error)
}

func (f *fakeOpsRunner) Run(_ context.Context, name string, args ...string) (string, string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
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
		f.mu.Lock()
		f.inputs = append(f.inputs, recordedCmd{Name: name, Args: slices.Clone(args), Stdin: string(raw)})
		f.mu.Unlock()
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

type fakeReloadBuilder struct {
	*fakeOpsRunner
	build func()
}

func (f fakeReloadBuilder) BuildReloadImage(_ context.Context, _ *Config, _ string, _, _ io.Writer) int {
	f.build()
	return 0
}

func TestRunReloadValidatesCacheAndPublishesCheckedPR(t *testing.T) {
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
		badSum      bool
		staleSource bool
		platform    PlatformProfile
		arch        string
		wrongArch   bool
		rebuild     bool
	}{
		{name: "mac-arm64"},
		{name: "mac-rebuild", rebuild: true},
		{name: "linux-amd64", platform: PlatformLinuxK3s, arch: "amd64"},
		{name: "linux-reject-arm64", platform: PlatformLinuxK3s, arch: "arm64", wrongArch: true},
		{name: "mac-reject-amd64", platform: PlatformMacOSKiac, arch: "amd64", wrongArch: true},
		{name: "invalid-checksum", badSum: true},
		{name: "stale-source", staleSource: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			arch := firstNonEmpty(tc.arch, "arm64")
			archive, digest := cacheArchive(t, srcHash, arch)
			manifest := []byte(ref + "\tcontroller.tar\t" + digest + "\n")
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
			cache := map[string][]byte{
				"controller.tar": archive,
				"images.txt":     manifest,
				"versions.lock":  lock,
				"SHA256SUMS": []byte(fmt.Sprintf("%s  controller.tar\n%x  images.txt\n%x  versions.lock\n",
					archiveSum, sha256.Sum256(manifest), sha256.Sum256(lock))),
			}
			writeCache := func() {
				for name, content := range cache {
					if err := os.WriteFile(filepath.Join(images, name), content, 0o600); err != nil {
						t.Fatal(err)
					}
				}
			}
			if !tc.rebuild {
				writeCache()
			}

			cfg := &Config{
				RootDir: root, ImagesDir: images, Platform: PlatformMacOSKiac,
				ClusterName: "mca-cluster", KubeContext: "mca-cluster-context",
				KiacContext: "kiac-mca-cluster", StateFile: filepath.Join(root, "mca-state.json"),
				AdminUser: "ci-admin", ForgejoHost: "forgejo.example.test", TraefikLBIP: "192.0.2.1",
			}
			if tc.platform != "" {
				cfg.Platform = tc.platform
			}
			const head = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
			var published string
			runner := &fakeOpsRunner{fn: func(tool string, args ...string) (string, string, error) {
				command := strings.Join(args, " ")
				switch {
				case tool == "git" && slices.Contains(args, "clone"):
					path := filepath.Join(args[len(args)-1], publishedImagesPath)
					if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
						return "", "", err
					}
					return "", "", os.WriteFile(path, []byte("images:\n  controller: old\n  ciTools: keep\n"), 0o600)
				case tool == "git" && slices.Contains(args, "rev-parse"):
					return head, "", nil
				case tool == "git" && slices.Contains(args, "push"):
					dir := args[slices.Index(args, "-C")+1]
					data, err := os.ReadFile(filepath.Join(dir, publishedImagesPath))
					published = string(data)
					return "", "", err
				case tool == "curl" && strings.Contains(command, "/pulls/7/merge"):
					return "\n204", "", nil
				case tool == "curl" && strings.Contains(command, "/pulls"):
					return `{"number":7,"head":{"sha":"` + head + `"}}` + "\n201", "", nil
				case tool == "curl" && strings.Contains(command, "/statuses?"):
					return `[{"context":"ci/woodpecker/pr/infra-check","status":"success"}]` + "\n200", "", nil
				}
				return "", "", nil
			}}
			var stderr bytes.Buffer
			var reloadRunner Runner = runner
			if tc.rebuild {
				oldLock := strings.ReplaceAll(string(lock), ref, "docker.io/local/mca-controller-go:src-old")
				if err := os.WriteFile(filepath.Join(images, "versions.lock"), []byte(oldLock), 0o600); err != nil {
					t.Fatal(err)
				}
				if err := cfg.LoadLocalImageRefs(); err != nil {
					t.Fatal(err)
				}
				reloadRunner = fakeReloadBuilder{fakeOpsRunner: runner, build: writeCache}
			}
			rc := dispatchDay0(context.Background(), cfg, &Options{Mode: ModeReload, ReloadRole: "controller"}, nil, reloadRunner, nil, io.Discard, &stderr)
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

			loaded, patched, pushed, opened, checked, merged := -1, -1, -1, -1, -1, -1
			marker := fmt.Sprintf("%x", sha256.Sum256(manifest))[:16]
			for i, call := range runner.calls {
				switch {
				case strings.HasPrefix(call, "kiac load image "+ref+" ") || strings.HasPrefix(call, "k3s ctr images import "):
					loaded = i
				case strings.Contains(call, "patch configmap mca-image-load") && strings.Contains(call, marker):
					patched = i
					continue
				case strings.Contains(call, "push origin HEAD:refs/heads/"):
					pushed = i
				case strings.Contains(call, "/pulls/7/merge"):
					merged = i
				case strings.Contains(call, "/infra-gitops/pulls"):
					opened = i
				case strings.Contains(call, "/statuses?"):
					checked = i
				}
				if strings.HasPrefix(call, "kubectl ") && (strings.Contains(call, " patch ") || strings.Contains(call, " set image ") || strings.Contains(call, " rollout ")) {
					t.Errorf("modification Kubernetes directe : %s", call)
				}
			}
			if loaded < 0 || pushed <= loaded || opened <= pushed || checked <= opened || merged <= checked {
				t.Errorf("cycle PR incomplet ou désordonné : %v", runner.calls)
			}
			if cfg.Platform == PlatformMacOSKiac && (patched <= loaded || patched >= pushed) {
				t.Errorf("marqueur absent ou mis à jour hors séquence : %v", runner.calls)
			}
			if published != "images:\n  controller: "+ref+"\n  ciTools: keep\n" {
				t.Errorf("valeurs publiées : %q", published)
			}
		})
	}
}
