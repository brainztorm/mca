package day0

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/brainztorm/mca/code/internal/platform/oci"
)

func (p PlatformProfile) imageArchitecture() string {
	if p == PlatformLinuxK3s {
		return "amd64"
	}
	return "arm64"
}

// Renvoie l'archive et le marqueur du manifeste après intégrité et fraîcheur.
func controllerArchive(cfg *Config) (string, string, error) {
	return reloadArchive(cfg, cfg.Images.Controller)
}

func reloadArchive(cfg *Config, ref string) (string, string, error) {
	if err := oci.VerifySHA256SUMSFile(cfg.ImagesDir, filepath.Join(cfg.ImagesDir, "SHA256SUMS")); err != nil {
		return "", "", fmt.Errorf("SHA256SUMS : %w", err)
	}
	lock, err := os.ReadFile(filepath.Join(cfg.ImagesDir, "versions.lock"))
	if err != nil {
		return "", "", err
	}
	manifest := firstNonEmpty(cfg.Manifest, filepath.Join(cfg.ImagesDir, "images.txt"))
	raw, err := os.ReadFile(manifest)
	if err != nil {
		return "", "", err
	}
	archive, err := localArchive(cfg, ref, string(lock), string(raw))
	if err != nil {
		return "", "", err
	}
	hash, err := oci.FileSHA256(manifest)
	if err != nil {
		return "", "", err
	}
	return archive, hash[:16], nil
}

func localArchive(cfg *Config, ref, lock, manifest string) (string, error) {
	stored, files, err := oci.SourceRecord(lock, ref)
	if err != nil {
		return "", err
	}
	sourceHash, err := oci.HashSourceFiles(cfg.RootDir, files)
	if err != nil {
		return "", err
	}
	if sourceHash != stored {
		return "", fmt.Errorf("image locale obsolète : %s", ref)
	}
	var archive string
	for _, line := range strings.Split(manifest, "\n") {
		col := strings.Split(strings.TrimSuffix(line, "\r"), "\t")
		if len(col) < 2 || col[0] != ref {
			continue
		}
		if archive != "" || !localArchiveName.MatchString(col[1]) {
			return "", fmt.Errorf("archive de %s ambiguë ou invalide", ref)
		}
		archive = filepath.Join(cfg.ImagesDir, col[1])
	}
	if archive == "" {
		return "", fmt.Errorf("archive de %s absente", ref)
	}
	digests, err := oci.ReadOCIDigests(archive, cfg.Platform.imageArchitecture())
	if err != nil {
		return "", err
	}
	if digests.SrcHashLabel != stored {
		return "", fmt.Errorf("archive périmée pour %s", ref)
	}
	return archive, nil
}

func refreshExistingImageLoadMarker(ctx context.Context, cfg *Config, r Runner, marker string) error {
	if _, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "kube-system", "get", "configmap", "mca-image-load", "-o", "name")...); err != nil {
		return nil
	}
	if _, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "kube-system", "patch", "configmap", "mca-image-load", "--type=merge", "-p", fmt.Sprintf(`{"data":{"manifest":%q}}`, marker))...); err != nil {
		return fmt.Errorf("mise à jour du marqueur mca-image-load : %w", err)
	}
	return nil
}
