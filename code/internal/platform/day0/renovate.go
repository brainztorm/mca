package day0

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

type renovateVulnerabilityAlerts struct {
	Enabled   bool     `json:"enabled"`
	Automerge bool     `json:"automerge"`
	Labels    []string `json:"labels"`
	Schedule  []string `json:"schedule"`
}
type renovateLockMaintenance struct {
	Enabled   bool     `json:"enabled"`
	Schedule  []string `json:"schedule"`
	Automerge bool     `json:"automerge"`
}
type renovatePackageRule struct {
	Managers    []string `json:"matchManagers"`
	UpdateTypes []string `json:"matchUpdateTypes"`
	GroupName   string   `json:"groupName"`
}
type renovateConstraints struct {
	Node string `json:"node"`
	NPM  string `json:"npm"`
}

// L'ordre des champs suit le rendu Bash, conservé dans la ConfigMap.
type renovateConfigDoc struct {
	Platform            string                      `json:"platform"`
	Onboarding          bool                        `json:"onboarding"`
	RequireConfig       string                      `json:"requireConfig"`
	Repositories        []string                    `json:"repositories"`
	Autodiscover        bool                        `json:"autodiscover"`
	EnabledManagers     []string                    `json:"enabledManagers"`
	Automerge           bool                        `json:"automerge"`
	PlatformAutomerge   bool                        `json:"platformAutomerge"`
	VulnerabilityAlerts renovateVulnerabilityAlerts `json:"vulnerabilityAlerts"`
	OSVAlerts           bool                        `json:"osvVulnerabilityAlerts"`
	LockMaintenance     renovateLockMaintenance     `json:"lockFileMaintenance"`
	SeparateMajorMinor  bool                        `json:"separateMajorMinor"`
	PackageRules        []renovatePackageRule       `json:"packageRules"`
	Constraints         renovateConstraints         `json:"constraints"`
	DependencyDashboard bool                        `json:"dependencyDashboard"`
	AllowScripts        bool                        `json:"allowScripts"`
	IgnoreScripts       bool                        `json:"ignoreScripts"`
	PostUpgradeTasks    struct {
		Commands []string `json:"commands"`
	} `json:"postUpgradeTasks"`
	StopUpdatingLabel     string   `json:"stopUpdatingLabel"`
	RebaseWhen            string   `json:"rebaseWhen"`
	PrConcurrentLimit     int      `json:"prConcurrentLimit"`
	BranchConcurrentLimit int      `json:"branchConcurrentLimit"`
	Labels                []string `json:"labels"`
	GitAuthor             string   `json:"gitAuthor"`
	PrHourlyLimit         *int     `json:"prHourlyLimit,omitempty"`
}

func initializeValidatedProjects(ctx context.Context, cfg *Config, r Runner) error {
	const name = "mca-validated-projects"
	readArgs := cfg.KubectlArgs("-n", "mca-system", "get", "configmap", name, "--ignore-not-found", "-o", "name")
	current, _, err := r.Run(ctx, "kubectl", readArgs...)
	if err != nil {
		return fmt.Errorf("lecture de %s : %w", name, err)
	}
	if strings.TrimSpace(current) != "" {
		return nil
	}
	if _, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "create", "configmap", name, "--from-literal=projects=[]")...); err != nil {
		// Un autre processus peut avoir créé la liste depuis la première lecture.
		if current, _, readErr := r.Run(ctx, "kubectl", readArgs...); readErr != nil || strings.TrimSpace(current) == "" {
			return fmt.Errorf("initialisation de %s : %w", name, err)
		}
	}
	return nil
}

func validatedProjectNames(ctx context.Context, cfg *Config, r Runner) ([]string, error) {
	raw, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "get", "configmap", "mca-validated-projects", "--ignore-not-found", "-o", "jsonpath={.data.projects}")...)
	if err != nil {
		return nil, fmt.Errorf("lecture de mca-validated-projects : %w", err)
	}
	if strings.TrimSpace(raw) == "" {
		return []string{}, nil
	}
	var names []string
	if err := json.Unmarshal([]byte(raw), &names); err != nil {
		return nil, fmt.Errorf("mca-validated-projects illisible : %w", err)
	}
	return names, nil
}

func liveRenovateConfig(ctx context.Context, cfg *Config, r Runner, projects []Project) (string, error) {
	return renderRenovateConfig(ctx, cfg, r, projects)
}

// RenderRenovateConfig génère la configuration JSON de Renovate depuis les contrats courants.
func RenderRenovateConfig(ctx context.Context, cfg *Config, r Runner, projects []Project) (string, error) {
	return renderRenovateConfig(ctx, cfg, r, projects)
}

func renderRenovateConfig(ctx context.Context, cfg *Config, r Runner, projects []Project) (string, error) {
	validated, err := validatedProjectNames(ctx, cfg, r)
	if err != nil {
		return "", err
	}
	repos := make([]string, 0, len(projects))
	for _, p := range projects {
		if p.Name != "demo-mcs-public" && slices.Contains(validated, p.Name) {
			repos = append(repos, p.Repo)
		}
	}
	doc := renovateConfigDoc{
		Platform: "forgejo", RequireConfig: "optional", Repositories: repos, EnabledManagers: []string{"npm"},
		VulnerabilityAlerts: renovateVulnerabilityAlerts{Enabled: true, Labels: []string{"renovate", "security"}, Schedule: []string{"at any time"}},
		OSVAlerts:           true, LockMaintenance: renovateLockMaintenance{Enabled: true, Schedule: []string{"before 6am"}},
		SeparateMajorMinor: true, PackageRules: []renovatePackageRule{{Managers: []string{"npm"}, UpdateTypes: []string{"minor", "patch"}, GroupName: "npm non-major (MCA)"}},
		Constraints: renovateConstraints{Node: "20.12.2", NPM: "10.5.0"}, DependencyDashboard: true, IgnoreScripts: true,
		StopUpdatingLabel: "stop-updating", RebaseWhen: "behind-base-branch", PrConcurrentLimit: 2, BranchConcurrentLimit: 2,
		Labels: []string{"renovate"}, GitAuthor: "Renovate Bot <renovate-bot@example.local>",
	}
	doc.PostUpgradeTasks.Commands = []string{}
	var raw bytes.Buffer
	encoder := json.NewEncoder(&raw)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(doc); err != nil {
		return "", err
	}
	// jq conserve les séparateurs Unicode et échappe DEL. Préserver les
	// antislashs littéraux avant d'interpréter les échappements de l'encodeur.
	escaping := strings.NewReplacer(`\\`, `\\`, `\u2028`, "\u2028", `\u2029`, "\u2029", "\x7f", `\u007f`)
	return escaping.Replace(strings.TrimSuffix(raw.String(), "\n")), nil
}
