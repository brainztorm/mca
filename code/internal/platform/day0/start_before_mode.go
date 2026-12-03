package day0

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

var startReasons = map[Mode]string{
	ModeInstall: "installation ou mise à jour", ModeFinalize: "--finalize", ModeResume: "--resume-project",
	ModeReconcile: "--reconcile-projects / --add-project", ModeRenovatePreflight: "--renovate-preflight",
	ModeReload: "--reload-controller", ModeReinstall: "--reinstall-infra-repo", ModeTrim: "--trim-nodes",
	ModeVerify: "--verify",
}

func ensureDay0Running(ctx context.Context, cfg *Config, r Runner, mode Mode, stdin io.Reader, stdout, stderr io.Writer) error {
	reason, applies := startReasons[mode]
	if !applies || cfg.Env["MCA_DEMARRAGE_EN_COURS"] == "1" || mode == ModeInstall && cfg.RecreateCluster {
		return nil
	}
	return ensurePlatformRunningForReason(ctx, cfg, r, mode, reason, stdin, stdout, stderr)
}

func ensurePlatformRunningForReason(ctx context.Context, cfg *Config, r Runner, mode Mode, reason string, stdin io.Reader, stdout, stderr io.Writer) error {
	if cfg.Env["MCA_DEMARRAGE_EN_COURS"] == "1" {
		return nil
	}
	if err := NormalizeContext(ctx, cfg, r); err != nil {
		return err
	}
	if !HasContext(ctx, cfg, r) {
		if mode == ModeInstall {
			return nil
		}
		return fmt.Errorf("aucun cluster : installer d'abord (contexte %s introuvable)", cfg.KubeContext)
	}
	if mode == ModeInstall && cfg.Platform == PlatformMacOSKiac {
		list, _, err := r.Run(ctx, "kiac", "get", "clusters")
		if err == nil && !slices.ContainsFunc(strings.Split(list, "\n"), func(line string) bool { f := strings.Fields(line); return len(f) > 0 && f[0] == cfg.ClusterName }) {
			return nil
		}
	}
	var state struct {
		Stopped    bool `json:"arretee"`
		Incomplete bool `json:"demarrage_inacheve"`
		Seconds    int  `json:"duree_demarrage_s"`
	}
	raw, _ := os.ReadFile(cfg.StateFile)
	_ = json.Unmarshal(raw, &state)
	if !state.Stopped && !state.Incomplete && day0ClusterRunning(ctx, cfg, r) {
		return nil
	}
	if cfg.Env["MCA_SANS_DEMARRAGE"] == "1" {
		return fmt.Errorf("cluster injoignable : rien n'est démarré (« %s » abandonnée)", reason)
	}
	duration := "5 à 8 min"
	if state.Seconds > 0 {
		duration = fmt.Sprintf("environ %d min (dernière fois : %d min %d s)", (state.Seconds+59)/60, state.Seconds/60, state.Seconds%60)
	}
	_, _ = fmt.Fprintf(stdout, "  cluster arrêté : je le démarre (durée : %s) — pour : %s\n", duration, reason)
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe = filepath.Join(filepath.Dir(exe), "mca-platform")
	platform := "mac-kiac"
	if cfg.Platform == PlatformLinuxK3s {
		platform = "linux-k3s"
	}
	args := []string{"MCA_PLATFORM_DIR=" + cfg.RootDir, "CLUSTER_NAME=" + cfg.ClusterName, "KUBE_CONTEXT=" + cfg.KubeContext, "MCA_STATE_FILE=" + cfg.StateFile, "MCA_DEMARRAGE_EN_COURS=1", exe, "platform", "--platform", platform, "start"}
	if stream, ok := r.(*ExecRunner); ok {
		cmd := exec.CommandContext(ctx, "env", args...)
		cmd.Dir = cfg.RootDir
		cmd.Env = stream.Env
		cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
		err = cmd.Run()
	} else {
		var out, errs string
		out, errs, err = r.RunStdin(ctx, stdin, "env", args...)
		_, _ = io.WriteString(stdout, out)
		_, _ = io.WriteString(stderr, errs)
	}
	if err == nil {
		return nil
	}
	if mode == ModeInstall {
		_, _ = fmt.Fprintf(stderr, "démarrage impossible : la commande « %s » continue sans (installation ou mise à jour)\n", reason)
		return nil
	}
	return fmt.Errorf("démarrage impossible : la commande « %s » n'a pas été lancée", reason)
}
func day0NodesReady(ctx context.Context, cfg *Config, r Runner) bool {
	if _, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("--request-timeout=5s", "get", "--raw", "/readyz")...); err != nil {
		return false
	}
	out, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("get", "nodes", "--no-headers")...)
	if err != nil || strings.TrimSpace(out) == "" {
		return false
	}
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 || f[1] != "Ready" {
			return false
		}
	}
	return true
}
func day0ClusterRunning(ctx context.Context, cfg *Config, r Runner) bool {
	if !day0NodesReady(ctx, cfg, r) {
		return false
	}
	for _, key := range []string{"replicas", "selfheal", "arretee_par"} {
		if stateConfigValue(ctx, cfg, r, "mca-plateforme-etat", key) != "" {
			return false
		}
	}
	return true
}
