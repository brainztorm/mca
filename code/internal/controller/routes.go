package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/core"
	"github.com/brainztorm/mca/code/internal/store"
)

var (
)

func (a *App) routes() {
	r := &Router{}
	a.Router = r
	add := func(method, pattern string, body bool, query []string, h func(*Request) *Response) {
		r.Add(&Route{Method: method, Pattern: pattern, BodyDict: body, Query: query, Handler: h})
	}
	add("POST", "/extension/woodpecker", false, nil, a.woodpeckerExtension)
	add("GET", "/healthz", false, nil, a.healthz)
	add("POST", "/api/candidate/policy", true, nil, a.candidatePolicy)
	add("POST", "/api/candidate/security-gate", false, nil, a.securityGate)
	add("POST", "/api/reference/security", false, nil, a.referenceSecurity)
	add("POST", "/api/preview", true, nil, a.previewRequest)
	add("GET", "/api/preview/{pid}/status", false, []string{"digest"}, a.previewStatus)
	add("POST", "/api/evidence", false, nil, a.evidence)
	add("GET", "/api/worker/task", false, nil, a.workerTask)
	add("GET", "/api/worker/snapshot", false, nil, a.workerSnapshot)
	add("POST", "/api/worker/patch", true, nil, a.workerPatch)
	add("POST", "/api/ui-agent", true, nil, a.uiAgentRequest)
	add("POST", "/api/admin/resume-project", true, nil, a.resumeProject)
	add("POST", "/api/admin/forget-project", true, nil, a.forgetProject)
	add("POST", "/api/admin/platform-pause", true, nil, a.platformPause)
	add("POST", "/api/candidate/quality-gate", false, nil, a.qualityGate)
	add("POST", "/api/worker/ui-artifact", false, nil, a.uiArtifact)
	add("POST", "/api/worker/ui-report", true, nil, a.uiReport)
	add("GET", "/api/ui-agent/{job}", false, nil, a.uiAgentStatus)
	add("POST", "/api/candidate-result", true, nil, a.candidateResult)
	add("POST", "/api/main/verify", true, nil, a.mainVerify)
	add("GET", "/api/state", false, nil, a.stateView)
}

func (a *App) woodpeckerExtension(r *Request) *Response {
	var key []byte
	if b, err := os.ReadFile(a.Cfg.SignatureKeyFile); err == nil {
		key = b
	}
	headers := map[string]string{}
	for k := range r.Header {
		headers[strings.ToLower(k)] = r.Header.Get(k)
	}
	if err := core.VerifyWoodpeckerSignature(r.Method, r.Path, r.RawQuery, r.Header.Get("Host"), headers, r.Body, key, nowF(), 300); err != nil {
		var se *core.SignatureError
		if errors.As(err, &se) {
			logf("extension refusée : %s", se.Msg)
			return Err(403, "error", "signature refusée", "detail", se.Msg)
		}
		panic(err)
	}
	var payload WoodpeckerExtensionPayload
	if len(r.Body) > 0 {
		if err := json.Unmarshal(r.Body, &payload); err != nil {
			panic(err)
		}
	}
	repo := ""
	if payload.Repo != nil {
		repo = payload.Repo.FullName
	}
	event, branch := "", ""
	if payload.Pipeline != nil {
		event = payload.Pipeline.Event
		branch = payload.Pipeline.Branch
	}
	var cfg core.PipelineDoc
	var name string
	switch {
	case strings.EqualFold(repo, a.Cfg.GitopsRepo):
		cfg, name = core.GitopsPipeline(), "apps-gitops"
	case strings.EqualFold(repo, a.Cfg.InfraRepo):
		cfg, name = core.RenderInfraCheckPipeline(), "infra-check"
	default:
		proj := a.projectByRepo(repo)
		if proj == nil {
			return Err(403, "error", "dépôt inconnu de MCA", "repo", repo)
		}
		switch {
		case event == "pull_request":
			cfg, name = core.RenderCandidatePipeline(proj), "candidate"
		case event == "manual":
			cfg, name = core.RenderReferencePipeline(proj), "reference"
		case event == "push" && branch == proj.DefaultBranch:
			cfg, name = core.RenderMainPipeline(proj), "main-verify"
		default:
			cfg, name = core.RenderNoopPipeline(), "noop"
		}
	}
	return J(200, WoodpeckerExtensionResponse{
		Configs: []WoodpeckerConfigItem{{Name: name, Data: core.ToYAML(cfg)}},
	})
}

// ---------------------------------------------------------------------------------------------- administration

func (a *App) resumeProject(r *Request) *Response {
	if !a.authOK(r) {
		return unauthorized()
	}
	req, err := DecodeJSON[ResumeProjectRequest](r)
	if err != nil {
		panic(err)
	}
	name := req.Project
	reason := core.StripSpace(req.Reason)
	if reason == "" {
		return Err(400, "error", "une raison est obligatoire (elle est journalisée)")
	}
	a.S.Mu.Lock()
	was, ok := a.S.Data.Halted[name]
	if !ok {
		keys := make([]string, 0, len(a.S.Data.Halted))
		for k := range a.S.Data.Halted {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		a.S.Mu.Unlock()
		return Err(404, "error", "ce projet n'est pas arrêté", "halted", keys)
	}
	delete(a.S.Data.Halted, name)
	a.adminLog(store.AdminLogEntry{
		T:       store.Timestamp(time.Now().Unix()),
		Action:  "resume-project",
		Project: name,
		Reason:  core.SliceRunes(reason, 300),
		Was:     was.Clone(),
	})
	_ = a.S.Save()
	proj := a.projectByName(name)
	var lost *store.Task
	if proj != nil {
		lost = a.undeployedTask(proj)
	}
	a.S.Mu.Unlock()
	logf("projet %s repris par l'administrateur : %s (arrêt initial : %s)", name, reason, was.Reason())
	out := OrderedJSON{
		{Key: "resumed", Value: name},
		{Key: "was", Value: was},
	}
	if lost != nil && lost.State == store.TaskStateRolledBack && lost.DigestStr() != "" {
		repo := lost.Repo
		pr := lost.PR
		if a.claimFlight(store.TaskKey(repo, pr)) {
			a.startFlight(lost, func(t *store.Task) { a.repromote(t, proj) })
			out = append(out, JSONField{
				Key:   "repromoting",
				Value: OrderedJSON{{Key: "repo", Value: repo}, {Key: "pr", Value: pr}},
			})
		}
	}
	return J(200, out)
}

var reUIArtifactKey = regexp.MustCompile(`[^A-Za-z0-9_-]`)

func uiArtifactKey(repo, pr string) string {
	return reUIArtifactKey.ReplaceAllString(repo+"#"+pr, "_")
}

func (a *App) forgetCodeCopies(repo string) int {
	archive := regexp.MustCompile("^" + regexp.QuoteMeta(strings.ReplaceAll(repo, "/", "_")) + `-\d+-[0-9a-f]{12}\.tgz$`)
	captures := regexp.MustCompile("^" + regexp.QuoteMeta(uiArtifactKey(repo, "")) + `\d+$`)
	erased := 0
	for _, c := range []struct {
		dir string
		re  *regexp.Regexp
	}{{"bundles", archive}, {"ui-artifacts", captures}} {
		root := filepath.Join(a.Cfg.StateDir, c.dir)
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !c.re.MatchString(e.Name()) {
				continue
			}
			p := filepath.Join(root, e.Name())
			count := 1
			if st, err := os.Lstat(p); err == nil && st.IsDir() {
				count = 0
				_ = filepath.Walk(p, func(_ string, info os.FileInfo, err error) error {
					if err == nil && !info.IsDir() {
						count++
					}
					return nil
				})
			}
			if err := os.RemoveAll(p); err != nil {
				logf("oubli d'un projet : copie du code %s non effacée : %v", p, err)
				continue
			}
			erased += count
		}
	}
	return erased
}

func (a *App) forgetProject(r *Request) *Response {
	if !a.authOK(r) {
		return unauthorized()
	}
	req, err := DecodeJSON[ForgetProjectRequest](r)
	if err != nil {
		panic(err)
	}
	name := req.Project
	if name == "" {
		return Err(400, "error", "nom de projet obligatoire")
	}
	reason := core.SliceRunes(core.StripSpace(req.Reason), 300)
	repo := ""
	if p := a.projectByName(name); p != nil {
		repo = p.Repo
	}
	if repo == "" {
		owner := a.defaults().ForgeOwner
		if owner == "" {
			owner = "ci-admin"
		}
		repo = owner + "/" + name
	}
	files := a.forgetCodeCopies(repo)
	a.S.Mu.Lock()
	defer a.S.Mu.Unlock()
	var gone []string
	for k, t := range a.S.Data.Tasks {
		if t != nil && (t.Repo == repo || t.Project == name) {
			gone = append(gone, k)
		}
	}
	for _, k := range gone {
		delete(a.S.Data.Tasks, k)
	}
	haltedVal, haltedPopped := a.S.Data.Halted[name]
	delete(a.S.Data.Halted, name)
	haltedPopped = haltedPopped && haltedVal.IsHalted()
	a.forgotten[name] = nowF()

	popBoolRef := func() bool {
		v, ok := a.S.Data.Reference[name]
		delete(a.S.Data.Reference, name)
		return ok && v != nil
	}
	popBoolVulnBase := func() bool {
		v, ok := a.S.Data.VulnBaseline[name]
		delete(a.S.Data.VulnBaseline, name)
		return ok && (len(v.Findings) > 0 || v.IsLegacy())
	}
	popBoolVulnExc := func() bool {
		v, ok := a.S.Data.VulnExcepted[name]
		delete(a.S.Data.VulnExcepted, name)
		return ok && (len(v.Findings) > 0 || v.IsLegacy())
	}
	popBoolQDebt := func() bool {
		v, ok := a.S.Data.QualityDebt[name]
		delete(a.S.Data.QualityDebt, name)
		return ok && v != nil
	}
	popBoolScan := func() bool {
		v, ok := a.S.Data.SecurityScan[name]
		delete(a.S.Data.SecurityScan, name)
		return ok && v != nil
	}
	popBoolFirst := func() bool {
		v, ok := a.S.Data.VulnFirstSeen[name]
		delete(a.S.Data.VulnFirstSeen, name)
		return ok && len(v) > 0
	}
	popBoolIssue := func() bool {
		v, ok := a.S.Data.DebtIssue[name]
		delete(a.S.Data.DebtIssue, name)
		return ok && v != nil
	}
	popBoolBase := func() bool {
		v, ok := a.S.Data.Baselines[name]
		delete(a.S.Data.Baselines, name)
		return ok && v != nil
	}
	popBoolLock := func() bool {
		v, ok := a.S.Data.LockRefresh[name]
		delete(a.S.Data.LockRefresh, name)
		return ok && v != nil
	}

	forgotten := &store.ForgottenSummary{
		Tasks:           len(gone),
		Files:           files,
		Halted:          haltedPopped,
		Reference:       popBoolRef(),
		VulnBaseline:    popBoolVulnBase(),
		VulnExcepted:    popBoolVulnExc(),
		QualityDebt:     popBoolQDebt(),
		SecurityScan:    popBoolScan(),
		VulnFirstSeen:   popBoolFirst(),
		DebtIssue:       popBoolIssue(),
		Baselines:       popBoolBase(),
		LockRefresh:     popBoolLock(),
	}
	if pause := a.S.Data.PlatformPause; pause != nil {
		_, had := pause.ApprobationAvant[repo]
		delete(pause.ApprobationAvant, repo)
		forgotten.PlatformPause = boolPtr(had)
		kept := []string{}
		for _, k := range pause.Avertis {
			if !strings.HasPrefix(k, repo+"#") {
				kept = append(kept, k)
			}
		}
		pause.Avertis = kept
	}
	a.adminLog(store.AdminLogEntry{
		T:         store.Timestamp(time.Now().Unix()),
		Action:    "forget-project",
		Project:   name,
		Reason:    reason,
		Forgotten: forgotten,
	})
	_ = a.S.Save()
	logf("projet %s oublié par l'administrateur (%s) : %+v", name, reason, forgotten)
	return J(200, OrderedJSON{
		{Key: "forgotten", Value: forgotten},
		{Key: "project", Value: name},
	})
}

// ---------------------------------------------------------------------------------------------- Pause de la plateforme

func (a *App) platformPause(r *Request) *Response {
	if !a.authOK(r) {
		return unauthorized()
	}
	req, err := DecodeJSON[PlatformPauseRequest](r)
	if err != nil {
		panic(err)
	}
	if req.Action != "poser" && req.Action != "lever" {
		return Err(400, "error", "action obligatoire", "actions", []string{"poser", "lever"})
	}
	if req.Action == "poser" {
		return a.pausePoser(req)
	}
	return a.pauseLever()
}

func (a *App) pausePoser(req PlatformPauseRequest) *Response {
	par := core.SliceRunes(core.StripSpace(req.Par), 200)
	now := time.Now().Unix()
	a.pauseMu.Lock()
	defer a.pauseMu.Unlock()
	a.S.Mu.Lock()
	var existingBefore map[string]*string
	if a.S.Data.PlatformPause != nil && len(a.S.Data.PlatformPause.ApprobationAvant) > 0 {
		existingBefore, _ = store.CloneJSON(a.S.Data.PlatformPause.ApprobationAvant)
	}
	a.S.Mu.Unlock()

	retenus, nonRetenus := []string{}, []string{}
	type undoRec struct {
		id  int64
		val string
	}
	var undo []undoRec
	newBefore := map[string]*string{}
	err := func() (err error) {
		defer func() {
			if rec := recover(); rec != nil {
				err = fmt.Errorf("%v", rec)
			}
		}()
		for _, p := range a.projectList() {
			if !a.enabled(p) {
				continue
			}
			name := p.Name
			repo := a.projectRepo(name)
			id, current, found, err := a.pauseLookup(repo)
			if err != nil {
				return err
			}
			if !found {
				nonRetenus = append(nonRetenus, repo)
				continue
			}
			_, hadBefore := existingBefore[repo]
			_, hadNew := newBefore[repo]
			if !hadBefore && !hadNew {
				v := current
				if v == "" {
					v = approvalDefault
				}
				newBefore[repo] = strPtr(v)
			}
			if current != "all_events" {
				if err := a.pauseSetApproval(id, "all_events"); err != nil {
					return err
				}
				undo = append(undo, undoRec{id, current})
			}
			retenus = append(retenus, repo)
		}
		return nil
	}()
	if err != nil {
		for i := len(undo) - 1; i >= 0; i-- {
			if e2 := a.pauseSetApproval(undo[i].id, undo[i].val); e2 != nil {
				logf("Pause : valeur d'approbation du dépôt %d non rétablie après l'échec : %v", undo[i].id, e2)
			}
		}
		return Err(502, "error", fmt.Sprintf("Woodpecker : la Pause n'a pas pu être posée (%s) ; rien n'a changé", errText(err)))
	}
	a.S.Mu.Lock()
	defer a.S.Mu.Unlock()
	if a.S.Data.PlatformPause == nil {
		a.S.Data.PlatformPause = &store.PlatformPause{
			Pose:             store.Timestamp(now),
			Par:              par,
			ApprobationAvant: map[string]*string{},
			Avertis:          []string{},
		}
	}
	pause := a.S.Data.PlatformPause
	if pause.ApprobationAvant == nil {
		pause.ApprobationAvant = map[string]*string{}
	}
	for repo, val := range newBefore {
		if _, exists := pause.ApprobationAvant[repo]; !exists {
			pause.ApprobationAvant[repo] = val
		}
	}
	a.adminLog(store.AdminLogEntry{
		T:          store.Timestamp(now),
		Action:     "platform-pause-poser",
		Par:        par,
		Retenus:    retenus,
		NonRetenus: nonRetenus,
	})
	_ = a.S.Save()
	out, _ := store.CloneJSON(pause)
	logf("plateforme en Pause (%s) : retenus %v, non retenus %v", par, retenus, nonRetenus)
	return J(200, OrderedJSON{
		{Key: "pause", Value: out},
		{Key: "retenus", Value: retenus},
		{Key: "non_retenus", Value: nonRetenus},
	})
}

func (a *App) pauseLever() *Response {
	now := time.Now().Unix()
	a.pauseMu.Lock()
	defer a.pauseMu.Unlock()
	a.S.Mu.Lock()
	var pause *store.PlatformPause
	if a.S.Data.PlatformPause != nil {
		pause, _ = store.CloneJSON(a.S.Data.PlatformPause)
	}
	a.S.Mu.Unlock()
	if pause == nil {
		return J(200, OrderedJSON{
			{Key: "pause", Value: nil},
			{Key: "approuves", Value: map[string][]int64{}},
			{Key: "erreurs", Value: []string{}},
		})
	}
	approved := map[string][]int64{}
	errs := []string{}
	repos := make([]string, 0, len(pause.ApprobationAvant))
	for repo := range pause.ApprobationAvant {
		repos = append(repos, repo)
	}
	sort.Strings(repos)
	for _, repo := range repos {
		prevVal := strVal(pause.ApprobationAvant[repo])
		func() {
			defer func() {
				if rec := recover(); rec != nil {
					errs = append(errs, fmt.Sprintf("%s : %v", repo, rec))
				}
			}()
			id, current, found, err := a.pauseLookup(repo)
			if err != nil {
				errs = append(errs, fmt.Sprintf("%s : %s", repo, errText(err)))
				return
			}
			if !found {
				return
			}
			want := prevVal
			if want == "" {
				want = approvalDefault
			}
			if current != want {
				if err := a.pauseSetApproval(id, prevVal); err != nil {
					errs = append(errs, fmt.Sprintf("%s : %s", repo, errText(err)))
					return
				}
			}
			list, err := a.pauseApproveBlocked(id)
			if err != nil {
				errs = append(errs, fmt.Sprintf("%s : %s", repo, errText(err)))
				return
			}
			approved[repo] = list
		}()
	}
	a.S.Mu.Lock()
	defer a.S.Mu.Unlock()
	poseF := float64(pause.Pose)
	if pause.Pose == 0 {
		poseF = float64(now)
	}
	for _, t := range a.S.Data.Tasks {
		if t != nil && t.State == store.TaskStateAwaitingRebase && t.RebaseWait != nil {
			since := t.RebaseWait.Since
			base := since
			if poseF > base {
				base = poseF
			}
			delta := float64(now) - base
			if delta < 0 {
				delta = 0
			}
			t.RebaseWait.Since = since + delta
		}
	}
	if a.S.Data.Renovate == nil {
		a.S.Data.Renovate = &store.RenovateState{}
	}
	a.S.Data.Renovate.WindowSince = store.Some(store.Timestamp(now))
	a.S.Data.Renovate.WindowMinutes = store.Some(int64(2 * envInt("RENOVATE_INTERVAL_MINUTES", 15)))
	a.S.Data.PlatformPauseLevee = store.TimestampPtr(now)
	a.S.Data.PlatformPause = nil
	first := errs
	if len(first) > 3 {
		first = first[:3]
	}
	a.adminLog(store.AdminLogEntry{
		T:        store.Timestamp(now),
		Action:   "platform-pause-lever",
		Approved: marshalRaw(approved),
		Errors:   first,
	})
	_ = a.S.Save()
	logf("plateforme sortie de la Pause (pipelines approuvés : %v ; erreurs : %v)", approved, errs)
	return J(200, OrderedJSON{
		{Key: "pause", Value: nil},
		{Key: "approuves", Value: approved},
		{Key: "erreurs", Value: errs},
	})
}

