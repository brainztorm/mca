package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/brainztorm/mca/code/internal/core"
)

func TestAllStatesCountAndValues(t *testing.T) {
	wantTask := []TaskState{
		"new", "validating", "awaiting-ci", "retrying", "fixing", "queued-fix",
		"retry-fix", "rebased", "awaiting-rebase", "awaiting-security",
		"validated", "merged", "promoted", "rolled-back", "escalated", "obsolete",
	}
	gotTask := AllTaskStates()
	if len(gotTask) != 16 || !reflect.DeepEqual(gotTask, wantTask) {
		t.Fatalf("AllTaskStates = %v, want %v", gotTask, wantTask)
	}
	wantPromo := []PromotionState{"", "committing", "waiting", "done", "rolling-back", "rolled-back", "covered"}
	gotPromo := AllPromotionStates()
	if len(gotPromo) != 7 || !reflect.DeepEqual(gotPromo, wantPromo) {
		t.Fatalf("AllPromotionStates = %v, want %v", gotPromo, wantPromo)
	}
}

func TestNewTaskExplicitNullsAndPythonFormat(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	st, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	task := st.Task("ci-admin/demo-app", 7)
	task.Created = 1700000000.5
	task.SetStopReason("arrêté : échec réseau")
	if err := st.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	rawBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	raw := string(rawBytes)

	// Format exact Python : pas de saut de ligne final, indentation 1 espace, ASCII (\uXXXX), clés triées.
	if strings.HasSuffix(raw, "\n") {
		t.Fatalf("state.json must not end with trailing newline")
	}
	if !strings.HasPrefix(raw, "{\n \"baselines\": {},\n") {
		t.Fatalf("unexpected indent/sort prefix:\n%s", raw[:min(len(raw), 120)])
	}
	if !strings.Contains(raw, `"stop_reason": "arr\u00eat\u00e9 : \u00e9chec r\u00e9seau"`) {
		t.Fatalf("expected Python ASCII escaping in state.json:\n%s", raw)
	}

	// Vérifie que les 8 autres champs initialisés à null sont présents explicitement à null.
	for _, field := range []string{"active_job", "base_sha", "digest", "head_sha", "merge", "pipeline", "preview", "promotion"} {
		needle := `"` + field + `": null`
		if !strings.Contains(raw, needle) {
			t.Errorf("missing explicit null field %s in state.json:\n%s", needle, raw)
		}
	}
	if !strings.Contains(raw, `"results": {}`) || !strings.Contains(raw, `"history": []`) || !strings.Contains(raw, `"state": "new"`) {
		t.Errorf("missing defaults in new task:\n%s", raw)
	}

	// Vérifie qu'aucun fichier temporaire ne subsiste après l'écriture atomique.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "state.json" {
		t.Errorf("unexpected files in dir after atomic save: %v", entries)
	}
}

func TestRoundTripPreservesUnknownKeys(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")

	// Simule un state.json produit par un autre contrôleur contenant des clés futures inconnues (C-141).
	seed := `{
 "baselines": {"demo": {"sha": "abc", "t": 100, "validated": true}},
 "future_root_flag": {"nested": [1, 2, 3]},
 "pipelines_seen": ["ci-admin/demo@1"],
 "tasks": {
  "ci-admin/demo#4": {
   "active_job": null,
   "attempts": 1,
   "base_sha": null,
   "created": 1700000000.0,
   "digest": "sha256:aaa",
   "future_task_note": "à conserver",
   "head_sha": "deadbeef",
   "history": [{"event": "validated", "future_ev_k": 42, "t": 123}],
   "infra_retries": 0,
   "merge": null,
   "pipeline": 9,
   "pr": 4,
   "preview": {"created": 10, "future_pv": true, "id": "p1", "namespace": "preview-p1", "state": "active"},
   "promotion": {"digest": "sha256:aaa", "future_promo_k": "keep", "previous_digest": "sha256:000", "state": "committing"},
   "repo": "ci-admin/demo",
   "results": {"future_gate": {"ok": true}},
   "state": "validated",
   "stop_reason": null,
   "workers": {"w1": {"consumed": false, "created": 1, "expires": 9999999999.0, "kind": "repair", "token_sha": "abcd"}}
  }
 },
 "violations": []
}`
	if err := os.WriteFile(path, []byte(seed), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	st, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	if _, ok := st.Data.ExtraRaw("future_root_flag"); !ok {
		t.Fatalf("missing future_root_flag in State.extra")
	}
	task := st.Data.Tasks["ci-admin/demo#4"]
	if task == nil || task.State != TaskStateValidated || task.Promotion == nil || task.Promotion.State != PromotionStateCommitting {
		t.Fatalf("unexpected task loaded: %#v", task)
	}
	if _, ok := task.ExtraRaw("future_task_note"); !ok {
		t.Fatalf("missing future_task_note in Task.extra")
	}
	if _, ok := task.Promotion.ExtraRaw("future_promo_k"); !ok {
		t.Fatalf("missing future_promo_k in Promotion.extra")
	}

	// Re-sauvegarde et vérifie que toutes les clés inconnues survivent.
	if err := st.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	reloaded, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	txt := string(reloaded)
	for _, needle := range []string{
		`"future_root_flag"`,
		`"future_task_note": "\u00e0 conserver"`,
		`"future_ev_k": 42`,
		`"future_pv": true`,
		`"future_promo_k": "keep"`,
		`"future_gate"`,
	} {
		if !strings.Contains(txt, needle) {
			t.Errorf("round-trip lost unknown field %s:\n%s", needle, txt)
		}
	}

	// SnapshotTaskForAPI retire workers & jobs_spec mais conserve les clés inconnues.
	snap, err := SnapshotTaskForAPI(task)
	if err != nil {
		t.Fatalf("SnapshotTaskForAPI: %v", err)
	}
	if snap.Workers != nil || snap.JobsSpec != nil {
		t.Errorf("SnapshotTaskForAPI must strip workers and jobs_spec")
	}
	if _, ok := snap.ExtraRaw("future_task_note"); !ok {
		t.Errorf("SnapshotTaskForAPI lost unknown task field")
	}
}

func TestMergedSHAsOrderAndReloadParity(t *testing.T) {
	// C-058 : en mémoire l'ordre d'insertion est respecté par Trim.
	m := NewMergedSHAs()
	m.Set("zzz", "repo#1")
	m.Set("aaa", "repo#2")
	m.Set("mmm", "repo#3")
	m.Trim(2)
	if _, ok := m.Get("zzz"); ok {
		t.Errorf("expected oldest inserted key zzz to be evicted, got keys=%v", m.Keys())
	}
	if !reflect.DeepEqual(m.Keys(), []string{"aaa", "mmm"}) {
		t.Errorf("in-memory keys = %v, want [aaa mmm]", m.Keys())
	}

	// Après écriture dans state.json (clés triées) et relecture, l'ordre suit le fichier trié.
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	st, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	ms := st.Data.EnsureMergedSHAs()
	ms.Set("ccc", "r#1")
	ms.Set("aaa", "r#2")
	ms.Set("bbb", "r#3")
	if err := st.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	st2, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore reload: %v", err)
	}
	if !reflect.DeepEqual(st2.Data.MergedSHAs.Keys(), []string{"aaa", "bbb", "ccc"}) {
		t.Errorf("reloaded keys = %v, want sorted [aaa bbb ccc]", st2.Data.MergedSHAs.Keys())
	}
	st2.Data.MergedSHAs.Trim(2)
	if !reflect.DeepEqual(st2.Data.MergedSHAs.Keys(), []string{"bbb", "ccc"}) {
		t.Errorf("after reload Trim(2) = %v, want [bbb ccc]", st2.Data.MergedSHAs.Keys())
	}
}

func TestCapsAndCompactJSON(t *testing.T) {
	st, err := NewStore(filepath.Join(t.TempDir(), "state.json"))
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	task := st.Task("r/a", 1)
	for i := 0; i < 205; i++ {
		st.Event(task, HistoryEvent{Event: "tick", Detail: "d"})
	}
	if len(task.History) != 200 {
		t.Errorf("history cap = %d, want 200", len(task.History))
	}
	for i := 0; i < 2005; i++ {
		if st.SeenPipeline("r/a", fmt.Sprintf("%d:result", i)) {
			t.Fatalf("unexpected seen at %d", i)
		}
	}
	if len(st.Data.PipelinesSeen) != 2000 || !st.SeenPipeline("r/a", "2004:result") || st.SeenPipeline("r/a", "0:result") {
		t.Errorf("SeenPipeline cap failed: len=%d", len(st.Data.PipelinesSeen))
	}
	for i := 0; i < 105; i++ {
		st.AddAdminLog(AdminLogEntry{Action: "test"})
	}
	if len(st.Data.AdminLog) != 100 {
		t.Errorf("admin_log cap = %d, want 100", len(st.Data.AdminLog))
	}

	compact, err := MarshalCompactJSON(core.OSVFinding{ID: "GHSA-1", IDs: []string{"GHSA-1"}, Package: "p<é>", Version: "1.0.0"})
	if err != nil {
		t.Fatalf("MarshalCompactJSON: %v", err)
	}
	want := `{"id":"GHSA-1","ids":["GHSA-1"],"package":"p<é>","version":"1.0.0"}`
	if string(compact) != want {
		t.Errorf("MarshalCompactJSON = %s, want %s", string(compact), want)
	}
	var rt core.OSVFinding
	if err := json.Unmarshal(compact, &rt); err != nil || rt.Package != "p<é>" {
		t.Errorf("round-trip compact JSON failed: %#v %v", rt, err)
	}
}

func TestA3RegressionsStateSerializationAndFloatTimestamps(t *testing.T) {
	// C-141 : horodatages flottants écrits par Python time.time()
	raw := `{
  "tasks": {
    "demo/app#7": {
      "repo": "demo/app",
      "pr": 7,
      "state": "ready",
      "created": 1795782937.25,
      "preview": {
        "name": "pr-7",
        "url": "https://pr-7.local",
        "sha": "abc1234",
        "created": 1795782937.911937
      },
      "history": [
        {"t": 1795782937.9, "event": "policy", "verdict": "pass", "violations": []},
        {"t": 1795782938, "event": "quality", "verdict": "pass", "reason": null, "bugs": null, "vulnerabilities": null, "hotspots": null}
      ]
    }
  },
  "security_scans": {"demo/app": {"last_try": 1795782937.5, "error": null, "new": []}},
  "debt_issue": {}
}`
	var st State
	if err := json.Unmarshal([]byte(raw), &st); err != nil {
		t.Fatalf("Unmarshal float timestamps: %v", err)
	}
	task := st.Tasks["demo/app#7"]
	if task == nil || task.Preview == nil {
		t.Fatalf("expected task and preview")
	}
	if task.Preview.Created.Int64() != 1795782937 {
		t.Errorf("preview.created Int64() = %d, want 1795782937", task.Preview.Created.Int64())
	}

	// R4 : champs vides [] / {} / null / omis
	task.Results = &TaskResults{
		Quality: &QualityResult{
			Verdict:    "pass",
			Conditions: []QualityCondition{},
			Counts:     map[string]string{},
			Issues:     []QualityIssue{},
			Hotspots:   []QualityHotspot{},
		},
	}
	task.Promotion = &Promotion{
		State:          PromotionStateCovered,
		PreviousDigest: Null[string](),
	}
	task.Evidence = map[string]*EvidenceRecord{
		"report": {Package: "demo", Version: "1", SHA256: "abc"},
	}

	out, err := MarshalStateJSON(&st)
	if err != nil {
		t.Fatalf("MarshalStateJSON: %v", err)
	}
	s := string(out)
	for _, want := range []string{
		`"debt_issue": {}`,
		`"new": []`,
		`"violations": []`,
		`"bugs": null`,
		`"vulnerabilities": null`,
		`"hotspots": null`,
		`"reason": null`,
		`"conditions": []`,
		`"counts": {}`,
		`"issues": []`,
		`"previous_digest": null`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("serialized state missing %s:\n%s", want, s)
		}
	}
	for _, forbid := range []string{`"file": ""`, `"bytes": 0`} {
		if strings.Contains(s, forbid) {
			t.Errorf("serialized state should omit %s:\n%s", forbid, s)
		}
	}

	// R3 : FormatPythonIndent1JSON conserve l'ordre des clés, tous les champs et échappe les non-ASCII
	rawReport := []byte(`{"z_extra": "éà", "status": "pass", "journeys": [{"id": "home", "screenshots": ["a.png"]}]}`)
	formatted, err := FormatPythonIndent1JSON(rawReport)
	if err != nil {
		t.Fatalf("FormatPythonIndent1JSON: %v", err)
	}
	fs := string(formatted)
	if !strings.Contains(fs, `"z_extra": "\u00e9\u00e0"`) {
		t.Errorf("expected ASCII escape and extra key, got:\n%s", fs)
	}
	if strings.Index(fs, `"z_extra"`) > strings.Index(fs, `"status"`) {
		t.Errorf("expected original key order preserved (sort_keys=False), got:\n%s", fs)
	}
	if !strings.Contains(fs, "\n \"z_extra\"") {
		t.Errorf("expected 1-space indent, got:\n%s", fs)
	}
}

func TestA4StateParityRoundTrips(t *testing.T) {
	// C-010 : tâche minimale n'injecte pas les 9 champs nullables absents
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	seed := `{
  "tasks": {
    "ci-admin/demo-app#3": {
      "repo": "ci-admin/demo-app",
      "pr": 3,
      "state": "validating",
      "attempts": 0,
      "infra_retries": 0,
      "history": [],
      "results": {
        "security": {
          "verdict": "pass",
          "details": {"removed": ["GHSA-waived"]}
        }
      },
      "workers": {"repair-1": {"kind": "repair", "token_sha": "abc"}},
      "jobs_spec": {"repair-1": {"attempt": 1}}
    }
  },
  "baselines": {"demo-app": {"marque": 2}},
  "vuln_baseline": {"demo-app": {"marque": 2}, "other": [{"id": "GHSA-1"}], "clean": []},
  "vuln_excepted": {"demo-app": {"marque": 2}},
  "reference": {"demo-app": {"detected": true}},
  "renovate": {"alert": true, "last_status": "failed", "detail": "état précédent conservé"},
  "pipelines_seen": [],
  "violations": []
}`
	if err := os.WriteFile(path, []byte(seed), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := NewStore(path)
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	if err := s.Save(); err != nil {
		t.Fatalf("store.Save: %v", err)
	}
	outBytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	out := string(outBytes)

	// C-010 : champs absents non injectés
	for _, forbidden := range []string{`"active_job":`, `"base_sha":`, `"digest":`, `"merge":`, `"preview":`, `"promotion":`} {
		if strings.Contains(out, forbidden) {
			t.Fatalf("C-010 unexpected injected field %s in:\n%s", forbidden, out)
		}
	}
	// C-038 : marqueurs legacy préservés
	if !s.Data.VulnBaseline["demo-app"].IsLegacy() || !strings.Contains(out, `"marque": 2`) {
		t.Fatalf("C-038 legacy marker lost:\n%s", out)
	}
	// C-023 : [] reste [] (jamais null)
	if !strings.Contains(out, `"clean": []`) {
		t.Fatalf("C-023 empty vuln_baseline serialized wrong:\n%s", out)
	}
	// C-041 : OSVFinding minimal n'injecte pas ids/package/version
	if strings.Contains(out, `"package": ""`) || strings.Contains(out, `"ids": null`) {
		t.Fatalf("C-041 minimal OSVFinding polluted:\n%s", out)
	}
	// C-056 : reference minimal & renovate minimal
	if strings.Contains(out, `"window_minutes":`) || strings.Contains(out, `"verdict": ""`) {
		t.Fatalf("C-056 minimal reference/renovate polluted:\n%s", out)
	}
	// C-059 : removed avec chaîne préservée
	if !strings.Contains(out, `"GHSA-waived"`) {
		t.Fatalf("C-059 string removed ID lost:\n%s", out)
	}

	// C-053 : PendingFailure mis à Null émet explicitement "pending_failure": null
	s.Data.Tasks["ci-admin/demo-app#3"].PendingFailure = Null[FailureInfo]()
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	out2, _ := os.ReadFile(path)
	if !strings.Contains(string(out2), `"pending_failure": null`) {
		t.Fatalf("C-053 explicit null pending_failure missing:\n%s", string(out2))
	}
}

func TestA5LockRefreshSummaryLastTryZeroAndQualityIssuePointers(t *testing.T) {
	// C-055 : LockRefresh.Reachable et Manual n'émettent ni fixed ni ids.
	lr := LockRefresh{
		Main: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		Keys: []string{"GHSA-dddd|dompurify|2.0.0"},
		Reachable: []LockRefreshSummary{{
			ID: "GHSA-dddd", Package: "dompurify", Version: "2.0.0", Target: "2.0.1",
		}},
		Manual: []LockRefreshSummary{{
			ID: "GHSA-eeee", Package: "dompurify", Version: "2.0.0", Target: "3.0.0", Why: "contrainte ^2.0.0",
		}},
	}
	lrJSON, err := json.Marshal(lr)
	if err != nil {
		t.Fatalf("marshal LockRefresh: %v", err)
	}
	lrStr := string(lrJSON)
	for _, forbidden := range []string{`"fixed"`, `"ids"`} {
		if strings.Contains(lrStr, forbidden) {
			t.Fatalf("C-055 forbidden key %s in LockRefresh JSON: %s", forbidden, lrStr)
		}
	}
	for _, want := range []string{`"target":"2.0.1"`, `"why":"contrainte ^2.0.0"`} {
		if !strings.Contains(lrStr, want) {
			t.Fatalf("C-055 missing %s in LockRefresh JSON: %s", want, lrStr)
		}
	}

	// C-039 : SecurityScan.LastTry = Some(0) préserve "last_try":0, absent reste omis.
	scanZero := SecurityScan{T: TimestampPtr(1700000000), LastTry: Some(Timestamp(0)), Error: Null[string]()}
	bZero, err := json.Marshal(scanZero)
	if err != nil {
		t.Fatalf("marshal SecurityScan zero: %v", err)
	}
	if !strings.Contains(string(bZero), `"last_try":0`) {
		t.Fatalf("C-039 expected last_try:0 in %s", string(bZero))
	}
	scanOmit := SecurityScan{T: TimestampPtr(1700000000), Error: Null[string]()}
	bOmit, err := json.Marshal(scanOmit)
	if err != nil {
		t.Fatalf("marshal SecurityScan omit: %v", err)
	}
	if strings.Contains(string(bOmit), `"last_try"`) {
		t.Fatalf("C-039 expected last_try omitted in %s", string(bOmit))
	}

	// C-042 : QualityIssue minimal {"rule":"r"} garde les champs absents à nil.
	var qi QualityIssue
	if err := json.Unmarshal([]byte(`{"rule":"r"}`), &qi); err != nil {
		t.Fatalf("unmarshal QualityIssue: %v", err)
	}
	if qi.Rule == nil || *qi.Rule != "r" || qi.File != nil || qi.Line != nil || qi.Severity != nil || qi.Message != nil {
		t.Fatalf("C-042 unexpected QualityIssue pointers: %+v", qi)
	}
	bQI, err := json.Marshal(qi)
	if err != nil {
		t.Fatalf("marshal QualityIssue: %v", err)
	}
	if string(bQI) != `{"rule":"r"}` {
		t.Fatalf("C-042 roundtrip = %s, want %s", string(bQI), `{"rule":"r"}`)
	}
}

func TestA6HaltedEntryRoundTripAndAccessors(t *testing.T) {
	// 1. Chaîne JSON : NewHaltedEntry + round-trip + accesseurs.
	strEntry := NewHaltedEntry("échec de promotion PR #7 : timeout")
	if strEntry.IsZero() || !strEntry.IsHalted() {
		t.Fatalf("expected active string HaltedEntry, got IsZero=%v IsHalted=%v", strEntry.IsZero(), strEntry.IsHalted())
	}
	if strEntry.Reason() != "échec de promotion PR #7 : timeout" {
		t.Fatalf("Reason = %q", strEntry.Reason())
	}
	if strEntry.RawObject() != nil {
		t.Fatalf("expected nil RawObject for string entry, got %s", string(strEntry.RawObject()))
	}
	bStr, err := json.Marshal(strEntry)
	if err != nil {
		t.Fatalf("marshal string entry: %v", err)
	}
	var decStr HaltedEntry
	if err := json.Unmarshal(bStr, &decStr); err != nil {
		t.Fatalf("unmarshal string entry: %v", err)
	}
	if !decStr.IsHalted() || decStr.Reason() != strEntry.Reason() {
		t.Fatalf("string round-trip mismatch: %+v", decStr)
	}

	// 2. Objet JSON {"reason":"test","extra":1} : round-trip exact + Reason() + Clone() indépendant.
	var objEntry HaltedEntry
	rawObj := `{"reason":"test","extra":1}`
	if err := json.Unmarshal([]byte(rawObj), &objEntry); err != nil {
		t.Fatalf("unmarshal object entry: %v", err)
	}
	if objEntry.IsZero() || !objEntry.IsHalted() {
		t.Fatalf("expected active object HaltedEntry")
	}
	if objEntry.Reason() != "test" {
		t.Fatalf("object Reason = %q, want %q", objEntry.Reason(), "test")
	}
	bObj, err := json.Marshal(objEntry)
	if err != nil {
		t.Fatalf("marshal object entry: %v", err)
	}
	if string(bObj) != rawObj {
		t.Fatalf("object round-trip = %s, want %s", string(bObj), rawObj)
	}
	cloned := objEntry.Clone()
	if cloned.Reason() != "test" || string(cloned.RawObject()) != rawObj {
		t.Fatalf("cloned object mismatch: %+v", cloned)
	}

	// 3. Objet JSON sans champ reason -> Reason() retourne le brut JSON.
	var objNoReason HaltedEntry
	if err := json.Unmarshal([]byte(`{"code":42}`), &objNoReason); err != nil {
		t.Fatalf("unmarshal object without reason: %v", err)
	}
	if !objNoReason.IsHalted() || objNoReason.Reason() != `{"code":42}` {
		t.Fatalf("object without reason: IsHalted=%v Reason=%q", objNoReason.IsHalted(), objNoReason.Reason())
	}

	// 4. Objet vide {}, chaîne vide "" et null -> IsHalted() == false.
	var emptyObj, emptyStr, nullEntry HaltedEntry
	if err := json.Unmarshal([]byte(`{}`), &emptyObj); err != nil {
		t.Fatalf("unmarshal empty obj: %v", err)
	}
	if emptyObj.IsZero() || emptyObj.IsHalted() {
		t.Fatalf("empty obj: IsZero=%v IsHalted=%v", emptyObj.IsZero(), emptyObj.IsHalted())
	}
	if err := json.Unmarshal([]byte(`""`), &emptyStr); err != nil {
		t.Fatalf("unmarshal empty str: %v", err)
	}
	if emptyStr.IsZero() || emptyStr.IsHalted() {
		t.Fatalf("empty str: IsZero=%v IsHalted=%v", emptyStr.IsZero(), emptyStr.IsHalted())
	}
	if err := json.Unmarshal([]byte(`null`), &nullEntry); err != nil {
		t.Fatalf("unmarshal null: %v", err)
	}
	if !nullEntry.IsZero() || nullEntry.IsHalted() || nullEntry.Reason() != "" {
		t.Fatalf("null entry: IsZero=%v IsHalted=%v Reason=%q", nullEntry.IsZero(), nullEntry.IsHalted(), nullEntry.Reason())
	}

	// 5. Round-trip State façon _rich_seed() (C-124) : halted objet + halted chaîne + security_debt dans extra + admin_log.was.
	tmp := t.TempDir()
	path := filepath.Join(tmp, "state.json")
	seed := `{
  "tasks": {
    "ci-admin/demo-app#7": {"repo": "ci-admin/demo-app", "pr": 7, "state": "merged", "attempts": 1, "promotion": {"state": "committing"}, "history": []}
  },
  "security_debt": {"demo-app": {"issue": 4, "count": 2}},
  "renovate": {"osv_db": {"published": 1700000000.5}},
  "reference": {"demo-app": {"sha": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}},
  "halted": {"demo-app": {"reason": "test"}, "other-app": "rollback manuel"}
}`
	if err := os.WriteFile(path, []byte(seed), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore(_rich_seed): %v", err)
	}
	if !st.Data.Halted["demo-app"].IsHalted() || st.Data.Halted["demo-app"].Reason() != "test" {
		t.Fatalf("demo-app halted = %+v", st.Data.Halted["demo-app"])
	}
	if !st.Data.Halted["other-app"].IsHalted() || st.Data.Halted["other-app"].Reason() != "rollback manuel" {
		t.Fatalf("other-app halted = %+v", st.Data.Halted["other-app"])
	}
	if rawDebt, ok := st.Data.ExtraRaw("security_debt"); !ok || !strings.Contains(string(rawDebt), `"issue": 4`) {
		t.Fatalf("security_debt missing from ExtraRaw: ok=%v raw=%s", ok, string(rawDebt))
	}
	// Ajouter une entrée admin_log avec Was objet et une sans Was (omitzero).
	st.AddAdminLog(AdminLogEntry{T: 1700000001, Action: "resume-project", Project: "demo-app", Reason: "ok", Was: st.Data.Halted["demo-app"].Clone()})
	st.AddAdminLog(AdminLogEntry{T: 1700000002, Action: "forget-project", Project: "other-app"})
	if err := st.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	reloaded, err := NewStore(path)
	if err != nil {
		t.Fatalf("reload after Save: %v", err)
	}
	if reloaded.Data.Halted["demo-app"].Reason() != "test" || len(reloaded.Data.Halted["demo-app"].RawObject()) == 0 {
		t.Fatalf("reloaded demo-app halted lost object shape: %+v", reloaded.Data.Halted["demo-app"])
	}
	if reloaded.Data.Halted["other-app"].Reason() != "rollback manuel" || reloaded.Data.Halted["other-app"].RawObject() != nil {
		t.Fatalf("reloaded other-app halted lost string shape: %+v", reloaded.Data.Halted["other-app"])
	}
	if _, ok := reloaded.Data.ExtraRaw("security_debt"); !ok {
		t.Fatalf("reloaded state lost security_debt extra key")
	}
	if len(reloaded.Data.AdminLog) != 2 {
		t.Fatalf("reloaded AdminLog len = %d, want 2", len(reloaded.Data.AdminLog))
	}
	if reloaded.Data.AdminLog[0].Was.Reason() != "test" || len(reloaded.Data.AdminLog[0].Was.RawObject()) == 0 {
		t.Fatalf("reloaded AdminLog[0].Was = %+v", reloaded.Data.AdminLog[0].Was)
	}
	if !reloaded.Data.AdminLog[1].Was.IsZero() {
		t.Fatalf("reloaded AdminLog[1].Was should be zero, got %+v", reloaded.Data.AdminLog[1].Was)
	}
}
