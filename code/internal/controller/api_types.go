package controller

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/brainztorm/mca/code/internal/core"
	"github.com/brainztorm/mca/code/internal/store"
)

// ---------------------------------------------------------------------------------------------- Types de frontière HTTP

// FlexInt64 accepte un entier JSON ou une chaîne numérique (comme `int(v)` en Python sur les corps HTTP).
type FlexInt64 struct {
	Value int64
	Set   bool
}

func (f *FlexInt64) UnmarshalJSON(data []byte) error {
	t := bytes.TrimSpace(data)
	if len(t) == 0 || bytes.Equal(t, []byte("null")) {
		f.Value = 0
		f.Set = false
		return nil
	}
	if t[0] == '"' {
		var s string
		if err := json.Unmarshal(t, &s); err != nil {
			return err
		}
		s = strings.TrimSpace(s)
		if s == "" {
			f.Value = 0
			f.Set = false
			return nil
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid literal for int(): %q", s)
		}
		f.Value = n
		f.Set = true
		return nil
	}
	var n int64
	if err := json.Unmarshal(t, &n); err == nil {
		f.Value = n
		f.Set = true
		return nil
	}
	var fl float64
	if err := json.Unmarshal(t, &fl); err == nil {
		f.Value = int64(fl)
		f.Set = true
		return nil
	}
	return fmt.Errorf("invalid literal for int(): %s", string(t))
}

// ValidationErrorItem reproduit le format d'erreur 422 de FastAPI.
type ValidationErrorItem struct {
	Type  string         `json:"type"`
	Loc   []any          `json:"loc"`
	Msg   string         `json:"msg"`
	Input any            `json:"input"`
	Ctx   *ValidationCtx `json:"ctx,omitempty"`
}

// ValidationCtx porte le détail `ctx.error` des erreurs `json_invalid` de FastAPI.
type ValidationCtx struct {
	Error string `json:"error"`
}

// ValidationErrorResponse est le corps d'une réponse 422 FastAPI.
type ValidationErrorResponse struct {
	Detail []ValidationErrorItem `json:"detail"`
}

// JSONField représente une paire clé/valeur ordonnée pour les petites réponses JSON d'erreur ou de statut.
type JSONField struct {
	Key   string
	Value any
}

// OrderedJSON sérialise une liste de champs typés dans leur ordre exact.
type OrderedJSON []JSONField

func (o OrderedJSON) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, f := range o {
		if i > 0 {
			buf.WriteByte(',')
		}
		kb, err := json.Marshal(f.Key)
		if err != nil {
			return nil, err
		}
		vb, err := json.Marshal(f.Value)
		if err != nil {
			return nil, err
		}
		buf.Write(kb)
		buf.WriteByte(':')
		buf.Write(vb)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// ---------------------------------------------------------------------------------------------- Payloads HTTP entrants

// CandidateBaseRequest contient les champs communs des appels CI du pipeline candidat.
type CandidateBaseRequest struct {
	Repo     string    `json:"repo"`
	SHA      string    `json:"sha"`
	PR       FlexInt64 `json:"pr"`
	Pipeline FlexInt64 `json:"pipeline"`
	Status   string    `json:"status"`
}

// PreviewBodyRequest est le corps JSON de `POST /api/preview`.
type PreviewBodyRequest struct {
	Repo     string    `json:"repo"`
	SHA      string    `json:"sha"`
	PR       FlexInt64 `json:"pr"`
	Pipeline FlexInt64 `json:"pipeline"`
	Digest   string    `json:"digest"`
}

// UIAgentBodyRequest est le corps JSON de `POST /api/ui-agent`.
type UIAgentBodyRequest struct {
	Repo     string    `json:"repo"`
	SHA      string    `json:"sha"`
	PR       FlexInt64 `json:"pr"`
	Pipeline FlexInt64 `json:"pipeline"`
	Digest   string    `json:"digest"`
	URL      string    `json:"url"`
}

// MainVerifyRequest est le corps JSON de `POST /api/main/verify`.
type MainVerifyRequest struct {
	Repo     string    `json:"repo"`
	SHA      string    `json:"sha"`
	Pipeline FlexInt64 `json:"pipeline"`
}

// WorkerPatchRequest est le corps JSON de `POST /api/worker/patch`.
type WorkerPatchRequest struct {
	Status  string          `json:"status"`
	Diff    string          `json:"diff"`
	Summary string          `json:"summary"`
	Reason  json.RawMessage `json:"reason"`
	Outcome string          `json:"outcome"`
}

// UIReportCandidate identifie le candidat inspecté par le worker UI.
type UIReportCandidate struct {
	SHA    string `json:"sha"`
	Digest string `json:"digest"`
}

// UIReportCheck décrit une observation attendue dans un parcours UI.
type UIReportCheck struct {
	Text  string `json:"text"`
	Found bool   `json:"found"`
}

// UIReportJourney résume l'exécution d'un parcours UI.
type UIReportJourney struct {
	ID          string          `json:"id"`
	Executed    bool            `json:"executed"`
	Screenshots []string        `json:"screenshots"`
	Checks      []UIReportCheck `json:"checks"`
}

// UIReportRequest est le corps JSON de `POST /api/worker/ui-report`.
type UIReportRequest struct {
	Status                string             `json:"status"`
	Reason                string             `json:"reason"`
	Candidate             *UIReportCandidate `json:"candidate"`
	Journeys              []UIReportJourney  `json:"journeys"`
	ConsoleErrorsBlocking bool               `json:"console_errors_blocking"`
}

// ResumeProjectRequest est le corps JSON de `POST /api/admin/resume-project`.
type ResumeProjectRequest struct {
	Project string `json:"project"`
	Reason  string `json:"reason"`
}

// ForgetProjectRequest est le corps JSON de `POST /api/admin/forget-project`.
type ForgetProjectRequest struct {
	Project string `json:"project"`
	Reason  string `json:"reason"`
}

// PlatformPauseRequest est le corps JSON de `POST /api/admin/platform-pause`.
type PlatformPauseRequest struct {
	Action string `json:"action"`
	Par    string `json:"par"`
}

// ---------------------------------------------------------------------------------------------- Payloads HTTP sortants

// StateVolumeUsage résume l'occupation du volume d'état dans `/healthz`.
type StateVolumeUsage struct {
	UsedPct        int64 `json:"used_pct"`
	FreeMB         int64 `json:"free_mb"`
	TotalMB        int   `json:"total_mb"`
	StateJSONBytes int64 `json:"state_json_bytes"`
}

// HealthzResponse est la réponse de `GET /healthz`.
type HealthzResponse struct {
	Status          string           `json:"status"`
	SignatureKey    bool             `json:"signature_key"`
	WoodpeckerToken bool             `json:"woodpecker_token"`
	Accelerated     bool             `json:"accelerated"`
	Paused          bool             `json:"paused"`
	StateVolume     StateVolumeUsage `json:"state_volume"`
}

// DebtPackageSummary résume les vulnérabilités d'un paquet dans `/api/state`.
type DebtPackageSummary struct {
	Package         string `json:"package"`
	Version         string `json:"version"`
	Vulnerabilities int    `json:"vulnerabilities"`
}

// SecurityDebtView est la synthèse de dette de sécurité par projet dans `GET /api/state`.
type SecurityDebtView struct {
	Vulnerabilities int                  `json:"vulnerabilities"`
	Excepted        int                  `json:"excepted"`
	QualityIssues   int                  `json:"quality_issues"`
	WaitingPRs      []int64              `json:"waiting_prs"`
	OverdueFixable  int                  `json:"overdue_fixable"`
	UndeployedPR    *int64               `json:"undeployed_pr"`
	UndeployedCause *string              `json:"undeployed_cause"`
	LastScan        *store.Timestamp     `json:"last_scan"`
	ScanError       *string              `json:"scan_error"`
	Packages        []DebtPackageSummary `json:"packages"`
	LockRefresh     *store.LockRefresh   `json:"lock_refresh"`
}

// StateViewResponse est la réponse de `GET /api/state`.
type StateViewResponse struct {
	Tasks           map[string]*store.Task                 `json:"tasks"`
	Baselines       map[string]*store.Baseline             `json:"baselines"`
	Halted          map[string]store.HaltedEntry           `json:"halted"`
	AdminLog        []store.AdminLogEntry                  `json:"admin_log"`
	Accelerated     bool                                   `json:"accelerated"`
	Violations      []store.Violation                      `json:"violations"`
	Reference       map[string]*store.ReferenceEntry       `json:"reference"`
	Renovate        *store.RenovateState                   `json:"renovate"`
	PlatformPause   *store.PlatformPause                   `json:"platform_pause"`
	SecurityDebt    map[string]SecurityDebtView            `json:"security_debt"`
}

// EvidenceMeta résume une preuve déposée dans le registre générique Forgejo.
type EvidenceMeta = store.EvidenceRecord

// ---------------------------------------------------------------------------------------------- API Forgejo

type ForgejoUser struct {
	Login string `json:"login"`
}

type ForgejoRepoRef struct {
	ID int64 `json:"id"`
}

type ForgejoPRRef struct {
	SHA  string          `json:"sha"`
	Ref  string          `json:"ref"`
	Repo *ForgejoRepoRef `json:"repo,omitempty"`
}

type ForgejoLabel struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
}

type ForgejoPR struct {
	Number         int64          `json:"number"`
	Title          string         `json:"title"`
	State          string         `json:"state"`
	CreatedAt      string         `json:"created_at,omitempty"`
	UpdatedAt      string         `json:"updated_at,omitempty"`
	Merged         bool           `json:"merged"`
	Mergeable      *bool          `json:"mergeable"`
	MergeBase      string         `json:"merge_base,omitempty"`
	MergeCommitSHA string         `json:"merge_commit_sha"`
	User           *ForgejoUser   `json:"user"`
	Head           *ForgejoPRRef  `json:"head"`
	Base           *ForgejoPRRef  `json:"base"`
	Labels         []ForgejoLabel `json:"labels"`
}

func (p *ForgejoPR) BaseRepoID() *int64 {
	if p == nil || p.Base == nil || p.Base.Repo == nil || p.Base.Repo.ID == 0 {
		return nil
	}
	id := p.Base.Repo.ID
	return &id
}

func (p *ForgejoPR) HeadSHA() string {
	if p == nil || p.Head == nil {
		return ""
	}
	return p.Head.SHA
}

func (p *ForgejoPR) HeadRef() string {
	if p == nil || p.Head == nil {
		return ""
	}
	return p.Head.Ref
}

func (p *ForgejoPR) BaseSHA() string {
	if p == nil || p.Base == nil {
		return ""
	}
	return p.Base.SHA
}

func (p *ForgejoPR) UserLogin() string {
	if p == nil || p.User == nil {
		return ""
	}
	return p.User.Login
}

func (p *ForgejoPR) HasLabel(name string) bool {
	if p == nil {
		return false
	}
	for _, l := range p.Labels {
		if l.Name == name {
			return true
		}
	}
	return false
}

type ForgejoBranch struct {
	Name   string             `json:"name"`
	Commit *ForgejoBranchHead `json:"commit"`
}

type ForgejoBranchHead struct {
	ID string `json:"id"`
}

type ForgejoPRFile struct {
	Filename string `json:"filename"`
}

type ForgejoCommitAuthor struct {
	Name string `json:"name"`
}

type ForgejoCommitDetail struct {
	Author *ForgejoCommitAuthor `json:"author"`
}

type ForgejoCommitFile struct {
	Filename string `json:"filename"`
}

type ForgejoCommit struct {
	SHA    string               `json:"sha"`
	Commit *ForgejoCommitDetail `json:"commit"`
	Files  []ForgejoCommitFile  `json:"files"`
}

type ForgejoCompare struct {
	TotalCommits int64 `json:"total_commits"`
}

type ForgejoIssue struct {
	Number int64  `json:"number"`
	Title  string `json:"title"`
	State  string `json:"state"`
}

type ForgejoPackage struct {
	Name      string `json:"name"`
	Version   string `json:"version"`
	CreatedAt string `json:"created_at"`
}

type ForgejoStatusRequest struct {
	State       string `json:"state"`
	Context     string `json:"context"`
	Description string `json:"description"`
	TargetURL   string `json:"target_url"`
}

type ForgejoLabelCreateRequest struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type ForgejoLabelsAttachRequest struct {
	Labels []int64 `json:"labels"`
}

type ForgejoCommentRequest struct {
	Body string `json:"body"`
}

type ForgejoMergeRequest struct {
	Do                     string `json:"Do"`
	HeadCommitID           string `json:"head_commit_id"`
	ForceMerge             bool   `json:"force_merge"`
	DeleteBranchAfterMerge bool   `json:"delete_branch_after_merge,omitempty"`
}

type ForgejoPRStatePatch struct {
	State string `json:"state"`
}

type ForgejoIssueCreateRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}

type ForgejoIssuePatchRequest struct {
	Body  string `json:"body"`
	State string `json:"state"`
}

// ---------------------------------------------------------------------------------------------- API Woodpecker

type WoodpeckerExtensionPayload struct {
	Repo     *WoodpeckerExtensionRepo     `json:"repo"`
	Pipeline *WoodpeckerExtensionPipeline `json:"pipeline"`
}

type WoodpeckerExtensionRepo struct {
	FullName string `json:"full_name"`
}

type WoodpeckerExtensionPipeline struct {
	Event  string `json:"event"`
	Branch string `json:"branch"`
}

type WoodpeckerConfigItem struct {
	Name string `json:"name"`
	Data string `json:"data"`
}

type WoodpeckerExtensionResponse struct {
	Configs []WoodpeckerConfigItem `json:"configs"`
}

type WoodpeckerRepo struct {
	ID              int64  `json:"id"`
	FullName        string `json:"full_name"`
	RequireApproval string `json:"require_approval"`
}

type WoodpeckerRepoPatch struct {
	RequireApproval string `json:"require_approval"`
}

type WoodpeckerStep struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	State    string `json:"state"`
	ExitCode int    `json:"exit_code"`
}

type WoodpeckerWorkflow struct {
	Children []WoodpeckerStep `json:"children"`
}

type WoodpeckerPipeline struct {
	Number    int64                `json:"number"`
	Status    string               `json:"status"`
	Event     string               `json:"event"`
	Ref       string               `json:"ref"`
	Commit    json.RawMessage      `json:"commit"`
	SHA       string               `json:"sha"`
	Parent    int64                `json:"parent"`
	Created   int64                `json:"created"`
	Started   int64                `json:"started"`
	Finished  int64                `json:"finished"`
	Workflows []WoodpeckerWorkflow `json:"workflows"`
}

func (p *WoodpeckerPipeline) EffectiveSHA() string {
	if p == nil {
		return ""
	}
	if len(p.Commit) > 0 {
		var s string
		if err := json.Unmarshal(p.Commit, &s); err == nil && s != "" {
			return s
		}
		var obj struct {
			SHA string `json:"sha"`
		}
		if err := json.Unmarshal(p.Commit, &obj); err == nil && obj.SHA != "" {
			return obj.SHA
		}
	}
	return p.SHA
}

type WoodpeckerLogEntry struct {
	Data string `json:"data"`
}

// ---------------------------------------------------------------------------------------------- API SonarQube

type SonarCETaskResponse struct {
	Task *SonarCETask `json:"task"`
}

type SonarCETask struct {
	Status       string `json:"status"`
	AnalysisID   string `json:"analysisId"`
	ErrorMessage string `json:"errorMessage"`
}

type SonarQualityGateResponse struct {
	ProjectStatus *SonarProjectStatus `json:"projectStatus"`
}

type SonarProjectStatus struct {
	Status     string           `json:"status"`
	Conditions []SonarCondition `json:"conditions"`
}

type SonarCondition struct {
	Status         string `json:"status"`
	MetricKey      string `json:"metricKey"`
	ActualValue    string `json:"actualValue"`
	ErrorThreshold string `json:"errorThreshold"`
}

type SonarIssuesResponse struct {
	Total  int          `json:"total"`
	Issues []SonarIssue `json:"issues"`
}

type SonarIssue struct {
	Rule      string `json:"rule"`
	Severity  string `json:"severity"`
	Type      string `json:"type"`
	Message   string `json:"message"`
	Component string `json:"component"`
	Line      *int   `json:"line"`
}

type SonarHotspotsResponse struct {
	Paging   *SonarPaging   `json:"paging"`
	Hotspots []SonarHotspot `json:"hotspots"`
}

type SonarPaging struct {
	Total int `json:"total"`
}

type SonarMeasure struct {
	Metric string `json:"metric"`
	Value  string `json:"value"`
}

type SonarComponentMeasures struct {
	Measures []SonarMeasure `json:"measures"`
}

type SonarMeasuresResponse struct {
	Component *SonarComponentMeasures `json:"component"`
}

type SonarHotspot struct {
	RuleKey                  string `json:"ruleKey"`
	SecurityCategory         string `json:"securityCategory"`
	VulnerabilityProbability string `json:"vulnerabilityProbability"`
	Message                  string `json:"message"`
	Component                string `json:"component"`
	Line                     int    `json:"line"`
}

type SonarProjectsResponse struct {
	Components []SonarProjectItem `json:"components"`
}

type SonarProjectItem struct {
	Key              string `json:"key"`
	LastAnalysisDate string `json:"lastAnalysisDate"`
}

// ---------------------------------------------------------------------------------------------- API OSV

type OSVQueryPackage struct {
	Name      string `json:"name"`
	Ecosystem string `json:"ecosystem"`
}

type OSVQueryItem struct {
	Version string          `json:"version"`
	Package OSVQueryPackage `json:"package"`
}

type OSVQueryBatchRequest struct {
	Queries []OSVQueryItem `json:"queries"`
}

type OSVQueryVulnRef struct {
	ID string `json:"id"`
}

type OSVQueryBatchResult struct {
	Vulns []OSVQueryVulnRef `json:"vulns"`
}

type OSVQueryBatchResponse struct {
	Results []OSVQueryBatchResult `json:"results"`
}

// ---------------------------------------------------------------------------------------------- Argo CD

type ArgoApp struct {
	Status ArgoAppStatus `json:"status"`
}

type ArgoAppStatus struct {
	Sync   ArgoSyncStatus   `json:"sync"`
	Health ArgoHealthStatus `json:"health"`
}

type ArgoSyncStatus struct {
	Status   string `json:"status"`
	Revision string `json:"revision"`
}

type ArgoHealthStatus struct {
	Status string `json:"status"`
}

// ---------------------------------------------------------------------------------------------- Renovate lockFileMaintenance

type LockFileMaintenanceConfig struct {
	Enabled    bool     `json:"enabled"`
	Schedule   []string `json:"schedule"`
	Automerge  bool     `json:"automerge"`
	PRPriority int      `json:"prPriority"`
}

// ---------------------------------------------------------------------------------------------- Pod CLI

type PodOperationsOutput struct {
	Healthz         json.RawMessage                        `json:"healthz"`
	Halted          map[string]store.HaltedEntry           `json:"halted"`
	PlatformPause   *store.PlatformPause                   `json:"platform_pause"`
	OldPreviews     []string                               `json:"old_previews"`
	ReopenFailed    []string                               `json:"reopen_failed"`
	MaxAge          int64                                  `json:"max_age"`
	Renovate        *store.RenovateState                   `json:"renovate"`
	Now             float64                                `json:"now"`
	Poll            int64                                  `json:"poll"`
}

// Helper pour obtenir la liste des vulnérabilités d'un rapport OSV par ID.
type OSVFullVuln = core.OSVVulnerability
