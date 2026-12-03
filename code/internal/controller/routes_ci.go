package controller

import (
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/core"
	"github.com/brainztorm/mca/code/internal/store"
)

var digestRe = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

func parseISOTimestamp(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return float64(t.UnixNano()) / 1e9, true
		}
	}
	return 0, false
}

func prHasLabel(prj *ForgejoPR, name string) bool {
	return prj != nil && prj.HasLabel(name)
}

func (a *App) retireRecycledTask(repo string, pr int64, prj *ForgejoPR) {
	if prj == nil {
		return
	}
	created, ok := parseISOTimestamp(prj.CreatedAt)
	if !ok {
		return
	}
	key := store.TaskKey(repo, pr)
	a.S.Mu.Lock()
	defer a.S.Mu.Unlock()
	old := a.S.Data.Tasks[key]
	if old == nil || old.Created == 0 {
		return
	}
	if old.Created+5 < created {
		pvInfo := "aucune"
		if old.Preview != nil && old.Preview.State == store.PreviewStateActive {
			pvInfo = old.Preview.ID
		}
		logf("tâche %s#%d retirée : elle date d'avant la création de la PR actuelle (dépôt recréé ? préproduction restante : %s)", repo, pr, pvInfo)
		delete(a.S.Data.Tasks, key)
		_ = a.S.Save()
	}
}

func (a *App) candidatePolicy(r *Request) *Response {
	if !a.authOK(r) {
		return unauthorized()
	}
	req, err := DecodeJSON[CandidateBaseRequest](r)
	if err != nil {
		panic(err)
	}
	proj, repo, pr := a.fetchCtx(req.Repo, req.PR)
	if proj == nil {
		return Err(403, "error", "dépôt ou PR inconnu")
	}
	sha := req.SHA
	prj, err := a.getPR(repo, pr)
	if err != nil {
		panic(err)
	}
	headSHA := prj.HeadSHA()
	if prj.State != "open" || headSHA != sha {
		return Err(409, "error", "candidat obsolète", "head", headSHA)
	}
	actor := a.actorOf(prj.UserLogin())
	files, err := a.prFiles(repo, pr)
	if err != nil {
		panic(err)
	}
	baseSHA, err := a.branchHead(repo, proj.DefaultBranch)
	if err != nil {
		panic(err)
	}
	a.S.Mu.Lock()
	t0 := a.S.Task(repo, pr)
	fixShas := fixShasOf(t0)
	fixSigs := append([]string(nil), t0.FixSignatures...)
	a.S.Mu.Unlock()

	if actor == core.PolicyActorRenovate && len(fixShas) > 0 && len(fixSigs) == 0 {
		for _, s := range fixShas {
			st, raw, derr := a.fj("GET", fmt.Sprintf("/repos/%s/git/commits/%s.diff", repo, s), []int{200, 404}, true, nil, nil)
			if derr != nil {
				panic(derr)
			}
			if st == 200 {
				fixSigs = append(fixSigs, core.DiffSignature(string(raw)))
			}
		}
		if len(fixSigs) > 0 {
			seen := map[string]bool{}
			uniq := make([]string, 0, len(fixSigs))
			for _, s := range fixSigs {
				if !seen[s] {
					seen[s] = true
					uniq = append(uniq, s)
				}
			}
			sort.Strings(uniq)
			fixSigs = uniq
			a.S.Mu.Lock()
			a.S.Task(repo, pr).FixSignatures = fixSigs
			_ = a.S.Save()
			a.S.Mu.Unlock()
		}
	}

	var agentFiles []string
	if actor == core.PolicyActorRenovate && (len(fixShas) > 0 || len(fixSigs) > 0) {
		af, aerr := a.agentFilesOf(repo, pr, fixShas, fixSigs)
		if aerr != nil {
			panic(aerr)
		}
		agentFiles = af
	}
	violations := core.CheckPaths(files, proj, a.defaults(), actor, agentFiles)
	if actor == core.PolicyActorRenovate || actor == core.PolicyActorAgent {
		mergeBase := prj.MergeBase
		if mergeBase == "" {
			mergeBase = prj.BaseSHA()
		}
		for _, path := range proj.Manifests {
			before, hasBefore, berr := a.rawFile(repo, path, mergeBase)
			if berr != nil {
				panic(berr)
			}
			after, hasAfter, aerr := a.rawFile(repo, path, sha)
			if aerr != nil {
				panic(aerr)
			}
			if hasBefore && before != "" && hasAfter && after != "" {
				bd, bpe := core.ParseNPMPackageJSON([]byte(before))
				ad, ape := core.ParseNPMPackageJSON([]byte(after))
				if bpe != nil || ape != nil || bd == nil || ad == nil {
					violations = append(violations, fmt.Sprintf("%s: JSON invalide", path))
					continue
				}
				if core.ScriptsChanged(bd, ad) {
					violations = append(violations, fmt.Sprintf("%s: modification de 'scripts' interdite", path))
				}
				var lockPairs []core.LockPair
				if len(proj.Lockfiles) == 0 {
					lockPairs = []core.LockPair{{Before: nil, After: nil}}
				} else {
					for _, lp := range proj.Lockfiles {
						var bl, al *core.NPMLockfile
						rawB, hasB, errB := a.rawFile(repo, lp, mergeBase)
						if errB != nil {
							panic(errB)
						}
						rawA, hasA, errA := a.rawFile(repo, lp, sha)
						if errA != nil {
							panic(errA)
						}
						parseErr := false
						if hasB && strings.TrimSpace(rawB) != "" {
							v, pe := core.ParseNPMLockfileJSON([]byte(rawB))
							if pe != nil {
								parseErr = true
							} else {
								bl = v
							}
						}
						if hasA && strings.TrimSpace(rawA) != "" {
							v, pe := core.ParseNPMLockfileJSON([]byte(rawA))
							if pe != nil {
								parseErr = true
							} else {
								al = v
							}
						}
						if parseErr {
							violations = append(violations, fmt.Sprintf("%s: JSON invalide", lp))
						}
						lockPairs = append(lockPairs, core.LockPair{Before: bl, After: al})
					}
				}
				violations = append(violations, core.DetectDowngradesAll(bd, ad, lockPairs)...)
			}
		}
	}

	a.retireRecycledTask(repo, pr, prj)
	labelled := prHasLabel(prj, "security")
	headRef := prj.HeadRef()
	if !labelled && actor == core.PolicyActorRenovate && headRef == a.Cfg.LockRefreshBranch && a.lockRefreshCovers(proj) {
		if lerr := a.addLabel(repo, pr, "security"); lerr != nil {
			logf("étiquette security sur %s#%d : %v", repo, pr, lerr)
		} else {
			labelled = true
		}
	}

	a.S.Mu.Lock()
	t := a.S.Task(repo, pr)
	oldHead := t.HeadSHA
	newCommit := oldHead != nil && *oldHead != sha
	if newCommit {
		if t.Results != nil && t.Results.UIRepairWaiver != nil {
			t.Results.UIRepairWaiver = nil
			t.Attempts = 0
		}
		t.FailureRetry = nil
	}
	hasEscLabel := prHasLabel(prj, escalatedLabel)
	was := t.State
	revalidating := (was == store.TaskStateEscalated && (newCommit || !hasEscLabel)) || was == store.TaskStateObsolete
	t.SetHeadSHA(sha)
	t.BaseSHA = strPtr(baseSHA)
	if req.Pipeline.Set {
		t.SetPipeline(req.Pipeline.Value)
	} else {
		t.Pipeline = nil
	}
	t.Branch = headRef
	t.Actor = actor
	t.RepoID = prj.BaseRepoID()
	t.SecurityLabel = boolPtr(labelled)
	if revalidating {
		t.InfraRetries = 0
		t.LastPreviewFailure = ""
		t.PRClosed = nil
		t.FailureRetry = nil
		if newCommit {
			t.Attempts = 0
		}
		if was == store.TaskStateEscalated {
			t.RevalidatingSHA = sha
		} else {
			t.State = store.TaskStateValidating
		}
		why := "étiquette retirée"
		if newCommit {
			why = "nouveau commit"
		}
		a.S.Event(t, store.HistoryEvent{
			Event:         "escalation-revalidated",
			SHA:           core.SliceRunes(sha, 12),
			Why:           why,
			AttemptsReset: boolPtr(newCommit),
		})
	}
	switch t.State {
	case store.TaskStateNew, store.TaskStateAwaitingCI, store.TaskStateRetrying,
		store.TaskStateAwaitingRebase, store.TaskStateAwaitingSecurity:
		t.State = store.TaskStateValidating
		t.RebaseWait = nil
		t.SecurityWait = nil
	case store.TaskStateValidating, store.TaskStateFixing, store.TaskStateQueuedFix,
		store.TaskStateRetryFix, store.TaskStateRebased, store.TaskStateValidated,
		store.TaskStateMerged, store.TaskStatePromoted, store.TaskStateRolledBack,
		store.TaskStateEscalated, store.TaskStateObsolete:
	}
	v10 := violations
	if v10 == nil {
		v10 = []string{}
	}
	if len(v10) > 10 {
		v10 = v10[:10]
	}
	a.S.Event(t, store.HistoryEvent{
		Event:      "policy",
		SHA:        core.SliceRunes(sha, 12),
		OK:         boolPtr(len(violations) == 0),
		Violations: v10,
	})
	_ = a.S.Save()
	a.S.Mu.Unlock()

	if len(violations) > 0 {
		return Err(403, "error", "diff non admissible", "violations", violations)
	}
	if files == nil {
		files = []string{}
	}
	return J(200, OrderedJSON{
		{Key: "ok", Value: true},
		{Key: "actor", Value: actor},
		{Key: "files", Value: files},
	})
}

type securityGateResponse struct {
	Verdict core.OSVVerdict `json:"verdict"`
	core.OSVEvalDetail
}

func (a *App) securityGate(r *Request) *Response {
	if !a.authOK(r) {
		return unauthorized()
	}
	proj, repo, pr := a.fetchCtxQuery(r.Query.Get("repo"), r.Query.Get("pr"))
	if proj == nil {
		return Err(403, "error", "dépôt ou PR inconnu")
	}
	var report *core.OSVReport
	if len(r.Body) > 0 {
		report = core.ParseOSVReportJSON(r.Body)
	}
	allowed := proj.Security.OSV.AllowedVulnerabilities
	if core.HasNonStringAllowedExpires(allowed) {
		// Parité Python (C-011) : `expires: 2099-12-31` non cité est une date YAML nue,
		// comparée à `today` (`str`) -> TypeError non rattrapée -> HTTP 500 text/plain.
		return &Response{Status: 500, Type: "text/plain; charset=utf-8", Body: []byte("Internal Server Error")}
	}
	rc := parseIntDefault(r.Query.Get("osv_rc"), 127)
	projName := proj.Name

	a.S.Mu.Lock()
	t := a.S.Task(repo, pr)
	pol := core.PolicyFor(proj, t.Actor)
	var baseline []core.OSVFinding
	hasBaseline := false
	if bv, has := a.S.Data.VulnBaseline[projName]; has && !bv.IsLegacy() {
		baseline = make([]core.OSVFinding, len(bv.Findings))
		copy(baseline, bv.Findings)
		hasBaseline = true
	}
	a.S.Mu.Unlock()

	osvMode := pol.OSV
	var verdict core.OSVVerdict
	var details core.OSVEvalDetail
	if osvMode == core.OSVModeProgressive {
		verdict, details = core.EvaluateOSVProgressive(rc, report, allowed, baseline, "")
	} else {
		verdict, details = core.EvaluateOSV(rc, report, allowed, "")
		if verdict != core.OSVVerdictUnknown && hasBaseline {
			rem := core.OSVRemoved(report, allowed, baseline, "")
			details.Removed = core.FindingsToRemoved(rem)
		}
	}

	a.S.Mu.Lock()
	labelled := boolVal(a.S.Task(repo, pr).SecurityLabel)
	a.S.Mu.Unlock()

	removedList := core.RemovedToFindings(details.Removed)
	if len(removedList) > 0 && !labelled {
		if lerr := a.addLabel(repo, pr, "security"); lerr != nil {
			logf("étiquette security sur %s#%d : %v", repo, pr, lerr)
		} else {
			labelled = true
		}
	}

	var shaPtr *string
	if r.Query.Has("sha") {
		shaPtr = strPtr(r.Query.Get("sha"))
	}

	a.S.Mu.Lock()
	t = a.S.Task(repo, pr)
	if labelled && !boolVal(t.SecurityLabel) {
		t.SecurityLabel = boolPtr(true)
		a.S.Event(t, store.HistoryEvent{
			Event:   "security-label",
			Source:  "CI",
			Removed: marshalRaw(findingNames(removedList, 8)),
		})
	}
	foundVal := store.Null[[]core.OSVFinding]()
	exceptedVal := []core.OSVExceptedFinding{}
	if verdict == core.OSVVerdictPass || verdict == core.OSVVerdictDegraded {
		fnd := core.OSVFindings(report, allowed, "")
		if fnd == nil {
			fnd = []core.OSVFinding{}
		}
		foundVal = store.Some(fnd)
		exceptedVal = core.OSVExcepted(report, allowed, "")
		if exceptedVal == nil {
			exceptedVal = []core.OSVExceptedFinding{}
		}
	}
	detCopy := details
	t.EnsureResults().Security = &store.SecurityResult{
		Verdict:  verdict,
		SHA:      shaPtr,
		Details:  &detCopy,
		Found:    foundVal,
		Excepted: exceptedVal,
		OSVMode:  osvMode,
	}
	remCount := int64(len(removedList))
	remainingCount := int64(0)
	if details.Remaining != nil {
		remainingCount = int64(len(*details.Remaining))
	}
	addedCount := int64(0)
	if details.Added != nil {
		addedCount = int64(len(*details.Added))
	}
	a.S.Event(t, store.HistoryEvent{
		Event:     "security",
		Verdict:   string(verdict),
		Mode:      string(osvMode),
		Removed:   marshalRaw(remCount),
		Remaining: int64Ptr(remainingCount),
		Added:     int64Ptr(addedCount),
	})
	_ = a.S.Save()
	a.S.Mu.Unlock()

	code := 422
	switch verdict {
	case core.OSVVerdictPass, core.OSVVerdictDegraded:
		code = 200
	case core.OSVVerdictFail:
		code = 409
	case core.OSVVerdictUnknown:
		code = 422
	}
	return J(code, securityGateResponse{
		Verdict:       verdict,
		OSVEvalDetail: details,
	})
}

func (a *App) referenceSecurity(r *Request) *Response {
	if !a.authOK(r) {
		return unauthorized()
	}
	proj := a.projectByRepo(r.Query.Get("repo"))
	if proj == nil {
		return Err(403, "error", "dépôt inconnu")
	}
	var report *core.OSVReport
	if len(r.Body) > 0 {
		report = core.ParseOSVReportJSON(r.Body)
	}
	rc := parseIntDefault(r.Query.Get("osv_rc"), 127)
	verdict, details := core.EvaluateOSV(rc, report, nil, "")
	ok := verdict == core.OSVVerdictFail
	var shaPtr *string
	if r.Query.Has("sha") {
		shaPtr = strPtr(r.Query.Get("sha"))
	}
	projName := proj.Name

	a.S.Mu.Lock()
	detCopy := details
	rec := &store.ReferenceEntry{
		Detected: store.Some(ok),
		Verdict:  verdict,
		SHA:      store.NullableFromPtr(shaPtr),
		T:        store.Timestamp(time.Now().Unix()),
		Details:  &detCopy,
	}
	if a.S.Data.Reference == nil {
		a.S.Data.Reference = map[string]*store.ReferenceEntry{}
	}
	prev := a.S.Data.Reference[projName]
	if prev != nil && prev.IsDetected() && !ok {
		prev.LaterCheck = rec
	} else {
		a.S.Data.Reference[projName] = rec
	}
	if ok {
		if a.S.Data.VulnBaseline == nil {
			a.S.Data.VulnBaseline = map[string]store.VulnBaselineEntry{}
		}
		a.S.Data.VulnBaseline[projName] = store.NewVulnBaselineEntry(core.OSVFindings(report, nil, ""))
	}
	_ = a.S.Save()
	a.S.Mu.Unlock()

	if !ok {
		return Err(409, "error", "le scanner n'a pas détecté les vulnérabilités attendues de la baseline", "verdict", verdict)
	}
	vulnKeys := make([]string, 0, len(details.Vulnerabilities))
	for k := range details.Vulnerabilities {
		vulnKeys = append(vulnKeys, k)
	}
	sort.Strings(vulnKeys)
	if len(vulnKeys) > 20 {
		vulnKeys = vulnKeys[:20]
	}
	return J(200, OrderedJSON{
		{Key: "reference_negative_result", Value: "recorded"},
		{Key: "vulnerabilities", Value: vulnKeys},
	})
}

// ---------------------------------------------------------------------------------------------- Préproduction GitOps (C-025, C-026)

func (a *App) activePreviewsLocked() int {
	keys := map[string]bool{}
	for k, t := range a.S.Data.Tasks {
		if t != nil && t.Preview != nil && t.Preview.State == store.PreviewStateActive {
			keys[k] = true
		}
	}
	for k := range a.previewReserved {
		keys[k] = true
	}
	return len(keys)
}

func (a *App) previewRequest(r *Request) *Response {
	if !a.authOK(r) {
		return unauthorized()
	}
	req, err := DecodeJSON[PreviewBodyRequest](r)
	if err != nil {
		panic(err)
	}
	proj, repo, pr := a.fetchCtx(req.Repo, req.PR)
	if proj == nil {
		return Err(403, "error", "dépôt ou PR inconnu")
	}
	sha := req.SHA
	digest := req.Digest
	if !req.Pipeline.Set {
		panic("invalid pipeline")
	}
	pipeline := req.Pipeline.Value
	if !digestRe.MatchString(digest) {
		return Err(400, "error", "digest invalide")
	}
	prj, err := a.getPR(repo, pr)
	if err != nil {
		panic(err)
	}
	if prj.State != "open" || prj.HeadSHA() != sha {
		return Err(409, "error", "candidat obsolète")
	}
	key := core.TaskKey(repo, int(pr))
	projName := proj.Name
	pid := core.PreviewID(projName, int(pr), int(pipeline))

	a.S.Mu.Lock()
	t := a.S.Task(repo, pr)
	if t.Preview != nil && t.Preview.ID == pid && t.Preview.State == store.PreviewStateActive {
		out := OrderedJSON{
			{Key: "preview_id", Value: pid},
			{Key: "url", Value: t.Preview.URL},
			{Key: "revision", Value: t.Preview.Revision},
		}
		a.S.Mu.Unlock()
		return J(200, out)
	}
	if a.previewReserved[key] {
		a.S.Mu.Unlock()
		return Err(202, "queued", true, "detail", "création de préproduction déjà en cours pour cette PR")
	}
	oldPV := t.Preview
	replacing := oldPV != nil && oldPV.State == store.PreviewStateActive
	if !replacing && a.activePreviewsLocked() >= a.Cfg.MaxConcurrentPreviews {
		a.S.Mu.Unlock()
		return Err(202, "queued", true, "detail", "plafond de préproductions simultanées atteint")
	}
	a.previewReserved[key] = true
	var removals []string
	if replacing {
		removals = []string{"previews/" + oldPV.ID}
	}
	a.S.Mu.Unlock()

	defer func() {
		a.S.Mu.Lock()
		delete(a.previewReserved, key)
		a.S.Mu.Unlock()
	}()

	ns := core.PreviewNamespace(pid)
	meta := core.PreviewMeta{
		Project:  projName,
		Repo:     repo,
		PR:       pr,
		SHA:      sha,
		Pipeline: pipeline,
		Digest:   digest,
	}
	files := core.RenderPreviewFiles(proj, pid, digest, meta)
	msg := fmt.Sprintf("preview(%s): PR #%d pipeline %d @ %s digest %s", projName, pr, pipeline, core.SliceRunes(sha, 12), core.SliceRunes(digest, 19))
	rev, err := a.gitopsCommit(files, removals, msg)
	if err != nil {
		panic(err)
	}
	pvURL := fmt.Sprintf("http://%s.%s.svc.cluster.local:%d", proj.GitOps.Workload, ns, proj.Runtime.Port)

	a.S.Mu.Lock()
	t.SetDigest(digest)
	t.SetPipeline(pipeline)
	t.Preview = &store.Preview{
		ID:        pid,
		Namespace: ns,
		Revision:  rev,
		Digest:    digest,
		URL:       pvURL,
		State:     store.PreviewStateActive,
		Created:   store.Timestamp(time.Now().Unix()),
		SHA:       sha,
		Pipeline:  pipeline,
	}
	a.S.Event(t, store.HistoryEvent{
		Event:    "preview-requested",
		ID:       pid,
		Revision: core.SliceRunes(rev, 12),
		Digest:   core.SliceRunes(digest, 19),
	})
	_ = a.S.Save()
	a.S.Mu.Unlock()

	return J(200, OrderedJSON{
		{Key: "preview_id", Value: pid},
		{Key: "url", Value: pvURL},
		{Key: "revision", Value: rev},
	})
}

func (a *App) previewStatus(r *Request) *Response {
	if !a.authOK(r) {
		return unauthorized()
	}
	pid := r.Params["pid"]
	digest := r.Query.Get("digest")

	a.S.Mu.Lock()
	var task *store.Task
	for _, t := range a.S.Data.Tasks {
		if t != nil && t.Preview != nil && t.Preview.ID == pid {
			task = t
			break
		}
	}
	if task == nil {
		a.S.Mu.Unlock()
		return Err(404, "error", "préproduction inconnue")
	}
	pv, _ := store.CloneJSON(task.Preview)
	state := task.State
	revalidating := state == store.TaskStateEscalated && task.RevalidatingSHA != "" && task.RevalidatingSHA == pv.SHA
	terminal := false
	switch state {
	case store.TaskStateObsolete, store.TaskStateMerged, store.TaskStatePromoted,
		store.TaskStateRolledBack, store.TaskStateEscalated:
		terminal = true
	case store.TaskStateNew, store.TaskStateValidating, store.TaskStateAwaitingCI,
		store.TaskStateRetrying, store.TaskStateFixing, store.TaskStateQueuedFix,
		store.TaskStateRetryFix, store.TaskStateRebased, store.TaskStateAwaitingRebase,
		store.TaskStateAwaitingSecurity, store.TaskStateValidated:
	}
	if terminal && !revalidating {
		pr := task.PR
		a.S.Mu.Unlock()
		return Err(409, "ready", false, "reason", "obsolete",
			"detail", fmt.Sprintf("PR #%d sans objet (état %s) : préproduction retirée, ce pipeline s'arrête ici sans conséquence", pr, state))
	}
	repo := task.Repo
	a.S.Mu.Unlock()

	if pv.Digest != digest {
		return Err(409, "error", "digest demandé ≠ digest de la préproduction", "reason", "digest_mismatch")
	}
	proj := a.projectByRepo(repo)
	appName := "preview-" + pid
	argo, err := a.argoApp(appName)
	if err != nil {
		panic(err)
	}
	rev := pv.Revision
	ok, why := a.appSyncedAt(argo, rev)
	if !ok {
		if argo != nil {
			a.argoRefresh(appName)
		}
		return Err(202, "ready", false, "detail", why)
	}
	workload := proj.GitOps.Workload
	st, detail := a.deploymentState(pv.Namespace, workload, digest, false)
	if st == "ready" {
		a.S.Mu.Lock()
		task.EnsureResults().Preview = &store.PreviewResult{
			Verdict:  "ready",
			Digest:   digest,
			Revision: rev,
		}
		_ = a.S.Save()
		a.S.Mu.Unlock()
		return J(200, OrderedJSON{
			{Key: "ready", Value: true},
			{Key: "detail", Value: detail},
			{Key: "digest", Value: digest},
			{Key: "revision", Value: rev},
		})
	}
	if st == "crash" || st == "mismatch" {
		lpf := "digest_mismatch"
		if st == "crash" {
			lpf = "app_crash"
		}
		a.S.Mu.Lock()
		task.LastPreviewFailure = lpf
		a.S.Event(task, store.HistoryEvent{
			Event:  "preview-failed",
			Reason: lpf,
			Detail: detail,
		})
		_ = a.S.Save()
		a.S.Mu.Unlock()
		return Err(409, "ready", false, "reason", st, "detail", detail)
	}
	return Err(202, "ready", false, "detail", detail)
}

// ---------------------------------------------------------------------------------------------- Preuves (C-027)

func (a *App) evidence(r *Request) *Response {
	if !a.authOK(r) {
		return unauthorized()
	}
	repo := r.Header.Get("X-Mca-Repo")
	proj := a.projectByRepo(repo)
	if proj == nil {
		return Err(403, "error", "dépôt inconnu")
	}
	pr := int64(parseIntDefault(r.Header.Get("X-Mca-Pr"), 0))
	pipeline := int64(parseIntDefault(r.Header.Get("X-Mca-Pipeline"), 0))
	sha := r.Header.Get("X-Mca-Sha")
	data := r.Body
	if len(data) == 0 || len(data) > 200*1024*1024 {
		return Err(400, "error", "archive vide ou trop grosse")
	}
	meta, err := a.uploadEvidence(proj, pr, pipeline, sha, "evidence.tgz", data)
	if err != nil {
		if isUpstreamErr(err) {
			return Err(502, "error", err.Error())
		}
		panic(err)
	}
	a.S.Mu.Lock()
	t := a.S.Task(repo, pr)
	if t.Evidence == nil {
		t.Evidence = map[string]*store.EvidenceRecord{}
	}
	t.Evidence[strconv.FormatInt(pipeline, 10)] = meta
	a.S.Event(t, store.HistoryEvent{
		Event:   "evidence",
		Package: meta.Package,
		Version: meta.Version,
		Bytes:   int64Ptr(meta.Bytes),
	})
	_ = a.S.Save()
	a.S.Mu.Unlock()
	return J(200, OrderedJSON{{Key: "stored", Value: meta}})
}

// ---------------------------------------------------------------------------------------------- Qualité SonarQube (C-041)

type sonarVerdictInfo struct {
	Gate       string                   `json:"gate,omitempty"`
	Reason     string                   `json:"reason,omitempty"`
	Conditions []store.QualityCondition `json:"conditions,omitzero"`
	Counts     map[string]string        `json:"counts,omitzero"`
	Issues     []store.QualityIssue     `json:"issues,omitzero"`
	Hotspots   []store.QualityHotspot   `json:"hotspots,omitzero"`
}

type qualityGateResponse struct {
	Verdict    string `json:"verdict"`
	RawVerdict string `json:"raw_verdict"`
	sonarVerdictInfo
}

func (a *App) sonarVerdict(key string, scanRC int, ceTask string) (string, sonarVerdictInfo) {
	if scanRC != 0 {
		return "unknown", sonarVerdictInfo{Reason: fmt.Sprintf("sonar-scanner a retourné %d", scanRC)}
	}
	if ceTask == "" {
		return "unknown", sonarVerdictInfo{Reason: "identifiant de tâche d'analyse absent"}
	}
	var analysis string
	deadline := nowF() + float64(a.Cfg.SonarCETimeoutSeconds)
	for nowF() < deadline {
		v, _, err := sonarDecode[SonarCETaskResponse](a, "GET", "/api/ce/task", nil, url.Values{"id": {ceTask}})
		if err != nil {
			return "unknown", sonarVerdictInfo{Reason: fmt.Sprintf("SonarQube indisponible ou réponse invalide : %s", core.SliceRunes(err.Error(), 200))}
		}
		if v.Task == nil {
			return "unknown", sonarVerdictInfo{Reason: "SonarQube indisponible ou réponse invalide : task"}
		}
		status := v.Task.Status
		if status == "SUCCESS" {
			analysis = v.Task.AnalysisID
			break
		}
		if status == "FAILED" || status == "CANCELED" {
			return "unknown", sonarVerdictInfo{Reason: fmt.Sprintf("tâche d'analyse %s", status)}
		}
		time.Sleep(time.Duration(a.Cfg.SonarPollSeconds) * time.Second)
	}
	if analysis == "" {
		return "unknown", sonarVerdictInfo{Reason: "délai dépassé en attendant la tâche d'analyse"}
	}

	psResp, _, err := sonarDecode[SonarQualityGateResponse](a, "GET", "/api/qualitygates/project_status", nil, url.Values{"analysisId": {analysis}})
	if err != nil {
		return "unknown", sonarVerdictInfo{Reason: fmt.Sprintf("SonarQube indisponible ou réponse invalide : %s", core.SliceRunes(err.Error(), 200))}
	}
	if psResp.ProjectStatus == nil {
		return "unknown", sonarVerdictInfo{Reason: "SonarQube indisponible ou réponse invalide : projectStatus"}
	}
	measResp, _, err := sonarDecode[SonarMeasuresResponse](a, "GET", "/api/measures/component", nil, url.Values{"component": {key}, "metricKeys": {"bugs,vulnerabilities,security_hotspots,code_smells"}})
	if err != nil {
		return "unknown", sonarVerdictInfo{Reason: fmt.Sprintf("SonarQube indisponible ou réponse invalide : %s", core.SliceRunes(err.Error(), 200))}
	}
	if measResp.Component == nil {
		return "unknown", sonarVerdictInfo{Reason: "SonarQube indisponible ou réponse invalide : component"}
	}
	issResp, _, err := sonarDecode[SonarIssuesResponse](a, "GET", "/api/issues/search", nil, url.Values{"componentKeys": {key}, "resolved": {"false"}, "types": {"BUG,VULNERABILITY"}, "ps": {"30"}})
	if err != nil {
		return "unknown", sonarVerdictInfo{Reason: fmt.Sprintf("SonarQube indisponible ou réponse invalide : %s", core.SliceRunes(err.Error(), 200))}
	}
	hsResp, _, err := sonarDecode[SonarHotspotsResponse](a, "GET", "/api/hotspots/search", nil, url.Values{"projectKey": {key}, "status": {"TO_REVIEW"}, "ps": {"30"}})
	if err != nil {
		return "unknown", sonarVerdictInfo{Reason: fmt.Sprintf("SonarQube indisponible ou réponse invalide : %s", core.SliceRunes(err.Error(), 200))}
	}

	conds := []store.QualityCondition{}
	for _, item := range psResp.ProjectStatus.Conditions {
		if item.Status == "ERROR" {
			conds = append(conds, store.QualityCondition{
				Metric:    item.MetricKey,
				Actual:    item.ActualValue,
				Threshold: item.ErrorThreshold,
			})
		}
	}
	counts := map[string]string{}
	for _, m := range measResp.Component.Measures {
		counts[m.Metric] = m.Value
	}
	issues := []store.QualityIssue{}
	for _, item := range issResp.Issues {
		file := item.Component
		if _, after, found := strings.Cut(item.Component, ":"); found {
			file = after
		}
		rule := item.Rule
		sev := item.Severity
		typ := item.Type
		msg := core.SliceRunes(item.Message, 200)
		issues = append(issues, store.QualityIssue{
			Rule:     &rule,
			Severity: &sev,
			Type:     &typ,
			File:     &file,
			Line:     item.Line,
			Message:  &msg,
		})
	}
	hotspots := []store.QualityHotspot{}
	for _, item := range hsResp.Hotspots {
		file := item.Component
		if _, after, found := strings.Cut(item.Component, ":"); found {
			file = after
		}
		hotspots = append(hotspots, store.QualityHotspot{
			File:        file,
			Line:        item.Line,
			Message:     core.SliceRunes(item.Message, 200),
			Probability: item.VulnerabilityProbability,
		})
	}
	gateStatus := psResp.ProjectStatus.Status
	info := sonarVerdictInfo{
		Gate:       gateStatus,
		Conditions: conds,
		Counts:     counts,
		Issues:     issues,
		Hotspots:   hotspots,
	}

	verdict := "unknown"
	switch gateStatus {
	case "OK", "WARN":
		verdict = "pass"
	case "ERROR":
		verdict = "fail"
	}
	return verdict, info
}

func securityFirst(task *store.Task, proj *core.Project) bool {
	pol := core.PolicyFor(proj, task.Actor)
	return pol.Mode == core.PolicyModeSecurityFirst && isSecurityUpdate(task)
}

func (a *App) decideQuality(task *store.Task, proj *core.Project, sha, raw string) (string, int) {
	if raw == "pass" {
		return "pass", 200
	}
	waived := task.QualityWaiver == sha
	if securityFirst(task, proj) {
		if raw == "fail" && (int(task.Attempts) >= a.Cfg.MaxFixAttempts || waived) {
			return "degraded", 200
		}
		if raw == "unknown" && (int(task.InfraRetries) >= a.Cfg.InfraRetryLimit || waived) {
			return "unanalyzed", 200
		}
	}
	if raw == "fail" {
		return "fail", 409
	}
	return "unknown", 422
}

func mapNullableStr(m map[string]string, k string) store.Nullable[string] {
	if v, ok := m[k]; ok {
		return store.Some(v)
	}
	return store.Null[string]()
}

func (a *App) qualityGate(r *Request) *Response {
	if !a.authOK(r) {
		return unauthorized()
	}
	proj, repo, pr := a.fetchCtxQuery(r.Query.Get("repo"), r.Query.Get("pr"))
	if proj == nil {
		return Err(403, "error", "dépôt ou PR inconnu")
	}
	sonarOn, _, _ := core.SonarSettings(proj)
	if !sonarOn {
		return J(200, OrderedJSON{{Key: "verdict", Value: "skipped"}})
	}
	sha := r.Query.Get("sha")
	prj, err := a.getPR(repo, pr)
	if err != nil {
		panic(err)
	}
	headSHA := prj.HeadSHA()
	if prj.State != "open" || headSHA != sha {
		return Err(409, "error", "candidat obsolète", "head", headSHA)
	}
	key := core.SonarProjectKey(proj, int(pr))
	scanRC := parseIntDefault(r.Query.Get("scan_rc"), 127)
	raw, info := a.sonarVerdict(key, scanRC, r.Query.Get("ce_task"))

	a.S.Mu.Lock()
	t := a.S.Task(repo, pr)
	verdict, status := a.decideQuality(t, proj, sha, raw)
	t.SonarProject = key
	t.EnsureResults().Quality = &store.QualityResult{
		Verdict:    verdict,
		Raw:        raw,
		SHA:        sha,
		ProjectKey: key,
		Gate:       info.Gate,
		Reason:     info.Reason,
		Conditions: info.Conditions,
		Counts:     info.Counts,
		Issues:     info.Issues,
		Hotspots:   info.Hotspots,
	}
	a.S.Event(t, store.HistoryEvent{
		Event:           "quality",
		Verdict:         verdict,
		Raw:             raw,
		Bugs:            mapNullableStr(info.Counts, "bugs"),
		Vulnerabilities: mapNullableStr(info.Counts, "vulnerabilities"),
		Hotspots:        mapNullableStr(info.Counts, "security_hotspots"),
		Reason:          info.Reason,
		ReasonNull:      info.Reason == "",
	})
	_ = a.S.Save()
	a.S.Mu.Unlock()

	return J(status, qualityGateResponse{
		Verdict:          verdict,
		RawVerdict:       raw,
		sonarVerdictInfo: info,
	})
}

// ---------------------------------------------------------------------------------------------- Vérification de main (C-029)

func (a *App) mainVerify(r *Request) *Response {
	if !a.authOK(r) {
		return unauthorized()
	}
	req, err := DecodeJSON[MainVerifyRequest](r)
	if err != nil {
		panic(err)
	}
	proj := a.projectByRepo(req.Repo)
	if proj == nil {
		return Err(403, "error", "dépôt inconnu")
	}
	sha := req.SHA
	projName := proj.Name
	repo := proj.Repo

	a.S.Mu.Lock()
	defer a.S.Mu.Unlock()
	if merged, ok := a.S.Data.MergedSHAs.Get(sha); ok && merged != "" {
		return J(200, OrderedJSON{
			{Key: "verified", Value: "commit issu d'une validation MCA"},
			{Key: "task", Value: merged},
		})
	}
	if base := a.S.Data.Baselines[projName]; base != nil && base.SHA == sha {
		return J(200, OrderedJSON{
			{Key: "verified", Value: "baseline initiale (non promue, non validée)"},
		})
	}
	a.S.Data.Violations = append(a.S.Data.Violations, store.Violation{
		T:    store.Timestamp(time.Now().Unix()),
		Repo: repo,
		SHA:  sha,
		What: "commit sur main sans validation MCA",
	})
	_ = a.S.Save()
	return Err(409, "error", "commit sur la branche principale sans validation MCA (aucune reconstruction, aucune promotion)")
}
