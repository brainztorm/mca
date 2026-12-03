package ops

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/brainztorm/mca/code/internal/platform/oci"
)

// OCIDigests rassemble les métadonnées vérifiées d'une archive OCI (portage de `image_archive.sh`, C-111).
type OCIDigests = oci.OCIDigests

type ociPlatform = oci.Platform

// ReadOCIDigests lit et vérifie l'intégrité cryptographique des métadonnées d'une archive OCI
// pour l'architecture cible (`arm64` par défaut, ou `amd64`), sans décompresser les couches.
func ReadOCIDigests(tarPath, targetArch string) (*OCIDigests, error) {
	return oci.ReadOCIDigests(tarPath, targetArch)
}

// HashSourceFiles reproduit exactement `hash_files` de `offline_images_download_script_kiac_mca.sh` (C-111).
func HashSourceFiles(root string, relPaths []string) (string, error) {
	return oci.HashSourceFiles(root, relPaths)
}

// CacheState qualifie l'état du cache hors ligne (C-111).
type CacheState string

const (
	CacheValid     CacheState = "valid"
	CacheMissing   CacheState = "missing"
	CacheCorrupted CacheState = "corrupted"
	CacheStale     CacheState = "stale"
)

// CacheReport résume la vérification d'un cache `.local/offline-images`.
type CacheReport struct {
	State  CacheState
	Errors []string
}

// VerifyOfflineCache vérifie SHA256SUMS, identité OCI de chaque archive listée dans images.txt,
// et fraîcheur des empreintes `SRC`/`SRCFILE` de versions.lock (C-111).
func VerifyOfflineCache(root, targetArch string) *CacheReport {
	if targetArch == "" {
		targetArch = "arm64"
	}
	outDir := filepath.Join(root, ".local", "offline-images")
	manifestPath := filepath.Join(outDir, "images.txt")
	lockPath := filepath.Join(outDir, "versions.lock")
	sumsPath := filepath.Join(outDir, "SHA256SUMS")

	if st, err := os.Stat(outDir); err != nil || !st.IsDir() {
		return &CacheReport{State: CacheMissing, Errors: []string{"cache hors ligne absent : " + outDir}}
	}
	for _, req := range []string{manifestPath, lockPath, sumsPath} {
		st, err := os.Stat(req)
		if err != nil || st.IsDir() || st.Size() == 0 {
			return &CacheReport{State: CacheMissing, Errors: []string{"fichier de cache absent ou vide : " + req}}
		}
	}

	report := &CacheReport{State: CacheValid}
	addErr := func(state CacheState, msg string) {
		report.Errors = append(report.Errors, msg)
		if report.State == CacheValid || (report.State == CacheStale && state == CacheCorrupted) {
			report.State = state
		}
	}

	// 1. Vérification SHA256SUMS
	if f, err := os.Open(sumsPath); err != nil {
		addErr(CacheCorrupted, "SHA256SUMS illisible")
	} else {
		sc := bufio.NewScanner(f)
		hasEntries := false
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" {
				continue
			}
			hasEntries = true
			fields := strings.Fields(line)
			if len(fields) < 2 {
				addErr(CacheCorrupted, "ligne SHA256SUMS invalide : "+line)
				continue
			}
			wantSum := fields[0]
			relFile := strings.TrimPrefix(fields[len(fields)-1], "*")
			relFile = strings.TrimPrefix(relFile, "./")
			gotSum, err := oci.FileSHA256(filepath.Join(outDir, relFile))
			if err != nil {
				addErr(CacheCorrupted, fmt.Sprintf("fichier manquant dans le cache : %s", relFile))
				continue
			}
			if gotSum != wantSum {
				addErr(CacheCorrupted, fmt.Sprintf("somme SHA-256 invalide pour %s (attendu %s, obtenu %s)", relFile, wantSum, gotSum))
			}
		}
		if err := sc.Err(); err != nil {
			addErr(CacheCorrupted, "lecture SHA256SUMS : "+err.Error())
		} else if !hasEntries {
			addErr(CacheCorrupted, "SHA256SUMS ne contient aucune empreinte")
		}
		_ = f.Close()
	}

	// 2. Repérage des références locales dans versions.lock
	lockRaw, err := os.ReadFile(lockPath)
	if err != nil {
		addErr(CacheCorrupted, "versions.lock illisible")
		return report
	}
	lock := string(lockRaw)
	localRefs := map[string]bool{}
	for _, line := range strings.Split(lock, "\n") {
		cols := strings.Split(strings.TrimSuffix(line, "\r"), "\t")
		if len(cols) != 3 {
			continue
		}
		switch cols[0] {
		case "SRC":
			localRefs[cols[1]] = true
		case "LOCALIMAGE":
			localRefs[cols[2]] = true
		}
	}

	// 3. Lecture d'images.txt + vérification OCI + fraîcheur SRC/SRCFILE
	manifestRaw, err := os.ReadFile(manifestPath)
	if err != nil {
		addErr(CacheCorrupted, "images.txt illisible")
		return report
	}
	for _, line := range strings.Split(string(manifestRaw), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 3 {
			addErr(CacheCorrupted, "ligne images.txt mal formée : "+line)
			continue
		}
		ref, tarName, wantDigest := cols[0], cols[1], cols[2]
		tarPath := filepath.Join(outDir, tarName)
		digests, err := ReadOCIDigests(tarPath, targetArch)
		if err != nil {
			addErr(CacheCorrupted, fmt.Sprintf("%s (%s) : %v", ref, tarName, err))
			continue
		}
		if digests.ManifestDigest != wantDigest {
			addErr(CacheCorrupted, fmt.Sprintf("digest OCI incohérent pour %s : archive %s ≠ manifeste %s", ref, digests.ManifestDigest, wantDigest))
		}
		if localRefs[ref] {
			wantHash, files, err := oci.SourceRecord(lock, ref)
			if err != nil {
				addErr(CacheStale, err.Error())
				continue
			}
			if digests.SrcHashLabel != wantHash {
				addErr(CacheStale, fmt.Sprintf("archive périmée pour %s : étiquette archive %q ≠ SRC %q", ref, digests.SrcHashLabel, wantHash))
			}
			actualHash, err := HashSourceFiles(root, files)
			if err != nil {
				addErr(CacheStale, fmt.Sprintf("sources manquantes pour %s : %v", ref, err))
			} else if actualHash != wantHash {
				addErr(CacheStale, fmt.Sprintf("archive périmée pour %s : sources actuelles %s ≠ verrou %s", ref, actualHash, wantHash))
			}
		}
	}
	return report
}
