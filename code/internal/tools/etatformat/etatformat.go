// Package etatformat assure la mise en forme texte et JSON des relevés d'état de projet (`mca-platform projects status`).
package etatformat

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	closedWindow = 1800
	pipelinesMax = 20
	mcaPrefix = "**MCA :"
)

// CommentType identifie le type normalisé d'un commentaire MCA.
type CommentType string

const (
	CommentCandidatValideDegrade CommentType = "candidat_valide_degrade"
	CommentCandidatValide        CommentType = "candidat_valide"
	CommentReparationLancee      CommentType = "reparation_lancee"
	CommentCorrectionPubliee     CommentType = "correction_publiee"
	CommentTentativeEchouee      CommentType = "tentative_echouee"
	CommentInterventionHumaine   CommentType = "intervention_humaine"
	CommentConflit               CommentType = "conflit"
	CommentAttenteSecurite       CommentType = "attente_securite"
	CommentRappel                CommentType = "rappel"
	CommentFermeeSansFusion      CommentType = "fermee_sans_fusion"
	CommentRollback              CommentType = "rollback"
	CommentAutre                 CommentType = "autre"
)

var (
	failStates   = map[string]bool{"failure": true, "error": true, "killed": true}
	commentTypes = []struct {
		pattern string
		kind    CommentType
	}{
		{"candidat validé en mode dégradé", CommentCandidatValideDegrade},
		{"candidat validé", CommentCandidatValide},
		{"réparation par l'ia locale lancée", CommentReparationLancee},
		{"correction de l'ia publiée", CommentCorrectionPubliee},
		{"de réparation n'a pas abouti", CommentTentativeEchouee},
		{"intervention humaine requise", CommentInterventionHumaine},
		{"en conflit avec", CommentConflit},
		{"en attente du correctif de sécurité", CommentAttenteSecurite},
		{"rappel", CommentRappel},
		{"pr fermée sans fusion", CommentFermeeSansFusion},
		{"rollback", CommentRollback},
	}
	degradedReasons = []string{"failles de dépendances restantes", "problèmes Sonar non corrigés", "Sonar non analysé", "interface non vérifiée"}
	attemptRe       = regexp.MustCompile(`tentative (\d+)/\d+`)
	platformStates  = map[string]string{
		"pause":      "EN PAUSE (aucune mise à jour de sécurité ; mca-platform platform production)",
		"production": "EN PRODUCTION",
	}
)

// ScalarKind distingue les types JSON scalaires pour préserver la fidélité stricte (int vs float vs bool vs string vs null).
type ScalarKind int

const (
	ScalarNull ScalarKind = iota
	ScalarBool
	ScalarNumber
	ScalarString
)

// Scalar porte une valeur JSON scalaire avec représentation exacte (notamment json.Number).
type Scalar struct {
	Kind ScalarKind
	Bool bool
	Num  json.Number
	Str  string
}

// NewScalarString crée un Scalar chaîne.
func NewScalarString(s string) *Scalar { return &Scalar{Kind: ScalarString, Str: s} }

// NewScalarInt crée un Scalar entier.
func NewScalarInt(n int64) *Scalar {
	return &Scalar{Kind: ScalarNumber, Num: json.Number(strconv.FormatInt(n, 10))}
}

// NewScalarBool crée un Scalar booléen.
func NewScalarBool(b bool) *Scalar { return &Scalar{Kind: ScalarBool, Bool: b} }

// UnmarshalJSON décode une valeur JSON scalaire en conservant la forme exacte des nombres.
func (s *Scalar) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*s = Scalar{Kind: ScalarNull}
		return nil
	}
	switch trimmed[0] {
	case '"':
		var str string
		if err := json.Unmarshal(trimmed, &str); err != nil {
			return err
		}
		*s = Scalar{Kind: ScalarString, Str: str}
		return nil
	case 't', 'f':
		var b bool
		if err := json.Unmarshal(trimmed, &b); err != nil {
			return err
		}
		*s = Scalar{Kind: ScalarBool, Bool: b}
		return nil
	default:
		dec := json.NewDecoder(bytes.NewReader(trimmed))
		dec.UseNumber()
		var v any
		if err := dec.Decode(&v); err != nil {
			return err
		}
		if num, ok := v.(json.Number); ok {
			*s = Scalar{Kind: ScalarNumber, Num: num}
			return nil
		}
		return fmt.Errorf("valeur non scalaire : %s", string(trimmed))
	}
}

// MarshalJSON sérialise le Scalar à l'identique.
func (s Scalar) MarshalJSON() ([]byte, error) {
	switch s.Kind {
	case ScalarNull:
		return []byte("null"), nil
	case ScalarBool:
		if s.Bool {
			return []byte("true"), nil
		}
		return []byte("false"), nil
	case ScalarNumber:
		if s.Num == "" {
			return []byte("0"), nil
		}
		return []byte(s.Num), nil
	case ScalarString:
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(s.Str); err != nil {
			return nil, err
		}
		return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
	}
	return []byte("null"), nil
}

// Truthy évalue la valeur de vérité d'un scalaire.
func (s *Scalar) Truthy() bool {
	if s == nil {
		return false
	}
	switch s.Kind {
	case ScalarNull:
		return false
	case ScalarBool:
		return s.Bool
	case ScalarString:
		return s.Str != ""
	case ScalarNumber:
		f, err := strconv.ParseFloat(string(s.Num), 64)
		return err == nil && f != 0
	}
	return false
}

// PyString formate le scalaire en chaîne lisible.
func (s *Scalar) PyString() string {
	if s == nil {
		return "None"
	}
	switch s.Kind {
	case ScalarNull:
		return "None"
	case ScalarBool:
		if s.Bool {
			return "True"
		}
		return "False"
	case ScalarString:
		return s.Str
	case ScalarNumber:
		return formatNumberString(s.Num)
	}
	return "None"
}

func formatNumberString(n json.Number) string {
	raw := string(n)
	if !strings.ContainsAny(raw, ".eE") {
		return raw
	}
	f, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return raw
	}
	return formatFloat(f)
}

func formatFloat(f float64) string {
	if math.IsNaN(f) {
		return "nan"
	}
	if math.IsInf(f, 1) {
		return "inf"
	}
	if math.IsInf(f, -1) {
		return "-inf"
	}
	abs := math.Abs(f)
	var s string
	if abs == 0 || (abs >= 1e-4 && abs < 1e16) {
		s = strconv.FormatFloat(f, 'f', -1, 64)
	} else {
		s = strconv.FormatFloat(f, 'e', -1, 64)
	}
	if !strings.ContainsAny(s, ".eE") {
		s += ".0"
	}
	return s
}

// Float64 convertit un nombre ou booléen en float64.
func (s *Scalar) Float64() (float64, bool) {
	if s == nil {
		return 0, false
	}
	switch s.Kind {
	case ScalarNull, ScalarString:
		return 0, false
	case ScalarBool:
		if s.Bool {
			return 1, true
		}
		return 0, true
	case ScalarNumber:
		f, err := strconv.ParseFloat(string(s.Num), 64)
		return f, err == nil
	}
	return 0, false
}

// IsIntLike renvoie vrai si le scalaire est un entier ou booléen JSON .
func (s *Scalar) IsIntLike() bool {
	if s == nil {
		return false
	}
	if s.Kind == ScalarBool {
		return true
	}
	if s.Kind != ScalarNumber {
		return false
	}
	raw := string(s.Num)
	if strings.ContainsAny(raw, ".eE") {
		return false
	}
	_, err := strconv.ParseInt(raw, 10, 64)
	return err == nil
}

// Equals compare deux scalaires (nombres/booléens par valeur, chaînes par contenu).
func (s *Scalar) Equals(other *Scalar) bool {
	if s == nil || s.Kind == ScalarNull {
		return other == nil || other.Kind == ScalarNull
	}
	if other == nil || other.Kind == ScalarNull {
		return false
	}
	if s.Kind == ScalarString && other.Kind == ScalarString {
		return s.Str == other.Str
	}
	f1, ok1 := s.Float64()
	f2, ok2 := other.Float64()
	if ok1 && ok2 {
		return f1 == f2
	}
	return false
}

// --- Structures d'entrée (relevé brut) ---

// RawReleve représente le document JSON assemblé par `mca-platform projects status`.
type RawReleve struct {
	Name          *string          `json:"name"`
	Repo          *string          `json:"repo"`
	When          *string          `json:"when"`
	PRs           []RawPR          `json:"prs"`
	State         *RawState        `json:"state"`
	Production    *RawProduction   `json:"production"`
	Previews      []string         `json:"previews"`
	RenovateJob   *RawRenovateJob  `json:"renovate_job"`
	RepairJobs    *string          `json:"repair_jobs"`
	Issues        []RawIssue       `json:"issues"`
	Hosts         *RawHosts        `json:"hosts"`
	Woodpecker    *RawWoodpecker   `json:"woodpecker"`
	Comments      []RawComment     `json:"comments"`
	Nodes         *RawNodes        `json:"nodes"`
	Warnings      []*Scalar        `json:"warnings"`
	Plateforme    *RawPlateforme   `json:"plateforme"`
}

// RawPRLabel représente une étiquette de PR Forgejo.
type RawPRLabel struct {
	Name *Scalar `json:"name"`
}

// RawPRUser représente l'auteur d'une PR Forgejo.
type RawPRUser struct {
	Login *Scalar `json:"login"`
}

// RawPRHead représente le sommet de branche d'une PR Forgejo.
type RawPRHead struct {
	SHA string `json:"sha"`
}

// RawPR représente une PR Forgejo en entrée.
type RawPR struct {
	Number    *Scalar      `json:"number"`
	State     string       `json:"state"`
	Merged    bool         `json:"merged"`
	Labels    []RawPRLabel `json:"labels"`
	Title     string       `json:"title"`
	User      *RawPRUser   `json:"user"`
	UpdatedAt string       `json:"updated_at"`
	MergedAt  string       `json:"merged_at"`
	ClosedAt  string       `json:"closed_at"`
	Head      *RawPRHead   `json:"head"`
}

// RawTaskPromotion représente le bloc promotion d'une tâche MCA.
type RawTaskPromotion struct {
	State *string `json:"state"`
}

// RawRemainingVuln représente une faille restante dans results.security.details.remaining.
type RawRemainingVuln struct {
	Package *Scalar `json:"package"`
	Version *Scalar `json:"version"`
}

// RawSecurityDetails représente details dans results.security.
type RawSecurityDetails struct {
	Remaining []json.RawMessage `json:"remaining"`
}

// RawSecurityResult représente results.security d'une tâche MCA.
type RawSecurityResult struct {
	Verdict string              `json:"verdict"`
	Details *RawSecurityDetails `json:"details"`
}

// RawTaskResults représente results d'une tâche MCA.
type RawTaskResults struct {
	Security *RawSecurityResult `json:"security"`
}

// RawTask représente une tâche MCA dans state.tasks.
type RawTask struct {
	Repo       *string           `json:"repo"`
	PR         *Scalar           `json:"pr"`
	State      *Scalar           `json:"state"`
	Attempts   *Scalar           `json:"attempts"`
	Digest     string            `json:"digest"`
	Promotion  *RawTaskPromotion `json:"promotion"`
	Degraded   *Scalar           `json:"degraded"`
	StopReason *Scalar           `json:"stop_reason"`
	Results    *RawTaskResults   `json:"results"`
}

// OrderedTasks préserve l'ordre d'insertion JSON des tâches dans state.tasks.
type OrderedTasks []RawTask

// UnmarshalJSON lit un objet JSON de tâches en conservant l'ordre des clés.
func (o *OrderedTasks) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*o = nil
		return nil
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return fmt.Errorf("tasks : objet JSON attendu")
	}
	var list []RawTask
	for dec.More() {
		if _, err := dec.Token(); err != nil {
			return err
		}
		var t RawTask
		if err := dec.Decode(&t); err != nil {
			return err
		}
		list = append(list, t)
	}
	if _, err := dec.Token(); err != nil {
		return err
	}
	*o = list
	return nil
}

// RawDebtPackage représente un paquet dans security_debt.packages.
type RawDebtPackage struct {
	Package         *Scalar `json:"package"`
	Version         *Scalar `json:"version"`
	Vulnerabilities *Scalar `json:"vulnerabilities"`
}

// RawSecurityDebt représente la dette de sécurité d'un projet.
type RawSecurityDebt struct {
	Vulnerabilities *Scalar           `json:"vulnerabilities"`
	Excepted        *Scalar           `json:"excepted"`
	QualityIssues   *Scalar           `json:"quality_issues"`
	WaitingPRs      []*Scalar         `json:"waiting_prs"`
	WaitingPRsSet   bool              `json:"-"`
	OverdueFixable  *Scalar           `json:"overdue_fixable"`
	UndeployedPR    *Scalar           `json:"undeployed_pr"`
	LastScan        *Scalar           `json:"last_scan"`
	ScanError       *Scalar           `json:"scan_error"`
	Packages        []json.RawMessage `json:"packages"`
	NonEmpty        bool              `json:"-"`
}

// UnmarshalJSON lit RawSecurityDebt en mémorisant la présence de clés.
func (d *RawSecurityDebt) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	type alias RawSecurityDebt
	var a alias
	if err := json.Unmarshal(trimmed, &a); err != nil {
		return err
	}
	*d = RawSecurityDebt(a)
	d.NonEmpty = jsonObjectNonEmpty(trimmed)
	d.WaitingPRsSet = a.WaitingPRs != nil
	return nil
}

// RawRenovateWitness représente le témoin Renovate du contrôleur.
type RawRenovateWitness struct {
	Alert         *Scalar `json:"alert"`
	LastStatus    *Scalar `json:"last_status"`
	Detail        *Scalar `json:"detail"`
	WindowMinutes *Scalar `json:"window_minutes"`
	NonEmpty      bool    `json:"-"`
}

// UnmarshalJSON lit RawRenovateWitness en mémorisant si l'objet est non vide.
func (r *RawRenovateWitness) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	type alias RawRenovateWitness
	var a alias
	if err := json.Unmarshal(trimmed, &a); err != nil {
		return err
	}
	*r = RawRenovateWitness(a)
	r.NonEmpty = jsonObjectNonEmpty(trimmed)
	return nil
}

// RawReference représente une validation de référence.
type RawReference struct {
	Detected *Scalar `json:"detected"`
	NonEmpty bool    `json:"-"`
}

// UnmarshalJSON lit RawReference en mémorisant si l'objet est non vide.
func (r *RawReference) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	type alias RawReference
	var a alias
	if err := json.Unmarshal(trimmed, &a); err != nil {
		return err
	}
	*r = RawReference(a)
	r.NonEmpty = jsonObjectNonEmpty(trimmed)
	return nil
}

// RawState représente la réponse /api/state embarquée dans le relevé.
type RawState struct {
	Tasks        OrderedTasks                `json:"tasks"`
	Halted       map[string]*Scalar          `json:"halted"`
	SecurityDebt map[string]*RawSecurityDebt `json:"security_debt"`
	Renovate     *RawRenovateWitness         `json:"renovate"`
	Reference    map[string]*RawReference    `json:"reference"`
}

// RawProduction représente l'état de production en entrée.
type RawProduction struct {
	Image    *string  `json:"image,omitempty"`
	Ready    *Scalar  `json:"ready,omitempty"`
	keyOrder []string
}

func readJSONKeyOrder(trimmed []byte) []string {
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	tok, err := dec.Token()
	if err != nil {
		return nil
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return nil
	}
	var order []string
	seen := map[string]bool{}
	for dec.More() {
		kTok, err := dec.Token()
		if err != nil {
			break
		}
		key, _ := kTok.(string)
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			break
		}
		if !seen[key] {
			seen[key] = true
			order = append(order, key)
		}
	}
	return order
}

func marshalOrderedObject(keys []string, lookup func(string) (any, bool)) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	first := true
	for _, k := range keys {
		v, ok := lookup(k)
		if !ok {
			continue
		}
		if !first {
			buf.WriteByte(',')
		}
		first = false
		kb, err := marshalNoEscape(k)
		if err != nil {
			return nil, err
		}
		vb, err := marshalNoEscape(v)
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

func marshalNoEscape(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

// UnmarshalJSON lit RawProduction en conservant l'ordre des clés d'entrée.
func (p *RawProduction) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	type alias RawProduction
	var a alias
	if err := json.Unmarshal(trimmed, &a); err != nil {
		return err
	}
	*p = RawProduction(a)
	p.keyOrder = readJSONKeyOrder(trimmed)
	return nil
}

// MarshalJSON sérialise RawProduction en conservant l'ordre des clés d'entrée (ou {}).
func (p RawProduction) MarshalJSON() ([]byte, error) {
	keys := p.keyOrder
	if len(keys) == 0 {
		if p.Image != nil {
			keys = append(keys, "image")
		}
		if p.Ready != nil {
			keys = append(keys, "ready")
		}
	}
	return marshalOrderedObject(keys, func(k string) (any, bool) {
		switch k {
		case "image":
			return p.Image, true
		case "ready":
			return p.Ready, true
		default:
			return nil, false
		}
	})
}

// RawRenovateJob représente le dernier Job Renovate en entrée.
type RawRenovateJob struct {
	Name     *string  `json:"name,omitempty"`
	Status   *string  `json:"status,omitempty"`
	Time     *string  `json:"time,omitempty"`
	NonEmpty bool     `json:"-"`
	keyOrder []string
}

// UnmarshalJSON lit RawRenovateJob en mémorisant si l'objet est non vide et l'ordre des clés.
func (j *RawRenovateJob) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	type alias RawRenovateJob
	var a alias
	if err := json.Unmarshal(trimmed, &a); err != nil {
		return err
	}
	*j = RawRenovateJob(a)
	j.NonEmpty = jsonObjectNonEmpty(trimmed)
	j.keyOrder = readJSONKeyOrder(trimmed)
	return nil
}

// MarshalJSON sérialise RawRenovateJob en conservant l'ordre des clés d'entrée.
func (j RawRenovateJob) MarshalJSON() ([]byte, error) {
	keys := j.keyOrder
	if len(keys) == 0 {
		if j.Name != nil {
			keys = append(keys, "name")
		}
		if j.Status != nil {
			keys = append(keys, "status")
		}
		if j.Time != nil {
			keys = append(keys, "time")
		}
	}
	return marshalOrderedObject(keys, func(k string) (any, bool) {
		switch k {
		case "name":
			return j.Name, true
		case "status":
			return j.Status, true
		case "time":
			return j.Time, true
		default:
			return nil, false
		}
	})
}

// RawIssue représente une issue Forgejo.
type RawIssue struct {
	Number  *Scalar `json:"number"`
	State   *Scalar `json:"state"`
	HTMLURL *Scalar `json:"html_url"`
	Title   string  `json:"title"`
}

// RawHosts représente les hôtes de la plateforme.
type RawHosts struct {
	Forgejo    *Scalar `json:"forgejo"`
	Woodpecker *Scalar `json:"woodpecker"`
	SonarQube  *Scalar `json:"sonarqube"`
}

// RawPipelineStep représente une étape d'un workflow Woodpecker.
type RawPipelineStep struct {
	Name  *Scalar `json:"name"`
	State string  `json:"state"`
}

// RawPipelineWorkflow représente un workflow dans le détail Woodpecker.
type RawPipelineWorkflow struct {
	Children []RawPipelineStep `json:"children"`
}

// RawPipelineDetail représente le détail d'un pipeline Woodpecker.
type RawPipelineDetail struct {
	Workflows []RawPipelineWorkflow `json:"workflows"`
}

// RawPipeline représente un pipeline Woodpecker en entrée.
type RawPipeline struct {
	Number   *Scalar `json:"number"`
	Event    *Scalar `json:"event"`
	Ref      *Scalar `json:"ref"`
	Branch   *Scalar `json:"branch"`
	Status   *Scalar `json:"status"`
	Message  *Scalar `json:"message"`
	Started  *Scalar `json:"started"`
	Finished *Scalar `json:"finished"`
}

// RawWoodpecker représente le relevé Woodpecker en entrée.
type RawWoodpecker struct {
	Depot     *Scalar                       `json:"depot"`
	Pipelines *[]RawPipeline                `json:"pipelines"`
	Details   map[string]*RawPipelineDetail `json:"details"`
}

// RawComment représente un commentaire de PR Forgejo en entrée.
type RawComment struct {
	PR        *Scalar `json:"pr"`
	Body      *Scalar `json:"body"`
	CreatedAt *Scalar `json:"created_at"`
}

// RawNodes représente le résumé des nœuds du cluster.
type RawNodes struct {
	Prets    *Scalar `json:"prets"`
	Total    *Scalar `json:"total"`
	NonEmpty bool    `json:"-"`
}

// UnmarshalJSON lit RawNodes en mémorisant si l'objet est non vide.
func (n *RawNodes) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	type alias RawNodes
	var a alias
	if err := json.Unmarshal(trimmed, &a); err != nil {
		return err
	}
	*n = RawNodes(a)
	n.NonEmpty = jsonObjectNonEmpty(trimmed)
	return nil
}

// RawPlateforme représente l'état plateforme en entrée.
type RawPlateforme struct {
	Etat          *Scalar `json:"etat"`
	Depuis        *Scalar `json:"depuis"`
	NonEmpty      bool    `json:"-"`
}

// UnmarshalJSON lit RawPlateforme en mémorisant si l'objet est non vide.
func (p *RawPlateforme) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil
	}
	type alias RawPlateforme
	var a alias
	if err := json.Unmarshal(trimmed, &a); err != nil {
		return err
	}
	*p = RawPlateforme(a)
	p.NonEmpty = jsonObjectNonEmpty(trimmed)
	return nil
}

func jsonObjectNonEmpty(trimmed []byte) bool {
	if len(trimmed) < 2 || trimmed[0] != '{' {
		return false
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	tok, err := dec.Token()
	if err != nil {
		return false
	}
	if d, ok := tok.(json.Delim); !ok || d != '{' {
		return false
	}
	return dec.More()
}

// --- Structures de sortie (ordre des champs contractuel C-091) ---

// PullRequestView est la projection d'une PR dans le relevé.
type PullRequestView struct {
	Numero     *Scalar   `json:"numero"`
	Etat       string    `json:"etat"`
	Etiquettes []*Scalar `json:"etiquettes"`
	Titre      string    `json:"titre"`
	Auteur     *Scalar   `json:"auteur"`
	Maj        string    `json:"maj"`
	SHA        string    `json:"sha,omitempty"`
}

// TaskView est la projection d'une tâche MCA dans le relevé.
type TaskView struct {
	PR         *Scalar `json:"pr"`
	Etat       *Scalar `json:"etat"`
	Tentatives *Scalar `json:"tentatives"`
	Digest     string  `json:"digest"`
	Promotion  string  `json:"promotion"`
	Degrade    bool    `json:"degrade"`
	Raison     *string `json:"raison"`
}

// RemainingVulnView décrit une faille restante associée à une PR dégradée.
type RemainingVulnView struct {
	Paquet  string  `json:"paquet"`
	Version string  `json:"version"`
	PR      *Scalar `json:"pr"`
}

// SecurityDebtView décrit la dette de sécurité du projet.
type SecurityDebtView struct {
	Failles                     *Scalar   `json:"failles"`
	FaillesSousException        *Scalar   `json:"failles_sous_exception"`
	Sonar                       *Scalar   `json:"sonar"`
	PRSecuriteEnAttente         []*Scalar `json:"pr_securite_en_attente"`
	CorrectifsEnRetard          *Scalar   `json:"correctifs_en_retard"`
	CorrectifFusionneNonDeploye *Scalar   `json:"correctif_fusionne_non_deploye"`
	DernierScan                 string    `json:"dernier_scan"`
	ErreurScan                  *Scalar   `json:"erreur_scan"`
}

// DebtLibraryView décrit une bibliothèque vulnérable sur main.
type DebtLibraryView struct {
	Paquet  string  `json:"paquet"`
	Version string  `json:"version"`
	Failles *Scalar `json:"failles"`
}

// RenovateWitnessView décrit le témoin Renovate du contrôleur.
type RenovateWitnessView struct {
	Alert         *Scalar `json:"alert"`
	LastStatus    *Scalar `json:"last_status"`
	Detail        *Scalar `json:"detail"`
	WindowMinutes *Scalar `json:"window_minutes"`
}

// ReferenceView décrit la validation de référence.
type ReferenceView struct {
	Detected *Scalar `json:"detected"`
}

// IssueView décrit une issue de dette de sécurité.
type IssueView struct {
	Numero *Scalar `json:"numero"`
	Etat   *Scalar `json:"etat"`
	URL    *Scalar `json:"url"`
}

// HostsView rassemble les hôtes de la plateforme et l'identification du projet.
type HostsView struct {
	Forgejo    *Scalar `json:"forgejo"`
	Woodpecker *Scalar `json:"woodpecker"`
	SonarQube  *Scalar `json:"sonarqube"`
	Depot      *string `json:"depot"`
	Projet     *string `json:"projet"`
}

// PipelineView décrit un pipeline Woodpecker.
type PipelineView struct {
	Numero       *Scalar `json:"numero"`
	Evenement    *Scalar `json:"evenement"`
	Ref          *Scalar `json:"ref"`
	Branche      *Scalar `json:"branche"`
	Statut       *Scalar `json:"statut"`
	EtapeEnEchec *Scalar `json:"etape_en_echec"`
	Message      string  `json:"message"`
	Debut        *Scalar `json:"debut"`
	Fin          *Scalar `json:"fin"`
}

// CommentView décrit un commentaire MCA relevé sur une PR.
type CommentView struct {
	PR        *Scalar     `json:"pr"`
	Type      CommentType `json:"type"`
	Tentative *int        `json:"tentative"`
	Heure     *int64      `json:"heure"`
	Raisons   *[]string   `json:"raisons,omitempty"`
}

// NodesView décrit les nœuds du cluster.
type NodesView struct {
	Prets *Scalar `json:"prets"`
	Total *Scalar `json:"total"`
}

// PlateformeView décrit l'état courant de la plateforme.
type PlateformeView struct {
	Etat          *Scalar `json:"etat"`
	Depuis        *Scalar `json:"depuis"`
}

// Report est le document JSON complet produit par Build et affiché par Render.
type Report struct {
	Projet                  *string              `json:"projet"`
	Depot                   *string              `json:"depot"`
	Horodatage              *string              `json:"horodatage"`
	PullRequests            []PullRequestView    `json:"pull_requests"`
	Taches                  []TaskView           `json:"taches"`
	TachesAnciennesIgnorees int                  `json:"taches_anciennes_ignorees"`
	FaillesRestantes        []RemainingVulnView  `json:"failles_restantes"`
	Arrete                  *Scalar              `json:"arrete"`
	Dette                   *SecurityDebtView    `json:"dette"`
	DetteBibliotheques      []DebtLibraryView    `json:"dette_bibliotheques"`
	RenovateTemoin          *RenovateWitnessView `json:"renovate_temoin"`
	Reference               *ReferenceView       `json:"reference"`
	Production              RawProduction        `json:"production"`
	Preproductions          []string             `json:"preproductions"`
	RenovateJob             *RawRenovateJob      `json:"renovate_job"`
	JobsReparation          []string             `json:"jobs_reparation"`
	IssueDette              []IssueView          `json:"issue_dette"`
	Hotes                   HostsView            `json:"hotes"`
	WoodpeckerDepot         *Scalar              `json:"woodpecker_depot"`
	Pipelines               []PipelineView       `json:"pipelines"`
	CommentairesMCA         []CommentView        `json:"commentaires_mca"`
	Noeuds                  *NodesView           `json:"noeuds"`
	Avertissements          []string             `json:"avertissements"`
	Plateforme              *PlateformeView      `json:"plateforme"`
}

// MarshalJSONIndent sérialise le rapport en JSON UTF-8 indenté d'un espace (format C-091).
func (r *Report) MarshalJSONIndent() (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(r); err != nil {
		return "", err
	}
	return strings.TrimSuffix(buf.String(), "\n"), nil
}

// --- Utilitaires de formatage et dates ---

func isPySpace(r rune) bool {
	return unicode.IsSpace(r) || r == '\x1c' || r == '\x1d' || r == '\x1e' || r == '\x1f'
}

func pyStrip(s string) string {
	return strings.TrimFunc(s, isPySpace)
}

func pySplitLines(s string) []string {
	var out []string
	var cur strings.Builder
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		switch r {
		case '\n', '\v', '\f', '\x1c', '\x1d', '\x1e', '\u0085', '\u2028', '\u2029':
			out = append(out, cur.String())
			cur.Reset()
		case '\r':
			out = append(out, cur.String())
			cur.Reset()
			if i+1 < len(rs) && rs[i+1] == '\n' {
				i++
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

func sliceRunes(s string, n int) string {
	rs := []rune(s)
	if len(rs) > n {
		return string(rs[:n])
	}
	return s
}

func casefold(s string) string { return strings.ToLower(s) }

func ageFromScalar(t *Scalar) string {
	if !t.Truthy() {
		return ""
	}
	f, ok := t.Float64()
	if !ok {
		return ""
	}
	return time.Unix(int64(f), 0).Format("02/01 15:04")
}

func ageFromInt64(t *int64) string {
	if t == nil || *t == 0 {
		return ""
	}
	return time.Unix(*t, 0).Format("02/01 15:04")
}

func parseISOSeconds(iso string) (int64, bool) {
	if iso == "" {
		return 0, false
	}
	s := strings.ReplaceAll(iso, "Z", "+00:00")
	for _, layout := range []string{
		"2006-01-02T15:04:05.999999999-07:00",
		"2006-01-02T15:04:05-07:00",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02T15:04-07:00",
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04",
		"2006-01-02",
		"20060102T150405",
		"20060102",
	} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t.Unix(), true
		}
	}
	return 0, false
}

func firstLine(s *Scalar, n int) string {
	raw := ""
	if s.Truthy() {
		raw = s.PyString()
	}
	lines := pySplitLines(pyStrip(raw))
	l := ""
	if len(lines) > 0 {
		l = pyStrip(lines[0])
	}
	if n > 0 {
		return sliceRunes(l, n)
	}
	return l
}

// PRsToComment liste les numéros des PR dont les commentaires du contrôleur sont relevés.
func PRsToComment(prs []RawPR, now int64) []*Scalar {
	var res []*Scalar
	for _, p := range prs {
		if p.State == "open" {
			if p.Number.IsIntLike() {
				res = append(res, p.Number)
			}
			continue
		}
		ts := p.MergedAt
		if ts == "" {
			ts = p.ClosedAt
		}
		if t, ok := parseISOSeconds(ts); ok && now-t < closedWindow {
			if p.Number.IsIntLike() {
				res = append(res, p.Number)
			}
		}
	}
	return res
}

func classifyComment(line string) (CommentType, bool) {
	line = strings.ReplaceAll(line, "\u2019", "'")
	if !strings.HasPrefix(line, mcaPrefix) {
		return "", false
	}
	title := casefold(pyStrip(strings.TrimLeft(pyStrip(line[len(mcaPrefix):]), "*")))
	for _, ct := range commentTypes {
		if (ct.kind == CommentRappel && strings.HasPrefix(title, ct.pattern)) ||
			(ct.kind != CommentRappel && strings.Contains(title, ct.pattern)) {
			return ct.kind, true
		}
	}
	return CommentAutre, true
}

func scalarSortKey(s *Scalar) float64 {
	if !s.Truthy() {
		return 0
	}
	f, _ := s.Float64()
	return f
}

func buildComments(list []RawComment) []CommentView {
	type rec struct {
		view      CommentView
		hour, prn float64
	}
	var recs []rec
	for _, c := range list {
		line := firstLine(c.Body, 0)
		ct, ok := classifyComment(line)
		if !ok {
			continue
		}
		var attempt *int
		if m := attemptRe.FindStringSubmatch(line); m != nil {
			n, _ := strconv.Atoi(m[1])
			attempt = &n
		}
		var hour *int64
		var hourKey float64
		if c.CreatedAt.Truthy() {
			if h, ok := parseISOSeconds(c.CreatedAt.PyString()); ok {
				hv := h
				hour = &hv
				hourKey = float64(h)
			}
		}
		view := CommentView{
			PR:        c.PR,
			Type:      ct,
			Tentative: attempt,
			Heure:     hour,
		}
		if ct == CommentCandidatValideDegrade {
			reasons := []string{}
			folded := casefold(line)
			for _, r := range degradedReasons {
				if strings.Contains(folded, casefold(r)) {
					reasons = append(reasons, r)
				}
			}
			view.Raisons = &reasons
		}
		recs = append(recs, rec{view: view, hour: hourKey, prn: scalarSortKey(c.PR)})
	}
	sort.SliceStable(recs, func(i, j int) bool {
		if recs[i].hour != recs[j].hour {
			return recs[i].hour < recs[j].hour
		}
		return recs[i].prn < recs[j].prn
	})
	out := make([]CommentView, len(recs))
	for i, r := range recs {
		out[i] = r.view
	}
	return out
}

func remainingVulns(t RawTask) []RemainingVulnView {
	if t.Results == nil || t.Results.Security == nil || t.Results.Security.Verdict != "degraded" || t.Results.Security.Details == nil {
		return nil
	}
	var out []RemainingVulnView
	for _, raw := range t.Results.Security.Details.Remaining {
		trimmed := bytes.TrimSpace(raw)
		if len(trimmed) == 0 || trimmed[0] != '{' {
			continue
		}
		var item RawRemainingVuln
		if err := json.Unmarshal(trimmed, &item); err != nil {
			continue
		}
		pkg := "?"
		if item.Package.Truthy() {
			pkg = item.Package.PyString()
		}
		ver := "?"
		if item.Version.Truthy() {
			ver = item.Version.PyString()
		}
		out = append(out, RemainingVulnView{Paquet: pkg, Version: ver, PR: t.PR})
	}
	return out
}

func failedStep(detail *RawPipelineDetail) *Scalar {
	if detail == nil {
		return nil
	}
	for _, wf := range detail.Workflows {
		for _, st := range wf.Children {
			if failStates[st.State] {
				return st.Name
			}
		}
	}
	return nil
}

func buildPipelines(wp *RawWoodpecker) (*Scalar, []PipelineView) {
	if wp == nil || wp.Pipelines == nil {
		return nil, nil
	}
	list := *wp.Pipelines
	if len(list) > pipelinesMax {
		list = list[:pipelinesMax]
	}
	out := make([]PipelineView, 0, len(list))
	for _, p := range list {
		var detail *RawPipelineDetail
		if wp.Details != nil {
			detail = wp.Details[p.Number.PyString()]
		}
		var debut, fin *Scalar
		if p.Started.Truthy() {
			debut = p.Started
		}
		if p.Finished.Truthy() {
			fin = p.Finished
		}
		out = append(out, PipelineView{
			Numero:       p.Number,
			Evenement:    p.Event,
			Ref:          p.Ref,
			Branche:      p.Branch,
			Statut:       p.Status,
			EtapeEnEchec: failedStep(detail),
			Message:      firstLine(p.Message, 60),
			Debut:        debut,
			Fin:          fin,
		})
	}
	return wp.Depot, out
}

func ptrStrVal(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func ptrStrEq(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func scalarInSlice(set []*Scalar, target *Scalar) bool {
	for _, s := range set {
		if s.Equals(target) {
			return true
		}
	}
	return false
}

// Build assemble les rubriques typées du relevé à partir du relevé brut.
func Build(data *RawReleve) *Report {
	if data == nil {
		data = &RawReleve{}
	}
	nameStr := ptrStrVal(data.Name)
	current := make([]*Scalar, 0, len(data.PRs))
	prViews := make([]PullRequestView, 0, len(data.PRs))
	for _, p := range data.PRs {
		current = append(current, p.Number)
		state := "fermée"
		switch {
		case p.Merged:
			state = "fusionnée"
		case p.State == "open":
			state = "ouverte"
		}
		labels := make([]*Scalar, 0, len(p.Labels))
		for _, l := range p.Labels {
			labels = append(labels, l.Name)
		}
		var author *Scalar
		if p.User != nil {
			author = p.User.Login
		}
		sha := ""
		if p.Head != nil && p.Head.SHA != "" {
			sha = p.Head.SHA
		}
		prViews = append(prViews, PullRequestView{
			Numero:     p.Number,
			Etat:       state,
			Etiquettes: labels,
			Titre:      sliceRunes(p.Title, 70),
			Auteur:     author,
			Maj:        sliceRunes(p.UpdatedAt, 16),
			SHA:        sha,
		})
	}

	var tasks, old []RawTask
	if data.State != nil {
		for _, t := range data.State.Tasks {
			if ptrStrEq(t.Repo, data.Repo) {
				tasks = append(tasks, t)
			}
		}
	}
	var kept []RawTask
	for _, t := range tasks {
		if len(current) > 0 && !scalarInSlice(current, t.PR) {
			old = append(old, t)
		}
		if len(current) == 0 || scalarInSlice(current, t.PR) {
			kept = append(kept, t)
		}
	}
	sort.SliceStable(kept, func(i, j int) bool {
		return scalarSortKey(kept[i].PR) < scalarSortKey(kept[j].PR)
	})
	last := kept
	if len(last) > 10 {
		last = last[len(last)-10:]
	}
	taches := make([]TaskView, 0, len(last))
	for _, t := range last {
		attempts := t.Attempts
		if attempts == nil {
			attempts = NewScalarInt(0)
		}
		promo := "-"
		if t.Promotion != nil && t.Promotion.State != nil {
			promo = *t.Promotion.State
		}
		var reason *string
		if r := firstLine(t.StopReason, 120); r != "" {
			reason = &r
		}
		taches = append(taches, TaskView{
			PR:         t.PR,
			Etat:       t.State,
			Tentatives: attempts,
			Digest:     sliceRunes(t.Digest, 19),
			Promotion:  promo,
			Degrade:    t.Degraded.Truthy(),
			Raison:     reason,
		})
	}

	restantes := []RemainingVulnView{}
	for _, t := range kept {
		restantes = append(restantes, remainingVulns(t)...)
	}

	var arrete *Scalar
	var dette *SecurityDebtView
	libs := []DebtLibraryView{}
	var temoin *RenovateWitnessView
	var reference *ReferenceView

	if data.State != nil {
		if data.Name != nil && data.State.Halted != nil {
			arrete = data.State.Halted[nameStr]
		}
		if data.Name != nil && data.State.SecurityDebt != nil {
			if d := data.State.SecurityDebt[nameStr]; d != nil && d.NonEmpty {
				lastScan := ageFromScalar(d.LastScan)
				if lastScan == "" {
					lastScan = "jamais"
				}
				dette = &SecurityDebtView{
					Failles:                     d.Vulnerabilities,
					FaillesSousException:        d.Excepted,
					Sonar:                       d.QualityIssues,
					PRSecuriteEnAttente:         d.WaitingPRs,
					CorrectifsEnRetard:          d.OverdueFixable,
					CorrectifFusionneNonDeploye: d.UndeployedPR,
					DernierScan:                 lastScan,
					ErreurScan:                  d.ScanError,
				}
				for _, raw := range d.Packages {
					trimmed := bytes.TrimSpace(raw)
					if len(trimmed) == 0 || trimmed[0] != '{' {
						continue
					}
					var b RawDebtPackage
					if err := json.Unmarshal(trimmed, &b); err != nil {
						continue
					}
					pkg := "?"
					if b.Package.Truthy() {
						pkg = b.Package.PyString()
					}
					ver := "?"
					if b.Version.Truthy() {
						ver = b.Version.PyString()
					}
					libs = append(libs, DebtLibraryView{Paquet: pkg, Version: ver, Failles: b.Vulnerabilities})
				}
			}
		}
		if data.State.Renovate != nil && data.State.Renovate.NonEmpty {
			r := data.State.Renovate
			temoin = &RenovateWitnessView{
				Alert:         r.Alert,
				LastStatus:    r.LastStatus,
				Detail:        r.Detail,
				WindowMinutes: r.WindowMinutes,
			}
		}
		if data.Name != nil && data.State.Reference != nil {
			if ref := data.State.Reference[nameStr]; ref != nil && ref.NonEmpty {
				reference = &ReferenceView{Detected: ref.Detected}
			}
		}
	}

	prod := RawProduction{}
	if data.Production != nil {
		prod = *data.Production
	}
	previews := data.Previews
	if previews == nil {
		previews = []string{}
	}
	jobs := []string{}
	if data.RepairJobs != nil {
		for _, l := range pySplitLines(*data.RepairJobs) {
			if s := pyStrip(l); s != "" {
				jobs = append(jobs, s)
			}
		}
	}
	issues := []IssueView{}
	for _, i := range data.Issues {
		if i.Title == "MCA — dette de sécurité" {
			issues = append(issues, IssueView{Numero: i.Number, Etat: i.State, URL: i.HTMLURL})
		}
	}
	hotes := HostsView{Depot: data.Repo, Projet: data.Name}
	if data.Hosts != nil {
		hotes.Forgejo = data.Hosts.Forgejo
		hotes.Woodpecker = data.Hosts.Woodpecker
		hotes.SonarQube = data.Hosts.SonarQube
	}
	wpDepot, wpPipes := buildPipelines(data.Woodpecker)
	var noeuds *NodesView
	if data.Nodes != nil && data.Nodes.NonEmpty {
		noeuds = &NodesView{Prets: data.Nodes.Prets, Total: data.Nodes.Total}
	}
	warns := make([]string, 0, len(data.Warnings))
	for _, w := range data.Warnings {
		warns = append(warns, w.PyString())
	}
	var pf *PlateformeView
	if data.Plateforme != nil && data.Plateforme.NonEmpty {
		var etat *Scalar
		if data.Plateforme.Etat.Truthy() {
			etat = data.Plateforme.Etat
		}
		pf = &PlateformeView{
			Etat:          etat,
			Depuis:        data.Plateforme.Depuis,
		}
	}

	return &Report{
		Projet:                  data.Name,
		Depot:                   data.Repo,
		Horodatage:              data.When,
		PullRequests:            prViews,
		Taches:                  taches,
		TachesAnciennesIgnorees: len(old),
		FaillesRestantes:        restantes,
		Arrete:                  arrete,
		Dette:                   dette,
		DetteBibliotheques:      libs,
		RenovateTemoin:          temoin,
		Reference:               reference,
		Production:              prod,
		Preproductions:          previews,
		RenovateJob:             data.RenovateJob,
		JobsReparation:          jobs,
		IssueDette:              issues,
		Hotes:                   hotes,
		WoodpeckerDepot:         wpDepot,
		Pipelines:               wpPipes,
		CommentairesMCA:         buildComments(data.Comments),
		Noeuds:                  noeuds,
		Avertissements:          warns,
		Plateforme:              pf,
	}
}

func formatPtrStr(s *string) string {
	if s == nil {
		return "None"
	}
	return *s
}

func formatScalarList(list []*Scalar) string {
	if list == nil {
		return "None"
	}
	parts := make([]string, len(list))
	for i, s := range list {
		if s != nil && s.Kind == ScalarString {
			parts[i] = "'" + s.Str + "'"
		} else {
			parts[i] = s.PyString()
		}
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

// Render formate le rapport en texte lisible.
func Render(out *Report) string {
	txt, _ := renderReport(out, false)
	return txt
}

func renderReport(out *Report, strict bool) (string, error) {
	var lines []string
	add := func(format string, a ...any) { lines = append(lines, fmt.Sprintf(format, a...)) }

	if out.Plateforme != nil && out.Plateforme.Etat.Truthy() {
		etatStr := out.Plateforme.Etat.PyString()
		label := etatStr
		if t, ok := platformStates[etatStr]; ok {
			label = t
		}
		since := ""
		if out.Plateforme.Depuis.Truthy() {
			since = " depuis le " + ageFromScalar(out.Plateforme.Depuis)
		}
		add("--- Plateforme : %s%s", label, since)
	}
	lines = append(lines, "--- Pull Requests (30 dernières : n°, état, étiquettes, titre)")
	for _, p := range out.PullRequests {
		lbls := make([]string, len(p.Etiquettes))
		for i, l := range p.Etiquettes {
			if strict && (l == nil || l.Kind != ScalarString) {
				return "", fmt.Errorf("TypeError: sequence item %d: expected str instance", i)
			}
			lbls[i] = l.PyString()
		}
		add("  #%s  %s  [%s]  %s  (%s, màj %s)", p.Numero.PyString(), p.Etat, strings.Join(lbls, ", "), p.Titre, p.Auteur.PyString(), p.Maj)
	}
	if len(out.PullRequests) == 0 {
		lines = append(lines, "  (aucune PR)")
	}
	lines = append(lines, "--- Tâches MCA (PR, état, tentatives de réparation, promotion)")
	for _, t := range out.Taches {
		degraded := ""
		if t.Degrade {
			degraded = "  (mode dégradé)"
		}
		add("  #%s  état=%s  tentatives=%s  digest=%s  promotion=%s%s", t.PR.PyString(), t.Etat.PyString(), t.Tentatives.PyString(), t.Digest, t.Promotion, degraded)
	}
	if len(out.Taches) == 0 {
		lines = append(lines, "  (aucune tâche)")
	}
	if out.TachesAnciennesIgnorees > 0 {
		add("  (%d tâche(s) d'une ancienne vie du dépôt, ignorées)", out.TachesAnciennesIgnorees)
	}
	halted := "non"
	if out.Arrete.Truthy() {
		halted = "OUI — " + out.Arrete.PyString()
	}
	lines = append(lines, "--- Projet arrêté (halted) : "+halted)
	if d := out.Dette; d != nil {
		errTxt := ""
		if d.ErreurScan.Truthy() {
			errTxt = " (erreur : " + d.ErreurScan.PyString() + ")"
		}
		undeployed := "aucun"
		if d.CorrectifFusionneNonDeploye.Truthy() {
			undeployed = d.CorrectifFusionneNonDeploye.PyString()
		}
		add("--- Dette de sécurité : %s faille(s) connue(s) en production, %s problème(s) Sonar, PR de sécurité en attente %s, correctifs en retard (>24 h) %s, correctif fusionné non déployé : %s, dernier scan %s%s",
			d.Failles.PyString(), d.Sonar.PyString(), formatScalarList(d.PRSecuriteEnAttente), d.CorrectifsEnRetard.PyString(), undeployed, d.DernierScan, errTxt)
		if d.FaillesSousException.Truthy() {
			add("    dont %s faille(s) présente(s) sous exception de l'administrateur (acceptées, pas corrigées)", d.FaillesSousException.PyString())
		}
	} else {
		lines = append(lines, "--- Dette de sécurité : projet inconnu du contrôleur")
	}
	if r := out.RenovateTemoin; r != nil {
		alert := ""
		if r.Alert.Truthy() {
			alert = " ALERTE"
		}
		add("--- Renovate (témoin du contrôleur) : %s — %s%s", r.LastStatus.PyString(), r.Detail.PyString(), alert)
	} else {
		lines = append(lines, "--- Renovate (témoin du contrôleur) : aucune information")
	}
	if ref := out.Reference; ref != nil {
		add("--- Validation de référence : enregistrée (detected=%s)", ref.Detected.PyString())
	} else {
		lines = append(lines, "--- Validation de référence : absente")
	}
	add("--- Production (%s-prod)", formatPtrStr(out.Projet))
	if out.Production.Image != nil && *out.Production.Image != "" {
		ready := NewScalarInt(0)
		if out.Production.Ready.Truthy() {
			ready = out.Production.Ready
		}
		add("  image : %s", *out.Production.Image)
		note := ""
		if !ready.Truthy() {
			note = "  (aucune promotion encore effectuée)"
		}
		add("  pods prêts : %s%s", ready.PyString(), note)
	} else {
		lines = append(lines, "  (pas de production : namespace ou Deployment absent)")
	}
	add("--- Préproductions actives : %d", len(out.Preproductions))
	for _, p := range out.Preproductions {
		lines = append(lines, "  "+p)
	}
	lines = append(lines, "--- Dernier passage de Renovate (Job)")
	if j := out.RenovateJob; j != nil && j.NonEmpty {
		if strict && (j.Name == nil || j.Status == nil) {
			return "", fmt.Errorf("KeyError: renovate_job missing name or status")
		}
		t := "?"
		if j.Time != nil && *j.Time != "" {
			t = *j.Time
		}
		add("  %s : %s (%s)", formatPtrStr(j.Name), formatPtrStr(j.Status), t)
	} else {
		lines = append(lines, "  (aucun)")
	}
	lines = append(lines, "--- Jobs de réparation (mca-workers)")
	if len(out.JobsReparation) > 0 {
		for _, l := range out.JobsReparation {
			lines = append(lines, "  "+l)
		}
	} else {
		lines = append(lines, "  (aucun)")
	}
	lines = append(lines, "--- Issue « MCA — dette de sécurité »")
	if len(out.IssueDette) > 0 {
		for _, i := range out.IssueDette {
			add("  #%s %s  %s", i.Numero.PyString(), i.Etat.PyString(), i.URL.PyString())
		}
	} else {
		lines = append(lines, "  (aucune)")
	}
	lines = append(lines, "--- Pipelines (20 derniers : n°, évènement, référence, statut, étape en échec)")
	if out.Pipelines == nil {
		if len(out.Avertissements) == 0 {
			lines = append(lines, "  (non relevés)")
		} else {
			for _, a := range out.Avertissements {
				lines = append(lines, "  (non relevés : "+a+")")
			}
		}
	} else {
		for _, p := range out.Pipelines {
			step := ""
			if p.EtapeEnEchec.Truthy() {
				step = "  (étape en échec : " + p.EtapeEnEchec.PyString() + ")"
			}
			add("  #%s  %s  %s  %s%s  %s", p.Numero.PyString(), p.Evenement.PyString(), p.Ref.PyString(), p.Statut.PyString(), step, p.Message)
		}
		if len(out.Pipelines) == 0 {
			lines = append(lines, "  (aucun pipeline)")
		}
	}
	lines = append(lines, "--- Commentaires MCA (PR ouvertes ou fermées depuis moins de 30 min : PR, type, tentative, heure)")
	if len(out.CommentairesMCA) == 0 {
		lines = append(lines, "  (aucun)")
	} else {
		for _, c := range out.CommentairesMCA {
			att := ""
			if c.Tentative != nil && *c.Tentative != 0 {
				att = fmt.Sprintf(" (tentative %d)", *c.Tentative)
			}
			add("  #%s  %s%s  %s", c.PR.PyString(), c.Type, att, ageFromInt64(c.Heure))
		}
	}
	return strings.Join(lines, "\n"), nil
}

func formatJSONSyntaxError(raw []byte, err error) string {
	var se *json.SyntaxError
	if !errors.As(err, &se) {
		return err.Error()
	}
	pos := int(se.Offset) - 1
	if pos < 0 {
		pos = 0
	}
	if pos > len(raw) {
		pos = len(raw)
	}
	line, col := 1, 1
	for _, r := range string(raw[:pos]) {
		if r == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	msg := se.Error()
	if strings.Contains(msg, "looking for beginning of object key string") {
		return fmt.Sprintf("Expecting property name enclosed in double quotes: line %d column %d (char %d)", line, col, pos)
	}
	return fmt.Sprintf("%s: line %d column %d (char %d)", msg, line, col, pos)
}

// ParseReleve décode un relevé JSON brut en RawReleve.
func ParseReleve(raw []byte) (*RawReleve, error) {
	var data RawReleve
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&data); err != nil {
		return nil, err
	}
	return &data, nil
}

// Main exécute la ligne de commande (arguments sans le nom du programme).
func Main(args []string, out, errw io.Writer) int {
	argv := append([]string{"mca-tools etat-format"}, args...)
	if len(argv) > 1 && argv[1] == "--pr-commentaires" {
		if len(argv) < 3 {
			_, _ = fmt.Fprintln(errw, "IndexError: list index out of range")
			return 1
		}
		raw, err := os.ReadFile(argv[2])
		if err != nil {
			_, _ = fmt.Fprintf(errw, "FileNotFoundError: [Errno 2] No such file or directory: '%s'\n", argv[2])
			return 1
		}
		var list []RawPR
		trimmed := bytes.TrimSpace(raw)
		if len(trimmed) > 0 && trimmed[0] == '[' {
			dec := json.NewDecoder(bytes.NewReader(trimmed))
			dec.UseNumber()
			if err := dec.Decode(&list); err != nil {
				_, _ = fmt.Fprintf(errw, "JSONDecodeError: %s\n", formatJSONSyntaxError(raw, err))
				return 1
			}
		} else {
			var anyVal any
			if err := json.Unmarshal(raw, &anyVal); err != nil {
				_, _ = fmt.Fprintf(errw, "JSONDecodeError: %s\n", formatJSONSyntaxError(raw, err))
				return 1
			}
		}
		now := time.Now().Unix()
		if len(argv) > 3 {
			n, err := strconv.ParseInt(strings.TrimSpace(argv[3]), 10, 64)
			if err != nil {
				_, _ = fmt.Fprintf(errw, "ValueError: invalid literal for int() with base 10: '%s'\n", argv[3])
				return 1
			}
			now = n
		}
		prs := PRsToComment(list, now)
		nums := make([]string, len(prs))
		for i, n := range prs {
			nums[i] = n.PyString()
		}
		_, _ = fmt.Fprintln(out, strings.Join(nums, "\n"))
		return 0
	}
	if len(argv) < 2 {
		_, _ = fmt.Fprintln(errw, "usage : mca-tools etat-format RELEVÉ.json [--json] | --pr-commentaires PRS.json [MAINTENANT]")
		return 1
	}
	path := argv[1]
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			_, _ = fmt.Fprintf(errw, "relevé introuvable : %s (lancez plutôt mca-platform projects status, qui le produit)\n", path)
			return 1
		}
		_, _ = fmt.Fprintf(errw, "OSError: %v\n", err)
		return 1
	}
	data, err := ParseReleve(raw)
	if err != nil {
		_, _ = fmt.Fprintf(errw, "relevé illisible (JSON invalide) : %s : %s\n", path, formatJSONSyntaxError(raw, err))
		return 1
	}
	built := Build(data)
	for _, a := range argv {
		if a == "--json" {
			encoded, err := built.MarshalJSONIndent()
			if err != nil {
				_, _ = fmt.Fprintf(errw, "erreur encodage JSON : %v\n", err)
				return 1
			}
			_, _ = fmt.Fprintln(out, encoded)
			return 0
		}
	}
	txt, err := renderReport(built, true)
	if err != nil {
		_, _ = fmt.Fprintln(errw, err)
		return 1
	}
	_, _ = fmt.Fprintln(out, txt)
	return 0
}
