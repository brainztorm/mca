package store

import (
	"bytes"
	"encoding/json"
	"errors"
	"sort"

	"github.com/brainztorm/mca/code/internal/core"
)

// ---------------------------------------------------------------------------------------------- Types frontière JSON (Nullable & Timestamp)

// Nullable distingue trois états JSON à la frontière :
// absent (`Set == false`), explicitement `null` (`Set == true && !Valid`), ou valorisé (`Set == true && Valid`).
type Nullable[T any] struct {
	Set   bool
	Valid bool
	Value T
}

// Some construit une valeur Nullable présente et non nulle.
func Some[T any](v T) Nullable[T] {
	return Nullable[T]{Set: true, Valid: true, Value: v}
}

// Null construit une valeur Nullable présente et explicitement `null`.
func Null[T any]() Nullable[T] {
	return Nullable[T]{Set: true, Valid: false}
}

// NullableFromPtr convertit un pointeur en Nullable présent (`null` si nil).
func NullableFromPtr[T any](p *T) Nullable[T] {
	if p == nil {
		return Null[T]()
	}
	return Some(*p)
}

// NullableString convertit une chaîne en Nullable présent (`null` si vide).
func NullableString(s string) Nullable[string] {
	if s == "" {
		return Null[string]()
	}
	return Some(s)
}

// IsZero permet à `encoding/json` (`omitzero`) d'omettre le champ lorsqu'il n'est pas défini.
func (n Nullable[T]) IsZero() bool {
	return !n.Set
}

// Ptr retourne un pointeur vers la valeur si présente et non nulle, sinon nil.
func (n Nullable[T]) Ptr() *T {
	if !n.Set || !n.Valid {
		return nil
	}
	v := n.Value
	return &v
}

// OrZero retourne la valeur si présente et non nulle, sinon la valeur zéro de T.
func (n Nullable[T]) OrZero() T {
	if !n.Set || !n.Valid {
		var zero T
		return zero
	}
	return n.Value
}

// MarshalJSON sérialise en `null` ou en valeur JSON de T.
func (n Nullable[T]) MarshalJSON() ([]byte, error) {
	if !n.Valid {
		return []byte("null"), nil
	}
	return json.Marshal(n.Value)
}

// UnmarshalJSON décode `null` ou une valeur JSON de T en marquant `Set = true`.
func (n *Nullable[T]) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	n.Set = true
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		var zero T
		n.Valid = false
		n.Value = zero
		return nil
	}
	var v T
	if err := json.Unmarshal(trimmed, &v); err != nil {
		return err
	}
	n.Valid = true
	n.Value = v
	return nil
}

// Timestamp représente un horodatage Unix JSON acceptant entier (`int(time.time())`)
// ou flottant (`time.time()`) au décodage et préservant fidèlement sa représentation numérique.
type Timestamp float64

// Int64 retourne la partie entière de l'horodatage en secondes.
func (t Timestamp) Int64() int64 { return int64(t) }

// Float64 retourne l'horodatage en float64.
func (t Timestamp) Float64() float64 { return float64(t) }

// TimestampPtr retourne un pointeur vers un Timestamp.
func TimestampPtr(v int64) *Timestamp {
	ts := Timestamp(v)
	return &ts
}

// VulnBaselineEntry représente l'entrée d'un projet dans `vuln_baseline` :
// liste typée de failles (`[]` quand vide, jamais `null`) ou objet JSON hérité préservé (C-038).
type VulnBaselineEntry struct {
	Findings  []core.OSVFinding
	rawLegacy json.RawMessage
}

// NewVulnBaselineEntry construit une entrée `vuln_baseline` avec une liste non nulle (`[]` si vide).
func NewVulnBaselineEntry(findings []core.OSVFinding) VulnBaselineEntry {
	if findings == nil {
		findings = []core.OSVFinding{}
	}
	return VulnBaselineEntry{Findings: findings}
}

// IsLegacy signale une entrée héritée non-tableau (ex. objet JSON dans C-038).
func (e VulnBaselineEntry) IsLegacy() bool { return len(e.rawLegacy) > 0 }

// MarshalJSON sérialise en tableau JSON (jamais `null`) ou restitue l'objet hérité tel quel.
func (e VulnBaselineEntry) MarshalJSON() ([]byte, error) {
	if len(e.rawLegacy) > 0 {
		return e.rawLegacy, nil
	}
	if e.Findings == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(e.Findings)
}

// UnmarshalJSON décode une liste de `core.OSVFinding` (y compris `[]`) ou préserve un objet JSON hérité.
func (e *VulnBaselineEntry) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*e = VulnBaselineEntry{}
		return nil
	}
	if trimmed[0] == '[' {
		var items []core.OSVFinding
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return err
		}
		if items == nil {
			items = []core.OSVFinding{}
		}
		*e = VulnBaselineEntry{Findings: items}
		return nil
	}
	*e = VulnBaselineEntry{rawLegacy: append(json.RawMessage(nil), trimmed...)}
	return nil
}

// VulnExceptedEntry représente l'entrée d'un projet dans `vuln_excepted` :
// liste typée d'exceptions (`[]` quand vide) ou objet JSON hérité préservé (C-038).
type VulnExceptedEntry struct {
	Findings  []core.OSVExceptedFinding
	rawLegacy json.RawMessage
}

// NewVulnExceptedEntry construit une entrée `vuln_excepted` avec une liste non nulle (`[]` si vide).
func NewVulnExceptedEntry(findings []core.OSVExceptedFinding) VulnExceptedEntry {
	if findings == nil {
		findings = []core.OSVExceptedFinding{}
	}
	return VulnExceptedEntry{Findings: findings}
}

// IsLegacy signale une entrée héritée non-tableau.
func (e VulnExceptedEntry) IsLegacy() bool { return len(e.rawLegacy) > 0 }

// MarshalJSON sérialise en tableau JSON (jamais `null`) ou restitue l'objet hérité tel quel.
func (e VulnExceptedEntry) MarshalJSON() ([]byte, error) {
	if len(e.rawLegacy) > 0 {
		return e.rawLegacy, nil
	}
	if e.Findings == nil {
		return []byte("[]"), nil
	}
	return json.Marshal(e.Findings)
}

// UnmarshalJSON décode une liste de `core.OSVExceptedFinding` (y compris `[]`) ou préserve un objet JSON hérité.
func (e *VulnExceptedEntry) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*e = VulnExceptedEntry{}
		return nil
	}
	if trimmed[0] == '[' {
		var items []core.OSVExceptedFinding
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return err
		}
		if items == nil {
			items = []core.OSVExceptedFinding{}
		}
		*e = VulnExceptedEntry{Findings: items}
		return nil
	}
	*e = VulnExceptedEntry{rawLegacy: append(json.RawMessage(nil), trimmed...)}
	return nil
}

// HaltedEntry représente l'entrée d'un projet dans `halted` (et `admin_log[].was`) :
// soit une chaîne JSON (« raison »), soit un objet JSON (`{"reason": "…", …}`) préservé à l'identique au round-trip.
type HaltedEntry struct {
	text   string
	isText bool
	rawObj json.RawMessage
}

// NewHaltedEntry construit une entrée `halted` sous forme de chaîne JSON.
func NewHaltedEntry(reason string) HaltedEntry {
	if reason == "" {
		return HaltedEntry{}
	}
	return HaltedEntry{text: reason, isText: true}
}

// IsZero retourne vrai si l'entrée est absente/nulle (utilisé par `encoding/json` avec `omitzero`).
func (e HaltedEntry) IsZero() bool {
	return !e.isText && len(e.rawObj) == 0
}

// IsHalted retourne vrai si l'entrée représente un arrêt actif (chaîne non vide ou objet JSON non vide),
// en cohérence avec la vérité Python (`bool(val)`).
func (e HaltedEntry) IsHalted() bool {
	if e.isText {
		return e.text != ""
	}
	if len(e.rawObj) == 0 {
		return false
	}
	kvs, ok := parseJSONObject(e.rawObj)
	return ok && len(kvs) > 0
}

// Reason retourne la chaîne si c'est une chaîne JSON, le champ `reason` si c'est un objet JSON le portant,
// ou la représentation brute JSON de l'objet sinon (chaîne vide si nulle).
func (e HaltedEntry) Reason() string {
	if e.isText {
		return e.text
	}
	if len(e.rawObj) == 0 {
		return ""
	}
	var obj struct {
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal(e.rawObj, &obj); err == nil && obj.Reason != "" {
		return obj.Reason
	}
	return string(e.rawObj)
}

// RawObject retourne une copie du tampon JSON brut si l'entrée a été décodée depuis un objet, sinon nil.
func (e HaltedEntry) RawObject() json.RawMessage {
	if len(e.rawObj) == 0 {
		return nil
	}
	return append(json.RawMessage(nil), e.rawObj...)
}

// String retourne la raison lisible de l'arrêt (pour journalisation).
func (e HaltedEntry) String() string {
	return e.Reason()
}

// Clone retourne une copie indépendante de l'entrée.
func (e HaltedEntry) Clone() HaltedEntry {
	cp := HaltedEntry{
		text:   e.text,
		isText: e.isText,
	}
	if len(e.rawObj) > 0 {
		cp.rawObj = append(json.RawMessage(nil), e.rawObj...)
	}
	return cp
}

// MarshalJSON restitue la représentation JSON exacte : chaîne, objet brut, ou `null` si vide.
func (e HaltedEntry) MarshalJSON() ([]byte, error) {
	if e.isText {
		return json.Marshal(e.text)
	}
	if len(e.rawObj) > 0 {
		return append([]byte(nil), e.rawObj...), nil
	}
	return []byte("null"), nil
}

// UnmarshalJSON décode une chaîne JSON, un objet JSON (préservé tel quel) ou `null`.
func (e *HaltedEntry) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*e = HaltedEntry{}
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		*e = HaltedEntry{text: s, isText: true}
		return nil
	}
	if trimmed[0] == '{' {
		if !json.Valid(trimmed) {
			return errors.New("halted entry: invalid JSON object")
		}
		if _, ok := parseJSONObject(trimmed); !ok {
			return errors.New("halted entry: invalid JSON object")
		}
		*e = HaltedEntry{rawObj: append(json.RawMessage(nil), trimmed...)}
		return nil
	}
	return errors.New("halted entry: JSON string, object or null expected")
}

// PublishedTime représente `osv_db.published` qui peut être un horodatage numérique, une chaîne ISO ou `null` (C-056).
type PublishedTime struct {
	HasNum bool
	Num    Timestamp
	HasStr bool
	Str    string
}

// IsTruthyNonNum indique une chaîne non vide (qui, en Python `published or installed`, n'est pas un nombre -> âge inconnu).
func (p PublishedTime) IsTruthyNonNum() bool { return p.HasStr && p.Str != "" }

// MarshalJSON sérialise en nombre, en chaîne ou en `null`.
func (p PublishedTime) MarshalJSON() ([]byte, error) {
	if p.HasNum {
		return json.Marshal(p.Num)
	}
	if p.HasStr {
		return json.Marshal(p.Str)
	}
	return []byte("null"), nil
}

// UnmarshalJSON décode `null`, une chaîne ou un nombre JSON.
func (p *PublishedTime) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*p = PublishedTime{}
		return nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return err
		}
		*p = PublishedTime{HasStr: true, Str: s}
		return nil
	}
	var ts Timestamp
	if err := json.Unmarshal(trimmed, &ts); err != nil {
		return err
	}
	*p = PublishedTime{HasNum: true, Num: ts}
	return nil
}

// ---------------------------------------------------------------------------------------------- États typés (contrôleur §2.6)

// TaskState représente les 16 états exacts du cycle de vie d'une tâche (`docs/architecture/controller.md` §2.6).
type TaskState string

const (
	TaskStateNew              TaskState = "new"
	TaskStateValidating       TaskState = "validating"
	TaskStateAwaitingCI       TaskState = "awaiting-ci"
	TaskStateRetrying         TaskState = "retrying"
	TaskStateFixing           TaskState = "fixing"
	TaskStateQueuedFix        TaskState = "queued-fix"
	TaskStateRetryFix         TaskState = "retry-fix"
	TaskStateRebased          TaskState = "rebased"
	TaskStateAwaitingRebase   TaskState = "awaiting-rebase"
	TaskStateAwaitingSecurity TaskState = "awaiting-security"
	TaskStateValidated        TaskState = "validated"
	TaskStateMerged           TaskState = "merged"
	TaskStatePromoted         TaskState = "promoted"
	TaskStateRolledBack       TaskState = "rolled-back"
	TaskStateEscalated        TaskState = "escalated"
	TaskStateObsolete         TaskState = "obsolete"
)

// AllTaskStates retourne la liste ordonnée des 16 états de tâche reconnus.
func AllTaskStates() []TaskState {
	return []TaskState{
		TaskStateNew,
		TaskStateValidating,
		TaskStateAwaitingCI,
		TaskStateRetrying,
		TaskStateFixing,
		TaskStateQueuedFix,
		TaskStateRetryFix,
		TaskStateRebased,
		TaskStateAwaitingRebase,
		TaskStateAwaitingSecurity,
		TaskStateValidated,
		TaskStateMerged,
		TaskStatePromoted,
		TaskStateRolledBack,
		TaskStateEscalated,
		TaskStateObsolete,
	}
}

// PromotionState représente les 7 états exacts d'une promotion en production.
type PromotionState string

const (
	PromotionStateNone        PromotionState = ""
	PromotionStateCommitting  PromotionState = "committing"
	PromotionStateWaiting     PromotionState = "waiting"
	PromotionStateDone        PromotionState = "done"
	PromotionStateRollingBack PromotionState = "rolling-back"
	PromotionStateRolledBack  PromotionState = "rolled-back"
	PromotionStateCovered     PromotionState = "covered"
)

// AllPromotionStates retourne la liste des 7 états de promotion reconnus.
func AllPromotionStates() []PromotionState {
	return []PromotionState{
		PromotionStateNone,
		PromotionStateCommitting,
		PromotionStateWaiting,
		PromotionStateDone,
		PromotionStateRollingBack,
		PromotionStateRolledBack,
		PromotionStateCovered,
	}
}

// PreviewState représente l'état d'une préproduction éphémère.
type PreviewState string

const (
	PreviewStateActive  PreviewState = "active"
	PreviewStateRemoved PreviewState = "removed"
)

// ---------------------------------------------------------------------------------------------- MergedSHAs (C-058)

// MergedSHAs mémorise les SHA fusionnés par MCA (`sha -> "repo#pr"`).
// En mémoire, l'ordre d'insertion est conservé pour purger les plus anciens (`Trim`),
// tandis que la sérialisation `state.json` trie les clés lexicographiquement ;
// après relecture de `state.json`, l'ordre suit donc l'ordre du fichier (parité C-058).
type MergedSHAs struct {
	order  []string
	values map[string]string
}

// NewMergedSHAs crée une table vide.
func NewMergedSHAs() *MergedSHAs {
	return &MergedSHAs{values: map[string]string{}}
}

// Set enregistre ou met à jour l'entrée associée à `sha` en préservant son rang d'insertion.
func (m *MergedSHAs) Set(sha, taskKey string) {
	if m.values == nil {
		m.values = map[string]string{}
	}
	if _, exists := m.values[sha]; !exists {
		m.order = append(m.order, sha)
	}
	m.values[sha] = taskKey
}

// Get lit la tâche associée à `sha`.
func (m *MergedSHAs) Get(sha string) (string, bool) {
	if m == nil || m.values == nil {
		return "", false
	}
	v, ok := m.values[sha]
	return v, ok
}

// Delete retire `sha` s'il est présent.
func (m *MergedSHAs) Delete(sha string) {
	if m == nil || m.values == nil {
		return
	}
	if _, ok := m.values[sha]; !ok {
		return
	}
	delete(m.values, sha)
	for i, k := range m.order {
		if k == sha {
			m.order = append(m.order[:i], m.order[i+1:]...)
			break
		}
	}
}

// Len retourne le nombre d'entrées mémorisées.
func (m *MergedSHAs) Len() int {
	if m == nil {
		return 0
	}
	return len(m.values)
}

// Keys retourne une copie des clés dans l'ordre courant.
func (m *MergedSHAs) Keys() []string {
	if m == nil || len(m.order) == 0 {
		return []string{}
	}
	out := make([]string, len(m.order))
	copy(out, m.order)
	return out
}

// Trim conserve au plus `limit` entrées en retirant les plus anciennes selon l'ordre courant.
func (m *MergedSHAs) Trim(limit int) {
	if m == nil || limit < 0 || len(m.order) <= limit {
		return
	}
	drop := len(m.order) - limit
	for _, k := range m.order[:drop] {
		delete(m.values, k)
	}
	m.order = append([]string(nil), m.order[drop:]...)
}

// MarshalJSON sérialise `MergedSHAs` en objet JSON (clés triées).
func (m MergedSHAs) MarshalJSON() ([]byte, error) {
	if len(m.values) == 0 {
		return []byte("{}"), nil
	}
	keys := make([]string, 0, len(m.values))
	for k := range m.values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			buf.WriteByte(',')
		}
		writeJSONStr(&buf, k, false)
		buf.WriteByte(':')
		vb, err := json.Marshal(m.values[k])
		if err != nil {
			return nil, err
		}
		buf.Write(vb)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// UnmarshalJSON recharge `MergedSHAs` dans l'ordre exact d'apparition du fichier JSON.
func (m *MergedSHAs) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*m = MergedSHAs{values: map[string]string{}}
		return nil
	}
	kvs, ok := parseJSONObject(trimmed)
	if !ok {
		return errors.New("merged_shas: JSON object expected")
	}
	m.order = make([]string, 0, len(kvs))
	m.values = make(map[string]string, len(kvs))
	for _, kv := range kvs {
		var val string
		if err := json.Unmarshal(kv.Raw, &val); err != nil {
			return err
		}
		m.Set(kv.Key, val)
	}
	return nil
}

// ---------------------------------------------------------------------------------------------- Modèle de domaine persistant

// State est l'état durable complet sérialisé dans `state.json`.
type State struct {
	Tasks              map[string]*Task                     `json:"tasks"`
	Baselines          map[string]*Baseline                 `json:"baselines"`
	PipelinesSeen      []string                             `json:"pipelines_seen"`
	Violations         []Violation                          `json:"violations"`
	Halted             map[string]HaltedEntry               `json:"halted,omitzero"`
	AdminLog           []AdminLogEntry                      `json:"admin_log,omitzero"`
	Reference          map[string]*ReferenceEntry           `json:"reference,omitzero"`
	VulnBaseline       map[string]VulnBaselineEntry         `json:"vuln_baseline,omitzero"`
	VulnExcepted       map[string]VulnExceptedEntry         `json:"vuln_excepted,omitzero"`
	VulnFirstSeen      map[string]map[string]Timestamp      `json:"vuln_first_seen,omitzero"`
	QualityDebt        map[string]*QualityDebt              `json:"quality_debt,omitzero"`
	SecurityScan       map[string]*SecurityScan             `json:"security_scan,omitzero"`
	DebtIssue          map[string]*DebtIssue                `json:"debt_issue,omitzero"`
	LockRefresh        map[string]*LockRefresh              `json:"lock_refresh,omitzero"`
	MergedSHAs         *MergedSHAs                          `json:"merged_shas,omitempty"`
	Renovate           *RenovateState                       `json:"renovate,omitempty"`
	PlatformPause      *PlatformPause                       `json:"platform_pause,omitempty"`
	PlatformPauseLevee *Timestamp                           `json:"platform_pause_levee,omitempty"`

	// Clés inconnues préservées strictement à la frontière (compatibilité croisée C-141).
	extra map[string]json.RawMessage
}

// ExtraRaw expose en lecture seule une clé inconnue conservée à la frontière (pour tests C-141).
func (s *State) ExtraRaw(key string) (json.RawMessage, bool) {
	if s == nil || s.extra == nil {
		return nil, false
	}
	v, ok := s.extra[key]
	return v, ok
}

type stateAlias State

var knownStateKeys = map[string]bool{
	"tasks": true, "baselines": true, "pipelines_seen": true, "violations": true,
	"halted": true, "admin_log": true, "reference": true, "vuln_baseline": true,
	"vuln_excepted": true, "vuln_first_seen": true, "quality_debt": true,
	"security_scan": true, "debt_issue": true, "lock_refresh": true, "merged_shas": true,
	"renovate": true,
	"platform_pause": true, "platform_pause_levee": true,
}

// UnmarshalJSON décode `State` en conservant toute clé inconnue dans `extra`.
func (s *State) UnmarshalJSON(data []byte) error {
	kvs, ok := parseJSONObject(data)
	if !ok {
		return errors.New("state: JSON object expected")
	}
	var alias stateAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	*s = State(alias)
	if s.Tasks == nil {
		s.Tasks = map[string]*Task{}
	}
	if s.Baselines == nil {
		s.Baselines = map[string]*Baseline{}
	}
	if s.PipelinesSeen == nil {
		s.PipelinesSeen = []string{}
	}
	if s.Violations == nil {
		s.Violations = []Violation{}
	}
	for _, kv := range kvs {
		if !knownStateKeys[kv.Key] {
			if s.extra == nil {
				s.extra = map[string]json.RawMessage{}
			}
			s.extra[kv.Key] = append(json.RawMessage(nil), kv.Raw...)
		}
	}
	return nil
}

// MarshalJSON sérialise `State` en réinjectant les clés inconnues conservées.
func (s State) MarshalJSON() ([]byte, error) {
	alias := stateAlias(s)
	if alias.Tasks == nil {
		alias.Tasks = map[string]*Task{}
	}
	if alias.Baselines == nil {
		alias.Baselines = map[string]*Baseline{}
	}
	if alias.PipelinesSeen == nil {
		alias.PipelinesSeen = []string{}
	}
	if alias.Violations == nil {
		alias.Violations = []Violation{}
	}
	return marshalWithExtra(alias, s.extra)
}

// EnsureMaps initialise les tables optionnelles lorsqu'elles sont nulles.
func (s *State) EnsureHalted() map[string]HaltedEntry {
	if s.Halted == nil {
		s.Halted = map[string]HaltedEntry{}
	}
	return s.Halted
}

func (s *State) EnsureReference() map[string]*ReferenceEntry {
	if s.Reference == nil {
		s.Reference = map[string]*ReferenceEntry{}
	}
	return s.Reference
}

func (s *State) EnsureVulnBaseline() map[string]VulnBaselineEntry {
	if s.VulnBaseline == nil {
		s.VulnBaseline = map[string]VulnBaselineEntry{}
	}
	return s.VulnBaseline
}

func (s *State) EnsureVulnExcepted() map[string]VulnExceptedEntry {
	if s.VulnExcepted == nil {
		s.VulnExcepted = map[string]VulnExceptedEntry{}
	}
	return s.VulnExcepted
}

func (s *State) EnsureVulnFirstSeen() map[string]map[string]Timestamp {
	if s.VulnFirstSeen == nil {
		s.VulnFirstSeen = map[string]map[string]Timestamp{}
	}
	return s.VulnFirstSeen
}

func (s *State) EnsureQualityDebt() map[string]*QualityDebt {
	if s.QualityDebt == nil {
		s.QualityDebt = map[string]*QualityDebt{}
	}
	return s.QualityDebt
}

func (s *State) EnsureSecurityScan() map[string]*SecurityScan {
	if s.SecurityScan == nil {
		s.SecurityScan = map[string]*SecurityScan{}
	}
	return s.SecurityScan
}

func (s *State) EnsureDebtIssue() map[string]*DebtIssue {
	if s.DebtIssue == nil {
		s.DebtIssue = map[string]*DebtIssue{}
	}
	return s.DebtIssue
}

func (s *State) EnsureLockRefresh() map[string]*LockRefresh {
	if s.LockRefresh == nil {
		s.LockRefresh = map[string]*LockRefresh{}
	}
	return s.LockRefresh
}

func (s *State) EnsureMergedSHAs() *MergedSHAs {
	if s.MergedSHAs == nil {
		s.MergedSHAs = NewMergedSHAs()
	}
	return s.MergedSHAs
}


// ---------------------------------------------------------------------------------------------- Task & sous-structs

// Task représente une tâche suivie par le contrôleur (`repo#pr`).
// Les 9 champs initialisés à `null` (`head_sha`, `base_sha`, `pipeline`, `active_job`, `digest`,
// `preview`, `merge`, `promotion`, `stop_reason`) ne portent pas `omitempty` pour conserver la
// sémantique exacte de `state.json` et `GET /api/state`.
type Task struct {
	Repo         string         `json:"repo"`
	PR           int64          `json:"pr"`
	State        TaskState      `json:"state"`
	Attempts     int64          `json:"attempts"`
	InfraRetries int64          `json:"infra_retries"`
	HeadSHA      *string        `json:"head_sha"`
	BaseSHA      *string        `json:"base_sha"`
	Pipeline     *int64         `json:"pipeline"`
	ActiveJob    *string        `json:"active_job"`
	Digest       *string        `json:"digest"`
	Preview      *Preview       `json:"preview"`
	Results      *TaskResults   `json:"results"`
	Merge        *MergeInfo     `json:"merge"`
	Promotion    *Promotion     `json:"promotion"`
	StopReason   *string        `json:"stop_reason"`
	History      []HistoryEvent `json:"history"`
	Created      float64        `json:"created"`

	// Champs optionnels renseignés au fil du cycle de vie.
	Project            string                     `json:"project,omitempty"`
	Branch             string                     `json:"branch,omitempty"`
	Actor              core.PolicyActor           `json:"actor,omitempty"`
	RepoID             *int64                     `json:"repo_id,omitempty"`
	ValidatedSHA       string                     `json:"validated_sha,omitempty"`
	RevalidatingSHA    string                     `json:"revalidating_sha,omitempty"`
	RelaunchedHead     string                     `json:"relaunched_head,omitempty"`
	RelaunchFailed     *bool                      `json:"relaunch_failed,omitempty"`
	PRClosed           *bool                      `json:"pr_closed,omitempty"`
	PendingFailure     Nullable[FailureInfo]      `json:"pending_failure,omitzero"`
	LastFailure        *FailureInfo               `json:"last_failure,omitempty"`
	LastPreviewFailure string                     `json:"last_preview_failure,omitempty"`
	FailureRetry       *FailureRetry              `json:"failure_retry,omitempty"`
	PromotionRetry     *PromotionRetry            `json:"promotion_retry,omitempty"`
	MergeAccepted      *MergeAccepted             `json:"merge_accepted,omitempty"`
	RebaseWait         *RebaseWait                `json:"rebase_wait,omitempty"`
	SecurityWait       *SecurityWait              `json:"security_wait,omitempty"`
	SecurityLabel      *bool                      `json:"security_label,omitempty"`
	RemindedAt         *Timestamp                 `json:"reminded_at,omitempty"`
	RetryAt            *float64                   `json:"retry_at,omitempty"`
	RetryPipeline      *int64                     `json:"retry_pipeline,omitempty"`
	FixSHAs            []string                   `json:"fix_shas,omitempty"`
	FixSignatures      []string                   `json:"fix_signatures,omitempty"`
	PauseHeld          *bool                      `json:"pause_held,omitempty"`
	WaitingRenovate    *bool                      `json:"waiting_renovate,omitempty"`
	QualityWaiver      string                     `json:"quality_waiver,omitempty"`
	SonarProject       string                     `json:"sonar_project,omitempty"`
	SonarDeleted       *bool                      `json:"sonar_deleted,omitempty"`
	Evidence           map[string]*EvidenceRecord `json:"evidence,omitzero"`
	UIJob              string                     `json:"ui_job,omitempty"`
	Workers            map[string]*WorkerRecord   `json:"workers,omitzero"`
	JobsSpec           map[string]*JobSpec        `json:"jobs_spec,omitzero"`

	absentCore map[string]bool
	extra      map[string]json.RawMessage
}

// ExtraRaw expose une clé inconnue préservée sur la tâche (tests C-141).
func (t *Task) ExtraRaw(key string) (json.RawMessage, bool) {
	if t == nil || t.extra == nil {
		return nil, false
	}
	v, ok := t.extra[key]
	return v, ok
}

type taskAlias Task

var knownTaskKeys = map[string]bool{
	"repo": true, "pr": true, "state": true, "attempts": true, "infra_retries": true,
	"head_sha": true, "base_sha": true, "pipeline": true, "active_job": true,
	"digest": true, "preview": true, "results": true, "merge": true, "promotion": true,
	"stop_reason": true, "history": true, "created": true,
	"project": true, "branch": true, "actor": true, "repo_id": true, "validated_sha": true,
	"revalidating_sha": true, "relaunched_head": true, "relaunch_failed": true,
	"pr_closed": true, "pending_failure": true, "last_failure": true,
	"last_preview_failure": true, "failure_retry": true, "promotion_retry": true,
	"merge_accepted": true, "rebase_wait": true, "security_wait": true,
	"security_label": true, "reminded_at": true, "retry_at": true,
	"retry_pipeline": true, "fix_shas": true, "fix_signatures": true,
	"pause_held": true, "waiting_renovate": true, "quality_waiver": true,
	"sonar_project": true, "sonar_deleted": true, "evidence": true, "ui_job": true,
	"workers": true, "jobs_spec": true,
}

var coreNullableTaskKeys = []string{
	"head_sha", "base_sha", "pipeline", "active_job",
	"digest", "preview", "merge", "promotion", "stop_reason",
}

func (t *Task) UnmarshalJSON(data []byte) error {
	extra, present, ok := unmarshalExtra(data, knownTaskKeys)
	if !ok {
		return errors.New("task: JSON object expected")
	}
	var alias taskAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	*t = Task(alias)
	if t.Results == nil {
		t.Results = &TaskResults{}
	}
	if t.History == nil {
		t.History = []HistoryEvent{}
	}
	t.extra = extra
	for _, k := range coreNullableTaskKeys {
		if !present[k] {
			if t.absentCore == nil {
				t.absentCore = map[string]bool{}
			}
			t.absentCore[k] = true
		}
	}
	return nil
}

func (t Task) MarshalJSON() ([]byte, error) {
	alias := taskAlias(t)
	if alias.Results == nil {
		alias.Results = &TaskResults{}
	}
	if alias.History == nil {
		alias.History = []HistoryEvent{}
	}
	raw, err := marshalWithExtra(alias, t.extra)
	if err != nil {
		return nil, err
	}
	return stripAbsentNulls(raw, t.absentCore), nil
}

// Helpers d'accès concis pour les champs pointeurs de Task.
func (t *Task) HeadSHAStr() string {
	if t == nil || t.HeadSHA == nil {
		return ""
	}
	return *t.HeadSHA
}

func (t *Task) SetHeadSHA(sha string) { t.HeadSHA = &sha }

func (t *Task) DigestStr() string {
	if t == nil || t.Digest == nil {
		return ""
	}
	return *t.Digest
}

func (t *Task) SetDigest(d string) { t.Digest = &d }

func (t *Task) ActiveJobStr() string {
	if t == nil || t.ActiveJob == nil {
		return ""
	}
	return *t.ActiveJob
}

func (t *Task) SetActiveJob(j string) { t.ActiveJob = &j }

func (t *Task) PipelineNum() int64 {
	if t == nil || t.Pipeline == nil {
		return 0
	}
	return *t.Pipeline
}

func (t *Task) SetPipeline(n int64) { t.Pipeline = &n }

func (t *Task) SetStopReason(r string) { t.StopReason = &r }

func (t *Task) StopReasonStr() string {
	if t == nil || t.StopReason == nil {
		return ""
	}
	return *t.StopReason
}

func (t *Task) EnsureResults() *TaskResults {
	if t.Results == nil {
		t.Results = &TaskResults{}
	}
	return t.Results
}

func (t *Task) EnsureWorkers() map[string]*WorkerRecord {
	if t.Workers == nil {
		t.Workers = map[string]*WorkerRecord{}
	}
	return t.Workers
}

func (t *Task) EnsureJobsSpec() map[string]*JobSpec {
	if t.JobsSpec == nil {
		t.JobsSpec = map[string]*JobSpec{}
	}
	return t.JobsSpec
}

// TaskResults regroupe les résultats des portes de la tâche.
type TaskResults struct {
	Security       *SecurityResult `json:"security,omitempty"`
	Quality        *QualityResult  `json:"quality,omitempty"`
	Preview        *PreviewResult  `json:"preview,omitempty"`
	UIAI           *UIAIResult     `json:"ui_ai,omitempty"`
	UIWaiver       *UIWaiver       `json:"ui_waiver,omitempty"`
	UIRepairWaiver *UIRepairWaiver `json:"ui_repair_waiver,omitempty"`

	extra map[string]json.RawMessage
}

type taskResultsAlias TaskResults

var knownTaskResultsKeys = map[string]bool{
	"security": true, "quality": true, "preview": true,
	"ui_ai": true, "ui_waiver": true, "ui_repair_waiver": true,
}

func (r *TaskResults) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*r = TaskResults{}
		return nil
	}
	kvs, ok := parseJSONObject(trimmed)
	if !ok {
		return errors.New("task.results: JSON object expected")
	}
	var alias taskResultsAlias
	if err := json.Unmarshal(trimmed, &alias); err != nil {
		return err
	}
	*r = TaskResults(alias)
	for _, kv := range kvs {
		if !knownTaskResultsKeys[kv.Key] {
			if r.extra == nil {
				r.extra = map[string]json.RawMessage{}
			}
			r.extra[kv.Key] = append(json.RawMessage(nil), kv.Raw...)
		}
	}
	return nil
}

func (r TaskResults) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(taskResultsAlias(r), r.extra)
}

// EvidenceRecord décrit une preuve archivée dans le registre générique Forgejo.
type EvidenceRecord struct {
	Package string `json:"package,omitempty"`
	Version string `json:"version,omitempty"`
	File    string `json:"file,omitempty"`
	SHA256  string `json:"sha256,omitempty"`
	Bytes   int64  `json:"bytes,omitempty"`
}

// SecurityResult contient le verdict de la porte OSV d'un pipeline candidat.
type SecurityResult struct {
	Verdict  core.OSVVerdict             `json:"verdict"`
	SHA      *string                     `json:"sha,omitempty"`
	Details  *core.OSVEvalDetail         `json:"details"`
	Found    Nullable[[]core.OSVFinding] `json:"found,omitzero"`
	Excepted []core.OSVExceptedFinding   `json:"excepted,omitzero"`
	OSVMode  core.OSVMode                `json:"osv_mode,omitempty"`
}

// QualityCondition représente une condition SonarQube évaluée.
type QualityCondition struct {
	Metric    string `json:"metric,omitempty"`
	Actual    string `json:"actual,omitempty"`
	Threshold string `json:"threshold,omitempty"`
}

// QualityIssue représente un problème SonarQube remonté par la porte qualité.
type QualityIssue struct {
	Rule     *string `json:"rule,omitempty"`
	Severity *string `json:"severity,omitempty"`
	Type     *string `json:"type,omitempty"`
	File     *string `json:"file,omitempty"`
	Line     *int    `json:"line,omitempty"`
	Message  *string `json:"message,omitempty"`
}

// QualityHotspot représente un point sensible de sécurité SonarQube.
type QualityHotspot struct {
	File        string `json:"file,omitempty"`
	Line        int    `json:"line,omitempty"`
	Message     string `json:"message,omitempty"`
	Probability string `json:"probability,omitempty"`
}

// QualityResult contient le verdict de la porte SonarQube.
type QualityResult struct {
	Verdict    string             `json:"verdict"`
	Raw        string             `json:"raw,omitempty"`
	SHA        string             `json:"sha,omitempty"`
	ProjectKey string             `json:"project_key,omitempty"`
	Gate       string             `json:"gate,omitempty"`
	Reason     string             `json:"reason,omitempty"`
	Counts     map[string]string  `json:"counts,omitzero"`
	Conditions []QualityCondition `json:"conditions,omitzero"`
	Issues     []QualityIssue     `json:"issues,omitzero"`
	Hotspots   []QualityHotspot   `json:"hotspots,omitzero"`
}

// PreviewResult enregistre le statut de readiness de la préproduction.
type PreviewResult struct {
	Verdict  string `json:"verdict"`
	Digest   string `json:"digest,omitempty"`
	Revision string `json:"revision,omitempty"`
}

// UIAIResult enregistre le rapport du worker d'inspection d'interface par IA.
type UIAIResult struct {
	Verdict  string            `json:"verdict"`
	Why      string            `json:"why,omitempty"`
	Evidence []*EvidenceRecord `json:"evidence,omitzero"`
	SHA      string            `json:"sha,omitempty"`
	Pipeline int64             `json:"pipeline,omitempty"`
	Reason   string            `json:"reason,omitempty"`
	Details  json.RawMessage   `json:"details,omitempty"`
	Report   json.RawMessage   `json:"report,omitempty"`
}

// UIWaiver mémorise la tolérance security-first sur une étape d'interface.
type UIWaiver struct {
	Step     string    `json:"step"`
	Reason   string    `json:"reason,omitempty"`
	Pipeline int64     `json:"pipeline,omitempty"`
	SHA      string    `json:"sha,omitempty"`
	T        Timestamp `json:"t,omitempty"`
}

// UIRepairWaiver mémorise une dérogation de réparation UI en mode security-first.
type UIRepairWaiver struct {
	Step     string    `json:"step"`
	Reason   string    `json:"reason,omitempty"`
	Source   int64     `json:"source,omitempty"`
	Pipeline int64     `json:"pipeline,omitempty"`
	Child    int64     `json:"child,omitempty"`
	SHA      string    `json:"sha,omitempty"`
	Dispatch string    `json:"dispatch,omitempty"`
	SentAt   Timestamp `json:"sent_at,omitempty"`
	Why      string    `json:"why,omitempty"`
	T        Timestamp `json:"t,omitempty"`
}

// QualityWaiver mémorise la dérogation qualité en mode security-first.
type QualityWaiver struct {
	Reason string    `json:"reason,omitempty"`
	SHA    string    `json:"sha,omitempty"`
	T      Timestamp `json:"t,omitempty"`
}

// Preview décrit l'overlay de préproduction éphémère d'une tâche.
type Preview struct {
	ID        string       `json:"id"`
	Namespace string       `json:"namespace"`
	Revision  string       `json:"revision,omitempty"`
	Digest    string       `json:"digest,omitempty"`
	URL       string       `json:"url,omitempty"`
	State     PreviewState `json:"state"`
	Created   Timestamp    `json:"created"`
	SHA       string       `json:"sha,omitempty"`
	Pipeline  int64        `json:"pipeline,omitempty"`
	RemovedAt *Timestamp   `json:"removed_at,omitempty"`

	extra map[string]json.RawMessage
}

type previewAlias Preview

var knownPreviewKeys = map[string]bool{
	"id": true, "namespace": true, "revision": true, "digest": true,
	"url": true, "state": true, "created": true, "sha": true,
	"pipeline": true, "removed_at": true,
}

func (p *Preview) UnmarshalJSON(data []byte) error {
	kvs, ok := parseJSONObject(data)
	if !ok {
		return errors.New("preview: JSON object expected")
	}
	var alias previewAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	*p = Preview(alias)
	for _, kv := range kvs {
		if !knownPreviewKeys[kv.Key] {
			if p.extra == nil {
				p.extra = map[string]json.RawMessage{}
			}
			p.extra[kv.Key] = append(json.RawMessage(nil), kv.Raw...)
		}
	}
	return nil
}

func (p Preview) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(previewAlias(p), p.extra)
}

// MergeInfo consigne le résultat de la fusion Forgejo.
type MergeInfo struct {
	SHA          string    `json:"sha"`
	PreviousMain *string   `json:"previous_main"`
	T            Timestamp `json:"t"`
}

// MergeAccepted matérialise le jalon 2 de C-141 : fusion acceptée par Forgejo, en attente de promotion.
type MergeAccepted struct {
	SHA          string    `json:"sha,omitempty"`
	PreviousMain *string   `json:"previous_main"`
	T            Timestamp `json:"t"`
}

// Promotion suit l'avancement de la mise en production (jalons 3, 4 et 5 de C-141).
type Promotion struct {
	State            PromotionState   `json:"state"`
	Digest           string           `json:"digest,omitempty"`
	PreviousDigest   Nullable[string] `json:"previous_digest,omitzero"`
	Revision         string           `json:"revision,omitempty"`
	RollbackRevision string           `json:"rollback_revision,omitempty"`
	Reason           string           `json:"reason,omitempty"`
	By               *int64           `json:"by,omitempty"`
	Stage            string           `json:"stage,omitempty"`
	Blocker          string           `json:"blocker,omitempty"`
	PR               *int64           `json:"pr,omitempty"`
	SHA              string           `json:"sha,omitempty"`
	T                Timestamp        `json:"t,omitempty"`

	extra map[string]json.RawMessage
}

// ExtraRaw expose une clé inconnue préservée sur la promotion (tests C-141).
func (p *Promotion) ExtraRaw(key string) (json.RawMessage, bool) {
	if p == nil || p.extra == nil {
		return nil, false
	}
	v, ok := p.extra[key]
	return v, ok
}

type promotionAlias Promotion

var knownPromotionKeys = map[string]bool{
	"state": true, "digest": true, "previous_digest": true, "revision": true,
	"rollback_revision": true, "reason": true, "by": true, "stage": true,
	"blocker": true, "pr": true, "sha": true, "t": true,
}

func (p *Promotion) UnmarshalJSON(data []byte) error {
	kvs, ok := parseJSONObject(data)
	if !ok {
		return errors.New("promotion: JSON object expected")
	}
	var alias promotionAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	*p = Promotion(alias)
	for _, kv := range kvs {
		if !knownPromotionKeys[kv.Key] {
			if p.extra == nil {
				p.extra = map[string]json.RawMessage{}
			}
			p.extra[kv.Key] = append(json.RawMessage(nil), kv.Raw...)
		}
	}
	return nil
}

func (p Promotion) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(promotionAlias(p), p.extra)
}

// PromotionRetry suit les tentatives de reprise de promotion/rollback avec délai progressif.
type PromotionRetry struct {
	N      int64     `json:"n"`
	Since  Timestamp `json:"since,omitempty"`
	At     float64   `json:"at"`
	NextIn int64     `json:"next_in,omitempty"`
	Reason string    `json:"reason,omitempty"`
	Stage  string    `json:"stage,omitempty"`
	Phase  string    `json:"phase,omitempty"`
}

// CandidateCtx capture le contexte d'un appel `/api/candidate-result` pour reprise d'échec.
type CandidateCtx struct {
	Repo     string `json:"repo"`
	PR       int64  `json:"pr"`
	SHA      string `json:"sha"`
	Pipeline int64  `json:"pipeline"`
	Status   string `json:"status,omitempty"`
}

// FailureRetry suit les reprises temporisées d'un traitement d'échec CI.
type FailureRetry struct {
	N        int64         `json:"n"`
	At       float64       `json:"at"`
	Ctx      *CandidateCtx `json:"ctx,omitempty"`
	State    TaskState     `json:"state,omitempty"`
	HeadSHA  *string       `json:"head_sha,omitempty"`
	Pipeline *int64        `json:"pipeline,omitempty"`
	Step     string        `json:"step,omitempty"`
	SHA      string        `json:"sha,omitempty"`
	Reason   string        `json:"reason,omitempty"`
}

// FailureInfo décrit une étape en échec (utilisé par `pending_failure`, `last_failure` et `jobs_spec`).
type FailureInfo struct {
	Step     string            `json:"step"`
	Class    core.FailureClass `json:"class"`
	ExitCode *int              `json:"exit_code"`
	Logs     string            `json:"logs"`
	Reason   string            `json:"reason,omitempty"`
	Pipeline *int64            `json:"pipeline,omitempty"`
	SHA      string            `json:"sha,omitempty"`
}

// PreviewFailureInfo décrit le dernier échec de mise en route d'une préproduction.
type PreviewFailureInfo struct {
	Reason   string `json:"reason,omitempty"`
	Pipeline int64  `json:"pipeline,omitempty"`
	SHA      string `json:"sha,omitempty"`
	Digest   string `json:"digest,omitempty"`
	T        int64  `json:"t,omitempty"`
}

// RebaseWait suit une PR en attente de rebase (conflit ou retard sur main).
type RebaseWait struct {
	Since  float64 `json:"since"`
	Reason string  `json:"reason,omitempty"`
	T      int64   `json:"t,omitempty"`
}

// SecurityWait suit une PR de sécurité en attente d'arbitrage humain.
type SecurityWait struct {
	Blocker  int64   `json:"blocker,omitempty"`
	Phase    string  `json:"phase,omitempty"`
	Since    float64 `json:"since"`
	Pipeline *int64  `json:"pipeline,omitempty"`
	SHA      *string `json:"sha,omitempty"`
	Reason   string  `json:"reason,omitempty"`
	PR       int64   `json:"pr,omitempty"`
	T        int64   `json:"t,omitempty"`
}

// UIJobInfo suit l'état d'un job d'inspection IA d'interface.
type UIJobInfo struct {
	Job      string          `json:"job"`
	Status   string          `json:"status,omitempty"`
	Verdict  string          `json:"verdict,omitempty"`
	Reason   string          `json:"reason,omitempty"`
	URL      string          `json:"url,omitempty"`
	Digest   string          `json:"digest,omitempty"`
	SHA      string          `json:"sha,omitempty"`
	Pipeline int64           `json:"pipeline,omitempty"`
	T        int64           `json:"t,omitempty"`
	Report   json.RawMessage `json:"report,omitempty"`
}

// WorkerRecord contient le jeton haché et les métadonnées d'un worker éphémère (repair ou ui).
type WorkerRecord struct {
	Kind     string           `json:"kind,omitempty"`
	TokenSHA string           `json:"token_sha,omitempty"`
	Expires  float64          `json:"expires,omitempty"`
	SHA      Nullable[string] `json:"sha,omitzero"`
	Consumed Nullable[bool]   `json:"consumed,omitzero"`
	Created  Timestamp        `json:"created,omitempty"`
	Outcome  string           `json:"outcome,omitempty"`
	Pipeline *int64           `json:"pipeline,omitempty"`
}

// IsConsumed retourne vrai si le rapport du worker a déjà été consommé.
func (w *WorkerRecord) IsConsumed() bool {
	return w != nil && w.Consumed.Valid && w.Consumed.Value
}

// JobSpecContract est le contrat envoyé au worker de réparation via `/api/worker/task`.
type JobSpecContract struct {
	Install    string               `json:"install,omitempty"`
	Test       string               `json:"test,omitempty"`
	Modifiable []string             `json:"modifiable,omitzero"`
	Forbidden  []string             `json:"forbidden,omitzero"`
	UITest     *core.RepairUIConfig `json:"ui_test,omitempty"`
}

// JobSpec est la spécification complète d'un job worker conservée côté contrôleur.
type JobSpec struct {
	Repo           string           `json:"repo,omitempty"`
	PR             int64            `json:"pr,omitempty"`
	SHA            string           `json:"sha,omitempty"`
	Pipeline       Nullable[int64]  `json:"pipeline,omitzero"`
	Attempt        int64            `json:"attempt,omitempty"`
	MaxAttempts    int64            `json:"max_attempts,omitempty"`
	Failure        *FailureInfo     `json:"failure,omitempty"`
	UpdateDiff     string           `json:"update_diff,omitempty"`
	Contract       *JobSpecContract `json:"contract,omitempty"`
	Bundle         string           `json:"bundle,omitempty"`
	PublishedFiles []string         `json:"published_files,omitempty"`
	URL            string           `json:"url,omitempty"`
	Digest         string           `json:"digest,omitempty"`
	Journeys       []core.UIJourney `json:"journeys,omitempty"`
}

// HistoryEvent représente une entrée horodatée de `task.history`.
type HistoryEvent struct {
	T               Timestamp         `json:"t"`
	Event           string            `json:"event"`
	Step            string            `json:"step,omitempty"`
	Class           core.FailureClass `json:"class,omitempty"`
	Cls             core.FailureClass `json:"cls,omitempty"`
	Reason          string            `json:"reason,omitempty"`
	ReasonNull      bool              `json:"-"`
	Why             string            `json:"why,omitempty"`
	Detail          string            `json:"detail,omitempty"`
	SHA             string            `json:"sha,omitempty"`
	Head            string            `json:"head,omitempty"`
	Job             string            `json:"job,omitempty"`
	Attempt         *int64            `json:"attempt,omitempty"`
	AttemptsReset   *bool             `json:"attempts_reset,omitempty"`
	Abandoned       *bool             `json:"abandoned,omitempty"`
	Pipeline        *int64            `json:"pipeline,omitempty"`
	Status          *int64            `json:"status,omitempty"`
	Body            string            `json:"body,omitempty"`
	Revision        string            `json:"revision,omitempty"`
	Digest          string            `json:"digest,omitempty"`
	Verdict         string            `json:"verdict,omitempty"`
	Raw             string            `json:"raw,omitempty"`
	OK              *bool             `json:"ok,omitempty"`
	Actor           core.PolicyActor  `json:"actor,omitempty"`
	Files           []string          `json:"files,omitempty"`
	Violations      []string          `json:"violations,omitzero"`
	Package         string            `json:"package,omitempty"`
	Version         string            `json:"version,omitempty"`
	Bytes           *int64            `json:"bytes,omitempty"`
	Stage           string            `json:"stage,omitempty"`
	Outcome         string            `json:"outcome,omitempty"`
	Phase           string            `json:"phase,omitempty"`
	NextIn          *int64            `json:"next_in,omitempty"`
	Blocker         *int64            `json:"blocker,omitempty"`
	By              *int64            `json:"by,omitempty"`
	To              string            `json:"to,omitempty"`
	Key             string            `json:"key,omitempty"`
	Error           string            `json:"error,omitempty"`
	State           TaskState         `json:"state,omitempty"`
	Source          string            `json:"source,omitempty"`
	URL             string            `json:"url,omitempty"`
	ID              string            `json:"id,omitempty"`
	Mode            string            `json:"mode,omitempty"`
	Main            string            `json:"main,omitempty"`
	Present         *bool             `json:"present,omitempty"`
	EvidenceMissing *bool             `json:"evidence_missing,omitempty"`
	Removed         json.RawMessage   `json:"removed,omitempty"`
	Remaining       *int64            `json:"remaining,omitempty"`
	Added           *int64            `json:"added,omitempty"`
	Bugs            Nullable[string]  `json:"bugs,omitzero"`
	Vulnerabilities Nullable[string]  `json:"vulnerabilities,omitzero"`
	Hotspots        Nullable[string]  `json:"hotspots,omitzero"`

	extra map[string]json.RawMessage
}

type historyEventAlias HistoryEvent

var knownHistoryKeys = map[string]bool{
	"t": true, "event": true, "step": true, "class": true, "cls": true, "reason": true,
	"why": true, "detail": true, "sha": true, "head": true, "job": true,
	"attempt": true, "attempts_reset": true, "abandoned": true, "pipeline": true,
	"status": true, "body": true, "revision": true, "digest": true,
	"verdict": true, "raw": true, "ok": true, "actor": true, "files": true, "violations": true,
	"package": true, "version": true, "bytes": true, "stage": true, "outcome": true,
	"phase": true, "next_in": true, "blocker": true, "by": true, "to": true, "key": true,
	"error": true, "state": true, "source": true, "url": true, "id": true, "mode": true,
	"main": true, "present": true, "evidence_missing": true, "removed": true,
	"remaining": true, "added": true, "bugs": true, "vulnerabilities": true, "hotspots": true,
}

func (e *HistoryEvent) UnmarshalJSON(data []byte) error {
	kvs, ok := parseJSONObject(data)
	if !ok {
		return errors.New("history event: JSON object expected")
	}
	var alias historyEventAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	*e = HistoryEvent(alias)
	for _, kv := range kvs {
		if kv.Key == "reason" && bytes.Equal(bytes.TrimSpace(kv.Raw), []byte("null")) {
			e.ReasonNull = true
			continue
		}
		if !knownHistoryKeys[kv.Key] {
			if e.extra == nil {
				e.extra = map[string]json.RawMessage{}
			}
			e.extra[kv.Key] = append(json.RawMessage(nil), kv.Raw...)
		}
	}
	return nil
}

func (e HistoryEvent) MarshalJSON() ([]byte, error) {
	extra := e.extra
	if e.Reason == "" && e.ReasonNull {
		copied := make(map[string]json.RawMessage, len(e.extra)+1)
		for k, v := range e.extra {
			copied[k] = v
		}
		copied["reason"] = json.RawMessage("null")
		extra = copied
	}
	return marshalWithExtra(historyEventAlias(e), extra)
}

// ---------------------------------------------------------------------------------------------- Autres enregistrements globaux

// Baseline consigne le SHA de référence initial de la branche principale d'un projet.
type Baseline struct {
	SHA       string         `json:"sha,omitempty"`
	Validated Nullable[bool] `json:"validated,omitzero"`
	T         Timestamp      `json:"t,omitempty"`

	extra map[string]json.RawMessage
}

type baselineAlias Baseline

var knownBaselineKeys = map[string]bool{"sha": true, "validated": true, "t": true}

func (b *Baseline) UnmarshalJSON(data []byte) error {
	extra, _, ok := unmarshalExtra(data, knownBaselineKeys)
	if !ok {
		return errors.New("baseline: JSON object expected")
	}
	var alias baselineAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	*b = Baseline(alias)
	b.extra = extra
	return nil
}

func (b Baseline) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(baselineAlias(b), b.extra)
}

// Violation enregistre un commit non validé détecté sur la branche principale.
type Violation struct {
	T    Timestamp `json:"t,omitempty"`
	Repo string    `json:"repo,omitempty"`
	SHA  string    `json:"sha,omitempty"`
	What string    `json:"what,omitempty"`
}

// ReferenceEntry enregistre la preuve négative OSV d'un projet.
type ReferenceEntry struct {
	Detected   Nullable[bool]      `json:"detected,omitzero"`
	Verdict    core.OSVVerdict     `json:"verdict,omitempty"`
	SHA        Nullable[string]    `json:"sha,omitzero"`
	T          Timestamp           `json:"t,omitempty"`
	Details    *core.OSVEvalDetail `json:"details,omitempty"`
	LaterCheck *ReferenceEntry     `json:"later_check,omitempty"`

	extra map[string]json.RawMessage
}

// IsDetected retourne vrai si la référence a détecté au moins une faille connue.
func (r *ReferenceEntry) IsDetected() bool {
	return r != nil && r.Detected.Valid && r.Detected.Value
}

type referenceEntryAlias ReferenceEntry

var knownReferenceKeys = map[string]bool{
	"detected": true, "verdict": true, "sha": true, "t": true, "details": true, "later_check": true,
}

func (r *ReferenceEntry) UnmarshalJSON(data []byte) error {
	extra, _, ok := unmarshalExtra(data, knownReferenceKeys)
	if !ok {
		return errors.New("reference entry: JSON object expected")
	}
	var alias referenceEntryAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	*r = ReferenceEntry(alias)
	r.extra = extra
	return nil
}

func (r ReferenceEntry) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(referenceEntryAlias(r), r.extra)
}

// QualityDebt enregistre la dette SonarQube tolérée lors d'une fusion security-first.
type QualityDebt struct {
	PR     int64          `json:"pr,omitempty"`
	Issues []QualityIssue `json:"issues,omitzero"`
	T      Timestamp      `json:"t,omitempty"`

	extra map[string]json.RawMessage
}

type qualityDebtAlias QualityDebt

var knownQualityDebtKeys = map[string]bool{"pr": true, "issues": true, "t": true}

func (q *QualityDebt) UnmarshalJSON(data []byte) error {
	extra, _, ok := unmarshalExtra(data, knownQualityDebtKeys)
	if !ok {
		return errors.New("quality debt: JSON object expected")
	}
	var alias qualityDebtAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	*q = QualityDebt(alias)
	q.extra = extra
	return nil
}

func (q QualityDebt) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(qualityDebtAlias(q), q.extra)
}

// SecurityScan enregistre l'état du dernier scan périodique OSV en production.
type SecurityScan struct {
	T       *Timestamp          `json:"t,omitempty"`
	LastTry Nullable[Timestamp] `json:"last_try,omitzero"`
	Error   Nullable[string]    `json:"error,omitzero"`
	Found   *int64           `json:"found,omitempty"`
	New     []string         `json:"new,omitzero"`

	extra map[string]json.RawMessage
}

type securityScanAlias SecurityScan

var knownSecurityScanKeys = map[string]bool{"t": true, "last_try": true, "error": true, "found": true, "new": true}

func (s *SecurityScan) UnmarshalJSON(data []byte) error {
	extra, _, ok := unmarshalExtra(data, knownSecurityScanKeys)
	if !ok {
		return errors.New("security scan: JSON object expected")
	}
	var alias securityScanAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	*s = SecurityScan(alias)
	s.extra = extra
	return nil
}

func (s SecurityScan) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(securityScanAlias(s), s.extra)
}

// DebtIssue suit l'issue Forgejo de dette de sécurité d'un projet.
type DebtIssue struct {
	N      int64          `json:"n,omitempty"`
	Hash   string         `json:"hash,omitempty"`
	Closed Nullable[bool] `json:"closed,omitzero"`

	extra map[string]json.RawMessage
}

// IsClosed retourne vrai si l'issue de dette est marquée fermée.
func (d *DebtIssue) IsClosed() bool {
	return d != nil && d.Closed.Valid && d.Closed.Value
}

type debtIssueAlias DebtIssue

var knownDebtIssueKeys = map[string]bool{"n": true, "hash": true, "closed": true}

func (d *DebtIssue) UnmarshalJSON(data []byte) error {
	extra, _, ok := unmarshalExtra(data, knownDebtIssueKeys)
	if !ok {
		return errors.New("debt issue: JSON object expected")
	}
	var alias debtIssueAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	*d = DebtIssue(alias)
	d.extra = extra
	return nil
}

func (d DebtIssue) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(debtIssueAlias(d), d.extra)
}

// LockRefresh suit le rafraîchissement automatique du lockfile via Renovate.
// LockRefreshSummary résume une faille indirecte mémorisée dans `lock_refresh.{reachable,manual}`
// (uniquement id, package, version, target et why ; sans fixed ni ids).
type LockRefreshSummary struct {
	ID      string `json:"id,omitempty"`
	Package string `json:"package,omitempty"`
	Version string `json:"version,omitempty"`
	Target  string `json:"target,omitempty"`
	Why     string `json:"why,omitempty"`
}

type LockRefresh struct {
	Main      string               `json:"main,omitempty"`
	Keys      []string             `json:"keys,omitempty"`
	T         Timestamp            `json:"t,omitempty"`
	Reachable []LockRefreshSummary `json:"reachable,omitzero"`
	Manual    []LockRefreshSummary `json:"manual,omitzero"`
	PR        Nullable[int64]        `json:"pr,omitzero"`
	Requested *Timestamp             `json:"requested,omitempty"`
	Job       string                 `json:"job,omitempty"`
	Blocked   Nullable[string]       `json:"blocked,omitzero"`

	extra map[string]json.RawMessage
}

type lockRefreshAlias LockRefresh

var knownLockRefreshKeys = map[string]bool{
	"main": true, "keys": true, "t": true, "reachable": true, "manual": true,
	"pr": true, "requested": true, "job": true, "blocked": true,
}

func (l *LockRefresh) UnmarshalJSON(data []byte) error {
	extra, _, ok := unmarshalExtra(data, knownLockRefreshKeys)
	if !ok {
		return errors.New("lock refresh: JSON object expected")
	}
	var alias lockRefreshAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	*l = LockRefresh(alias)
	l.extra = extra
	return nil
}

func (l LockRefresh) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(lockRefreshAlias(l), l.extra)
}

// RenovateOSVDB résume l'état de la base OSV utilisée par Renovate.
type RenovateOSVDB struct {
	UpdatedAt *int64          `json:"updated_at,omitempty"`
	AgeHours  *int64          `json:"age_hours,omitempty"`
	Path      string          `json:"path,omitempty"`
	Source    string          `json:"source,omitempty"`
	Detail    string          `json:"detail,omitempty"`
	Raw       json.RawMessage `json:"-"`
}

// RenovateState suit la santé du CronJob Renovate.
type RenovateState struct {
	Alert         Nullable[bool]            `json:"alert,omitzero"`
	LastStatus    string                    `json:"last_status,omitempty"`
	LastSuccess   Nullable[Timestamp]       `json:"last_success,omitzero"`
	Detail        string                    `json:"detail,omitempty"`
	WindowMinutes Nullable[int64]           `json:"window_minutes,omitzero"`
	WindowSince   Nullable[Timestamp]       `json:"window_since,omitzero"`
	Checked       Nullable[Timestamp]       `json:"checked,omitzero"`
	OSVDB         Nullable[json.RawMessage] `json:"osv_db,omitzero"`

	extra map[string]json.RawMessage
}

type renovateStateAlias RenovateState

var knownRenovateStateKeys = map[string]bool{
	"alert": true, "last_status": true, "last_success": true, "detail": true,
	"window_minutes": true, "window_since": true, "checked": true, "osv_db": true,
}

func (r *RenovateState) UnmarshalJSON(data []byte) error {
	extra, _, ok := unmarshalExtra(data, knownRenovateStateKeys)
	if !ok {
		return errors.New("renovate state: JSON object expected")
	}
	var alias renovateStateAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	*r = RenovateState(alias)
	r.extra = extra
	return nil
}

func (r RenovateState) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(renovateStateAlias(r), r.extra)
}

// PlatformPause consigne la Pause globale de la plateforme.
type PlatformPause struct {
	Pose             Timestamp          `json:"pose"`
	Par              string             `json:"par"`
	ApprobationAvant map[string]*string `json:"approbation_avant"`
	Avertis          []string           `json:"avertis"`
}

// ForgottenSummary résume ce qui a été supprimé lors d'un `forget-project`.
type ForgottenSummary struct {
	Tasks           int   `json:"tasks"`
	Files           int   `json:"files"`
	Halted          bool  `json:"halted"`
	Reference       bool  `json:"reference"`
	VulnBaseline    bool  `json:"vuln_baseline"`
	VulnExcepted    bool  `json:"vuln_excepted"`
	QualityDebt     bool  `json:"quality_debt"`
	SecurityScan    bool  `json:"security_scan"`
	VulnFirstSeen   bool  `json:"vuln_first_seen"`
	DebtIssue       bool  `json:"debt_issue"`
	Baselines       bool  `json:"baselines"`
	LockRefresh     bool  `json:"lock_refresh"`
	PlatformPause   *bool `json:"platform_pause,omitempty"`
}

// AdminLogEntry journalise une action d'administration dans `admin_log`.
type AdminLogEntry struct {
	T          Timestamp         `json:"t"`
	Action     string            `json:"action"`
	Project    string            `json:"project,omitempty"`
	Reason     string            `json:"reason,omitempty"`
	Was        HaltedEntry       `json:"was,omitzero"`
	Par        string            `json:"par,omitempty"`
	Porte      Nullable[string]  `json:"porte,omitzero"`
	Retenus    []string          `json:"retenus,omitzero"`
	NonRetenus []string          `json:"non_retenus,omitzero"`
	Approved   json.RawMessage   `json:"approved,omitempty"`
	Errors     []string          `json:"errors,omitzero"`
	Forgotten  *ForgottenSummary `json:"forgotten,omitempty"`

	extra map[string]json.RawMessage
}

type adminLogEntryAlias AdminLogEntry

var knownAdminLogKeys = map[string]bool{
	"t": true, "action": true, "project": true, "reason": true, "was": true,
	"par": true, "porte": true, "retenus": true, "non_retenus": true,
	"approved": true, "errors": true, "forgotten": true,
}

func (a *AdminLogEntry) UnmarshalJSON(data []byte) error {
	kvs, ok := parseJSONObject(data)
	if !ok {
		return errors.New("admin_log entry: JSON object expected")
	}
	var alias adminLogEntryAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	*a = AdminLogEntry(alias)
	for _, kv := range kvs {
		if !knownAdminLogKeys[kv.Key] {
			if a.extra == nil {
				a.extra = map[string]json.RawMessage{}
			}
			a.extra[kv.Key] = append(json.RawMessage(nil), kv.Raw...)
		}
	}
	return nil
}

func (a AdminLogEntry) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(adminLogEntryAlias(a), a.extra)
}
