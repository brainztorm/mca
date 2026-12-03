package day0

import (
	"context"
	"fmt"
	"go.yaml.in/yaml/v3"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func verifyMacInputs(ctx context.Context, cfg *Config, r Runner, out io.Writer) error {
	_, _ = fmt.Fprintln(out, "\n=== Vérification des entrées et des prérequis ===")
	for _, name := range strings.Fields("kiac container helm kubectl curl openssl shasum tar git base64") {
		if _, err := exec.LookPath(name); err != nil {
			return fmt.Errorf("'%s' n'est pas installé", name)
		}
	}
	if _, _, err := r.Run(ctx, "container", "system", "status"); err != nil {
		_, _ = fmt.Fprintln(out, "Services apple/container arrêtés, démarrage...")
		if _, _, err := r.Run(ctx, "container", "system", "start"); err != nil {
			return fmt.Errorf("apple/container ne démarre pas : %w", err)
		}
		if _, _, err := r.Run(ctx, "container", "system", "status"); err != nil {
			return fmt.Errorf("apple/container ne démarre pas : %w", err)
		}
	}
	raw, err := os.ReadFile(cfg.ProjectsConfigFile)
	if err != nil {
		return fmt.Errorf("PROJECTS_CONFIG_FILE introuvable : %w", err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("projects.yaml illisible : %w", err)
	}
	if info, err := os.Stat(cfg.ValuesFile); err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("%s introuvable (dépendance existante : Forgejo)", cfg.ValuesFile)
	}
	if err := validateInstallInputs(cfg); err != nil {
		return err
	}
	if cfg.EffectiveLLMAllowCIDR() == "" {
		return fmt.Errorf("fournissez OMLX_ALLOW_CIDR pour le nom d’hôte de %s (NetworkPolicy des workers)", cfg.EffectiveLLMBaseURL())
	}
	for _, key := range []string{"RENOVATE_INTERVAL_MINUTES", "OSV_DB_CHECK_MINUTES", "OSV_DB_ALERT_HOURS"} {
		if value, ok := cfg.Env[key]; ok {
			if _, err := strconv.Atoi(value); err != nil {
				return fmt.Errorf("%s invalide", key)
			}
		}
	}
	_, _ = fmt.Fprintln(out, "  ✔ Entrées valides, prérequis présents.")
	return nil
}
