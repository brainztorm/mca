package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func minimalELF64(machine uint16) []byte {
	buf := make([]byte, 64)
	copy(buf[0:4], []byte{0x7f, 'E', 'L', 'F'})
	buf[4] = 2 // ELFCLASS64
	buf[5] = 1 // ELFDATA2LSB
	buf[6] = 1 // EV_CURRENT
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
