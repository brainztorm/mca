package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
)

// Constantes de la politique de contrat.
var (
	validPolicyModes    = []PolicyMode{PolicyModeStrict, PolicyModeSecurityFirst}
	validPolicyActors   = []PolicyActor{PolicyActorRenovate, PolicyActorAgent, PolicyActorHuman}
	validOSVModes       = []OSVMode{OSVModeAbsolute, OSVModeProgressive}
	validTolerableSteps = []TolerableStep{TolerableStepPlaywrightFixed, TolerableStepUIAgentRequest}
)

// PyError représente une exception Python conservée à la frontière de validation (contrat C-001).
type PyError struct{ Type, Msg string }

func (e *PyError) Error() string { return e.Type + ": " + e.Msg }

func attrErrorRaw(raw json.RawMessage) *PyError {
	return &PyError{
		Type: "AttributeError",
		Msg:  fmt.Sprintf("'%s' object has no attribute 'get'", rawJSONPyTypeName(raw)),
	}
}

func rawJSONPyTypeName(raw json.RawMessage) string {
	t := bytes.TrimSpace(raw)
	if len(t) == 0 || bytes.Equal(t, []byte("null")) {
		return "NoneType"
	}
	switch t[0] {
	case 't', 'f':
		return "bool"
	case '"':
		return "str"
	case '[':
		return "list"
	case '{':
		return "dict"
	default:
		if isRawInt(t) {
			return "int"
		}
		return "float"
	}
}

func isRawNull(raw json.RawMessage) bool {
	t := bytes.TrimSpace(raw)
	return len(t) == 0 || bytes.Equal(t, []byte("null"))
}

func isRawInt(t []byte) bool {
	if len(t) == 0 {
		return false
	}
	if bytes.ContainsAny(t, ".eE") {
		return false
	}
	_, ok := new(big.Int).SetString(string(t), 10)
	return ok
}

func isRawPositiveInt(raw json.RawMessage) bool {
	t := bytes.TrimSpace(raw)
	if !isRawInt(t) {
		return false
	}
	n, ok := new(big.Int).SetString(string(t), 10)
	return ok && n.Sign() > 0
}

func parseRawString(raw json.RawMessage) (string, bool) {
	t := bytes.TrimSpace(raw)
	if len(t) == 0 || t[0] != '"' {
		return "", false
	}
	var s string
	if err := json.Unmarshal(t, &s); err != nil {
		return "", false
	}
	return s, true
}

func parseRawBool(raw json.RawMessage) (bool, bool) {
	t := bytes.TrimSpace(raw)
	if bytes.Equal(t, []byte("true")) {
		return true, true
	}
	if bytes.Equal(t, []byte("false")) {
		return false, true
	}
	return false, false
}

func isRawTruthy(raw json.RawMessage) bool {
	t := bytes.TrimSpace(raw)
	if len(t) == 0 || bytes.Equal(t, []byte("null")) || bytes.Equal(t, []byte("false")) {
		return false
	}
	if bytes.Equal(t, []byte("true")) {
		return true
	}
	switch t[0] {
	case '"':
		s, ok := parseRawString(t)
		return ok && s != ""
	case '[':
		items, ok := parseJSONArray(t)
		return ok && len(items) > 0
	case '{':
		kvs, ok := parseJSONObject(t)
		return ok && len(kvs) > 0
	default:
		if isRawInt(t) {
			n, ok := new(big.Int).SetString(string(t), 10)
			return ok && n.Sign() != 0
		}
		var f float64
		if err := json.Unmarshal(t, &f); err == nil {
			return f != 0
		}
		return true
	}
}

func formatRawForError(raw json.RawMessage) string {
	t := bytes.TrimSpace(raw)
	if s, ok := parseRawString(t); ok {
		return s
	}
	return formatRawPyRepr(t)
}

func formatPyStringRepr(s string) string {
	quote := byte('\'')
	if strings.ContainsRune(s, '\'') && !strings.ContainsRune(s, '"') {
		quote = '"'
	}
	var b strings.Builder
	b.WriteByte(quote)
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r == rune(quote) {
				b.WriteByte('\\')
				b.WriteRune(r)
			} else if r < 0x20 || r == 0x7f {
				fmt.Fprintf(&b, `\x%02x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte(quote)
	return b.String()
}

func formatRawPyRepr(raw json.RawMessage) string {
	t := bytes.TrimSpace(raw)
	if len(t) == 0 || bytes.Equal(t, []byte("null")) {
		return "None"
	}
	if bytes.Equal(t, []byte("true")) {
		return "True"
	}
	if bytes.Equal(t, []byte("false")) {
		return "False"
	}
	if s, ok := parseRawString(t); ok {
		return formatPyStringRepr(s)
	}
	if items, ok := parseJSONArray(t); ok {
		parts := make([]string, len(items))
		for i, it := range items {
			parts[i] = formatRawPyRepr(it)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	}
	if kvs, ok := parseJSONObject(t); ok {
		parts := make([]string, len(kvs))
		for i, kv := range kvs {
			parts[i] = formatPyStringRepr(kv.Key) + ": " + formatRawPyRepr(kv.Raw)
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return string(t)
}

func lookupKV(kvs []jsonKV, key string) (json.RawMessage, bool) {
	for i := len(kvs) - 1; i >= 0; i-- {
		if kvs[i].Key == key {
			return kvs[i].Raw, true
		}
	}
	return nil, false
}

func joinPolicyModes(xs []PolicyMode) string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = string(x)
	}
	return strings.Join(out, ", ")
}

func joinPolicyActors(xs []PolicyActor) string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = string(x)
	}
	return strings.Join(out, ", ")
}

func joinTolerableSteps(xs []TolerableStep) string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = string(x)
	}
	return strings.Join(out, ", ")
}

func isValidPolicyMode(s string) bool {
	for _, m := range validPolicyModes {
		if string(m) == s {
			return true
		}
	}
	return false
}

func isValidPolicyActor(s string) bool {
	for _, a := range validPolicyActors {
		if string(a) == s {
			return true
		}
	}
	return false
}

func isValidTolerableStep(s string) bool {
	for _, st := range validTolerableSteps {
		if string(st) == s {
			return true
		}
	}
	return false
}

func isValidOSVMode(s string) bool {
	for _, m := range validOSVModes {
		if string(m) == s {
			return true
		}
	}
	return false
}

// ValidatePolicy liste les problèmes du bloc `policy` depuis le JSON brut d'un projet (vide = valide ou absent).
func ValidatePolicy(projectJSON []byte) []string {
	kvs, ok := parseJSONObject(projectJSON)
	if !ok {
		return nil
	}
	polRaw, has := lookupKV(kvs, "policy")
	if !has || isRawNull(polRaw) {
		return nil
	}
	pol, ok := parseJSONObject(polRaw)
	if !ok {
		return []string{"policy: doit être un objet"}
	}
	var problems []string
	for _, kv := range pol {
		if kv.Key != "mode" && kv.Key != "security_first" {
			problems = append(problems, fmt.Sprintf("policy.%s: clé inconnue", kv.Key))
		}
	}
	if modeRaw, hasMode := lookupKV(pol, "mode"); hasMode {
		modeStr, isStr := parseRawString(modeRaw)
		if !isStr || !isValidPolicyMode(modeStr) {
			problems = append(problems, fmt.Sprintf("policy.mode: '%s' invalide (attendu : %s)", formatRawForError(modeRaw), joinPolicyModes(validPolicyModes)))
		}
	}
	var sf []jsonKV
	if sfRaw, hasSF := lookupKV(pol, "security_first"); hasSF {
		parsedSF, isObj := parseJSONObject(sfRaw)
		if !isObj {
			return append(problems, "policy.security_first: doit être un objet")
		}
		sf = parsedSF
	}
	for _, kv := range sf {
		if kv.Key != "actors" && kv.Key != "tolerated_steps" && kv.Key != "osv" {
			problems = append(problems, fmt.Sprintf("policy.security_first.%s: clé inconnue", kv.Key))
		}
	}
	if actorsRaw, hasActors := lookupKV(sf, "actors"); hasActors {
		items, isList := parseJSONArray(actorsRaw)
		bad := !isList || len(items) == 0
		for _, item := range items {
			s, isStr := parseRawString(item)
			if !isStr || !isValidPolicyActor(s) {
				bad = true
			}
		}
		if bad {
			problems = append(problems, fmt.Sprintf("policy.security_first.actors: liste non vide parmi %s", joinPolicyActors(validPolicyActors)))
		}
	}
	if stepsRaw, hasSteps := lookupKV(sf, "tolerated_steps"); hasSteps {
		items, isList := parseJSONArray(stepsRaw)
		bad := !isList
		for _, item := range items {
			s, isStr := parseRawString(item)
			if !isStr || !isValidTolerableStep(s) {
				bad = true
			}
		}
		if bad {
			problems = append(problems, "policy.security_first.tolerated_steps: seules les étapes d'interface peuvent être tolérées "+
				fmt.Sprintf("(%s) ; jamais les tests unitaires ni les contrôles d'intégrité", joinTolerableSteps(validTolerableSteps)))
		}
	}
	if osvRaw, hasOSV := lookupKV(sf, "osv"); hasOSV {
		osvStr, isStr := parseRawString(osvRaw)
		if !isStr || !isValidOSVMode(osvStr) {
			problems = append(problems, "policy.security_first.osv: attendu absolute ou progressive")
		}
	}
	return problems
}

// ValidateProjectPolicy valide le bloc `policy` d'un `*Project` typé.
func ValidateProjectPolicy(project *Project) []string {
	if project == nil {
		return nil
	}
	return ValidatePolicy(projectRawBytes(project))
}

func shellSpecial(s string) bool {
	for _, r := range strings.ReplaceAll(s, ", ", ",") {
		if isPySpace(r) || strings.ContainsRune("'\"`$;&|<>", r) {
			return true
		}
	}
	return false
}

// ValidateQuality liste les problèmes du bloc `quality.sonar` depuis le JSON brut d'un projet.
func ValidateQuality(projectJSON []byte) []string {
	kvs, ok := parseJSONObject(projectJSON)
	if !ok {
		return nil
	}
	qRaw, has := lookupKV(kvs, "quality")
	if !has || isRawNull(qRaw) {
		return nil
	}
	q, isObj := parseJSONObject(qRaw)
	other := false
	for _, kv := range q {
		if kv.Key != "sonar" {
			other = true
		}
	}
	if !isObj || other {
		return []string{"quality: seule la clé `sonar` est connue"}
	}
	snRaw, hasSN := lookupKV(q, "sonar")
	if !hasSN || isRawNull(snRaw) {
		return nil
	}
	sn, isObj := parseJSONObject(snRaw)
	if !isObj {
		return []string{"quality.sonar: doit être un objet"}
	}
	var problems []string
	for _, kv := range sn {
		if kv.Key != "enabled" && kv.Key != "sources" && kv.Key != "exclusions" {
			problems = append(problems, fmt.Sprintf("quality.sonar.%s: clé inconnue", kv.Key))
		}
	}
	if enRaw, hasEn := lookupKV(sn, "enabled"); hasEn {
		if _, isBool := parseRawBool(enRaw); !isBool {
			problems = append(problems, "quality.sonar.enabled: booléen attendu")
		}
	}
	for _, key := range []string{"sources", "exclusions"} {
		if vRaw, hasKey := lookupKV(sn, key); hasKey {
			s, isStr := parseRawString(vRaw)
			if !isStr || StripSpace(s) == "" || shellSpecial(s) {
				problems = append(problems, fmt.Sprintf("quality.sonar.%s: chaîne non vide sans espace ni caractère spécial du shell (liste séparée par des virgules)", key))
			}
		}
	}
	return problems
}

// ValidateProjectQuality valide le bloc `quality` d'un `*Project` typé.
func ValidateProjectQuality(project *Project) []string {
	if project == nil {
		return nil
	}
	return ValidateQuality(projectRawBytes(project))
}

// UISettings retourne la configuration UI du projet, ou nil si le bloc `ui` est absent ou vide.
func UISettings(project *Project) *UIConfig {
	if project == nil || project.UI == nil {
		return nil
	}
	if len(project.RawJSON) > 0 {
		if kvs, ok := parseJSONObject(project.RawJSON); ok {
			uiRaw, has := lookupKV(kvs, "ui")
			if !has {
				return nil
			}
			uiObj, isObj := parseJSONObject(uiRaw)
			if !isObj || len(uiObj) == 0 {
				return nil
			}
		}
	} else if project.UI.Fixed == nil && project.UI.AI == nil {
		return nil
	}
	return project.UI
}

func isConfigName(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !isWordRune(r) && r != '.' && r != '/' && r != '-' {
			return false
		}
	}
	return true
}

// ValidateUI vérifie la configuration Playwright et les parcours d'inspection IA depuis le JSON brut d'un projet.
func ValidateUI(projectJSON []byte) ([]string, error) {
	kvs, ok := parseJSONObject(projectJSON)
	if !ok {
		return nil, nil
	}
	uiRaw, has := lookupKV(kvs, "ui")
	if !has {
		return nil, nil
	}
	ui, isObj := parseJSONObject(uiRaw)
	if !isObj || len(ui) == 0 {
		return nil, nil
	}
	var problems []string
	var fixed []jsonKV
	if fixedRaw, hasFixed := lookupKV(ui, "fixed"); hasFixed && isRawTruthy(fixedRaw) {
		parsedFixed, okFixed := parseJSONObject(fixedRaw)
		if !okFixed {
			return []string{"ui.fixed: objet attendu"}, nil
		}
		fixed = parsedFixed
	}
	cfgRaw, hasCfg := lookupKV(fixed, "config")
	cfg, isStr := parseRawString(cfgRaw)
	if !hasCfg || !isStr || !isConfigName(cfg) {
		problems = append(problems, "ui.fixed.config: configuration Playwright requise quand un bloc `ui` est déclaré")
	}
	if timeoutRaw, hasTimeout := lookupKV(fixed, "timeout_seconds"); hasTimeout {
		if !isRawPositiveInt(timeoutRaw) {
			problems = append(problems, "ui.fixed.timeout_seconds: entier positif attendu")
		}
	}
	if replayRaw, hasReplay := lookupKV(fixed, "local_replay"); hasReplay {
		s, okStr := parseRawString(replayRaw)
		if !okStr || (s != string(LocalReplayAlways) && s != string(LocalReplayUISteps)) {
			problems = append(problems, "ui.fixed.local_replay: always ou ui-steps attendu")
		}
	}
	var build []jsonKV
	if buildRaw, hasBuild := lookupKV(kvs, "build"); hasBuild {
		parsedBuild, okBuild := parseJSONObject(buildRaw)
		if !okBuild {
			return nil, attrErrorRaw(buildRaw)
		}
		build = parsedBuild
	}
	if startRaw, hasStart := lookupKV(build, "start"); hasStart {
		s, okStr := parseRawString(startRaw)
		if !okStr || StripSpace(s) == "" {
			problems = append(problems, "build.start: commande de démarrage attendue")
		}
	}
	aiRaw, hasAI := lookupKV(ui, "ai")
	if !hasAI || isRawNull(aiRaw) {
		return problems, nil
	}
	ai, okAI := parseJSONObject(aiRaw)
	if !okAI {
		return append(problems, "ui.ai: objet attendu"), nil
	}
	for _, flag := range []string{"enabled", "required"} {
		if flagRaw, hasFlag := lookupKV(ai, flag); hasFlag {
			if _, isBool := parseRawBool(flagRaw); !isBool {
				problems = append(problems, "ui.ai.enabled et ui.ai.required: booléens attendus")
				break
			}
		}
	}
	aiEnabled := true
	if enRaw, hasEn := lookupKV(ai, "enabled"); hasEn {
		aiEnabled = isRawTruthy(enRaw)
	}
	aiRequired := true
	if reqRaw, hasReq := lookupKV(ai, "required"); hasReq {
		aiRequired = isRawTruthy(reqRaw)
	}
	journeysRaw, hasJourneys := lookupKV(ai, "journeys")
	if aiEnabled && aiRequired && (!hasJourneys || !isRawTruthy(journeysRaw)) {
		problems = append(problems, "ui.ai.journeys: au moins un parcours est requis quand l'inspection IA est obligatoire")
	}
	return problems, nil
}

// ValidateProjectUI valide le bloc `ui` d'un `*Project` typé.
func ValidateProjectUI(project *Project) ([]string, error) {
	if project == nil {
		return nil, nil
	}
	return ValidateUI(projectRawBytes(project))
}

// ValidateContractBlocks regroupe les trois validations depuis le JSON brut d'un projet (ordre : politique, qualité, interface).
func ValidateContractBlocks(projectJSON []byte) ([]string, error) {
	ui, err := ValidateUI(projectJSON)
	if err != nil {
		return nil, err
	}
	out := append(ValidatePolicy(projectJSON), ValidateQuality(projectJSON)...)
	return append(out, ui...), nil
}

// ValidateProjectContractBlocks valide un `*Project` typé (ordre : politique, qualité, interface).
func ValidateProjectContractBlocks(project *Project) ([]string, error) {
	if project == nil {
		return nil, nil
	}
	return ValidateContractBlocks(projectRawBytes(project))
}
