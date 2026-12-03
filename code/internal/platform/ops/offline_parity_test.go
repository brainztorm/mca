package ops

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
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

func writeOfflineTestTool(t *testing.T, dir, name, body string) {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("#!/bin/sh\nset -eu\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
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
	binDir string
	outDir string
	locals map[string]*resolvedLocal
}

func setupOfflineParityFixture(t *testing.T, labelOverride map[string]string, omitLabelRole string) *offlineParityFixture {
	t.Helper()
	return setupOfflineParityFixtureWithKit(t, labelOverride, omitLabelRole, "")
}

func setupOfflineParityFixtureWithKit(t *testing.T, labelOverride map[string]string, omitLabelRole, externalKit string) *offlineParityFixture {
	t.Helper()
	root := t.TempDir()
	binDir := filepath.Join(root, "fakebin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	kitDir := filepath.Join(root, "kit")
	outDir := filepath.Join(root, ".local", "offline-images")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MCA_PLATFORM_DIR", root)
	if externalKit != "" {
		kitDir = externalKit
		t.Setenv("MCA_GO_DIR", "")
		t.Setenv("MCA_CONTRACT_GO_DIR", kitDir)
	} else {
		t.Setenv("MCA_GO_DIR", kitDir)
	}
	t.Setenv("BUILD_UI_RUNNER", "0")
	t.Setenv("HOME", root)
	t.Setenv("PATH", binDir+":"+os.Getenv("PATH"))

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

	writeOfflineTestTool(t, binDir, "container", `echo "$*" >> "$HOME/container.log"
case "$*" in
  "image list --format json") /bin/cat "$HOME/inventory.json" ;;
  "image save --output /dev/null "*)
    if [ -f "$HOME/fail-save-devnull" ]; then exit 1; fi
    exit 0 ;;
  "image save --platform "*" --output "*)
    out="$6"
    src="${out%.tmp}"
    if [ -f "$src" ]; then
      /bin/cp "$src" "$out"
    else
      /bin/cp "$HOME/fallback-ctrl.tar" "$out"
    fi ;;
  *) exit 0 ;;
esac`)
	for _, tool := range []string{"kiac", "crane"} {
		writeOfflineTestTool(t, binDir, tool, "exit 0")
	}
	writeOfflineTestTool(t, binDir, "helm", `[ "$1" != template ] || echo 'image: docker.io/library/alpine:3.19.1'`)
	writeOfflineTestTool(t, binDir, "du", `printf '42M\t%s\n' "$2"`)

	return &offlineParityFixture{
		root:   root,
		binDir: binDir,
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
	return "", "", nil
}

func TestOfflineCacheWithExternalKitCanReloadController(t *testing.T) {
	kitDir := t.TempDir()
	fx := setupOfflineParityFixtureWithKit(t, nil, "", kitDir)
	var out, errOut bytes.Buffer
	if rc := RunOfflineImages([]string{"--platform", "mac-kiac"}, nil, &out, &errOut); rc != 0 {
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

func TestOfflineParityH219H226(t *testing.T) {
	t.Run("H219_isolated_env_and_pull_timeout", func(t *testing.T) {
		root := t.TempDir()
		binDir := filepath.Join(root, "bin")
		if err := os.MkdirAll(binDir, 0o755); err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", binDir+":"+os.Getenv("PATH"))
		t.Setenv("DOCKER_CONFIG", "/nonexistent/host/docker")
		t.Setenv("HELM_CONFIG_HOME", "/nonexistent/host/helm")
		t.Setenv("PULL_TIMEOUT", "1")

		envLog := filepath.Join(root, "env.log")
		sampleTar := filepath.Join(root, "sample.tar")
		writeMinimalOCITarForTest(t, sampleTar, "arm64", "abc")

		writeOfflineTestTool(t, binDir, "container", fmt.Sprintf(`case "$1 $2 $3" in
  "image pull --progress")
    printf 'CONTAINER_DOCKER_CONFIG=%%s\nCONTAINER_HELM_CONFIG=%%s\nCONTAINER_REG_CFG=%%s\n' "${DOCKER_CONFIG:-}" "${HELM_CONFIG_HOME:-}" "${HELM_REGISTRY_CONFIG:-}" >> %q
    if [ -f "${DOCKER_CONFIG:-}/config.json" ]; then
      printf 'CONTAINER_AUTH_JSON=%%s\n' "$(/bin/cat "${DOCKER_CONFIG}/config.json")" >> %q
    fi
    /bin/sleep 10
    exit 0 ;;
  "image load --input")
    exit 0 ;;
  "image inspect "*)
    exit 0 ;;
esac
exit 0`, envLog, envLog))

		writeOfflineTestTool(t, binDir, "crane", fmt.Sprintf(`printf 'CRANE_DOCKER_CONFIG=%%s\nCRANE_HELM_CONFIG=%%s\n' "${DOCKER_CONFIG:-}" "${HELM_CONFIG_HOME:-}" >> %q
dest="$7"
/bin/mkdir -p "$dest"
/usr/bin/tar -C "$dest" -xf %q
exit 0`, envLog, sampleTar))

		start := time.Now()
		var out, errBuf bytes.Buffer
		err := pullRemoteImage("docker.io/library/alpine:3.19.1", "linux/arm64", &out, &errBuf)
		elapsed := time.Since(start)
		if err != nil {
			t.Fatalf("pullRemoteImage a échoué : %v (out=%s err=%s)", err, out.String(), errBuf.String())
		}
		if elapsed > 6*time.Second {
			t.Fatalf("PULL_TIMEOUT=1 non respecté : durée %v", elapsed)
		}
		rawLog, err := os.ReadFile(envLog)
		if err != nil {
			t.Fatal(err)
		}
		logText := string(rawLog)
		if strings.Contains(logText, "/nonexistent/host/docker") || strings.Contains(logText, "/nonexistent/host/helm") {
			t.Fatalf("environnement hôte hérité au lieu d'isolé :\n%s", logText)
		}
		if !strings.Contains(logText, `CONTAINER_AUTH_JSON={"auths":{}}`) {
			t.Fatalf("config.json anonyme absent :\n%s", logText)
		}
		if !strings.Contains(logText, "CRANE_DOCKER_CONFIG=") || !strings.Contains(logText, "CRANE_HELM_CONFIG=") {
			t.Fatalf("variables isolées absentes sur crane :\n%s", logText)
		}
	})

	t.Run("H220_rebuild_previous_hash_and_ignored_ui", func(t *testing.T) {
		fx := setupOfflineParityFixture(t, map[string]string{"controller": "deadbeef00000001"}, "")
		// Supprimer le tar du contrôleur pour forcer la reconstruction (et fournir un tar de repli).
		ctrlRef := fx.locals["controller"].ref
		ctrlTar := filepath.Join(fx.outDir, slugImage(ctrlRef)+".tar")
		fallback := filepath.Join(fx.root, "fallback-ctrl.tar")
		if err := os.Rename(ctrlTar, fallback); err != nil {
			t.Fatal(err)
		}

		var out, errBuf bytes.Buffer
		rc := RunOfflineImages([]string{"--platform", "mac-kiac"}, nil, &out, &errBuf)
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
		fx := setupOfflineParityFixture(t, nil, "ci-tools")
		ciRef := fx.locals["ci-tools"].ref
		ciHash := fx.locals["ci-tools"].hash

		var out, errBuf bytes.Buffer
		rc := RunOfflineImages([]string{"--platform", "mac-kiac"}, nil, &out, &errBuf)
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
		rc := RunOfflineImages([]string{"--platform", "mac-kiac"}, nil, &out, &errBuf)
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
		fx := setupOfflineParityFixture(t, nil, "")
		var out, errBuf bytes.Buffer
		if rc := RunOfflineImages([]string{"--platform", "mac-kiac"}, nil, &out, &errBuf); rc != 0 {
			t.Fatalf("préparation complète rc=%d err=%s", rc, errBuf.String())
		}

		// 1. Contrôleur déjà à jour : ne doit PAS reconstruire.
		_ = os.Remove(filepath.Join(fx.root, "container.log"))
		out.Reset()
		errBuf.Reset()
		if rc := RunOfflineImages([]string{"--platform", "mac-kiac", "--only", "controller"}, nil, &out, &errBuf); rc != 0 {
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
		rc := RunOfflineImages([]string{"--platform", "mac-kiac", "--only", "controller"}, nil, &out, &errBuf)
		if rc == 0 {
			t.Fatalf("--only controller aurait dû échouer quand save --output /dev/null échoue (out=%s)", out.String())
		}
		if !strings.Contains(errBuf.String(), "incomplète, kiac load image échouerait") {
			t.Errorf("message d'erreur save --output /dev/null absent : %s", errBuf.String())
		}
	})

	t.Run("H224_controller_only_requires_all_other_images", func(t *testing.T) {
		fx := setupOfflineParityFixture(t, nil, "")
		var out, errBuf bytes.Buffer
		if rc := RunOfflineImages([]string{"--platform", "mac-kiac"}, nil, &out, &errBuf); rc != 0 {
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
		rc := RunOfflineImages([]string{"--platform", "mac-kiac", "--only", "controller"}, nil, &out, &errBuf)
		if rc == 0 {
			t.Fatalf("--only controller aurait dû refuser un manifeste incomplet (manquant %s)", missingImg)
		}
		if !strings.Contains(errBuf.String(), "absente du manifeste ou du verrou existants") {
			t.Errorf("message d'image manquante absent : %s", errBuf.String())
		}
	})

	t.Run("H225_controller_only_rebuilds_resources_purges_obsolete_and_verifies_sums", func(t *testing.T) {
		fx := setupOfflineParityFixture(t, nil, "")
		var out, errBuf bytes.Buffer
		if rc := RunOfflineImages([]string{"--platform", "mac-kiac"}, nil, &out, &errBuf); rc != 0 {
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
		if rc := RunOfflineImages([]string{"--platform", "mac-kiac", "--only", "controller"}, nil, &out, &errBuf); rc != 0 {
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

