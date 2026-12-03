package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"time"

	batchv1 "k8s.io/api/batch/v1"

	"github.com/brainztorm/mca/code/internal/core"
	"github.com/brainztorm/mca/code/internal/store"
	"github.com/brainztorm/mca/code/internal/yamlcompat"
)

const specKeptLogChars = 2000

var (
	reRenovateMsg  = regexp.MustCompile(`"message":\s*"([^"]{1,160})"`)
	reRenovateCode = regexp.MustCompile(`"code":\s*"([A-Za-z0-9_.-]{1,40})"`)
)

// osvDBRecord représente la ligne structurée MCA_OSV_DB émise par le Job Renovate.
type osvDBRecord struct {
	Version    *string             `json:"version"`
	Published  store.PublishedTime `json:"published"`
	Installed  *store.Timestamp    `json:"installed"`
	Status     *string             `json:"status"`
	Reason     *string             `json:"reason"`
	AlertHours *int64              `json:"alert_hours"`
	Checked    *store.Timestamp    `json:"checked"`
	Latest     *string             `json:"latest"`
}

func pauseDurationText(pose int64, now float64) string {
	p := now
	if pose != 0 {
		p = float64(pose)
	}
	mins := int((now - p) / 60)
	if mins < 0 {
		mins = 0
	}
	if mins >= 60 {
		return fmt.Sprintf("%d h %02d", mins/60, mins%60)
	}
	return fmt.Sprintf("%d min", mins)
}

func (a *App) renovatePodLog(job *batchv1.Job, tailLines, limitBytes *int64) (string, bool) {
	if a.Kube == nil || job == nil {
		return "", false
	}
	pods, err := a.Kube.ListPods(renovateNS, "job-name="+job.Name)
	if err != nil || len(pods) == 0 {
		return "", false
	}
	txt, err := a.Kube.GetPodLog(renovateNS, pods[len(pods)-1].Name, tailLines, limitBytes)
	if err != nil {
		return "", false
	}
	return txt, true
}

func (a *App) renovateDatabaseProblem(job *batchv1.Job) string {
	tail := int64(400)
	text, ok := a.renovatePodLog(job, &tail, nil)
	if !ok {
		return ""
	}
	idx := strings.Index(text, "Unable to read vulnerability information")
	if idx < 0 {
		return ""
	}
	rest := text[idx:]
	if m := reRenovateMsg.FindStringSubmatch(rest); len(m) > 1 {
		return m[1]
	}
	if m := reRenovateCode.FindStringSubmatch(rest); len(m) > 1 {
		return "code " + m[1]
	}
	return "cause non précisée dans le journal"
}

func (a *App) renovateOsvDB(job *batchv1.Job) *osvDBRecord {
	limit := int64(65536)
	text, ok := a.renovatePodLog(job, nil, &limit)
	if !ok || text == "" {
		return nil
	}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := lines[i]
		if !strings.HasPrefix(line, osvDBLine) {
			continue
		}
		var rec osvDBRecord
		if err := json.Unmarshal([]byte(line[len(osvDBLine):]), &rec); err != nil {
			return nil
		}
		return &rec
	}
	return nil
}

func osvDBAgeSeconds(osv *osvDBRecord, now float64) (float64, bool) {
	if osv == nil {
		return 0, false
	}
	if osv.Published.IsTruthyNonNum() {
		return 0, false
	}
	var ref float64
	switch {
	case osv.Published.HasNum && osv.Published.Num.Float64() != 0:
		ref = osv.Published.Num.Float64()
	case osv.Installed != nil && osv.Installed.Float64() != 0:
		ref = osv.Installed.Float64()
	default:
		return 0, false
	}
	age := now - ref
	if age < 0 {
		age = 0
	}
	return age, true
}

func osvDBAgeHours(osv *osvDBRecord, now float64) int64 {
	age, ok := osvDBAgeSeconds(osv, now)
	if !ok {
		return 0
	}
	return int64(age / 3600)
}

func sameNullableRaw(a, b store.Nullable[json.RawMessage]) bool {
	if a.Set != b.Set || a.Valid != b.Valid {
		return false
	}
	if !a.Valid {
		return true
	}
	return bytes.Equal(a.Value, b.Value)
}

func sameRenovateState(a, b *store.RenovateState) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Alert == b.Alert &&
		a.LastStatus == b.LastStatus &&
		a.LastSuccess == b.LastSuccess &&
		a.Detail == b.Detail &&
		a.WindowMinutes == b.WindowMinutes &&
		a.WindowSince == b.WindowSince &&
		sameNullableRaw(a.OSVDB, b.OSVDB)
}

func (a *App) renovateWatch() {
	if a.Kube == nil {
		return
	}
	now := time.Now().Unix()
	window := int64(2 * a.Cfg.RenovateIntervalMinutes * 60)

	a.S.Mu.Lock()
	var windowSince int64
	if prev := a.S.Data.Renovate; prev != nil && prev.WindowMinutes.Valid && prev.WindowMinutes.Value == window/60 {
		windowSince = prev.WindowSince.Value.Int64()
	} else {
		windowSince = int64(a.Cfg.StartedAt)
	}
	expected := false
	for _, ref := range a.S.Data.Reference {
		if ref != nil && ref.IsDetected() {
			expected = true
			break
		}
	}
	a.S.Mu.Unlock()

	jobs, err := a.Kube.ListJobs(renovateNS, "app.kubernetes.io/name=renovate")
	if err != nil {
		return
	}
	var done []batchv1.Job
	for _, j := range jobs {
		if j.Status.Succeeded > 0 && j.Status.CompletionTime != nil {
			done = append(done, j)
		}
	}
	var lastSuccess *int64
	var lastSuccessVal int64
	var newestDone *batchv1.Job
	for i := range done {
		ts := done[i].Status.CompletionTime.Unix()
		if lastSuccess == nil || ts > lastSuccessVal {
			lastSuccessVal = ts
			lastSuccess = int64Ptr(ts)
			newestDone = &done[i]
		}
	}
	var last *batchv1.Job
	for i := range jobs {
		if last == nil || jobs[i].CreationTimestamp.After(last.CreationTimestamp.Time) {
			last = &jobs[i]
		}
	}

	status, detail := "none", "aucun Job Renovate"
	if last != nil {
		switch {
		case last.Status.Succeeded > 0:
			status, detail = "ok", "dernier passage réussi"
		case last.Status.Failed > 0:
			status, detail = "failed", "dernier passage en échec"
			if pods, perr := a.Kube.ListPods(renovateNS, "job-name="+last.Name); perr == nil {
				for _, pod := range pods {
					if len(pod.Status.ContainerStatuses) > 0 && pod.Status.ContainerStatuses[0].State.Terminated != nil {
						term := pod.Status.ContainerStatuses[0].State.Terminated
						extra := ""
						if term.Reason != "" {
							extra = ", " + term.Reason
						}
						detail = fmt.Sprintf("dernier passage en échec (code %d%s)", term.ExitCode, extra)
					}
				}
			}
		default:
			status, detail = "running", "passage en cours"
		}
	}

	var osv *osvDBRecord
	limitHours := int64(osvDBDefaultAlertHours)
	if newestDone != nil && (status == "ok" || status == "running") {
		cause := a.renovateDatabaseProblem(newestDone)
		osv = a.renovateOsvDB(newestDone)
		age, hasAge := osvDBAgeSeconds(osv, float64(now))
		if osv != nil && osv.AlertHours != nil {
			limitHours = *osv.AlertHours
		}
		if cause != "" {
			status = "degraded"
			detail = fmt.Sprintf("Renovate ne peut pas lire sa base de vulnérabilités (%s)", cause)
		} else if hasAge && age > float64(limitHours*3600) {
			why := ""
			if osv != nil && osv.Reason != nil && *osv.Reason != "" {
				why = " ; " + *osv.Reason
			}
			ver := "None"
			if osv != nil && osv.Version != nil {
				ver = *osv.Version
			}
			status = "stale-db"
			detail = fmt.Sprintf("Renovate travaille avec une base de failles vieille de %d h (version %s, seuil d'alerte %d h)%s",
				osvDBAgeHours(osv, float64(now)), ver, limitHours, why)
		}
	}

	ref := int64(a.Cfg.StartedAt)
	if lastSuccess != nil {
		ref = lastSuccessVal
	}
	if windowSince > ref {
		ref = windowSince
	}
	stale := now-ref > window
	alert := expected && (status == "failed" || status == "degraded" || status == "stale-db" || (stale && status != "running"))

	a.S.Mu.Lock()
	var pausePose int64
	paused := a.S.Data.PlatformPause != nil
	if paused {
		pausePose = a.S.Data.PlatformPause.Pose.Int64()
	}
	a.S.Mu.Unlock()

	if paused && (status == "ok" || status == "none") {
		alert = false
		detail = fmt.Sprintf("plateforme en pause depuis %s (Renovate suspendu exprès)", pauseDurationText(pausePose, float64(now)))
	} else if paused && status == "stale-db" && func() bool {
		age, ok := osvDBAgeSeconds(osv, float64(lastSuccessVal))
		return !ok || age <= float64(limitHours*3600)
	}() {
		alert = false
		detail = fmt.Sprintf("plateforme en pause depuis %s ; base de failles vieille de %d h, renouvelée au premier passage après la Pause",
			pauseDurationText(pausePose, float64(now)), osvDBAgeHours(osv, float64(now)))
	} else if alert && (status == "ok" || status == "none") {
		if status == "ok" {
			detail = "plus aucun passage récent (CronJob suspendu ou bloqué ?)"
		} else {
			detail = "aucun Job Renovate (CronJob suspendu ou jamais lancé ?)"
		}
	}

	osvField := store.Null[json.RawMessage]()
	if osv != nil {
		osvField = store.Some(marshalRaw(osv))
	}
	lastSuccessTS := store.Null[store.Timestamp]()
	if lastSuccess != nil {
		lastSuccessTS = store.Some(store.Timestamp(*lastSuccess))
	}
	newRec := &store.RenovateState{
		Alert:         store.Some(alert),
		LastStatus:    status,
		LastSuccess:   lastSuccessTS,
		Detail:        detail,
		WindowMinutes: store.Some(window / 60),
		WindowSince:   store.Some(store.Timestamp(windowSince)),
		Checked:       store.Some(store.Timestamp(now)),
		OSVDB:         osvField,
	}

	a.S.Mu.Lock()
	defer a.S.Mu.Unlock()
	if a.S.Data.PlatformPauseLevee != nil && *a.S.Data.PlatformPauseLevee >= store.Timestamp(now) {
		return
	}
	changed := !sameRenovateState(a.S.Data.Renovate, newRec)
	a.S.Data.Renovate = newRec
	if changed {
		_ = a.S.Save()
	}
}

func (a *App) registerBaselines() error {
	for _, proj := range a.projectList() {
		if !a.enabled(proj) {
			continue
		}
		a.S.Mu.Lock()
		_, exists := a.S.Data.Baselines[proj.Name]
		a.S.Mu.Unlock()
		if exists {
			continue
		}
		sha, err := a.branchHead(proj.Repo, proj.DefaultBranch)
		if err != nil {
			if isUpstreamErr(err) {
				continue
			}
			return err
		}
		a.S.Mu.Lock()
		if a.S.Data.Baselines == nil {
			a.S.Data.Baselines = map[string]*store.Baseline{}
		}
		a.S.Data.Baselines[proj.Name] = &store.Baseline{
			SHA:       sha,
			Validated: store.Some(false),
			T:         store.Timestamp(time.Now().Unix()),
		}
		_ = a.S.Save()
		a.S.Mu.Unlock()
	}
	return nil
}

func (a *App) compactJobSpec(task *store.Task, jname string) {
	a.S.Mu.Lock()
	var bundle string
	if spec := task.JobsSpec[jname]; spec != nil {
		if spec.Bundle != "" {
			bundle = spec.Bundle
			spec.Bundle = ""
		}
		spec.UpdateDiff = ""
		spec.Contract = nil
		if spec.Failure != nil && spec.Failure.Logs != "" {
			r := []rune(spec.Failure.Logs)
			if len(r) > specKeptLogChars {
				r = r[len(r)-specKeptLogChars:]
			}
			spec.Failure.Logs = string(r)
		}
		_ = a.S.Save()
	}
	a.S.Mu.Unlock()
	if bundle != "" {
		_ = os.Remove(bundle)
	}
}

func (a *App) restartFailed(task *store.Task, pipeline int64, exc error, expectedHead *string, expectedPipe *int64) {
	key := store.TaskKey(task.Repo, task.PR)
	over := false
	a.S.Mu.Lock()
	cur := a.S.Data.Tasks[key]
	if cur != task || task.State != store.TaskStateAwaitingCI ||
		!sameOptStr(task.HeadSHA, expectedHead) || !sameOptInt64(task.Pipeline, expectedPipe) {
		a.S.Mu.Unlock()
		return
	}
	task.InfraRetries++
	retries := task.InfraRetries
	over = int(retries) > a.Cfg.InfraRetryLimit
	if !over {
		task.State = store.TaskStateRetrying
		task.RetryAt = float64Ptr(float64(time.Now().Unix() + int64(a.infraRetryDelay(int(retries)))))
		task.RetryPipeline = int64Ptr(pipeline)
	}
	a.S.Event(task, store.HistoryEvent{
		Event:    "restart-failed",
		Pipeline: int64Ptr(pipeline),
		Error:    pyErrType(exc),
		Attempt:  int64Ptr(retries),
	})
	_ = a.S.Save()
	a.S.Mu.Unlock()
	if over {
		a.escalate(task, fmt.Sprintf("relance du pipeline %d impossible à plusieurs reprises (erreur technique : %s)", pipeline, pyErrType(exc)), "", false)
	}
}

func isPreviewTerminalState(st store.TaskState) bool {
	switch st {
	case store.TaskStatePromoted, store.TaskStateRolledBack, store.TaskStateEscalated, store.TaskStateObsolete, store.TaskStateMerged:
		return true
	case store.TaskStateNew, store.TaskStateValidating, store.TaskStateAwaitingCI, store.TaskStateRetrying,
		store.TaskStateFixing, store.TaskStateQueuedFix, store.TaskStateRetryFix, store.TaskStateRebased,
		store.TaskStateAwaitingRebase, store.TaskStateAwaitingSecurity, store.TaskStateValidated:
		return false
	}
	return false
}

func isFinalMergedOrDeployedState(st store.TaskState) bool {
	switch st {
	case store.TaskStatePromoted, store.TaskStateRolledBack, store.TaskStateMerged:
		return true
	case store.TaskStateNew, store.TaskStateValidating, store.TaskStateAwaitingCI, store.TaskStateRetrying,
		store.TaskStateFixing, store.TaskStateQueuedFix, store.TaskStateRetryFix, store.TaskStateRebased,
		store.TaskStateAwaitingRebase, store.TaskStateAwaitingSecurity, store.TaskStateValidated,
		store.TaskStateEscalated, store.TaskStateObsolete:
		return false
	}
	return false
}

func isSonarCleanupState(st store.TaskState) bool {
	switch st {
	case store.TaskStatePromoted, store.TaskStateRolledBack, store.TaskStateMerged, store.TaskStateObsolete:
		return true
	case store.TaskStateNew, store.TaskStateValidating, store.TaskStateAwaitingCI, store.TaskStateRetrying,
		store.TaskStateFixing, store.TaskStateQueuedFix, store.TaskStateRetryFix, store.TaskStateRebased,
		store.TaskStateAwaitingRebase, store.TaskStateAwaitingSecurity, store.TaskStateValidated,
		store.TaskStateEscalated:
		return false
	}
	return false
}

func (a *App) cleanupPreviews() error {
	now := nowF()
	type pair struct {
		t  *store.Task
		pv *store.Preview
	}
	var actives []pair
	a.S.Mu.Lock()
	for _, t := range a.S.Data.Tasks {
		if t != nil && t.Preview != nil && t.Preview.State == store.PreviewStateActive {
			actives = append(actives, pair{t: t, pv: t.Preview})
		}
	}
	a.S.Mu.Unlock()

	var termWithEv, termNoEv, closedOut, expired []pair
	for _, item := range actives {
		t, pv := item.t, item.pv
		created := float64(pv.Created)
		ageOK := now-created > 120
		if isPreviewTerminalState(t.State) {
			hasEv := false
			if t.Pipeline != nil && t.Evidence != nil {
				_, hasEv = t.Evidence[strconv.FormatInt(*t.Pipeline, 10)]
			}
			if hasEv {
				termWithEv = append(termWithEv, item)
			} else if now-created > float64(a.Cfg.PreviewNoEvidenceGraceSeconds) {
				termNoEv = append(termNoEv, item)
			}
		} else if a.Cfg.PreviewMaxAgeSeconds > 0 && now-created > float64(a.Cfg.PreviewMaxAgeSeconds) && !a.platformPaused() {
			expired = append(expired, item)
		} else if ageOK {
			prj, err := a.getPR(t.Repo, t.PR)
			if err != nil {
				if isUpstreamErr(err) {
					continue
				}
				return err
			}
			if prj.State != "open" {
				closedOut = append(closedOut, item)
			}
		}
	}

	for _, item := range termWithEv {
		pid := item.pv.ID
		if err := a.releasePreview(item.t, item.pv, fmt.Sprintf("cleanup(preview): %s (preuves conservées dans le registre)", pid), "preview-removed", store.HistoryEvent{}); err != nil {
			logf("nettoyage %s : %v", pid, err)
		}
	}
	for _, item := range termNoEv {
		pid := item.pv.ID
		if err := a.releasePreview(item.t, item.pv, fmt.Sprintf("cleanup(preview): %s (aucune preuve publiée pour ce pipeline)", pid), "preview-removed", store.HistoryEvent{EvidenceMissing: boolPtr(true)}); err != nil {
			logf("nettoyage (sans preuve) %s : %v", pid, err)
		}
	}
	for _, item := range closedOut {
		pid := item.pv.ID
		if err := a.releasePreview(item.t, item.pv, fmt.Sprintf("cleanup(preview): %s (PR fermée en dehors du contrôleur)", pid), "preview-removed", store.HistoryEvent{Reason: "pr-closed-outside"}); err != nil {
			logf("nettoyage (PR close) %s : %v", pid, err)
			continue
		}
		a.S.Mu.Lock()
		if !isFinalMergedOrDeployedState(item.t.State) {
			item.t.State = store.TaskStateObsolete
			_ = a.S.Save()
		}
		a.S.Mu.Unlock()
	}
	for _, item := range expired {
		pid := item.pv.ID
		if err := a.releasePreview(item.t, item.pv, fmt.Sprintf("cleanup(preview): %s (durée de vie maximale dépassée)", pid), "preview-expired", store.HistoryEvent{}); err != nil {
			logf("nettoyage (expiration) %s : %v", pid, err)
		}
	}
	return nil
}

func (a *App) cleanupSonarProjects() {
	if a.Cfg.SonarToken == "" {
		return
	}
	now := nowF()
	var todo []*store.Task
	a.S.Mu.Lock()
	for _, t := range a.S.Data.Tasks {
		if t != nil && t.SonarProject != "" && !boolVal(t.SonarDeleted) {
			todo = append(todo, t)
		}
	}
	a.S.Mu.Unlock()
	for _, t := range todo {
		age := 0.0
		if len(t.History) > 0 && t.History[0].T != 0 {
			age = now - float64(t.History[0].T)
		}
		done := isSonarCleanupState(t.State)
		if !done && t.State == store.TaskStateEscalated {
			prj, err := a.getPR(t.Repo, t.PR)
			if err == nil && prj != nil {
				done = prj.State != "open"
			}
		}
		if !done && age <= float64(a.Cfg.SonarProjectMaxAgeSeconds) {
			continue
		}
		sp := t.SonarProject
		if _, _, err := a.sonar("POST", "/api/projects/delete", []int{200, 204, 404}, url.Values{"project": {sp}}); err != nil {
			logf("suppression du projet Sonar %s : %v", sp, err)
			continue
		}
		a.S.Mu.Lock()
		t.SonarDeleted = boolPtr(true)
		a.S.Event(t, store.HistoryEvent{Event: "sonar-project-deleted", Key: sp})
		_ = a.S.Save()
		a.S.Mu.Unlock()
	}
}

func (a *App) dropClosedEscalations() {
	for _, task := range a.tasksSnapshot() {
		if task.State != store.TaskStateEscalated || boolVal(task.PRClosed) {
			continue
		}
		st, raw, err := a.fj("GET", fmt.Sprintf("/repos/%s/pulls/%d", task.Repo, task.PR), nil, false, nil, nil)
		if err != nil {
			logf("état de la PR %s#%d illisible : %v", task.Repo, task.PR, err)
			continue
		}
		var prj *ForgejoPR
		if st == 200 {
			var parsed ForgejoPR
			if perr := json.Unmarshal(raw, &parsed); perr == nil {
				prj = &parsed
			}
		}
		if boolVal(task.RelaunchFailed) && st == 200 && prj != nil && prj.State == "closed" && !prj.Merged {
			continue
		}
		gone := false
		if st == 404 {
			gone = true
		} else if st == 200 && prj != nil {
			gone = prj.State == "closed" || prj.Merged
		} else {
			continue
		}
		if gone {
			a.S.Mu.Lock()
			task.PRClosed = boolPtr(true)
			a.S.Event(task, store.HistoryEvent{
				Event:  "pr-closed",
				Detail: "PR fermée ou supprimée : retirée des décisions en attente",
			})
			_ = a.S.Save()
			a.S.Mu.Unlock()
		}
	}
}

func (a *App) expireRebaseWaits() {
	limit := int64(2 * a.Cfg.RenovateIntervalMinutes * 60)
	now := time.Now().Unix()
	for _, task := range a.tasksSnapshot() {
		if a.platformPaused() {
			continue
		}
		if task.State == store.TaskStateAwaitingRebase && task.RebaseWait != nil {
			if float64(now)-task.RebaseWait.Since > float64(limit) {
				a.escalate(task, fmt.Sprintf("conflit avec main non résolu : Renovate n'a pas recréé la PR en %d min (%s)", limit/60, task.RebaseWait.Reason), "", false)
			}
		}
	}
}

func (a *App) purgeEvidence() {
	if a.Cfg.RetentionDays <= 0 {
		return
	}
	cutoff := time.Now().Unix() - int64(a.Cfg.RetentionDays)*86400
	var pk []ForgejoPackage
	for page := 1; page <= evidencePagesMax; page++ {
		params := url.Values{"type": {"generic"}, "q": {"mca-evidence"}, "limit": {"50"}, "page": {strconv.Itoa(page)}}
		batch, _, err := fjDecode[[]ForgejoPackage](a, "GET", "/packages/"+a.Cfg.EvidenceOwner, []int{200}, true, params, nil)
		if err != nil {
			logf("rétention : %v", err)
			return
		}
		pk = append(pk, batch...)
		if len(batch) < 50 {
			break
		}
	}
	for _, p := range pk {
		if len(p.CreatedAt) < 19 {
			continue
		}
		t, err := time.Parse("2006-01-02T15:04:05", p.CreatedAt[:19])
		if err != nil {
			continue
		}
		if t.Unix() < cutoff {
			_, _, _ = a.fj("DELETE", fmt.Sprintf("/packages/%s/generic/%s/%s", a.Cfg.EvidenceOwner, p.Name, p.Version), []int{204, 404}, true, nil, nil)
		}
	}
}

func (a *App) purgeStateVolume() {
	if a.Cfg.RetentionDays <= 0 {
		return
	}
	cutoff := time.Now().Add(-time.Duration(a.Cfg.RetentionDays) * 24 * time.Hour)
	for _, sub := range []string{"bundles", "ui-artifacts"} {
		root := filepath.Join(a.Cfg.StateDir, sub)
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, e := range entries {
			p := filepath.Join(root, e.Name())
			info, err := os.Stat(p)
			if err != nil {
				continue
			}
			if info.ModTime().Before(cutoff) {
				if info.IsDir() {
					_ = os.RemoveAll(p)
				} else {
					_ = os.Remove(p)
				}
			}
		}
	}
}

func (a *App) relaunchLostPipelines() {
	now := nowF()
	for _, proj := range a.projectList() {
		if !a.enabled(proj) || a.platformPaused() {
			continue
		}
		repo := proj.Repo
		prs, _, err := fjDecode[[]ForgejoPR](a, "GET", "/repos/"+repo+"/pulls", []int{200}, true, url.Values{"state": {"open"}, "limit": {"50"}}, nil)
		if err != nil {
			continue
		}
		for _, prj := range prs {
			pr := prj.Number
			head := ""
			if prj.Head != nil {
				head = prj.Head.SHA
			}
			if pr == 0 || head == "" {
				continue
			}
			recovered := false
			a.S.Mu.Lock()
			if known := a.S.Data.Tasks[store.TaskKey(repo, pr)]; known != nil && boolVal(known.RelaunchFailed) {
				known.RelaunchFailed = boolPtr(false)
				known.RelaunchedHead = ""
				if known.State == store.TaskStateEscalated {
					known.State = store.TaskStateAwaitingCI
					known.StopReason = nil
				}
				a.S.Event(known, store.HistoryEvent{
					Event:  "reopen-recovered",
					Detail: "PR rouverte : reprise du circuit normal",
				})
				_ = a.S.Save()
				recovered = true
			}
			a.S.Mu.Unlock()
			if recovered {
				_ = a.dropLabel(repo, pr, escalatedLabel)
			}
			if len(prj.UpdatedAt) < 19 {
				continue
			}
			tUpd, err := time.Parse("2006-01-02T15:04:05", prj.UpdatedAt[:19])
			if err != nil {
				continue
			}
			if now-float64(tUpd.Unix()) < float64(a.Cfg.PipelineMissingSeconds) {
				continue
			}
			a.S.Mu.Lock()
			task := a.S.Task(repo, pr)
			seen := strVal(task.HeadSHA) == head || task.RelaunchedHead == head
			if seen {
				a.S.Mu.Unlock()
				continue
			}
			task.RelaunchedHead = head
			a.S.Event(task, store.HistoryEvent{
				Event:  "pipeline-missing",
				Head:   core.SliceRunes(head, 12),
				Detail: "aucun pipeline pour cette tête : évènement rejoué (fermeture/réouverture)",
			})
			_ = a.S.Save()
			a.S.Mu.Unlock()
			logf("%s#%d : aucun pipeline pour la tête %s depuis > %d s ; évènement rejoué", repo, pr, core.SliceRunes(head, 12), a.Cfg.PipelineMissingSeconds)
			if _, _, err := a.fj("PATCH", fmt.Sprintf("/repos/%s/pulls/%d", repo, pr), []int{200, 201}, true, nil, ForgejoPRStatePatch{State: "closed"}); err != nil {
				logf("relance de %s#%d impossible : %v", repo, pr, err)
				continue
			}
			a.reopenClosedPR(task, repo, pr)
		}
	}
}

func (a *App) reopenClosedPR(task *store.Task, repo string, pr int64) bool {
	var lastErr error
	for attempt := 1; attempt <= a.Cfg.MergeRetries; attempt++ {
		_, _, err := a.fj("PATCH", fmt.Sprintf("/repos/%s/pulls/%d", repo, pr), []int{200, 201}, true, nil, ForgejoPRStatePatch{State: "open"})
		if err == nil {
			return true
		}
		lastErr = err
		logf("réouverture de %s#%d en échec (essai %d/%d) : %v", repo, pr, attempt, a.Cfg.MergeRetries, err)
		if attempt < a.Cfg.MergeRetries {
			time.Sleep(time.Duration(a.Cfg.ReopenRetrySeconds*attempt) * time.Second)
		}
	}
	a.S.Mu.Lock()
	task.RelaunchFailed = boolPtr(true)
	errStr := ""
	if lastErr != nil {
		errStr = core.SliceRunes(lastErr.Error(), 200)
	}
	a.S.Event(task, store.HistoryEvent{Event: "reopen-failed", Detail: errStr})
	_ = a.S.Save()
	a.S.Mu.Unlock()
	a.escalate(task, fmt.Sprintf("la PR a été fermée pour relancer son pipeline mais n'a pas pu être rouverte après %d essais : rouvrez-la à la main (bouton « Rouvrir » de la PR dans Forgejo) ; son pipeline repartira", a.Cfg.MergeRetries), "", false)
	return false
}

func (a *App) pauseNotifyPRs() {
	a.S.Mu.Lock()
	paused := a.S.Data.PlatformPause != nil
	var pausePose int64
	if paused {
		pausePose = a.S.Data.PlatformPause.Pose.Int64()
	}
	a.S.Mu.Unlock()
	if !paused {
		return
	}
	now := nowF()
	text := fmt.Sprintf("**MCA : plateforme en pause depuis %s.** Rien n'est construit, fusionné ni déployé tant que dure la Pause ; le pipeline partira au passage en Production ou au prochain test.",
		pauseDurationText(pausePose, now))
	for _, proj := range a.projectList() {
		if !a.enabled(proj) {
			continue
		}
		repo := proj.Repo
		id, _, found, err := a.pauseLookup(repo)
		if err != nil || !found {
			if err != nil {
				logf("message de Pause sur les PR de %s impossible : %v", repo, err)
			}
			continue
		}
		pipes, _, err := wpDecode[[]WoodpeckerPipeline](a, "GET", fmt.Sprintf("/repos/%d/pipelines", id), nil, url.Values{"page": {"1"}, "perPage": {"50"}}, nil)
		if err != nil {
			logf("message de Pause sur les PR de %s impossible : %v", repo, err)
			continue
		}
		blocked := map[string]bool{}
		for i := range pipes {
			if pipes[i].Status == "blocked" {
				if s := pipes[i].EffectiveSHA(); s != "" {
					blocked[s] = true
				}
			}
		}
		prs, _, err := fjDecode[[]ForgejoPR](a, "GET", "/repos/"+repo+"/pulls", []int{200}, true, url.Values{"state": {"open"}, "limit": {"50"}}, nil)
		if err != nil {
			logf("message de Pause sur les PR de %s impossible : %v", repo, err)
			continue
		}
		for _, prj := range prs {
			pr := prj.Number
			head := ""
			if prj.Head != nil {
				head = prj.Head.SHA
			}
			key := store.TaskKey(repo, pr)
			a.S.Mu.Lock()
			task := a.S.Data.Tasks[key]
			held := task != nil && (task.State == store.TaskStateQueuedFix || task.State == store.TaskStateValidated)
			already := a.S.Data.PlatformPause != nil && containsStr(a.S.Data.PlatformPause.Avertis, key)
			a.S.Mu.Unlock()
			if pr == 0 || already {
				continue
			}
			if !blocked[head] && !held {
				continue
			}
			if err := a.comment(repo, pr, text); err != nil {
				logf("message de Pause sur les PR de %s impossible : %v", repo, err)
				break
			}
			a.S.Mu.Lock()
			if a.S.Data.PlatformPause != nil {
				a.S.Data.PlatformPause.Avertis = append(a.S.Data.PlatformPause.Avertis, key)
				_ = a.S.Save()
			}
			a.S.Mu.Unlock()
		}
	}
}

func (a *App) reconcileTask(task *store.Task, now int64) {
	defer func() {
		if r := recover(); r != nil {
			logf("réconciliation %s : %v", task.Repo, r)
		}
	}()
	if task.Results != nil && task.Results.UIRepairWaiver != nil {
		waiver := task.Results.UIRepairWaiver
		if waiver.Dispatch == "pending" || waiver.Dispatch == "sent" {
			a.resumeUIRestart(task, waiver)
		}
	}

	switch task.State {
	case store.TaskStateFixing:
		if jobName := strVal(task.ActiveJob); jobName != "" && a.Kube != nil {
			j, err := a.Kube.GetJob(workersNS, jobName)
			done := false
			if err != nil {
				if k8sStatus(err) != 404 {
					logf("réconciliation %s : %v", task.Repo, err)
					return
				}
				done = true
			} else {
				done = j.Status.Succeeded > 0 || j.Status.Failed > 0
			}
			rec := task.Workers[jobName]
			if rec == nil {
				logf("réconciliation %s : KeyError %s", task.Repo, jobName)
				return
			}
			if done && !rec.IsConsumed() && float64(now)-rec.Created.Float64() > 120 {
				a.S.Mu.Lock()
				rec.Consumed = store.Some(true)
				task.ActiveJob = nil
				task.Attempts--
				task.InfraRetries++
				ir := task.InfraRetries
				a.S.Event(task, store.HistoryEvent{
					Event:  "repair-lost",
					Detail: "Job terminé sans rapport (panne technique)",
				})
				_ = a.S.Save()
				a.S.Mu.Unlock()
				a.compactJobSpec(task, jobName)
				if int(ir) > a.Cfg.InfraRetryLimit {
					a.escalate(task, "le worker s'est terminé sans rapport à plusieurs reprises ; aucun commit effectué", "", false)
				} else {
					a.S.Mu.Lock()
					task.State = store.TaskStateRetryFix
					task.RetryAt = float64Ptr(float64(now + int64(2*a.infraRetryDelay(1))))
					_ = a.S.Save()
					a.S.Mu.Unlock()
				}
			}
		}

	case store.TaskStateRetryFix:
		if float64Val(task.RetryAt) <= float64(now) {
			a.startRepair(task, retryFailure(task))
		}

	case store.TaskStateRetrying:
		if float64Val(task.RetryAt) <= float64(now) && !a.platformPaused() {
			a.S.Mu.Lock()
			task.State = store.TaskStateAwaitingCI
			pipeline := int64Val(task.RetryPipeline)
			expHead := task.HeadSHA
			expPipe := task.Pipeline
			_ = a.S.Save()
			a.S.Mu.Unlock()
			if _, err := a.restartPipeline(task.Repo, pipeline); err != nil {
				a.restartFailed(task, pipeline, err, expHead, expPipe)
			}
		}

	case store.TaskStateQueuedFix:
		if !a.platformPaused() && a.runningJobs("repair") < a.Cfg.MaxConcurrentFixes {
			a.startRepair(task, retryFailure(task))
		}

	case store.TaskStateNew, store.TaskStateValidating, store.TaskStateAwaitingCI,
		store.TaskStateRebased, store.TaskStateAwaitingRebase, store.TaskStateAwaitingSecurity,
		store.TaskStateValidated, store.TaskStateMerged, store.TaskStatePromoted,
		store.TaskStateRolledBack, store.TaskStateEscalated, store.TaskStateObsolete:
		// Autres états traités par reconcileMerges ou les passes globales.
	}

	key := store.TaskKey(task.Repo, task.PR)
	var replayRetry *store.FailureRetry
	a.S.Mu.Lock()
	if retry := task.FailureRetry; retry != nil && retry.At <= float64(now) && a.failureReplaying[key] == nil {
		if task.State != retry.State || !sameOptStr(task.HeadSHA, retry.HeadSHA) || !sameOptInt64(task.Pipeline, retry.Pipeline) {
			task.FailureRetry = nil
			a.S.Event(task, store.HistoryEvent{
				Event:  "failure-retry-dropped",
				Reason: "la PR a avancé depuis l'échec",
			})
			_ = a.S.Save()
		} else {
			a.failureReplaying[key] = retry
			replayRetry = retry
		}
	}
	a.S.Mu.Unlock()
	if replayRetry != nil {
		go a.handleFailureSafely(task, replayRetry.Ctx, true, replayRetry)
	}

	a.reconcileMerges(task)
}

func (a *App) reconcileOnce() error {
	if err := a.registerBaselines(); err != nil {
		return err
	}
	func() {
		defer func() {
			if r := recover(); r != nil {
				logf("témoin Renovate : %v", r)
			}
		}()
		a.renovateWatch()
	}()
	now := time.Now().Unix()
	for _, task := range a.tasksSnapshot() {
		a.reconcileTask(task, now)
	}
	func() {
		defer func() {
			if r := recover(); r != nil {
				logf("reprise des PR en attente d'un correctif de sécurité : %v", r)
			}
		}()
		a.resumeSecurityWaits()
	}()
	if err := a.cleanupPreviews(); err != nil {
		return err
	}
	a.cleanupSonarProjects()
	a.dropClosedEscalations()
	func() {
		defer func() {
			if r := recover(); r != nil {
				logf("délai de garde des PR en conflit : %v", r)
			}
		}()
		a.expireRebaseWaits()
	}()
	func() {
		defer func() {
			if r := recover(); r != nil {
				logf("scan périodique de la production : %v", r)
			}
		}()
		a.scanProductionDue()
	}()
	func() {
		defer func() {
			if r := recover(); r != nil {
				logf("mise à jour de sécurité du fichier de verrouillage : %v", r)
			}
		}()
		a.lockRefreshDue()
	}()
	for _, proj := range a.projectList() {
		if a.enabled(proj) {
			if err := a.syncDebtIssue(proj); err != nil {
				return err
			}
		}
	}
	func() {
		defer func() {
			if r := recover(); r != nil {
				logf("relance des PR sans pipeline : %v", r)
			}
		}()
		a.relaunchLostPipelines()
	}()
	func() {
		defer func() {
			if r := recover(); r != nil {
				logf("message de Pause sur les PR : %v", r)
			}
		}()
		a.pauseNotifyPRs()
	}()
	return nil
}

func (a *App) reconcileLoop(firstDone chan<- struct{}) {
	var lastPurge float64
	first := true
	for {
		func() {
			defer func() {
				if r := recover(); r != nil {
					logf("boucle de réconciliation (panic) : %v", r)
				}
			}()
			if err := a.reconcileOnce(); err != nil {
				logf("boucle de réconciliation : %v", err)
			} else if nowF()-lastPurge > 86400 {
				a.purgeEvidence()
				a.purgeStateVolume()
				lastPurge = nowF()
			}
		}()
		if first {
			first = false
			if firstDone != nil {
				close(firstDone)
			}
		}
		poll := a.Cfg.PollSeconds
		if poll <= 0 {
			poll = 1
		}
		time.Sleep(time.Duration(poll) * time.Second)
	}
}

// StartBackground démarre la boucle de réconciliation en arrière-plan lorsque Kubernetes est disponible.
// Retourne un canal fermé dès la fin du premier tour de réconciliation (ou immédiatement sans Kubernetes).
func (a *App) StartBackground() <-chan struct{} {
	done := make(chan struct{})
	if a.Kube != nil {
		go a.reconcileLoop(done)
	} else {
		close(done)
	}
	return done
}

func isConnectionErr(err error) bool {
	if err == nil {
		return false
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}
	return errors.Is(err, io.EOF) ||
		errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, syscall.ECONNREFUSED) ||
		errors.Is(err, syscall.ECONNRESET) ||
		errors.Is(err, syscall.EPIPE)
}

func pyErrType(err error) string {
	if err == nil {
		return "Exception"
	}
	if isUpstreamErr(err) {
		return "UpstreamError"
	}
	var parseErr *yamlcompat.ParseError
	if errors.As(err, &parseErr) && parseErr.PyType != "" {
		return parseErr.PyType
	}
	if isConnectionErr(err) {
		return "ConnectionError"
	}
	return "RuntimeError"
}
