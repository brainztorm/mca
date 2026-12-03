package controller

import (
	"bytes"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/brainztorm/mca/code/internal/core"
	"github.com/brainztorm/mca/code/internal/store"
)

// App est le contrôleur : configuration, état, contrat de projets, routes.
type App struct {
	Cfg      *Config
	S        *store.Store
	Projects *core.ProjectsFile
	Router   *Router

	Kube *KubeClient

	pauseMu          sync.Mutex
	gitopsMu         sync.Mutex
	forgotten        map[string]float64
	inFlight         map[string]bool
	previewReserved  map[string]bool
	failureReplaying map[string]*store.FailureRetry
	http             *http.Client
}

// NewApp charge l'état et le contrat de projets.
func NewApp(cfg *Config) (*App, error) {
	s, err := store.NewStore(filepath.Join(cfg.StateDir, "state.json"))
	if err != nil {
		return nil, err
	}
	raw, err := os.ReadFile(cfg.ProjectsFile)
	if err != nil {
		return nil, err
	}
	projects, err := core.LoadProjectsYAML(raw)
	if err != nil {
		return nil, fmt.Errorf("%s : %w", cfg.ProjectsFile, err)
	}
	a := &App{
		Cfg:              cfg,
		S:                s,
		Projects:         projects,
		Kube:             NewInClusterKube(),
		forgotten:        map[string]float64{},
		inFlight:         map[string]bool{},
		previewReserved:  map[string]bool{},
		failureReplaying: map[string]*store.FailureRetry{},
		http:             &http.Client{Timeout: 30 * time.Second},
	}
	a.checkProjectPolicies()
	if err := core.RequireLocalImages(a.projectList()); err != nil {
		return nil, err
	}
	a.routes()
	return a, nil
}

func (a *App) checkProjectPolicies() {
	for _, p := range a.projectList() {
		for _, problem := range core.ValidateProjectPolicy(p) {
			logf("projet %s : %s (politique ignorée, mode strict appliqué)", p.Name, problem)
		}
	}
}

func (a *App) projectList() []*core.Project {
	if a.Projects == nil || len(a.Projects.Projects) == 0 {
		return nil
	}
	out := make([]*core.Project, len(a.Projects.Projects))
	for i := range a.Projects.Projects {
		out[i] = &a.Projects.Projects[i]
	}
	return out
}

func (a *App) defaults() *core.Defaults {
	if a.Projects == nil {
		return &core.Defaults{}
	}
	return &a.Projects.Defaults
}

func (a *App) secretValues() []string {
	var out []string
	for _, v := range []string{a.Cfg.ForgejoToken, a.Cfg.APIToken, a.Cfg.WoodpeckerToken, a.Cfg.OMLXAPIKey} {
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}

func (a *App) enabled(p *core.Project) bool {
	return p != nil && p.IsEnabled()
}

func constEq(x, y string) bool {
	for _, s := range []string{x, y} {
		for _, r := range s {
			if r > 127 {
				panic("comparing strings with non-ASCII characters is not supported")
			}
		}
	}
	return subtle.ConstantTimeCompare([]byte(x), []byte(y)) == 1
}

func (a *App) authOK(r *Request) bool {
	h := r.Header.Get("Authorization")
	return strings.HasPrefix(h, "Bearer ") && constEq(h[7:], a.Cfg.APIToken) && a.Cfg.APIToken != ""
}

func unauthorized() *Response { return Err(401, "error", "non autorisé") }

func (a *App) workerFor(r *Request, kind string) (*store.Task, *store.WorkerRecord, string, bool) {
	h := r.Header.Get("Authorization")
	if !strings.HasPrefix(h, "Bearer ") {
		return nil, nil, "", false
	}
	sum := sha256.Sum256([]byte(h[7:]))
	digest := hex.EncodeToString(sum[:])
	now := nowF()
	a.S.Mu.Lock()
	defer a.S.Mu.Unlock()
	for _, t := range a.S.Data.Tasks {
		if t == nil || len(t.Workers) == 0 {
			continue
		}
		for jobName, w := range t.Workers {
			if w == nil {
				continue
			}
			if constEq(w.TokenSHA, digest) && w.Kind == kind && now < w.Expires {
				return t, w, jobName, true
			}
		}
	}
	return nil, nil, "", false
}

func (a *App) projectByRepo(repo string) *core.Project {
	want := strings.ToLower(repo)
	for _, p := range a.projectList() {
		if strings.ToLower(p.Repo) == want {
			return p
		}
	}
	return nil
}

func (a *App) projectByName(name string) *core.Project {
	for _, p := range a.projectList() {
		if p.Name == name {
			return p
		}
	}
	return nil
}

func parseIntDefault(s string, def int) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return n
}

func (a *App) fetchCtx(repo string, pr FlexInt64) (*core.Project, string, int64) {
	proj := a.projectByRepo(repo)
	if proj == nil || !pr.Set || pr.Value == 0 {
		return nil, "", 0
	}
	return proj, repo, pr.Value
}

func (a *App) fetchCtxQuery(repo, prStr string) (*core.Project, string, int64) {
	var pr int64
	if strings.TrimSpace(prStr) != "" {
		n, err := strconv.ParseInt(strings.TrimSpace(prStr), 10, 64)
		if err != nil {
			panic(fmt.Sprintf("invalid literal for int(): %q", prStr))
		}
		pr = n
	}
	proj := a.projectByRepo(repo)
	if proj == nil || pr == 0 {
		return nil, "", 0
	}
	return proj, repo, pr
}

func (a *App) platformPaused() bool {
	a.S.Mu.Lock()
	defer a.S.Mu.Unlock()
	return a.S.Data.PlatformPause != nil
}

func nowF() float64 { return float64(time.Now().UnixNano()) / 1e9 }

func boolPtr(b bool) *bool          { return &b }
func strPtr(s string) *string       { return &s }
func int64Ptr(n int64) *int64       { return &n }
func float64Ptr(f float64) *float64 { return &f }

func boolVal(p *bool) bool {
	return p != nil && *p
}

func strVal(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func float64Val(p *float64) float64 {
	if p == nil {
		return 0
	}
	return *p
}

func int64Val(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}

func containsStr(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}

func marshalRaw(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return json.RawMessage(b)
}

// stateVolumeUsage mesure ce que le dossier d'état occupe (état, archives, captures) rapporté à la taille déclarée du volume.
func (a *App) stateVolumeUsage() StateVolumeUsage {
	var used int64
	_ = filepath.Walk(a.Cfg.StateDir, func(p string, info os.FileInfo, err error) error {
		if err == nil && info.Mode().IsRegular() {
			used += info.Size()
		}
		return nil
	})
	total := int64(a.Cfg.StateVolumeMB) * 1048576
	pct := int64(0)
	free := int64(0)
	if total != 0 {
		pct = int64(math.RoundToEven(100 * float64(used) / float64(total)))
		free = (total - used) / 1048576
		if free < 0 {
			free = 0
		}
	}
	var size int64
	if st, err := os.Stat(a.S.Path); err == nil {
		size = st.Size()
	}
	return StateVolumeUsage{
		UsedPct:        pct,
		FreeMB:         free,
		TotalMB:        a.Cfg.StateVolumeMB,
		StateJSONBytes: size,
	}
}

func (a *App) signatureKeyPresent() bool {
	_, err := os.ReadFile(a.Cfg.SignatureKeyFile)
	return err == nil
}

func (a *App) healthz(*Request) *Response {
	return J(200, HealthzResponse{
		Status:          "ok",
		SignatureKey:    a.signatureKeyPresent(),
		WoodpeckerToken: a.Cfg.WoodpeckerToken != "",
		Accelerated:     a.Cfg.Accelerated,
		Paused:          a.platformPaused(),
		StateVolume:     a.stateVolumeUsage(),
	})
}

// ---------------------------------------------------------------------------------------------- vue d'état

func (a *App) tasksOf(repo string) []*store.Task {
	var out []*store.Task
	for _, t := range a.S.Data.Tasks {
		if t != nil && t.Repo == repo {
			out = append(out, t)
		}
	}
	return out
}

func isSecurityUpdate(t *store.Task) bool {
	if t == nil || t.Results == nil || t.Results.Security == nil || t.Results.Security.Details == nil {
		return false
	}
	return t.Results.Security.Details.Removed != nil && len(*t.Results.Security.Details.Removed) > 0
}

func (a *App) waitingSecurityTasks(proj *core.Project) []*store.Task {
	var out []*store.Task
	for _, t := range a.tasksOf(proj.Repo) {
		if t.Actor == core.PolicyActorRenovate && t.State == store.TaskStateEscalated && !boolVal(t.PRClosed) &&
			(boolVal(t.SecurityLabel) || isSecurityUpdate(t)) {
			out = append(out, t)
		}
	}
	return out
}

func (a *App) undeployedTask(proj *core.Project) *store.Task {
	var last *store.Task
	best := store.Timestamp(-1)
	for _, t := range a.tasksOf(proj.Repo) {
		if t.Merge == nil {
			continue
		}
		switch t.State {
		case store.TaskStateRolledBack, store.TaskStateMerged, store.TaskStatePromoted:
			if t.Merge.T > best {
				best, last = t.Merge.T, t
			}
		case store.TaskStateNew, store.TaskStateValidating, store.TaskStateAwaitingCI,
			store.TaskStateRetrying, store.TaskStateFixing, store.TaskStateQueuedFix,
			store.TaskStateRetryFix, store.TaskStateRebased, store.TaskStateAwaitingRebase,
			store.TaskStateAwaitingSecurity, store.TaskStateValidated, store.TaskStateEscalated,
			store.TaskStateObsolete:
			continue
		}
	}
	if last == nil {
		return nil
	}
	if last.State == store.TaskStateRolledBack {
		return last
	}
	if last.State == store.TaskStateMerged && (last.PromotionRetry != nil ||
		(last.Promotion != nil && last.Promotion.State == store.PromotionStateRollingBack)) {
		return last
	}
	return nil
}

func undeployedCause(t *store.Task) string {
	if t.State == store.TaskStateRolledBack {
		return "rollback"
	}
	if t.Promotion != nil && t.Promotion.State == store.PromotionStateRollingBack {
		return "rollback-pending"
	}
	return "retry"
}

func (a *App) overdueFixableList(proj *core.Project) []core.OSVFinding {
	vulns := a.S.Data.VulnBaseline[proj.Name].Findings
	first := a.S.Data.VulnFirstSeen[proj.Name]
	now := nowF()
	var out []core.OSVFinding
	for _, f := range vulns {
		if len(f.FixedVersions()) == 0 {
			continue
		}
		key := f.ID + "|" + f.Package
		t0 := now
		if first != nil {
			if v, ok := first[key]; ok {
				t0 = float64(v)
			}
		}
		if now-t0 > float64(a.Cfg.ProdPatchSLASeconds) {
			out = append(out, f)
		}
	}
	return out
}

func (a *App) overdueFixable(proj *core.Project) int {
	return len(a.overdueFixableList(proj))
}

func (a *App) debtPackages(name string) []DebtPackageSummary {
	findings := a.S.Data.VulnBaseline[name].Findings
	type key struct{ pkg, ver string }
	counts := map[key]int{}
	for _, f := range findings {
		pkg := f.Package
		if pkg == "" {
			pkg = "?"
		}
		ver := f.Version
		if ver == "" {
			ver = "?"
		}
		counts[key{pkg, ver}]++
	}
	keys := make([]key, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].pkg != keys[j].pkg {
			return keys[i].pkg < keys[j].pkg
		}
		return keys[i].ver < keys[j].ver
	})
	out := make([]DebtPackageSummary, 0, len(keys))
	for _, k := range keys {
		out = append(out, DebtPackageSummary{Package: k.pkg, Version: k.ver, Vulnerabilities: counts[k]})
	}
	return out
}

func (a *App) stateView(r *Request) *Response {
	if !a.authOK(r) {
		return unauthorized()
	}
	a.S.Mu.Lock()
	defer a.S.Mu.Unlock()
	tasks := make(map[string]*store.Task, len(a.S.Data.Tasks))
	for k, t := range a.S.Data.Tasks {
		snap, err := store.SnapshotTaskForAPI(t)
		if err != nil {
			panic(err)
		}
		tasks[k] = snap
	}
	violations := a.S.Data.Violations
	if len(violations) > 20 {
		violations = violations[len(violations)-20:]
	}
	if violations == nil {
		violations = []store.Violation{}
	}
	debt := make(map[string]SecurityDebtView, len(a.projectList()))
	for _, p := range a.projectList() {
		name := p.Name
		waiting := []int64{}
		for _, t := range a.waitingSecurityTasks(p) {
			waiting = append(waiting, t.PR)
		}
		sort.Slice(waiting, func(i, j int) bool { return waiting[i] < waiting[j] })
		var undeployedPR *int64
		var cause *string
		if t := a.undeployedTask(p); t != nil {
			pr := t.PR
			c := undeployedCause(t)
			undeployedPR = &pr
			cause = &c
		}
		var lastScan *store.Timestamp
		var scanErr *string
		if scan := a.S.Data.SecurityScan[name]; scan != nil {
			lastScan = scan.T
			scanErr = scan.Error.Ptr()
		}
		var lockCopy *store.LockRefresh
		if lock := a.S.Data.LockRefresh[name]; lock != nil {
			cp, err := store.CloneJSON(lock)
			if err == nil {
				lockCopy = cp
			}
		}
		qIssues := 0
		if qd := a.S.Data.QualityDebt[name]; qd != nil {
			qIssues = len(qd.Issues)
		}
		debt[name] = SecurityDebtView{
			Vulnerabilities: len(a.S.Data.VulnBaseline[name].Findings),
			Excepted:        len(a.S.Data.VulnExcepted[name].Findings),
			QualityIssues:   qIssues,
			WaitingPRs:      waiting,
			OverdueFixable:  a.overdueFixable(p),
			UndeployedPR:    undeployedPR,
			UndeployedCause: cause,
			LastScan:        lastScan,
			ScanError:       scanErr,
			Packages:        a.debtPackages(name),
			LockRefresh:     lockCopy,
		}
	}
	baselines := a.S.Data.Baselines
	if baselines == nil {
		baselines = map[string]*store.Baseline{}
	}
	halted := make(map[string]store.HaltedEntry, len(a.S.Data.Halted))
	for k, v := range a.S.Data.Halted {
		halted[k] = v.Clone()
	}
	adminLog := a.S.Data.AdminLog
	if adminLog == nil {
		adminLog = []store.AdminLogEntry{}
	}
	ref := a.S.Data.Reference
	if ref == nil {
		ref = map[string]*store.ReferenceEntry{}
	}
	var pauseCopy *store.PlatformPause
	if a.S.Data.PlatformPause != nil {
		if cp, err := store.CloneJSON(a.S.Data.PlatformPause); err == nil {
			pauseCopy = cp
		}
	}
	view := StateViewResponse{
		Tasks:           tasks,
		Baselines:       baselines,
		Halted:          halted,
		AdminLog:        adminLog,
		Accelerated:     a.Cfg.Accelerated,
		Violations:      violations,
		Reference:       ref,
		Renovate:        a.S.Data.Renovate,
		PlatformPause:   pauseCopy,
		SecurityDebt:    debt,
	}
	return J(200, view)
}

// ---------------------------------------------------------------------------------------------- Woodpecker

type upstreamError struct{ msg string }

func (e *upstreamError) Error() string { return e.msg }

func errText(err error) string {
	var ue *upstreamError
	if errors.As(err, &ue) {
		return ue.Error()
	}
	return err.Error()
}

func (a *App) wp(method, path string, ok []int, params url.Values, body any) (int, []byte, error) {
	if a.Cfg.WoodpeckerToken == "" {
		return 0, nil, &upstreamError{"token Woodpecker non configuré (phase --finalize non effectuée)"}
	}
	target := a.Cfg.WoodpeckerAPI + path
	if len(params) > 0 {
		target += "?" + params.Encode()
	}
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, target, rdr)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+a.Cfg.WoodpeckerToken)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := a.http.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	if len(ok) == 0 {
		ok = []int{200}
	}
	for _, s := range ok {
		if resp.StatusCode == s {
			return resp.StatusCode, raw, nil
		}
	}
	text := string(raw)
	if r := []rune(text); len(r) > 200 {
		text = string(r[:200])
	}
	return resp.StatusCode, raw, &upstreamError{fmt.Sprintf("Woodpecker %s %s -> %d: %s", method, path, resp.StatusCode, text)}
}

func wpDecode[T any](a *App, method, path string, ok []int, params url.Values, body any) (T, int, error) {
	var out T
	st, raw, err := a.wp(method, path, ok, params, body)
	if err != nil {
		return out, st, err
	}
	if (st == 404 && len(raw) == 0) || len(bytes.TrimSpace(raw)) == 0 {
		return out, st, nil
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, st, err
	}
	return out, st, nil
}

const approvalDefault = "forks"

func (a *App) projectRepo(name string) string {
	for _, p := range a.projectList() {
		if p.Name == name && p.Repo != "" {
			return p.Repo
		}
	}
	owner := a.defaults().ForgeOwner
	if owner == "" {
		owner = "ci-admin"
	}
	return owner + "/" + name
}

func (a *App) pauseLookup(repo string) (id int64, approval string, found bool, err error) {
	rec, st, err := wpDecode[WoodpeckerRepo](a, "GET", "/repos/lookup/"+repo, []int{200, 404}, nil, nil)
	if err != nil {
		return 0, "", false, err
	}
	if st == 404 {
		return 0, "", false, nil
	}
	return rec.ID, rec.RequireApproval, true, nil
}

func (a *App) pauseSetApproval(id int64, value string) error {
	if value == "" {
		value = approvalDefault
	}
	_, _, err := a.wp("PATCH", fmt.Sprintf("/repos/%d", id), nil, nil, WoodpeckerRepoPatch{RequireApproval: value})
	return err
}

func (a *App) pauseApproveBlocked(id int64) ([]int64, error) {
	params := url.Values{"page": {"1"}, "perPage": {"50"}}
	list, _, err := wpDecode[[]WoodpeckerPipeline](a, "GET", fmt.Sprintf("/repos/%d/pipelines", id), nil, params, nil)
	if err != nil {
		return nil, err
	}
	var blocked []WoodpeckerPipeline
	for _, p := range list {
		if p.Status == "blocked" {
			blocked = append(blocked, p)
		}
	}
	sort.SliceStable(blocked, func(i, j int) bool {
		return blocked[i].Number < blocked[j].Number
	})
	approved := []int64{}
	for _, p := range blocked {
		if _, _, err := a.wp("POST", fmt.Sprintf("/repos/%d/pipelines/%d/approve", id, p.Number), []int{200, 201, 204}, nil, nil); err != nil {
			return nil, err
		}
		approved = append(approved, p.Number)
	}
	return approved, nil
}

func (a *App) adminLog(entry store.AdminLogEntry) {
	a.S.AddAdminLog(entry)
}

func logf(format string, args ...any) { log.Printf(format, args...) }

func (a *App) infraRetryDelay(n int) int {
	if n < 1 {
		n = 1
	}
	return a.Cfg.InfraRetryDelaySeconds * n
}

func (a *App) promotionRetryDelay(n int) int {
	d := a.infraRetryDelay(n)
	if d > a.Cfg.PromotionRetryMaxSeconds {
		return a.Cfg.PromotionRetryMaxSeconds
	}
	return d
}

func (a *App) readinessTimeout(proj *core.Project) int {
	if a.Cfg.ReadinessTimeoutOverrideSeconds > 0 {
		if a.Cfg.ReadinessTimeoutOverrideSeconds < 30 {
			return 30
		}
		return a.Cfg.ReadinessTimeoutOverrideSeconds
	}
	if proj != nil && proj.Runtime.ReadinessTimeoutSeconds > 0 {
		return proj.Runtime.ReadinessTimeoutSeconds
	}
	return 120
}
