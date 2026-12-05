package day0

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/brainztorm/mca/code/internal/core"
	"github.com/brainztorm/mca/code/internal/yamlcompat"
)

// Project décrit un projet déclaré dans config/projects.yaml.
type Project struct {
	contract *core.Project
	Name     string          `yaml:"name" json:"name"`
	Repo     string          `yaml:"repo" json:"repo"`
	Branch   string          `yaml:"branch" json:"branch,omitempty"`
	GitOps   ProjectGitOps   `yaml:"gitops" json:"gitops,omitempty"`
	Sonar    *ProjectQuality `yaml:"quality" json:"quality,omitempty"`
}

// ProjectGitOps contient les champs GitOps d'un projet.
type ProjectGitOps struct {
	ProductionNamespace string `yaml:"production_namespace" json:"production_namespace,omitempty"`
	Workload            string `yaml:"workload" json:"workload,omitempty"`
	Port                int    `yaml:"port" json:"port,omitempty"`
}

// ProjectQuality contient la configuration qualité (SonarQube).
type ProjectQuality struct {
	Sonar struct {
		Enabled bool `yaml:"enabled" json:"enabled"`
	} `yaml:"sonar" json:"sonar"`
}

// LoadAndValidateProjects lit projects.yaml et valide chaque projet via core.ValidateContractBlocks (C-001, C-113).
func LoadAndValidateProjects(path string) ([]Project, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("PROJECTS_CONFIG_FILE introuvable : %s (%w)", path, err)
	}
	return ParseAndValidateProjects(raw)
}

// ParseAndValidateProjects analyse le contenu YAML de projects.yaml et valide chaque bloc de contrat.
func ParseAndValidateProjects(raw []byte) ([]Project, error) {
	return ParseProjectsValidatingTarget(raw, "")
}

// ParseProjectsValidatingTarget analyse projects.yaml et valide tous les projets (si targetName == "")
// ou uniquement le projet ciblé (parité Bash validate_contract "$N" dans --add-project).
func ParseProjectsValidatingTarget(raw []byte, targetName string) ([]Project, error) {
	encoded, err := yamlcompat.ToJSONBytes(raw)
	if err != nil {
		return nil, fmt.Errorf("projects.yaml illisible : %w", err)
	}
	return parseProjectList(encoded, targetName)
}

func parseProjectList(encoded []byte, targetName string) ([]Project, error) {
	var pf struct {
		Projects []json.RawMessage `json:"projects"`
	}
	if err := json.Unmarshal(encoded, &pf); err != nil {
		return nil, fmt.Errorf("projects.yaml illisible : %w", err)
	}
	if pf.Projects == nil {
		return nil, fmt.Errorf("projects.yaml : liste projects absente")
	}
	var out []Project
	var problems []string
	for idx, b := range pf.Projects {
		var p Project
		if err := json.Unmarshal(b, &p); err != nil {
			return nil, fmt.Errorf("projet #%d invalide : %w", idx, err)
		}
		contract, err := core.ParseProjectJSON(b)
		if err != nil {
			return nil, fmt.Errorf("contrat invalide pour %s : %w", p.Name, err)
		}
		p.contract = contract
		if p.Name == "" {
			problems = append(problems, fmt.Sprintf("projet #%d : nom manquant", idx))
			continue
		}
		if p.GitOps.ProductionNamespace == "" {
			p.GitOps.ProductionNamespace = p.Name + "-prod"
		}
		if p.GitOps.Workload == "" {
			p.GitOps.Workload = p.Name
		}
		if p.GitOps.Port == 0 {
			p.GitOps.Port = 3000
		}

		// Valider le contrat avec le cœur Go (même logique que C-001).
		if targetName == "" || p.Name == targetName {
			pErrs, err := core.ValidateContractBlocks(b)
			if err != nil {
				problems = append(problems, fmt.Sprintf("contrat de %s : %v", p.Name, err))
			}
			for _, pe := range pErrs {
				problems = append(problems, fmt.Sprintf("contrat de %s : %s", p.Name, pe))
			}
		}
		out = append(out, p)
	}
	if len(problems) > 0 {
		return nil, fmt.Errorf("contrat des projets invalide :\n  - %s", strings.Join(problems, "\n  - "))
	}
	return out, nil
}

// SonarEnabledCount retourne le nombre de projets ayant SonarQube activé.
func SonarEnabledCount(projects []Project) int {
	n := 0
	for _, p := range projects {
		if p.Sonar != nil && p.Sonar.Sonar.Enabled {
			n++
		}
	}
	return n
}

// RenderPlatformValues produit platform-values/values.yaml (liste fermée, jamais de secret).
func RenderPlatformValues(cfg *Config, nodeSubnet string) string {
	if nodeSubnet == "" {
		nodeSubnet = "10.42.0.0/16"
	}
	var b strings.Builder
	b.WriteString("# Valeurs propres à cette plateforme (MCA-310) : liste fermée, écrite par le Day-0. Jamais dans la source commune, jamais de secret ici.\n")
	fmt.Fprintf(&b, "platformName: %q\n", cfg.ClusterName)
	fmt.Fprintf(&b, "omlxBaseUrl: %q\n", cfg.EffectiveLLMBaseURL())
	fmt.Fprintf(&b, "omlxAllowCidr: %q\n", cfg.EffectiveLLMAllowCIDR())
	fmt.Fprintf(&b, "nodeNet: %q\n", nodeSubnet)
	fmt.Fprintf(&b, "gatewayNs: %q\n", cfg.GatewayNS)
	if cfg.Platform == PlatformLinuxK3s {
		host, port := parseLLMHostPort(cfg.EffectiveLLMBaseURL())
		fmt.Fprintf(&b, "platformProfile: %q\n", string(PlatformLinuxK3s))
		fmt.Fprintf(&b, "llmBaseUrl: %q\n", cfg.EffectiveLLMBaseURL())
		fmt.Fprintf(&b, "llmAllowCidr: %q\n", cfg.EffectiveLLMAllowCIDR())
		fmt.Fprintf(&b, "llmExternalHost: %q\n", host)
		fmt.Fprintf(&b, "llmExternalPort: %d\n", port)
	}
	return b.String()
}

// RenderPlatformSonarValues produit platform-values/values-sonarqube.yaml.
func RenderPlatformSonarValues(cfg *Config) string {
	return fmt.Sprintf(`# Mot de passe administrateur de SonarQube de cette plateforme.
setAdminPassword:
  currentPassword: "admin"
  newPassword: %q
`, cfg.SonarAdminPass)
}

func publishedRenovateImage(cfg *Config) string {
	ref := firstNonEmpty(cfg.Images.Renovate, cfg.RenovateImage)
	if isGenericRenovateImage(ref) {
		if goRef := lookupRenovateGoImage(cfg); goRef != "" {
			return goRef
		}
	}
	return firstNonEmpty(ref, "docker.io/local/mca-renovate:latest")
}

func isGenericRenovateImage(ref string) bool {
	r := strings.TrimSpace(ref)
	return r == "" || strings.HasPrefix(r, "ghcr.io/renovatebot/renovate:")
}

func lookupRenovateGoImage(cfg *Config) string {
	if strings.TrimSpace(cfg.ImagesDir) != "" {
		if raw, err := os.ReadFile(filepath.Join(cfg.ImagesDir, "versions.lock")); err == nil {
			refs := map[string]string{}
			for _, line := range strings.Split(string(raw), "\n") {
				parts := strings.Split(strings.TrimRight(line, "\r"), "\t")
				if len(parts) >= 3 && parts[0] == "LOCALIMAGE" {
					refs[parts[1]] = strings.TrimSpace(parts[2])
				}
			}
			if v := refs["renovate-go"]; v != "" {
				return v
			}
			if v := refs["renovate"]; v != "" && !isGenericRenovateImage(v) {
				return v
			}
		}
	}
	if strings.TrimSpace(cfg.RootDir) != "" {
		refFile := filepath.Join(cfg.RootDir, ".local", "bin", "mca", "renovate-image.ref")
		if raw, err := os.ReadFile(refFile); err == nil {
			if v := strings.TrimSpace(string(raw)); v != "" {
				return v
			}
		}
	}
	return ""
}

// RenderInfraRepoValues produit mca/services/values-published.yaml (images + réglages, aucun secret).
func RenderInfraRepoValues(cfg *Config) string {
	var b strings.Builder
	b.WriteString("# (liste fermée de config/mca.env). Ne contient aucune valeur propre à une plateforme (platform-values) ni aucun secret.\n")
	b.WriteString("images:\n")
	fmt.Fprintf(&b, "  controller: %q\n", cfg.Images.Controller)
	fmt.Fprintf(&b, "  ciTools: %q\n", cfg.Images.CITools)
	fmt.Fprintf(&b, "  repairNode: %q\n", cfg.Images.RepairNode)
	fmt.Fprintf(&b, "  sonarScanner: %q\n", cfg.Images.SonarScanner)
	if cfg.Images.UIRunner != "" {
		fmt.Fprintf(&b, "  uiRunner: %q\n", cfg.Images.UIRunner)
	}
	renovateImg := publishedRenovateImage(cfg)
	alpineImg := firstNonEmpty(cfg.Images.Alpine, cfg.AlpineImage)
	fmt.Fprintf(&b, "  renovate: %q\n", renovateImg)
	fmt.Fprintf(&b, "  alpine: %q\n", alpineImg)
	if cfg.Images.Restore != "" {
		fmt.Fprintf(&b, "  restore: %q\n", cfg.Images.Restore)
	}
	if cfg.Images.SonarGate != "" {
		fmt.Fprintf(&b, "  sonarGate: %q\n", cfg.Images.SonarGate)
	}
	b.WriteString("settings:\n")
	fmt.Fprintf(&b, "  MAX_FIX_ATTEMPTS: %q\n", strconv.Itoa(cfg.MaxFixAttempts))
	fmt.Fprintf(&b, "  MAX_AGENT_STEPS: %q\n", strconv.Itoa(cfg.MaxAgentSteps))
	fmt.Fprintf(&b, "  AGENT_TIMEOUT_SECONDS: %q\n", strconv.Itoa(cfg.AgentTimeoutSeconds))
	fmt.Fprintf(&b, "  INFRA_RETRY_LIMIT: %q\n", strconv.Itoa(cfg.InfraRetryLimit))
	fmt.Fprintf(&b, "  CONTROLLER_POLL_SECONDS: %q\n", strconv.Itoa(cfg.ControllerPollSeconds))
	fmt.Fprintf(&b, "  RENOVATE_INTERVAL_MINUTES: %q\n", strconv.Itoa(cfg.RenovateIntervalMinutes))
	fmt.Fprintf(&b, "  MAX_CONCURRENT_FIXES: %q\n", strconv.Itoa(cfg.MaxConcurrentFixes))
	fmt.Fprintf(&b, "  MAX_CONCURRENT_PREVIEWS: %q\n", strconv.Itoa(cfg.MaxConcurrentPreviews))
	fmt.Fprintf(&b, "  ARTIFACT_RETENTION_DAYS: %q\n", strconv.Itoa(cfg.ArtifactRetentionDays))
	fmt.Fprintf(&b, "  OMLX_CODE_MODEL: %q\n", cfg.EffectiveLLMCodeModel())
	fmt.Fprintf(&b, "  OMLX_UI_MODEL: %q\n", cfg.EffectiveLLMUIModel())
	fmt.Fprintf(&b, "  OSV_DB_CHECK_MINUTES: %q\n", strconv.Itoa(cfg.OSVDBCheckMinutes))
	fmt.Fprintf(&b, "  OSV_DB_ALERT_HOURS: %q\n", strconv.Itoa(cfg.OSVDBAlertHours))
	return b.String()
}

// RenderArgoCDValues produit le fichier de valeurs Helm argocd-values.yaml.
// Dex (connexion par fournisseur d'identité) et les notifications ne servent pas à MCA : leurs pods ne sont pas déployés.
func RenderArgoCDValues() string {
	return `dex:
  enabled: false
notifications:
  enabled: false
configs:
  cm:
    url: http://argocd.mca.local
    users.anonymous.enabled: true
    admin.enabled: true
    timeout.reconciliation: 60s
    timeout.reconciliation.jitter: 30s
    resource.customizations.health.PersistentVolumeClaim: |
      hs = {}
      if obj.status ~= nil and obj.status.phase == "Bound" then
        hs.status = "Healthy"; hs.message = "Bound"; return hs
      end
      if obj.status ~= nil and obj.status.phase == "Pending" then
        hs.status = "Healthy"; hs.message = "Pending : sera lié au premier pod (WaitForFirstConsumer)"; return hs
      end
      hs.status = "Progressing"; hs.message = "En attente de provisionnement"; return hs
  rbac:
    policy.default: role:readonly
  params:
    server.insecure: true
    reposerver.revision.cache.expiration: 30s
`
}

// RenderRootApplication produit le manifeste de l'Application racine mca-root.
func RenderRootApplication(cfg *Config, repoURL string) (string, error) {
	repoURL = strings.TrimSpace(repoURL)
	if repoURL == "" || !strings.HasSuffix(repoURL, "/infra-gitops.git") {
		return "", fmt.Errorf("adresse du dépôt d'infra invalide : %q", repoURL)
	}
	return fmt.Sprintf(`apiVersion: argoproj.io/v1alpha1
kind: Application
metadata: {name: mca-root, namespace: argocd}
spec:
  project: default
  source:
    repoURL: %s
    targetRevision: %s
    path: argocd-apps
    helm:
      parameters:
        - {name: services.repoURL, value: %q}
        - {name: services.revision, value: %q}
        - {name: platformValues.repoURL, value: "http://%s/%s/%s.git"}
  destination: {server: "https://kubernetes.default.svc", namespace: argocd}
  syncPolicy:
    automated: {prune: true, selfHeal: true}
    syncOptions: [RespectIgnoreDifferences=true]
  ignoreDifferences:
    - group: argoproj.io
      kind: Application
      jsonPointers: [/spec/syncPolicy/automated/selfHeal]
`, repoURL, cfg.InfraRevision, repoURL, cfg.InfraRevision, cfg.ForgejoHost, cfg.AdminUser, cfg.PlatformValuesRepo), nil
}

// RenderArgoCDHTTPRoute produit le manifeste HTTPRoute d'Argo CD.
func RenderArgoCDHTTPRoute(cfg *Config) string {
	return fmt.Sprintf(`apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata: {name: argocd, namespace: argocd}
spec:
  parentRefs: [{name: %s, namespace: %s}]
  hostnames: [%q]
  rules: [{backendRefs: [{name: argocd-server, port: 80}]}]
`, cfg.GatewayName, cfg.GatewayNS, cfg.ArgoCDHost)
}

// RenderWorkerNetworkPolicies produit les NetworkPolicies des workers (`mca-workers`).
// En mode `linux-k3s` (C-069, C-143), autorise uniquement la sortie vers l'API OpenAI externe
// configurée (`LLM_BASE_URL`), le DNS (`kube-system:53`) et le contrôleur (`mca-system:8000`),
// tout en bloquant l'API Kubernetes (`10.43.0.1/32` et plages privées cluster).
func RenderWorkerNetworkPolicies(cfg *Config, nodeSubnet string) (string, error) {
	llmURL := cfg.EffectiveLLMBaseURL()
	allowCIDR := cfg.EffectiveLLMAllowCIDR()

	var llmEgressRule string
	if cfg.Platform == PlatformLinuxK3s {
		if llmURL == "" {
			return "", fmt.Errorf("LLM_BASE_URL est obligatoire en mode linux-k3s pour la NetworkPolicy des workers")
		}
		host, port := parseLLMHostPort(llmURL)
		if host == "" {
			return "", fmt.Errorf("LLM_BASE_URL invalide : %q", llmURL)
		}
		if allowCIDR != "" {
			// CIDR explicite fourni (ou IP littérale dans LLM_BASE_URL) : on autorise uniquement
			// ce CIDR sur le port exact de l'API LLM, en excluant toujours l'API Kubernetes.
			if strings.HasPrefix(allowCIDR, "10.43.0.1/") || allowCIDR == "10.43.0.1/32" {
				return "", fmt.Errorf("LLM_ALLOW_CIDR ne peut pas autoriser l'API Kubernetes (%s)", allowCIDR)
			}
			llmEgressRule = fmt.Sprintf(`    # API LLM externe configurée (%s) — API K8s bloquée
    - to:
        - ipBlock:
            cidr: %q
            except: [10.43.0.1/32]
      ports: [{port: %d, protocol: TCP}]`, llmURL, allowCIDR, port)
		} else {
			// Nom d'hôte externe public (ex. https://api.openai.com/v1) : sortie publique sur le port de l'API,
			// avec exclusion stricte des plages privées/cluster (dont l'API K8s 10.43.0.1/32 et nodeNet).
			excepts := []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "169.254.0.0/16", "100.64.0.0/10"}
			if nodeSubnet != "" && !containsLine(excepts, nodeSubnet) {
				excepts = append(excepts, nodeSubnet)
			}
			llmEgressRule = fmt.Sprintf(`    # API OpenAI externe configurée (%s) — blocage strict des plages privées et de l'API Kubernetes
    - to:
        - ipBlock:
            cidr: 0.0.0.0/0
            except: [%s]
      ports: [{port: %d, protocol: TCP}]`, llmURL, strings.Join(excepts, ", "), port)
		}
	} else {
		if allowCIDR == "" {
			return "", fmt.Errorf("OMLX_ALLOW_CIDR est obligatoire pour la NetworkPolicy des workers")
		}
		llmEgressRule = fmt.Sprintf(`    - to:
        - ipBlock: {cidr: %q}`, allowCIDR)
	}

	return fmt.Sprintf(`# --- mca-workers : tout est refusé sauf le strict nécessaire ---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: {name: default-deny, namespace: mca-workers}
spec:
  podSelector: {}
  policyTypes: [Ingress, Egress]
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: {name: workers-common-egress, namespace: mca-workers}
spec:
  podSelector: {}
  policyTypes: [Egress]
  egress:
    - to:
        - namespaceSelector: {matchLabels: {kubernetes.io/metadata.name: kube-system}}
      ports: [{port: 53, protocol: UDP}, {port: 53, protocol: TCP}]
    - to:
        - namespaceSelector: {matchLabels: {kubernetes.io/metadata.name: mca-system}}
          podSelector: {matchLabels: {app: mca-controller}}
      ports: [{port: 8000, protocol: TCP}]
%s
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: {name: repair-internet-egress, namespace: mca-workers}
spec:
  podSelector: {matchLabels: {mca.io/worker-kind: repair}}
  policyTypes: [Egress]
  egress:
    - to:
        - ipBlock:
            cidr: 0.0.0.0/0
            except: [10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16, 169.254.0.0/16, 100.64.0.0/10]
      ports: [{port: 443, protocol: TCP}, {port: 80, protocol: TCP}]
---
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: {name: ui-preview-egress, namespace: mca-workers}
spec:
  podSelector: {matchLabels: {mca.io/worker-kind: ui}}
  policyTypes: [Egress]
  egress:
    - to:
        - namespaceSelector: {matchLabels: {mca.io/role: preview}}
      ports: [{port: 3000, protocol: TCP}]
`, llmEgressRule), nil
}

// RenderLLMPreflightJob produit le Job `mca-llm-preflight` exécutant les binaires Go
// (`mca-netpol-gate` en initContainer + `mca-llm-preflight` en conteneur principal).
func RenderLLMPreflightJob(cfg *Config) string {
	gateImg := firstNonEmpty(cfg.Images.Controller, cfg.Images.RepairNode, "docker.io/local/mca-controller:latest")
	preflightImg := firstNonEmpty(cfg.Images.RepairNode, "docker.io/local/mca-worker-repair:latest")
	llmURL := cfg.EffectiveLLMBaseURL()
	codeModel := cfg.EffectiveLLMCodeModel()
	uiModel := cfg.EffectiveLLMUIModel()

	return fmt.Sprintf(`apiVersion: batch/v1
kind: Job
metadata: {name: mca-llm-preflight, namespace: mca-workers, labels: {mca.io/worker-kind: repair}}
spec:
  backoffLimit: 0
  activeDeadlineSeconds: 280
  ttlSecondsAfterFinished: 600
  template:
    metadata: {labels: {mca.io/worker-kind: repair}}
    spec:
      restartPolicy: Never
      serviceAccountName: mca-worker-sa
      automountServiceAccountToken: false
      securityContext: {runAsNonRoot: true, runAsUser: 10001, seccompProfile: {type: RuntimeDefault}}
      initContainers:
        - name: netpol-gate
          image: %s
          imagePullPolicy: IfNotPresent
          command: ["/usr/local/bin/mca-netpol-gate"]
          securityContext: {allowPrivilegeEscalation: false, capabilities: {drop: [ALL]}, readOnlyRootFilesystem: true}
      containers:
        - name: preflight
          image: %s
          imagePullPolicy: IfNotPresent
          command: ["/usr/local/bin/mca-llm-preflight"]
          securityContext: {allowPrivilegeEscalation: false, capabilities: {drop: [ALL]}, readOnlyRootFilesystem: true}
          env:
            - {name: OMLX_BASE_URL, value: %q}
            - {name: LLM_BASE_URL, value: %q}
            - {name: OMLX_CODE_MODEL, value: %q}
            - {name: OMLX_UI_MODEL, value: %q}
            - {name: OMLX_API_KEY, valueFrom: {secretKeyRef: {name: omlx-credentials, key: api-key}}}
`, gateImg, preflightImg, llmURL, llmURL, codeModel, uiModel)
}

// RenderNetpolTestJob produit le Job `mca-netpol-test` avec l'initContainer `netpol-gate`
// et le conteneur `t` exécutant `mca-ci-step netpol-probe` (DD9, sans bash ni curl).
func RenderNetpolTestJob(cfg *Config) string {
	gateImg := firstNonEmpty(cfg.Images.Controller, cfg.Images.CITools, "docker.io/local/mca-controller:latest")
	ciToolsImg := firstNonEmpty(cfg.Images.CITools, "docker.io/local/mca-ci-tools:latest")

	return fmt.Sprintf(`apiVersion: batch/v1
kind: Job
metadata: {name: mca-netpol-test, namespace: mca-workers, labels: {mca.io/worker-kind: repair}}
spec:
  backoffLimit: 0
  activeDeadlineSeconds: 140
  ttlSecondsAfterFinished: 600
  template:
    metadata: {labels: {mca.io/worker-kind: repair}}
    spec:
      restartPolicy: Never
      serviceAccountName: mca-worker-sa
      automountServiceAccountToken: false
      securityContext: {runAsNonRoot: true, runAsUser: 10001, seccompProfile: {type: RuntimeDefault}}
      initContainers:
        - name: netpol-gate
          image: %s
          imagePullPolicy: IfNotPresent
          command: ["/usr/local/bin/mca-netpol-gate"]
          securityContext: {allowPrivilegeEscalation: false, capabilities: {drop: [ALL]}, readOnlyRootFilesystem: true}
      containers:
        - name: t
          image: %s
          imagePullPolicy: IfNotPresent
          command: ["/usr/local/bin/mca-ci-step", "netpol-probe"]
          securityContext: {allowPrivilegeEscalation: false, capabilities: {drop: [ALL]}, readOnlyRootFilesystem: true}
`, gateImg, ciToolsImg)
}

const sonarGateImagePlaceholder = "__MCA_SONAR_GATE_IMAGE__"

func injectSonarGateImage(cfg *Config, dst string) error {
	gatePath := filepath.Join(dst, "sonarqube", "resources", "quality-gate.yaml")
	raw, err := os.ReadFile(gatePath)
	if err != nil {
		return fmt.Errorf("lecture de sonarqube/resources/quality-gate.yaml : %w", err)
	}
	sonarGateImg := strings.TrimSpace(cfg.Images.SonarGate)
	if sonarGateImg == "" {
		return fmt.Errorf("image images.sonarGate absente : impossible de rendre sonarqube/resources/quality-gate.yaml")
	}
	content := string(raw)
	if !strings.Contains(content, sonarGateImagePlaceholder) {
		return fmt.Errorf("marqueur %s absent de sonarqube/resources/quality-gate.yaml", sonarGateImagePlaceholder)
	}
	rendered := strings.ReplaceAll(content, sonarGateImagePlaceholder, sonarGateImg)
	if err := os.WriteFile(gatePath, []byte(rendered), 0o644); err != nil {
		return fmt.Errorf("écriture de sonarqube/resources/quality-gate.yaml : %w", err)
	}
	return nil
}

// RenderGovernanceTree assemble l'arborescence complète du dépôt d'infra dans dst.
func RenderGovernanceTree(cfg *Config, dst, nodeSubnet string) error {
	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	srcInfra := filepath.Join(cfg.RootDir, "code", "gitops", "infra-gitops")
	if _, err := os.Stat(srcInfra); err == nil {
		if err := copyDirTree(srcInfra, dst); err != nil {
			return fmt.Errorf("copie de infra-gitops : %w", err)
		}
		if err := injectSonarGateImage(cfg, dst); err != nil {
			return err
		}
	}
	filesDir := filepath.Join(dst, "mca", "services", "files")
	if err := os.MkdirAll(filesDir, 0o755); err != nil {
		return err
	}
	rawProjects, err := cfg.projectYAML()
	if err == nil {
		if err := os.WriteFile(filepath.Join(filesDir, "projects.yaml"), rawProjects, 0644); err != nil {
			return fmt.Errorf("copie de projects.yaml : %w", err)
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	publishedPath := filepath.Join(dst, "mca", "services", "values-published.yaml")
	if err := os.WriteFile(publishedPath, []byte(RenderInfraRepoValues(cfg)), 0o644); err != nil {
		return fmt.Errorf("écriture de values-published.yaml : %w", err)
	}
	if cfg.Platform == PlatformLinuxK3s {
		netpolYAML, err := RenderWorkerNetworkPolicies(cfg, nodeSubnet)
		if err != nil {
			return err
		}
		tplDir := filepath.Join(dst, "mca", "services", "templates")
		if err := os.MkdirAll(tplDir, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(tplDir, "networkpolicies-linux-k3s.yaml"), []byte(netpolYAML), 0o644); err != nil {
			return fmt.Errorf("écriture de networkpolicies-linux-k3s.yaml : %w", err)
		}
	}
	return nil
}

// RenderProjectProductionKustomization génère les manifestes GitOps de production d'un projet (C-113).
func RenderProjectProductionKustomization(cfg *Config, p Project) string {
	return fmt.Sprintf(`apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
namespace: %s
resources:
  - ../../bases/%s
images:
  - name: %s
    newName: %s/%s
    newTag: unpromoted
`, p.GitOps.ProductionNamespace, p.Name, p.Name, cfg.ForgejoHost, p.Repo)
}

func parseLLMHostPort(rawURL string) (string, int) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Hostname() == "" {
		return "", 0
	}
	if ps := u.Port(); ps != "" {
		if n, err := strconv.Atoi(ps); err == nil && n >= 1 && n <= 65535 {
			return u.Hostname(), n
		}
	}
	if strings.EqualFold(u.Scheme, "https") {
		return u.Hostname(), 443
	}
	return u.Hostname(), 80
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, info.Mode())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func copyDirTree(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, info.Mode())
		}
		return copyFile(path, target)
	})
}

