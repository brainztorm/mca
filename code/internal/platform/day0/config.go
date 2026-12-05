// Package day0 est le portage Go du moteur Day-0 et gouvernance
// (`mca-platform day0`, contrats C-112 à C-116, C-069, C-143).
package day0

import (
	"bufio"
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Mode représente le mode d'exécution choisi en ligne de commande.
type Mode string

const (
	ModeInstall           Mode = "install"
	ModeHelp              Mode = "help"
	ModeAdopt             Mode = "adopt"
	ModeFinalize          Mode = "finalize"
	ModeFinalizeCheck     Mode = "finalize-check"
	ModeVerify            Mode = "verify"
	ModeReload            Mode = "reload"
	ModeReinstall         Mode = "reinstall"
	ModeRenovatePreflight Mode = "renovate-preflight"
	ModeTrim              Mode = "trim"
	ModeHosts             Mode = "hosts"
	ModePlatformsCheck    Mode = "pcheck"
	ModeReconcile         Mode = "reconcile"
	ModeRemoveProject     Mode = "remove-project"
	ModeResume            Mode = "resume"
	ModeDestroy           Mode = "destroy"
)

// PlatformProfile identifie la cible d'infrastructure (macOS/kiac historique ou Linux/k3s natif).
type PlatformProfile string

const (
	PlatformMacOSKiac PlatformProfile = "macos-kiac"
	PlatformLinuxK3s  PlatformProfile = "linux-k3s"
)

// Options regroupe les options analysées depuis la ligne de commande (C-112).
type Options struct {
	Mode             Mode
	Platform         PlatformProfile
	PlatformExplicit bool
	RootDir          string
	ProjectArg       string
	ReloadRole       string
	ResumeReason     string
	ExtraArgs        []string
}

// ReloadImageKey returns the published values key for a supported image role.
func ReloadImageKey(role string) string {
	switch role {
	case "controller", "renovate", "restore":
		return role
	case "ci-tools":
		return "ciTools"
	case "repair-node":
		return "repairNode"
	case "ui-runner":
		return "uiRunner"
	default:
		return ""
	}
}

// LocalImages porte les références des images construites localement (lues depuis versions.lock).
type LocalImages struct {
	Controller   string
	CITools      string
	RepairNode   string
	SonarScanner string
	UIRunner     string
	Renovate     string
	Restore      string
	SonarGate    string
	Alpine       string
}

// Config rassemble toute la configuration résolue d'une exécution Day-0.
type Config struct {
	summary     StatusSummary
	RootDir     string
	EnvFile     string
	SecretsDir  string
	SecretsFile string
	StateFile   string
	ImagesDir   string
	Manifest    string
	ValuesFile  string

	Platform PlatformProfile

	ClusterName  string
	KubeContext  string
	KiacContext  string
	KubeCacheDir string

	RecreateCluster bool
	ConfirmRecreate string

	// Paramètres IA : oMLX (macOS) ou API externe OpenAI compatible (Linux/k3s).
	OMLXBaseURL      string
	OMLXCodeModel    string
	OMLXUIModel      string
	OMLXAPIKeyFile   string
	OMLXAllowCIDR    string
	LLMBaseURL       string
	LLMCodeModel     string
	LLMUIModel       string
	LLMAPIKeyFile    string
	LLMAllowCIDR     string
	SkipLLMPreflight bool

	MaxFixAttempts          int
	MaxAgentSteps           int
	AgentTimeoutSeconds     int
	InfraRetryLimit         int
	RenovateIntervalMinutes int
	OSVDBCheckMinutes       int
	OSVDBAlertHours         int
	ControllerPollSeconds   int
	MaxConcurrentFixes      int
	MaxConcurrentPreviews   int
	ArtifactRetentionDays   int

	WoodpeckerTokenFile string
	ProjectsConfigFile  string
	governedProjects    []byte // Contrat en service sélectionné pour cette exécution.
	DemoEnabled         bool
	NodeRestartMode     string
	ForceImageLoad      bool
	LocalContract       bool

	ForgejoHost        string
	WoodpeckerHost     string
	SonarQubeHost      string
	ArgoCDHost         string
	GatewayNS          string
	GatewayName        string
	AdminUser          string
	AdminPass          string
	AdminEmail         string
	SonarAdminPass     string
	ControllerUser     string
	RenovateUser       string
	InfraRevision      string
	InfraCheckContext  string
	PlatformValuesRepo string
	InfraApps          []string

	ForgejoChartVersion string
	ArgoCDChartVersion  string
	ForgejoImage        string
	AlpineImage         string
	RenovateImage       string
	Images              LocalImages

	JalonsEnabled    bool
	GitOpsManaged    bool
	ConfirmReinstall string
	MacHostsFile     string
	TraefikLBIP      string

	// Environnement complet fusionné (env processus > mca.env > secrets.env).
	Env map[string]string
}

// UsageError signale une erreur de syntaxe CLI ou de configuration (code de sortie 2).
type UsageError struct {
	Message string
}

func (e *UsageError) Error() string { return e.Message }

const HelpText = `DAY-0 KIAC + MCA (moteur Go) : Forgejo -> Woodpecker -> GitOps -> Argo CD

  mca-platform day0                                     installation (relançable) ; finalise si le token existe
  mca-platform day0 --platform <macos-kiac|linux-k3s>   sélectionne le profil de plateforme
  mca-platform day0 --finalize                          finalisation seule (après connexion OAuth2 + token)
  mca-platform day0 --finalize-check                    la phase 2 est-elle faite ? (code 0 oui, 1 non)
  mca-platform day0 --reconcile-projects                réconcilie tous les projets du contrat en service
  mca-platform day0 --add-project NAME                  réconcilie un projet déclaré dans le contrat en service
  mca-platform day0 --remove-project NAME               retire le projet NAME
  mca-platform day0 --resume-project NAME REASON        reprend un projet arrêté après rollback
  mca-platform day0 --verify                            contrôles non destructifs (0 ok, 1 échec, 3 LLM indisponible)
  mca-platform day0 --renovate-preflight                essai à blanc Renovate puis activation
  mca-platform day0 --reload ROLE                       publie une image par PR infra-gitops
  mca-platform day0 --trim-nodes                        rend l'espace libéré dans les VM
  mca-platform day0 --reinstall-infra-repo              recrée le dépôt d'infra (CONFIRM_REINSTALL_INFRA)
  mca-platform day0 --update-hosts                      met à jour /etc/hosts sur l'adresse actuelle
  mca-platform day0 --platforms-check                   vérifie qu'aucune plateforme ne gêne l'autre
  mca-platform day0 --adopt-platform                    rattache la plateforme au dossier courant
  mca-platform day0 --destroy                           destruction complète (CONFIRM_DESTROY=<cluster>)
  mca-platform day0 --help                              affiche cette aide
`

var envKeyRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// ParseArgs analyse les arguments CLI du Day-0 conformément à C-112.
// Toute erreur d'usage renvoie *UsageError (code de sortie 2).
func ParseArgs(args []string) (*Options, error) {
	opts := &Options{
		Mode:     ModeInstall,
		Platform: PlatformMacOSKiac,
	}

	// Extraire les options globales (--platform, --root) quelle que soit leur position.
	filtered := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--platform":
			if i+1 >= len(args) {
				return nil, &UsageError{"--platform demande une valeur (macos-kiac ou linux-k3s)"}
			}
			i++
			p, err := parsePlatform(args[i])
			if err != nil {
				return nil, err
			}
			opts.Platform = p
			opts.PlatformExplicit = true
		case strings.HasPrefix(a, "--platform="):
			p, err := parsePlatform(strings.TrimPrefix(a, "--platform="))
			if err != nil {
				return nil, err
			}
			opts.Platform = p
			opts.PlatformExplicit = true
		case a == "--root":
			if i+1 >= len(args) {
				return nil, &UsageError{"--root demande un dossier"}
			}
			i++
			opts.RootDir = args[i]
		case strings.HasPrefix(a, "--root="):
			opts.RootDir = strings.TrimPrefix(a, "--root=")
		default:
			filtered = append(filtered, a)
		}
	}

	if len(filtered) == 0 {
		return opts, nil
	}

	first := filtered[0]
	rest := filtered[1:]

	switch first {
	case "-h", "--help":
		opts.Mode = ModeHelp
		return opts, nil
	case "--adopt-platform":
		opts.Mode = ModeAdopt
	case "--finalize":
		if len(rest) > 0 {
			return nil, &UsageError{fmt.Sprintf("Option inconnue : %s (voir --help)", rest[0])}
		}
		opts.Mode = ModeFinalize
	case "--finalize-check":
		if len(rest) > 0 {
			return nil, &UsageError{fmt.Sprintf("Option inconnue : %s (voir --help)", rest[0])}
		}
		opts.Mode = ModeFinalizeCheck
	case "--verify":
		if len(rest) > 0 {
			return nil, &UsageError{fmt.Sprintf("Option inconnue : %s (voir --help)", rest[0])}
		}
		opts.Mode = ModeVerify
	case "--reload-controller":
		if len(rest) != 0 {
			return nil, &UsageError{"--reload-controller ne prend pas d’argument"}
		}
		opts.Mode, opts.ReloadRole = ModeReload, "controller"
	case "--reload":
		if len(rest) != 1 || ReloadImageKey(rest[0]) == "" {
			return nil, &UsageError{"--reload exige un rôle : controller, ci-tools, repair-node, ui-runner, renovate ou restore"}
		}
		opts.Mode, opts.ReloadRole = ModeReload, rest[0]
	case "--reinstall-infra-repo":
		opts.Mode = ModeReinstall
	case "--renovate-preflight":
		opts.Mode = ModeRenovatePreflight
	case "--trim-nodes":
		opts.Mode = ModeTrim
	case "--update-hosts":
		opts.Mode = ModeHosts
	case "--platforms-check":
		opts.Mode = ModePlatformsCheck
	case "--reconcile-projects":
		if len(rest) > 0 {
			return nil, &UsageError{fmt.Sprintf("Option inconnue : %s (voir --help)", rest[0])}
		}
		opts.Mode = ModeReconcile
	case "--add-project":
		if len(rest) < 1 || strings.TrimSpace(rest[0]) == "" {
			return nil, &UsageError{"--add-project demande un nom de projet"}
		}
		if len(rest) > 1 {
			return nil, &UsageError{fmt.Sprintf("Option inconnue : %s (voir --help)", rest[1])}
		}
		opts.Mode = ModeReconcile
		opts.ProjectArg = rest[0]
	case "--remove-project":
		if len(rest) < 1 || strings.TrimSpace(rest[0]) == "" {
			return nil, &UsageError{"--remove-project demande un nom de projet"}
		}
		opts.Mode = ModeRemoveProject
		opts.ProjectArg = rest[0]
	case "--resume-project":
		if len(rest) < 1 || strings.TrimSpace(rest[0]) == "" {
			return nil, &UsageError{"--resume-project demande un nom de projet"}
		}
		if len(rest) < 2 || strings.TrimSpace(rest[1]) == "" {
			return nil, &UsageError{"--resume-project demande une raison (journalisée)"}
		}
		opts.Mode = ModeResume
		opts.ProjectArg = rest[0]
		opts.ResumeReason = rest[1]
	case "--destroy", "--teardown":
		if len(rest) != 0 {
			return nil, &UsageError{"--destroy et --teardown ne prennent aucun argument."}
		}
		opts.Mode = ModeDestroy
	default:
		return nil, &UsageError{fmt.Sprintf("Option inconnue : %s (voir --help)", first)}
	}

	return opts, nil
}

func parsePlatform(v string) (PlatformProfile, error) {
	switch PlatformProfile(strings.TrimSpace(v)) {
	case PlatformMacOSKiac, PlatformProfile("mac-kiac"):
		return PlatformMacOSKiac, nil
	case PlatformLinuxK3s:
		return PlatformLinuxK3s, nil
	default:
		return "", &UsageError{fmt.Sprintf("Profil de plateforme invalide : %q (attendu : macos-kiac ou linux-k3s)", v)}
	}
}

// ParseEnvFile lit un fichier de variables (NOM=valeur ou export NOM=valeur) sans évaluation shell.
// Les valeurs déjà présentes dans dst ne sont jamais écrasées (priorité à l'environnement, C-112).
func ParseEnvFile(path string, dst map[string]string, home string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer func() { _ = f.Close() }()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "export ") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		}
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		if !envKeyRe.MatchString(key) {
			continue
		}
		val := strings.TrimSpace(line[eq+1:])
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		val = strings.ReplaceAll(val, "${HOME}", home)
		if _, exists := dst[key]; !exists {
			dst[key] = val
		}
	}
	return sc.Err()
}

// DetectRootDir résout la racine du dépôt MCA.
func DetectRootDir(explicit string, env map[string]string) string {
	if explicit != "" {
		if abs, err := filepath.Abs(explicit); err == nil {
			return abs
		}
		return explicit
	}
	if v := env["MCA_PLATFORM_DIR"]; v != "" {
		if abs, err := filepath.Abs(v); err == nil {
			return abs
		}
		return v
	}
	if wd, err := os.Getwd(); err == nil {
		// Remonter si l'on est dans code/ ou un sous-dossier du dépôt.
		d := wd
		for i := 0; i < 6; i++ {
			if _, err := os.Stat(filepath.Join(d, "config", "mca.env")); err == nil {
				return d
			}
			parent := filepath.Dir(d)
			if parent == d {
				break
			}
			d = parent
		}
		return wd
	}
	return "."
}

// CurrentEnvMap retourne l'environnement courant du processus sous forme de map.
func CurrentEnvMap() map[string]string {
	m := map[string]string{}
	for _, kv := range os.Environ() {
		if eq := strings.IndexByte(kv, '='); eq > 0 {
			m[kv[:eq]] = kv[eq+1:]
		}
	}
	return m
}

// LoadConfig charge la configuration complète du Day-0 en respectant les priorités (C-112) :
// variables d'environnement > ENV_FILE (config/mca.env) > SECRETS_FILE > défauts.
func LoadConfig(opts *Options, processEnv map[string]string) (*Config, error) {
	env := make(map[string]string, len(processEnv)+32)
	for k, v := range processEnv {
		env[k] = v
	}
	home := env["HOME"]
	if home == "" {
		home, _ = os.UserHomeDir()
	}

	rootDir := DetectRootDir(opts.RootDir, env)

	envFile := env["ENV_FILE"]
	if envFile == "" {
		envFile = filepath.Join(rootDir, "config", "mca.env")
	}
	secretsDir := filepath.Join(rootDir, ".local", "secrets")
	secretsFile := env["SECRETS_FILE"]
	if secretsFile == "" {
		secretsFile = filepath.Join(secretsDir, "mca.secrets.env")
	}

	if err := ParseEnvFile(envFile, env, home); err != nil {
		return nil, err
	}
	if err := ParseEnvFile(secretsFile, env, home); err != nil {
		return nil, err
	}

	platform := opts.Platform
	if !opts.PlatformExplicit {
		if p := env["MCA_PLATFORM"]; p != "" {
			parsed, err := parsePlatform(p)
			if err != nil {
				return nil, err
			}
			platform = parsed
		}
	}

	clusterName := envOr(env, "CLUSTER_NAME", "mca-cluster")
	kubeCtx := env["KUBE_CONTEXT"]
	if kubeCtx == "" {
		if platform == PlatformLinuxK3s {
			kubeCtx = "default"
		} else {
			kubeCtx = "mca-cluster-context"
		}
	}
	kubeCacheDir := env["MCA_KUBE_CACHE_DIR"]
	if kubeCacheDir == "" {
		kubeCacheDir = filepath.Join(os.TempDir(), "mca-kubecache-"+sanitizeCacheSegment(clusterName))
	}

	stateFile := env["MCA_STATE_FILE"]
	if stateFile == "" {
		stateFile = filepath.Join(rootDir, ".local", "state", "mca-state.json")
	}
	wpTokenFile := env["WOODPECKER_TOKEN_FILE"]
	if wpTokenFile == "" {
		wpTokenFile = filepath.Join(secretsDir, "woodpecker-token.txt")
	}
	projectsFile := env["PROJECTS_CONFIG_FILE"]
	if projectsFile == "" {
		projectsFile = filepath.Join(rootDir, "config", "projects.yaml")
	}
	imagesDir := env["IMAGES_DIR"]
	if imagesDir == "" {
		imagesDir = filepath.Join(rootDir, ".local", "offline-images")
	}
	omlxKeyFile := env["OMLX_API_KEY_FILE"]
	if omlxKeyFile == "" {
		omlxKeyFile = filepath.Join(home, ".omlx", "api_key")
	}
	llmKeyFile := env["LLM_API_KEY_FILE"]
	if llmKeyFile == "" {
		llmKeyFile = omlxKeyFile
	}

	cfg := &Config{
		RootDir:     rootDir,
		EnvFile:     envFile,
		SecretsDir:  secretsDir,
		SecretsFile: secretsFile,
		StateFile:   stateFile,
		ImagesDir:   imagesDir,
		Manifest:    filepath.Join(imagesDir, "images.txt"),
		ValuesFile:  filepath.Join(rootDir, "config", "forgejo-values.yaml"),

		Platform: platform,

		ClusterName:  clusterName,
		KubeContext:  kubeCtx,
		KiacContext:  "kiac-" + clusterName,
		KubeCacheDir: kubeCacheDir,

		RecreateCluster: env["RECREATE_CLUSTER"] == "1",
		ConfirmRecreate: env["CONFIRM_RECREATE"],

		OMLXBaseURL:      env["OMLX_BASE_URL"],
		OMLXCodeModel:    env["OMLX_CODE_MODEL"],
		OMLXUIModel:      env["OMLX_UI_MODEL"],
		OMLXAPIKeyFile:   omlxKeyFile,
		OMLXAllowCIDR:    env["OMLX_ALLOW_CIDR"],
		LLMBaseURL:       env["LLM_BASE_URL"],
		LLMCodeModel:     firstNonEmpty(env["LLM_CODE_MODEL"], env["LLM_MODEL"]),
		LLMUIModel:       firstNonEmpty(env["LLM_UI_MODEL"], env["LLM_MODEL"]),
		LLMAPIKeyFile:    llmKeyFile,
		LLMAllowCIDR:     env["LLM_ALLOW_CIDR"],
		SkipLLMPreflight: env["SKIP_LLM_PREFLIGHT"] == "1",

		MaxFixAttempts:          envInt(env, "MAX_FIX_ATTEMPTS", 3),
		MaxAgentSteps:           envInt(env, "MAX_AGENT_STEPS", 40),
		AgentTimeoutSeconds:     envInt(env, "AGENT_TIMEOUT_SECONDS", 1800),
		InfraRetryLimit:         envInt(env, "INFRA_RETRY_LIMIT", 2),
		RenovateIntervalMinutes: envInt(env, "RENOVATE_INTERVAL_MINUTES", 15),
		OSVDBCheckMinutes:       envInt(env, "OSV_DB_CHECK_MINUTES", 0),
		OSVDBAlertHours:         envInt(env, "OSV_DB_ALERT_HOURS", 12),
		ControllerPollSeconds:   envInt(env, "CONTROLLER_POLL_SECONDS", 60),
		MaxConcurrentFixes:      envInt(env, "MAX_CONCURRENT_FIXES", 1),
		MaxConcurrentPreviews:   envInt(env, "MAX_CONCURRENT_PREVIEWS", 1),
		ArtifactRetentionDays:   envInt(env, "ARTIFACT_RETENTION_DAYS", 14),

		WoodpeckerTokenFile: wpTokenFile,
		ProjectsConfigFile:  projectsFile,
		DemoEnabled:         envOr(env, "DEMO_ENABLED", "1") == "1",
		NodeRestartMode:     envOr(env, "NODE_RESTART_MODE", "auto"),
		ForceImageLoad:      env["FORCE_IMAGE_LOAD"] == "1",
		LocalContract:       env["MCA_LOCAL_CONTRACT"] == "1",

		ForgejoHost:        "forgejo.mca.local",
		WoodpeckerHost:     "woodpecker.mca.local",
		SonarQubeHost:      "sonarqube.mca.local",
		ArgoCDHost:         "argocd.mca.local",
		GatewayNS:          envOr(env, "GATEWAY_NS", defaultGatewayNS(platform)),
		GatewayName:        envOr(env, "GATEWAY_NAME", defaultGatewayName(platform)),
		AdminUser:          "ci-admin",
		AdminPass:          envOr(env, "FORGEJO_ADMIN_PASSWORD", "ChangeMe123!"),
		AdminEmail:         "ci-admin@example.local",
		SonarAdminPass:     envOr(env, "SONAR_ADMIN_PASSWORD", "SonarChangeMe123!"),
		ControllerUser:     "mca-controller",
		RenovateUser:       "renovate-bot",
		InfraRevision:      "main",
		InfraCheckContext:  "ci/woodpecker/pr/infra-check",
		PlatformValuesRepo: "platform-values",
		InfraApps: []string{
			"mca-root", "mca-services",
			"woodpecker-app", "woodpecker-mca-agent", "woodpecker-resources",
			"sonarqube-app", "sonarqube-resources",
		},

		ForgejoChartVersion: "17.1.6",
		ArgoCDChartVersion:  "7.6.4",
		ForgejoImage:        "code.forgejo.org/forgejo/forgejo:16.0.2-rootless",
		AlpineImage:         "docker.io/library/alpine:3.19.1",
		RenovateImage:       "ghcr.io/renovatebot/renovate:44.264.1",

		JalonsEnabled:    env["MCA_JALONS"] == "1",
		GitOpsManaged:    env["GITOPS_MANAGED"] == "1",
		ConfirmReinstall: env["CONFIRM_REINSTALL_INFRA"],
		MacHostsFile:     envOr(env, "MCA_MAC_HOSTS_FILE", "/etc/hosts"),
		TraefikLBIP:      env["TRAEFIK_LB_IP"],

		Env: env,
	}

	// Déduire OMLX_ALLOW_CIDR si l'hôte de l'URL LLM/oMLX est une IPv4 littérale.
	if cfg.OMLXAllowCIDR == "" && cfg.OMLXBaseURL != "" {
		if ip := extractIPv4Host(cfg.OMLXBaseURL); ip != "" {
			cfg.OMLXAllowCIDR = ip + "/32"
		}
	}
	if cfg.LLMAllowCIDR == "" && cfg.LLMBaseURL != "" {
		if ip := extractIPv4Host(cfg.LLMBaseURL); ip != "" {
			cfg.LLMAllowCIDR = ip + "/32"
		}
	}

	return cfg, nil
}

func defaultGatewayNS(p PlatformProfile) string {
	if p == PlatformLinuxK3s {
		return "kube-system"
	}
	return "kiac-gateway"
}

func defaultGatewayName(p PlatformProfile) string {
	if p == PlatformLinuxK3s {
		return "traefik"
	}
	return "kiac"
}

// EffectiveLLMBaseURL retourne l'URL OpenAI-compatible active selon le profil de plateforme.
func (c *Config) EffectiveLLMBaseURL() string {
	if c.Platform == PlatformLinuxK3s {
		return firstNonEmpty(c.LLMBaseURL, c.OMLXBaseURL)
	}
	return firstNonEmpty(c.OMLXBaseURL, c.LLMBaseURL)
}

// EffectiveLLMCodeModel retourne le modèle de réparation actif.
func (c *Config) EffectiveLLMCodeModel() string {
	if c.Platform == PlatformLinuxK3s {
		return firstNonEmpty(c.LLMCodeModel, c.OMLXCodeModel)
	}
	return firstNonEmpty(c.OMLXCodeModel, c.LLMCodeModel)
}

// EffectiveLLMUIModel retourne le modèle UI actif.
func (c *Config) EffectiveLLMUIModel() string {
	if c.Platform == PlatformLinuxK3s {
		return firstNonEmpty(c.LLMUIModel, c.OMLXUIModel, c.EffectiveLLMCodeModel())
	}
	return firstNonEmpty(c.OMLXUIModel, c.LLMUIModel)
}

// EffectiveLLMAllowCIDR retourne le CIDR autorisé pour les workers.
func (c *Config) EffectiveLLMAllowCIDR() string {
	if c.Platform == PlatformLinuxK3s {
		return c.LLMAllowCIDR
	}
	return firstNonEmpty(c.OMLXAllowCIDR, c.LLMAllowCIDR)
}

// EffectiveLLMAPIKeyFile retourne le chemin du fichier de clé API LLM/oMLX actif.
func (c *Config) EffectiveLLMAPIKeyFile() string {
	if c.Platform == PlatformLinuxK3s {
		return firstNonEmpty(c.LLMAPIKeyFile, c.OMLXAPIKeyFile)
	}
	return firstNonEmpty(c.OMLXAPIKeyFile, c.LLMAPIKeyFile)
}

// KubectlArgs préfixe systématiquement --context et --cache-dir propres à la plateforme (C-112).
func (c *Config) KubectlArgs(args ...string) []string {
	out := make([]string, 0, len(args)+4)
	out = append(out, "--context", c.KubeContext, "--cache-dir", c.KubeCacheDir)
	out = append(out, args...)
	return out
}

// KubectlArgsForContext préfixe --context et --cache-dir dédiés pour un contexte spécifique (ex. peer).
func (c *Config) KubectlArgsForContext(kubeCtx string, args ...string) []string {
	cacheDir := filepath.Join(os.TempDir(), "mca-kubecache-"+sanitizeCacheSegment(kubeCtx))
	out := make([]string, 0, len(args)+4)
	out = append(out, "--context", kubeCtx, "--cache-dir", cacheDir)
	out = append(out, args...)
	return out
}

// LoadLocalImageRefs lit les lignes `LOCALIMAGE<TAB>rôle<TAB>référence` dans versions.lock.
func (c *Config) LoadLocalImageRefs() error {
	lockPath := filepath.Join(c.ImagesDir, "versions.lock")
	data, err := os.ReadFile(lockPath)
	if err != nil {
		return fmt.Errorf("versions.lock introuvable (%s) : %w", lockPath, err)
	}
	refs := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		parts := strings.Split(strings.TrimRight(line, "\r"), "\t")
		if len(parts) >= 3 && parts[0] == "LOCALIMAGE" {
			refs[parts[1]] = strings.TrimSpace(parts[2])
		}
	}
	c.Images.Controller = firstNonEmpty(refs["controller"], refs["controller-go"])
	c.Images.CITools = firstNonEmpty(refs["ci-tools"], refs["ci-tools-go"])
	c.Images.RepairNode = firstNonEmpty(refs["repair-node"], refs["repair-node-go"], refs["worker-go"])
	c.Images.UIRunner = firstNonEmpty(refs["ui-runner"], refs["ui-runner-go"], refs["ui-worker-go"])
	c.Images.SonarScanner = firstNonEmpty(refs["sonar-scanner"], refs["sonar-scanner-go"])
	c.Images.Renovate = firstNonEmpty(refs["renovate"], refs["renovate-go"], c.RenovateImage)
	c.Images.Restore = firstNonEmpty(refs["restore"], refs["restore-go"])
	c.Images.SonarGate = firstNonEmpty(refs["sonar-gate"], refs["sonar-gate-go"])
	c.Images.Alpine = firstNonEmpty(refs["alpine"], c.AlpineImage)
	for role, ref := range map[string]string{
		"controller":    c.Images.Controller,
		"ci-tools":      c.Images.CITools,
		"repair-node":   c.Images.RepairNode,
		"sonar-scanner": c.Images.SonarScanner,
	} {
		if ref == "" {
			return fmt.Errorf("référence de l'image locale '%s' absente de %s", role, lockPath)
		}
	}
	return nil
}

// NormalizeContext renomme `kiac-<cluster>` en `<CTX>` et répare un current-context orphelin
// sans jamais écraser un autre contexte choisi par l'utilisateur (C-112, test_kube_context.sh).
func NormalizeContext(ctx context.Context, cfg *Config, r Runner) error {
	if cfg.Platform == PlatformLinuxK3s {
		return nil
	}
	curOut, _, _ := r.Run(ctx, "kubectl", "config", "current-context")
	cur := strings.TrimSpace(curOut)

	listOut, _, err := r.Run(ctx, "kubectl", "config", "get-contexts", "-o", "name")
	if err != nil {
		return nil
	}
	contexts := splitNonEmptyLines(listOut)
	hasKiac := containsLine(contexts, cfg.KiacContext)
	hasCtx := containsLine(contexts, cfg.KubeContext)

	if hasKiac {
		if _, stderr, err := r.Run(ctx, "kubectl", "config", "set-context", cfg.KubeContext,
			"--cluster="+cfg.KiacContext, "--user="+cfg.KiacContext); err != nil {
			return fmt.Errorf("kubectl set-context %s : %w (%s)", cfg.KubeContext, err, strings.TrimSpace(stderr))
		}
		if _, stderr, err := r.Run(ctx, "kubectl", "config", "delete-context", cfg.KiacContext); err != nil {
			return fmt.Errorf("kubectl delete-context %s : %w (%s)", cfg.KiacContext, err, strings.TrimSpace(stderr))
		}
		hasCtx = true
	}

	if cur == cfg.KiacContext && hasCtx {
		if _, stderr, err := r.Run(ctx, "kubectl", "config", "use-context", cfg.KubeContext); err != nil {
			return fmt.Errorf("kubectl use-context %s : %w (%s)", cfg.KubeContext, err, strings.TrimSpace(stderr))
		}
	}
	return nil
}

// ForgetContext supprime le contexte, le cluster et l'utilisateur de la plateforme,
// et enlève current-context uniquement s'il pointait sur cette plateforme (C-112, test_kube_context.sh).
func ForgetContext(ctx context.Context, cfg *Config, r Runner) {
	curOut, _, _ := r.Run(ctx, "kubectl", "config", "current-context")
	cur := strings.TrimSpace(curOut)

	_, _, _ = r.Run(ctx, "kubectl", "config", "delete-context", cfg.KubeContext)
	_, _, _ = r.Run(ctx, "kubectl", "config", "delete-context", cfg.KiacContext)
	_, _, _ = r.Run(ctx, "kubectl", "config", "delete-cluster", cfg.KiacContext)
	_, _, _ = r.Run(ctx, "kubectl", "config", "delete-user", cfg.KiacContext)

	if cur != "" && (cur == cfg.KubeContext || cur == cfg.KiacContext) {
		_, _, _ = r.Run(ctx, "kubectl", "config", "unset", "current-context")
	}
}

// HasContext indique si le contexte Kubernetes de la plateforme existe dans le kubeconfig.
func HasContext(ctx context.Context, cfg *Config, r Runner) bool {
	out, _, err := r.Run(ctx, "kubectl", "config", "get-contexts", "-o", "name")
	if err != nil {
		return false
	}
	return containsLine(splitNonEmptyLines(out), cfg.KubeContext)
}

func envOr(env map[string]string, key, def string) string {
	if v := env[key]; v != "" {
		return v
	}
	return def
}

func envInt(env map[string]string, key string, def int) int {
	if v := strings.TrimSpace(env[key]); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func extractIPv4Host(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	h := u.Hostname()
	if isValidIPv4(h) {
		return h
	}
	return ""
}

func sanitizeCacheSegment(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "default"
	}
	return b.String()
}

func splitNonEmptyLines(s string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		l = strings.TrimSpace(l)
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

func containsLine(lines []string, target string) bool {
	for _, l := range lines {
		if l == target {
			return true
		}
	}
	return false
}
