package controller

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/core"
	"github.com/brainztorm/mca/code/internal/store"
)

func (a *App) tasksSnapshot() []*store.Task {
	a.S.Mu.Lock()
	defer a.S.Mu.Unlock()
	out := make([]*store.Task, 0, len(a.S.Data.Tasks))
	for _, t := range a.S.Data.Tasks {
		if t != nil {
			out = append(out, t)
		}
	}
	return out
}

func (a *App) escalate(task *store.Task, reason, detail string, merged bool) {
	a.S.Mu.Lock()
	task.State = store.TaskStateEscalated
	task.SetStopReason(reason)
	task.RevalidatingSHA = ""
	a.S.Event(task, store.HistoryEvent{Event: "escalated", Reason: reason})
	_ = a.S.Save()
	pv := task.Preview
	repo := task.Repo
	pr := task.PR
	attempts := task.Attempts
	a.S.Mu.Unlock()

	if pv != nil && pv.State == store.PreviewStateActive {
		pid := pv.ID
		if err := a.releasePreview(task, pv, fmt.Sprintf("cleanup(preview): %s (escalade : %s)", pid, core.SliceRunes(reason, 80)), "preview-removed"); err != nil {
			logf("nettoyage lors de l'escalade %s : %v", pid, err)
		}
	}
	if err := a.addLabel(repo, pr, escalatedLabel); err != nil {
		logf("escalade impossible côté Forgejo : %v", err)
		return
	}
	tail := fmt.Sprintf("Tentatives de correction : %d/%d. Aucune fusion ni promotion ne sera effectuée.", attempts, a.Cfg.MaxFixAttempts)
	if merged {
		tail = "La fusion a été acceptée par Forgejo : vérifiez `main`. Aucune mise en production ne sera effectuée."
	}
	body := fmt.Sprintf("**MCA : intervention humaine requise.**\n\nRaison : %s\n\n", reason)
	if detail != "" {
		body += detail + "\n\n"
	}
	body += tail
	if err := a.comment(repo, pr, body); err != nil {
		logf("escalade impossible côté Forgejo : %v", err)
	}
}

func (a *App) awaitRebase(task *store.Task, reason string) {
	a.S.Mu.Lock()
	task.State = store.TaskStateAwaitingRebase
	task.RebaseWait = &store.RebaseWait{
		Since:  float64(time.Now().Unix()),
		Reason: reason,
	}
	a.S.Event(task, store.HistoryEvent{Event: "awaiting-rebase", Reason: reason})
	_ = a.S.Save()
	repo := task.Repo
	pr := task.PR
	pv := task.Preview
	a.S.Mu.Unlock()

	if err := a.dropLabel(repo, pr, a.Cfg.StopUpdatingLabel); err != nil {
		logf("retrait de %s impossible sur %s#%d : %v", a.Cfg.StopUpdatingLabel, repo, pr, err)
	}
	if pv != nil && pv.State == store.PreviewStateActive {
		pid := pv.ID
		if err := a.releasePreview(task, pv, fmt.Sprintf("cleanup(preview): %s (conflit, attente de Renovate)", pid), "preview-removed"); err != nil {
			logf("nettoyage en attente de rebase %s : %v", pid, err)
		}
	}
	msg := fmt.Sprintf("**MCA : cette PR est en conflit avec `main`.** Renovate va la recréer au prochain passage (sous %d min) ; elle sera alors revalidée automatiquement. Aucune action n'est nécessaire tant que ce délai n'est pas dépassé.", 2*a.Cfg.RenovateIntervalMinutes)
	if err := a.comment(repo, pr, msg); err != nil {
		logf("commentaire d'attente de rebase impossible : %v", err)
	}
}

// ---------------------------------------------------------------------------------------------- Priorité sécurité

func isSecurityWaitDoneState(st store.TaskState) bool {
	switch st {
	case store.TaskStateMerged, store.TaskStatePromoted, store.TaskStateRolledBack, store.TaskStateObsolete:
		return true
	case store.TaskStateNew, store.TaskStateValidating, store.TaskStateAwaitingCI,
		store.TaskStateRetrying, store.TaskStateFixing, store.TaskStateQueuedFix,
		store.TaskStateRetryFix, store.TaskStateRebased, store.TaskStateAwaitingRebase,
		store.TaskStateAwaitingSecurity, store.TaskStateValidated, store.TaskStateEscalated:
		return false
	}
	return false
}

func securityRank(task *store.Task) int {
	if boolVal(task.SecurityLabel) {
		return 0
	}
	if isSecurityUpdate(task) {
		return 1
	}
	return 2
}

func (a *App) refreshSecurityLabels(repo string) {
	if repo == "" {
		return
	}
	list, _, err := fjDecode[[]ForgejoPR](a, "GET", fmt.Sprintf("/repos/%s/pulls", repo), nil, true, url.Values{"state": {"open"}, "limit": {"50"}}, nil)
	if err != nil {
		logf("étiquettes des PR de %s illisibles : %v", repo, err)
		return
	}
	labelled := map[int64]bool{}
	for _, pr := range list {
		labelled[pr.Number] = pr.HasLabel("security")
	}
	a.S.Mu.Lock()
	defer a.S.Mu.Unlock()
	changed := false
	known := map[int64]bool{}
	for _, t := range a.tasksOf(repo) {
		known[t.PR] = true
		if lab, ok := labelled[t.PR]; ok && boolVal(t.SecurityLabel) != lab {
			t.SecurityLabel = boolPtr(lab)
			a.S.Event(t, store.HistoryEvent{
				Event:   "security-label",
				Source:  "Forgejo",
				Present: boolPtr(lab),
			})
			changed = true
		}
	}
	var addNums []int64
	for n, lab := range labelled {
		if lab && !known[n] {
			addNums = append(addNums, n)
		}
	}
	sort.Slice(addNums, func(i, j int) bool { return addNums[i] < addNums[j] })
	for _, n := range addNums {
		t := a.S.Task(repo, n)
		t.SecurityLabel = boolPtr(true)
		a.S.Event(t, store.HistoryEvent{
			Event:   "security-label",
			Source:  "Forgejo",
			Present: boolPtr(true),
			Detail:  "PR étiquetée security suivie avant son premier pipeline",
		})
		changed = true
	}
	if changed {
		_ = a.S.Save()
	}
}

func (a *App) securityBlocker(task *store.Task) *store.Task {
	repo := task.Repo
	a.refreshSecurityLabels(repo)
	a.S.Mu.Lock()
	mineRank := securityRank(task)
	minePR := task.PR
	taskRepoID := task.RepoID
	var cands []*store.Task
	for _, t := range a.tasksOf(repo) {
		if t == task {
			continue
		}
		if isSecurityWaitDoneState(t.State) || boolVal(t.PRClosed) {
			continue
		}
		r := securityRank(t)
		if r >= 2 {
			continue
		}
		if r > mineRank || (r == mineRank && t.PR >= minePR) {
			continue
		}
		if t.RepoID != nil && *t.RepoID != 0 && taskRepoID != nil && *taskRepoID != 0 && *t.RepoID != *taskRepoID {
			continue
		}
		cands = append(cands, t)
	}
	a.S.Mu.Unlock()
	sort.Slice(cands, func(i, j int) bool {
		ri, rj := securityRank(cands[i]), securityRank(cands[j])
		if ri != rj {
			return ri < rj
		}
		return cands[i].PR < cands[j].PR
	})
	for _, cand := range cands {
		prObj, st, err := fjDecode[ForgejoPR](a, "GET", fmt.Sprintf("/repos/%s/pulls/%d", cand.Repo, cand.PR), nil, false, nil, nil)
		if err != nil {
			return cand
		}
		if st == 200 && prObj.State == "open" && !prObj.Merged {
			return cand
		}
		if st == 200 || st == 404 {
			a.S.Mu.Lock()
			cand.PRClosed = boolPtr(true)
			a.S.Event(cand, store.HistoryEvent{
				Event:  "pr-closed",
				Detail: "PR fermée, fusionnée ou supprimée : ne fait plus attendre les autres PR",
			})
			_ = a.S.Save()
			a.S.Mu.Unlock()
		} else {
			return cand
		}
	}
	return nil
}

func (a *App) waitForSecurity(task, blocker *store.Task, phase string, failure *store.FailureInfo, pipeline int64) {
	a.S.Mu.Lock()
	prev := task.SecurityWait
	blockerPR := blocker.PR
	first := task.State != store.TaskStateAwaitingSecurity || prev == nil || prev.Blocker != blockerPR
	task.State = store.TaskStateAwaitingSecurity
	since := float64(time.Now().Unix())
	if prev != nil && prev.Since != 0 {
		since = prev.Since
	}
	var pl *int64
	if pipeline != 0 {
		pl = int64Ptr(pipeline)
	} else if prev != nil && prev.Pipeline != nil {
		pl = int64Ptr(*prev.Pipeline)
	} else if task.Pipeline != nil {
		pl = int64Ptr(*task.Pipeline)
	}
	var shaCopy *string
	if task.HeadSHA != nil {
		shaCopy = strPtr(*task.HeadSHA)
	}
	task.SecurityWait = &store.SecurityWait{
		Blocker:  blockerPR,
		Phase:    phase,
		Since:    since,
		Pipeline: pl,
		SHA:      shaCopy,
	}
	if failure != nil {
		task.PendingFailure = store.NullableFromPtr(failure)
	}
	if first {
		a.S.Event(task, store.HistoryEvent{
			Event:   "security-wait",
			Blocker: int64Ptr(blockerPR),
			Phase:   phase,
		})
	}
	_ = a.S.Save()
	pv := task.Preview
	repo := task.Repo
	pr := task.PR
	a.S.Mu.Unlock()

	if pv != nil && pv.State == store.PreviewStateActive {
		pid := pv.ID
		if err := a.releasePreview(task, pv, fmt.Sprintf("cleanup(preview): %s (en attente du correctif de sécurité #%d)", pid, blockerPR), "preview-removed"); err != nil {
			logf("nettoyage en attente du correctif de sécurité %s : %v", pid, err)
		}
	}
	if first {
		what := "Elle a passé ses contrôles ; sa fusion attendra."
		if phase == "reparation" {
			what = "Ses tests ont échoué ; la réparation par l'IA attendra."
		}
		body := fmt.Sprintf("**MCA : en attente du correctif de sécurité #%d.** La sécurité d'abord : une PR de sécurité passe avant toutes les autres PR du projet. %s Dès que la PR #%d sera fusionnée, cette PR sera remise à jour sur `main` et revérifiée automatiquement. Rien à faire.", blockerPR, what, blockerPR)
		if err := a.comment(repo, pr, body); err != nil {
			logf("commentaire d'attente du correctif de sécurité impossible : %v", err)
		}
	}
}

func (a *App) resumeSecurityWaits() {
	if a.platformPaused() {
		return
	}
	for _, task := range a.tasksSnapshot() {
		if task.State != store.TaskStateAwaitingSecurity {
			continue
		}
		if err := a.resumeSecurityWait(task); err != nil {
			logf("reprise après le correctif de sécurité %s#%d : %v", task.Repo, task.PR, err)
		}
	}
}

func (a *App) resumeSecurityWait(task *store.Task) error {
	a.S.Mu.Lock()
	w := task.SecurityWait
	a.S.Mu.Unlock()
	blocker := a.securityBlocker(task)
	if blocker != nil {
		if w == nil || blocker.PR != w.Blocker {
			phase := "fusion"
			if w != nil && w.Phase != "" {
				phase = w.Phase
			}
			a.waitForSecurity(task, blocker, phase, nil, 0)
		}
		return nil
	}
	repo := task.Repo
	pr := task.PR
	proj := a.projectByRepo(repo)
	if proj == nil {
		return nil
	}
	prObj, st, err := fjDecode[ForgejoPR](a, "GET", fmt.Sprintf("/repos/%s/pulls/%d", repo, pr), nil, false, nil, nil)
	if err != nil {
		return err
	}
	if st == 404 || (st == 200 && prObj.State != "open") {
		a.S.Mu.Lock()
		task.State = store.TaskStateObsolete
		task.PRClosed = boolPtr(true)
		task.SecurityWait = nil
		a.S.Event(task, store.HistoryEvent{
			Event:   "security-wait-end",
			Outcome: "PR fermée pendant l'attente",
		})
		_ = a.S.Save()
		a.S.Mu.Unlock()
		return nil
	}
	if st != 200 {
		return nil
	}
	headSHA := prObj.HeadSHA()
	a.S.Mu.Lock()
	task.SecurityWait = nil
	var blockerPtr *int64
	if w != nil && w.Blocker != 0 {
		blockerPtr = int64Ptr(w.Blocker)
	}
	a.S.Event(task, store.HistoryEvent{
		Event:   "security-wait-end",
		Blocker: blockerPtr,
	})
	if headSHA != task.HeadSHAStr() {
		task.State = store.TaskStateAwaitingCI
		_ = a.S.Save()
		a.S.Mu.Unlock()
		return nil
	}
	_ = a.S.Save()
	a.S.Mu.Unlock()

	mainSHA, err := a.branchHead(repo, proj.DefaultBranch)
	if err != nil {
		return err
	}
	if prObj.MergeBase != mainSHA {
		ust, _, err := a.fj("POST", fmt.Sprintf("/repos/%s/pulls/%d/update", repo, pr), nil, false, url.Values{"style": {"rebase"}}, nil)
		if err != nil {
			return err
		}
		a.S.Mu.Lock()
		task.State = store.TaskStateRebased
		a.S.Event(task, store.HistoryEvent{
			Event:  "rebased",
			Status: int64Ptr(int64(ust)),
			Main:   core.SliceRunes(mainSHA, 12),
			Why:    "fin de l'attente du correctif de sécurité",
		})
		_ = a.S.Save()
		actor := task.Actor
		a.S.Mu.Unlock()
		if ust != 200 && ust != 204 {
			if actor == core.PolicyActorRenovate {
				a.awaitRebase(task, fmt.Sprintf("mise à jour de la branche impossible (%d)", ust))
			} else {
				a.escalate(task, fmt.Sprintf("mise à jour de la branche impossible (%d) après la fusion du correctif de sécurité", ust), "", false)
			}
		}
		return nil
	}
	if w != nil && w.Phase == "reparation" {
		a.startRepair(task, retryFailure(task))
		return nil
	}
	a.S.Mu.Lock()
	task.State = store.TaskStateAwaitingCI
	pl := task.PipelineNum()
	if w != nil && w.Pipeline != nil && *w.Pipeline != 0 {
		pl = *w.Pipeline
	}
	expHead := task.HeadSHA
	expPL := task.Pipeline
	_ = a.S.Save()
	a.S.Mu.Unlock()
	if _, err := a.restartPipeline(repo, pl); err != nil {
		a.restartFailed(task, pl, err, expHead, expPL)
	}
	return nil
}

// ---------------------------------------------------------------------------------------------- Fusion et promotion (C-051, C-052, C-141)

func (a *App) trimMergedShasLocked() {
	a.S.Data.MergedSHAs.Trim(mergedShasMax)
}

func (a *App) retractMergedSha(sha string, announced bool) {
	if !announced {
		return
	}
	a.S.Mu.Lock()
	defer a.S.Mu.Unlock()
	a.S.Data.MergedSHAs.Delete(sha)
	_ = a.S.Save()
}

func (a *App) recordMerge(task *store.Task, proj *core.Project, sha, beforeMain string) {
	repo := task.Repo
	pr := task.PR
	projName := proj.Name
	a.S.Mu.Lock()
	defer a.S.Mu.Unlock()
	var prevPtr *string
	if beforeMain != "" {
		prevPtr = strPtr(beforeMain)
	}
	task.Merge = &store.MergeInfo{
		SHA:          sha,
		PreviousMain: prevPtr,
		T:            store.Timestamp(time.Now().Unix()),
	}
	task.State = store.TaskStateMerged
	task.MergeAccepted = nil
	a.S.Data.EnsureMergedSHAs().Set(sha, store.TaskKey(repo, pr))
	a.trimMergedShasLocked()
	results := task.EnsureResults()
	if results.Security != nil && results.Security.Found.Valid {
		if a.S.Data.VulnBaseline == nil {
			a.S.Data.VulnBaseline = map[string]store.VulnBaselineEntry{}
		}
		a.S.Data.VulnBaseline[projName] = store.NewVulnBaselineEntry(results.Security.Found.Value)
	}
	if results.Quality != nil {
		switch results.Quality.Verdict {
		case "degraded":
			if a.S.Data.QualityDebt == nil {
				a.S.Data.QualityDebt = map[string]*store.QualityDebt{}
			}
			issues := results.Quality.Issues
			if issues == nil {
				issues = []store.QualityIssue{}
			}
			a.S.Data.QualityDebt[projName] = &store.QualityDebt{
				PR:     pr,
				Issues: issues,
				T:      store.Timestamp(time.Now().Unix()),
			}
		case "pass":
			if a.S.Data.QualityDebt == nil {
				a.S.Data.QualityDebt = map[string]*store.QualityDebt{}
			}
			delete(a.S.Data.QualityDebt, projName)
		}
	}
	a.S.Event(task, store.HistoryEvent{Event: "merged", SHA: core.SliceRunes(sha, 12)})
	_ = a.S.Save()
}

func (a *App) schedulePromotionRetry(task *store.Task, exc error) {
	a.S.Mu.Lock()
	prior := task.PromotionRetry
	var prevN int64
	if prior != nil {
		prevN = prior.N
	}
	n := int(prevN) + 1
	pstate := store.PromotionStateNone
	if task.Promotion != nil {
		pstate = task.Promotion.State
	}
	stage := "écriture"
	switch pstate {
	case store.PromotionStateWaiting:
		stage = "vérification"
	case store.PromotionStateRollingBack:
		stage = "retour arrière"
	case store.PromotionStateNone, store.PromotionStateCommitting,
		store.PromotionStateDone, store.PromotionStateRolledBack, store.PromotionStateCovered:
	}
	now := time.Now().Unix()
	since := store.Timestamp(now)
	if prior != nil && prior.Since != 0 {
		since = prior.Since
	}
	delay := int64(a.promotionRetryDelay(n))
	task.PromotionRetry = &store.PromotionRetry{
		N:      int64(n),
		Since:  since,
		At:     float64(now + delay),
		Reason: fmt.Sprintf("%s: %s", pyErrType(exc), core.SliceRunes(exc.Error(), 160)),
		Stage:  stage,
	}

	updatedLast := false
	if n > 1 && len(task.History) > 0 {
		last := &task.History[len(task.History)-1]
		if last.Event == "promotion-retry" {
			last.T = store.Timestamp(now)
			last.Attempt = int64Ptr(int64(n))
			last.NextIn = int64Ptr(delay)
			last.Stage = stage
			updatedLast = true
		}
	}
	if !updatedLast {
		a.S.Event(task, store.HistoryEvent{
			Event:   "promotion-retry",
			Attempt: int64Ptr(int64(n)),
			NextIn:  int64Ptr(delay),
			Stage:   stage,
		})
	}
	_ = a.S.Save()
	repo := task.Repo
	pr := task.PR
	a.S.Mu.Unlock()

	if n == 1 {
		msg := fmt.Sprintf("**MCA : PR fusionnée, mise en production en attente.**\n\nLa nouvelle version n'a pas encore pu partir en production (étape : %s). Nouvel essai automatique dans %d min, puis à intervalles croissants (10 min au plus), jusqu'à réussir. Rien à faire ; le décalage est signalé dans l'issue « MCA — dette de sécurité ».", stage, a.promotionRetryDelay(1)/60)
		if err := a.comment(repo, pr, msg); err != nil {
			logf("commentaire « mise en production en attente » impossible : %v", err)
		}
	}
}

func (a *App) newerPromoted(task *store.Task) *store.Task {
	var mine store.Timestamp
	if task.Merge != nil {
		mine = task.Merge.T
	}
	repo := task.Repo
	pr := task.PR
	a.S.Mu.Lock()
	defer a.S.Mu.Unlock()
	for _, t := range a.tasksOf(repo) {
		if t.PR != pr && t.State == store.TaskStatePromoted && t.Merge != nil && t.Merge.T > mine {
			return t
		}
	}
	return nil
}

func (a *App) promoteUnlessCovered(task *store.Task, proj *core.Project) error {
	if newer := a.newerPromoted(task); newer != nil {
		a.S.Mu.Lock()
		task.State = store.TaskStatePromoted
		var p *store.Promotion
		if task.Promotion != nil {
			p, _ = store.CloneJSON(task.Promotion)
		}
		if p == nil {
			p = &store.Promotion{}
		}
		p.State = store.PromotionStateCovered
		p.By = int64Ptr(newer.PR)
		task.Promotion = p
		task.PromotionRetry = nil
		a.S.Event(task, store.HistoryEvent{
			Event: "promotion-covered",
			By:    int64Ptr(newer.PR),
		})
		_ = a.S.Save()
		a.S.Mu.Unlock()
		return nil
	}
	return a.promote(task, proj)
}

func (a *App) claimFlightLocked(key string) bool {
	if a.inFlight[key] {
		return false
	}
	a.inFlight[key] = true
	return true
}

func (a *App) claimFlight(key string) bool {
	a.S.Mu.Lock()
	defer a.S.Mu.Unlock()
	return a.claimFlightLocked(key)
}

func (a *App) repromote(task *store.Task, proj *core.Project) {
	a.S.Mu.Lock()
	task.State = store.TaskStateMerged
	task.Promotion = nil
	a.S.Event(task, store.HistoryEvent{
		Event:  "re-promotion",
		Reason: "reprise du projet par l'administrateur",
	})
	_ = a.S.Save()
	a.S.Mu.Unlock()
	if err := a.promote(task, proj); err != nil {
		logf("re-promotion : %v", err)
		a.schedulePromotionRetry(task, err)
	}
}

func (a *App) startFlight(task *store.Task, fn func(*store.Task)) {
	key := store.TaskKey(task.Repo, task.PR)
	go func() {
		defer func() {
			if rec := recover(); rec != nil {
				logf("panique dans fil %s : %v", key, rec)
			}
			a.S.Mu.Lock()
			delete(a.inFlight, key)
			a.S.Mu.Unlock()
		}()
		fn(task)
	}()
}

func (a *App) resumeStuck(task *store.Task, proj *core.Project) {
	repo := task.Repo
	sha := task.ValidatedSHA
	err := func() error {
		switch task.State {
		case store.TaskStateValidated:
			mark := task.MergeAccepted
			sameMark := sha != "" && mark != nil && mark.SHA == sha
			var headIsSha bool
			if !sameMark {
				bh, err := a.branchHead(repo, proj.DefaultBranch)
				if err != nil {
					return err
				}
				headIsSha = bh == sha
			}
			if sameMark || headIsSha {
				prevMain := ""
				if mark != nil {
					prevMain = strVal(mark.PreviousMain)
				} else if task.Merge != nil {
					prevMain = strVal(task.Merge.PreviousMain)
				}
				a.recordMerge(task, proj, sha, prevMain)
				if err := a.syncDebtIssue(proj); err != nil {
					logf("issue de dette de sécurité de %s : %v", proj.Name, err)
				}
				return a.promoteUnlessCovered(task, proj)
			}
			if blocker := a.securityBlocker(task); blocker != nil {
				a.waitForSecurity(task, blocker, "fusion", nil, 0)
				return nil
			}
			a.mergeAndPromote(task, proj)
			return nil

		case store.TaskStateMerged:
			promo := task.Promotion
			pstate := store.PromotionStateNone
			if promo != nil {
				pstate = promo.State
			}
			switch pstate {
			case store.PromotionStateRollingBack:
				reason := promo.Reason
				if reason == "" {
					reason = "retour arrière repris"
				}
				return a.rollback(task, proj, promo.PreviousDigest.OrZero(), reason)
			case store.PromotionStateNone, store.PromotionStateCommitting:
				return a.promoteUnlessCovered(task, proj)
			case store.PromotionStateWaiting, store.PromotionStateDone,
				store.PromotionStateRolledBack, store.PromotionStateCovered:
				return a.finishPromotion(task, proj, promo.Revision, promo.Digest, promo.PreviousDigest.OrZero())
			}

		case store.TaskStateNew, store.TaskStateValidating, store.TaskStateAwaitingCI,
			store.TaskStateRetrying, store.TaskStateFixing, store.TaskStateQueuedFix,
			store.TaskStateRetryFix, store.TaskStateRebased, store.TaskStateAwaitingRebase,
			store.TaskStateAwaitingSecurity, store.TaskStatePromoted,
			store.TaskStateRolledBack, store.TaskStateEscalated, store.TaskStateObsolete:
		}
		return nil
	}()
	if err != nil {
		logf("reprise de fusion/promotion : %v", err)
		a.S.Mu.Lock()
		merged := task.MergeAccepted != nil || task.State == store.TaskStateMerged
		a.S.Mu.Unlock()
		if merged {
			a.schedulePromotionRetry(task, err)
		} else {
			a.escalate(task, fmt.Sprintf("erreur pendant la reprise de fusion/promotion : %v", err), "", false)
		}
	}
}

func (a *App) reconcileMerges(task *store.Task) {
	switch task.State {
	case store.TaskStateValidated, store.TaskStateMerged:
	case store.TaskStateNew, store.TaskStateValidating, store.TaskStateAwaitingCI,
		store.TaskStateRetrying, store.TaskStateFixing, store.TaskStateQueuedFix,
		store.TaskStateRetryFix, store.TaskStateRebased, store.TaskStateAwaitingRebase,
		store.TaskStateAwaitingSecurity, store.TaskStatePromoted,
		store.TaskStateRolledBack, store.TaskStateEscalated, store.TaskStateObsolete:
		return
	}
	proj := a.projectByRepo(task.Repo)
	if proj == nil || !a.enabled(proj) {
		return
	}
	projName := proj.Name
	pstate := store.PromotionStateNone
	if task.Promotion != nil {
		pstate = task.Promotion.State
	}
	// Jalon 5 (C-141) : rolling-back contourne halted et utilise promotion_retry.
	rollingBack := pstate == store.PromotionStateRollingBack
	if !rollingBack {
		a.S.Mu.Lock()
		halted := a.S.Data.Halted[projName].IsHalted()
		a.S.Mu.Unlock()
		if halted {
			return
		}
	}
	if task.PromotionRetry != nil && task.PromotionRetry.At > nowF() {
		return
	}
	// Jalon 2 (C-141) : merge_accepted contourne auto_merge:false et platform_pause.
	mergeAccepted := task.MergeAccepted != nil
	if task.State == store.TaskStateValidated && !mergeAccepted && !proj.AutoMerge() {
		return
	}
	if task.State == store.TaskStateValidated && !mergeAccepted && a.platformPaused() {
		return
	}
	if task.State == store.TaskStateMerged {
		switch pstate {
		case store.PromotionStateNone, store.PromotionStateCommitting:
			// Jalon 4 (C-141) : waiting continue même en pause ; none/committing attendent la fin de pause.
			if a.platformPaused() {
				return
			}
		case store.PromotionStateWaiting, store.PromotionStateRollingBack:
		case store.PromotionStateDone, store.PromotionStateRolledBack, store.PromotionStateCovered:
			return
		}
	}
	key := store.TaskKey(task.Repo, task.PR)
	if a.claimFlight(key) {
		a.startFlight(task, func(t *store.Task) { a.resumeStuck(t, proj) })
	}
}

func (a *App) mergeAndPromote(task *store.Task, proj *core.Project) {
	repo := task.Repo
	pr := task.PR
	sha := task.ValidatedSHA
	announced := false
	accepted := false
	err := func() error {
		beforeMain, err := a.branchHead(repo, proj.DefaultBranch)
		if err != nil {
			return err
		}
		// Jalon 1 (C-141) : merged_shas persisté AVANT POST /merge (retiré en cas d'échec).
		a.S.Mu.Lock()
		if !func() bool { _, ok := a.S.Data.MergedSHAs.Get(sha); return ok }() {
			announced = true
			a.S.Data.EnsureMergedSHAs().Set(sha, store.TaskKey(repo, pr))
		}
		a.trimMergedShasLocked()
		_ = a.S.Save()
		a.S.Mu.Unlock()

		if beforeMain == sha {
			a.retractMergedSha(sha, announced)
			a.S.Mu.Lock()
			task.State = store.TaskStateObsolete
			a.S.Event(task, store.HistoryEvent{Event: "closed-empty", Main: core.SliceRunes(beforeMain, 12)})
			_ = a.S.Save()
			a.S.Mu.Unlock()
			_ = a.comment(repo, pr, "**MCA : PR fermée sans fusion.** Son contenu est déjà dans `main` (aucun commit à intégrer) : rien à déployer.")
			_, _, _ = a.fj("PATCH", fmt.Sprintf("/repos/%s/pulls/%d", repo, pr), []int{200, 201}, true, nil, ForgejoPRStatePatch{State: "closed"})
			logf("%s#%d fermée : déjà intégrée dans main", repo, pr)
			return nil
		}
		if blocker := a.securityBlocker(task); blocker != nil {
			a.retractMergedSha(sha, announced)
			a.waitForSecurity(task, blocker, "fusion", nil, task.PipelineNum())
			return nil
		}
		prObj, err := a.getPR(repo, pr)
		if err != nil {
			return err
		}
		mergeOpts := ForgejoMergeRequest{
			Do:                     "fast-forward-only",
			HeadCommitID:           sha,
			ForceMerge:             false,
			DeleteBranchAfterMerge: strings.HasPrefix(prObj.HeadRef(), "renovate/"),
		}
		var st int
		var raw []byte
		for attempt := 1; attempt <= a.Cfg.MergeRetries; attempt++ {
			st, raw, err = a.fj("POST", fmt.Sprintf("/repos/%s/pulls/%d/merge", repo, pr), nil, false, nil, mergeOpts)
			if err != nil {
				return err
			}
			if st == 200 || st == 204 || !mergeTransientCodes[st] || attempt == a.Cfg.MergeRetries {
				break
			}
			a.S.Mu.Lock()
			a.S.Event(task, store.HistoryEvent{
				Event:   "merge-retry",
				Status:  int64Ptr(int64(st)),
				Attempt: int64Ptr(int64(attempt)),
			})
			_ = a.S.Save()
			a.S.Mu.Unlock()
			time.Sleep(time.Duration(a.infraRetryDelay(attempt)) * time.Second)
		}
		if st != 200 && st != 204 {
			a.retractMergedSha(sha, announced)
			a.S.Mu.Lock()
			a.S.Event(task, store.HistoryEvent{
				Event:  "merge-refused",
				Status: int64Ptr(int64(st)),
				Body:   core.SliceRunes(string(raw), 200),
			})
			_ = a.S.Save()
			a.S.Mu.Unlock()
			a.escalate(task, fmt.Sprintf("fusion refusée par Forgejo (%d) : %s", st, core.SliceRunes(string(raw), 150)), "", false)
			return nil
		}
		// Jalon 2 (C-141) : merge_accepted persisté dès que Forgejo accepte la fusion.
		accepted = true
		a.S.Mu.Lock()
		task.MergeAccepted = &store.MergeAccepted{
			SHA:          sha,
			PreviousMain: strPtr(beforeMain),
			T:            store.Timestamp(time.Now().Unix()),
		}
		_ = a.S.Save()
		a.S.Mu.Unlock()

		after, err := a.branchHead(repo, proj.DefaultBranch)
		if err != nil {
			return err
		}
		if after != sha {
			a.retractMergedSha(sha, announced)
			a.S.Mu.Lock()
			task.MergeAccepted = nil
			_ = a.S.Save()
			a.S.Mu.Unlock()
			a.escalate(task, fmt.Sprintf("après fusion, main (%s) ≠ SHA validé (%s)", core.SliceRunes(after, 12), core.SliceRunes(sha, 12)), "", true)
			return nil
		}
		a.recordMerge(task, proj, sha, beforeMain)
		if err := a.syncDebtIssue(proj); err != nil {
			logf("issue de dette de sécurité de %s : %v", proj.Name, err)
		}
		return a.promote(task, proj)
	}()
	if err != nil {
		logf("merge/promotion : %v", err)
		if accepted {
			a.schedulePromotionRetry(task, err)
			return
		}
		a.retractMergedSha(sha, announced)
		a.escalate(task, fmt.Sprintf("erreur pendant fusion/promotion : %v", err), "", false)
	}
}

func prodPath(proj *core.Project) string {
	return proj.GitOps.Production + "/kustomization.yaml"
}

func (a *App) promote(task *store.Task, proj *core.Project) error {
	digest := task.DigestStr()
	pr := task.PR
	sha := ""
	if task.Merge != nil {
		sha = task.Merge.SHA
	}
	path := prodPath(proj)
	rawText, _, err := a.gitopsRead(path)
	if err != nil {
		return err
	}
	if strings.TrimSpace(rawText) == "" {
		rawText = "{}"
	}
	current, err := core.ParseKustomizationYAML([]byte(rawText))
	if err != nil {
		return err
	}
	// Jalon 3 (C-141) : promotion.state = committing persisté avec previous_digest avant gitopsCommit.
	var previous store.Nullable[string]
	if task.Promotion != nil && task.Promotion.State == store.PromotionStateCommitting {
		previous = task.Promotion.PreviousDigest
	} else {
		if len(current.Images) > 0 && current.Images[0].Digest != "" {
			previous = store.Some(current.Images[0].Digest)
		} else {
			previous = store.Null[string]()
		}
		a.S.Mu.Lock()
		task.Promotion = &store.Promotion{
			Digest:         digest,
			PreviousDigest: previous,
			State:          store.PromotionStateCommitting,
			T:              store.Timestamp(time.Now().Unix()),
		}
		_ = a.S.Save()
		a.S.Mu.Unlock()
	}
	newKust := core.ApplyProductionDigest(current, proj.Image, digest, 1)
	pvID := ""
	if task.Preview != nil {
		pvID = task.Preview.ID
	}
	msg := fmt.Sprintf("promote(%s): PR #%d @ %s digest %s\n\nValidation: mca/validated sur %s\nPreproduction: %s",
		proj.Name, pr, core.SliceRunes(sha, 12), digest, sha, pvID)
	rev, err := a.gitopsCommit(map[string]string{path: core.ToYAML(newKust) + "\n"}, nil, msg)
	if err != nil {
		return err
	}
	// Jalon 4 (C-141) : promotion.state = waiting persisté dès le commit GitOps.
	a.S.Mu.Lock()
	task.Promotion = &store.Promotion{
		Revision:       rev,
		Digest:         digest,
		PreviousDigest: previous,
		State:          store.PromotionStateWaiting,
		T:              store.Timestamp(time.Now().Unix()),
	}
	a.S.Event(task, store.HistoryEvent{
		Event:    "promoted-commit",
		Revision: core.SliceRunes(rev, 12),
		Digest:   core.SliceRunes(digest, 19),
	})
	_ = a.S.Save()
	a.S.Mu.Unlock()
	return a.finishPromotion(task, proj, rev, digest, previous.OrZero())
}

func (a *App) finishPromotion(task *store.Task, proj *core.Project, rev, digest, previous string) error {
	ok, detail, err := a.waitProduction(proj, rev, digest)
	if err != nil {
		return err
	}
	if ok {
		a.S.Mu.Lock()
		if task.Promotion == nil {
			task.Promotion = &store.Promotion{}
		}
		task.Promotion.State = store.PromotionStateDone
		task.State = store.TaskStatePromoted
		task.PromotionRetry = nil
		a.S.Event(task, store.HistoryEvent{Event: "promoted", Detail: detail})
		_ = a.S.Save()
		pv := task.Preview
		a.S.Mu.Unlock()
		if pv != nil && pv.State == store.PreviewStateActive {
			pid := pv.ID
			if rerr := a.releasePreview(task, pv, fmt.Sprintf("cleanup(preview): %s (promotion réussie)", pid), "preview-removed"); rerr != nil {
				logf("nettoyage après promotion %s : %v", pid, rerr)
			}
		}
		return nil
	}
	return a.rollback(task, proj, previous, detail)
}

func (a *App) waitProduction(proj *core.Project, revision, digest string) (bool, string, error) {
	appName := "prod-" + proj.Name
	ns := proj.GitOps.ProductionNamespace
	workload := proj.GitOps.Workload
	port := proj.Runtime.Port
	healthPath := proj.Runtime.HealthPath
	deadline := nowF() + float64(a.readinessTimeout(proj))
	why := "délai dépassé"
	for nowF() < deadline {
		a.argoRefresh(appName)
		app, err := a.argoApp(appName)
		if err != nil {
			return false, "", err
		}
		ok, w := a.appSyncedAt(app, revision)
		why = w
		if ok {
			st, detail := a.deploymentState(ns, workload, digest, true)
			switch st {
			case "ready":
				u := fmt.Sprintf("http://%s.%s.svc.cluster.local:%d%s", workload, ns, port, healthPath)
				resp, rerr := a.http.Get(u)
				if rerr != nil {
					why = fmt.Sprintf("smoke test injoignable : %v", rerr)
				} else {
					_ = resp.Body.Close()
					if resp.StatusCode == 200 {
						return true, fmt.Sprintf("%s ; smoke test %s = 200", detail, u), nil
					}
					why = fmt.Sprintf("smoke test %d", resp.StatusCode)
				}
			case "crash", "mismatch":
				return false, detail, nil
			default:
				why = detail
			}
		}
		time.Sleep(10 * time.Second)
	}
	return false, why, nil
}

func (a *App) rollback(task *store.Task, proj *core.Project, previous, reason string) error {
	projName := proj.Name
	pr := task.PR
	a.S.Mu.Lock()
	a.S.Data.EnsureHalted()[projName] = store.NewHaltedEntry(fmt.Sprintf("échec de promotion PR #%d : %s", pr, reason))
	if task.Promotion == nil {
		task.Promotion = &store.Promotion{}
	}
	first := task.Promotion.State != store.PromotionStateRollingBack
	task.Promotion.State = store.PromotionStateRollingBack
	task.Promotion.Reason = reason
	if first {
		a.S.Event(task, store.HistoryEvent{Event: "rolling-back", Reason: core.SliceRunes(reason, 200)})
	}
	_ = a.S.Save()
	a.S.Mu.Unlock()

	path := prodPath(proj)
	rawText, _, err := a.gitopsRead(path)
	if err != nil {
		return err
	}
	if strings.TrimSpace(rawText) == "" {
		rawText = "{}"
	}
	current, err := core.ParseKustomizationYAML([]byte(rawText))
	if err != nil {
		return err
	}
	var restored *core.Kustomization
	if previous != "" {
		restored = core.ApplyProductionDigest(current, proj.Image, previous, 1)
	} else {
		restored = core.ApplyProductionDigest(current, proj.Image, task.DigestStr(), 0)
	}
	msg := fmt.Sprintf("rollback(%s): échec de promotion PR #%d (%s)", projName, pr, core.SliceRunes(reason, 80))
	rev, err := a.gitopsCommit(map[string]string{path: core.ToYAML(restored) + "\n"}, nil, msg)
	if err != nil {
		return err
	}
	toStr := previous
	if toStr == "" {
		toStr = "replicas=0"
	}
	a.S.Mu.Lock()
	if task.Promotion == nil {
		task.Promotion = &store.Promotion{}
	}
	task.Promotion.State = store.PromotionStateRolledBack
	task.Promotion.RollbackRevision = rev
	task.Promotion.Reason = reason
	task.State = store.TaskStateRolledBack
	task.PromotionRetry = nil
	a.S.Event(task, store.HistoryEvent{
		Event:    "rolled-back",
		Revision: core.SliceRunes(rev, 12),
		To:       core.SliceRunes(toStr, 19),
	})
	_ = a.S.Save()
	pv := task.Preview
	repo := task.Repo
	a.S.Mu.Unlock()

	if pv != nil && pv.State == store.PreviewStateActive {
		pid := pv.ID
		if rerr := a.releasePreview(task, pv, fmt.Sprintf("cleanup(preview): %s (rollback en production)", pid), "preview-removed"); rerr != nil {
			logf("nettoyage après rollback %s : %v", pid, rerr)
		}
	}
	_ = a.comment(repo, pr, fmt.Sprintf("**MCA : la promotion a échoué et un rollback GitOps a été committé.**\n\nCause : %s\n\nLes promotions automatiques du projet sont arrêtées.", reason))
	return nil
}

// ---------------------------------------------------------------------------------------------- Dette de sécurité

func (a *App) renovateAlertLine() string {
	a.S.Mu.Lock()
	var r *store.RenovateState
	if a.S.Data.Renovate != nil {
		r, _ = store.CloneJSON(a.S.Data.Renovate)
	}
	a.S.Mu.Unlock()
	if r == nil || !r.Alert.Valid || !r.Alert.Value {
		return ""
	}
	if r.LastStatus == "degraded" {
		return fmt.Sprintf("Renovate : %s. Aucune mise à jour de sécurité n'est proposée tant que cela dure.", r.Detail)
	}
	if r.LastStatus == "stale-db" {
		return fmt.Sprintf("Renovate : %s. Les failles publiées depuis ne lui sont pas connues : leurs correctifs ne sont pas proposés tant que la base n'est pas renouvelée (accès de la plateforme à github.com).", r.Detail)
	}
	ago := "depuis le démarrage du contrôleur"
	if r.LastSuccess.Valid && r.LastSuccess.Value != 0 {
		m := int(math.Floor((nowF() - float64(r.LastSuccess.Value)) / 60))
		if m < 0 {
			m = 0
		}
		ago = fmt.Sprintf("depuis %d min", m)
	}
	threshold := "None"
	if r.WindowMinutes.Valid {
		threshold = strconv.FormatInt(r.WindowMinutes.Value, 10)
	}
	return fmt.Sprintf("Renovate : aucun passage réussi %s (seuil %s min) — %s. Aucune mise à jour de sécurité n'est proposée tant que cela dure.", ago, threshold, r.Detail)
}

func (a *App) renderLockRefreshLines(rec *store.LockRefresh) []string {
	if rec == nil {
		return nil
	}
	fixDesc := func(f store.LockRefreshSummary) string {
		return fmt.Sprintf("%s %s → %s (%s)", f.Package, f.Version, f.Target, f.ID)
	}
	var lines []string
	if len(rec.Reachable) > 0 {
		parts := make([]string, len(rec.Reachable))
		for i, f := range rec.Reachable {
			parts[i] = fixDesc(f)
		}
		what := strings.Join(parts, ", ")
		switch {
		case rec.PR.Valid && rec.PR.Value != 0:
			lines = append(lines, fmt.Sprintf("- PR de sécurité #%d (mise à jour du fichier de verrouillage, étiquetée `security`, prioritaire) : corrige %s.", rec.PR.Value, what))
		case a.platformPaused():
			lines = append(lines, fmt.Sprintf("- À corriger : %s. Plateforme en pause : la mise à jour du fichier de verrouillage sera demandée à Renovate à la reprise.", what))
		case rec.Blocked.Valid && rec.Blocked.Value != "":
			lines = append(lines, fmt.Sprintf("- À corriger : %s. Demande de mise à jour du fichier de verrouillage en attente : %s.", what, rec.Blocked.Value))
		case rec.Requested != nil && *rec.Requested != 0:
			ts := time.Unix(rec.Requested.Int64(), 0).UTC().Format("2006-01-02 15:04")
			lines = append(lines, fmt.Sprintf("- Mise à jour du fichier de verrouillage demandée à Renovate le %s UTC pour corriger %s : la PR de sécurité arrive en quelques minutes.", ts, what))
		default:
			lines = append(lines, fmt.Sprintf("- À corriger : %s ; la mise à jour du fichier de verrouillage est demandée à Renovate au prochain tour.", what))
		}
	}
	for _, f := range rec.Manual {
		target := ""
		if f.Target != "" {
			target = ", corrigée en " + f.Target
		}
		lines = append(lines, fmt.Sprintf("- **À monter à la main** : %s %s (%s%s) : %s. Régénérer le fichier de verrouillage ne suffit pas : monter la bibliothèque qui l'embarque.", f.Package, f.Version, f.ID, target, f.Why))
	}
	if len(lines) == 0 {
		return nil
	}
	return append([]string{"", "## Bibliothèques indirectes (corrigées par la mise à jour du fichier de verrouillage)", ""}, lines...)
}

func formatQualityIssueLine(qi store.QualityIssue) string {
	pyStr := func(p *string) string {
		if p == nil {
			return "None"
		}
		return *p
	}
	pyInt := func(p *int) string {
		if p == nil {
			return "None"
		}
		return strconv.Itoa(*p)
	}
	return fmt.Sprintf("- `%s:%s` %s (%s) : %s", pyStr(qi.File), pyInt(qi.Line), pyStr(qi.Rule), pyStr(qi.Severity), pyStr(qi.Message))
}

func (a *App) syncDebtIssue(proj *core.Project) error {
	projName := proj.Name
	repo := proj.Repo
	now := nowF()
	a.S.Mu.Lock()
	vb := a.S.Data.VulnBaseline[projName]
	ve := a.S.Data.VulnExcepted[projName]
	if vb.IsLegacy() || ve.IsLegacy() {
		a.S.Mu.Unlock()
		return fmt.Errorf("dette de sécurité %s : format hérité non tabulaire", projName)
	}
	vulns := append([]core.OSVFinding(nil), vb.Findings...)
	excepted := append([]core.OSVExceptedFinding(nil), ve.Findings...)
	overdue := a.overdueFixableList(proj)
	firstSeen := map[string]store.Timestamp{}
	for k, v := range a.S.Data.VulnFirstSeen[projName] {
		firstSeen[k] = v
	}
	var quality *store.QualityDebt
	if qd := a.S.Data.QualityDebt[projName]; qd != nil {
		quality, _ = store.CloneJSON(qd)
	}
	var lockRef *store.LockRefresh
	if lr := a.S.Data.LockRefresh[projName]; lr != nil {
		lockRef, _ = store.CloneJSON(lr)
	}
	type waitingItem struct {
		pr     int64
		since  float64
		reason string
		task   *store.Task
	}
	var waiting []waitingItem
	for _, t := range a.waitingSecurityTasks(proj) {
		since := now
		for i := len(t.History) - 1; i >= 0; i-- {
			if t.History[i].Event == "escalated" {
				since = float64(t.History[i].T)
				break
			}
		}
		waiting = append(waiting, waitingItem{
			pr:     t.PR,
			since:  since,
			reason: core.SliceRunes(t.StopReasonStr(), 200),
			task:   t,
		})
	}
	lost := a.undeployedTask(proj)
	var lostSince float64
	var lostReason, lostCause, lostStage string
	var lostNext float64
	if lost != nil {
		lostSince = now
		if lost.Merge != nil && lost.Merge.T != 0 {
			lostSince = float64(lost.Merge.T)
		}
		if lost.Promotion != nil {
			lostReason = core.SliceRunes(lost.Promotion.Reason, 200)
		}
		lostCause = undeployedCause(lost)
		if lost.PromotionRetry != nil {
			lostStage = lost.PromotionRetry.Stage
			lostNext = lost.PromotionRetry.At
		}
	}
	if a.S.Data.DebtIssue == nil {
		a.S.Data.DebtIssue = map[string]*store.DebtIssue{}
	}
	var rec *store.DebtIssue
	if d := a.S.Data.DebtIssue[projName]; d != nil {
		rec, _ = store.CloneJSON(d)
	}
	var scan *store.SecurityScan
	if sc := a.S.Data.SecurityScan[projName]; sc != nil {
		scan, _ = store.CloneJSON(sc)
	}
	a.S.Mu.Unlock()

	var qIssues []store.QualityIssue
	if quality != nil {
		qIssues = quality.Issues
	}
	ra := a.renovateAlertLine()
	empty := len(vulns) == 0 && len(excepted) == 0 && len(qIssues) == 0 && len(waiting) == 0 && lost == nil && ra == ""

	var lines []string
	lines = append(lines, fmt.Sprintf("Dette de sécurité du projet **%s**, tenue à jour automatiquement par MCA.", projName), "",
		fmt.Sprintf("## Dépendances : %d faille(s) connue(s) dans le code en production", len(vulns)))
	if len(vulns) == 0 {
		lines = append(lines, "", "Aucune faille connue.")
	} else {
		lines = append(lines, "", "| Faille | Paquet | Version | Version corrigée | Connue depuis |", "|---|---|---|---|---|")
		for _, f := range vulns {
			fixedTxt := "à préciser au prochain scan"
			if f.Fixed != nil {
				if len(*f.Fixed) == 0 {
					fixedTxt = "aucune publiée"
				} else {
					fixedTxt = strings.Join(*f.Fixed, ", ")
				}
			}
			ageTxt := "—"
			if t0, ok := firstSeen[f.ID+"|"+f.Package]; ok && t0 != 0 {
				ageTxt = fmt.Sprintf("%d h", int(math.Floor((now-float64(t0))/3600)))
			}
			lines = append(lines, fmt.Sprintf("| %s | %s | %s | %s | %s |", f.ID, f.Package, f.Version, fixedTxt, ageTxt))
		}
		if len(overdue) > 0 {
			lines = append(lines, "", fmt.Sprintf("**À traiter en priorité** : un correctif existe depuis plus de %d h pour %s (la mise à jour n'a pas été déployée : voir les PR Renovate ouvertes ou escaladées).",
				int(a.Cfg.ProdPatchSLASeconds)/3600, findingNames(overdue, 8)))
		}
	}
	lines = append(lines, a.renderLockRefreshLines(lockRef)...)
	if scan != nil && scan.T != nil && *scan.T != 0 {
		lines = append(lines, "", fmt.Sprintf("Dernier scan de la production : %s UTC.", time.Unix(scan.T.Int64(), 0).UTC().Format("2006-01-02 15:04")))
	}
	if scan != nil && scan.Error.Valid && scan.Error.Value != "" {
		lines = append(lines, "", fmt.Sprintf("**Dernier scan en échec** (%s) : les informations ci-dessus peuvent être périmées.", scan.Error.Value))
	}
	if len(excepted) > 0 {
		lines = append(lines, "", fmt.Sprintf("## Failles sous exception (%d) : acceptées par l'administrateur, toujours présentes", len(excepted)), "",
			"| Faille | Paquet | Version | Raison | Expire |", "|---|---|---|---|---|")
		for _, f := range excepted {
			reason := f.Reason
			if reason == "" {
				reason = "—"
			}
			exp := "jamais"
			if f.Expires != nil && *f.Expires != "" {
				exp = *f.Expires
			}
			lines = append(lines, fmt.Sprintf("| %s | %s | %s | %s | %s |", f.ID, f.Package, f.Version, reason, exp))
		}
	}
	lines = append(lines, "", "## Code (Sonar)")
	if len(qIssues) > 0 && quality != nil {
		lines = append(lines, fmt.Sprintf("Problèmes non corrigés lors de la PR #%d :", quality.PR), "")
		limit := len(qIssues)
		if limit > 15 {
			limit = 15
		}
		for _, qi := range qIssues[:limit] {
			lines = append(lines, formatQualityIssueLine(qi))
		}
	} else {
		lines = append(lines, "", "Aucun problème en suspens.")
	}
	if lost != nil {
		nextAt := lostNext
		if nextAt == 0 {
			nextAt = now
		}
		minutes := int(math.Ceil((nextAt - now) / 60))
		if minutes < 1 {
			minutes = 1
		}
		switch {
		case lostCause == "rollback-pending":
			lines = append(lines, "", "## Correctif fusionné, retour arrière en cours", "",
				fmt.Sprintf("**La nouvelle version de la PR #%d ne démarre pas en production et son retour arrière n'a pas encore pu être écrit.** Le projet est arrêté ; le retour arrière est retenté automatiquement dans %d min. Si cela dure, vérifiez Forgejo et le dépôt `apps-gitops`.", lost.PR, minutes))
		case lostCause == "retry" && lostStage == "vérification":
			lines = append(lines, "", "## Correctif fusionné mais pas encore en production", "",
				fmt.Sprintf("**La nouvelle version de la PR #%d a été écrite pour la production, mais la vérification de son démarrage a été interrompue.** Elle reprend automatiquement dans %d min ; en cas d'échec, retour arrière automatique.", lost.PR, minutes))
		case lostCause == "retry":
			lines = append(lines, "", "## Correctif fusionné mais pas encore en production", "",
				fmt.Sprintf("**La PR #%d est fusionnée dans `main` depuis %d min, mais sa mise en production n'a pas encore pu partir.** La production tourne sur l'ancienne version : les informations ci-dessus décrivent `main`, pas la production. Nouvel essai automatique dans %d min (10 min au plus entre deux essais), jusqu'à réussir. Si cela dure, vérifiez Forgejo et le dépôt `apps-gitops`.", lost.PR, int(math.Floor((now-lostSince)/60)), minutes))
		default:
			reasonPart := ""
			if lostReason != "" {
				reasonPart = " : " + lostReason
			}
			lines = append(lines, "", "## Correctif fusionné mais NON déployé", "",
				fmt.Sprintf("**La PR #%d est fusionnée dans `main` depuis %d min, mais sa mise en production a été annulée (retour arrière%s).** La production tourne sur l'ancienne version : les informations ci-dessus décrivent `main`, pas la production. Après avoir réglé la cause : `mca-platform day0 --resume-project %s \"raison\"` (redéploie cette version).", lost.PR, int(math.Floor((now-lostSince)/60)), reasonPart, projName))
		}
	}
	if ra != "" {
		lines = append(lines, "", "## Renovate (mises à jour automatiques)", "", "**"+ra+"**")
	}
	lines = append(lines, "", "## PR de sécurité en attente d'une décision humaine")
	if len(waiting) == 0 {
		lines = append(lines, "", "Aucune.")
	} else {
		lines = append(lines, "")
		sort.Slice(waiting, func(i, j int) bool { return waiting[i].pr < waiting[j].pr })
		for _, w := range waiting {
			lines = append(lines, fmt.Sprintf("- #%d depuis %d h : %s", w.pr, int((now-w.since)/3600), w.reason))
		}
		lines = append(lines, "", "Tant que ces PR ne sont pas traitées, la production reste sur l'ancienne version.")
	}
	body := strings.Join(lines, "\n")
	sum := sha256.Sum256([]byte(body))
	digest := hex.EncodeToString(sum[:])[:16]

	if rec == nil || rec.Hash != digest || rec.IsClosed() != empty {
		var num int64
		if rec != nil {
			num = rec.N
		}
		if num != 0 {
			chk, st, err := fjDecode[ForgejoIssue](a, "GET", fmt.Sprintf("/repos/%s/issues/%d", repo, num), nil, false, nil, nil)
			if err != nil {
				logf("issue de dette de sécurité de %s : %v", projName, err)
				return nil
			}
			if st != 200 || chk.Title != debtIssueTitle {
				num = 0
			}
		}
		if num == 0 {
			list, _, err := fjDecode[[]ForgejoIssue](a, "GET", fmt.Sprintf("/repos/%s/issues", repo), nil, true, url.Values{"state": {"all"}, "type": {"issues"}, "limit": {"50"}}, nil)
			if err != nil {
				logf("issue de dette de sécurité de %s : %v", projName, err)
				return nil
			}
			for _, item := range list {
				if item.Title == debtIssueTitle {
					num = item.Number
					break
				}
			}
		}
		if num == 0 {
			if empty {
				return nil
			}
			created, _, err := fjDecode[ForgejoIssue](a, "POST", fmt.Sprintf("/repos/%s/issues", repo), nil, true, nil, ForgejoIssueCreateRequest{
				Title: debtIssueTitle,
				Body:  body,
			})
			if err != nil {
				logf("issue de dette de sécurité de %s : %v", projName, err)
				return nil
			}
			num = created.Number
		} else {
			state := "open"
			if empty {
				state = "closed"
			}
			if _, _, err := a.fj("PATCH", fmt.Sprintf("/repos/%s/issues/%d", repo, num), nil, true, nil, ForgejoIssuePatchRequest{
				Body:  body,
				State: state,
			}); err != nil {
				logf("issue de dette de sécurité de %s : %v", projName, err)
				return nil
			}
		}
		a.S.Mu.Lock()
		if a.S.Data.DebtIssue == nil {
			a.S.Data.DebtIssue = map[string]*store.DebtIssue{}
		}
		a.S.Data.DebtIssue[projName] = &store.DebtIssue{
			N:      num,
			Hash:   digest,
			Closed: store.Some(empty),
		}
		_ = a.S.Save()
		a.S.Mu.Unlock()
	}

	if !a.platformPaused() {
		now2 := nowF()
		for _, w := range waiting {
			rem := w.since
			if w.task.RemindedAt != nil && *w.task.RemindedAt != 0 {
				rem = float64(*w.task.RemindedAt)
			}
			if now2-rem >= float64(a.Cfg.SecurityReminderSeconds) {
				prObj, err := a.getPR(repo, w.pr)
				if err == nil && prObj.State == "open" {
					_ = a.comment(repo, w.pr, fmt.Sprintf("**MCA : rappel.** Cette PR de sécurité attend une décision humaine depuis %d h ; tant qu'elle n'est pas traitée, la production reste sur l'ancienne version (voir l'issue « %s »).", int((now2-w.since)/3600), debtIssueTitle))
					a.S.Mu.Lock()
					w.task.RemindedAt = store.TimestampPtr(int64(now2))
					_ = a.S.Save()
					a.S.Mu.Unlock()
				}
			}
		}
	}
	return nil
}
