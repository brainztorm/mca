package ops

import (
	"archive/tar"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/brainztorm/mca/code/internal/platform/oci"
)

func repoRootForOpsTest(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for d := wd; d != "/"; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "code", "go.mod")); err == nil {
			return d
		}
	}
	t.Fatalf("racine du projet introuvable depuis %s", wd)
	return ""
}

type testOCIConfigBody struct {
	Labels map[string]string `json:"Labels"`
}

type testOCIConfig struct {
	Architecture string            `json:"architecture"`
	OS           string            `json:"os"`
	Config       testOCIConfigBody `json:"config"`
}

type testOCIDesc struct {
	Digest   string       `json:"digest"`
	Size     int          `json:"size"`
	Platform *ociPlatform `json:"platform,omitempty"`
}

type testOCIManifest struct {
	SchemaVersion int         `json:"schemaVersion"`
	Config        testOCIDesc `json:"config"`
}

type testOCIIndex struct {
	SchemaVersion int           `json:"schemaVersion"`
	Manifests     []testOCIDesc `json:"manifests"`
}

func minimalOCIFilesForTest(t *testing.T, targetArch, srcHash string) (map[string][]byte, string) {
	t.Helper()
	cfgDoc := testOCIConfig{
		Architecture: targetArch,
		OS:           "linux",
		Config: testOCIConfigBody{
			Labels: map[string]string{
				"org.mca.src-hash": srcHash,
			},
		},
	}
	cfgBytes, err := json.Marshal(cfgDoc)
	if err != nil {
		t.Fatal(err)
	}
	cfgSum := sha256.Sum256(cfgBytes)
	cfgHex := hex.EncodeToString(cfgSum[:])
	cfgDigest := "sha256:" + cfgHex

	manDoc := testOCIManifest{
		SchemaVersion: 2,
		Config: testOCIDesc{
			Digest: cfgDigest,
			Size:   len(cfgBytes),
		},
	}
	manBytes, err := json.Marshal(manDoc)
	if err != nil {
		t.Fatal(err)
	}
	manSum := sha256.Sum256(manBytes)
	manHex := hex.EncodeToString(manSum[:])
	manDigest := "sha256:" + manHex

	idxDoc := testOCIIndex{
		SchemaVersion: 2,
		Manifests: []testOCIDesc{
			{
				Digest: manDigest,
				Size:   len(manBytes),
				Platform: &ociPlatform{
					Architecture: targetArch,
					OS:           "linux",
				},
			},
		},
	}
	idxBytes, err := json.Marshal(idxDoc)
	if err != nil {
		t.Fatal(err)
	}

	return map[string][]byte{
		"index.json":             idxBytes,
		"blobs/sha256/" + cfgHex: cfgBytes,
		"blobs/sha256/" + manHex: manBytes,
	}, manDigest
}

func writeMinimalOCITarForTest(t *testing.T, tarPath, targetArch, srcHash string) string {
	t.Helper()
	files, manDigest := minimalOCIFilesForTest(t, targetArch, srcHash)
	f, err := os.Create(tarPath)
	if err != nil {
		t.Fatal(err)
	}
	tw := tar.NewWriter(f)
	writeEntry := func(name string, data []byte) {
		hdr := &tar.Header{
			Name:     name,
			Mode:     0o644,
			Size:     int64(len(data)),
			Typeflag: tar.TypeReg,
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		writeEntry(name, files[name])
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return manDigest
}

func TestOfflineLocalSpecsNoPythonDockerfilesOrScripts(t *testing.T) {
	t.Parallel()
	emptyRoot := t.TempDir()
	specs := offlineLocalSpecs(true)
	wantRoles := map[string]string{
		"controller":    "mca-controller",
		"restore":       "mca-restore",
		"renovate":      "mca-renovate",
		"sonar-gate":    "mca-sonar-gate",
		"repair-node":   "mca-worker-repair",
		"ui-runner":     "mca-worker-ui",
		"ci-tools":      "mca-ci-tools",
		"sonar-scanner": "sonar-scanner-cli",
	}
	if len(specs) != len(wantRoles) {
		t.Fatalf("attendu %d specs locales, obtenu %d", len(wantRoles), len(specs))
	}

	forbiddenDFs := []string{
		"Dockerfile.controller",
		"Dockerfile.repair-node",
		"Dockerfile.ui-runner",
		"controller.pip.txt",
		".py",
		".sh",
		".rb",
	}

	for _, spec := range specs {
		wantImg, ok := wantRoles[spec.role]
		if !ok {
			t.Fatalf("rôle inattendu : %s", spec.role)
		}
		if spec.imageName != wantImg {
			t.Errorf("rôle %s : imageName=%q, attendu %q", spec.role, spec.imageName, wantImg)
		}
		fallback, _, err := oci.ReadImageDockerfile(emptyRoot, spec.dockerfileRel)
		if spec.isGo && err != nil {
			t.Fatalf("rôle %s : Dockerfile de secours absent : %v", spec.role, err)
		}
		for _, bad := range forbiddenDFs {
			if strings.Contains(spec.dockerfileRel, bad) {
				t.Errorf("rôle %s : dockerfileRel=%q référence %q", spec.role, spec.dockerfileRel, bad)
			}
			if strings.Contains(string(fallback), bad) {
				t.Errorf("rôle %s : fallbackDockerfile référence %q", spec.role, bad)
			}
			for _, ef := range spec.extraFiles {
				if strings.Contains(ef.srcRel, bad) || strings.Contains(ef.dstRel, bad) {
					t.Errorf("rôle %s : extraFile=%+v référence %q", spec.role, ef, bad)
				}
			}
		}
	}

	specsNoUI := offlineLocalSpecs(false)
	for _, s := range specsNoUI {
		if s.role == "ui-runner" {
			t.Fatalf("ui-runner ne doit pas être inclus quand withUI=false")
		}
	}
}

// The shared OCI reader resolves external kits from the process environment.
func runOfflineKitTest(t *testing.T, goDir string) bool {
	t.Helper()
	if os.Getenv("MCA_TEST_OFFLINE_KIT_CASE") == t.Name() {
		return true
	}
	t.Parallel()
	cmd := exec.Command(os.Args[0], "-test.run=^"+t.Name()+"$")
	cmd.Env = append(os.Environ(), "MCA_TEST_OFFLINE_KIT_CASE="+t.Name(), "MCA_GO_DIR="+goDir, "MCA_CONTRACT_GO_DIR=")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("kit Go : %v\n%s", err, out)
	}
	return false
}

func TestOfflinePrepareContextAndLockFromPurgedCopy(t *testing.T) {
	if !runOfflineKitTest(t, "") {
		return
	}
	realRoot := repoRootForOpsTest(t)
	purgedRoot := t.TempDir()

	// Copier uniquement les Dockerfiles autonomes + fichiers tiers non-scripts (zéro .py/.sh/.rb).
	specs := offlineLocalSpecs(true)
	for _, spec := range specs {
		srcDF := filepath.Join(realRoot, filepath.FromSlash(spec.dockerfileRel))
		dstDF := filepath.Join(purgedRoot, filepath.FromSlash(spec.dockerfileRel))
		if err := copySingleFileMode(srcDF, dstDF, 0o644); err != nil {
			t.Fatalf("copie Dockerfile %s : %v", spec.dockerfileRel, err)
		}
		for _, ef := range spec.extraFiles {
			src := filepath.Join(realRoot, filepath.FromSlash(ef.srcRel))
			dst := filepath.Join(purgedRoot, filepath.FromSlash(ef.srcRel))
			if err := copySingleFileMode(src, dst, 0o644); err != nil {
				t.Fatalf("copie extra %s : %v", ef.srcRel, err)
			}
		}
	}

	// Déposer des binaires linux-arm64 factices sous .local/bin/mca/linux-arm64/.
	binDir := filepath.Join(purgedRoot, ".local", "bin", "mca-go", "linux-arm64")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, spec := range specs {
		for _, b := range spec.binaries {
			if err := os.WriteFile(filepath.Join(binDir, b), []byte("fake-elf-"+b), 0o755); err != nil {
				t.Fatal(err)
			}
		}
	}

	// Vérifier que purgedRoot est vierge de tout .py/.sh/.rb.
	if err := filepath.WalkDir(purgedRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			for _, ext := range []string{".py", ".sh", ".rb"} {
				if strings.HasSuffix(path, ext) {
					t.Fatalf("fichier script interdit dans purgedRoot : %s", path)
				}
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	buildDir := filepath.Join(purgedRoot, ".local", "build")
	outDir := filepath.Join(purgedRoot, ".local", "offline-images")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}

	var locals []resolvedLocal
	var manifestLines []string
	for _, spec := range specs {
		res, err := resolveLocalImage(purgedRoot, "arm64", spec)
		if err != nil {
			t.Fatalf("resolveLocalImage(%s) : %v", spec.role, err)
		}
		locals = append(locals, *res)

		// Empreinte 100 % cohérente avec HashSourceFiles (utilisé par VerifyOfflineCache).
		if len(res.srcFiles) == 0 {
			t.Fatalf("%s : srcFiles vide alors que tous les fichiers sont sous purgedRoot", spec.role)
		}
		checkHash, err := HashSourceFiles(purgedRoot, res.srcFiles)
		if err != nil {
			t.Fatalf("%s : HashSourceFiles : %v", spec.role, err)
		}
		if checkHash != res.hash {
			t.Fatalf("%s : HashSourceFiles=%s ≠ resolveLocalImage=%s", spec.role, checkHash, res.hash)
		}

		// Préparation du contexte de build.
		if err := prepareBuildContext(purgedRoot, buildDir, "arm64", spec); err != nil {
			t.Fatalf("prepareBuildContext(%s) : %v", spec.role, err)
		}
		ctxDir := filepath.Join(buildDir, spec.role)
		if _, err := os.Stat(filepath.Join(ctxDir, "Dockerfile")); err != nil {
			t.Errorf("%s : Dockerfile absent de ctxDir", spec.role)
		}
		for _, b := range spec.binaries {
			st, err := os.Stat(filepath.Join(ctxDir, b))
			if err != nil {
				t.Errorf("%s : binaire %s absent de ctxDir", spec.role, b)
			} else if st.Mode()&0o111 == 0 {
				t.Errorf("%s : binaire %s non exécutable dans ctxDir (mode %o)", spec.role, b, st.Mode())
			}
		}
		for _, ef := range spec.extraFiles {
			if _, err := os.Stat(filepath.Join(ctxDir, filepath.FromSlash(ef.dstRel))); err != nil {
				t.Errorf("%s : extra %s absent de ctxDir", spec.role, ef.dstRel)
			}
		}
		if err := filepath.WalkDir(ctxDir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() {
				for _, ext := range []string{".py", ".sh", ".rb"} {
					if strings.HasSuffix(path, ext) {
						t.Errorf("%s : script interdit copié dans ctxDir : %s", spec.role, path)
					}
				}
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}

		tarName := slugImage(res.ref) + ".tar"
		manDigest := writeMinimalOCITarForTest(t, filepath.Join(outDir, tarName), "arm64", res.hash)
		manifestLines = append(manifestLines, res.ref+"\t"+tarName+"\t"+manDigest)
	}

	// Vérifier les lignes LOCALIMAGE (dont les 6 alias *-go) et la validation complète via VerifyOfflineCache.
	lockLines := appendLocalImageLockLines(nil, locals, nil)
	lockText := strings.Join(lockLines, "\n") + "\n"
	for _, wantKey := range []string{
		"LOCALIMAGE\tcontroller\tdocker.io/local/mca-controller:src-",
		"LOCALIMAGE\tcontroller-go\tdocker.io/local/mca-controller:src-",
		"LOCALIMAGE\trestore\tdocker.io/local/mca-restore:src-",
		"LOCALIMAGE\trestore-go\tdocker.io/local/mca-restore:src-",
		"LOCALIMAGE\trenovate\tdocker.io/local/mca-renovate:src-",
		"LOCALIMAGE\trenovate-go\tdocker.io/local/mca-renovate:src-",
		"LOCALIMAGE\tsonar-gate\tdocker.io/local/mca-sonar-gate:src-",
		"LOCALIMAGE\tsonar-gate-go\tdocker.io/local/mca-sonar-gate:src-",
		"LOCALIMAGE\trepair-node\tdocker.io/local/mca-worker-repair:src-",
		"LOCALIMAGE\trepair-node-go\tdocker.io/local/mca-worker-repair:src-",
		"LOCALIMAGE\tui-runner\tdocker.io/local/mca-worker-ui:src-",
		"LOCALIMAGE\tui-runner-go\tdocker.io/local/mca-worker-ui:src-",
		"LOCALIMAGE\tci-tools\tdocker.io/local/mca-ci-tools:src-",
		"LOCALIMAGE\tsonar-scanner\tdocker.io/local/sonar-scanner-cli:src-",
	} {
		if !strings.Contains(lockText, wantKey) {
			t.Errorf("entrée %q absente de versions.lock :\n%s", wantKey, lockText)
		}
	}

	if err := os.WriteFile(filepath.Join(outDir, "images.txt"), []byte(strings.Join(manifestLines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outDir, "versions.lock"), []byte(lockText), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := regenerateSHA256SUMS(outDir, filepath.Join(outDir, "SHA256SUMS")); err != nil {
		t.Fatal(err)
	}

	rep := VerifyOfflineCache(purgedRoot, "arm64")
	if rep.State != CacheValid {
		t.Fatalf("VerifyOfflineCache attendu valid, obtenu %s (%v)", rep.State, rep.Errors)
	}

	// Modifier un binaire Go doit être détecté comme CacheStale par VerifyOfflineCache.
	if err := os.WriteFile(filepath.Join(binDir, "mca-controller"), []byte("updated-elf-controller"), 0o755); err != nil {
		t.Fatal(err)
	}
	repStale := VerifyOfflineCache(purgedRoot, "arm64")
	if repStale.State != CacheStale {
		t.Fatalf("VerifyOfflineCache attendu stale après modification binaire Go, obtenu %s (%v)", repStale.State, repStale.Errors)
	}
}

func TestVerifyOfflineCacheBackwardsCompatibleWithLegacyPythonCache(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	srcRel := "code/images/Dockerfile.controller"
	srcFull := filepath.Join(root, filepath.FromSlash(srcRel))
	if err := os.MkdirAll(filepath.Dir(srcFull), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(srcFull, []byte("FROM alpine:3.19.1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	hash, err := HashSourceFiles(root, []string{srcRel})
	if err != nil {
		t.Fatal(err)
	}

	outDir := filepath.Join(root, ".local", "offline-images")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	ref := "docker.io/local/mca-controller:src-" + hash
	tarName := slugImage(ref) + ".tar"
	manDigest := writeMinimalOCITarForTest(t, filepath.Join(outDir, tarName), "arm64", hash)

	if err := os.WriteFile(filepath.Join(outDir, "images.txt"), []byte(ref+"\t"+tarName+"\t"+manDigest+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lock := strings.Join([]string{
		"SRC\t" + ref + "\t" + hash,
		"LOCALIMAGE\tcontroller\t" + ref,
		"SRCFILE\t" + ref + "\t" + srcRel,
		"IMAGE\t" + ref + "\t" + manDigest,
	}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(outDir, "versions.lock"), []byte(lock), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := regenerateSHA256SUMS(outDir, filepath.Join(outDir, "SHA256SUMS")); err != nil {
		t.Fatal(err)
	}

	rep := VerifyOfflineCache(root, "arm64")
	if rep.State != CacheValid {
		t.Fatalf("compatibilité cache Python cassée : %s (%v)", rep.State, rep.Errors)
	}
	if err := os.WriteFile(filepath.Join(outDir, "SHA256SUMS"), []byte("\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if rep := VerifyOfflineCache(root, "arm64"); rep.State != CacheCorrupted || !strings.Contains(strings.Join(rep.Errors, " "), "SHA256SUMS") {
		t.Fatalf("une liste de sommes blanche doit être signalée comme corrompue : %+v", rep)
	}

}

func TestOfflineResolveWithExternalGoDirAndFallbackDockerfile(t *testing.T) {
	// Simule une copie purgée sans code/cmd/ et avec MCA_GO_DIR externe.
	root := t.TempDir()
	extGoDir := os.Getenv("MCA_GO_DIR")
	if os.Getenv("MCA_TEST_OFFLINE_KIT_CASE") != t.Name() {
		extGoDir = t.TempDir()
	}
	if !runOfflineKitTest(t, extGoDir) {
		return
	}

	binDir := filepath.Join(extGoDir, "linux-arm64")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, b := range []string{"mca-controller", "mca-netpol-gate", "mca-sonar-gate"} {
		if err := os.WriteFile(filepath.Join(binDir, b), []byte("ext-bin-"+b), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	spec, ok := findLocalImageSpec(offlineLocalSpecs(true), "controller")
	if !ok {
		t.Fatal("spec controller introuvable")
	}
	res1, err := resolveLocalImage(root, "arm64", spec)
	if err != nil {
		t.Fatalf("resolveLocalImage externe : %v", err)
	}
	res2, err := resolveLocalImage(root, "arm64", spec)
	if err != nil {
		t.Fatal(err)
	}
	if res1.hash != res2.hash || res1.ref != res2.ref {
		t.Fatalf("empreinte non déterministe : %+v vs %+v", res1, res2)
	}
	hash, err := HashSourceFiles(root, res1.srcFiles)
	if err != nil || hash != res1.hash {
		t.Fatalf("sources externes ou embarquées non vérifiables : %v (empreinte %s, attente %s, erreur %v)", res1.srcFiles, hash, res1.hash, err)
	}

	buildDir := filepath.Join(root, ".local", "build")
	if err := prepareBuildContext(root, buildDir, "arm64", spec); err != nil {
		t.Fatalf("prepareBuildContext fallback : %v", err)
	}
	dfRaw, err := os.ReadFile(filepath.Join(buildDir, "controller", "Dockerfile"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(dfRaw), "ca-certificates wget") {
		t.Fatal("le Dockerfile du kit portable doit installer GNU wget pour conserver les refus HTTP")
	}
	if !strings.Contains(string(dfRaw), "COPY mca-sonar-gate /usr/local/bin/mca-sonar-gate") {
		t.Fatalf("Dockerfile de secours incomplet :\n%s", string(dfRaw))
	}
}
