package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func minimalELF64(machine uint16) []byte {
	buf := make([]byte, 64)
	copy(buf[0:4], []byte{0x7f, 'E', 'L', 'F'})
	buf[4] = 2                                         // ELFCLASS64
	buf[5] = 1                                         // ELFDATA2LSB
	buf[6] = 1                                         // EV_CURRENT
	binary.LittleEndian.PutUint16(buf[16:18], 2)       // ET_EXEC
	binary.LittleEndian.PutUint16(buf[18:20], machine) // EM_X86_64 or EM_AARCH64
	binary.LittleEndian.PutUint32(buf[20:24], 1)       // EV_CURRENT
	binary.LittleEndian.PutUint16(buf[52:54], 64)      // e_ehsize
	return buf
}

func TestRequiredCmdsMatchRepoCmdDir(t *testing.T) {
	root, err := repoRoot()
	if err != nil {
		t.Fatalf("repoRoot: %v", err)
	}
	cmds, err := listCmds(filepath.Join(root, "code", "cmd"), "")
	if err != nil {
		t.Fatalf("listCmds: %v", err)
	}
	if len(requiredCmds) != 15 {
		t.Fatalf("attendu 15 binaires dans requiredCmds, obtenu %d", len(requiredCmds))
	}
	if len(cmds) != len(requiredCmds) {
		t.Fatalf("code/cmd contient %d commandes (%v), attendu %d (%v)", len(cmds), cmds, len(requiredCmds), requiredCmds)
	}
}

func TestVerifyManifestRejectsMissingExecutableAndLine(t *testing.T) {
	outRoot := t.TempDir()
	targets := []string{"linux/arm64", "linux/amd64"}
	cmds := []string{"mca-build", "mca-check"}

	machines := map[string]uint16{
		"linux-arm64": 0xB7, // EM_AARCH64
		"linux-amd64": 0x3E, // EM_X86_64
	}
	var manifestLines []string
	for _, target := range targets {
		dirName := strings.ReplaceAll(target, "/", "-")
		dirPath := filepath.Join(outRoot, dirName)
		if err := os.MkdirAll(dirPath, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, c := range cmds {
			data := minimalELF64(machines[dirName])
			p := filepath.Join(dirPath, c)
			if err := os.WriteFile(p, data, 0o755); err != nil {
				t.Fatal(err)
			}
			sum := sha256.Sum256(data)
			manifestLines = append(manifestLines, hex.EncodeToString(sum[:])+"  "+dirName+"/"+c)
		}
	}

	manifest := filepath.Join(outRoot, "MANIFEST.sha256")
	if err := os.WriteFile(manifest, []byte(strings.Join(manifestLines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 1. Paquet intact -> OK
	if err := verifyManifest(outRoot, manifest, targets, cmds); err != nil {
		t.Fatalf("paquet intact devait passer : %v", err)
	}

	// 2. Exécutable retiré seul -> échec
	victim := "linux-amd64/mca-build"
	if err := os.Remove(filepath.Join(outRoot, victim)); err != nil {
		t.Fatal(err)
	}
	if err := verifyManifest(outRoot, manifest, targets, cmds); err == nil {
		t.Fatalf("exécutable retiré devait faire échouer verifyManifest")
	}

	// 3. Exécutable ET ligne retirés du manifeste -> échec en nommant la cible manquante
	var filtered []string
	for _, line := range manifestLines {
		if !strings.HasSuffix(line, "  "+victim) {
			filtered = append(filtered, line)
		}
	}
	if err := os.WriteFile(manifest, []byte(strings.Join(filtered, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := verifyManifest(outRoot, manifest, targets, cmds)
	if err == nil {
		t.Fatalf("exécutable et ligne retirés devait faire échouer verifyManifest")
	}
	if !strings.Contains(err.Error(), victim) {
		t.Fatalf("l'erreur doit nommer %q, obtenu : %v", victim, err)
	}
}

// fakeKit pose un kit valide (ELF minimaux + manifeste trié) et rend le contenu de chaque fichier.
func fakeKit(t *testing.T, outRoot string, targets, cmds []string) map[string][]byte {
	t.Helper()
	machines := map[string]uint16{"linux-arm64": 0xB7, "linux-amd64": 0x3E}
	files := map[string][]byte{}
	var lines []string
	for _, target := range targets {
		dirName := strings.ReplaceAll(target, "/", "-")
		if err := os.MkdirAll(filepath.Join(outRoot, dirName), 0o755); err != nil {
			t.Fatal(err)
		}
		for _, c := range cmds {
			data := append(minimalELF64(machines[dirName]), []byte("ancien "+dirName+"/"+c)...)
			if err := os.WriteFile(filepath.Join(outRoot, dirName, c), data, 0o755); err != nil {
				t.Fatal(err)
			}
			sum := sha256.Sum256(data)
			files[dirName+"/"+c] = data
			lines = append(lines, hex.EncodeToString(sum[:])+"  "+dirName+"/"+c)
		}
	}
	manifest := []byte(strings.Join(lines, "\n") + "\n")
	if err := os.WriteFile(filepath.Join(outRoot, "MANIFEST.sha256"), manifest, 0o644); err != nil {
		t.Fatal(err)
	}
	files["MANIFEST.sha256"] = manifest
	return files
}

// fakeCompile écrit un ELF minimal de la bonne machine, sauf pour la cible `failing` qui échoue.
func fakeCompile(failing string) compileFunc {
	machines := map[string]uint16{"arm64": 0xB7, "amd64": 0x3E}
	return func(job buildJob, out string) error {
		if job.rel() == failing {
			return errors.New("compilation en échec simulée")
		}
		return os.WriteFile(out, append(minimalELF64(machines[job.arch]), []byte("nouveau "+job.rel())...), 0o755)
	}
}

func assertNoStaging(t *testing.T, outRoot string) {
	t.Helper()
	entries, err := os.ReadDir(outRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), stagingPrefix) {
			t.Fatalf("dossier de préparation résiduel : %s", e.Name())
		}
	}
}

func TestBuildKitPartialFailureKeepsPreviousKitIntact(t *testing.T) {
	t.Parallel()
	outRoot := t.TempDir()
	targets := []string{"linux/arm64", "linux/amd64"}
	cmds := []string{"mca-build", "mca-check", "mca-tools"}
	before := fakeKit(t, outRoot, targets, cmds)

	var stdout bytes.Buffer
	err := kitBuilder{outRoot: outRoot, workers: 4, compile: fakeCompile("linux-amd64/mca-check"), rename: os.Rename, stdout: &stdout}.build(targets, cmds)
	if err == nil || !strings.Contains(err.Error(), "mca-check pour linux/amd64") {
		t.Fatalf("l'échec partiel doit nommer la cible en échec, obtenu : %v", err)
	}
	for rel, want := range before {
		got, readErr := os.ReadFile(filepath.Join(outRoot, rel))
		if readErr != nil {
			t.Fatal(readErr)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("%s modifié malgré l'échec partiel", rel)
		}
	}
	if err := verifyManifest(outRoot, filepath.Join(outRoot, "MANIFEST.sha256"), targets, cmds); err != nil {
		t.Fatalf("le kit antérieur doit rester valide : %v", err)
	}
	if strings.Contains(stdout.String(), "manifeste :") {
		t.Fatalf("aucune publication ne doit être annoncée : %s", stdout.String())
	}
	assertNoStaging(t, outRoot)
}

func TestBuildKitPublishesSortedManifestAndKeepsOtherTargets(t *testing.T) {
	t.Parallel()
	outRoot := t.TempDir()
	cmds := []string{"mca-build", "mca-check", "mca-tools"}
	before := fakeKit(t, outRoot, []string{"linux/arm64", "linux/amd64"}, cmds)

	// Fabrication partielle : une seule cible et deux commandes, dont une commande nouvelle.
	rebuilt := []string{"mca-tools", "mca-check", "mca-new"}
	builder := kitBuilder{outRoot: outRoot, workers: 2, compile: fakeCompile(""), rename: os.Rename, stdout: io.Discard}
	if err := builder.build([]string{"linux/amd64"}, rebuilt); err != nil {
		t.Fatal(err)
	}
	for rel, want := range before {
		if rel == "MANIFEST.sha256" {
			continue
		}
		got, err := os.ReadFile(filepath.Join(outRoot, rel))
		if err != nil {
			t.Fatal(err)
		}
		wasRebuilt := rel == "linux-amd64/mca-tools" || rel == "linux-amd64/mca-check"
		if wasRebuilt == bytes.Equal(got, want) {
			t.Fatalf("%s : reconstruit=%v, contenu inchangé=%v", rel, wasRebuilt, bytes.Equal(got, want))
		}
	}
	data, err := os.ReadFile(filepath.Join(outRoot, "MANIFEST.sha256"))
	if err != nil {
		t.Fatal(err)
	}
	var rels []string
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		_, rel, _ := strings.Cut(line, "  ")
		rels = append(rels, rel)
	}
	want := []string{
		"linux-amd64/mca-build", "linux-amd64/mca-check", "linux-amd64/mca-new", "linux-amd64/mca-tools",
		"linux-arm64/mca-build", "linux-arm64/mca-check", "linux-arm64/mca-tools",
	}
	if !slices.Equal(rels, want) {
		t.Fatalf("manifeste non trié ou incomplet : %v", rels)
	}
	all := append(slices.Clone(cmds), "mca-new")
	if err := verifyManifest(outRoot, filepath.Join(outRoot, "MANIFEST.sha256"), []string{"linux/amd64"}, all); err != nil {
		t.Fatal(err)
	}
	if err := verifyManifest(outRoot, filepath.Join(outRoot, "MANIFEST.sha256"), []string{"linux/arm64"}, cmds); err != nil {
		t.Fatal(err)
	}
	assertNoStaging(t, outRoot)
}

func TestBuildKitRejectsInvalidTargetBeforeCompiling(t *testing.T) {
	t.Parallel()
	outRoot := t.TempDir()
	called := false
	err := kitBuilder{outRoot: outRoot, workers: 2, rename: os.Rename, stdout: io.Discard, compile: func(buildJob, string) error {
		called = true
		return nil
	}}.build([]string{"linux/arm64", "linux"}, []string{"mca-build"})
	if err == nil || !strings.Contains(err.Error(), `cible invalide "linux"`) {
		t.Fatalf("cible invalide attendue, obtenu : %v", err)
	}
	if called {
		t.Fatal("aucune compilation ne doit démarrer avec une cible invalide")
	}
}

func TestBuildKitRollsBackWhenPublicationFails(t *testing.T) {
	t.Parallel()
	outRoot := t.TempDir()
	targets := []string{"linux/arm64"}
	cmds := []string{"mca-build", "mca-check"}
	before := fakeKit(t, outRoot, targets, cmds)
	// Les deux premiers binaires sont déjà remplacés quand la publication du dernier est refusée.
	err := kitBuilder{outRoot: outRoot, workers: 2, compile: fakeCompile(""), stdout: io.Discard, rename: func(from, to string) error {
		if to == filepath.Join(outRoot, "linux-arm64", "mca-zz") {
			return errors.New("renommage refusé simulé")
		}
		return os.Rename(from, to)
	}}.build(targets, append(slices.Clone(cmds), "mca-zz"))
	if err == nil || !strings.Contains(err.Error(), "renommage refusé simulé") {
		t.Fatalf("échec de publication attendu, obtenu : %v", err)
	}
	for rel, want := range before {
		got, readErr := os.ReadFile(filepath.Join(outRoot, rel))
		if readErr != nil {
			t.Fatal(readErr)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("%s non restauré après l'échec de publication", rel)
		}
	}
	if err := verifyManifest(outRoot, filepath.Join(outRoot, "MANIFEST.sha256"), targets, cmds); err != nil {
		t.Fatalf("le kit antérieur doit rester valide : %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(outRoot, "linux-arm64", "mca-zz")); !os.IsNotExist(statErr) {
		t.Fatalf("le binaire nouveau ne doit pas rester après l'échec : %v", statErr)
	}
	assertNoStaging(t, outRoot)
}

func TestBuildEnvKeepsExternalModuleCache(t *testing.T) {
	t.Parallel()
	get := func(env []string, key string) string {
		value := ""
		for _, kv := range env {
			if k, v, _ := strings.Cut(kv, "="); k == key {
				value = v // la dernière affectation l'emporte, comme pour os/exec
			}
		}
		return value
	}
	env := buildEnv([]string{"GOMODCACHE=/ext/mod", "GOPATH=/ext/gopath", "GOOS=plan9"}, "/racine", "linux", "amd64")
	for key, want := range map[string]string{
		"GOMODCACHE": "/ext/mod", "GOPATH": "/ext/gopath", "GOOS": "linux", "GOARCH": "amd64",
		"GOPROXY": "off", "GOTOOLCHAIN": "local", "CGO_ENABLED": "0", "GOFLAGS": "-mod=readonly",
	} {
		if got := get(env, key); got != want {
			t.Fatalf("%s = %q, attendu %q", key, got, want)
		}
	}
	env = buildEnv([]string{"GOMODCACHE=", "HOME=/h"}, "/racine", "darwin", "arm64")
	if got := get(env, "GOMODCACHE"); got != filepath.Join("/racine", ".local", "go-cache") {
		t.Fatalf("repli GOMODCACHE = %q", got)
	}
	if got := get(env, "GOPATH"); got != filepath.Join("/racine", ".local", "go-path") {
		t.Fatalf("repli GOPATH = %q", got)
	}
}
