package day0

import (
	"context"
	"encoding/json"
	"slices"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/brainztorm/mca/code/internal/platform/oci"
)

var (
	localImageRef    = regexp.MustCompile(`^docker\.io/local/[A-Za-z0-9._/-]+:[A-Za-z0-9._-]+$`)
	localArchiveName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*\.tar$`)
	manifestDigest   = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
)

type cacheArchiveEntry struct {
	ref      string
	name     string
	digest   string
	checksum string
}

func readAlignManifest(source string) ([]cacheArchiveEntry, error) {
	manifest, err := os.ReadFile(filepath.Join(source, "images.txt"))
	if err != nil {
		return nil, err
	}
	sums, err := os.ReadFile(filepath.Join(source, "SHA256SUMS"))
	if err != nil {
		return nil, err
	}
	checksums := make(map[string][]string)
	for _, line := range strings.Split(string(sums), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		name := strings.TrimPrefix(fields[1], "./")
		sum := ""
		if len(fields) == 2 {
			sum = fields[0]
		}
		checksums[name] = append(checksums[name], sum)
	}
	var entries []cacheArchiveEntry
	refs, names := make(map[string]int), make(map[string]int)
	for _, line := range strings.Split(string(manifest), "\n") {
		fields := strings.Split(line, "\t")
		if len(fields) >= 2 {
			refs[fields[0]]++
			names[fields[1]]++
		}
		if !strings.HasPrefix(fields[0], "docker.io/local/") {
			continue
		}
		if len(fields) != 3 || !localImageRef.MatchString(fields[0]) || !localArchiveName.MatchString(fields[1]) || strings.Contains(fields[1], "..") || !manifestDigest.MatchString(fields[2]) {
			return nil, fmt.Errorf("entrée locale invalide dans images.txt : %q", line)
		}
		sum := checksums[fields[1]]
		if len(sum) != 1 || len(sum[0]) != 64 {
			return nil, fmt.Errorf("somme absente, invalide ou ambiguë : %s", fields[1])
		}
		if _, err := hex.DecodeString(sum[0]); err != nil {
			return nil, fmt.Errorf("somme invalide pour %s : %w", fields[1], err)
		}
		entries = append(entries, cacheArchiveEntry{ref: fields[0], name: fields[1], digest: fields[2], checksum: sum[0]})
	}
	if len(entries) == 0 {
		return nil, errors.New("manifeste source vide")
	}
	for ref, n := range refs {
		if strings.HasPrefix(ref, "docker.io/local/") && n != 1 {
			return nil, fmt.Errorf("référence ambiguë : %s", ref)
		}
	}
	for _, e := range entries {
		if names[e.name] != 1 {
			return nil, fmt.Errorf("archive ambiguë : %s", e.name)
		}
	}
	return entries, nil
}

func alignCacheFrom(folder, destination, arch string, stdout io.Writer) error {
	source := filepath.Join(folder, ".local", "offline-images")
	entries, err := readAlignManifest(source)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(destination, 0755); err != nil {
		return err
	}
	for _, entry := range entries {
		if err := entry.copyFrom(folder, source, destination, arch, stdout); err != nil {
			return fmt.Errorf("%s : %w", entry.name, err)
		}
	}
	return nil
}

func (entry cacheArchiveEntry) verifyManifest(path, arch string) error {
	digests, err := oci.ReadOCIDigests(path, arch)
	if err != nil {
		return err
	}
	if digests.ManifestDigest != entry.digest {
		return fmt.Errorf("manifeste %s incohérent", arch)
	}
	return nil
}

func (entry cacheArchiveEntry) copyFrom(folder, source, destination, arch string, stdout io.Writer) error {
	target := filepath.Join(destination, entry.name)
	info, err := os.Lstat(target)
	switch {
	case err == nil:
		if !info.Mode().IsRegular() {
			return errors.New("destination non régulière")
		}
		file, err := os.Open(target)
		if err != nil {
			return err
		}
		h := sha256.New()
		_, err = io.Copy(h, file)
		_ = file.Close()
		if err != nil {
			return err
		}
		if hex.EncodeToString(h.Sum(nil)) == entry.checksum {
			return entry.verifyManifest(target, arch)
		}
	case !os.IsNotExist(err):
		return err
	}

	in, err := os.Open(filepath.Join(source, entry.name))
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	part, err := os.CreateTemp(destination, ".align.*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(part.Name()) }()
	h := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(part, h), in)
	closeErr := part.Close()
	if err := errors.Join(copyErr, closeErr); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != entry.checksum {
		return errors.New("somme incorrecte après copie")
	}
	if err := entry.verifyManifest(part.Name(), arch); err != nil {
		return err
	}
	if info != nil && info.Size() == 0 {
		if err := os.Rename(part.Name(), target); err != nil {
			return err
		}
	} else if err := os.Link(part.Name(), target); errors.Is(err, os.ErrExist) {
		// Une archive déjà présente n'est jamais écrasée par une proposition différente.
		if err := entry.verifyManifest(target, arch); err != nil {
			return fmt.Errorf("même nom, artefacts différents ; archive locale conservée : %w", err)
		}
		if sum, err := oci.FileSHA256(target); err != nil || sum != entry.checksum {
			_, _ = fmt.Fprintf(stdout, "  ⚠ %s : même nom, sommes différentes mais même artefact %s : archive locale conservée\n", entry.name, arch)
		}
		return nil
	} else if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(stdout, "  ✔ archive copiée et vérifiée : %s (depuis %s)\n", entry.name, folder)
	return nil
}

func localImageRefs(cfg *Config) []string {
	var refs []string
	for _, ref := range []string{
		cfg.Images.Controller, cfg.Images.CITools, cfg.Images.RepairNode, cfg.Images.SonarScanner, cfg.Images.UIRunner,
		publishedRenovateImage(cfg), cfg.Images.Restore, cfg.Images.SonarGate,
	} {
		if localImageRef.MatchString(ref) && !slices.Contains(refs, ref) {
			refs = append(refs, ref)
		}
	}
	return refs
}

func alignCachedLocalStore(ctx context.Context, cfg *Config, r Runner) ([]cacheArchiveEntry, error) {
	entries, err := readAlignManifest(cfg.ImagesDir)
	if err != nil {
		return nil, err
	}
	var local []cacheArchiveEntry
	for _, ref := range localImageRefs(cfg) {
		i := slices.IndexFunc(entries, func(entry cacheArchiveEntry) bool { return entry.ref == ref })
		if i < 0 {
			return nil, fmt.Errorf("aucune archive vérifiable pour %s", ref)
		}
		entry := entries[i]
		if err := entry.verifyManifest(filepath.Join(cfg.ImagesDir, entry.name), cfg.Platform.imageArchitecture()); err != nil {
			return nil, fmt.Errorf("archive ou digest du cache illisible : %s : %w", ref, err)
		}
		if err := alignLocalStore(ctx, cfg, r, entry); err != nil {
			return nil, err
		}
		local = append(local, entry)
	}
	return local, nil
}

func alignLocalStore(ctx context.Context, cfg *Config, r Runner, entry cacheArchiveEntry) error {
	matches := func() bool {
		raw, _, err := r.Run(ctx, "container", "image", "list", "--format", "json")
		var items []storeImage
		return err == nil && json.Unmarshal([]byte(raw), &items) == nil && storeMatchesArchive(ctx, r, items, entry)
	}
	if matches() {
		return nil
	}
	_, _, _ = r.Run(ctx, "container", "image", "delete", entry.ref)
	if _, _, err := r.Run(ctx, "container", "image", "load", "--input", filepath.Join(cfg.ImagesDir, entry.name)); err != nil {
		return fmt.Errorf("chargement de %s : %w", entry.ref, err)
	}
	if !matches() {
		return fmt.Errorf("manifeste du magasin différent pour %s après chargement", entry.ref)
	}
	return nil
}

func alignLocalNodes(ctx context.Context, cfg *Config, r Runner, local []cacheArchiveEntry, stdout io.Writer) error {
	raw, _, err := r.Run(ctx, "container", "list", "-a", "-q")
	if err != nil {
		return fmt.Errorf("inventaire des nœuds du cluster : %w", err)
	}
	pattern := regexp.MustCompile("^kiac-" + regexp.QuoteMeta(cfg.ClusterName) + "-(control-plane|worker-[0-9]+)$")
	var nodes []string
	for _, node := range strings.Fields(raw) {
		if pattern.MatchString(node) {
			nodes = append(nodes, node)
		}
	}
	if len(nodes) == 0 {
		return fmt.Errorf("aucun nœud container trouvé pour %s", cfg.ClusterName)
	}
	var stale []string
	for _, entry := range local {
		mismatch := false
		for _, node := range nodes {
			digest, err := readNodeDigest(ctx, r, node, entry.ref)
			if err != nil && !errors.Is(err, errNodeImageAbsent) {
				return fmt.Errorf("inventaire des images illisible sur %s : %s : %w", node, entry.ref, err)
			}
			mismatch = mismatch || digest != entry.digest
		}
		if mismatch {
			stale = append(stale, entry.ref)
		}
	}
	if len(stale) == 0 {
		_, _ = fmt.Fprintf(stdout, "  ✔ images déjà présentes dans les nœuds : artefacts %s identiques\n", cfg.Platform.imageArchitecture())
		return nil
	}
	args := append([]string{"load", "image"}, stale...)
	if _, _, err := r.Run(ctx, "kiac", append(args, "--name", cfg.ClusterName)...); err != nil {
		return fmt.Errorf("chargement des images : %w", err)
	}
	for _, entry := range local {
		for _, node := range nodes {
			digest, err := readNodeDigest(ctx, r, node, entry.ref)
			if err != nil || digest != entry.digest {
				return fmt.Errorf("manifeste différent ou illisible sur %s : %s", node, entry.ref)
			}
		}
	}
	sum, err := oci.FileSHA256(cfg.Manifest)
	if err != nil {
		return err
	}
	if err := refreshExistingImageLoadMarker(ctx, cfg, r, sum[:16]); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(stdout, "  ✔ images chargées et artefacts %s vérifiés\n", cfg.Platform.imageArchitecture())
	return nil
}
