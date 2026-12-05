package ops

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/brainztorm/mca/code/internal/platform/day0"
)

func writeOfflineTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func offlineTestTools(t *testing.T, f *operationFixture, image, disk string) {
	t.Helper()
	root := f.root
	f.tools["container"] = func(call Command) error {
		args := strings.Join(call.Args, " ")
		log, err := os.OpenFile(filepath.Join(root, "container.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
		if err != nil {
			return err
		}
		_, writeErr := fmt.Fprintln(log, args)
		if err := errors.Join(writeErr, log.Close()); err != nil {
			return err
		}
		switch {
		case args == "image list --format json":
			raw, err := os.ReadFile(filepath.Join(root, "inventory.json"))
			if err != nil {
				return err
			}
			return commandOutput(string(raw))(call)
		case strings.HasPrefix(args, "image save --output /dev/null "):
			if pathExists(filepath.Join(root, "fail-save-devnull")) {
				return commandFailure(1)
			}
		case strings.HasPrefix(args, "image save --platform ") && len(call.Args) > 5 && call.Args[4] == "--output":
			dest := call.Args[5]
			source := strings.TrimSuffix(dest, ".tmp")
			if !pathExists(source) {
				source = filepath.Join(root, "fallback-ctrl.tar")
			}
			return copySingleFileMode(source, dest, 0600)
		}
		return nil
	}
	f.tools["kiac"] = commandOutput("")
	f.tools["crane"] = commandOutput("")
	f.tools["helm"] = func(call Command) error {
		if len(call.Args) > 0 && call.Args[0] == "template" {
			return commandOutput("image: " + image)(call)
		}
		return nil
	}
	f.tools["du"] = func(call Command) error {
		return commandOutput(disk + "\t" + call.Args[len(call.Args)-1])(call)
	}
}

func validDemoPkgLockJSON(t *testing.T) string {
	t.Helper()
	pkgs := make(map[string]map[string]string)
	for i := 0; i < 11; i++ {
		pkgs[fmt.Sprintf("node_modules/pkg%d", i)] = map[string]string{"version": "1.0.0"}
	}
	pkgs["node_modules/express"] = map[string]string{"version": "4.19.2"}
	pkgs["node_modules/lodash"] = map[string]string{"version": "4.17.21"}
	raw, err := json.Marshal(struct {
		LockfileVersion int                          `json:"lockfileVersion"`
		Packages        map[string]map[string]string `json:"packages"`
	}{3, pkgs})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

type offlineParityFixture struct {
	root   string
	ops    *operationFixture
	outDir string
	locals map[string]*resolvedLocal
}

func setupOfflineParityFixture(t *testing.T, labelOverride map[string]string, omitLabelRole string) *offlineParityFixture {
	t.Helper()
	return setupOfflineParityFixtureWithKit(t, labelOverride, omitLabelRole, "")
}

func setupOfflineParityFixtureWithKit(t *testing.T, labelOverride map[string]string, omitLabelRole, externalKit string) *offlineParityFixture {
	t.Helper()
	f := newOperationFixture(t)
	root := f.root
	kitDir := filepath.Join(root, ".local", "bin", "mca-go")
	outDir := filepath.Join(root, ".local", "offline-images")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if externalKit != "" {
		kitDir = externalKit
	}
	f.env["BUILD_UI_RUNNER"] = "0"

	for _, rel := range []string{
		"config/projects.yaml",
		"config/forgejo-values.yaml",
		"code/gitops/apps-gitops/README.md",
		"code/gitops/infra-gitops/README.md",
		"code/demo-app/README.md",
	} {
		writeOfflineTestFile(t, filepath.Join(root, filepath.FromSlash(rel)), "sample\n")
	}
	writeOfflineTestFile(t, filepath.Join(root, "code", "demo-app", "package-lock.json"), validDemoPkgLockJSON(t))

	var store []containerImageListEntry
	locals := map[string]*resolvedLocal{}
	for _, spec := range offlineLocalSpecs(false) {
		if externalKit == "" || spec.role != "controller" {
			writeOfflineTestFile(t, filepath.Join(root, filepath.FromSlash(spec.dockerfileRel)), "FROM docker.io/library/alpine:3.19.1\n")
		}
		for _, b := range spec.binaries {
			writeOfflineTestFile(t, filepath.Join(kitDir, "linux-arm64", b), "bin-"+b)
		}
		for _, ef := range spec.extraFiles {
			writeOfflineTestFile(t, filepath.Join(root, filepath.FromSlash(ef.srcRel)), "extra")
		}
		res, err := resolveLocalImage(root, "arm64", spec)
		if err != nil {
			t.Fatal(err)
		}
		locals[spec.role] = res
		lbl := res.hash
		if ov, ok := labelOverride[spec.role]; ok {
			lbl = ov
		}
		labels := map[string]string{}
		if spec.role != omitLabelRole && lbl != "" {
			labels["org.mca.src-hash"] = lbl
		}
		store = append(store, containerImageListEntry{
			Reference: res.ref,
			Labels:    labels,
		})
		writeMinimalOCITarForTest(t, filepath.Join(outDir, slugImage(res.ref)+".tar"), "arm64", res.hash)
	}
	for _, ref := range offlineBaseRemoteImages {
		writeMinimalOCITarForTest(t, filepath.Join(outDir, slugImage(ref)+".tar"), "arm64", "")
	}

	rawStore, err := json.Marshal(store)
	if err != nil {
		t.Fatal(err)
	}
	writeOfflineTestFile(t, filepath.Join(root, "inventory.json"), string(rawStore))

	offlineTestTools(t, f, "docker.io/library/alpine:3.19.1", "42M")

	return &offlineParityFixture{
		root:   root,
		ops:    f,
		outDir: outDir,
		locals: locals,
	}
}

type offlineCacheReloadRunner struct {
	loaded string
}

func (r *offlineCacheReloadRunner) Run(ctx context.Context, name string, args ...string) (string, string, error) {
	return r.RunStdin(ctx, nil, name, args...)
}

func (r *offlineCacheReloadRunner) RunStdin(_ context.Context, _ io.Reader, name string, args ...string) (string, string, error) {
	if name == "kiac" && len(args) >= 3 && args[0] == "load" && args[1] == "image" {
		r.loaded = args[2]
	}
	if name == "git" && slices.Contains(args, "clone") {
		path := filepath.Join(args[len(args)-1], "mca/services/values-published.yaml")
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return "", "", err
		}
		return "", "", os.WriteFile(path, []byte("images:\n  controller: "+r.loaded+"\n"), 0o600)
	}
	return "", "", nil
}

func TestOfflineCacheWithExternalKitCanReloadController(t *testing.T) {
	kitDir := os.Getenv("MCA_TEST_EXTERNAL_OFFLINE_KIT")
	if kitDir == "" {
		t.Parallel()
		kitDir = t.TempDir()
		cmd := exec.Command(os.Args[0], "-test.run=^TestOfflineCacheWithExternalKitCanReloadController$")
		cmd.Env = append(os.Environ(), "MCA_GO_DIR=", "MCA_CONTRACT_GO_DIR="+kitDir, "MCA_TEST_EXTERNAL_OFFLINE_KIT="+kitDir)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("kit externe : %v\n%s", err, out)
		}
		return
	}
	fx := setupOfflineParityFixtureWithKit(t, nil, "", kitDir)
	var out, errOut bytes.Buffer
	if rc := fx.ops.offlineImages([]string{"--platform", "mac-kiac"}, nil, &out, &errOut); rc != 0 {
		t.Fatalf("préparation du cache rc=%d : %s", rc, &errOut)
	}

	check := func(want CacheState, wantDay0Error string) {
		t.Helper()
		report := VerifyOfflineCache(fx.root, "arm64")
		if report.State != want {
			t.Errorf("cache %s, attendu %s : %v", report.State, want, report.Errors)
		}
		cfg := &day0.Config{
			RootDir: fx.root, ImagesDir: fx.outDir, Platform: day0.PlatformMacOSKiac,
			ClusterName: "fixture-cluster", KubeContext: "fixture-context",
			AdminUser: "ci-admin", ForgejoHost: "forgejo.example.test", TraefikLBIP: "192.0.2.1",
			StateFile: filepath.Join(fx.root, "fixture-state.json"),
		}
		runner := &offlineCacheReloadRunner{}
		errOut.Reset()
		rc := day0.RunReload(context.Background(), cfg, runner, io.Discard, &errOut)
		if wantDay0Error == "" {
			if rc != 0 || runner.loaded != fx.locals["controller"].ref {
				t.Fatalf("Day-0 n'a pas chargé le contrôleur du cache préparé : rc=%d, image=%q, erreur=%s", rc, runner.loaded, &errOut)
			}
		} else if rc == 0 || runner.loaded != "" || !strings.Contains(errOut.String(), wantDay0Error) {
			t.Fatalf("Day-0 devait refuser l'image avant le chargement : rc=%d, image=%q, erreur=%s", rc, runner.loaded, &errOut)
		}
	}
	check(CacheValid, "")

	binary := filepath.Join(kitDir, "linux-arm64", "mca-controller")
	writeOfflineTestFile(t, binary, "controller modifié")
	check(CacheStale, "image locale obsolète")
	if err := os.Remove(binary); err != nil {
		t.Fatal(err)
	}
	check(CacheStale, "fichier source manquant")
	writeOfflineTestFile(t, binary, "bin-mca-controller")
	check(CacheValid, "")

	controller := fx.locals["controller"]
	dockerfile := filepath.Join(fx.root, controller.spec.dockerfileRel)
	writeOfflineTestFile(t, dockerfile, "FROM alpine:latest\n")
	check(CacheStale, "image locale obsolète")
	if err := os.Remove(dockerfile); err != nil {
		t.Fatal(err)
	}

	// Simuler un cache précédent qui n'enregistrait aucune source du contrôleur.
	lockPath := filepath.Join(fx.outDir, "versions.lock")
	lock, err := os.ReadFile(lockPath)
	if err != nil {
		t.Fatal(err)
	}
	var previousLock []string
	for line := range strings.SplitSeq(string(lock), "\n") {
		if !strings.HasPrefix(line, "SRCFILE\t"+controller.ref+"\t") {
			previousLock = append(previousLock, line)
		}
	}
	writeOfflineTestFile(t, lockPath, strings.Join(previousLock, "\n"))
	if err := regenerateSHA256SUMS(fx.outDir, filepath.Join(fx.outDir, "SHA256SUMS")); err != nil {
		t.Fatal(err)
	}
	check(CacheStale, "Relancez la préparation du cache hors ligne")
}

func assertOfflinePullEnv(t *testing.T, env []string) {
	t.Helper()
	var dockerConfig, helmConfig, registryConfig string
	for _, entry := range env {
		key, value, _ := strings.Cut(entry, "=")
		switch key {
		case "DOCKER_CONFIG":
			dockerConfig = value
		case "HELM_CONFIG_HOME":
			helmConfig = value
		case "HELM_REGISTRY_CONFIG":
			registryConfig = value
		}
	}
	if dockerConfig == "" || helmConfig == "" || registryConfig != filepath.Join(dockerConfig, "config.json") {
		t.Fatalf("environnement isolé incomplet : %q", env)
	}
	auth, err := os.ReadFile(registryConfig)
	if err != nil || string(auth) != `{"auths":{}}` {
		t.Fatalf("config.json anonyme absent : %q, %v", auth, err)
	}
}

func TestOfflineParityH219H226(t *testing.T) {
	t.Parallel()
	t.Run("H219_isolated_env_and_pull_timeout", func(t *testing.T) {
		t.Parallel()
		const ref = "docker.io/library/alpine:3.19.1"
		synctest.Test(t, func(t *testing.T) {
			var calls []string
			c := commands{runner: commandRunnerFunc(func(ctx context.Context, cmd Command) error {
				name, args := cmd.Name, cmd.Args
				env := cmd.ExtraEnv
				call := name + " " + strings.Join(args, " ")
				calls = append(calls, call)
				switch {
				case call == "container image pull --progress plain "+ref:
					assertOfflinePullEnv(t, env)
					deadline, ok := ctx.Deadline()
					if !ok || time.Until(deadline) != time.Second {
						t.Fatalf("PULL_TIMEOUT=1 : échéance %v, présente : %t", deadline, ok)
					}
					<-ctx.Done()
					return ctx.Err()
				case strings.HasPrefix(call, "crane pull --format oci --platform linux/arm64 "+ref+" "):
					assertOfflinePullEnv(t, env)
					files, _ := minimalOCIFilesForTest(t, "arm64", "abc")
					for path, data := range files {
						writeOfflineTestFile(t, filepath.Join(args[len(args)-1], path), string(data))
					}
				case strings.HasPrefix(call, "container image load --input "):
					assertOfflinePullEnv(t, env)
					if !pathExists(args[len(args)-1]) {
						t.Fatal("archive OCI absente")
					}
				case call == "container image inspect "+ref:
				default:
					t.Fatalf("commande inattendue : %s", call)
				}
				return nil
			})}
			var out, stderr bytes.Buffer
			if err := c.pullImage(offlinePullTimeout("1"), ref, "linux/arm64", &out, &stderr); err != nil {
				t.Fatalf("pullRemoteImage : %v (out=%s err=%s)", err, &out, &stderr)
			}
			if len(calls) != 4 {
				t.Errorf("attendu : pull natif, repli crane, import et inspection ; obtenu : %q", calls)
			}
		})

		// Exécuter un vrai processus bloqué couvre aussi l'annulation du groupe.
		start := time.Now()
		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()
		err := (execRunner{}).Run(ctx, Command{
			Name: "/bin/sh", Args: []string{"-c", "/bin/sleep 10 & wait"},
			Stdout: io.Discard, Stderr: io.Discard, KillGroup: true,
		})
		if commandExitCode(ctx, err) != 124 || time.Since(start) > 6*time.Second {
			t.Fatalf("processus bloqué : %v, durée %v", err, time.Since(start))
		}
	})

	t.Run("H220_rebuild_previous_hash_and_ignored_ui", func(t *testing.T) {
		t.Parallel()
		fx := setupOfflineParityFixture(t, map[string]string{"controller": "deadbeef00000001"}, "")
		// Supprimer le tar du contrôleur pour forcer la reconstruction (et fournir un tar de repli).
		ctrlRef := fx.locals["controller"].ref
		ctrlTar := filepath.Join(fx.outDir, slugImage(ctrlRef)+".tar")
		fallback := filepath.Join(fx.root, "fallback-ctrl.tar")
		if err := os.Rename(ctrlTar, fallback); err != nil {
			t.Fatal(err)
		}

		var out, errBuf bytes.Buffer
		rc := fx.ops.offlineImages([]string{"--platform", "mac-kiac"}, nil, &out, &errBuf)
		if rc != 0 {
			t.Fatalf("rc=%d out=%s err=%s", rc, out.String(), errBuf.String())
		}
		stdout := out.String()
		if !strings.Contains(stdout, "précédent deadbeef00000001") {
			t.Errorf("ancienne empreinte absente lors du build :\n%s", stdout)
		}
		if !strings.Contains(stdout, "[Ignorée]") || !strings.Contains(stdout, "BUILD_UI_RUNNER") {
			t.Errorf("image UI ignorée non signalée :\n%s", stdout)
		}
	})

	t.Run("H221_unreadable_src_label_not_faked_and_warns", func(t *testing.T) {
		t.Parallel()
		fx := setupOfflineParityFixture(t, nil, "ci-tools")
		ciRef := fx.locals["ci-tools"].ref
		ciHash := fx.locals["ci-tools"].hash

		var out, errBuf bytes.Buffer
		rc := fx.ops.offlineImages([]string{"--platform", "mac-kiac"}, nil, &out, &errBuf)
		if rc != 0 {
			t.Fatalf("rc=%d out=%s err=%s", rc, out.String(), errBuf.String())
		}
		lockBytes, err := os.ReadFile(filepath.Join(fx.outDir, "versions.lock"))
		if err != nil {
			t.Fatal(err)
		}
		wantEmpty := fmt.Sprintf("SRC\t%s\t\n", ciRef)
		badFaked := fmt.Sprintf("SRC\t%s\t%s\n", ciRef, ciHash)
		if strings.Contains(string(lockBytes), badFaked) {
			t.Errorf("étiquette illisible remplacée à tort par l'empreinte attendue :\n%s", string(lockBytes))
		}
		if !strings.Contains(string(lockBytes), wantEmpty) {
			t.Errorf("ligne SRC vide attendue pour %s :\n%s", ciRef, string(lockBytes))
		}
		if !strings.Contains(out.String(), "étiquette de sources illisible pour "+ciRef) {
			t.Errorf("avertissement d'étiquette illisible absent :\n%s", out.String())
		}
	})

	t.Run("H222_atomic_manifest_publish", func(t *testing.T) {
		t.Parallel()
		fx := setupOfflineParityFixture(t, nil, "")
		manifestPath := filepath.Join(fx.outDir, "images.txt")
		writeOfflineTestFile(t, manifestPath, "sentinel\n")
		beforeInfo, err := os.Stat(manifestPath)
		if err != nil {
			t.Fatal(err)
		}
		beforeStat, ok := beforeInfo.Sys().(*syscall.Stat_t)
		if !ok {
			t.Skip("Stat_t indisponible")
		}

		var out, errBuf bytes.Buffer
		rc := fx.ops.offlineImages([]string{"--platform", "mac-kiac"}, nil, &out, &errBuf)
		if rc != 0 {
			t.Fatalf("rc=%d out=%s err=%s", rc, out.String(), errBuf.String())
		}
		afterInfo, err := os.Stat(manifestPath)
		if err != nil {
			t.Fatal(err)
		}
		afterStat, ok := afterInfo.Sys().(*syscall.Stat_t)
		if !ok {
			t.Skip("Stat_t indisponible")
		}
		if beforeStat.Ino == afterStat.Ino {
			t.Errorf("images.txt réécrit sur place (même inœud %d) au lieu d'être publié par renommage atomique", beforeStat.Ino)
		}
	})

	t.Run("H223_controller_only_skip_and_final_save_check", func(t *testing.T) {
		t.Parallel()
		fx := setupOfflineParityFixture(t, nil, "")
		var out, errBuf bytes.Buffer
		if rc := fx.ops.offlineImages([]string{"--platform", "mac-kiac"}, nil, &out, &errBuf); rc != 0 {
			t.Fatalf("préparation complète rc=%d err=%s", rc, errBuf.String())
		}

		// 1. Contrôleur déjà à jour : ne doit PAS reconstruire.
		_ = os.Remove(filepath.Join(fx.root, "container.log"))
		out.Reset()
		errBuf.Reset()
		if rc := fx.ops.offlineImages([]string{"--platform", "mac-kiac", "--only", "controller"}, nil, &out, &errBuf); rc != 0 {
			t.Fatalf("--only controller à jour rc=%d out=%s err=%s", rc, out.String(), errBuf.String())
		}
		cLog, _ := os.ReadFile(filepath.Join(fx.root, "container.log"))
		if strings.Contains(string(cLog), "build --platform") {
			t.Errorf("--only controller a reconstruit alors que l'étiquette du magasin était à jour :\n%s", string(cLog))
		}
		if !strings.Contains(out.String(), "[Skip]") {
			t.Errorf("message [Skip] absent en mode ciblé à jour :\n%s", out.String())
		}

		// 2. Essai final save --output /dev/null en échec : doit échouer.
		writeOfflineTestFile(t, filepath.Join(fx.root, "fail-save-devnull"), "1")
		out.Reset()
		errBuf.Reset()
		rc := fx.ops.offlineImages([]string{"--platform", "mac-kiac", "--only", "controller"}, nil, &out, &errBuf)
		if rc == 0 {
			t.Fatalf("--only controller aurait dû échouer quand save --output /dev/null échoue (out=%s)", out.String())
		}
		if !strings.Contains(errBuf.String(), "incomplète, kiac load image échouerait") {
			t.Errorf("message d'erreur save --output /dev/null absent : %s", errBuf.String())
		}
	})

	t.Run("H224_controller_only_requires_all_other_images", func(t *testing.T) {
		t.Parallel()
		fx := setupOfflineParityFixture(t, nil, "")
		var out, errBuf bytes.Buffer
		if rc := fx.ops.offlineImages([]string{"--platform", "mac-kiac"}, nil, &out, &errBuf); rc != 0 {
			t.Fatalf("préparation complète rc=%d err=%s", rc, errBuf.String())
		}

		// Supprimer une image attendue de images.txt : --only controller doit refuser.
		missingImg := offlineBaseRemoteImages[0]
		manifestPath := filepath.Join(fx.outDir, "images.txt")
		raw, err := os.ReadFile(manifestPath)
		if err != nil {
			t.Fatal(err)
		}
		var kept []string
		for _, line := range strings.Split(string(raw), "\n") {
			if strings.HasPrefix(line, missingImg+"\t") {
				continue
			}
			kept = append(kept, line)
		}
		writeOfflineTestFile(t, manifestPath, strings.Join(kept, "\n"))

		out.Reset()
		errBuf.Reset()
		rc := fx.ops.offlineImages([]string{"--platform", "mac-kiac", "--only", "controller"}, nil, &out, &errBuf)
		if rc == 0 {
			t.Fatalf("--only controller aurait dû refuser un manifeste incomplet (manquant %s)", missingImg)
		}
		if !strings.Contains(errBuf.String(), "absente du manifeste ou du verrou existants") {
			t.Errorf("message d'image manquante absent : %s", errBuf.String())
		}
	})

	t.Run("H225_controller_only_rebuilds_resources_purges_obsolete_and_verifies_sums", func(t *testing.T) {
		t.Parallel()
		fx := setupOfflineParityFixture(t, nil, "")
		var out, errBuf bytes.Buffer
		if rc := fx.ops.offlineImages([]string{"--platform", "mac-kiac"}, nil, &out, &errBuf); rc != 0 {
			t.Fatalf("préparation complète rc=%d err=%s", rc, errBuf.String())
		}

		// Modifier le binaire du contrôleur pour obtenir une nouvelle référence.
		kitDir := filepath.Join(fx.root, "kit")
		writeOfflineTestFile(t, filepath.Join(kitDir, "linux-arm64", "mca-controller"), "bin-controller-v2")
		ctrlSpec, _ := findLocalImageSpec(offlineLocalSpecs(true), "controller")
		newCtrl, err := resolveLocalImage(fx.root, "arm64", ctrlSpec)
		if err != nil {
			t.Fatal(err)
		}
		writeMinimalOCITarForTest(t, filepath.Join(fx.root, "fallback-ctrl.tar"), "arm64", newCtrl.hash)

		// Déposer une archive locale obsolète qui n'est PAS une ancienne référence du contrôleur.
		obsoleteTar := filepath.Join(fx.outDir, "docker.io_local_obsolete-worker_src-0000000000000000.tar")
		writeOfflineTestFile(t, obsoleteTar, "old-tar")

		out.Reset()
		errBuf.Reset()
		if rc := fx.ops.offlineImages([]string{"--platform", "mac-kiac", "--only", "controller"}, nil, &out, &errBuf); rc != 0 {
			t.Fatalf("--only controller v2 rc=%d out=%s err=%s", rc, out.String(), errBuf.String())
		}

		// 1. Archive obsolète retirée.
		if _, err := os.Stat(obsoleteTar); !os.IsNotExist(err) {
			t.Errorf("archive locale obsolète non retirée en mode ciblé : %s", obsoleteTar)
		}
		// 2. offline-resources.tar.gz contient le nouveau versions.lock avec newCtrl.ref.
		resArchive := filepath.Join(fx.outDir, "offline-resources.tar.gz")
		f, err := os.Open(resArchive)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		gz, err := gzip.NewReader(f)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = gz.Close() }()
		tr := tar.NewReader(gz)
		var embeddedLock string
		for {
			hdr, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			if strings.TrimPrefix(hdr.Name, "./") == "versions.lock" {
				b, err := io.ReadAll(tr)
				if err != nil {
					t.Fatal(err)
				}
				embeddedLock = string(b)
			}
		}
		if !strings.Contains(embeddedLock, newCtrl.ref) {
			t.Errorf("offline-resources.tar.gz embarque un versions.lock périmé (attendu %s) :\n%s", newCtrl.ref, embeddedLock)
		}
		// 3. Vérification SHA256SUMS signalée.
		if !strings.Contains(out.String(), "SHA256SUMS généré et vérifié") {
			t.Errorf("vérification SHA256SUMS non confirmée en mode ciblé :\n%s", out.String())
		}
	})

	t.Run("H226_resources_archive_empty_dir_symlink_missing_tree_all_secrets", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		writeOfflineTestFile(t, filepath.Join(root, "config", "projects.yaml"), "projects: []\n")
		writeOfflineTestFile(t, filepath.Join(root, "code", "demo-app", "package-lock.json"), validDemoPkgLockJSON(t))
		writeOfflineTestFile(t, filepath.Join(root, "code", "demo-app", "README.md"), "hello\n")
		writeOfflineTestFile(t, filepath.Join(root, "code", "gitops", "apps-gitops", "README.md"), "apps\n")
		writeOfflineTestFile(t, filepath.Join(root, "code", "gitops", "infra-gitops", "README.md"), "infra\n")
		lockPath := filepath.Join(root, "versions.lock")
		writeOfflineTestFile(t, lockPath, "CHART\targo-cd\t7.6.4\n")

		// Répertoire vide + lien symbolique.
		emptyDir := filepath.Join(root, "code", "demo-app", "empty-sub")
		if err := os.MkdirAll(emptyDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("README.md", filepath.Join(root, "code", "demo-app", "link-readme")); err != nil {
			t.Fatal(err)
		}

		outArchive := filepath.Join(root, "offline-resources.tar.gz")
		var out, errBuf bytes.Buffer
		if err := buildResourcesArchive(root, lockPath, outArchive, &out, &errBuf); err != nil {
			t.Fatalf("buildResourcesArchive : %v", err)
		}
		f, err := os.Open(outArchive)
		if err != nil {
			t.Fatal(err)
		}
		gz, err := gzip.NewReader(f)
		if err != nil {
			t.Fatal(err)
		}
		tr := tar.NewReader(gz)
		hasEmptyDir := false
		hasSymlink := false
		for {
			hdr, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			clean := strings.TrimPrefix(hdr.Name, "./")
			if (clean == "demo-app/empty-sub" || clean == "demo-app/empty-sub/") && hdr.Typeflag == tar.TypeDir {
				hasEmptyDir = true
			}
			if clean == "demo-app/link-readme" && hdr.Typeflag == tar.TypeSymlink && hdr.Linkname == "README.md" {
				hasSymlink = true
			}
		}
		_ = gz.Close()
		_ = f.Close()
		if !hasEmptyDir {
			t.Errorf("répertoire vide demo-app/empty-sub/ omis de l'archive")
		}
		if !hasSymlink {
			t.Errorf("lien symbolique demo-app/link-readme non conservé comme TypeSymlink")
		}

		// Arbre source absent : doit échouer.
		if err := os.RemoveAll(filepath.Join(root, "code", "gitops", "infra-gitops")); err != nil {
			t.Fatal(err)
		}
		if err := buildResourcesArchive(root, lockPath, outArchive, &out, &errBuf); err == nil {
			t.Errorf("buildResourcesArchive aurait dû échouer quand infra-gitops est absent")
		}
		writeOfflineTestFile(t, filepath.Join(root, "code", "gitops", "infra-gitops", "README.md"), "infra\n")

		// Plusieurs fichiers texte avec secrets + un fichier binaire : doit énumérer TOUS les textes et ignorer le binaire.
		writeOfflineTestFile(t, filepath.Join(root, "code", "demo-app", "secret1.txt"), "password: MySecretValue1\n")
		writeOfflineTestFile(t, filepath.Join(root, "code", "gitops", "apps-gitops", "secret2.txt"), "BEGIN RSA PRIVATE KEY\n")
		if err := os.WriteFile(filepath.Join(root, "code", "demo-app", "binary.dat"), []byte{0x00, 0x01, 'C', 'h', 'a', 'n', 'g', 'e', 'M', 'e', '1', '2', '3'}, 0o600); err != nil {
			t.Fatal(err)
		}
		out.Reset()
		errBuf.Reset()
		err = buildResourcesArchive(root, lockPath, outArchive, &out, &errBuf)
		if err == nil {
			t.Fatalf("buildResourcesArchive aurait dû échouer sur les motifs de secret")
		}
		errStr := errBuf.String()
		if !strings.Contains(errStr, "demo-app/secret1.txt") || !strings.Contains(errStr, "apps-gitops/secret2.txt") {
			t.Errorf("tous les fichiers texte avec secret doivent être énumérés :\n%s", errStr)
		}
		if strings.Contains(errStr, "binary.dat") {
			t.Errorf("fichier binaire ne doit pas déclencher le contrôle texte :\n%s", errStr)
		}
	})
}

func TestOfflineOnlyCIToolsKeepsBuilderAndVerifiesFullKit(t *testing.T) {
	fx := setupOfflineParityFixture(t, nil, "")
	var out, stderr bytes.Buffer
	run := func(args ...string) int {
		out.Reset()
		stderr.Reset()
		return fx.ops.offlineImages(append([]string{"--platform", "mac-kiac"}, args...), nil, &out, &stderr)
	}
	if rc := run(); rc != 0 {
		t.Fatalf("full cache: rc=%d %s", rc, &stderr)
	}
	logPath := filepath.Join(fx.root, "container.log")
	_ = os.Remove(logPath)
	if rc := run("--only", "ci-tools"); rc != 0 {
		t.Fatalf("ci-tools only: rc=%d %s", rc, &stderr)
	}
	log, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(log), "builder stop") || strings.Contains(string(log), "builder delete") {
		t.Fatalf("targeted build stopped the builder: %s", log)
	}
	if rc := run("--check"); rc != 0 {
		t.Fatalf("full verification: rc=%d %s", rc, &stderr)
	}
}

func TestOfflineOnlyCarriesPreviousChecksumForUnchangedArchive(t *testing.T) {
	fx := setupOfflineParityFixture(t, nil, "")
	var errOut bytes.Buffer
	run := func(args ...string) int {
		return fx.ops.offlineImages(append([]string{"--platform", "mac-kiac"}, args...), nil, io.Discard, &errOut)
	}
	if rc := run(); rc != 0 {
		t.Fatalf("full cache: rc=%d %s", rc, &errOut)
	}
	unchanged := filepath.Join(fx.outDir, slugImage(offlineBaseRemoteImages[0])+".tar")
	writeOfflineTestFile(t, unchanged, "corruption after preparation")
	if rc := run("--only", "controller"); rc != 0 {
		t.Fatalf("targeted cache: rc=%d %s", rc, &errOut)
	}
	if rc := run("--check"); rc != 1 || !strings.Contains(errOut.String(), "somme SHA-256 invalide") {
		t.Fatalf("full verification must see unchanged archive corruption: rc=%d %s", rc, &errOut)
	}
}

func TestOfflineStagingPublishesNewKitTogether(t *testing.T) {
	out := filepath.Join(t.TempDir(), "offline-images")
	if err := os.Mkdir(out, 0o700); err != nil {
		t.Fatal(err)
	}
	writeOfflineTestFile(t, filepath.Join(out, "images.txt"), "old")
	staged, err := stageOfflineKit(out)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.RemoveAll(staged) }()
	if err := writeFileAtomic(filepath.Join(staged, "images.txt"), []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	check := func(want string) {
		t.Helper()
		got, err := os.ReadFile(filepath.Join(out, "images.txt"))
		if err != nil || string(got) != want {
			t.Fatalf("published manifest: %q, err=%v, want %q", got, err, want)
		}
	}
	check("old")
	if err := exchangeOfflineDirectories(staged, out); err != nil {
		t.Fatal(err)
	}
	check("new")
}

func TestOfflineCacheLockSerializesReadersAndWriters(t *testing.T) {
	parent := t.TempDir()
	unlock, err := lockOfflineCache(parent, false)
	if err != nil {
		t.Fatal(err)
	}
	reader := make(chan error, 1)
	go func() {
		release, err := lockOfflineCache(parent, true)
		if err == nil {
			release()
		}
		reader <- err
	}()
	select {
	case err := <-reader:
		unlock()
		t.Fatalf("reader entered during publication: %v", err)
	case <-time.After(25 * time.Millisecond):
	}
	unlock()
	select {
	case err := <-reader:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("reader did not resume after publication")
	}
}
