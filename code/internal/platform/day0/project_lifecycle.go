package day0

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

type forgejoHook struct {
	Active bool `json:"active"`
	Config struct {
		URL string `json:"url"`
	} `json:"config"`
}

func verifyWebhook(ctx context.Context, cfg *Config, r Runner, repo string) error {
	status, body := forgejoAPI(ctx, cfg, r, "GET", "/repos/"+repo+"/hooks", "")
	var hooks []forgejoHook
	if status == 200 && json.Unmarshal([]byte(body), &hooks) == nil {
		for _, hook := range hooks {
			if strings.Contains(hook.Config.URL, cfg.WoodpeckerHost) {
				return nil
			}
		}
	}
	return fmt.Errorf("aucun webhook Woodpecker dans %s (HTTP %d)", repo, status)
}

type pipelineStatus string
type referencePipeline struct {
	Number int            `json:"number"`
	Status pipelineStatus `json:"status"`
}

func runReferencePipeline(ctx context.Context, cfg *Config, r Runner, token string, p Project, repoID int) error {
	path := "/repos/" + strconv.Itoa(repoID) + "/pipelines"
	code, body := woodpeckerAPI(ctx, cfg, r, token, "POST", path, `{"branch":"main"}`)
	if code != 200 && code != 204 {
		return fmt.Errorf("lancement du pipeline de référence de %s : HTTP %d", p.Name, code)
	}
	var pipeline referencePipeline
	if json.Unmarshal([]byte(body), &pipeline) != nil || pipeline.Number == 0 {
		code, body = woodpeckerAPI(ctx, cfg, r, token, "GET", path, "")
		var list []referencePipeline
		if code != 200 || json.Unmarshal([]byte(body), &list) != nil || len(list) == 0 || list[0].Number <= 0 {
			return fmt.Errorf("numéro de pipeline absent pour %s", p.Name)
		}
		pipeline = list[0]
	}
	refURL := path + "/" + strconv.Itoa(pipeline.Number)
	var state pipelineStatus
	err := waitForCondition(ctx, cfg, "le pipeline de référence", 15*time.Minute, 10*time.Second, func() (bool, string) {
		code, body := woodpeckerAPI(ctx, cfg, r, token, "GET", refURL, "")
		var current referencePipeline
		if code != 200 || json.Unmarshal([]byte(body), &current) != nil {
			return false, fmt.Sprintf("HTTP %d", code)
		}
		state = current.Status
		switch state {
		case "success", "failure", "error", "killed", "declined":
			return true, string(state)
		}
		return false, string(state)
	})
	if err != nil {
		return err
	}
	if state != "success" {
		return fmt.Errorf("pipeline de référence de %s : %s", p.Name, state)
	}
	var report struct {
		Reference map[string]json.RawMessage `json:"reference"`
	}
	if err := controllerState(ctx, cfg, r, &report); err != nil {
		return err
	}
	var reference struct {
		Detected bool `json:"detected"`
	}
	if json.Unmarshal(report.Reference[p.Name], &reference) != nil || !reference.Detected {
		return fmt.Errorf("résultat négatif de référence non enregistré pour %s", p.Name)
	}
	return nil
}

func controllerState[T any](ctx context.Context, cfg *Config, r Runner, result *T) error {
	const script = `wget -q -O - --header "Authorization: Bearer $MCA_API_TOKEN" http://127.0.0.1:8000/api/state`
	raw, _, err := execControllerSh(ctx, cfg, r, script)
	if err != nil {
		return fmt.Errorf("lecture de /api/state : %w", err)
	}
	if err := json.Unmarshal([]byte(raw), result); err != nil {
		return fmt.Errorf("/api/state illisible : %w", err)
	}
	return nil
}

func validateProjectReference(ctx context.Context, cfg *Config, r Runner, token string, p Project, projects []Project) error {
	code, body := woodpeckerAPI(ctx, cfg, r, token, "GET", "/repos/lookup/"+p.Repo, "")
	var repo woodpeckerRepoResp
	if code != 200 || json.Unmarshal([]byte(body), &repo) != nil || repo.ID <= 0 || !repo.Active {
		return fmt.Errorf("%s non activé dans Woodpecker", p.Repo)
	}
	validated, err := validatedProjectNames(ctx, cfg, r)
	if err != nil {
		return err
	}
	already := slices.Contains(validated, p.Name)
	if !already || cfg.Env["FORCE_REFERENCE"] == "1" {
		if err := runReferencePipeline(ctx, cfg, r, token, p, repo.ID); err != nil {
			return err
		}
	} else if !cfg.GitOpsManaged {
		return nil
	}
	// Le pipeline peut durer quinze minutes. Relire les inscriptions intervenues pendant l'attente.
	validated, err = validatedProjectNames(ctx, cfg, r)
	if err != nil {
		return err
	}
	validated = append(validated, p.Name)
	slices.Sort(validated)
	names, err := json.Marshal(slices.Compact(validated))
	if err != nil {
		return err
	}
	if err := applyConfigMapData(ctx, cfg, r, "mca-system", "mca-validated-projects", map[string]string{"projects": string(names)}); err != nil {
		return err
	}
	if p.Name == "demo-mcs-public" {
		return nil
	}
	config, err := liveRenovateConfig(ctx, cfg, r, projects)
	if err != nil {
		return err
	}
	if err := applyConfigMapData(ctx, cfg, r, "mca-system", "renovate-config", map[string]string{"config.json": config}); err != nil {
		return err
	}
	if renovateMayRun(ctx, cfg, r) {
		return suspendRenovate(ctx, cfg, r, false)
	}
	return nil
}

func renovateMayRun(ctx context.Context, cfg *Config, r Runner) bool {
	return currentPlatformMode(ctx, cfg, r) == platformProduction
}

func suspendRenovate(ctx context.Context, cfg *Config, r Runner, suspend bool) error {
	_, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "patch", "cronjob", "renovate", "-p", fmt.Sprintf(`{"spec":{"suspend":%t}}`, suspend))...)
	return err
}

func waitControllerRollout(ctx context.Context, cfg *Config, r Runner) error {
	_, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "rollout", "status", "deployment/mca-controller", "--timeout=300s")...)
	return err
}

func reconcileProjectConfiguration(ctx context.Context, cfg *Config, r Runner, projects []Project, projectArg string) error {
	demoOnly := projectArg == "demo-mcs-public" && cfg.LocalContract
	if !demoOnly {
		rendered, err := liveRenovateConfig(ctx, cfg, r, projects)
		if err != nil {
			return err
		}
		if err := applyConfigMapData(ctx, cfg, r, "mca-system", "renovate-config", map[string]string{"config.json": rendered}); err != nil {
			return err
		}
	}
	if cfg.LocalContract {
		if cfg.Env["MCA_CONTRACT_BEST_EFFORT"] == "1" {
			if err := ApplyLocalContractBestEffort(ctx, cfg, r, cfg.ProjectsConfigFile, true, nil, io.Discard); err != nil {
				return err
			}
		} else {
			data, err := cfg.projectYAML()
			if err != nil {
				return err
			}
			if err := applyGovernedProjectsContractWithReload(ctx, cfg, r, data, ResolveTraefikLBIP(ctx, cfg, r), true); err != nil {
				return err
			}
		}
	}
	if !demoOnly {
		for _, resource := range []string{"cronjob/renovate", "deployment/mca-controller"} {
			if err := waitForCondition(ctx, cfg, resource, 10*time.Minute, 5*time.Second, func() (bool, string) {
				_, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "get", resource)...)
				return err == nil, resource
			}); err != nil {
				return err
			}
		}
		names, err := validatedProjectNames(ctx, cfg, r)
		if err != nil {
			return err
		}
		if err := suspendRenovate(ctx, cfg, r, len(names) == 0 || !renovateMayRun(ctx, cfg, r)); err != nil {
			return err
		}
	}
	return waitControllerRollout(ctx, cfg, r)
}

type repromotionState string

const (
	projectPromoted   repromotionState = "promoted"
	projectRolledBack repromotionState = "rolled-back"
	projectEscalated  repromotionState = "escalated"
)

func waitRepromotion(ctx context.Context, cfg *Config, r Runner, response string, stdout, stderr io.Writer) int {
	var resume struct {
		Repromoting *struct {
			Repo string `json:"repo"`
			PR   int    `json:"pr"`
		} `json:"repromoting"`
	}
	if err := json.Unmarshal([]byte(response), &resume); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : réponse de reprise illisible : %v\n", err)
		return 1
	}
	if resume.Repromoting == nil {
		_, _ = fmt.Fprintln(stdout, "  ✔ rien à redéployer : aucune correction fusionnée n'est restée non déployée.")
		return 0
	}
	pr := resume.Repromoting.PR
	_, _ = fmt.Fprintf(stdout, "  re-promotion de la PR %d en cours (le démarrage de l’application est de nouveau vérifié)...\n", pr)
	key := fmt.Sprintf("%s#%d", resume.Repromoting.Repo, pr)
	interval, _ := pollStepConfig(cfg, 10*time.Second)
	for range 40 {
		var state struct {
			Tasks map[string]struct {
				State repromotionState `json:"state"`
			} `json:"tasks"`
		}
		if err := controllerState(ctx, cfg, r, &state); err == nil {
			switch state.Tasks[key].State {
			case projectPromoted:
				cfg.summary.AddTested(fmt.Sprintf("re-promotion de la PR %d réussie : la correction est en production", pr))
				return 0
			case projectRolledBack, projectEscalated:
				cfg.summary.AddFailed(fmt.Sprintf("re-promotion de la PR %d en échec (nouveau retour arrière, projet de nouveau arrêté) : voir l’issue « dette de sécurité » et les journaux du contrôleur", pr))
				return 1
			}
		}
		select {
		case <-ctx.Done():
			return 1
		case <-time.After(interval):
		}
	}
	cfg.summary.AddPending(fmt.Sprintf("re-promotion de la PR %d toujours en cours après 400 s : relancer --verify", pr))
	return 0
}

func reconcileProjectRepositories(ctx context.Context, cfg *Config, r Runner, projects []Project) error {
	for _, project := range projects {
		if err := reconcileProjectRepository(ctx, cfg, r, project); err != nil {
			return err
		}
	}
	return nil
}

func reconcileProjectRepository(ctx context.Context, cfg *Config, r Runner, p Project) error {
	c := p.contract
	if c == nil || c.Profile != "node" {
		return fmt.Errorf("contrat invalide pour %s : profil node requis", p.Name)
	}
	required := []struct{ name, value string }{
		{"repo", c.Repo}, {"default_branch", c.DefaultBranch}, {"image", c.Image}, {"dockerfile", c.Dockerfile},
		{"build.install", c.Build.Install}, {"build.test", c.Build.Test}, {"runtime.health_path", c.Runtime.HealthPath},
		{"gitops.base", c.GitOps.Base}, {"gitops.production", c.GitOps.Production}, {"gitops.workload", c.GitOps.Workload},
		{"security.osv.lockfile", c.Security.OSV.Lockfile},
	}
	for _, field := range required {
		if field.value == "" {
			return fmt.Errorf("contrat invalide pour %s : champ %s absent", p.Name, field.name)
		}
	}
	if c.Runtime.Port == 0 || c.Paths.Forbidden == nil || c.Paths.AgentModifiable == nil {
		return fmt.Errorf("contrat invalide pour %s : runtime.port, paths.forbidden et paths.agent_modifiable requis", p.Name)
	}
	if p.Name == "demo-app" && !cfg.DemoEnabled {
		return nil
	}
	if p.Name == "demo-app" {
		owner, name, ok := strings.Cut(p.Repo, "/")
		if !ok {
			return fmt.Errorf("dépôt de démo invalide : %s", p.Repo)
		}
		if err := ensureForgejoRepoAndPush(ctx, cfg, r, owner, name, filepath.Join(cfg.RootDir, "code", "demo-app"), "day0: initialisation demo-app", false); err != nil {
			return err
		}
	} else if code, _ := forgejoAPI(ctx, cfg, r, "GET", "/repos/"+p.Repo, ""); code != 200 {
		return fmt.Errorf("dépôt Forgejo %s introuvable (HTTP %d)", p.Repo, code)
	}
	if err := configureProjectRepository(ctx, cfg, r, p.Repo); err != nil {
		return err
	}
	for _, path := range []string{c.GitOps.Base, c.GitOps.Production} {
		code, _ := forgejoAPI(ctx, cfg, r, "GET", "/repos/"+cfg.AdminUser+"/apps-gitops/contents/"+path+"?ref=main", "")
		if code != 200 {
			return fmt.Errorf("destination GitOps absente : apps-gitops/%s (HTTP %d)", path, code)
		}
	}
	return nil
}
