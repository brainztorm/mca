// Package core rassemble les règles pures de MCA : validation de contrats, politique de chemins,
// évaluation OSV, analyse de dépendances npm, classification d'échecs, rendu de pipelines et signatures.
package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode"

	"github.com/brainztorm/mca/code/internal/yamlcompat"
)

// PolicyMode indique le mode de politique d'un projet.
type PolicyMode string

const (
	PolicyModeStrict        PolicyMode = "strict"
	PolicyModeSecurityFirst PolicyMode = "security-first"
)

// PolicyActor indique l'auteur d'une PR.
type PolicyActor string

const (
	PolicyActorRenovate PolicyActor = "renovate"
	PolicyActorAgent    PolicyActor = "agent"
	PolicyActorHuman    PolicyActor = "human"
)

// OSVMode indique le mode de la porte OSV.
type OSVMode string

const (
	OSVModeAbsolute    OSVMode = "absolute"
	OSVModeProgressive OSVMode = "progressive"
)

// OSVVerdict est le verdict d'une évaluation OSV.
type OSVVerdict string

const (
	OSVVerdictPass     OSVVerdict = "pass"
	OSVVerdictDegraded OSVVerdict = "degraded"
	OSVVerdictFail     OSVVerdict = "fail"
	OSVVerdictUnknown  OSVVerdict = "unknown"
)

// TolerableStep identifie une étape d'interface tolérable en mode security-first.
type TolerableStep string

const (
	TolerableStepPlaywrightFixed TolerableStep = "playwright-fixed"
	TolerableStepUIAgentRequest  TolerableStep = "ui-agent-request"
)

// FailureClass est la classe d'un échec de pipeline.
type FailureClass string

const (
	FailureClassCode     FailureClass = "code"
	FailureClassInfra    FailureClass = "infra"
	FailureClassSecurity FailureClass = "security"
	FailureClassPolicy   FailureClass = "policy"
	FailureClassPreview  FailureClass = "preview"
	FailureClassUIAI     FailureClass = "ui-ai"
	FailureClassQuality  FailureClass = "quality"
	FailureClassUnknown  FailureClass = "unknown"
)

// LocalReplayMode indique quand rejouer Playwright localement pendant une réparation.
type LocalReplayMode string

const (
	LocalReplayAlways  LocalReplayMode = "always"
	LocalReplayUISteps LocalReplayMode = "ui-steps"
)

// MissingImageSettingError signale l'absence d'une variable d'environnement d'image locale au démarrage.
type MissingImageSettingError struct {
	Missing []string
}

func (e *MissingImageSettingError) Error() string {
	return "MissingImageSetting: variables d'environnement absentes ou vides : " +
		strings.Join(e.Missing, ", ") +
		" (le Day-0 les pose depuis versions.lock ; relancer le Day-0 ou --reload-controller)"
}

// ---------------------------------------------------------------------------------------------- Contrats projects.yaml

// ProjectsFile représente le fichier `config/projects.yaml`.
type ProjectsFile struct {
	Version  int       `json:"version,omitempty"`
	Defaults Defaults  `json:"defaults"`
	Projects []Project `json:"projects"`
}

// Defaults rassemble les valeurs par défaut partagées par tous les projets.
type Defaults struct {
	ForgeOwner     string   `json:"forge_owner,omitempty"`
	Registry       string   `json:"registry,omitempty"`
	ProtectedFiles []string `json:"protected_files,omitempty"`
}

// Project représente le contrat typé d'un projet MCA.
type Project struct {
	Name          string           `json:"name"`
	Repo          string           `json:"repo"`
	Enabled       *bool            `json:"enabled,omitempty"`
	DefaultBranch string           `json:"default_branch"`
	Profile       string           `json:"profile,omitempty"`
	Registry      string           `json:"registry,omitempty"`
	Image         string           `json:"image"`
	Dockerfile    string           `json:"dockerfile"`
	Build         BuildConfig      `json:"build"`
	Manifests     []string         `json:"manifests,omitempty"`
	Lockfiles     []string         `json:"lockfiles,omitempty"`
	Runtime       RuntimeConfig    `json:"runtime"`
	GitOps        GitOpsConfig     `json:"gitops"`
	Security      SecurityConfig   `json:"security"`
	Promotion     *PromotionConfig `json:"promotion,omitempty"`
	Limits        LimitsConfig     `json:"limits"`
	Paths         PathsConfig      `json:"paths"`
	Policy        *PolicyConfig    `json:"policy,omitempty"`
	Quality       *QualityConfig   `json:"quality,omitempty"`
	UI            *UIConfig        `json:"ui,omitempty"`

	// RawJSON conserve l'objet JSON brut d'origine pour la validation stricte des contrats (C-001).
	RawJSON json.RawMessage `json:"-"`
}

// IsEnabled indique si le projet est actif (vrai par défaut si absent).
func (p *Project) IsEnabled() bool {
	if p == nil {
		return false
	}
	if p.Enabled == nil {
		return true
	}
	return *p.Enabled
}

// AutoMerge indique si la fusion automatique est activée (vrai par défaut si absent).
func (p *Project) AutoMerge() bool {
	if p == nil || p.Promotion == nil || p.Promotion.AutoMerge == nil {
		return true
	}
	return *p.Promotion.AutoMerge
}

// EffectiveRegistry retourne le registre du projet ou "forgejo.mca.local" par défaut.
func (p *Project) EffectiveRegistry() string {
	if p != nil && p.Registry != "" {
		return p.Registry
	}
	return "forgejo.mca.local"
}

// BuildConfig décrit les commandes de construction et test d'un projet.
type BuildConfig struct {
	Install  string `json:"install"`
	Test     string `json:"test"`
	Start    string `json:"start,omitempty"`
	Coverage string `json:"coverage,omitempty"`
}

// RuntimeConfig décrit le port et la sonde d'exécution d'un projet.
type RuntimeConfig struct {
	Port                    int    `json:"port"`
	HealthPath              string `json:"health_path"`
	ReadinessTimeoutSeconds int    `json:"readiness_timeout_seconds"`
}

// GitOpsConfig décrit les chemins et noms GitOps d'un projet.
type GitOpsConfig struct {
	Base                string `json:"base"`
	Production          string `json:"production"`
	ProductionNamespace string `json:"production_namespace,omitempty"`
	Workload            string `json:"workload"`
}

// SecurityConfig décrit les paramètres de sécurité du contrat.
type SecurityConfig struct {
	OSV OSVSecurityConfig `json:"osv"`
}

// OSVSecurityConfig décrit le lockfile et les exceptions OSV.
type OSVSecurityConfig struct {
	Lockfile               string                 `json:"lockfile"`
	AllowedVulnerabilities []AllowedVulnerability `json:"allowed_vulnerabilities,omitempty"`
}

// AllowedVulnerability représente une exception OSV : soit un identifiant nu, soit `{id, reason, expires}`.
type AllowedVulnerability struct {
	ID               string  `json:"id"`
	Reason           string  `json:"reason,omitempty"`
	Expires          *string `json:"expires,omitempty"`
	ExpiresNonString bool    `json:"-"`
}

// UnmarshalJSON accepte une chaîne simple `"GHSA-xxxx"` ou un objet `{id, reason, expires}`.
// Tolère une `reason` scalaire YAML 1.1 (ex. `reason: on` -> booléen) et détecte une date YAML nue (`expires: 2099-12-31`).
func (a *AllowedVulnerability) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		a.ID = s
		return nil
	}
	var raw struct {
		ID      string          `json:"id"`
		Reason  json.RawMessage `json:"reason"`
		Expires json.RawMessage `json:"expires"`
	}
	if err := json.Unmarshal(trimmed, &raw); err != nil {
		return err
	}
	var out AllowedVulnerability
	out.ID = raw.ID
	if rt := bytes.TrimSpace(raw.Reason); len(rt) > 0 && !bytes.Equal(rt, []byte("null")) {
		var rs string
		if err := json.Unmarshal(rt, &rs); err == nil {
			out.Reason = rs
		} else {
			var rb bool
			if berr := json.Unmarshal(rt, &rb); berr == nil {
				if rb {
					out.Reason = "True"
				} else {
					out.Reason = "False"
				}
			} else {
				out.Reason = string(rt)
			}
		}
	}
	if et := bytes.TrimSpace(raw.Expires); len(et) > 0 && !bytes.Equal(et, []byte("null")) {
		var es string
		if err := json.Unmarshal(et, &es); err == nil {
			out.Expires = &es
		} else {
			var tagged struct {
				YAMLDate string `json:"__yaml_date__"`
			}
			if derr := json.Unmarshal(et, &tagged); derr == nil && tagged.YAMLDate != "" {
				out.Expires = &tagged.YAMLDate
				out.ExpiresNonString = true
			} else {
				s := string(et)
				out.Expires = &s
				out.ExpiresNonString = true
			}
		}
	}
	*a = out
	return nil
}

// PromotionConfig décrit les réglages de promotion.
type PromotionConfig struct {
	AutoMerge *bool `json:"auto_merge,omitempty"`
}

// LimitsConfig décrit les limites de ressources des workers.
type LimitsConfig struct {
	RepairCPU            string `json:"repair_cpu,omitempty"`
	RepairMemory         string `json:"repair_memory,omitempty"`
	RepairTimeoutSeconds int    `json:"repair_timeout_seconds,omitempty"`
	UITimeoutSeconds     int    `json:"ui_timeout_seconds,omitempty"`
}

// PathsConfig décrit les motifs glob de chemins autorisés et interdits.
type PathsConfig struct {
	AgentModifiable    []string `json:"agent_modifiable,omitempty"`
	Forbidden          []string `json:"forbidden,omitempty"`
	RenovateModifiable []string `json:"renovate_modifiable,omitempty"`
}

// PolicyConfig décrit le bloc `policy` d'un projet.
type PolicyConfig struct {
	Mode          PolicyMode           `json:"mode,omitempty"`
	SecurityFirst *SecurityFirstConfig `json:"security_first,omitempty"`
}

// SecurityFirstConfig décrit les réglages du mode `security-first`.
type SecurityFirstConfig struct {
	Actors         []PolicyActor   `json:"actors,omitempty"`
	ToleratedSteps []TolerableStep `json:"tolerated_steps,omitempty"`
	OSV            OSVMode         `json:"osv,omitempty"`
}

// EffectivePolicy est la politique résolue pour un acteur donné.
type EffectivePolicy struct {
	Mode           PolicyMode      `json:"mode"`
	ToleratedSteps []TolerableStep `json:"tolerated_steps"`
	OSV            OSVMode         `json:"osv"`
}

// ToleratesStep indique si l'étape est tolérée par la politique effective.
func (e EffectivePolicy) ToleratesStep(step string) bool {
	for _, s := range e.ToleratedSteps {
		if string(s) == step {
			return true
		}
	}
	return false
}

// QualityConfig décrit le bloc `quality`.
type QualityConfig struct {
	Sonar *SonarConfig `json:"sonar,omitempty"`
}

// SonarConfig décrit le bloc `quality.sonar`.
type SonarConfig struct {
	Enabled    *bool   `json:"enabled,omitempty"`
	Sources    *string `json:"sources,omitempty"`
	Exclusions *string `json:"exclusions,omitempty"`
}

// UIConfig décrit le bloc `ui` (Playwright et inspection IA).
type UIConfig struct {
	Fixed *UIFixedConfig `json:"fixed,omitempty"`
	AI    *UIAIConfig    `json:"ai,omitempty"`
}

// UIFixedConfig décrit les tests Playwright figés.
type UIFixedConfig struct {
	Config         string          `json:"config,omitempty"`
	TestsDir       string          `json:"tests_dir,omitempty"`
	TimeoutSeconds *int            `json:"timeout_seconds,omitempty"`
	LocalReplay    LocalReplayMode `json:"local_replay,omitempty"`
}

// UIAIConfig décrit l'inspection d'interface par l'IA locale.
type UIAIConfig struct {
	Enabled  *bool       `json:"enabled,omitempty"`
	Required *bool       `json:"required,omitempty"`
	Journeys []UIJourney `json:"journeys,omitempty"`
}

// IsEnabled indique si l'inspection IA est activée (vrai par défaut si `enabled` est omis et des parcours existent).
func (a *UIAIConfig) IsEnabled() bool {
	if a == nil {
		return false
	}
	if a.Enabled != nil && !*a.Enabled {
		return false
	}
	return len(a.Journeys) > 0
}

// IsRequired indique si l'inspection IA est obligatoire (vrai par défaut si `required` est omis).
func (a *UIAIConfig) IsRequired() bool {
	if a == nil || a.Required == nil {
		return true
	}
	return *a.Required
}

// UIJourney décrit un parcours d'inspection UI IA.
type UIJourney struct {
	ID          string   `json:"id"`
	Description string   `json:"description,omitempty"`
	MustObserve []string `json:"must_observe,omitempty"`
}

// RepairUIConfig rassemble les réglages UI transmis au worker de réparation.
type RepairUIConfig struct {
	Config         string          `json:"config"`
	Start          string          `json:"start"`
	HealthPath     string          `json:"health_path"`
	TimeoutSeconds int             `json:"timeout_seconds"`
	Replay         LocalReplayMode `json:"replay,omitempty"`
}

// rawProjectsEnvelope sert au décodage tolérant de `projects.yaml` (conserve RawJSON par projet).
type rawProjectsEnvelope struct {
	Version  int               `json:"version"`
	Defaults Defaults          `json:"defaults"`
	Projects []json.RawMessage `json:"projects"`
}

// rawProjectEnvelope sert à décoder un projet même si `policy`/`quality`/`ui` contiennent des types invalides.
type rawProjectEnvelope struct {
	Name          string           `json:"name"`
	Repo          string           `json:"repo"`
	Enabled       *bool            `json:"enabled"`
	DefaultBranch string           `json:"default_branch"`
	Profile       string           `json:"profile"`
	Registry      string           `json:"registry"`
	Image         string           `json:"image"`
	Dockerfile    string           `json:"dockerfile"`
	Build         json.RawMessage  `json:"build"`
	Manifests     []string         `json:"manifests"`
	Lockfiles     []string         `json:"lockfiles"`
	Runtime       RuntimeConfig    `json:"runtime"`
	GitOps        GitOpsConfig     `json:"gitops"`
	Security      SecurityConfig   `json:"security"`
	Promotion     *PromotionConfig `json:"promotion"`
	Limits        LimitsConfig     `json:"limits"`
	Paths         PathsConfig      `json:"paths"`
	Policy        json.RawMessage  `json:"policy"`
	Quality       json.RawMessage  `json:"quality"`
	UI            json.RawMessage  `json:"ui"`
}

// ParseProjectJSON décode un projet JSON en struct typée `*Project`, en conservant `RawJSON`.
// Les blocs optionnels `policy`, `quality`, `ui` ou `build` invalides sont tolérés au décodage
// afin que la validation stricte (`ValidatePolicy`, `ValidateQuality`, `ValidateUI`) puisse les signaler.
func ParseProjectJSON(raw []byte) (*Project, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return &Project{}, nil
	}
	var env rawProjectEnvelope
	if err := json.Unmarshal(trimmed, &env); err != nil {
		return nil, err
	}
	p := &Project{
		Name:          env.Name,
		Repo:          env.Repo,
		Enabled:       env.Enabled,
		DefaultBranch: env.DefaultBranch,
		Profile:       env.Profile,
		Registry:      env.Registry,
		Image:         env.Image,
		Dockerfile:    env.Dockerfile,
		Manifests:     env.Manifests,
		Lockfiles:     env.Lockfiles,
		Runtime:       env.Runtime,
		GitOps:        env.GitOps,
		Security:      env.Security,
		Promotion:     env.Promotion,
		Limits:        env.Limits,
		Paths:         env.Paths,
		RawJSON:       append(json.RawMessage(nil), trimmed...),
	}
	if len(env.Build) > 0 && !bytes.Equal(bytes.TrimSpace(env.Build), []byte("null")) {
		var b BuildConfig
		if err := json.Unmarshal(env.Build, &b); err == nil {
			p.Build = b
		}
	}
	if len(env.Policy) > 0 && !bytes.Equal(bytes.TrimSpace(env.Policy), []byte("null")) {
		var pol PolicyConfig
		if err := json.Unmarshal(env.Policy, &pol); err == nil {
			p.Policy = &pol
		}
	}
	if len(env.Quality) > 0 && !bytes.Equal(bytes.TrimSpace(env.Quality), []byte("null")) {
		var q QualityConfig
		if err := json.Unmarshal(env.Quality, &q); err == nil {
			p.Quality = &q
		}
	}
	if len(env.UI) > 0 && !bytes.Equal(bytes.TrimSpace(env.UI), []byte("null")) {
		// Un bloc `ui: {}` vide équivaut à nil (UISettings ignore les blocs vides).
		p.UI = parseUIConfig(env.UI)
	}
	return p, nil
}

func parseUIConfig(raw json.RawMessage) *UIConfig {
	kvs, ok := parseJSONObject(raw)
	if !ok || len(kvs) == 0 {
		return nil
	}
	u := &UIConfig{}
	if fixedRaw, has := lookupKV(kvs, "fixed"); has && !bytes.Equal(bytes.TrimSpace(fixedRaw), []byte("null")) {
		var f UIFixedConfig
		if err := json.Unmarshal(fixedRaw, &f); err == nil {
			u.Fixed = &f
		}
	}
	if aiRaw, has := lookupKV(kvs, "ai"); has && !bytes.Equal(bytes.TrimSpace(aiRaw), []byte("null")) {
		if aiKVs, ok := parseJSONObject(aiRaw); ok {
			ai := &UIAIConfig{}
			if v, has := lookupKV(aiKVs, "enabled"); has {
				var b bool
				if json.Unmarshal(v, &b) == nil {
					ai.Enabled = &b
				}
			}
			if v, has := lookupKV(aiKVs, "required"); has {
				var b bool
				if json.Unmarshal(v, &b) == nil {
					ai.Required = &b
				}
			}
			if v, has := lookupKV(aiKVs, "journeys"); has {
				if items, ok := parseJSONArray(v); ok {
					var js []UIJourney
					for _, item := range items {
						var j UIJourney
						if json.Unmarshal(item, &j) == nil {
							js = append(js, j)
						}
					}
					ai.Journeys = js
				}
			}
			u.AI = ai
		}
	}
	return u
}

// LoadProjectsYAML charge `projects.yaml` via yamlcompat (YAML 1.1) en `*ProjectsFile` typé.
func LoadProjectsYAML(raw []byte) (*ProjectsFile, error) {
	jb, err := yamlcompat.ToJSONBytesTaggedDates(raw)
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(jb)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return &ProjectsFile{}, nil
	}
	var env rawProjectsEnvelope
	if err := json.Unmarshal(trimmed, &env); err != nil {
		return nil, err
	}
	pf := &ProjectsFile{
		Version:  env.Version,
		Defaults: env.Defaults,
		Projects: make([]Project, 0, len(env.Projects)),
	}
	for _, rawP := range env.Projects {
		p, err := ParseProjectJSON(rawP)
		if err != nil {
			return nil, err
		}
		pf.Projects = append(pf.Projects, *p)
	}
	return pf, nil
}

func projectRawBytes(p *Project) []byte {
	if p == nil {
		return []byte("{}")
	}
	if len(p.RawJSON) > 0 {
		return p.RawJSON
	}
	b, err := json.Marshal(p)
	if err != nil {
		return []byte("{}")
	}
	return b
}

// ---------------------------------------------------------------------------------------------- Types OSV

// OSVReport représente le rapport JSON produit par osv-scanner.
type OSVReport struct {
	HasResults bool        `json:"-"`
	Results    []OSVResult `json:"results"`
}

// UnmarshalJSON distingue un objet valide contenant `"results"` d'un rapport invalide.
func (r *OSVReport) UnmarshalJSON(data []byte) error {
	kvs, ok := parseJSONObject(data)
	if !ok {
		return errors.New("osv report is not a JSON object")
	}
	for _, kv := range kvs {
		if kv.Key == "results" {
			r.HasResults = true
			if bytes.Equal(bytes.TrimSpace(kv.Raw), []byte("null")) {
				r.Results = nil
				continue
			}
			var res []OSVResult
			if err := json.Unmarshal(kv.Raw, &res); err == nil {
				r.Results = res
			}
		}
	}
	return nil
}

// ParseOSVReportJSON décode un rapport OSV depuis des octets JSON bruts (retourne nil si invalide).
func ParseOSVReportJSON(raw []byte) *OSVReport {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	var rep OSVReport
	if err := json.Unmarshal(raw, &rep); err != nil {
		return nil
	}
	return &rep
}

// OSVResult représente une entrée dans `results` d'un rapport OSV.
type OSVResult struct {
	Packages []OSVPackageEntry `json:"packages"`
}

// OSVPackageEntry associe un paquet et ses vulnérabilités.
type OSVPackageEntry struct {
	Package         *OSVPackageInfo    `json:"package,omitempty"`
	Vulnerabilities []OSVVulnerability `json:"vulnerabilities,omitempty"`
}

// OSVPackageInfo identifie le nom et la version d'un paquet.
type OSVPackageInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// OSVVulnerability représente une faille OSV (rapport osv-scanner ou `/v1/vulns/<id>`).
type OSVVulnerability struct {
	ID          string        `json:"id"`
	Aliases     []string      `json:"aliases,omitempty"`
	HasAffected bool          `json:"-"`
	Affected    []OSVAffected `json:"affected,omitempty"`
}

// UnmarshalJSON suit la présence explicite de la clé `affected`.
func (v *OSVVulnerability) UnmarshalJSON(data []byte) error {
	kvs, ok := parseJSONObject(data)
	if !ok {
		return errors.New("osv vulnerability is not a JSON object")
	}
	for _, kv := range kvs {
		switch kv.Key {
		case "id":
			_ = json.Unmarshal(kv.Raw, &v.ID)
		case "aliases":
			_ = json.Unmarshal(kv.Raw, &v.Aliases)
		case "affected":
			v.HasAffected = true
			_ = json.Unmarshal(kv.Raw, &v.Affected)
		}
	}
	return nil
}

// OSVAffected décrit un paquet affecté et ses plages de versions.
type OSVAffected struct {
	Package *OSVAffectedPackage `json:"package,omitempty"`
	Ranges  []OSVRange          `json:"ranges,omitempty"`
}

// OSVAffectedPackage identifie un paquet dans `affected`.
type OSVAffectedPackage struct {
	Name      string `json:"name"`
	Ecosystem string `json:"ecosystem,omitempty"`
}

// OSVRange décrit une plage d'événements OSV.
type OSVRange struct {
	Events []OSVRangeEvent `json:"events,omitempty"`
}

// OSVRangeEvent décrit un événement (`introduced`, `fixed`, ...).
type OSVRangeEvent struct {
	Fixed string `json:"fixed,omitempty"`
}

// OSVFinding représente une faille active normalisée.
type OSVFinding struct {
	ID      string    `json:"id"`
	IDs     []string  `json:"ids,omitempty"`
	Package string    `json:"package,omitempty"`
	Version string    `json:"version,omitempty"`
	Fixed   *[]string `json:"fixed,omitempty"`
}

// FindingOrID représente un élément de `details.removed` : soit une faille OSV complète,
// soit un identifiant chaîne hérité (ex. tests C-059).
type FindingOrID struct {
	Finding *OSVFinding
	ID      string
}

// MarshalJSON sérialise en objet OSVFinding ou en chaîne.
func (f FindingOrID) MarshalJSON() ([]byte, error) {
	if f.Finding != nil {
		return json.Marshal(f.Finding)
	}
	return json.Marshal(f.ID)
}

// UnmarshalJSON décode indifféremment une chaîne ou un objet OSVFinding.
func (f *FindingOrID) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*f = FindingOrID{}
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		*f = FindingOrID{ID: s}
		return nil
	}
	var finding OSVFinding
	if err := json.Unmarshal(trimmed, &finding); err != nil {
		return err
	}
	*f = FindingOrID{Finding: &finding}
	return nil
}

// AsFinding convertit l'élément en OSVFinding (avec ID seul si chaîne héritée).
func (f FindingOrID) AsFinding() OSVFinding {
	if f.Finding != nil {
		return *f.Finding
	}
	return OSVFinding{ID: f.ID}
}

// FindingsToRemoved enveloppe une liste de OSVFinding pour `OSVEvalDetail.Removed`.
func FindingsToRemoved(findings []OSVFinding) *[]FindingOrID {
	out := make([]FindingOrID, len(findings))
	for i := range findings {
		f := findings[i]
		out[i] = FindingOrID{Finding: &f}
	}
	return &out
}

// RemovedToFindings extrait la liste de OSVFinding depuis `OSVEvalDetail.Removed`.
func RemovedToFindings(removed *[]FindingOrID) []OSVFinding {
	if removed == nil {
		return nil
	}
	out := make([]OSVFinding, len(*removed))
	for i, item := range *removed {
		out[i] = item.AsFinding()
	}
	return out
}

// FixedVersions retourne les versions corrigées (slice vide si absent).
func (f OSVFinding) FixedVersions() []string {
	if f.Fixed == nil {
		return nil
	}
	return *f.Fixed
}

// OSVExceptedFinding représente une faille couverte par une exception valide.
type OSVExceptedFinding struct {
	ID      string   `json:"id"`
	IDs     []string `json:"ids"`
	Package string   `json:"package"`
	Version string   `json:"version"`
	Reason  string   `json:"reason"`
	Expires *string  `json:"expires"`
}

// OSVEvalDetail contient le détail structuré d'une évaluation OSV.
type OSVEvalDetail struct {
	Reason          string              `json:"reason,omitempty"`
	Vulnerabilities map[string][]string `json:"vulnerabilities,omitempty"`
	ExceptionsUsed  *[]string           `json:"exceptions_used,omitempty"`
	Mode            OSVMode             `json:"mode,omitempty"`
	Note            string              `json:"note,omitempty"`
	Added           *[]OSVFinding       `json:"added,omitempty"`
	Removed         *[]FindingOrID      `json:"removed,omitempty"`
	Remaining       *[]OSVFinding       `json:"remaining,omitempty"`
}

// ---------------------------------------------------------------------------------------------- Types NPM

// NPMPackageJSON représente les champs pertinents d'un `package.json`.
type NPMPackageJSON struct {
	Dependencies         map[string]string `json:"dependencies,omitempty"`
	DevDependencies      map[string]string `json:"devDependencies,omitempty"`
	OptionalDependencies map[string]string `json:"optionalDependencies,omitempty"`
	PeerDependencies     map[string]string `json:"peerDependencies,omitempty"`
	Scripts              map[string]string `json:"scripts,omitempty"`
	Overrides            json.RawMessage   `json:"overrides,omitempty"`
}

// NPMLockPackage représente une entrée dans `packages` d'un `package-lock.json` v2/v3.
type NPMLockPackage struct {
	Version              string            `json:"version,omitempty"`
	Link                 bool              `json:"link,omitempty"`
	Dependencies         map[string]string `json:"dependencies,omitempty"`
	DevDependencies      map[string]string `json:"devDependencies,omitempty"`
	OptionalDependencies map[string]string `json:"optionalDependencies,omitempty"`
	PeerDependencies     map[string]string `json:"peerDependencies,omitempty"`
}

// NPMLockfile représente un `package-lock.json` v2/v3.
type NPMLockfile struct {
	Packages map[string]NPMLockPackage `json:"packages,omitempty"`
}

// ParseNPMPackageJSON décode un `package.json` en vérifiant qu'il s'agit d'un objet JSON valide.
func ParseNPMPackageJSON(raw []byte) (*NPMPackageJSON, error) {
	if _, ok := parseJSONObject(raw); !ok {
		return nil, errors.New("package.json: JSON object expected")
	}
	var pkg NPMPackageJSON
	if err := json.Unmarshal(raw, &pkg); err != nil {
		return nil, err
	}
	return &pkg, nil
}

// ParseNPMLockfileJSON décode un `package-lock.json` en vérifiant qu'il s'agit d'un objet JSON valide.
func ParseNPMLockfileJSON(raw []byte) (*NPMLockfile, error) {
	if _, ok := parseJSONObject(raw); !ok {
		return nil, errors.New("package-lock.json: JSON object expected")
	}
	var lock NPMLockfile
	if err := json.Unmarshal(raw, &lock); err != nil {
		return nil, err
	}
	return &lock, nil
}

// LockPair associe un fichier de verrouillage avant/après modification.
type LockPair struct {
	Before *NPMLockfile
	After  *NPMLockfile
}

// LockPackage identifie une version d'un paquet dans un fichier de verrouillage npm.
type LockPackage struct {
	Name    string
	Version string
}

// LockRefreshItem représente une faille classée par LockRefreshPlan.
type LockRefreshItem struct {
	ID      string    `json:"id"`
	IDs     []string  `json:"ids,omitempty"`
	Package string    `json:"package"`
	Version string    `json:"version"`
	Fixed   *[]string `json:"fixed,omitempty"`
	Target  string    `json:"target,omitempty"`
	Why     string    `json:"why,omitempty"`
}

// LockRefreshResult regroupe les trois catégories de failles corrigeables sur main.
type LockRefreshResult struct {
	Direct    []OSVFinding      `json:"direct"`
	Reachable []LockRefreshItem `json:"reachable"`
	Manual    []LockRefreshItem `json:"manual"`
}

// ---------------------------------------------------------------------------------------------- Types Kustomize & Pipelines

// KustomizeImage représente une entrée `images` d'un `kustomization.yaml`.
type KustomizeImage struct {
	Name   string `json:"name"`
	Digest string `json:"digest,omitempty"`
	NewTag string `json:"newTag,omitempty"`
}

// KustomizeReplica représente une entrée `replicas` d'un `kustomization.yaml`.
type KustomizeReplica struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// KustomizeLabel représente une entrée `labels` d'un `kustomization.yaml`.
type KustomizeLabel struct {
	Pairs            map[string]string `json:"pairs"`
	IncludeSelectors bool              `json:"includeSelectors"`
}

// Kustomization modélise un `kustomization.yaml` tout en préservant à la frontière
// les clés inconnues et leur ordre exact (ex. `commonAnnotations`, C-009).
type Kustomization struct {
	APIVersion string             `json:"apiVersion,omitempty"`
	Kind       string             `json:"kind,omitempty"`
	Namespace  string             `json:"namespace,omitempty"`
	Resources  []string           `json:"resources,omitempty"`
	Images     []KustomizeImage   `json:"images,omitempty"`
	Replicas   []KustomizeReplica `json:"replicas,omitempty"`
	Labels     []KustomizeLabel   `json:"labels,omitempty"`

	// Champs de frontière pour la préservation sans perte de l'ordre et des clés étrangères.
	keyOrder    []string
	extra       map[string]json.RawMessage
	hasImages   bool
	hasReplicas bool
}

// ParseKustomizationYAML lit un `kustomization.yaml` (YAML 1.1) en `*Kustomization`.
func ParseKustomizationYAML(raw []byte) (*Kustomization, error) {
	jb, err := yamlcompat.ToJSONBytes(raw)
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(jb)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return &Kustomization{}, nil
	}
	var k Kustomization
	if err := json.Unmarshal(trimmed, &k); err != nil {
		return nil, err
	}
	return &k, nil
}

// ExtraRaw retourne la valeur JSON brute d'un champ inconnu (utilisé par les tests).
func (k *Kustomization) ExtraRaw(key string) (json.RawMessage, bool) {
	if k == nil || k.extra == nil {
		return nil, false
	}
	v, ok := k.extra[key]
	return v, ok
}

// UnmarshalJSON décode les champs typés et conserve les clés inconnues + l'ordre d'apparition.
func (k *Kustomization) UnmarshalJSON(data []byte) error {
	kvs, ok := parseJSONObject(data)
	if !ok {
		return errors.New("kustomization: JSON object expected")
	}
	*k = Kustomization{}
	for _, kv := range kvs {
		k.keyOrder = append(k.keyOrder, kv.Key)
		switch kv.Key {
		case "apiVersion":
			_ = json.Unmarshal(kv.Raw, &k.APIVersion)
		case "kind":
			_ = json.Unmarshal(kv.Raw, &k.Kind)
		case "namespace":
			_ = json.Unmarshal(kv.Raw, &k.Namespace)
		case "resources":
			_ = json.Unmarshal(kv.Raw, &k.Resources)
		case "images":
			k.hasImages = true
			_ = json.Unmarshal(kv.Raw, &k.Images)
		case "replicas":
			k.hasReplicas = true
			_ = json.Unmarshal(kv.Raw, &k.Replicas)
		case "labels":
			_ = json.Unmarshal(kv.Raw, &k.Labels)
		default:
			if k.extra == nil {
				k.extra = map[string]json.RawMessage{}
			}
			k.extra[kv.Key] = append(json.RawMessage(nil), kv.Raw...)
		}
	}
	return nil
}

// MarshalJSON restitue tous les champs dans leur ordre d'origine (ou l'ordre canonique si neuf).
func (k Kustomization) MarshalJSON() ([]byte, error) {
	if len(k.keyOrder) == 0 && len(k.extra) == 0 && !k.hasReplicas && !k.hasImages {
		// Ordre canonique pour les overlays générés par RenderPreviewFiles.
		type canonical struct {
			APIVersion string             `json:"apiVersion,omitempty"`
			Kind       string             `json:"kind,omitempty"`
			Namespace  string             `json:"namespace,omitempty"`
			Resources  []string           `json:"resources,omitempty"`
			Images     []KustomizeImage   `json:"images,omitempty"`
			Replicas   []KustomizeReplica `json:"replicas,omitempty"`
			Labels     []KustomizeLabel   `json:"labels,omitempty"`
		}
		return json.Marshal(canonical{
			APIVersion: k.APIVersion,
			Kind:       k.Kind,
			Namespace:  k.Namespace,
			Resources:  k.Resources,
			Images:     k.Images,
			Replicas:   k.Replicas,
			Labels:     k.Labels,
		})
	}
	seen := map[string]bool{}
	var order []string
	for _, key := range k.keyOrder {
		if !seen[key] {
			seen[key] = true
			order = append(order, key)
		}
	}
	for _, key := range []string{"apiVersion", "kind", "namespace", "resources", "images", "replicas", "labels"} {
		if !seen[key] {
			switch key {
			case "images":
				if k.hasImages || len(k.Images) > 0 {
					order = append(order, key)
				}
			case "replicas":
				if k.hasReplicas || len(k.Replicas) > 0 {
					order = append(order, key)
				}
			case "apiVersion":
				if k.APIVersion != "" {
					order = append(order, key)
				}
			case "kind":
				if k.Kind != "" {
					order = append(order, key)
				}
			case "namespace":
				if k.Namespace != "" {
					order = append(order, key)
				}
			case "resources":
				if len(k.Resources) > 0 {
					order = append(order, key)
				}
			case "labels":
				if len(k.Labels) > 0 {
					order = append(order, key)
				}
			}
		}
	}
	var buf bytes.Buffer
	buf.WriteByte('{')
	first := true
	writeField := func(name string, raw []byte) {
		if !first {
			buf.WriteByte(',')
		}
		first = false
		writeJSONKey(&buf, name)
		buf.WriteByte(':')
		buf.Write(raw)
	}
	for _, key := range order {
		var raw []byte
		var err error
		switch key {
		case "apiVersion":
			raw, err = json.Marshal(k.APIVersion)
		case "kind":
			raw, err = json.Marshal(k.Kind)
		case "namespace":
			raw, err = json.Marshal(k.Namespace)
		case "resources":
			raw, err = json.Marshal(k.Resources)
		case "images":
			imgs := k.Images
			if imgs == nil {
				imgs = []KustomizeImage{}
			}
			raw, err = json.Marshal(imgs)
		case "replicas":
			reps := k.Replicas
			if reps == nil {
				reps = []KustomizeReplica{}
			}
			raw, err = json.Marshal(reps)
		case "labels":
			raw, err = json.Marshal(k.Labels)
		default:
			if v, ok := k.extra[key]; ok {
				raw = v
			} else {
				continue
			}
		}
		if err != nil {
			return nil, err
		}
		writeField(key, raw)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// NamespaceManifest modélise un manifeste Kubernetes Namespace.
type NamespaceManifest struct {
	APIVersion string        `json:"apiVersion"`
	Kind       string        `json:"kind"`
	Metadata   NamespaceMeta `json:"metadata"`
}

// NamespaceMeta modélise les métadonnées d'un Namespace de préproduction.
type NamespaceMeta struct {
	Name   string           `json:"name"`
	Labels OrderedStringMap `json:"labels"`
}

// OrderedStringMap préserve l'ordre exact des paires clé/valeur chaîne lors de la sérialisation JSON.
type OrderedStringMap []StringPair

// StringPair représente une paire clé/valeur chaîne.
type StringPair struct {
	Key   string
	Value string
}

// MarshalJSON sérialise les paires dans leur ordre exact.
func (m OrderedStringMap) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, p := range m {
		if i > 0 {
			buf.WriteByte(',')
		}
		writeJSONKey(&buf, p.Key)
		buf.WriteByte(':')
		vb, err := json.Marshal(p.Value)
		if err != nil {
			return nil, err
		}
		buf.Write(vb)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// PreviewMeta représente le fichier `mca.json` écrit dans un overlay de préproduction.
type PreviewMeta struct {
	Project  string `json:"project"`
	Repo     string `json:"repo"`
	PR       int64  `json:"pr"`
	SHA      string `json:"sha"`
	Pipeline int64  `json:"pipeline"`
	Digest   string `json:"digest"`
}

// SecretRef représente `{"from_secret": "..."}` dans un workflow Woodpecker.
type SecretRef struct {
	FromSecret string `json:"from_secret"`
}

// EnvEntry représente une variable d'environnement ordonnée d'une étape Woodpecker.
type EnvEntry struct {
	Name       string
	Value      string
	FromSecret string
}

// EnvList sérialise une liste ordonnée de variables d'environnement Woodpecker.
type EnvList []EnvEntry

// MarshalJSON produit l'objet JSON d'environnement en conservant l'ordre d'insertion.
func (l EnvList) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, e := range l {
		if i > 0 {
			buf.WriteByte(',')
		}
		writeJSONKey(&buf, e.Name)
		buf.WriteByte(':')
		var vb []byte
		var err error
		if e.FromSecret != "" {
			vb, err = json.Marshal(SecretRef{FromSecret: e.FromSecret})
		} else {
			vb, err = json.Marshal(e.Value)
		}
		if err != nil {
			return nil, err
		}
		buf.Write(vb)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// PipelineWhen décrit une condition `when` d'un workflow ou d'une étape Woodpecker.
type PipelineWhen struct {
	Event  any      `json:"event,omitempty"`
	Branch string   `json:"branch,omitempty"`
	Status []string `json:"status,omitempty"`
}

// PipelineStep décrit une étape d'un workflow Woodpecker.
type PipelineStep struct {
	Name        string        `json:"name"`
	Image       string        `json:"image"`
	Failure     string        `json:"failure,omitempty"`
	Environment EnvList       `json:"environment,omitempty"`
	Commands    []string      `json:"commands"`
	When        *PipelineWhen `json:"when,omitempty"`
}

// PipelineDoc décrit un workflow Woodpecker complet.
type PipelineDoc struct {
	When   any              `json:"when"`
	Labels OrderedStringMap `json:"labels"`
	Steps  []PipelineStep   `json:"steps"`
}

// ---------------------------------------------------------------------------------------------- Utilitaires de frontière JSON & Unicode

type jsonKV struct {
	Key string
	Raw json.RawMessage
}

// parseJSONObject décode les clés de premier niveau d'un objet JSON dans leur ordre d'apparition.
func parseJSONObject(raw []byte) ([]jsonKV, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, false
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	tok, err := dec.Token()
	if err != nil {
		return nil, false
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return nil, false
	}
	var out []jsonKV
	idx := map[string]int{}
	for dec.More() {
		ktok, err := dec.Token()
		if err != nil {
			return nil, false
		}
		key, ok := ktok.(string)
		if !ok {
			return nil, false
		}
		var val json.RawMessage
		if err := dec.Decode(&val); err != nil {
			return nil, false
		}
		if pos, exists := idx[key]; exists {
			out[pos].Raw = val
		} else {
			idx[key] = len(out)
			out = append(out, jsonKV{Key: key, Raw: val})
		}
	}
	if _, err := dec.Token(); err != nil {
		return nil, false
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, false
	}
	return out, true
}

func parseJSONArray(raw []byte) ([]json.RawMessage, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '[' {
		return nil, false
	}
	var items []json.RawMessage
	if err := json.Unmarshal(trimmed, &items); err != nil {
		return nil, false
	}
	return items, true
}

func writeJSONKey(buf *bytes.Buffer, s string) {
	writeJSONStr(buf, s, false)
}

func writeJSONStr(buf *bytes.Buffer, s string, ascii bool) {
	buf.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			buf.WriteString(`\"`)
		case '\\':
			buf.WriteString(`\\`)
		case '\b':
			buf.WriteString(`\b`)
		case '\f':
			buf.WriteString(`\f`)
		case '\n':
			buf.WriteString(`\n`)
		case '\r':
			buf.WriteString(`\r`)
		case '\t':
			buf.WriteString(`\t`)
		default:
			if r < 0x20 {
				fmt.Fprintf(buf, `\u%04x`, r)
			} else if ascii && r >= 0x7f {
				if r <= 0xffff {
					fmt.Fprintf(buf, `\u%04x`, r)
				} else {
					r -= 0x10000
					fmt.Fprintf(buf, `\u%04x\u%04x`, 0xd800+(r>>10), 0xdc00+(r&0x3ff))
				}
			} else {
				buf.WriteRune(r)
			}
		}
	}
	buf.WriteByte('"')
}

// formatJSONStream reformate un flux JSON valide selon l'indentation, le tri de clés et l'échappement ASCII.
func formatJSONStream(raw []byte, indent int, sortKeys, ascii bool) (string, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var buf bytes.Buffer
	if err := formatNextToken(dec, &buf, indent, 0, sortKeys, ascii); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func formatNextToken(dec *json.Decoder, buf *bytes.Buffer, indent, depth int, sortKeys, ascii bool) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	return formatToken(dec, tok, buf, indent, depth, sortKeys, ascii)
}

func formatToken(dec *json.Decoder, tok json.Token, buf *bytes.Buffer, indent, depth int, sortKeys, ascii bool) error {
	switch t := tok.(type) {
	case nil:
		buf.WriteString("null")
	case bool:
		if t {
			buf.WriteString("true")
		} else {
			buf.WriteString("false")
		}
	case json.Number:
		buf.WriteString(string(t))
	case string:
		writeJSONStr(buf, t, ascii)
	case json.Delim:
		switch t {
		case '{':
			type field struct {
				key string
				val string
			}
			var fields []field
			for dec.More() {
				ktok, err := dec.Token()
				if err != nil {
					return err
				}
				key, ok := ktok.(string)
				if !ok {
					return fmt.Errorf("expected string key, got %T", ktok)
				}
				var vbuf bytes.Buffer
				if err := formatNextToken(dec, &vbuf, indent, depth+1, sortKeys, ascii); err != nil {
					return err
				}
				fields = append(fields, field{key: key, val: vbuf.String()})
			}
			if _, err := dec.Token(); err != nil {
				return err
			}
			if len(fields) == 0 {
				buf.WriteString("{}")
				return nil
			}
			if sortKeys {
				sort.Slice(fields, func(i, j int) bool { return fields[i].key < fields[j].key })
			}
			buf.WriteByte('{')
			for i, f := range fields {
				if i > 0 {
					buf.WriteByte(',')
				}
				if indent > 0 {
					buf.WriteByte('\n')
					writeIndent(buf, indent*(depth+1))
				}
				writeJSONStr(buf, f.key, ascii)
				if indent > 0 {
					buf.WriteString(": ")
				} else {
					buf.WriteByte(':')
				}
				buf.WriteString(f.val)
			}
			if indent > 0 {
				buf.WriteByte('\n')
				writeIndent(buf, indent*depth)
			}
			buf.WriteByte('}')
		case '[':
			var items []string
			for dec.More() {
				var ibuf bytes.Buffer
				if err := formatNextToken(dec, &ibuf, indent, depth+1, sortKeys, ascii); err != nil {
					return err
				}
				items = append(items, ibuf.String())
			}
			if _, err := dec.Token(); err != nil {
				return err
			}
			if len(items) == 0 {
				buf.WriteString("[]")
				return nil
			}
			buf.WriteByte('[')
			for i, item := range items {
				if i > 0 {
					buf.WriteByte(',')
				}
				if indent > 0 {
					buf.WriteByte('\n')
					writeIndent(buf, indent*(depth+1))
				}
				buf.WriteString(item)
			}
			if indent > 0 {
				buf.WriteByte('\n')
				writeIndent(buf, indent*depth)
			}
			buf.WriteByte(']')
		}
	}
	return nil
}

func writeIndent(buf *bytes.Buffer, n int) {
	for range n {
		buf.WriteByte(' ')
	}
}

// ToYAML sérialise une valeur typée en JSON indenté de 2 espaces sans échappement ASCII ni HTML
// (`json.dumps(obj, indent=2, ensure_ascii=False)`).
func ToYAML(v any) string {
	var raw bytes.Buffer
	enc := json.NewEncoder(&raw)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		panic(err)
	}
	out, err := formatJSONStream(raw.Bytes(), 2, false, false)
	if err != nil {
		panic(err)
	}
	return out
}

// MarshalASCIIPrettyJSON sérialise une valeur typée en JSON indenté, clés triées, ASCII (`\uXXXX`).
func MarshalASCIIPrettyJSON(v any, indent int) string {
	var raw bytes.Buffer
	enc := json.NewEncoder(&raw)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		panic(err)
	}
	out, err := formatJSONStream(raw.Bytes(), indent, true, true)
	if err != nil {
		panic(err)
	}
	return out
}

// StripSpace retire les espaces Unicode de début et de fin (comme `str.strip()` en Python).
func StripSpace(s string) string {
	return strings.TrimFunc(s, isPySpace)
}

// SliceRunes retourne au plus les `n` premiers points de code Unicode de `s`.
func SliceRunes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	i := 0
	for pos := range s {
		if i == n {
			return s[:pos]
		}
		i++
	}
	return s
}

func isPySpace(r rune) bool {
	return unicode.IsSpace(r) || r == 0x1c || r == 0x1d || r == 0x1e || r == 0x1f
}

func isWordRune(r rune) bool {
	return r == '_' || unicode.IsLetter(r) || unicode.IsNumber(r)
}
