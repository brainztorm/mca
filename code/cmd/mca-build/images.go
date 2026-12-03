package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

const openHandsSDKVersion = "1.53.0"

type extraContextFile struct {
	SrcRel string
	DstRel string
}

type goImageSpec struct {
	Role          string
	Repo          string
	DockerfileRel string
	Binaries      []string
	ExtraFiles    []extraContextFile
	BuildArgs     []string
}

var goImageSpecs = []goImageSpec{
	{
		Role:          "controller",
		Repo:          "local/mca-controller",
		DockerfileRel: "code/cmd/mca-controller/Dockerfile",
		Binaries:      []string{"mca-controller", "mca-netpol-gate", "mca-sonar-gate"},
	},
	{
		Role:          "restore",
		Repo:          "local/mca-restore",
		DockerfileRel: "code/cmd/mca-restore/Dockerfile",
		Binaries:      []string{"mca-restore"},
	},
	{
		Role:          "renovate",
		Repo:          "local/mca-renovate",
		DockerfileRel: "code/cmd/mca-osv-refresh/Dockerfile",
		Binaries:      []string{"mca-osv-refresh"},
	},
	{
		Role:          "sonar-gate",
		Repo:          "local/mca-sonar-gate",
		DockerfileRel: "code/cmd/mca-sonar-gate/Dockerfile",
		Binaries:      []string{"mca-sonar-gate"},
	},
	{
		Role:          "ci-tools",
		Repo:          "local/mca-ci-tools",
		DockerfileRel: "code/cmd/mca-ci-step/Dockerfile",
		Binaries:      []string{"mca-ci-step"},
	},
	{
		Role:          "repair-node",
		Repo:          "local/mca-worker-repair",
		DockerfileRel: "code/cmd/mca-worker-repair/Dockerfile",
		Binaries:      []string{"mca-worker-repair", "mca-llm-preflight", "mca-netpol-gate"},
		ExtraFiles: []extraContextFile{
			{SrcRel: "code/images/locks/repair-node.pip.txt", DstRel: "repair-node.pip.txt"},
		},
		BuildArgs: []string{"OPENHANDS_SDK_VER=" + openHandsSDKVersion},
	},
	{
		Role:          "ui-runner",
		Repo:          "local/mca-worker-ui",
		DockerfileRel: "code/cmd/mca-worker-ui/Dockerfile",
		Binaries:      []string{"mca-worker-ui", "mca-worker-repair", "mca-ui-test", "mca-llm-preflight", "mca-netpol-gate"},
		ExtraFiles: []extraContextFile{
			{SrcRel: "code/images/locks/ui-runner.pip.txt", DstRel: "ui-runner.pip.txt"},
			{SrcRel: "code/images/mcp/package.json", DstRel: "mcp/package.json"},
			{SrcRel: "code/images/mcp/package-lock.json", DstRel: "mcp/package-lock.json"},
			{SrcRel: "code/images/playwright-test/package.json", DstRel: "playwright-test/package.json"},
			{SrcRel: "code/images/playwright-test/package-lock.json", DstRel: "playwright-test/package-lock.json"},
			{SrcRel: "code/images/mca-browser-check.js", DstRel: "mca-browser-check.js"},
		},
		BuildArgs: []string{"OPENHANDS_SDK_VER=" + openHandsSDKVersion},
	},
}

func findContainerCLI() (string, error) {
	if p, err := exec.LookPath("container"); err == nil {
		return p, nil
	}
	if _, err := os.Stat("/opt/homebrew/bin/container"); err == nil {
		return "/opt/homebrew/bin/container", nil
	}
	return "", fmt.Errorf("outil Apple `container` introuvable dans PATH ni /opt/homebrew/bin/container")
}

func copyFileMode(src, dst string, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// prepareGoImageContext assemble un contexte de build temporaire autonome pour spec
// (binaires ELF linux/arm64 + fichiers tiers non-scripts déclarés dans ExtraFiles)
// et calcule l'empreinte `src-<16hex>` associée.
func prepareGoImageContext(root, binDir string, spec goImageSpec) (ctxDir, hash, ref string, err error) {
	dfPath := filepath.Join(root, filepath.FromSlash(spec.DockerfileRel))
	dfBytes, err := os.ReadFile(dfPath)
	if err != nil {
		return "", "", "", fmt.Errorf("lecture %s : %w", dfPath, err)
	}

	ctxDir, err = os.MkdirTemp("", "mca-img-"+spec.Role+"-*")
	if err != nil {
		return "", "", "", err
	}
	cleanup := func(e error) (string, string, string, error) {
		_ = os.RemoveAll(ctxDir)
		return "", "", "", e
	}

	h := sha256.New()
	_, _ = h.Write(dfBytes)
	_, _ = h.Write([]byte("\n"))

	sortedArgs := append([]string(nil), spec.BuildArgs...)
	sort.Strings(sortedArgs)
	for _, ba := range sortedArgs {
		_, _ = h.Write([]byte("arg:" + ba + "\n"))
	}

	for _, b := range spec.Binaries {
		src := filepath.Join(binDir, b)
		sum, err := checkFormat(src, "linux", "arm64")
		if err != nil {
			return cleanup(fmt.Errorf("image %s : binaire %s invalide : %w", spec.Role, b, err))
		}
		_, _ = h.Write([]byte("bin:" + b + ":" + sum + "\n"))
		if err := copyFileMode(src, filepath.Join(ctxDir, b), 0o755); err != nil {
			return cleanup(err)
		}
	}

	for _, ef := range spec.ExtraFiles {
		src := filepath.Join(root, filepath.FromSlash(ef.SrcRel))
		raw, err := os.ReadFile(src)
		if err != nil {
			return cleanup(fmt.Errorf("image %s : fichier contexte %s absent : %w", spec.Role, ef.SrcRel, err))
		}
		sum := sha256.Sum256(raw)
		_, _ = h.Write([]byte("extra:" + ef.DstRel + ":" + hex.EncodeToString(sum[:]) + "\n"))
		dst := filepath.Join(ctxDir, filepath.FromSlash(ef.DstRel))
		if err := copyFileMode(src, dst, 0o644); err != nil {
			return cleanup(err)
		}
	}

	hash = hex.EncodeToString(h.Sum(nil))[:16]
	ref = fmt.Sprintf("%s:src-%s", spec.Repo, hash)
	return ctxDir, hash, ref, nil
}

func buildGoImages(root, outRoot, rolesFilter string) error {
	cli, err := findContainerCLI()
	if err != nil {
		return err
	}
	binDir := filepath.Join(outRoot, "linux-arm64")
	want := map[string]bool{}
	if strings.TrimSpace(rolesFilter) != "" {
		known := make(map[string]bool, len(goImageSpecs))
		for _, spec := range goImageSpecs {
			known[spec.Role] = true
		}
		for _, r := range strings.Split(rolesFilter, ",") {
			if r = strings.TrimSpace(r); r != "" {
				if !known[r] {
					return fmt.Errorf("rôle d'image inconnu : %q", r)
				}
				want[r] = true
			}
		}
	}
	for _, spec := range goImageSpecs {
		if len(want) > 0 && !want[spec.Role] {
			continue
		}
		ctxDir, hash, ref, err := prepareGoImageContext(root, binDir, spec)
		if err != nil {
			return err
		}
		dfPath := filepath.Join(root, filepath.FromSlash(spec.DockerfileRel))
		args := []string{
			"build", "--platform", "linux/arm64", "--progress", "plain",
			"--label", "org.mca.src-hash=" + hash,
			"-t", ref,
			"-f", dfPath,
		}
		for _, ba := range spec.BuildArgs {
			args = append(args, "--build-arg", ba)
		}
		args = append(args, ctxDir)
		fmt.Printf("build %-12s -> %s\n", spec.Role, ref)
		cmd := exec.Command(cli, args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		err = cmd.Run()
		_ = os.RemoveAll(ctxDir)
		if err != nil {
			return fmt.Errorf("container build %s : %w", ref, err)
		}
		refFile := filepath.Join(outRoot, spec.Role+"-image.ref")
		if err := os.WriteFile(refFile, []byte(ref+"\n"), 0o644); err != nil {
			return fmt.Errorf("écriture %s : %w", refFile, err)
		}
		fmt.Printf("ok    %-12s -> %s (%s)\n", spec.Role, ref, refFile)
	}
	return nil
}
