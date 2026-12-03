package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGoImageSpecsAndAutonomousDockerfiles(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatalf("repoRoot: %v", err)
	}

	wantRoles := map[string]string{
		"controller":  "local/mca-controller",
		"restore":     "local/mca-restore",
		"renovate":    "local/mca-renovate",
		"sonar-gate":  "local/mca-sonar-gate",
		"ci-tools":    "local/mca-ci-tools",
		"repair-node": "local/mca-worker-repair",
		"ui-runner":   "local/mca-worker-ui",
	}
	if len(goImageSpecs) != len(wantRoles) {
		t.Fatalf("attendu %d specs Go, obtenu %d", len(wantRoles), len(goImageSpecs))
	}

	forbiddenTokens := []string{
		"local/mca-repair-node",
		"local/mca-ui-runner",
		"BASE_IMAGE",
		".py",
		".sh",
		".rb",
	}

	seen := map[string]bool{}
	for _, spec := range goImageSpecs {
		seen[spec.Role] = true
		wantRepo, ok := wantRoles[spec.Role]
		if !ok {
			t.Fatalf("rôle inattendu : %s", spec.Role)
		}
		if spec.Repo != wantRepo {
			t.Errorf("rôle %s : repo=%q, attendu %q", spec.Role, spec.Repo, wantRepo)
		}
		dfPath := filepath.Join(root, filepath.FromSlash(spec.DockerfileRel))
		raw, err := os.ReadFile(dfPath)
		if err != nil {
			t.Fatalf("Dockerfile manquant pour %s (%s) : %v", spec.Role, dfPath, err)
		}
		text := string(raw)
		for _, tok := range forbiddenTokens {
			if strings.Contains(text, tok) {
				t.Errorf("%s contient une référence interdite %q :\n%s", spec.DockerfileRel, tok, text)
			}
		}
		for _, b := range spec.Binaries {
			if !strings.Contains(text, "COPY "+b+" /usr/local/bin/"+b) {
				t.Errorf("%s ne copie pas le binaire Go %s", spec.DockerfileRel, b)
			}
		}
		for _, ef := range spec.ExtraFiles {
			for _, ext := range []string{".py", ".sh", ".rb"} {
				if strings.HasSuffix(ef.SrcRel, ext) || strings.HasSuffix(ef.DstRel, ext) {
					t.Errorf("ExtraFile script interdit pour %s : %+v", spec.Role, ef)
				}
			}
			srcPath := filepath.Join(root, filepath.FromSlash(ef.SrcRel))
			if _, err := os.Stat(srcPath); err != nil {
				t.Errorf("ExtraFile introuvable pour %s (%s) : %v", spec.Role, srcPath, err)
			}
		}
	}
	for role := range wantRoles {
		if !seen[role] {
			t.Errorf("rôle manquant dans goImageSpecs : %s", role)
		}
	}
}

func TestPrepareGoImageContextPurgedOfScripts(t *testing.T) {
	realRoot, err := repoRoot()
	if err != nil {
		t.Fatalf("repoRoot: %v", err)
	}

	purgedRoot := t.TempDir()
	// Copie uniquement les Dockerfiles Go et les fichiers tiers non-scripts (zéro .py/.sh/.rb).
	copyRel := func(rel string) {
		t.Helper()
		src := filepath.Join(realRoot, filepath.FromSlash(rel))
		dst := filepath.Join(purgedRoot, filepath.FromSlash(rel))
		if err := copyFileMode(src, dst, 0o644); err != nil {
			t.Fatalf("copie %s : %v", rel, err)
		}
	}
	for _, spec := range goImageSpecs {
		copyRel(spec.DockerfileRel)
		for _, ef := range spec.ExtraFiles {
			copyRel(ef.SrcRel)
		}
	}

	// Vérifier que purgedRoot ne contient aucun .py/.sh/.rb.
	err = filepath.WalkDir(purgedRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !d.IsDir() {
			for _, ext := range []string{".py", ".sh", ".rb"} {
				if strings.HasSuffix(path, ext) {
					t.Fatalf("script interdit présent dans le dossier purgé : %s", path)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	// Binaires ELF linux/arm64 synthétiques dans binDir.
	binDir := filepath.Join(purgedRoot, ".local", "bin", "mca", "linux-arm64")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	elfData := minimalELF64(0xB7) // EM_AARCH64
	for _, spec := range goImageSpecs {
		for _, b := range spec.Binaries {
			if err := os.WriteFile(filepath.Join(binDir, b), elfData, 0o755); err != nil {
				t.Fatal(err)
			}
		}
	}

	for _, spec := range goImageSpecs {
		ctxDir, hash1, ref1, err := prepareGoImageContext(purgedRoot, binDir, spec)
		if err != nil {
			t.Fatalf("prepareGoImageContext(%s) : %v", spec.Role, err)
		}
		defer func(d string) { _ = os.RemoveAll(d) }(ctxDir)

		if len(hash1) != 16 {
			t.Errorf("%s : longueur hash=%d, attendu 16 (%q)", spec.Role, len(hash1), hash1)
		}
		if ref1 != spec.Repo+":src-"+hash1 {
			t.Errorf("%s : ref=%q, attendu %q", spec.Role, ref1, spec.Repo+":src-"+hash1)
		}

		// Tous les binaires et ExtraFiles doivent être présents dans ctxDir, et aucun .py/.sh/.rb.
		for _, b := range spec.Binaries {
			if _, err := os.Stat(filepath.Join(ctxDir, b)); err != nil {
				t.Errorf("%s : binaire %s manquant dans le contexte : %v", spec.Role, b, err)
			}
		}
		for _, ef := range spec.ExtraFiles {
			if _, err := os.Stat(filepath.Join(ctxDir, filepath.FromSlash(ef.DstRel))); err != nil {
				t.Errorf("%s : extra %s manquant dans le contexte : %v", spec.Role, ef.DstRel, err)
			}
		}
		walkErr := filepath.WalkDir(ctxDir, func(path string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if !d.IsDir() {
				for _, ext := range []string{".py", ".sh", ".rb"} {
					if strings.HasSuffix(path, ext) {
						t.Errorf("%s : script interdit dans ctxDir : %s", spec.Role, path)
					}
				}
			}
			return nil
		})
		if walkErr != nil {
			t.Fatal(walkErr)
		}

		// Déterminisme : second appel identique -> même hash.
		ctxDir2, hash2, _, err := prepareGoImageContext(purgedRoot, binDir, spec)
		if err != nil {
			t.Fatalf("prepareGoImageContext #2 (%s) : %v", spec.Role, err)
		}
		_ = os.RemoveAll(ctxDir2)
		if hash2 != hash1 {
			t.Errorf("%s : empreinte non déterministe (%s != %s)", spec.Role, hash1, hash2)
		}
	}

	// Modifier un ExtraFile doit faire changer l'empreinte de repair-node.
	var repairSpec goImageSpec
	for _, s := range goImageSpecs {
		if s.Role == "repair-node" {
			repairSpec = s
			break
		}
	}
	ctxBefore, hashBefore, _, err := prepareGoImageContext(purgedRoot, binDir, repairSpec)
	if err != nil {
		t.Fatal(err)
	}
	_ = os.RemoveAll(ctxBefore)

	pipPath := filepath.Join(purgedRoot, "code", "images", "locks", "repair-node.pip.txt")
	origPip, err := os.ReadFile(pipPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pipPath, append(origPip, []byte("\n# extra-change\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	ctxAfter, hashAfter, _, err := prepareGoImageContext(purgedRoot, binDir, repairSpec)
	if err != nil {
		t.Fatal(err)
	}
	_ = os.RemoveAll(ctxAfter)
	if hashAfter == hashBefore {
		t.Fatalf("la modification de repair-node.pip.txt n'a pas changé l'empreinte (%s)", hashAfter)
	}
}
