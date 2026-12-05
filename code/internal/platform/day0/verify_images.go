package day0

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/brainztorm/mca/code/internal/platform/oci"
	"go.yaml.in/yaml/v3"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
)

const publishedImagesPath = "mca/services/values-published.yaml"

// FollowedImageValues lit la révision réellement publiée sur le dépôt d'infra en lecture seule.
func FollowedImageValues(ctx context.Context, cfg *Config, r Runner) (string, error) {
	addr := ResolveTraefikLBIP(ctx, cfg, r)
	host := cfg.ForgejoHost
	if !isValidEndpoint(addr) {
		return "", fmt.Errorf("adresse de la passerelle illisible")
	}
	dir, err := os.MkdirTemp("", "mca-followed-images-*")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	repoDir := filepath.Join(dir, "repo")
	_, _, err = r.Run(ctx, "git", "-c", "credential.helper=", "-c", "credential.interactive=false", "-c", "http.extraHeader=Host: "+host, "-c", "http.lowSpeedLimit=1", "-c", "http.lowSpeedTime=20", "clone", "--quiet", "--depth", "1", "http://"+addr+"/"+cfg.AdminUser+"/infra-gitops.git", repoDir)
	if err != nil {
		return "", err
	}
	// git show lit le blob publié, y compris quand l'arbre contient un lien symbolique.
	data, _, err := r.Run(ctx, "git", "-C", repoDir, "show", "HEAD:"+publishedImagesPath)
	return data, err
}

func imageValues(data string) map[string]string {
	var values struct {
		Images map[string]string `yaml:"images"`
	}
	if err := yaml.Unmarshal([]byte(data), &values); err != nil {
		return nil
	}
	return values.Images
}

var errNodeImageAbsent = errors.New("image absente du nœud")

func readNodeDigest(ctx context.Context, r Runner, node, ref string) (string, error) {
	ctr := func(args ...string) (string, error) {
		out, _, err := r.Run(ctx, "container", append([]string{"exec", node, "ctr", "-a", "/run/k3s/containerd/containerd.sock", "-n", "k8s.io"}, args...)...)
		return out, err
	}
	list, err := ctr("images", "ls", "name=="+ref)
	if err != nil {
		return "", err
	}
	var digest string
	for _, line := range strings.Split(list, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 || f[0] != ref {
			continue
		}
		if len(f) < 3 || digest != "" {
			return "", fmt.Errorf("référence ambiguë ou illisible")
		}
		digest = f[2]
	}
	if digest == "" {
		return "", errNodeImageAbsent
	}
	for range 4 {
		if !manifestDigest.MatchString(digest) {
			return "", fmt.Errorf("digest absent ou illisible")
		}
		raw, err := ctr("content", "get", digest)
		if err != nil {
			return "", err
		}
		var descriptor struct {
			Manifests []struct {
				Digest   string
				Platform oci.Platform
			} `json:"manifests"`
			Config struct{ Digest string } `json:"config"`
		}
		if err := json.Unmarshal([]byte(raw), &descriptor); err != nil {
			return "", err
		}
		if descriptor.Manifests == nil {
			if !manifestDigest.MatchString(descriptor.Config.Digest) {
				return "", fmt.Errorf("configuration OCI illisible")
			}
			raw, err := ctr("content", "get", descriptor.Config.Digest)
			var platform oci.Platform
			if err != nil || json.Unmarshal([]byte(raw), &platform) != nil || platform.Architecture != "arm64" || (platform.OS != "" && platform.OS != "linux") {
				return "", fmt.Errorf("configuration linux/arm64 absente")
			}
			return digest, nil
		}
		digest = ""
		for _, m := range descriptor.Manifests {
			if m.Platform.Architecture == "arm64" && (m.Platform.OS == "" || m.Platform.OS == "linux") {
				if digest != "" {
					return "", fmt.Errorf("plateforme arm64 ambiguë")
				}
				digest = m.Digest
			}
		}
	}
	return "", fmt.Errorf("index OCI trop profond")
}

type storeImage struct {
	Configuration struct {
		Name string `json:"name"`
	} `json:"configuration"`
	Variants []json.RawMessage `json:"variants"`
}

func storeMatchesArchive(ctx context.Context, r Runner, items []storeImage, entry cacheArchiveEntry) bool {
	matches := 0
	for _, item := range items {
		if item.Configuration.Name == entry.ref && len(item.Variants) > 0 {
			matches++
		}
	}
	if matches != 1 {
		return false
	}
	if digest := inspectedStoreManifest(ctx, r, entry.ref); digest != "" {
		return digest == entry.digest
	}
	dir, err := os.MkdirTemp("", "mca-store-digest-*")
	if err != nil {
		return false
	}
	defer func() { _ = os.RemoveAll(dir) }()
	path := filepath.Join(dir, "image.tar")
	_, _, err = r.Run(ctx, "container", "image", "save", "--platform", "linux/arm64", "--output", path, entry.ref)
	return err == nil && entry.verifyManifest(path, "arm64") == nil
}

func inspectedStoreManifest(ctx context.Context, r Runner, ref string) string {
	raw, _, err := r.Run(ctx, "container", "image", "inspect", ref)
	var images []struct {
		Variants []struct {
			Digest   string       `json:"digest"`
			Platform oci.Platform `json:"platform"`
		} `json:"variants"`
	}
	if err != nil || json.Unmarshal([]byte(raw), &images) != nil || len(images) != 1 {
		return ""
	}
	var digest string
	for _, variant := range images[0].Variants {
		if variant.Platform != (oci.Platform{Architecture: "arm64", OS: "linux"}) {
			continue
		}
		if digest != "" || !manifestDigest.MatchString(variant.Digest) {
			return ""
		}
		digest = variant.Digest
	}
	return digest
}

func workloadMatchesArchive(ctx context.Context, cfg *Config, r Runner, digests *oci.OCIDigests) (deploymentOK, podOK bool) {
	ref := cfg.Images.Controller
	raw, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "get", "deployment", "mca-controller", "-o", "json")...)
	var deployment appsv1.Deployment
	if err == nil && json.Unmarshal([]byte(raw), &deployment) == nil {
		count := 0
		for _, c := range deployment.Spec.Template.Spec.Containers {
			if c.Name == "controller" {
				count++
				deploymentOK = c.Image == ref
			}
		}
		deploymentOK = deploymentOK && count == 1
	}
	raw, _, err = r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "get", "pods", "-l", "app=mca-controller", "-o", "json")...)
	var list corev1.PodList
	if err != nil || json.Unmarshal([]byte(raw), &list) != nil || digests == nil {
		return deploymentOK, false
	}
	for _, pod := range list.Items {
		if pod.DeletionTimestamp != nil || pod.Status.Phase != corev1.PodRunning {
			continue
		}
		if !slices.ContainsFunc(pod.Status.Conditions, func(c corev1.PodCondition) bool { return c.Type == corev1.PodReady && c.Status == corev1.ConditionTrue }) {
			continue
		}
		valid := false
		for _, c := range pod.Status.ContainerStatuses {
			if c.Name != "controller" || !c.Ready || c.Image != ref {
				continue
			}
			id := strings.TrimPrefix(c.ImageID, "containerd://")
			if _, hash, ok := strings.Cut(id, "@"); ok {
				id = hash
			}
			valid = id == digests.ManifestDigest || id == digests.ConfigDigest
		}
		if !valid {
			return deploymentOK, false
		}
		podOK = true
	}
	return deploymentOK, podOK
}

func projectDeclaresUI(project Project) bool {
	if project.contract == nil {
		return false
	}
	var declaration struct {
		UI json.RawMessage `json:"ui"`
	}
	return json.Unmarshal(project.contract.RawJSON, &declaration) == nil &&
		len(declaration.UI) > 0 && string(declaration.UI) != "null"
}

func verifyLocalImageAlignment(ctx context.Context, cfg *Config, r Runner, summary *StatusSummary, imageRefsErr error, projects []Project) {
	var reasons []string
	if imageRefsErr != nil {
		reasons = append(reasons, "références locales illisibles : "+imageRefsErr.Error())
	}
	if cfg.Images.UIRunner == "" && slices.ContainsFunc(projects, projectDeclaresUI) {
		reasons = append(reasons, fmt.Sprintf("référence de l'image locale 'ui-runner' absente de %s", filepath.Join(cfg.ImagesDir, "versions.lock")))
	}
	raw, _, _ := r.Run(ctx, "container", "list", "-a", "-q")
	exact := regexp.MustCompile("^kiac-" + regexp.QuoteMeta(cfg.ClusterName) + "-(control-plane|worker-[0-9]+)$")
	var nodes []string
	for _, n := range strings.Fields(raw) {
		if exact.MatchString(n) {
			nodes = append(nodes, n)
		}
	}
	if len(nodes) == 0 {
		reasons = append(reasons, "nœuds introuvables")
	}
	raw, _, _ = r.Run(ctx, "container", "image", "list", "--format", "json")
	var store []storeImage
	_ = json.Unmarshal([]byte(raw), &store)
	entries, err := readAlignManifest(cfg.ImagesDir)
	if err != nil {
		reasons = append(reasons, "cache : "+err.Error())
	}
	lock, _ := os.ReadFile(filepath.Join(cfg.ImagesDir, "versions.lock"))
	var controller *oci.OCIDigests
	for _, ref := range []string{cfg.Images.Controller, cfg.Images.CITools, cfg.Images.RepairNode, cfg.Images.SonarScanner, cfg.Images.UIRunner} {
		if ref == "" {
			continue
		}
		stored, files, srcErr := oci.SourceRecord(string(lock), ref)
		calculated, hashErr := oci.HashSourceFiles(cfg.RootDir, files)
		if srcErr != nil || hashErr != nil || calculated != stored {
			reasons = append(reasons, "sources modifiées ou illisibles pour "+ref)
		}
		i := slices.IndexFunc(entries, func(e cacheArchiveEntry) bool { return e.ref == ref })
		if i < 0 {
			reasons = append(reasons, "image absente du cache : "+ref)
			continue
		}
		entry := entries[i]
		path := filepath.Join(cfg.ImagesDir, entry.name)
		fileHash, err := oci.FileSHA256(path)
		digests, ociErr := oci.ReadOCIDigests(path, "arm64")
		if err != nil || !strings.EqualFold(fileHash, entry.checksum) || ociErr != nil || digests.ManifestDigest != entry.digest || digests.SrcHashLabel != stored {
			reasons = append(reasons, "archive du cache périmée pour "+ref)
			continue
		}
		if ref == cfg.Images.Controller {
			controller = digests
		}
		if !storeMatchesArchive(ctx, r, store, entry) {
			reasons = append(reasons, "magasin absent, illisible ou divergent pour "+ref)
		}
		for _, node := range nodes {
			if digest, err := readNodeDigest(ctx, r, node, ref); err != nil || digest != entry.digest {
				reasons = append(reasons, "image/digest absent ou divergent sur "+node+" : "+ref)
			}
		}
	}
	expected := imageValues(RenderInfraRepoValues(cfg))
	status, own := forgejoAPI(ctx, cfg, r, "GET", "/repos/"+cfg.AdminUser+"/infra-gitops/raw/"+publishedImagesPath+"?ref=main", "")
	if status != 200 {
		reasons = append(reasons, fmt.Sprintf("dépôt propre illisible (HTTP %03d)", status))
	} else if !maps.Equal(expected, imageValues(own)) {
		reasons = append(reasons, "images du dépôt propre différentes du code")
	}
	followed, err := FollowedImageValues(ctx, cfg, r)
	if err != nil || !maps.Equal(expected, imageValues(followed)) {
		reasons = append(reasons, "images du dépôt suivi absentes, illisibles ou différentes du code")
	}
	deployed, running := workloadMatchesArchive(ctx, cfg, r, controller)
	if !deployed {
		reasons = append(reasons, "Deployment du contrôleur différent du code ou illisible")
	}
	if !running {
		reasons = append(reasons, "pod du contrôleur différent du code")
	}
	if len(reasons) > 0 {
		summary.addFailureWithGuidance("Alignement des images — "+strings.Join(reasons, " ; "), "mca-platform offline-images && mca-platform day0 --reinstall-infra-repo", "Reconstruisez le cache d'images puis mettez à jour le dépôt d'infra et relancez la vérification.")
		return
	}
	summary.AddTested("images alignées : sources, cache, magasin, nœuds, dépôt propre, dépôt suivi, Deployment et pod conformes au code (" + cfg.Images.Controller + ")")
}
