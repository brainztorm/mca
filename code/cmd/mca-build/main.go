// Commande mca-build : fabrique hors ligne les 15 exécutables Go de MCA pour les trois cibles.
//
// Elle compile en parallèle dans un dossier de préparation, puis publie sous .local/bin/mca/<os>-<arch>/ les exécutables
// et le manifeste d'empreintes SHA-256 seulement si toutes les cibles demandées ont réussi (un échec laisse le kit antérieur intact).
// Chaîne et modules viennent du cache local (GOMODCACHE et GOPATH déjà posés, sinon .local/go-cache et .local/go-path) :
// GOPROXY=off, GOTOOLCHAIN=local, CGO_ENABLED=0.
//
// Usage : go run ./cmd/mca-build [-targets darwin/arm64,linux/arm64,linux/amd64] [-cmds a,b] [-verify]
package main

import (
	"crypto/sha256"
	"debug/elf"
	"debug/macho"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var defaultTargets = []string{"darwin/arm64", "linux/arm64", "linux/amd64"}

// requiredCmds garantit que les 15 binaires Go de MCA figurent toujours dans la liste compilée par défaut.
var requiredCmds = []string{
	"mca-build",
	"mca-check",
	"mca-ci-step",
	"mca-console",
	"mca-controller",
	"mca-llm-preflight",
	"mca-netpol-gate",
	"mca-osv-refresh",
	"mca-platform",
	"mca-restore",
	"mca-sonar-gate",
	"mca-tools",
	"mca-ui-test",
	"mca-worker-repair",
	"mca-worker-ui",
}

func main() {
	targets := flag.String("targets", strings.Join(defaultTargets, ","), "cibles os/arch séparées par des virgules")
	only := flag.String("cmds", "", "commandes à fabriquer (défaut : toutes celles de cmd/)")
	verify := flag.Bool("verify", false, "ne fabrique rien : vérifie le manifeste et le format des exécutables existants")
	images := flag.Bool("images", false, "construit aussi les 7 images Go autonomes dans Apple container et écrit les fichiers *-image.ref")
	imagesOnly := flag.Bool("images-only", false, "construit uniquement les images Go depuis les binaires linux/arm64 déjà compilés")
	imageRoles := flag.String("image-roles", "", "rôles d'images à construire (défaut : controller,restore,renovate,sonar-gate,ci-tools,repair-node,ui-runner)")
	flag.Parse()

	root, err := repoRoot()
	fail(err)
	outRoot := filepath.Join(root, ".local", "bin", "mca")
	cmds, err := listCmds(filepath.Join(root, "code", "cmd"), *only)
	fail(err)
	manifest := filepath.Join(outRoot, "MANIFEST.sha256")

	if *verify {
		fail(verifyManifest(outRoot, manifest, strings.Split(*targets, ","), cmds))
		return
	}
	if *imagesOnly {
		fail(buildGoImages(root, outRoot, *imageRoles))
		return
	}
	builder := kitBuilder{outRoot: outRoot, workers: buildWorkers(), compile: goCompile(root), rename: os.Rename, stdout: os.Stdout}
	fail(builder.build(strings.Split(*targets, ","), cmds))
	if *images {
		fail(buildGoImages(root, outRoot, *imageRoles))
	}
}

func repoRoot() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for d := wd; d != "/"; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "code", "go.mod")); err == nil {
			return d, nil
		}
	}
	return "", fmt.Errorf("racine du projet introuvable depuis %s (code/go.mod absent)", wd)
}

func listCmds(dir, only string) ([]string, error) {
	if only != "" {
		return strings.Split(only, ","), nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			seen[e.Name()] = true
			out = append(out, e.Name())
		}
	}
	for _, req := range requiredCmds {
		if !seen[req] {
			return nil, fmt.Errorf("commande requise absente de %s : %s", dir, req)
		}
	}
	sort.Strings(out)
	return out, nil
}

// checkFormat vérifie le format réel de l'exécutable (Mach-O arm64, ELF aarch64 ou x86-64) et rend son SHA-256.
func checkFormat(path, osName, arch string) (string, error) {
	switch osName {
	case "darwin":
		f, err := macho.Open(path)
		if err != nil {
			return "", fmt.Errorf("%s n'est pas un Mach-O : %w", path, err)
		}
		defer func() { _ = f.Close() }()
		if f.Cpu != macho.CpuArm64 || arch != "arm64" {
			return "", fmt.Errorf("%s : processeur Mach-O %v inattendu", path, f.Cpu)
		}
	case "linux":
		f, err := elf.Open(path)
		if err != nil {
			return "", fmt.Errorf("%s n'est pas un ELF : %w", path, err)
		}
		defer func() { _ = f.Close() }()
		want := map[string]elf.Machine{"arm64": elf.EM_AARCH64, "amd64": elf.EM_X86_64}[arch]
		if f.Machine != want {
			return "", fmt.Errorf("%s : machine ELF %v au lieu de %v", path, f.Machine, want)
		}
		if f.Section(".interp") != nil {
			return "", fmt.Errorf("%s : lié dynamiquement (CGO_ENABLED=0 attendu, exécutable statique)", path)
		}
	default:
		return "", fmt.Errorf("système %q non géré", osName)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func verifyManifest(outRoot, manifest string, targets, cmds []string) error {
	var expected []string
	for _, target := range targets {
		osName, arch, ok := strings.Cut(strings.TrimSpace(target), "/")
		if !ok || osName == "" || arch == "" {
			return fmt.Errorf("cible invalide %q (attendu os/arch)", target)
		}
		for _, c := range cmds {
			expected = append(expected, osName+"-"+arch+"/"+c)
		}
	}
	sort.Strings(expected)

	data, err := os.ReadFile(manifest)
	if err != nil {
		return fmt.Errorf("manifeste absent : %w", err)
	}
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return fmt.Errorf("manifeste vide : %s", manifest)
	}
	seen := make(map[string]bool)
	n := 0
	for _, line := range strings.Split(trimmed, "\n") {
		sum, rel, ok := strings.Cut(line, "  ")
		if !ok {
			return fmt.Errorf("ligne illisible : %q", line)
		}
		if seen[rel] {
			return fmt.Errorf("entrée en double dans le manifeste : %s", rel)
		}
		seen[rel] = true
		dirArch, _, _ := strings.Cut(rel, "/")
		osName, arch, _ := strings.Cut(dirArch, "-")
		got, err := checkFormat(filepath.Join(outRoot, rel), osName, arch)
		if err != nil {
			return err
		}
		if got != sum {
			return fmt.Errorf("%s : empreinte %s ≠ manifeste %s", rel, got[:12], sum[:12])
		}
		n++
	}
	var missing []string
	for _, rel := range expected {
		if !seen[rel] {
			missing = append(missing, rel)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("exécutable(s) manquant(s) dans le manifeste : %s", strings.Join(missing, ", "))
	}
	fmt.Printf("manifeste vérifié : %d exécutables\n", n)
	return nil
}

func fail(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "mca-build :", err)
		os.Exit(1)
	}
}
