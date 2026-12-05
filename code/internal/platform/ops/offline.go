package ops

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/platform/drivers"
	"github.com/brainztorm/mca/code/internal/platform/oci"
)

const (
	offlineArgoCDChartVersion     = "7.6.4"
	offlineWoodpeckerChartVersion = "3.7.1"
	offlineSonarQubeChartVersion  = "2025.1.0"
	offlineForgejoChartVersion    = "17.1.6"

	offlineOpenHandsSDKVer  = "1.53.0"
	offlinePlaywrightMCPVer = "0.0.83"
	offlinePlaywrightTestV  = "1.64.0"

	offlinePlaywrightImage = "mcr.microsoft.com/playwright:v1.64.0-noble"
)

var offlineBaseRemoteImages = []string{
	"docker.io/traefik:v3.7.6",
	"code.forgejo.org/forgejo/forgejo:16.0.2-rootless",
	"quay.io/argoproj/argocd:v2.12.3",
	"ghcr.io/dexidp/dex:v2.38.0",
	"public.ecr.aws/docker/library/redis:7.2.4-alpine",
	"docker.io/woodpeckerci/woodpecker-server:v3.17.0",
	"docker.io/woodpeckerci/woodpecker-agent:v3.17.0",
	"docker.io/woodpeckerci/plugin-git:2.7.0",
	"docker.io/sonarqube:25.1.0.102122-community",
	"docker.io/bitnamilegacy/postgresql:17.6.0-debian-12-r4",
	"ghcr.io/renovatebot/renovate:44.264.1",
	"ghcr.io/google/osv-scanner:v2.6.0",
	"ghcr.io/osscontainertools/kaniko:v1.28.5-debug",
	"docker.io/library/node:20.12.2-bookworm-slim",
	"docker.io/library/python:3.12-bookworm",
	"docker.io/library/alpine:3.19.1",
	"docker.io/library/debian:bookworm-slim",
}

var offlineSecretPatternRe = regexp.MustCompile(`BEGIN [A-Z ]*PRIVATE KEY|ChangeMe123|password:[[:space:]]*[^[:space:]]|token:[[:space:]]*[A-Za-z0-9]{20,}`)

type extraFilePair struct {
	srcRel string
	dstRel string
}

type localImageSpec struct {
	role           string
	imageName      string
	isGo           bool
	dockerfileRel  string
	binaries       []string
	extraFiles     []extraFilePair
	contextOnly    []extraFilePair
	extraBuildArgs []string
}

type resolvedLocal struct {
	spec     localImageSpec
	ref      string
	hash     string
	srcFiles []string
}

type containerImageListEntry struct {
	Reference     string `json:"reference"`
	Configuration struct {
		Name string `json:"name"`
	} `json:"configuration"`
	Labels   map[string]string `json:"labels"`
	Variants []struct {
		Config struct {
			Config struct {
				Labels map[string]string `json:"Labels"`
			} `json:"config"`
		} `json:"config"`
	} `json:"variants"`
}

var (
	offlineSonarScannerSpec = localImageSpec{
		role:          "sonar-scanner",
		imageName:     "sonar-scanner-cli",
		dockerfileRel: "code/images/Dockerfile.sonar-scanner",
	}
	offlineCIToolsSpec = localImageSpec{
		role:          "ci-tools",
		imageName:     "mca-ci-tools",
		isGo:          true,
		dockerfileRel: "code/cmd/mca-ci-step/Dockerfile",
		binaries:      []string{"mca-ci-step"},
	}
)

func offlineLocalSpecs(withUI bool) []localImageSpec {
	specs := []localImageSpec{
		offlineSonarScannerSpec,
		{
			role:          "controller",
			imageName:     "mca-controller",
			isGo:          true,
			dockerfileRel: "code/cmd/mca-controller/Dockerfile",
			binaries:      []string{"mca-controller", "mca-netpol-gate", "mca-sonar-gate"},
		},
		{
			role:          "restore",
			imageName:     "mca-restore",
			isGo:          true,
			dockerfileRel: "code/cmd/mca-restore/Dockerfile",
			binaries:      []string{"mca-restore"},
		},
		{
			role:          "renovate",
			imageName:     "mca-renovate",
			isGo:          true,
			dockerfileRel: "code/cmd/mca-osv-refresh/Dockerfile",
			binaries:      []string{"mca-osv-refresh"},
		},
		{
			role:          "sonar-gate",
			imageName:     "mca-sonar-gate",
			isGo:          true,
			dockerfileRel: "code/cmd/mca-sonar-gate/Dockerfile",
			binaries:      []string{"mca-sonar-gate"},
		},
		offlineCIToolsSpec,
		{
			role:          "repair-node",
			imageName:     "mca-worker-repair",
			isGo:          true,
			dockerfileRel: "code/cmd/mca-worker-repair/Dockerfile",
			binaries:      []string{"mca-worker-repair", "mca-llm-preflight", "mca-netpol-gate"},
			extraFiles: []extraFilePair{
				{srcRel: "code/images/locks/repair-node.pip.txt", dstRel: "repair-node.pip.txt"},
			},
			extraBuildArgs: []string{"--build-arg", "OPENHANDS_SDK_VER=" + offlineOpenHandsSDKVer},
		},
	}
	if withUI {
		specs = append(specs, localImageSpec{
			role:          "ui-runner",
			imageName:     "mca-worker-ui",
			isGo:          true,
			dockerfileRel: "code/cmd/mca-worker-ui/Dockerfile",
			binaries:      []string{"mca-worker-ui", "mca-worker-repair", "mca-ui-test", "mca-llm-preflight", "mca-netpol-gate"},
			extraFiles: []extraFilePair{
				{srcRel: "code/images/locks/ui-runner.pip.txt", dstRel: "ui-runner.pip.txt"},
				{srcRel: "code/images/mcp/package.json", dstRel: "mcp/package.json"},
				{srcRel: "code/images/mcp/package-lock.json", dstRel: "mcp/package-lock.json"},
				{srcRel: "code/images/playwright-test/package.json", dstRel: "playwright-test/package.json"},
				{srcRel: "code/images/playwright-test/package-lock.json", dstRel: "playwright-test/package-lock.json"},
				{srcRel: "code/images/mca-browser-check.js", dstRel: "mca-browser-check.js"},
			},
			extraBuildArgs: []string{"--build-arg", "OPENHANDS_SDK_VER=" + offlineOpenHandsSDKVer},
		})
	}
	return specs
}

func findLocalImageSpec(specs []localImageSpec, role string) (localImageSpec, bool) {
	for _, s := range specs {
		if s.role == role {
			return s, true
		}
	}
	return localImageSpec{}, false
}

func offlineImagesUsage() string {
	return `Options :
  (aucune)          prépare/complète le cache hors ligne ; arrête le builder à la fin
  --check           vérifie le cache existant (OCI, SRC/SRCFILE, SHA256SUMS) sans rien modifier
  --controller-only ne reconstruit que l'image du contrôleur (reprend les autres lignes du cache)
  --only controller alias compatible de --controller-only
  --delete-builder  supprime en plus le builder et son cache disque
  --platform P      plateforme cible (mac-kiac ou linux-k3s)
  -h, --help        affiche cette aide
`
}

func slugImage(ref string) string {
	r := strings.NewReplacer("/", "_", ":", "_")
	return r.Replace(ref)
}

func (o operation) uiRunnerWanted(root string) bool {
	switch strings.TrimSpace(o.getenv("BUILD_UI_RUNNER")) {
	case "", "1":
		return true
	case "0":
		return false
	default:
		raw, err := os.ReadFile(filepath.Join(root, "config", "projects.yaml"))
		if err != nil {
			return false
		}
		for _, line := range strings.Split(string(raw), "\n") {
			if strings.HasPrefix(line, "    ui:") {
				return true
			}
		}
		return false
	}
}

func relPathUnderRoot(root, path string) string {
	absRoot, err1 := filepath.Abs(root)
	absPath, err2 := filepath.Abs(path)
	if err1 != nil || err2 != nil {
		return ""
	}
	if realRoot, err := filepath.EvalSymlinks(absRoot); err == nil {
		absRoot = realRoot
	}
	if realPath, err := filepath.EvalSymlinks(absPath); err == nil {
		absPath = realPath
	}
	rel, err := filepath.Rel(absRoot, absPath)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return ""
	}
	return filepath.ToSlash(rel)
}

// ensureGoBinary localise un binaire Linux du kit ou le compile hors ligne.
func ensureGoBinary(root, targetArch, binName string) (string, error) {
	if targetArch == "" {
		targetArch = "arm64"
	}
	if path := oci.FindImageBinary(root, targetArch, binName); path != "" {
		return path, nil
	}

	archDir := "linux-" + targetArch
	localCand := filepath.Join(root, ".local", "bin", "mca-go", archDir, binName)
	if fileNonEmpty(filepath.Join(root, "code", "go.mod")) {
		if err := os.MkdirAll(filepath.Dir(localCand), 0o755); err != nil {
			return "", fmt.Errorf("création dossier binaires Go : %w", err)
		}
		cmd := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w", "-o", localCand, "./cmd/"+binName)
		cmd.Dir = filepath.Join(root, "code")
		cmd.Env = append(os.Environ(),
			"CGO_ENABLED=0",
			"GOTOOLCHAIN=local",
			"GOPROXY=off",
			"GOFLAGS=-mod=readonly",
			"GOOS=linux",
			"GOARCH="+targetArch,
			"GOMODCACHE="+filepath.Join(root, ".local", "go-cache"),
			"GOPATH="+filepath.Join(root, ".local", "go-path"),
		)
		if out, buildErr := cmd.CombinedOutput(); buildErr != nil {
			return "", fmt.Errorf("compilation hors ligne %s (%s) : %w\n%s", binName, archDir, buildErr, strings.TrimSpace(string(out)))
		}
		return localCand, nil
	}
	return "", fmt.Errorf("binaire Go %s/%s introuvable (ni dans .local/bin/mca, ni MCA_GO_DIR, ni code/go.mod)", archDir, binName)
}

// resolveLocalImage utilise les mêmes sources et le même calcul que les lecteurs du cache.
func resolveLocalImage(root, targetArch string, spec localImageSpec) (*resolvedLocal, error) {
	_, dockerfileSource, err := oci.ReadImageDockerfile(root, spec.dockerfileRel)
	if err != nil {
		return nil, fmt.Errorf("fichier Dockerfile manquant pour le rôle %s : %w", spec.role, err)
	}
	srcFiles := []string{dockerfileSource}
	for _, ef := range spec.extraFiles {
		srcFiles = append(srcFiles, ef.srcRel)
	}
	for _, b := range spec.binaries {
		binPath, err := ensureGoBinary(root, targetArch, b)
		if err != nil {
			return nil, fmt.Errorf("image %s : %w", spec.role, err)
		}
		rel := relPathUnderRoot(root, binPath)
		if rel == "" {
			rel = oci.ImageBinarySource(targetArch, b)
		}
		srcFiles = append(srcFiles, rel)
	}
	hash, err := HashSourceFiles(root, srcFiles)
	if err != nil {
		return nil, fmt.Errorf("image %s : %w", spec.role, err)
	}
	return &resolvedLocal{
		spec:     spec,
		ref:      fmt.Sprintf("docker.io/local/%s:src-%s", spec.imageName, hash),
		hash:     hash,
		srcFiles: srcFiles,
	}, nil
}

func appendLocalImageLockLines(lockLines []string, locals []resolvedLocal, labelFn func(ref, fallback string) string) []string {
	for _, l := range locals {
		lbl := l.hash
		if labelFn != nil {
			lbl = labelFn(l.ref, l.hash)
		}
		lockLines = append(lockLines, fmt.Sprintf("SRC\t%s\t%s", l.ref, lbl))
	}
	for _, l := range locals {
		lockLines = append(lockLines, fmt.Sprintf("LOCALIMAGE\t%s\t%s", l.spec.role, l.ref))
		if l.spec.isGo {
			lockLines = append(lockLines, fmt.Sprintf("LOCALIMAGE\t%s-go\t%s", l.spec.role, l.ref))
		}
	}
	for _, l := range locals {
		for _, sf := range l.srcFiles {
			lockLines = append(lockLines, fmt.Sprintf("SRCFILE\t%s\t%s", l.ref, sf))
		}
	}
	return lockLines
}

func (c commands) haveContainerImage(ref string) bool {
	res := c.capture(context.Background(), 30*time.Second, nil, nil, "container", "image", "inspect", ref)
	return res.Err == nil
}

func (o operation) containerImageSrcLabel(ref string) string {
	res := o.captureCommand(30*time.Second, nil, nil, "container", "image", "list", "--format", "json")
	if res.Err != nil || strings.TrimSpace(res.Stdout) == "" {
		return ""
	}
	var entries []containerImageListEntry
	if err := json.Unmarshal([]byte(res.Stdout), &entries); err != nil {
		return ""
	}
	for _, e := range entries {
		name := e.Configuration.Name
		if name == "" {
			name = e.Reference
		}
		if name != ref {
			continue
		}
		for _, v := range e.Variants {
			if val := v.Config.Config.Labels["org.mca.src-hash"]; val != "" {
				return val
			}
			if val := v.Config.Config.Labels["org.mca.sources"]; val != "" {
				return val
			}
		}
		if val := e.Labels["org.mca.src-hash"]; val != "" {
			return val
		}
		if val := e.Labels["org.mca.sources"]; val != "" {
			return val
		}
	}
	return ""
}

func copySingleFileMode(src, dst string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func prepareBuildContext(root, buildDir, targetArch string, spec localImageSpec) error {
	ctxDir := filepath.Join(buildDir, spec.role)
	if err := os.RemoveAll(ctxDir); err != nil {
		return err
	}
	if err := os.MkdirAll(ctxDir, 0o755); err != nil {
		return err
	}

	df, _, err := oci.ReadImageDockerfile(root, spec.dockerfileRel)
	if err != nil {
		return fmt.Errorf("rôle %s : %w", spec.role, err)
	}
	if err := os.WriteFile(filepath.Join(ctxDir, "Dockerfile"), df, 0o644); err != nil {
		return err
	}

	for _, ef := range slices.Concat(spec.extraFiles, spec.contextOnly) {
		src := filepath.Join(root, filepath.FromSlash(ef.srcRel))
		if err := copySingleFileMode(src, filepath.Join(ctxDir, filepath.FromSlash(ef.dstRel)), 0o644); err != nil {
			return fmt.Errorf("copie %s pour %s : %w", ef.srcRel, spec.role, err)
		}
	}

	for _, b := range spec.binaries {
		absPath, err := ensureGoBinary(root, targetArch, b)
		if err != nil {
			return fmt.Errorf("binaire %s pour %s : %w", b, spec.role, err)
		}
		if err := copySingleFileMode(absPath, filepath.Join(ctxDir, b), 0o755); err != nil {
			return fmt.Errorf("copie binaire %s pour %s : %w", b, spec.role, err)
		}
	}
	return nil
}

func offlinePullTimeout(value string) time.Duration {
	if raw := strings.TrimSpace(value); raw != "" {
		if secs, err := strconv.Atoi(raw); err == nil && secs > 0 {
			return time.Duration(secs) * time.Second
		}
	}
	return 240 * time.Second
}

func prepareOfflineIsolatedEnv() ([]string, func(), error) {
	tmpRoot, err := os.MkdirTemp("", "mca-offline-env-*")
	if err != nil {
		return nil, func() {}, err
	}
	cleanup := func() { _ = os.RemoveAll(tmpRoot) }
	regDir := filepath.Join(tmpRoot, "registry")
	helmDir := filepath.Join(tmpRoot, "helm")
	helmRepoCache := filepath.Join(helmDir, "repository")
	if err := os.MkdirAll(regDir, 0o700); err != nil {
		cleanup()
		return nil, func() {}, err
	}
	if err := os.MkdirAll(helmRepoCache, 0o700); err != nil {
		cleanup()
		return nil, func() {}, err
	}
	regCfg := filepath.Join(regDir, "config.json")
	if err := os.WriteFile(regCfg, []byte(`{"auths":{}}`), 0o600); err != nil {
		cleanup()
		return nil, func() {}, err
	}
	env := []string{
		"DOCKER_CONFIG=" + regDir,
		"HELM_REGISTRY_CONFIG=" + regCfg,
		"HELM_CONFIG_HOME=" + helmDir,
		"HELM_REPOSITORY_CACHE=" + helmRepoCache,
		"HELM_REPOSITORY_CONFIG=" + filepath.Join(helmDir, "repositories.yaml"),
	}
	return env, cleanup, nil
}

func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	tmp := path + ".tmp"
	_ = os.Remove(tmp)
	if err := os.WriteFile(tmp, data, perm); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func ociTarHasSrcHash(tarPath, targetArch, want string) bool {
	dig, err := ReadOCIDigests(tarPath, targetArch)
	return err == nil && dig.SrcHashLabel == want
}

func isOfflineTextData(data []byte) bool {
	sample := data
	if len(sample) > 8192 {
		sample = sample[:8192]
	}
	return bytes.IndexByte(sample, 0) < 0
}

func (o operation) pullRemoteImage(ref, targetPlat string, stdout, stderr io.Writer) error {
	return o.pullImage(offlinePullTimeout(o.getenv("PULL_TIMEOUT")), ref, targetPlat, stdout, stderr)
}

func (c commands) pullNativeImage(timeout time.Duration, env []string, ref string) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return c.execute(ctx, Command{
		Name: "container", Args: []string{"image", "pull", "--progress", "plain", ref},
		ExtraEnv: env, Stdout: io.Discard, Stderr: io.Discard, KillGroup: true,
	})
}

func (c commands) pullImage(timeout time.Duration, ref, targetPlat string, stdout, stderr io.Writer) error {
	isoEnv, cleanupEnv, err := prepareOfflineIsolatedEnv()
	if err != nil {
		return err
	}
	defer cleanupEnv()
	if err := c.pullNativeImage(timeout, isoEnv, ref); err == nil {
		return nil
	}
	_, _ = fmt.Fprintln(stdout, "  ! pull natif en échec ou figé, repli sur crane")
	tmpDir, err := os.MkdirTemp("", "mca-crane-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()
	ociDir := filepath.Join(tmpDir, "oci")
	if res := c.capture(context.Background(), 5*time.Minute, isoEnv, nil, "crane", "pull", "--format", "oci", "--platform", targetPlat, ref, ociDir); res.Err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : crane n'a pas pu récupérer %s.\n", ref)
		return res.Err
	}
	idxPath := filepath.Join(ociDir, "index.json")
	idxRaw, err := os.ReadFile(idxPath)
	if err != nil {
		return err
	}
	var idx struct {
		SchemaVersion int    `json:"schemaVersion,omitempty"`
		MediaType     string `json:"mediaType,omitempty"`
		Manifests     []struct {
			MediaType   string            `json:"mediaType,omitempty"`
			Digest      string            `json:"digest,omitempty"`
			Size        int64             `json:"size,omitempty"`
			Platform    *ociPlatform      `json:"platform,omitempty"`
			Annotations map[string]string `json:"annotations,omitempty"`
		} `json:"manifests"`
	}
	if err := json.Unmarshal(idxRaw, &idx); err != nil {
		return err
	}
	if len(idx.Manifests) > 0 {
		if idx.Manifests[0].Annotations == nil {
			idx.Manifests[0].Annotations = map[string]string{}
		}
		idx.Manifests[0].Annotations["org.opencontainers.image.ref.name"] = ref
	}
	updated, err := json.Marshal(&idx)
	if err != nil {
		return err
	}
	if err := os.WriteFile(idxPath, updated, 0o644); err != nil {
		return err
	}
	tarPath := filepath.Join(tmpDir, "image.tar")
	if err := writeTarFromDir(ociDir, tarPath); err != nil {
		return err
	}
	if res := c.capture(context.Background(), 2*time.Minute, isoEnv, nil, "container", "image", "load", "--input", tarPath); res.Err != nil {
		return res.Err
	}
	if !c.haveContainerImage(ref) {
		return fmt.Errorf("%s absente du magasin après import crane", ref)
	}
	return nil
}

func writeTarFromDir(srcDir, tarPath string) error {
	f, err := os.Create(tarPath)
	if err != nil {
		return err
	}
	tw := tar.NewWriter(f)
	walkErr := filepath.WalkDir(srcDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil || rel == "." {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		hdr, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		hdr.Name = filepath.ToSlash(rel)
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if info.Mode().IsRegular() {
			in, err := os.Open(path)
			if err != nil {
				return err
			}
			_, copyErr := io.Copy(tw, in)
			closeErr := in.Close()
			if copyErr != nil {
				return copyErr
			}
			if closeErr != nil {
				return closeErr
			}
		}
		return nil
	})
	closeTw := tw.Close()
	closeF := f.Close()
	if walkErr != nil {
		return walkErr
	}
	if closeTw != nil {
		return closeTw
	}
	return closeF
}

func buildResourcesArchive(root, lockPath, outArchive string, stdout, stderr io.Writer) error {
	return (commands{}).buildResourcesArchive(root, lockPath, outArchive, stdout, stderr)
}

func (c commands) buildResourcesArchive(root, lockPath, outArchive string, stdout, stderr io.Writer) error {
	// Vérifier que demo-app/package-lock.json existe et est valide.
	pkgLock := filepath.Join(root, "code", "demo-app", "package-lock.json")
	info, err := os.Stat(pkgLock)
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("package-lock.json de demo-app absent : %s", pkgLock)
	}
	if info.Size() == 0 {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
		defer cancel()
		if err := c.execute(ctx, Command{
			Name: "npm", Args: []string{"install", "--package-lock-only", "--ignore-scripts", "--no-audit", "--no-fund"},
			Dir: filepath.Dir(pkgLock), Stdout: stdout, Stderr: stderr,
		}); err != nil {
			return fmt.Errorf("régénération du package-lock.json de demo-app : %w", err)
		}
	}
	rawLock, err := os.ReadFile(pkgLock)
	if err != nil {
		return fmt.Errorf("lecture package-lock.json : %w", err)
	}
	var lockJSON struct {
		LockfileVersion int `json:"lockfileVersion"`
		Packages        map[string]struct {
			Version string `json:"version"`
		} `json:"packages"`
	}
	if err := json.Unmarshal(rawLock, &lockJSON); err != nil ||
		lockJSON.LockfileVersion < 2 || len(lockJSON.Packages) <= 10 ||
		lockJSON.Packages["node_modules/express"].Version == "" ||
		lockJSON.Packages["node_modules/lodash"].Version == "" {
		return fmt.Errorf("package-lock.json de demo-app invalide ou incomplet")
	}

	tmpPath := outArchive + ".tmp"
	_ = os.Remove(tmpPath)
	f, err := os.Create(tmpPath)
	if err != nil {
		return err
	}
	gw := gzip.NewWriter(f)
	tw := tar.NewWriter(gw)
	entryCount := 0

	var secretHits []string
	addEntry := func(srcPath, arcName string) error {
		linfo, err := os.Lstat(srcPath)
		if err != nil {
			return err
		}
		if linfo.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(srcPath)
			if err != nil {
				return err
			}
			hdr, err := tar.FileInfoHeader(linfo, target)
			if err != nil {
				return err
			}
			hdr.Name = filepath.ToSlash(arcName)
			if err := tw.WriteHeader(hdr); err != nil {
				return err
			}
			entryCount++
			return nil
		}
		if linfo.IsDir() {
			hdr, err := tar.FileInfoHeader(linfo, "")
			if err != nil {
				return err
			}
			hdr.Name = strings.TrimSuffix(filepath.ToSlash(arcName), "/") + "/"
			if err := tw.WriteHeader(hdr); err != nil {
				return err
			}
			entryCount++
			return nil
		}
		data, err := os.ReadFile(srcPath)
		if err != nil {
			return err
		}
		if isOfflineTextData(data) && offlineSecretPatternRe.Match(data) {
			secretHits = append(secretHits, filepath.ToSlash(arcName))
		}
		hdr, err := tar.FileInfoHeader(linfo, "")
		if err != nil {
			return err
		}
		hdr.Name = filepath.ToSlash(arcName)
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if _, err := tw.Write(data); err != nil {
			return err
		}
		entryCount++
		return nil
	}

	addTree := func(srcDir, arcPrefix string, excludeDirs map[string]bool) error {
		st, err := os.Stat(srcDir)
		if err != nil || !st.IsDir() {
			return fmt.Errorf("répertoire source absent : %s", srcDir)
		}
		return filepath.WalkDir(srcDir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if path == srcDir {
				return addEntry(path, arcPrefix)
			}
			if d.IsDir() {
				if excludeDirs[d.Name()] {
					return filepath.SkipDir
				}
				rel, err := filepath.Rel(srcDir, path)
				if err != nil {
					return err
				}
				return addEntry(path, filepath.ToSlash(filepath.Join(arcPrefix, rel)))
			}
			rel, err := filepath.Rel(srcDir, path)
			if err != nil {
				return err
			}
			return addEntry(path, filepath.ToSlash(filepath.Join(arcPrefix, rel)))
		})
	}

	var buildErr error
	if buildErr = addTree(filepath.Join(root, "code", "demo-app"), "demo-app", map[string]bool{"node_modules": true, ".mca": true}); buildErr == nil {
		buildErr = addTree(filepath.Join(root, "code", "gitops", "apps-gitops"), "apps-gitops", nil)
	}
	if buildErr == nil {
		buildErr = addTree(filepath.Join(root, "code", "gitops", "infra-gitops"), "infra-gitops", nil)
	}
	projectsYAML := filepath.Join(root, "config", "projects.yaml")
	if buildErr == nil {
		buildErr = addEntry(projectsYAML, "infra-gitops/mca/projects/projects.yaml")
	}
	if buildErr == nil {
		buildErr = addEntry(projectsYAML, "projects.yaml")
	}
	if buildErr == nil {
		buildErr = addEntry(lockPath, "versions.lock")
	}
	if buildErr == nil && len(secretHits) > 0 {
		_, _ = fmt.Fprintln(stderr, "Erreur : motif de secret détecté dans l'archive de ressources :")
		for _, hit := range secretHits {
			_, _ = fmt.Fprintln(stderr, hit)
		}
		buildErr = fmt.Errorf("motif de secret détecté dans %d fichier(s) (%s)", len(secretHits), strings.Join(secretHits, ", "))
	}

	closeTw := tw.Close()
	closeGw := gw.Close()
	closeF := f.Close()
	if buildErr != nil {
		_ = os.Remove(tmpPath)
		return buildErr
	}
	if closeTw != nil {
		_ = os.Remove(tmpPath)
		return closeTw
	}
	if closeGw != nil {
		_ = os.Remove(tmpPath)
		return closeGw
	}
	if closeF != nil {
		_ = os.Remove(tmpPath)
		return closeF
	}
	if err := os.Rename(tmpPath, outArchive); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(stdout, "  ✔ offline-resources.tar.gz (%d entrées)\n", entryCount)
	return nil
}

// RunOfflineImages porte `mca-platform offline-images` et `image_archive.sh` (C-111).
func RunOfflineImages(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return (operation{}).offlineImages(args, stdin, stdout, stderr)
}

func (o operation) offlineImages(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	platform, rest, err := parsePlatformFlag(args)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 2
	}
	var (
		checkOnly      bool
		controllerOnly bool
		deleteBuilder  bool
	)
	for i := 0; i < len(rest); i++ {
		switch rest[i] {
		case "-h", "--help":
			_, _ = fmt.Fprint(stdout, offlineImagesUsage())
			return 0
		case "--check":
			checkOnly = true
		case "--delete-builder":
			deleteBuilder = true
		case "--controller-only":
			controllerOnly = true
		case "--only":
			if i+1 >= len(rest) || rest[i+1] != "controller" {
				_, _ = fmt.Fprintln(stderr, "--only n'accepte que « controller »")
				return 2
			}
			controllerOnly = true
			i++
		default:
			_, _ = fmt.Fprintf(stderr, "Option inconnue : %s (voir --help)\n", rest[i])
			return 2
		}
	}

	if platform == "" {
		platform = drivers.DefaultPlatform()
	}
	targetArch := "arm64"
	if platform == drivers.PlatformLinuxK3s {
		targetArch = "amd64"
	}
	ociPlatform := "linux/" + targetArch

	root := o.projectRoot()
	outDir := filepath.Join(root, ".local", "offline-images")
	buildDir := filepath.Join(root, ".local", "build")
	manifestPath := filepath.Join(outDir, "images.txt")
	lockPath := filepath.Join(outDir, "versions.lock")
	sumsPath := filepath.Join(outDir, "SHA256SUMS")

	if checkOnly {
		rep := VerifyOfflineCache(root, targetArch)
		switch rep.State {
		case CacheValid:
			_, _ = fmt.Fprintf(stdout, "✔ Cache hors ligne valide (%s, architecture %s).\n", outDir, targetArch)
			return 0
		case CacheMissing:
			_, _ = fmt.Fprintf(stderr, "Erreur : cache absent (%s) : %s\n", rep.State, strings.Join(rep.Errors, " ; "))
			return 1
		case CacheStale:
			_, _ = fmt.Fprintf(stderr, "Erreur : cache périmé (%s) : %s\n", rep.State, strings.Join(rep.Errors, " ; "))
			return 1
		case CacheCorrupted:
			_, _ = fmt.Fprintf(stderr, "Erreur : cache corrompu (%s) : %s\n", rep.State, strings.Join(rep.Errors, " ; "))
			return 1
		}
		return 1
	}

	withUI := o.uiRunnerWanted(root)
	specs := offlineLocalSpecs
	localSpecs := specs(withUI)
	allLocalSpecs := specs(true)

	// Mode cycle court (--controller-only / --only controller) : exige un cache complet existant.
	if controllerOnly {
		if platform == drivers.PlatformMacKiac {
			if err := o.checkOfflineRequirements(root, targetArch, allLocalSpecs, true, stdout, stderr); err != nil {
				_, _ = fmt.Fprintln(stderr, err)
				return 1
			}
		}
		return o.runOfflineControllerOnly(root, buildDir, outDir, manifestPath, lockPath, sumsPath, targetArch, ociPlatform, platform, localSpecs, withUI, deleteBuilder, stdout, stderr)
	}

	// Mode complet : vérifie les prérequis moteur puis construit/complète/vérifie le cache.
	if platform == drivers.PlatformMacKiac {
		for _, bin := range []string{"container", "kiac", "helm", "crane"} {
			if _, err := o.lookPath(bin); err != nil {
				_, _ = fmt.Fprintf(stderr, "Erreur : '%s' n'est pas installé.\n", bin)
				return 1
			}
		}
		if res := o.captureCommand(30*time.Second, nil, nil, "container", "system", "status"); res.Err != nil {
			_, _ = fmt.Fprintln(stdout, "Services apple/container arrêtés, démarrage...")
			if sRes := o.captureCommand(2*time.Minute, nil, nil, "container", "system", "start"); sRes.Err != nil {
				_, _ = fmt.Fprintln(stderr, "Erreur : apple/container ne démarre pas.")
				return 1
			}
		}
	} else {
		if _, err := o.lookPath("k3s"); err != nil {
			if _, err2 := o.lookPath("crane"); err2 != nil {
				_, _ = fmt.Fprintln(stderr, "Erreur : k3s ou crane requis pour préparer le cache Linux.")
				return 1
			}
		}
	}

	// Hook de test explicite uniquement si défini dans l'environnement.
	if script := strings.TrimSpace(o.getenv("MCA_SCRIPT1_DELEGATE")); script != "" {
		var sArgs []string
		if deleteBuilder {
			sArgs = append(sArgs, "--delete-builder")
		}
		return o.stream(60*time.Minute, nil, stdin, stdout, stderr, script, sArgs...)
	}

	return o.runOfflineFullCache(root, buildDir, outDir, manifestPath, lockPath, sumsPath, targetArch, ociPlatform, platform, localSpecs, allLocalSpecs, withUI, deleteBuilder, stdout, stderr)
}

func (o operation) runOfflineFullCache(root, buildDir, outDir, manifestPath, lockPath, sumsPath, targetArch, ociPlatform, platform string, localSpecs, allLocalSpecs []localImageSpec, withUI, deleteBuilder bool, stdout, stderr io.Writer) int {
	_, _ = fmt.Fprintln(stdout, "=========================================================================")
	_, _ = fmt.Fprintln(stdout, " PREPARATION DU CACHE : KIAC + MCA (Agentic CI/CD)")
	_, _ = fmt.Fprintln(stdout, "=========================================================================")

	for _, req := range []string{
		filepath.Join(root, "config", "projects.yaml"),
		filepath.Join(root, "config", "forgejo-values.yaml"),
		filepath.Join(root, "code", "demo-app", "package-lock.json"),
		filepath.Join(root, "code", "gitops", "apps-gitops", "README.md"),
	} {
		if info, err := os.Stat(req); err != nil || !info.Mode().IsRegular() {
			_, _ = fmt.Fprintf(stderr, "Erreur : source indispensable manquante : %s\n", req)
			return 1
		}
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : création %s : %v\n", outDir, err)
		return 1
	}
	if err := os.MkdirAll(buildDir, 0o755); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : création %s : %v\n", buildDir, err)
		return 1
	}

	if platform == drivers.PlatformMacKiac {
		if err := o.checkOfflineRequirements(root, targetArch, allLocalSpecs, false, stdout, stderr); err != nil {
			_, _ = fmt.Fprintln(stderr, err)
			return 1
		}
	}
	remoteImages := append([]string(nil), offlineBaseRemoteImages...)
	if withUI {
		remoteImages = append(remoteImages, offlinePlaywrightImage)
	}

	locals := make([]resolvedLocal, 0, len(localSpecs))
	isLocalSet := make(map[string]bool, len(localSpecs))
	for _, spec := range localSpecs {
		res, err := resolveLocalImage(root, targetArch, spec)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
			return 1
		}
		locals = append(locals, *res)
		isLocalSet[res.ref] = true
	}

	allImages := make([]string, 0, len(remoteImages)+len(locals))
	allImages = append(allImages, remoteImages...)
	for _, l := range locals {
		allImages = append(allImages, l.ref)
	}

	// 1. Construction des images locales (Go autonomes + outils tiers sans script MCA)
	_, _ = fmt.Fprintln(stdout, "\n=== Construction des images locales ===")
	_ = o.captureCommand(60*time.Second, nil, nil, "container", "builder", "start")

	rebuilt := map[string]bool{}
	for _, l := range locals {
		if err := prepareBuildContext(root, buildDir, targetArch, l.spec); err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur : contexte de build %s : %v\n", l.spec.role, err)
			return 1
		}
		current := o.containerImageSrcLabel(l.ref)
		if o.haveContainerImage(l.ref) && current == l.hash {
			_, _ = fmt.Fprintf(stdout, "   [Skip] %s à jour (sources %s)\n", l.ref, l.hash)
			continue
		}
		tarPath := filepath.Join(outDir, slugImage(l.ref)+".tar")
		if fileNonEmpty(tarPath) {
			if dig, err := ReadOCIDigests(tarPath, targetArch); err == nil && dig.SrcHashLabel == l.hash {
				_, _ = fmt.Fprintf(stdout, "   [Import] archive existante %s -> magasin (sources %s)\n", filepath.Base(tarPath), l.hash)
				_ = o.captureCommand(30*time.Second, nil, nil, "container", "image", "delete", l.ref)
				if lRes := o.captureCommand(2*time.Minute, nil, nil, "container", "image", "load", "--input", tarPath); lRes.Err != nil {
					_, _ = fmt.Fprintf(stderr, "Erreur : import %s : %s\n", tarPath, lRes.Stderr)
					return 1
				}
				if !o.haveContainerImage(l.ref) {
					_, _ = fmt.Fprintf(stderr, "Erreur : %s absente après import.\n", l.ref)
					return 1
				}
				continue
			}
		}
		if current != "" {
			_, _ = fmt.Fprintf(stdout, "   [Build] %s (sources %s, précédent %s)\n", l.ref, l.hash, current)
		} else {
			_, _ = fmt.Fprintf(stdout, "   [Build] %s (sources %s)\n", l.ref, l.hash)
		}
		ctxDir := filepath.Join(buildDir, l.spec.role)
		bArgs := []string{
			"build", "--platform", ociPlatform,
			"--tag", l.ref,
			"--label", "org.mca.src-hash=" + l.hash,
		}
		bArgs = append(bArgs, l.spec.extraBuildArgs...)
		bArgs = append(bArgs, "--file", filepath.Join(ctxDir, "Dockerfile"), ctxDir)
		if bRes := o.captureCommand(30*time.Minute, nil, nil, "container", bArgs...); bRes.Err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur : build %s : %s\n", l.ref, bRes.Stderr)
			return 1
		}
		if !o.haveContainerImage(l.ref) {
			_, _ = fmt.Fprintf(stderr, "Erreur : %s absente après build.\n", l.ref)
			return 1
		}
		rebuilt[l.ref] = true
	}
	if !withUI {
		uiSpec, found := findLocalImageSpec(allLocalSpecs, "ui-runner")
		uiRef := "docker.io/local/" + uiSpec.imageName
		if found {
			if res, err := resolveLocalImage(root, targetArch, uiSpec); err == nil {
				uiRef = res.ref
			}
		}
		_, _ = fmt.Fprintf(stdout, "   [Ignorée] %s : préparation désactivée par BUILD_UI_RUNNER\n", uiRef)
	}

	// 2. Pull, export et normalisation du magasin
	_, _ = fmt.Fprintln(stdout, "\n=== Pull, export arm64 et normalisation du magasin ===")
	var manifestLines []string
	var imageLockLines []string
	keptLocalTars := map[string]bool{}

	for _, img := range allImages {
		tarName := slugImage(img) + ".tar"
		tarPath := filepath.Join(outDir, tarName)
		_, _ = fmt.Fprintf(stdout, ">>> %s\n", img)
		if isLocalSet[img] {
			keptLocalTars[tarName] = true
		}

		if !isLocalSet[img] && !o.haveContainerImage(img) && !fileNonEmpty(tarPath) {
			if err := o.pullRemoteImage(img, ociPlatform, stdout, stderr); err != nil {
				_, _ = fmt.Fprintf(stderr, "Erreur : %s introuvable après pull.\n", img)
				return 1
			}
		}

		stale := false
		if isLocalSet[img] && fileNonEmpty(tarPath) {
			storeLbl := o.containerImageSrcLabel(img)
			dig, err := ReadOCIDigests(tarPath, targetArch)
			tarLbl := ""
			if err == nil {
				tarLbl = dig.SrcHashLabel
			}
			if err != nil || storeLbl == "" || tarLbl != storeLbl {
				_, _ = fmt.Fprintf(stdout, "   [Périmée] archive %s (sources %q) ≠ magasin (%q) -> ré-export\n", tarName, tarLbl, storeLbl)
				stale = true
			}
		}

		if fileNonEmpty(tarPath) && !rebuilt[img] && !stale {
			if !o.haveContainerImage(img) {
				_, _ = fmt.Fprintf(stdout, "   [Import] archive existante %s -> magasin\n", tarName)
				if lRes := o.captureCommand(2*time.Minute, nil, nil, "container", "image", "load", "--input", tarPath); lRes.Err != nil {
					_, _ = fmt.Fprintf(stderr, "Erreur : import %s : %s\n", tarName, lRes.Stderr)
					return 1
				}
			} else if sRes := o.captureCommand(60*time.Second, nil, nil, "container", "image", "save", "--output", "/dev/null", img); sRes.Err == nil {
				_, _ = fmt.Fprintf(stdout, "   [Skip] archive %s déjà présente, magasin cohérent\n", tarName)
			} else {
				_, _ = fmt.Fprintf(stdout, "   [Normalise] magasin incohérent pour %s -> ré-import de %s\n", img, tarName)
				_ = o.captureCommand(30*time.Second, nil, nil, "container", "image", "delete", img)
				if lRes := o.captureCommand(2*time.Minute, nil, nil, "container", "image", "load", "--input", tarPath); lRes.Err != nil {
					_, _ = fmt.Fprintf(stderr, "Erreur : ré-import %s : %s\n", tarName, lRes.Stderr)
					return 1
				}
			}
		} else {
			if !o.haveContainerImage(img) {
				_, _ = fmt.Fprintf(stderr, "Erreur : %s absente du magasin.\n", img)
				return 1
			}
			tmpTar := tarPath + ".tmp"
			_ = os.Remove(tmpTar)
			if sRes := o.captureCommand(10*time.Minute, nil, nil, "container", "image", "save", "--platform", ociPlatform, "--output", tmpTar, img); sRes.Err != nil {
				_, _ = fmt.Fprintf(stderr, "Erreur : export %s : %s\n", img, sRes.Stderr)
				return 1
			}
			if !fileNonEmpty(tmpTar) {
				_, _ = fmt.Fprintf(stderr, "Erreur : archive vide pour %s.\n", img)
				return 1
			}
			if _, err := ReadOCIDigests(tmpTar, targetArch); err != nil {
				_, _ = fmt.Fprintf(stderr, "Erreur : %s : %v\n", img, err)
				return 1
			}
			if err := os.Rename(tmpTar, tarPath); err != nil {
				_, _ = fmt.Fprintf(stderr, "Erreur : renommage %s : %v\n", tarName, err)
				return 1
			}
			_ = o.captureCommand(30*time.Second, nil, nil, "container", "image", "delete", img)
			if lRes := o.captureCommand(2*time.Minute, nil, nil, "container", "image", "load", "--input", tarPath); lRes.Err != nil {
				_, _ = fmt.Fprintf(stderr, "Erreur : rétro-import %s : %s\n", tarName, lRes.Stderr)
				return 1
			}
		}

		if !o.haveContainerImage(img) {
			_, _ = fmt.Fprintf(stderr, "Erreur : %s absente du magasin après import.\n", img)
			return 1
		}
		digests, err := ReadOCIDigests(tarPath, targetArch)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur : archive %s invalide : %v\n", tarName, err)
			return 1
		}
		if sRes := o.captureCommand(60*time.Second, nil, nil, "container", "image", "save", "--output", "/dev/null", img); sRes.Err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur : %s incomplète, kiac load image échouerait.\n", img)
			return 1
		}

		manifestLines = append(manifestLines, fmt.Sprintf("%s\t%s\t%s", img, tarName, digests.ManifestDigest))
		imageLockLines = append(imageLockLines, fmt.Sprintf("IMAGE\t%s\t%s", img, digests.ManifestDigest))
		_, _ = fmt.Fprintf(stdout, "   ✔ %s  %s\n", tarName, digests.ManifestDigest)
	}

	if err := writeFileAtomic(manifestPath, []byte(strings.Join(manifestLines, "\n")+"\n"), 0o644); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : écriture %s : %v\n", manifestPath, err)
		return 1
	}

	// 3. Génération de versions.lock (avec alias LOCALIMAGE <role>-go pour les 6 rôles Go)
	var lockLines []string
	lockLines = append(lockLines,
		"CHART\targo-cd\t"+offlineArgoCDChartVersion,
		"CHART\twoodpecker\t"+offlineWoodpeckerChartVersion,
		"CHART\tsonarqube\t"+offlineSonarQubeChartVersion,
		"CHART\tforgejo\t"+offlineForgejoChartVersion,
		"PKG\topenhands-sdk\t"+offlineOpenHandsSDKVer,
		"PKG\topenhands-tools\t"+offlineOpenHandsSDKVer,
		"PKG\t@playwright/mcp\t"+offlinePlaywrightMCPVer,
		"PKG\t@playwright/test\t"+offlinePlaywrightTestV,
	)
	actualLabels := make(map[string]string, len(locals))
	lockLines = appendLocalImageLockLines(lockLines, locals, func(ref, _ string) string {
		lbl := o.containerImageSrcLabel(ref)
		actualLabels[ref] = lbl
		return lbl
	})
	lockLines = append(lockLines, imageLockLines...)
	if err := writeFileAtomic(lockPath, []byte(strings.Join(lockLines, "\n")+"\n"), 0o644); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : écriture %s : %v\n", lockPath, err)
		return 1
	}
	for _, l := range locals {
		if actualLabels[l.ref] == "" {
			_, _ = fmt.Fprintf(stdout, "  ⚠ étiquette de sources illisible pour %s (le Day-0 ne pourra pas vérifier la fraîcheur de l'image).\n", l.ref)
		}
	}

	// 4. Archive offline-resources.tar.gz
	_, _ = fmt.Fprintln(stdout, "\n=== Archive des ressources préparées ===")
	resArchive := filepath.Join(outDir, "offline-resources.tar.gz")
	if err := o.buildResourcesArchive(root, lockPath, resArchive, stdout, stderr); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}

	// 5. Nettoyage des anciennes archives locales non référencées dans images.txt
	if entries, err := os.ReadDir(outDir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			n := e.Name()
			if strings.HasPrefix(n, "docker.io_local_") && strings.HasSuffix(n, ".tar") && !keptLocalTars[n] {
				_ = os.Remove(filepath.Join(outDir, n))
				_, _ = fmt.Fprintf(stdout, "  - archive d'une ancienne version retirée : %s\n", n)
			}
		}
	}

	// 6. Sommes de contrôle SHA256SUMS + vérification immédiate
	_, _ = fmt.Fprintln(stdout, "\n=== Sommes de contrôle ===")
	if err := regenerateSHA256SUMS(outDir, sumsPath); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : SHA256SUMS : %v\n", err)
		return 1
	}
	if err := oci.VerifySHA256SUMSFile(outDir, sumsPath); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : vérification SHA256SUMS : %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "  ✔ %s généré et vérifié.\n", sumsPath)

	// 7. Libération du builder
	_, _ = fmt.Fprintln(stdout, "\n=== Libération du builder ===")
	o.releaseContainerBuilder(platform, deleteBuilder, stdout)

	return o.reportOfflineSummary(outDir, len(allImages), len(locals), stdout, stderr)
}

func (o operation) reportOfflineSummary(outDir string, images, local int, stdout, stderr io.Writer) int {
	_, _ = fmt.Fprintln(stdout, "\n=== CACHE PRÊT ===")
	if rc := o.stream(30*time.Second, nil, nil, stdout, stderr, "du", "-sh", outDir); rc != 0 {
		return rc
	}
	_, _ = fmt.Fprintf(stdout, "Images : %d (dont %d construites localement)\n", images, local)
	_, _ = fmt.Fprintln(stdout, "Ce cache couvre les images et les ressources. Renovate, OSV, npm et pip exigent encore un accès réseau à l’exécution.")
	_, _ = fmt.Fprintln(stdout, "Configuration du cluster, des modèles oMLX et du jeton : config/mca.env.")
	_, _ = fmt.Fprintln(stdout, "Vérifiez qu’oMLX est démarré et que sa clé API est prête (docs/manuals/administrator/installation.md), puis lancez le Day-0.")
	return 0
}

func (o operation) runOfflineControllerOnly(root, buildDir, outDir, manifestPath, lockPath, sumsPath, targetArch, ociPlatform, platform string, localSpecs []localImageSpec, withUI, deleteBuilder bool, stdout, stderr io.Writer) int {
	if !fileNonEmpty(manifestPath) || !fileNonEmpty(lockPath) {
		_, _ = fmt.Fprintf(stderr, "Erreur : --only exige un cache complet existant (%s, %s) : lancez d'abord le script sans option.\n", manifestPath, lockPath)
		return 1
	}

	manifestRaw, err := os.ReadFile(manifestPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : lecture %s : %v\n", manifestPath, err)
		return 1
	}
	lockRaw, err := os.ReadFile(lockPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : lecture %s : %v\n", lockPath, err)
		return 1
	}

	// Indexer le manifeste et le verrou existants pour carry_over_rows (H224).
	manifestByImg := map[string]string{}
	for _, line := range strings.Split(string(manifestRaw), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) == 3 {
			manifestByImg[cols[0]] = line
		}
	}

	oldCtrlRefs := map[string]bool{}
	lockImageByImg := map[string]string{}
	localImgByRole := map[string]string{}
	var lockLines []string
	for _, line := range strings.Split(string(lockRaw), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		lockLines = append(lockLines, line)
		cols := strings.Split(line, "\t")
		if len(cols) == 3 {
			switch cols[0] {
			case "LOCALIMAGE":
				localImgByRole[cols[1]] = cols[2]
				if cols[1] == "controller" || cols[1] == "controller-go" {
					oldCtrlRefs[cols[2]] = true
				}
			case "IMAGE":
				lockImageByImg[cols[1]] = line
			}
		}
	}

	remoteImages := append([]string(nil), offlineBaseRemoteImages...)
	if withUI {
		remoteImages = append(remoteImages, offlinePlaywrightImage)
	}

	ctrlSpec, ok := findLocalImageSpec(localSpecs, "controller")
	if !ok {
		_, _ = fmt.Fprintln(stderr, "Erreur : spécification du rôle controller introuvable.")
		return 1
	}
	resolved, err := resolveLocalImage(root, targetArch, ctrlSpec)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : calcul empreinte contrôleur : %v\n", err)
		return 1
	}
	newCtrlRef := resolved.ref
	newHash := resolved.hash
	ctrlSrcFiles := resolved.srcFiles
	tarName := slugImage(newCtrlRef) + ".tar"
	tarPath := filepath.Join(outDir, tarName)

	// Liste complète des images attendues dans le cache (toutes les autres doivent exister dans images.txt ET versions.lock).
	expectedImages := make([]string, 0, len(remoteImages)+len(localSpecs))
	expectedImages = append(expectedImages, remoteImages...)
	for _, spec := range localSpecs {
		if spec.role == "controller" {
			expectedImages = append(expectedImages, newCtrlRef)
			continue
		}
		if res, rErr := resolveLocalImage(root, targetArch, spec); rErr == nil {
			expectedImages = append(expectedImages, res.ref)
		} else if ref := localImgByRole[spec.role]; ref != "" {
			expectedImages = append(expectedImages, ref)
		} else {
			_, _ = fmt.Fprintf(stderr, "Erreur : %s absente du manifeste ou du verrou existants : lancez d'abord le script sans option.\n", spec.role)
			return 1
		}
	}

	// 1. Construction / réutilisation du contrôleur (H223).
	if err := prepareBuildContext(root, buildDir, targetArch, ctrlSpec); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : contexte de build controller : %v\n", err)
		return 1
	}
	_ = o.captureCommand(60*time.Second, nil, nil, "container", "builder", "start")
	ctxDir := filepath.Join(buildDir, "controller")

	rebuilt := false
	current := o.containerImageSrcLabel(newCtrlRef)
	switch {
	case o.haveContainerImage(newCtrlRef) && current == newHash:
		_, _ = fmt.Fprintf(stdout, "   [Skip] %s à jour (sources %s)\n", newCtrlRef, newHash)
	case fileNonEmpty(tarPath) && ociTarHasSrcHash(tarPath, targetArch, newHash):
		_, _ = fmt.Fprintf(stdout, "   [Import] archive existante %s -> magasin (sources %s)\n", filepath.Base(tarPath), newHash)
		_ = o.captureCommand(30*time.Second, nil, nil, "container", "image", "delete", newCtrlRef)
		if lRes := o.captureCommand(2*time.Minute, nil, nil, "container", "image", "load", "--input", tarPath); lRes.Err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur : import %s : %s\n", tarPath, lRes.Stderr)
			return 1
		}
		if !o.haveContainerImage(newCtrlRef) {
			_, _ = fmt.Fprintf(stderr, "Erreur : %s absente après import.\n", newCtrlRef)
			return 1
		}
	default:
		if current != "" {
			_, _ = fmt.Fprintf(stdout, "   [Build] %s (sources %s, précédent %s)\n", newCtrlRef, newHash, current)
		} else {
			_, _ = fmt.Fprintf(stdout, "   [Build] %s (sources %s)\n", newCtrlRef, newHash)
		}
		if bRes := o.captureCommand(30*time.Minute, nil, nil, "container", "build",
			"--platform", ociPlatform,
			"--tag", newCtrlRef,
			"--label", "org.mca.src-hash="+newHash,
			"--file", filepath.Join(ctxDir, "Dockerfile"),
			ctxDir); bRes.Err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur : build contrôleur : %s\n", bRes.Stderr)
			return 1
		}
		if !o.haveContainerImage(newCtrlRef) {
			_, _ = fmt.Fprintf(stderr, "Erreur : %s absente après build.\n", newCtrlRef)
			return 1
		}
		rebuilt = true
	}
	_, _ = fmt.Fprintln(stdout, "   [Inchangées] autres images locales (--only controller)")

	// 2. Export / normalisation du contrôleur + contrôle de reprise des autres images (H223, H224).
	var newManifest []string
	var carriedImageLock []string
	var ctrlDigests *OCIDigests
	for _, img := range expectedImages {
		if img != newCtrlRef {
			mRow := manifestByImg[img]
			lRow := lockImageByImg[img]
			if mRow == "" || lRow == "" {
				_, _ = fmt.Fprintf(stderr, "Erreur : %s absente du manifeste ou du verrou existants : lancez d'abord le script sans option.\n", img)
				return 1
			}
			newManifest = append(newManifest, mRow)
			carriedImageLock = append(carriedImageLock, lRow)
			continue
		}

		stale := false
		if fileNonEmpty(tarPath) {
			storeLbl := o.containerImageSrcLabel(newCtrlRef)
			dig, dErr := ReadOCIDigests(tarPath, targetArch)
			tarLbl := ""
			if dErr == nil {
				tarLbl = dig.SrcHashLabel
			}
			if dErr != nil || storeLbl == "" || tarLbl != storeLbl {
				_, _ = fmt.Fprintf(stdout, "   [Périmée] archive %s (sources %q) ≠ magasin (%q) -> ré-export\n", tarName, tarLbl, storeLbl)
				stale = true
			}
		}

		if fileNonEmpty(tarPath) && !rebuilt && !stale {
			if !o.haveContainerImage(newCtrlRef) {
				_, _ = fmt.Fprintf(stdout, "   [Import] archive existante %s -> magasin\n", tarName)
				if lRes := o.captureCommand(2*time.Minute, nil, nil, "container", "image", "load", "--input", tarPath); lRes.Err != nil {
					_, _ = fmt.Fprintf(stderr, "Erreur : import %s : %s\n", tarName, lRes.Stderr)
					return 1
				}
			} else if sRes := o.captureCommand(60*time.Second, nil, nil, "container", "image", "save", "--output", "/dev/null", newCtrlRef); sRes.Err == nil {
				_, _ = fmt.Fprintf(stdout, "   [Skip] archive %s déjà présente, magasin cohérent\n", tarName)
			} else {
				_, _ = fmt.Fprintf(stdout, "   [Normalise] magasin incohérent pour %s -> ré-import de %s\n", newCtrlRef, tarName)
				_ = o.captureCommand(30*time.Second, nil, nil, "container", "image", "delete", newCtrlRef)
				if lRes := o.captureCommand(2*time.Minute, nil, nil, "container", "image", "load", "--input", tarPath); lRes.Err != nil {
					_, _ = fmt.Fprintf(stderr, "Erreur : ré-import %s : %s\n", tarName, lRes.Stderr)
					return 1
				}
			}
		} else {
			if !o.haveContainerImage(newCtrlRef) {
				_, _ = fmt.Fprintf(stderr, "Erreur : %s absente du magasin.\n", newCtrlRef)
				return 1
			}
			tmpTar := tarPath + ".tmp"
			_ = os.Remove(tmpTar)
			if sRes := o.captureCommand(10*time.Minute, nil, nil, "container", "image", "save",
				"--platform", ociPlatform, "--output", tmpTar, newCtrlRef); sRes.Err != nil {
				_, _ = fmt.Fprintf(stderr, "Erreur : export contrôleur : %s\n", sRes.Stderr)
				return 1
			}
			if !fileNonEmpty(tmpTar) {
				_, _ = fmt.Fprintf(stderr, "Erreur : archive vide pour %s.\n", newCtrlRef)
				return 1
			}
			if _, err := ReadOCIDigests(tmpTar, targetArch); err != nil {
				_, _ = fmt.Fprintf(stderr, "Erreur : archive contrôleur invalide : %v\n", err)
				return 1
			}
			if err := os.Rename(tmpTar, tarPath); err != nil {
				_, _ = fmt.Fprintf(stderr, "Erreur : renommage archive contrôleur : %v\n", err)
				return 1
			}
			_ = o.captureCommand(30*time.Second, nil, nil, "container", "image", "delete", newCtrlRef)
			if lRes := o.captureCommand(2*time.Minute, nil, nil, "container", "image", "load", "--input", tarPath); lRes.Err != nil {
				_, _ = fmt.Fprintf(stderr, "Erreur : rétro-import contrôleur : %s\n", lRes.Stderr)
				return 1
			}
		}

		if !o.haveContainerImage(newCtrlRef) {
			_, _ = fmt.Fprintf(stderr, "Erreur : %s absente du magasin après import.\n", newCtrlRef)
			return 1
		}
		dig, err := ReadOCIDigests(tarPath, targetArch)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur : archive contrôleur invalide : %v\n", err)
			return 1
		}
		if sRes := o.captureCommand(60*time.Second, nil, nil, "container", "image", "save", "--output", "/dev/null", newCtrlRef); sRes.Err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur : %s incomplète, kiac load image échouerait.\n", newCtrlRef)
			return 1
		}
		ctrlDigests = dig
		newManifest = append(newManifest, fmt.Sprintf("%s\t%s\t%s", newCtrlRef, tarName, dig.ManifestDigest))
		carriedImageLock = append(carriedImageLock, fmt.Sprintf("IMAGE\t%s\t%s", newCtrlRef, dig.ManifestDigest))
		_, _ = fmt.Fprintf(stdout, "   ✔ %s  %s\n", tarName, dig.ManifestDigest)
	}
	if ctrlDigests == nil {
		_, _ = fmt.Fprintln(stderr, "Erreur : contrôleur non traité.")
		return 1
	}

	if err := writeFileAtomic(manifestPath, []byte(strings.Join(newManifest, "\n")+"\n"), 0o644); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : écriture %s : %v\n", manifestPath, err)
		return 1
	}

	// Reconstruire versions.lock : en-tête existant (hors lignes IMAGE et lignes contrôleur remplacées) + IMAGE vérifiées.
	ctrlActualLbl := o.containerImageSrcLabel(newCtrlRef)
	var newLock []string
	wroteCtrlLocal := false
	wroteCtrlGoLocal := false
	wroteSrc := false
	wroteSrcFiles := false
	for _, line := range lockLines {
		cols := strings.Split(line, "\t")
		if len(cols) == 3 {
			switch {
			case cols[0] == "IMAGE":
				continue
			case cols[0] == "LOCALIMAGE" && cols[1] == "controller":
				if !wroteCtrlLocal {
					newLock = append(newLock, fmt.Sprintf("LOCALIMAGE\tcontroller\t%s", newCtrlRef))
					wroteCtrlLocal = true
				}
				continue
			case cols[0] == "LOCALIMAGE" && cols[1] == "controller-go":
				if ctrlSpec.isGo && !wroteCtrlGoLocal {
					newLock = append(newLock, fmt.Sprintf("LOCALIMAGE\tcontroller-go\t%s", newCtrlRef))
					wroteCtrlGoLocal = true
				}
				continue
			case cols[0] == "SRC" && (oldCtrlRefs[cols[1]] || cols[1] == newCtrlRef):
				if !wroteSrc {
					newLock = append(newLock, fmt.Sprintf("SRC\t%s\t%s", newCtrlRef, ctrlActualLbl))
					wroteSrc = true
				}
				continue
			case cols[0] == "SRCFILE" && (oldCtrlRefs[cols[1]] || cols[1] == newCtrlRef):
				if !wroteSrcFiles {
					for _, sf := range ctrlSrcFiles {
						newLock = append(newLock, fmt.Sprintf("SRCFILE\t%s\t%s", newCtrlRef, sf))
					}
					wroteSrcFiles = true
				}
				continue
			}
		}
		newLock = append(newLock, line)
	}
	if !wroteCtrlLocal {
		newLock = append(newLock, fmt.Sprintf("LOCALIMAGE\tcontroller\t%s", newCtrlRef))
	}
	if ctrlSpec.isGo && !wroteCtrlGoLocal {
		newLock = append(newLock, fmt.Sprintf("LOCALIMAGE\tcontroller-go\t%s", newCtrlRef))
	}
	if !wroteSrc {
		newLock = append(newLock, fmt.Sprintf("SRC\t%s\t%s", newCtrlRef, ctrlActualLbl))
	}
	if !wroteSrcFiles && len(ctrlSrcFiles) > 0 {
		for _, sf := range ctrlSrcFiles {
			newLock = append(newLock, fmt.Sprintf("SRCFILE\t%s\t%s", newCtrlRef, sf))
		}
	}
	newLock = append(newLock, carriedImageLock...)
	if err := writeFileAtomic(lockPath, []byte(strings.Join(newLock, "\n")+"\n"), 0o644); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : écriture %s : %v\n", lockPath, err)
		return 1
	}
	if ctrlActualLbl == "" {
		_, _ = fmt.Fprintf(stdout, "  ⚠ étiquette de sources illisible pour %s (le Day-0 ne pourra pas vérifier la fraîcheur de l'image).\n", newCtrlRef)
	}

	// 3. Reconstruire offline-resources.tar.gz avec le nouveau versions.lock (H225).
	_, _ = fmt.Fprintln(stdout, "\n=== Archive des ressources préparées ===")
	resArchive := filepath.Join(outDir, "offline-resources.tar.gz")
	if err := o.buildResourcesArchive(root, lockPath, resArchive, stdout, stderr); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}

	// 4. Retirer toute archive locale obsolète non référencée dans images.txt (H225).
	keptTars := map[string]bool{}
	for _, line := range newManifest {
		cols := strings.Split(line, "\t")
		if len(cols) == 3 {
			keptTars[cols[1]] = true
		}
	}
	if entries, err := os.ReadDir(outDir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			n := e.Name()
			if strings.HasPrefix(n, "docker.io_local_") && strings.HasSuffix(n, ".tar") && !keptTars[n] {
				_ = os.Remove(filepath.Join(outDir, n))
				_, _ = fmt.Fprintf(stdout, "  - archive d'une ancienne version retirée : %s\n", n)
			}
		}
	}

	// 5. Régénérer et vérifier SHA256SUMS (H225).
	_, _ = fmt.Fprintln(stdout, "\n=== Sommes de contrôle ===")
	if err := regenerateSHA256SUMS(outDir, sumsPath); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : SHA256SUMS : %v\n", err)
		return 1
	}
	if err := oci.VerifySHA256SUMSFile(outDir, sumsPath); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : vérification SHA256SUMS : %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "  ✔ %s généré et vérifié.\n", sumsPath)

	_, _ = fmt.Fprintln(stdout, "\n=== Libération du builder ===")
	o.releaseContainerBuilder(platform, deleteBuilder, stdout)
	return o.reportOfflineSummary(outDir, len(newManifest), len(localSpecs), stdout, stderr)
}

func regenerateSHA256SUMS(outDir, sumsPath string) error {
	entries, err := os.ReadDir(outDir)
	if err != nil {
		return err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		n := e.Name()
		if n == "images.txt" || n == "versions.lock" || n == "offline-resources.tar.gz" || strings.HasSuffix(n, ".tar") {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	var lines []string
	for _, n := range names {
		sum, err := oci.FileSHA256(filepath.Join(outDir, n))
		if err != nil {
			return err
		}
		lines = append(lines, fmt.Sprintf("%s  %s", sum, n))
	}
	return writeFileAtomic(sumsPath, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
}

func (o operation) releaseContainerBuilder(platform string, deleteBuilder bool, stdout io.Writer) {
	if platform != drivers.PlatformMacKiac {
		return
	}
	if _, err := o.lookPath("container"); err != nil {
		return
	}
	o.releaseBuilder(deleteBuilder, stdout)
}

func (c commands) releaseBuilder(deleteBuilder bool, stdout io.Writer) {
	stop := c.capture(context.Background(), 30*time.Second, nil, nil, "container", "builder", "stop")
	if deleteBuilder {
		if res := c.capture(context.Background(), 30*time.Second, nil, nil, "container", "builder", "delete"); res.Err == nil {
			_, _ = fmt.Fprintln(stdout, "  ✔ builder supprimé (disque libéré ; il sera recréé à la prochaine construction).")
		} else {
			_, _ = fmt.Fprintln(stdout, "  ℹ builder déjà absent.")
		}
	} else {
		if stop.Err == nil {
			_, _ = fmt.Fprintln(stdout, "  ✔ builder arrêté (RAM libérée). --delete-builder pour aussi supprimer son cache disque.")
		} else {
			_, _ = fmt.Fprintln(stdout, "  ℹ builder déjà arrêté.")
		}
	}
}
