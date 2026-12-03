package day0

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var dnsLabelRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

func isValidDNSLabel(s string) bool {
	return len(s) <= 63 && dnsLabelRe.MatchString(s)
}

func isValidIPv4(s string) bool {
	ip := net.ParseIP(strings.TrimSpace(s))
	return ip != nil && ip.To4() != nil
}

func isValidEndpoint(s string) bool {
	s = strings.TrimSpace(s)
	if isValidIPv4(s) {
		return true
	}
	host, portStr, err := net.SplitHostPort(s)
	if err != nil || !isValidIPv4(host) {
		return false
	}
	port, err := strconv.Atoi(portStr)
	return err == nil && port >= 1 && port <= 65535
}

func infraRepoURL(cfg *Config) string {
	return fmt.Sprintf("http://%s/%s/infra-gitops.git", cfg.ForgejoHost, cfg.AdminUser)
}

func shortSHA(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}

// InfraSyncReport résume la synchronisation Argo CD du dépôt d'infra mono-plateforme.
type InfraSyncReport struct {
	Verdict string
	MainSHA string
	Issues  []string
}

func infraRefresh(ctx context.Context, cfg *Config, r Runner) {
	for _, app := range []string{"mca-root", "mca-services"} {
		_, _, _ = r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "argocd", "annotate", "application", app,
			"argocd.argoproj.io/refresh=hard", "--overwrite")...)
	}
}

func readInfraMainSHA(ctx context.Context, cfg *Config, r Runner) (string, error) {
	addr := ResolveTraefikLBIP(ctx, cfg, r)
	if !isValidEndpoint(addr) {
		return "", fmt.Errorf("adresse de la passerelle illisible")
	}
	endpoint := fmt.Sprintf("http://%s/api/v1/repos/%s/infra-gitops/branches/main", addr, url.PathEscape(cfg.AdminUser))
	out, _, err := r.Run(ctx, "curl", "-sS", "-f", "-m", "10", "-H", "Host: "+cfg.ForgejoHost, endpoint)
	if err != nil {
		return "", fmt.Errorf("branche main du dépôt d'infra illisible : %w", err)
	}
	var branch struct {
		Commit struct {
			ID string `json:"id"`
		} `json:"commit"`
	}
	if err := json.Unmarshal([]byte(out), &branch); err != nil || strings.TrimSpace(branch.Commit.ID) == "" {
		return "", fmt.Errorf("commit main du dépôt d'infra illisible")
	}
	return strings.TrimSpace(branch.Commit.ID), nil
}

func expectedInfraApps(cfg *Config) []string {
	if raw := strings.TrimSpace(cfg.Env["INFRA_APPS"]); raw != "" {
		return strings.Fields(raw)
	}
	return cfg.InfraApps
}

func collectInfraSync(ctx context.Context, cfg *Config, r Runner) (*InfraSyncReport, error) {
	rep := &InfraSyncReport{Verdict: "ÉCART"}
	mainSHA, mainErr := readInfraMainSHA(ctx, cfg, r)
	if mainErr != nil {
		rep.Issues = append(rep.Issues, mainErr.Error())
	} else {
		rep.MainSHA = mainSHA
	}
	raw, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "argocd", "get", "applications", "-o", "json")...)
	if err != nil {
		return nil, fmt.Errorf("lecture des Applications Argo CD impossible : %w", err)
	}
	var list struct {
		Items []struct {
			Metadata struct {
				Name string `json:"name"`
			} `json:"metadata"`
			Spec struct {
				Source struct {
					RepoURL string `json:"repoURL"`
				} `json:"source"`
			} `json:"spec"`
			Status struct {
				Sync struct {
					Status   string `json:"status"`
					Revision string `json:"revision"`
				} `json:"sync"`
				Health struct {
					Status string `json:"status"`
				} `json:"health"`
				OperationState *struct {
					Phase string `json:"phase"`
				} `json:"operationState"`
			} `json:"status"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return nil, fmt.Errorf("JSON Argo CD illisible : %w", err)
	}
	byName := make(map[string]int, len(list.Items))
	for i, it := range list.Items {
		byName[it.Metadata.Name] = i
	}
	for _, appName := range expectedInfraApps(cfg) {
		idx, ok := byName[appName]
		if !ok {
			rep.Issues = append(rep.Issues, fmt.Sprintf("application %s absente", appName))
			continue
		}
		app := list.Items[idx]
		if app.Status.Sync.Status != "Synced" {
			rep.Issues = append(rep.Issues, fmt.Sprintf("%s non synchronisée (%s)", appName, firstNonEmpty(app.Status.Sync.Status, "inconnu")))
		}
		if app.Status.Health.Status != "Healthy" {
			rep.Issues = append(rep.Issues, fmt.Sprintf("%s non saine (%s)", appName, firstNonEmpty(app.Status.Health.Status, "inconnu")))
		}
		if app.Status.OperationState != nil && (app.Status.OperationState.Phase == "Failed" || app.Status.OperationState.Phase == "Error") {
			rep.Issues = append(rep.Issues, fmt.Sprintf("%s dernière opération %s", appName, app.Status.OperationState.Phase))
		}
		if mainSHA != "" && (appName == "mca-root" || strings.HasSuffix(app.Spec.Source.RepoURL, "/infra-gitops.git")) {
			if rev := strings.TrimSpace(app.Status.Sync.Revision); rev != "" && rev != mainSHA {
				rep.Issues = append(rep.Issues, fmt.Sprintf("%s sur %s (attendu %s)", appName, shortSHA(rev), shortSHA(mainSHA)))
			}
		}
	}
	if len(rep.Issues) == 0 {
		rep.Verdict = "À JOUR"
	} else if mainErr == nil {
		rep.Verdict = "EN RETARD"
	}
	return rep, nil
}
