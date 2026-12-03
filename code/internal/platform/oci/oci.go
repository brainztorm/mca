package oci

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var sha256DigestRe = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

const maxOCIMetaBytes = 1048576

// OCIDigests rassemble les métadonnées vérifiées d'une archive OCI (portage de `image_archive.sh`, C-111).
type OCIDigests struct {
	ManifestDigest string
	ConfigDigest   string
	SrcHashLabel   string
	Architecture   string
}

// Platform décrit la plateforme d’un descripteur OCI.
type Platform struct {
	Architecture string `json:"architecture"`
	OS           string `json:"os"`
}

type ociDescriptor struct {
	Digest   string    `json:"digest"`
	Platform *Platform `json:"platform,omitempty"`
}

type ociManifestOrIndex struct {
	Manifests []ociDescriptor `json:"manifests"`
	Config    *ociDescriptor  `json:"config"`
}

type ociImageConfig struct {
	Architecture string `json:"architecture"`
	OS           string `json:"os"`
	Config       struct {
		Labels map[string]string `json:"Labels"`
	} `json:"config"`
}

// ReadOCIDigests lit et vérifie l'intégrité cryptographique des métadonnées d'une archive OCI
// pour l'architecture cible (`arm64` par défaut, ou `amd64`), sans décompresser les couches.
func ReadOCIDigests(tarPath, targetArch string) (*OCIDigests, error) {
	if targetArch == "" {
		targetArch = "arm64"
	}
	f, err := os.Open(tarPath)
	if err != nil {
		return nil, fmt.Errorf("archive OCI illisible : %w", err)
	}
	defer func() { _ = f.Close() }()

	var reader io.Reader = f
	hdr := make([]byte, 2)
	if n, err := f.Read(hdr); err == nil && n == 2 {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return nil, fmt.Errorf("archive OCI illisible : %w", err)
		}
		if hdr[0] == 0x1f && hdr[1] == 0x8b {
			gz, err := gzip.NewReader(f)
			if err != nil {
				return nil, fmt.Errorf("archive OCI illisible : %w", err)
			}
			defer func() { _ = gz.Close() }()
			reader = gz
		}
	} else {
		_, _ = f.Seek(0, io.SeekStart)
	}

	// On lit une seule passe sur les métadonnées petites (index.json et blobs <= 1 MiB) sans toucher aux gros blobs de couches.
	type entryData struct {
		count int
		tooLg bool
		raw   []byte
	}
	meta := map[string]*entryData{}
	tr := tar.NewReader(reader)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("archive OCI illisible : %w", err)
		}
		name := strings.TrimPrefix(filepath.ToSlash(h.Name), "./")
		if name != "index.json" && !strings.HasPrefix(name, "blobs/sha256/") {
			continue
		}
		ed := meta[name]
		if ed == nil {
			ed = &entryData{}
			meta[name] = ed
		}
		ed.count++
		if h.Typeflag != tar.TypeReg && h.Typeflag != 0 {
			ed.tooLg = true
			continue
		}
		if h.Size > maxOCIMetaBytes {
			ed.tooLg = true
			continue
		}
		if ed.count == 1 {
			raw, err := io.ReadAll(tr)
			if err != nil {
				return nil, fmt.Errorf("archive OCI illisible : %w", err)
			}
			ed.raw = raw
		}
	}

	readRaw := func(name, expectedDigest string) ([]byte, error) {
		ed := meta[name]
		if ed == nil || ed.count != 1 || ed.tooLg {
			return nil, errors.New("métadonnée absente, dupliquée ou trop grande")
		}
		if expectedDigest != "" {
			sum := sha256.Sum256(ed.raw)
			if "sha256:"+hex.EncodeToString(sum[:]) != expectedDigest {
				return nil, errors.New("contenu du manifeste ou de la config différent de son digest")
			}
		}
		return ed.raw, nil
	}

	readManifestBlob := func(digest string) (*ociManifestOrIndex, error) {
		if !sha256DigestRe.MatchString(digest) {
			return nil, errors.New("digest illisible")
		}
		raw, err := readRaw("blobs/sha256/"+strings.TrimPrefix(digest, "sha256:"), digest)
		if err != nil {
			return nil, err
		}
		var obj ociManifestOrIndex
		if err := json.Unmarshal(raw, &obj); err != nil {
			return nil, err
		}
		return &obj, nil
	}

	readConfigBlob := func(digest string) (*ociImageConfig, error) {
		if !sha256DigestRe.MatchString(digest) {
			return nil, errors.New("digest illisible")
		}
		raw, err := readRaw("blobs/sha256/"+strings.TrimPrefix(digest, "sha256:"), digest)
		if err != nil {
			return nil, err
		}
		var cfg ociImageConfig
		if err := json.Unmarshal(raw, &cfg); err != nil {
			return nil, err
		}
		return &cfg, nil
	}

	type candidate struct {
		manifestDigest string
		configDigest   string
		srcHash        string
	}

	var walk func(index *ociManifestOrIndex, seen map[string]bool) ([]candidate, error)
	walk = func(index *ociManifestOrIndex, seen map[string]bool) ([]candidate, error) {
		if len(index.Manifests) == 0 {
			return nil, errors.New("manifests absent dans index.json")
		}
		var found []candidate
		for _, desc := range index.Manifests {
			if desc.Platform != nil {
				if desc.Platform.Architecture != "" && desc.Platform.Architecture != targetArch {
					continue
				}
				if desc.Platform.OS != "" && desc.Platform.OS != "linux" {
					continue
				}
			}
			digest := desc.Digest
			if seen[digest] || len(seen) > 4 {
				return nil, errors.New("index OCI récursif")
			}
			val, err := readManifestBlob(digest)
			if err != nil {
				return nil, err
			}
			if len(val.Manifests) > 0 {
				nextSeen := make(map[string]bool, len(seen)+1)
				for k, v := range seen {
					nextSeen[k] = v
				}
				nextSeen[digest] = true
				sub, err := walk(val, nextSeen)
				if err != nil {
					return nil, err
				}
				found = append(found, sub...)
				continue
			}
			if val.Config == nil {
				return nil, errors.New("champ config absent du manifeste")
			}
			cfgDigest := val.Config.Digest
			cfgObj, err := readConfigBlob(cfgDigest)
			if err != nil {
				return nil, err
			}
			arch := cfgObj.Architecture
			osName := cfgObj.OS
			if osName == "" {
				osName = "linux"
			}
			if arch == targetArch && osName == "linux" {
				srcHash := cfgObj.Config.Labels["org.mca.src-hash"]
				if srcHash == "" {
					srcHash = cfgObj.Config.Labels["org.mca.sources"]
				}
				found = append(found, candidate{
					manifestDigest: digest,
					configDigest:   cfgDigest,
					srcHash:        srcHash,
				})
			}
		}
		return found, nil
	}

	idxRaw, err := readRaw("index.json", "")
	if err != nil {
		return nil, fmt.Errorf("archive OCI illisible : %w", err)
	}
	var idx ociManifestOrIndex
	if err := json.Unmarshal(idxRaw, &idx); err != nil {
		return nil, fmt.Errorf("archive OCI illisible : %w", err)
	}
	cands, err := walk(&idx, map[string]bool{})
	if err != nil {
		return nil, fmt.Errorf("archive OCI illisible : %w", err)
	}
	if len(cands) != 1 {
		return nil, fmt.Errorf("archive OCI illisible : manifeste %s absent ou ambigu", strings.ToUpper(targetArch))
	}
	return &OCIDigests{
		ManifestDigest: cands[0].manifestDigest,
		ConfigDigest:   cands[0].configDigest,
		SrcHashLabel:   cands[0].srcHash,
		Architecture:   targetArch,
	}, nil
}

// HashSourceFiles reproduit exactement `hash_files` de `offline_images_download_script_kiac_mca.sh` (C-111) :
// SHA-256 de `<source>\n<contenu>` concaténé pour chaque fichier, tronqué à 16 caractères hexadécimaux.
// Le kit Go peut aussi déclarer un binaire Linux ou un Dockerfile embarqué comme source.
func HashSourceFiles(root string, relPaths []string) (string, error) {
	h := sha256.New()
	for _, rel := range relPaths {
		rel = filepath.ToSlash(strings.TrimPrefix(rel, "./"))
		raw, err := readImageSource(root, rel)
		if err != nil {
			return "", fmt.Errorf("lecture de la source %s : %w", rel, err)
		}
		h.Write([]byte(rel + "\n"))
		h.Write(raw)
	}
	return hex.EncodeToString(h.Sum(nil))[:16], nil
}

// FileSHA256 retourne la somme SHA-256 hexadécimale du fichier.
func FileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// VerifySHA256SUMSFile vérifie les fichiers du cache avant leur chargement.
func VerifySHA256SUMSFile(outDir, sumsPath string) error {
	f, err := os.Open(sumsPath)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	verified := false
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			return fmt.Errorf("ligne SHA256SUMS invalide : %s", line)
		}
		want := fields[0]
		rel := strings.TrimPrefix(strings.TrimPrefix(fields[len(fields)-1], "*"), "./")
		if !filepath.IsLocal(rel) {
			return fmt.Errorf("nom interdit dans SHA256SUMS : %s", rel)
		}
		got, err := FileSHA256(filepath.Join(outDir, rel))
		if err != nil {
			return err
		}
		if got != want {
			return fmt.Errorf("SHA-256 divergent pour %s", rel)
		}
		verified = true
	}
	if err := sc.Err(); err != nil {
		return err
	}
	if !verified {
		return errors.New("SHA256SUMS ne contient aucune empreinte")
	}
	return nil
}

// SourceRecord lit les chemins et l’empreinte déclarés pour une référence locale.
func SourceRecord(lock, ref string) (string, []string, error) {
	var stored string
	var hasStored bool
	var files []string
	for _, line := range strings.Split(lock, "\n") {
		col := strings.Split(strings.TrimSuffix(line, "\r"), "\t")
		if len(col) != 3 || col[1] != ref {
			continue
		}
		switch col[0] {
		case "SRC":
			if hasStored {
				return "", nil, fmt.Errorf("source ambiguë pour %s", ref)
			}
			stored, hasStored = col[2], true
		case "SRCFILE":
			if !filepath.IsLocal(col[2]) {
				return "", nil, fmt.Errorf("source interdite : %s", col[2])
			}
			files = append(files, col[2])
		}
	}
	if len(files) == 0 || stored == "" {
		return "", nil, fmt.Errorf("sources de %s absentes de versions.lock. Relancez la préparation du cache hors ligne", ref)
	}
	return stored, files, nil
}
