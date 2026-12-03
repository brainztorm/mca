package day0

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type platformMode string

const (
	platformPaused     platformMode = "pause"
	platformProduction platformMode = "production"
)

func stateConfigValue(ctx context.Context, cfg *Config, r Runner, name, key string) string {
	value, _, _ := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "get", "configmap", name, "-o", "jsonpath={.data."+key+"}")...)
	return strings.TrimSpace(value)
}

func currentPlatformMode(ctx context.Context, cfg *Config, r Runner) platformMode {
	if value := stateConfigValue(ctx, cfg, r, "mca-plateforme-etat", "etat"); value != "" {
		return platformMode(value)
	}
	suspended, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "get", "cronjob", "renovate", "-o", "jsonpath={.spec.suspend}")...)
	names, _ := validatedProjectNames(ctx, cfg, r)
	if err != nil || len(names) == 0 {
		return platformPaused
	}
	if strings.TrimSpace(suspended) == "true" {
		return platformPaused
	}
	return platformProduction
}

func reapplyPause(ctx context.Context, cfg *Config, r Runner, stdout, stderr io.Writer) {
	mode := currentPlatformMode(ctx, cfg, r)
	if mode != platformPaused {
		health := pauseControllerHealth(ctx, cfg, r)
		if health.Paused {
			_, _ = fmt.Fprintf(stderr, "  ⚠ contrôleur en pause alors que l'état enregistré est « %s » : mca-platform platform production\n", mode)
		}
		return
	}
	const body = `{"action":"poser","par":"mca-platform platform pause"}`
	raw, reason, err := postControllerJSON(ctx, cfg, r, "/api/admin/platform-pause", []byte(body), 120)
	var resp struct {
		NonRetenus []string `json:"non_retenus"`
		Error      string   `json:"error"`
	}
	_ = json.Unmarshal([]byte(raw), &resp)
	if err != nil {
		health := pauseControllerHealth(ctx, cfg, r)
		if strings.Contains(resp.Error, "token Woodpecker non configuré") || health.WoodpeckerToken != nil && !*health.WoodpeckerToken {
			_, _ = fmt.Fprintln(stderr, "  ⚠ Pause du contrôleur posée à la fin de --finalize (le jeton Woodpecker n'est pas encore configuré)")
			return
		}
		detail := firstNonEmpty(resp.Error, strings.TrimSpace(reason), err.Error())
		_, _ = fmt.Fprintf(stderr, "  ⚠ Pause du contrôleur non posée (%s) : mca-platform platform pause\n", detail)
		return
	}
	if len(resp.NonRetenus) > 0 {
		_, _ = fmt.Fprintf(stderr, "  ⚠ Pause : dépôt(s) inconnu(s) de Woodpecker, non retenu(s) : %s\n", strings.Join(resp.NonRetenus, " "))
	}
	_, _ = fmt.Fprintln(stdout, "  ✔ Pause du contrôleur reposée : les pipelines des dépôts attendent une approbation, le contrôleur n'entreprend rien")
}

type controllerPauseHealth struct {
	Paused          bool  `json:"paused"`
	WoodpeckerToken *bool `json:"woodpecker_token"`
}

func pauseControllerHealth(ctx context.Context, cfg *Config, r Runner) controllerPauseHealth {
	raw, _, err := execControllerSh(ctx, cfg, r, `wget -q -O - http://127.0.0.1:8000/healthz`)
	var health controllerPauseHealth
	if err != nil || json.Unmarshal([]byte(raw), &health) != nil {
		return controllerPauseHealth{}
	}
	return health
}
