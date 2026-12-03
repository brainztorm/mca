package day0

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/yamlcompat"
)

// LoadProjectsMinimal lit uniquement les noms et dépôts déclarés dans projects.yaml
// sans exiger la validation complète de chaque bloc de contrat (parité `yaml2json` + `jq`).
func LoadProjectsMinimal(path string) ([]Project, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("PROJECTS_CONFIG_FILE introuvable : %s (%w)", path, err)
	}
	encoded, err := yamlcompat.ToJSONBytes(raw)
	if err != nil {
		return nil, fmt.Errorf("projects.yaml illisible : %w", err)
	}
	var pf struct {
		Projects []Project `json:"projects"`
	}
	if err := json.Unmarshal(encoded, &pf); err != nil {
		return nil, fmt.Errorf("projects.yaml illisible : %w", err)
	}
	if pf.Projects == nil {
		return nil, fmt.Errorf("projects.yaml : liste projects absente")
	}
	return pf.Projects, nil
}

// ProtectInfraRepo applique la protection de branche main sur `<admin>/infra-gitops` (parité `infra_repo_protect`).
func ProtectInfraRepo(ctx context.Context, cfg *Config, r Runner) error {
	return setBranchProtection(ctx, cfg, r, cfg.AdminUser+"/infra-gitops", branchProtectionRule{
		BranchName:              "main",
		RuleName:                "main",
		EnablePush:              false,
		EnableMergeWhitelist:    true,
		MergeWhitelistUsernames: []string{cfg.AdminUser},
		EnableStatusCheck:       true,
		StatusCheckContexts:     []string{cfg.InfraCheckContext},
		RequiredApprovals:       0,
		ApplyToAdmins:           true,
	})
}

// ProtectAppsGitOpsRepo ajoute le contrôleur en collaborateur et protège `apps-gitops/main` (parité `setup_apps_gitops_protection`).
func ProtectAppsGitOpsRepo(ctx context.Context, cfg *Config, r Runner) error {
	if err := addForgejoCollaborator(ctx, cfg, r, cfg.AdminUser+"/apps-gitops", cfg.ControllerUser); err != nil {
		return err
	}
	return setBranchProtection(ctx, cfg, r, cfg.AdminUser+"/apps-gitops", branchProtectionRule{
		BranchName:             "main",
		RuleName:               "main",
		EnablePush:             true,
		EnablePushWhitelist:    true,
		PushWhitelistUsernames: []string{cfg.ControllerUser},
		ApplyToAdmins:          true,
	})
}

// EnsurePlatformValuesAccess attribue et confirme l'accès lecture du contrôleur sur `<admin>/<PLATFORM_VALUES_REPO>`.
func EnsurePlatformValuesAccess(ctx context.Context, cfg *Config, r Runner) error {
	repoPath := "/repos/" + url.PathEscape(cfg.AdminUser) + "/" + url.PathEscape(cfg.PlatformValuesRepo)
	return ensurePlatformValuesReader(ctx, cfg, r, repoPath)
}

// ActivateWoodpeckerRepoAndVerifyWebhook active un dépôt dans Woodpecker et vérifie son webhook Forgejo.
func ActivateWoodpeckerRepoAndVerifyWebhook(ctx context.Context, cfg *Config, r Runner, token, repoFullName string) error {
	if err := activateWoodpeckerRepo(ctx, cfg, r, token, repoFullName); err != nil {
		return err
	}
	return verifyWebhook(ctx, cfg, r, repoFullName)
}

// ApplyRootApplicationAndWaitInfra réapplique `mca-root`, force le rafraîchissement et attend Argo CD À JOUR.
func ApplyRootApplicationAndWaitInfra(ctx context.Context, cfg *Config, r Runner, timeoutSec int) error {
	urlStr := infraRepoURL(cfg)
	manifest, err := RenderRootApplication(cfg, urlStr)
	if err != nil {
		return fmt.Errorf("rendu mca-root : %w", err)
	}
	if _, serr, err := r.RunStdin(ctx, strings.NewReader(manifest), "kubectl", cfg.KubectlArgs("apply", "-f", "-")...); err != nil {
		return fmt.Errorf("application mca-root : %w (%s)", err, strings.TrimSpace(serr))
	}
	infraRefresh(ctx, cfg, r)
	if timeoutSec <= 0 {
		timeoutSec = 900
	}
	interval, _ := pollStepConfig(cfg, 10*time.Second)
	deadline := time.Now().Add(time.Duration(timeoutSec) * time.Second)
	for {
		rep, err := collectInfraSync(ctx, cfg, r)
		if err == nil && rep.Verdict == "À JOUR" {
			return nil
		}
		if !time.Now().Before(deadline) {
			return fmt.Errorf("l'infrastructure GitOps n'est pas À JOUR après la recréation du dépôt d'infra (mca-platform day0 --verify)")
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		}
	}
}

// ApplyLocalContractBestEffort aligne le contrat local sans bloquer si la source publiée est injoignable.
func ApplyLocalContractBestEffort(ctx context.Context, cfg *Config, r Runner, projectsFile string, restart bool, stdout, stderr io.Writer) error {
	raw, err := os.ReadFile(projectsFile)
	if err != nil {
		return err
	}
	addr := ResolveTraefikLBIP(ctx, cfg, r)
	if !isValidEndpoint(addr) {
		_, _ = fmt.Fprintln(stderr, "  ⚠ contrat publié illisible (source injoignable ?) : le contrat du cluster n'est pas touché")
		return nil
	}
	ref := firstNonEmpty(cfg.InfraRevision, "main")
	endpoint := fmt.Sprintf("http://%s/api/v1/repos/%s/infra-gitops/raw/mca/services/files/projects.yaml?ref=%s", addr, url.PathEscape(cfg.AdminUser), url.QueryEscape(ref))
	published, _, err := r.Run(ctx, "curl", "-sS", "-f", "-m", "10", "-H", "Host: "+cfg.ForgejoHost, endpoint)
	if err != nil || strings.TrimSpace(published) == "" {
		_, _ = fmt.Fprintln(stderr, "  ⚠ contrat publié illisible (source injoignable ?) : le contrat du cluster n'est pas touché")
		return nil
	}
	if err := applyGovernedProjectsContractWithReload(ctx, cfg, r, raw, addr, restart); err != nil {
		return err
	}
	if stdout != nil {
		_, _ = fmt.Fprintf(stdout, "  ✔ contrat des projets du cluster aligné sur %s\n", projectsFile)
	}
	return nil
}
