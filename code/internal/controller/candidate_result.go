package controller

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/core"
	"github.com/brainztorm/mca/code/internal/store"
)

func findingNames(findings []core.OSVFinding, limit int) string {
	if limit <= 0 {
		limit = 8
	}
	maxN := len(findings)
	if maxN > limit {
		maxN = limit
	}
	shown := make([]string, 0, maxN)
	for i := 0; i < maxN; i++ {
		f := findings[i]
		shown = append(shown, fmt.Sprintf("%s@%s (%s)", f.Package, f.Version, f.ID))
	}
	res := strings.Join(shown, ", ")
	if len(findings) > limit {
		res += fmt.Sprintf(" … (+%d)", len(findings)-limit)
	}
	return res
}

func exceptedFindingNames(findings []core.OSVExceptedFinding, limit int) string {
	if limit <= 0 {
		limit = 8
	}
	maxN := len(findings)
	if maxN > limit {
		maxN = limit
	}
	shown := make([]string, 0, maxN)
	for i := 0; i < maxN; i++ {
		f := findings[i]
		shown = append(shown, fmt.Sprintf("%s@%s (%s)", f.Package, f.Version, f.ID))
	}
	res := strings.Join(shown, ", ")
	if len(findings) > limit {
		res += fmt.Sprintf(" … (+%d)", len(findings)-limit)
	}
	return res
}

func degradedReasons(task *store.Task, sha string) []string {
	var out []string
	if task == nil || task.Results == nil {
		return out
	}
	r := task.Results
	if r.Security != nil && r.Security.Verdict == core.OSVVerdictDegraded {
		out = append(out, "failles de dépendances restantes")
	}
	if r.Quality != nil && r.Quality.SHA == sha && (r.Quality.Verdict == "degraded" || r.Quality.Verdict == "unanalyzed") {
		if r.Quality.Verdict == "degraded" {
			out = append(out, "problèmes Sonar non corrigés")
		} else {
			out = append(out, "Sonar non analysé")
		}
	}
	if r.UIWaiver != nil && r.UIWaiver.SHA == sha {
		out = append(out, "interface non vérifiée")
	}
	return out
}

func (a *App) renderSummary(task *store.Task, sha string, degraded []string) string {
	r := task.EnsureResults()
	sec := r.Security
	q := r.Quality
	w := r.UIWaiver
	rows := []string{
		"| Niveau | Contrôle | Résultat |",
		"|---|---|---|",
		"| Intégrité | chemins, tests neutralisés, rétrogradation, secrets, configuration CI | conforme |",
	}
	if sec != nil && sec.Verdict == core.OSVVerdictDegraded {
		var remList, remainingList []core.OSVFinding
		if sec.Details != nil {
			remList = core.RemovedToFindings(sec.Details.Removed)
			if sec.Details.Remaining != nil {
				remainingList = *sec.Details.Remaining
			}
		}
		rows = append(rows, fmt.Sprintf("| Sécurité | dépendances (OSV) | **%d faille(s) corrigée(s), %d restante(s)** : %s |",
			len(remList), len(remainingList), findingNames(remainingList, 8)))
	} else if sec != nil && len(sec.Excepted) > 0 {
		rows = append(rows, "| Sécurité | dépendances (OSV) | aucune faille active ; **sous exception de l'administrateur** : "+exceptedFindingNames(sec.Excepted, 8)+" |")
	} else {
		rows = append(rows, "| Sécurité | dépendances (OSV) | aucune faille connue |")
	}
	if q != nil && q.SHA == sha && q.Verdict != "" {
		getCnt := func(k string) string {
			if q.Counts != nil {
				if v, ok := q.Counts[k]; ok {
					return v
				}
			}
			return "?"
		}
		base := fmt.Sprintf("bugs %s, vulnérabilités %s, points chauds %s", getCnt("bugs"), getCnt("vulnerabilities"), getCnt("security_hotspots"))
		txt := q.Verdict
		switch q.Verdict {
		case "pass":
			txt = fmt.Sprintf("conforme (%s)", base)
		case "degraded":
			txt = fmt.Sprintf("**problèmes non corrigés** (%s)", base)
		case "unanalyzed":
			txt = "**non analysé** (SonarQube indisponible)"
		}
		rows = append(rows, fmt.Sprintf("| Sécurité | code (Sonar) | %s |", txt))
	}
	rows = append(rows, "| Fonctionnel | tests unitaires | réussis |")
	proj := a.projectByRepo(task.Repo)
	if proj != nil && core.UISettings(proj) != nil {
		waived := w != nil && w.SHA == sha
		fixed := "réussis"
		if waived && w.Step != string(core.TolerableStepUIAgentRequest) {
			fixed = "**non vérifiés**"
		}
		rows = append(rows, fmt.Sprintf("| Fonctionnel | tests d'interface Playwright | %s |", fixed))
		if core.UIAIEnabled(proj) {
			verdict := ""
			if r.UIAI != nil {
				verdict = r.UIAI.Verdict
			}
			inspection := "non confirmée"
			if verdict == "pass" && !waived {
				inspection = "réussie"
			}
			rows = append(rows, fmt.Sprintf("| Fonctionnel | inspection IA | %s |", inspection))
		}
	} else {
		rows = append(rows, "| Fonctionnel | démarrage de l'application en préproduction | application démarrée et accessible (tests d'interface : phase 2, non activés) |")
	}
	head := "**MCA : candidat validé**"
	if len(degraded) > 0 {
		head = "**MCA : candidat validé en MODE DÉGRADÉ** (" + strings.Join(degraded, ", ") + ")"
	}
	lines := []string{head, ""}
	lines = append(lines, rows...)
	if q != nil && q.Verdict == "degraded" && len(q.Issues) > 0 {
		lines = append(lines, "", "Problèmes Sonar à traiter :")
		maxN := len(q.Issues)
		if maxN > 10 {
			maxN = 10
		}
		for i := 0; i < maxN; i++ {
			lines = append(lines, formatQualityIssueLine(q.Issues[i]))
		}
	}
	if len(degraded) > 0 {
		lines = append(lines, "", "Les failles restantes et les problèmes non corrigés sont suivis dans l'issue « "+debtIssueTitle+" » du dépôt.")
	} else {
		lines = append(lines, "", "Fusion et promotion en production en cours.")
	}
	return strings.Join(lines, "\n")
}

func (a *App) announceValidation(task *store.Task, repo string, pr int64, sha string) {
	degraded := degradedReasons(task, sha)
	if err := a.comment(repo, pr, a.renderSummary(task, sha, degraded)); err != nil {
		logf("commentaire de validation non publié : %v", err)
		return
	}
	if len(degraded) > 0 {
		if err := a.addLabel(repo, pr, "mca-degraded"); err != nil {
			logf("commentaire de validation non publié : %v", err)
			return
		}
	} else {
		if err := a.dropLabel(repo, pr, "mca-degraded"); err != nil {
			logf("commentaire de validation non publié : %v", err)
			return
		}
	}
	if err := a.dropLabel(repo, pr, escalatedLabel); err != nil {
		logf("commentaire de validation non publié : %v", err)
	}
}

func (a *App) uiTolerance(task *store.Task, proj *core.Project, step string, cls core.FailureClass) string {
	pol := core.PolicyFor(proj, task.Actor)
	if !securityFirst(task, proj) {
		return ""
	}
	if !pol.ToleratesStep(step) {
		return ""
	}
	r := task.EnsureResults()
	if repair := r.UIRepairWaiver; repair != nil {
		if repair.SHA != task.HeadSHAStr() || repair.Step != step || repair.Child != task.PipelineNum() {
			return ""
		}
		return repair.Reason
	}
	if cls == core.FailureClassUIAI && (r.UIAI == nil || r.UIAI.Verdict != "fail") {
		return "inspection de l'interface par l'IA non concluante"
	}
	if cls == core.FailureClassInfra && int(task.InfraRetries) >= a.Cfg.InfraRetryLimit {
		return fmt.Sprintf("panne technique persistante à l'étape %s", step)
	}
	if (cls == core.FailureClassCode || cls == core.FailureClassUIAI) && int(task.Attempts) >= a.Cfg.MaxFixAttempts {
		return fmt.Sprintf("échec de l'étape %s après %d réparations de l'IA", step, task.Attempts)
	}
	return ""
}

func (a *App) acceptUIWaiver(task *store.Task, proj *core.Project, ctx *store.CandidateCtx, step, reason string) {
	repo := task.Repo
	pr := task.PR
	sha := ctx.SHA
	pipeline := ctx.Pipeline
	a.S.Mu.Lock()
	task.EnsureResults().UIWaiver = &store.UIWaiver{
		SHA:      sha,
		Pipeline: pipeline,
		Step:     step,
		Reason:   reason,
	}
	a.S.Event(task, store.HistoryEvent{
		Event:  "ui-tolerated",
		Step:   step,
		Reason: reason,
	})
	_ = a.S.Save()
	a.S.Mu.Unlock()
	prj, err := a.getPR(repo, pr)
	if err != nil {
		panic(err)
	}
	if prj.State != "open" || prj.HeadSHA() != sha {
		return
	}
	_ = a.validateCandidate(task, proj, repo, pr, sha, pipeline, prj)
}

func (a *App) rebaseIfBehind(task *store.Task, proj *core.Project, repo string, pr int64, sha string) bool {
	prj, err := a.getPR(repo, pr)
	if err != nil {
		panic(err)
	}
	if prj.State != "open" || prj.HeadSHA() != sha {
		return false
	}
	mainSHA, err := a.branchHead(repo, proj.DefaultBranch)
	if err != nil {
		panic(err)
	}
	if prj.MergeBase == mainSHA {
		return false
	}
	st, _, err := a.fj("POST", fmt.Sprintf("/repos/%s/pulls/%d/update", repo, pr), nil, false, url.Values{"style": {"rebase"}}, nil)
	if err != nil {
		panic(err)
	}
	a.S.Mu.Lock()
	task.State = store.TaskStateRebased
	a.S.Event(task, store.HistoryEvent{
		Event:  "rebased",
		Status: int64Ptr(int64(st)),
		Main:   core.SliceRunes(mainSHA, 12),
		Why:    "échec sur une branche en retard sur main",
	})
	_ = a.S.Save()
	actor := task.Actor
	a.S.Mu.Unlock()
	if st != 200 && st != 204 {
		if actor == core.PolicyActorRenovate {
			a.awaitRebase(task, fmt.Sprintf("mise à jour de la branche impossible (%d)", st))
		} else {
			a.escalate(task, fmt.Sprintf("mise à jour de la branche impossible (%d)", st), "", false)
		}
	}
	return true
}

func (a *App) handleFailure(task *store.Task, ctx *store.CandidateCtx) {
	repo := task.Repo
	pr := task.PR
	sha := ctx.SHA
	pipeline := ctx.Pipeline

	failed, _, logs, _, err := a.woodpeckerPipelineInfo(repo, pipeline)
	if err != nil {
		panic(err)
	}
	step := "unknown"
	var exitCodePtr *int
	if failed != nil {
		step = failed.Name
		v := failed.ExitCode
		exitCodePtr = &v
	}
	cls, why := core.ClassifyFailure(step, exitCodePtr, logs)
	if cls == core.FailureClassPreview {
		if task.LastPreviewFailure == "app_crash" {
			cls = core.FailureClassCode
		} else {
			cls = core.FailureClassInfra
		}
	}
	a.S.Mu.Lock()
	a.S.Event(task, store.HistoryEvent{
		Event:    "ci-failed",
		Step:     step,
		Cls:      cls,
		Why:      why,
		Pipeline: int64Ptr(pipeline),
	})
	_ = a.S.Save()
	a.S.Mu.Unlock()

	proj := a.projectByRepo(repo)
	if (cls == core.FailureClassSecurity || cls == core.FailureClassQuality || cls == core.FailureClassCode) && a.rebaseIfBehind(task, proj, repo, pr, sha) {
		return
	}
	a.S.Mu.Lock()
	var waiver *store.UIRepairWaiver
	if task.Results != nil {
		waiver = task.Results.UIRepairWaiver
	}
	taskPipe := task.PipelineNum()
	a.S.Mu.Unlock()
	if waiver != nil && waiver.SHA == sha {
		if pipeline == waiver.Pipeline || pipeline != taskPipe {
			return
		}
		if waiver.Dispatch == "sent" {
			a.resumeUIRestart(task, waiver)
			a.S.Mu.Lock()
			disp := waiver.Dispatch
			a.S.Mu.Unlock()
			if disp == "sent" {
				panic(&upstreamError{"confirmation de la relance Woodpecker en attente"})
			}
			if disp == "unconfirmed" {
				return
			}
		}
	}
	if tol := a.uiTolerance(task, proj, step, cls); tol != "" {
		a.acceptUIWaiver(task, proj, ctx, step, tol)
		return
	}

	switch cls {
	case core.FailureClassInfra:
		a.S.Mu.Lock()
		task.InfraRetries++
		ir := task.InfraRetries
		over := int(ir) > a.Cfg.InfraRetryLimit
		if !over {
			task.State = store.TaskStateRetrying
			task.RetryAt = float64Ptr(float64(time.Now().Unix() + int64(a.infraRetryDelay(int(ir)))))
			task.RetryPipeline = int64Ptr(pipeline)
		}
		_ = a.S.Save()
		a.S.Mu.Unlock()
		if over {
			a.escalate(task, fmt.Sprintf("panne technique persistante à l'étape %s (%s) ; aucune modification de code", step, why), "", false)
		}
		return

	case core.FailureClassSecurity, core.FailureClassPolicy:
		var detail string
		if cls == core.FailureClassSecurity {
			if task.Results != nil && task.Results.Security != nil {
				detail = core.SecurityFailureDetail(task.Results.Security.Details)
			}
		} else {
			a.S.Mu.Lock()
			var last *store.HistoryEvent
			for i := len(task.History) - 1; i >= 0; i-- {
				h := &task.History[i]
				if h.Event == "policy" && h.OK != nil && !*h.OK {
					last = h
					break
				}
			}
			a.S.Mu.Unlock()
			if last != nil && len(last.Violations) > 0 {
				parts := make([]string, len(last.Violations))
				for i, v := range last.Violations {
					parts[i] = fmt.Sprintf("- `%s`", v)
				}
				detail = "Refusé par la politique :\n" + strings.Join(parts, "\n")
			}
		}
		reason := "diff interdit ou candidat non admissible"
		if cls == core.FailureClassSecurity {
			reason = "vulnérabilité non autorisée toujours présente ou nouvelle (aucune correction automatique, aucune promotion)"
		}
		a.escalate(task, reason, detail, false)
		return

	case core.FailureClassUIAI:
		a.S.Mu.Lock()
		var uiRes *store.UIAIResult
		if task.Results != nil {
			uiRes = task.Results.UIAI
		}
		a.S.Mu.Unlock()
		if uiRes == nil || uiRes.Verdict != "fail" {
			whyMsg := ""
			if uiRes != nil {
				whyMsg = uiRes.Why
			}
			a.escalate(task, fmt.Sprintf("inspection UI IA non concluante (%s) ; aucun déploiement", whyMsg), "", false)
			return
		}
		a.releasePreviewAndRepair(task, step, cls, exitCodePtr, logs)
		return

	case core.FailureClassCode, core.FailureClassQuality:
		a.releasePreviewAndRepair(task, step, cls, exitCodePtr, logs)
		return

	case core.FailureClassPreview, core.FailureClassUnknown:
		a.escalate(task, fmt.Sprintf("échec non classé à l'étape %s", step), "", false)
	}
}

func (a *App) releasePreviewAndRepair(task *store.Task, step string, cls core.FailureClass, exitCode *int, logs string) {
	a.S.Mu.Lock()
	pv := task.Preview
	a.S.Mu.Unlock()
	if pv != nil && pv.State == store.PreviewStateActive {
		pid := pv.ID
		if rerr := a.releasePreview(task, pv, fmt.Sprintf("cleanup(preview): %s (échec %s, réparation en cours)", pid, step), "preview-removed"); rerr != nil {
			logf("nettoyage avant réparation %s : %v", pid, rerr)
		}
	}
	a.startRepair(task, &store.FailureInfo{
		Step:     step,
		Class:    cls,
		ExitCode: exitCode,
		Logs:     logs,
	})
}

func sameOptStr(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func sameOptInt64(a, b *int64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func sameCandidateCtx(a, b *store.CandidateCtx) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

func (a *App) replayFailure(task *store.Task, ctx *store.CandidateCtx, retry *store.FailureRetry) {
	key := store.TaskKey(task.Repo, task.PR)
	current := func() bool {
		if a.S.Data.Tasks[key] != task || task.FailureRetry != retry {
			return false
		}
		if task.State != retry.State || !sameOptStr(task.HeadSHA, retry.HeadSHA) || !sameOptInt64(task.Pipeline, retry.Pipeline) {
			task.FailureRetry = nil
			a.S.Event(task, store.HistoryEvent{
				Event:  "failure-retry-dropped",
				Reason: "la PR a avancé depuis l'échec",
			})
			_ = a.S.Save()
			return false
		}
		return true
	}

	a.S.Mu.Lock()
	if retry == nil {
		retry = task.FailureRetry
	}
	if retry == nil || !current() {
		a.S.Mu.Unlock()
		return
	}
	repo := task.Repo
	pr := task.PR
	a.S.Mu.Unlock()

	prj, err := a.getPR(repo, pr)
	if err != nil {
		panic(err)
	}
	a.S.Mu.Lock()
	if !current() {
		a.S.Mu.Unlock()
		return
	}
	if prj.State != "open" || prj.HeadSHA() != ctx.SHA {
		task.FailureRetry = nil
		a.S.Event(task, store.HistoryEvent{
			Event:  "failure-retry-dropped",
			Reason: "PR fermée ou nouveau commit depuis l'échec",
		})
		_ = a.S.Save()
		a.S.Mu.Unlock()
		return
	}
	a.S.Mu.Unlock()
	a.handleFailure(task, ctx)
}

func (a *App) handleFailureSafely(task *store.Task, ctx *store.CandidateCtx, replay bool, retry *store.FailureRetry) {
	key := store.TaskKey(task.Repo, task.PR)
	a.S.Mu.Lock()
	snapState := task.State
	snapHead := task.HeadSHA
	snapPipe := task.Pipeline
	if replay && retry == nil {
		retry = task.FailureRetry
	}
	owned := retry
	if !replay {
		owned = task.FailureRetry
		if owned != nil && !sameCandidateCtx(owned.Ctx, ctx) {
			owned = nil
		}
	}
	a.S.Mu.Unlock()

	defer func() {
		if replay {
			a.S.Mu.Lock()
			if a.failureReplaying[key] == retry {
				delete(a.failureReplaying, key)
			}
			a.S.Mu.Unlock()
		}
	}()

	var caught error
	func() {
		defer func() {
			if rec := recover(); rec != nil {
				if e, ok := rec.(error); ok {
					caught = e
				} else {
					caught = fmt.Errorf("%v", rec)
				}
			}
		}()
		if replay {
			a.replayFailure(task, ctx, retry)
		} else {
			a.handleFailure(task, ctx)
		}
	}()

	if caught == nil {
		a.S.Mu.Lock()
		if a.S.Data.Tasks[key] == task && owned != nil && task.FailureRetry == owned {
			task.FailureRetry = nil
			_ = a.S.Save()
		}
		a.S.Mu.Unlock()
		return
	}

	logf("traitement de l'échec du pipeline %d de %s#%d : %v", ctx.Pipeline, task.Repo, task.PR, caught)
	var escalateNow bool
	var n int64
	a.S.Mu.Lock()
	cur := task.FailureRetry
	if a.S.Data.Tasks[key] != task || !sameOptStr(task.HeadSHA, snapHead) || !sameOptInt64(task.Pipeline, snapPipe) || cur != owned {
		a.S.Mu.Unlock()
		return
	}
	if task.State != snapState || (task.State == store.TaskStateFixing && task.ActiveJobStr() != "") {
		if owned != nil {
			task.FailureRetry = nil
			_ = a.S.Save()
		}
		a.S.Mu.Unlock()
		return
	}
	if cur != nil && cur.Ctx != nil && cur.Ctx.Pipeline > ctx.Pipeline {
		a.S.Mu.Unlock()
		return
	}
	if owned != nil {
		n = owned.N + 1
	} else {
		n = 1
	}
	over := int(n) > a.Cfg.InfraRetryLimit
	if over {
		task.FailureRetry = nil
	} else {
		ctxCopy := *ctx
		var headCopy *string
		if task.HeadSHA != nil {
			headCopy = strPtr(*task.HeadSHA)
		}
		var pipeCopy *int64
		if task.Pipeline != nil {
			pipeCopy = int64Ptr(*task.Pipeline)
		}
		task.FailureRetry = &store.FailureRetry{
			N:        n,
			At:       float64(time.Now().Unix() + int64(a.infraRetryDelay(int(n)))),
			Ctx:      &ctxCopy,
			State:    task.State,
			HeadSHA:  headCopy,
			Pipeline: pipeCopy,
		}
	}
	a.S.Event(task, store.HistoryEvent{
		Event:     "failure-retry",
		Attempt:   int64Ptr(n),
		Error:     pyErrType(caught),
		Abandoned: boolPtr(over),
	})
	_ = a.S.Save()
	escalateNow = over
	a.S.Mu.Unlock()

	if escalateNow {
		a.escalate(task, fmt.Sprintf("le traitement de l'échec du pipeline %d a échoué %d fois (erreur technique : %s) ; aucune modification de code tentée",
			ctx.Pipeline, n, pyErrType(caught)), "", false)
	}
}

func (a *App) validatedConditions(task *store.Task, proj *core.Project, sha string, pipeline int64) []string {
	var problems []string
	r := task.EnsureResults()
	if task.HeadSHAStr() != sha {
		problems = append(problems, "SHA candidat différent de l'état durable")
	}
	sec := r.Security
	pol := core.PolicyFor(proj, task.Actor)
	secOK := sec != nil &&
		(sec.Verdict == core.OSVVerdictPass || (pol.OSV == core.OSVModeProgressive && sec.Verdict == core.OSVVerdictDegraded)) &&
		sec.SHA != nil && *sec.SHA == sha
	if !secOK {
		problems = append(problems, "politique de sécurité non satisfaite pour ce SHA")
	}
	sonarOn, _, _ := core.SonarSettings(proj)
	q := r.Quality
	if sonarOn && (q == nil || (q.Verdict != "pass" && q.Verdict != "degraded" && q.Verdict != "unanalyzed") || q.SHA != sha) {
		problems = append(problems, "analyse de qualité (Sonar) absente ou non conclue pour ce SHA")
	}
	pv := task.Preview
	pvRes := r.Preview
	if pv == nil || pv.SHA != sha || pvRes == nil || pvRes.Digest != pv.Digest || pv.Pipeline != pipeline {
		problems = append(problems, "préproduction du bon digest non confirmée")
	}
	w := r.UIWaiver
	uiWaived := w != nil && w.SHA == sha && w.Pipeline == pipeline
	uiOn := core.UISettings(proj) != nil
	aiOn := core.UIAIEnabled(proj)
	report := r.UIAI
	if aiOn && !uiWaived {
		required := true
		if proj.UI != nil && proj.UI.AI != nil {
			required = proj.UI.AI.IsRequired()
		}
		if required && (report == nil || report.Verdict != "pass" || report.SHA != sha) {
			problems = append(problems, "inspection UI IA absente ou non réussie")
		} else if report != nil && report.Verdict == "fail" && report.SHA == sha {
			problems = append(problems, "inspection UI IA en échec")
		}
	}
	if _, hasEv := task.Evidence[strconv.FormatInt(pipeline, 10)]; !hasEv {
		problems = append(problems, "preuves non conservées")
	}
	repair := r.UIRepairWaiver
	if repair != nil && repair.SHA == sha {
		if repair.Child != pipeline {
			problems = append(problems, "pipeline relancé non confirmé")
		}
		if pv == nil || pv.State != store.PreviewStateActive || pvRes == nil || pvRes.Verdict != "ready" || pvRes.Revision != pv.Revision {
			problems = append(problems, "préproduction de la relance non prête")
		}
		if a.Cfg.WoodpeckerToken == "" {
			problems = append(problems, "étapes de la relance non vérifiables")
		}
	}
	if a.Cfg.WoodpeckerToken != "" {
		_, steps, _, _, err := a.woodpeckerPipelineInfo(task.Repo, pipeline)
		if err != nil {
			problems = append(problems, fmt.Sprintf("vérification Woodpecker impossible : %v", err))
		} else {
			needed := []string{"install", "regression", "security", "security-gate", "build-image", "preview-ready", "publish-evidence"}
			if repair != nil && repair.SHA == sha {
				needed = append(needed, "candidate-policy", "preview-request")
			}
			if uiOn && (!uiWaived || w.Step == string(core.TolerableStepUIAgentRequest)) {
				needed = append(needed, "playwright-fixed")
			}
			if aiOn && !uiWaived {
				needed = append(needed, "ui-agent-request")
			}
			if sonarOn {
				needed = append(needed, "sonar-scan", "quality-gate")
			}
			for _, need := range needed {
				st, has := steps[need]
				if !has || st != "success" {
					got := "None"
					if has {
						got = st
					}
					problems = append(problems, fmt.Sprintf("étape Woodpecker %s non réussie (%s)", need, got))
				}
			}
		}
	}
	return problems
}

func (a *App) deriveStatus(task *store.Task, pipeline int64, declared string) string {
	if declared == "success" || declared == "failure" {
		return declared
	}
	failed, _, _, _, err := a.woodpeckerPipelineInfo(task.Repo, pipeline)
	if err != nil || failed != nil {
		return "failure"
	}
	return "success"
}

func (a *App) validateCandidate(task *store.Task, proj *core.Project, repo string, pr int64, sha string, pipeline int64, prj *ForgejoPR) *Response {
	problems := a.validatedConditions(task, proj, sha, pipeline)
	if len(problems) > 0 {
		_ = a.setStatus(repo, sha, "failure", core.SliceRunes(strings.Join(problems, "; "), 130), "mca/validated")
		a.escalate(task, "validation incomplète : "+strings.Join(problems, "; "), "", false)
		return Err(409, "error", "validation incomplète", "problems", problems)
	}
	projName := proj.Name
	a.S.Mu.Lock()
	if h := a.S.Data.Halted[projName]; h.IsHalted() {
		reason := h.Clone()
		a.S.Mu.Unlock()
		return Err(409, "error", "promotions automatiques arrêtées pour ce projet", "reason", reason)
	}
	a.S.Mu.Unlock()

	if blocker := a.securityBlocker(task); blocker != nil {
		a.waitForSecurity(task, blocker, "fusion", nil, pipeline)
		return J(200, OrderedJSON{
			{Key: "status", Value: fmt.Sprintf("contrôles passés ; fusion en attente : le correctif de sécurité #%d passe d'abord", blocker.PR)},
		})
	}
	mainSHA, err := a.branchHead(repo, proj.DefaultBranch)
	if err != nil {
		panic(err)
	}
	if prj.MergeBase != mainSHA {
		st, _, err := a.fj("POST", fmt.Sprintf("/repos/%s/pulls/%d/update", repo, pr), nil, false, url.Values{"style": {"rebase"}}, nil)
		if err != nil {
			panic(err)
		}
		a.S.Mu.Lock()
		task.State = store.TaskStateRebased
		a.S.Event(task, store.HistoryEvent{
			Event:  "rebased",
			Status: int64Ptr(int64(st)),
			Main:   core.SliceRunes(mainSHA, 12),
		})
		_ = a.S.Save()
		actor := task.Actor
		a.S.Mu.Unlock()
		if st != 200 && st != 204 {
			if actor == core.PolicyActorRenovate {
				a.awaitRebase(task, fmt.Sprintf("mise à jour de la branche impossible (%d)", st))
				return Err(409, "error", "branche en conflit avec main : attente de la recréation de la PR par Renovate")
			}
			a.escalate(task, fmt.Sprintf("mise à jour de la branche impossible (%d)", st), "", false)
			return Err(409, "error", "branche non à jour et mise à jour impossible")
		}
		return J(200, OrderedJSON{{Key: "status", Value: "branche mise à jour par rapport à main, revalidation complète en cours"}})
	}
	a.announceValidation(task, repo, pr, sha)
	degraded := degradedReasons(task, sha)
	prefix := "validé : "
	if len(degraded) > 0 {
		prefix = fmt.Sprintf("validé (mode dégradé : %s) : ", core.SliceRunes(strings.Join(degraded, ", "), 60))
	}
	digest := task.DigestStr()
	if err := a.setStatus(repo, sha, "success", prefix+fmt.Sprintf("digest %s pipeline %d", core.SliceRunes(digest, 19), pipeline), "mca/validated"); err != nil {
		panic(err)
	}
	auto := proj.AutoMerge()
	a.S.Mu.Lock()
	paused := a.S.Data.PlatformPause != nil
	task.State = store.TaskStateValidated
	task.ValidatedSHA = sha
	task.StopReason = nil
	task.RevalidatingSHA = ""
	a.S.Event(task, store.HistoryEvent{
		Event:  "validated",
		SHA:    core.SliceRunes(sha, 12),
		Digest: core.SliceRunes(digest, 19),
	})
	if paused {
		a.S.Event(task, store.HistoryEvent{Event: "merge-held", Reason: "plateforme en pause : fusion à la sortie de la Pause"})
	}
	_ = a.S.Save()
	claimed := auto && !paused && a.claimFlightLocked(store.TaskKey(repo, pr))
	a.S.Mu.Unlock()

	if claimed {
		a.startFlight(task, func(t *store.Task) { a.mergeAndPromote(t, proj) })
	}
	if paused {
		return J(200, OrderedJSON{{Key: "status", Value: "validé ; fusion retenue (plateforme en pause)"}, {Key: "validated_sha", Value: sha}})
	}
	return J(200, OrderedJSON{{Key: "status", Value: "validé"}, {Key: "validated_sha", Value: sha}})
}

func (a *App) handleCandidateResult(task *store.Task, proj *core.Project, repo string, pr int64, sha string, pipeline int64, statusIn string) *Response {
	prj, err := a.getPR(repo, pr)
	if err != nil {
		panic(err)
	}
	if prj.HeadSHA() != sha || prj.State != "open" {
		a.S.Mu.Lock()
		a.S.Event(task, store.HistoryEvent{
			Event:  "result-ignored",
			Reason: "branche modifiée depuis ce pipeline",
			SHA:    core.SliceRunes(sha, 12),
		})
		_ = a.S.Save()
		a.S.Mu.Unlock()
		return J(200, OrderedJSON{{Key: "status", Value: "ignoré : candidat obsolète"}})
	}
	status := a.deriveStatus(task, pipeline, statusIn)
	if status != "success" {
		ctx := &store.CandidateCtx{
			Repo:     repo,
			PR:       pr,
			SHA:      sha,
			Pipeline: pipeline,
			Status:   statusIn,
		}
		go a.handleFailureSafely(task, ctx, false, nil)
		return J(200, OrderedJSON{{Key: "status", Value: "échec pris en charge"}})
	}
	return a.validateCandidate(task, proj, repo, pr, sha, pipeline, prj)
}

func (a *App) candidateResult(r *Request) (resp *Response) {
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
	if !req.Pipeline.Set {
		panic("invalid pipeline")
	}
	pipeline := req.Pipeline.Value
	key := store.TaskKey(repo, pr)
	a.S.Mu.Lock()
	var repoID *int64
	if existing := a.S.Data.Tasks[key]; existing != nil {
		repoID = existing.RepoID
	}
	mark := fmt.Sprintf("%d:result", pipeline)
	if repoID != nil && *repoID != 0 {
		mark += fmt.Sprintf(":repo%d", *repoID)
	}
	if a.S.SeenPipeline(repo, mark) {
		a.S.Mu.Unlock()
		return J(200, OrderedJSON{{Key: "status", Value: "déjà traité"}})
	}
	_ = a.S.Save()
	task := a.S.Task(repo, pr)
	a.S.Mu.Unlock()

	defer func() {
		if rec := recover(); rec != nil {
			var err error
			if e, ok := rec.(error); ok {
				err = e
			} else {
				err = fmt.Errorf("%v", rec)
			}
			logf("candidate-result : %v", err)
			a.escalate(task, fmt.Sprintf("erreur interne du contrôleur pendant la validation : %s", pyErrType(err)), "", false)
			resp = Err(500, "error", "erreur interne, aucune fusion ni promotion effectuée")
		}
	}()
	return a.handleCandidateResult(task, proj, repo, pr, sha, pipeline, req.Status)
}
