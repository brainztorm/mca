package controller

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/core"
)

// Config rassemble la configuration lue dans les variables d'environnement au démarrage du contrôleur.
type Config struct {
	StateDir, ProjectsFile, SignatureKeyFile                  string
	ForgejoAPI, ForgejoGit, ForgejoPublic, WoodpeckerAPI      string
	ForgejoToken, APIToken, WoodpeckerToken, OMLXAPIKey       string
	InfraRepo, GitopsRepo, GitopsOwner, ControllerUser        string
	StopUpdatingLabel, EvidenceOwner, OSVAPIURL               string
	SonarURL, SonarToken, LockRefreshBranch                   string
	OMLXBaseURL, OMLXCodeModel, OMLXUIModel                   string
	Accelerated                                               bool
	StateVolumeMB, PollSeconds                                int
	MaxFixAttempts, MaxAgentSteps, AgentTimeoutSeconds        int
	InfraRetryLimit, InfraRetryDelaySeconds                   int
	PromotionRetryMaxSeconds, ReadinessTimeoutOverrideSeconds int
	MergeRetries, ReopenRetrySeconds, PipelineMissingSeconds  int
	ProdScanIntervalSeconds, SecurityReminderSeconds          int
	SonarCETimeoutSeconds, SonarPollSeconds                   int
	SonarProjectMaxAgeSeconds                                 int
	PreviewMaxAgeSeconds, PreviewNoEvidenceGraceSeconds       int
	RenovateIntervalMinutes, LockRefreshRetrySeconds          int
	MaxConcurrentFixes, MaxConcurrentPreviews, RetentionDays  int
	ProdPatchSLASeconds                                       float64
	StartedAt                                                 float64
}

const (
	escalatedLabel         = "mca-escalated"
	debtIssueTitle         = "MCA — dette de sécurité"
	renovateNS             = "mca-system"
	workersNS              = "mca-workers"
	argoNS                 = "argocd"
	publisherName          = "MCA Publisher"
	publisherEmail         = "mca-publisher@mca.local"
	evidencePagesMax       = 200
	mergedShasMax          = 2000
	forgetScanGraceSeconds = 600
	maxPatchBytes          = 200_000
	osvDBLine              = "MCA-OSV-DB "
	osvDBDefaultAlertHours = 12
)

var (
	mergeTransientCodes = map[int]bool{405: true, 429: true, 500: true, 502: true, 503: true, 504: true}
	tolerableSteps      = map[core.TolerableStep]bool{
		core.TolerableStepPlaywrightFixed: true,
		core.TolerableStepUIAgentRequest:  true,
	}
	lockRefreshSettings = LockFileMaintenanceConfig{
		Enabled:    true,
		Schedule:   []string{"at any time"},
		Automerge:  false,
		PRPriority: 10,
	}
)

func env(name, def string) string {
	if v, ok := os.LookupEnv(name); ok {
		return v
	}
	return def
}

func envInt(name string, def int) int {
	if v, err := strconv.Atoi(strings.TrimSpace(env(name, ""))); err == nil {
		return v
	}
	return def
}

// LoadConfig lit la configuration depuis l'environnement.
func LoadConfig() *Config {
	gitopsRepo := env("GITOPS_REPO", "ci-admin/apps-gitops")
	gitopsOwner, _, _ := strings.Cut(gitopsRepo, "/")
	ctlUser := env("CONTROLLER_USER", "mca-controller")
	renovateMin := envInt("RENOVATE_INTERVAL_MINUTES", 15)
	c := &Config{
		StateDir:                        env("MCA_STATE_DIR", "/var/mca-state"),
		ProjectsFile:                    env("PROJECTS_CONFIG_FILE", "/etc/mca/projects.yaml"),
		SignatureKeyFile:                env("WOODPECKER_SIGNATURE_KEY_FILE", "/etc/mca-secrets/woodpecker-public-key.pem"),
		ForgejoAPI:                      env("FORGEJO_API", "http://forgejo-http.forgejo.svc.cluster.local:3000/api/v1"),
		ForgejoGit:                      env("FORGEJO_GIT", "http://forgejo-http.forgejo.svc.cluster.local:3000"),
		ForgejoPublic:                   env("FORGEJO_PUBLIC", "http://forgejo.mca.local"),
		WoodpeckerAPI:                   env("WOODPECKER_API", "http://woodpecker-server.woodpecker.svc.cluster.local:80/api"),
		ForgejoToken:                    env("FORGEJO_TOKEN", ""),
		APIToken:                        env("MCA_API_TOKEN", ""),
		WoodpeckerToken:                 env("WOODPECKER_TOKEN", ""),
		OMLXAPIKey:                      env("OMLX_API_KEY", ""),
		InfraRepo:                       env("INFRA_REPO", "ci-admin/infra-gitops"),
		GitopsRepo:                      gitopsRepo,
		GitopsOwner:                     gitopsOwner,
		ControllerUser:                  ctlUser,
		StopUpdatingLabel:               env("STOP_UPDATING_LABEL", "stop-updating"),
		EvidenceOwner:                   env("EVIDENCE_OWNER", ctlUser),
		OSVAPIURL:                       env("OSV_API_URL", "https://api.osv.dev"),
		SonarURL:                        env("SONAR_URL", "http://sonarqube-sonarqube.sonarqube.svc.cluster.local:9000"),
		SonarToken:                      env("SONAR_TOKEN", ""),
		LockRefreshBranch:               env("LOCK_REFRESH_BRANCH", "renovate/lock-file-maintenance"),
		OMLXBaseURL:                     env("OMLX_BASE_URL", ""),
		OMLXCodeModel:                   env("OMLX_CODE_MODEL", ""),
		OMLXUIModel:                     env("OMLX_UI_MODEL", ""),
		Accelerated:                     env("MCA_ACCELERATED", "0") == "1",
		StateVolumeMB:                   envInt("STATE_VOLUME_MB", 1024),
		PollSeconds:                     envInt("CONTROLLER_POLL_SECONDS", 60),
		MaxFixAttempts:                  envInt("MAX_FIX_ATTEMPTS", 3),
		MaxAgentSteps:                   envInt("MAX_AGENT_STEPS", 40),
		AgentTimeoutSeconds:             envInt("AGENT_TIMEOUT_SECONDS", 1800),
		InfraRetryLimit:                 envInt("INFRA_RETRY_LIMIT", 2),
		InfraRetryDelaySeconds:          envInt("INFRA_RETRY_DELAY_SECONDS", 60),
		PromotionRetryMaxSeconds:        600,
		ReadinessTimeoutOverrideSeconds: envInt("READINESS_TIMEOUT_OVERRIDE_SECONDS", 0),
		MergeRetries:                    envInt("MERGE_RETRIES", 3),
		ReopenRetrySeconds:              2,
		PipelineMissingSeconds:          envInt("PIPELINE_MISSING_SECONDS", 180),
		ProdScanIntervalSeconds:         envInt("PROD_SCAN_INTERVAL_SECONDS", 6*3600),
		SecurityReminderSeconds:         envInt("SECURITY_REMINDER_SECONDS", 6*3600),
		SonarCETimeoutSeconds:           envInt("SONAR_CE_TIMEOUT_SECONDS", 240),
		SonarPollSeconds:                envInt("SONAR_POLL_SECONDS", 3),
		SonarProjectMaxAgeSeconds:       envInt("SONAR_PROJECT_MAX_AGE_SECONDS", 7*86400),
		PreviewMaxAgeSeconds:            envInt("PREVIEW_MAX_AGE_SECONDS", 7200),
		PreviewNoEvidenceGraceSeconds:   envInt("PREVIEW_NO_EVIDENCE_GRACE_SECONDS", 1800),
		RenovateIntervalMinutes:         renovateMin,
		LockRefreshRetrySeconds:         envInt("LOCK_REFRESH_RETRY_SECONDS", 2*renovateMin*60),
		MaxConcurrentFixes:              envInt("MAX_CONCURRENT_FIXES", 1),
		MaxConcurrentPreviews:           envInt("MAX_CONCURRENT_PREVIEWS", 1),
		RetentionDays:                   envInt("ARTIFACT_RETENTION_DAYS", 14),
		ProdPatchSLASeconds:             float64(envInt("PROD_PATCH_SLA_SECONDS", 24*3600)),
		StartedAt:                       float64(time.Now().UnixNano()) / 1e9,
	}
	return c
}
