package day0

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/platform/oci"
)

var inventoryRef = regexp.MustCompile(`(docker\.io|ghcr\.io|quay\.io|mcr\.microsoft\.com|code\.forgejo\.org|public\.ecr\.aws)/[A-Za-z0-9._/-]+:[A-Za-z0-9._-]+`)

func checkInventory(cfg *Config, refs []string) error {
	for _, rel := range []string{"code/cmd", "code/internal", "code/gitops", "code/demo-app"} {
		root := filepath.Join(cfg.RootDir, rel)
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				if path == root && os.IsNotExist(err) {
					return nil
				}
				return err
			}
			if d.IsDir() {
				if d.Name() == "node_modules" || d.Name() == "locks" || d.Name() == ".git" {
					return filepath.SkipDir
				}
				return nil
			}
			if !d.Type().IsRegular() || (!slices.Contains([]string{".sh", ".yaml", ".py"}, filepath.Ext(path)) && !strings.HasPrefix(d.Name(), "Dockerfile")) {
				return nil
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, ref := range inventoryRef.FindAllString(string(raw), -1) {
				if cfg.Images.UIRunner == "" && (strings.HasPrefix(ref, "docker.io/local/mca-worker-ui:") || strings.HasPrefix(ref, "mcr.microsoft.com/playwright:")) {
					continue
				}
				if !slices.Contains(refs, ref) {
					return fmt.Errorf("image utilisée mais absente du cache : %s", ref)
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func prepareReinstall(ctx context.Context, cfg *Config, r Runner, stdout io.Writer) error {
	if err := cfg.LoadLocalImageRefs(); err != nil {
		return err
	}
	refs, tars, err := validateOfflineCache(cfg)
	if err != nil {
		return err
	}
	if err := prepareOfflineStore(ctx, cfg, r, refs, tars); err != nil {
		return err
	}
	if _, err := injectOfflineImages(ctx, cfg, r, false, stdout, true); err != nil {
		return fmt.Errorf("injection des images : %w", err)
	}
	return checkInfraPublicationSource(ctx, cfg, r)
}

func validateOfflineCache(cfg *Config) ([]string, map[string]string, error) {
	if err := oci.VerifySHA256SUMSFile(cfg.ImagesDir, filepath.Join(cfg.ImagesDir, "SHA256SUMS")); err != nil {
		return nil, nil, fmt.Errorf("SHA256SUMS : %w", err)
	}
	manifest, err := os.ReadFile(cfg.Manifest)
	if err != nil {
		return nil, nil, err
	}
	lock, err := os.ReadFile(filepath.Join(cfg.ImagesDir, "versions.lock"))
	if err != nil {
		return nil, nil, err
	}
	for _, ref := range []string{cfg.Images.Controller, cfg.Images.CITools, cfg.Images.RepairNode, cfg.Images.SonarScanner, cfg.Images.UIRunner} {
		if ref != "" {
			if _, err := localArchive(cfg, ref, string(lock), string(manifest)); err != nil {
				return nil, nil, err
			}
		}
	}
	refs, tars, err := parseManifestImages(cfg.ImagesDir, cfg.Manifest)
	if err != nil {
		return nil, nil, err
	}
	if len(refs) == 0 {
		return nil, nil, fmt.Errorf("inventaire d'images vide")
	}
	if err := checkInventory(cfg, refs); err != nil {
		return nil, nil, err
	}
	return refs, tars, nil
}

func prepareOfflineStore(ctx context.Context, cfg *Config, r Runner, refs []string, tars map[string]string) error {
	if cfg.Platform == PlatformMacOSKiac {
		for _, ref := range refs {
			if _, _, err := r.Run(ctx, "container", "image", "inspect", ref); err != nil {
				archive, ok := tars[ref]
				if !ok {
					return fmt.Errorf("archive manquante pour %s", ref)
				}
				if _, _, err := r.Run(ctx, "container", "image", "load", "--input", archive); err != nil {
					return fmt.Errorf("chargement de %s : %w", ref, err)
				}
				if _, _, err := r.Run(ctx, "container", "image", "inspect", ref); err != nil {
					return fmt.Errorf("image absente du magasin : %s", ref)
				}
			}
		}
	}
	return nil
}

func checkInfraPublicationSource(ctx context.Context, cfg *Config, r Runner) error {
	git := func(args ...string) (string, error) {
		out, _, err := r.Run(ctx, "git", append([]string{"-C", cfg.RootDir}, args...)...)
		return strings.TrimSpace(out), err
	}
	if dirty, err := git("status", "--porcelain", "--", "code", "config"); err != nil || dirty != "" {
		return fmt.Errorf("modifications non commitées ou état illisible dans code/ ou config/ : %s", dirty)
	}
	if head, err := git("rev-parse", "HEAD"); err != nil || head == "" {
		return fmt.Errorf("%s : dépôt git sans commit lisible", cfg.RootDir)
	}
	if refs, err := git("branch", "-r", "--contains", "HEAD"); err != nil || refs == "" {
		return fmt.Errorf("le commit n'est sur aucune branche distante : git push d'abord")
	}
	return nil
}

func waitReinstalledController(ctx context.Context, cfg *Config, r Runner, stdout io.Writer) error {
	return waitGovernedController(ctx, cfg, r, stdout, "recréation du dépôt d'infra")
}

func waitGovernedController(ctx context.Context, cfg *Config, r Runner, stdout io.Writer, action string) error {
	interval, _ := pollStepConfig(cfg, 10*time.Second)
	stable := 0
	for elapsed := 0; elapsed < 900; elapsed += 10 {
		if elapsed%60 == 0 {
			infraRefresh(ctx, cfg, r)
		}
		report, err := collectInfraSync(ctx, cfg, r)
		if err != nil {
			return err
		}
		if report.Verdict == "À JOUR" {
			stable++
		} else {
			stable = 0
		}
		if stable == 2 {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		}
	}
	if stable < 2 {
		return fmt.Errorf("la gouvernance n'est pas À JOUR après %s", action)
	}
	if _, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "rollout", "status", "deployment/mca-controller", "--timeout=300s")...); err != nil {
		return fmt.Errorf("le contrôleur ne redevient pas prêt : %w", err)
	}
	archive, _, err := controllerArchive(cfg)
	if err != nil {
		return err
	}
	digests, err := oci.ReadOCIDigests(archive, cfg.Platform.imageArchitecture())
	if err != nil {
		return err
	}
	if deployment, pod := workloadMatchesArchive(ctx, cfg, r, digests); !deployment || !pod {
		return fmt.Errorf("le pod du contrôleur n'exécute pas le code du dépôt")
	}
	_, _ = fmt.Fprintln(stdout, "  ✓ contrôleur : pod = dépôt")
	return nil
}
