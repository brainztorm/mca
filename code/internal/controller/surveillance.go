package controller

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/brainztorm/mca/code/internal/core"
	"github.com/brainztorm/mca/code/internal/store"
)

func findingIDSet(f core.OSVFinding) map[string]bool {
	set := map[string]bool{}
	if len(f.IDs) > 0 {
		for _, id := range f.IDs {
			set[id] = true
		}
		return set
	}
	if f.ID != "" {
		set[f.ID] = true
	}
	return set
}

func sameFinding(a, b core.OSVFinding) bool {
	if a.Package != b.Package {
		return false
	}
	sa := findingIDSet(a)
	sb := findingIDSet(b)
	for id := range sa {
		if sb[id] {
			return true
		}
	}
	return false
}

func lockRefreshNames(items []store.LockRefreshSummary, limit int) string {
	if limit <= 0 {
		limit = 8
	}
	n := len(items)
	if n > limit {
		n = limit
	}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		f := items[i]
		out = append(out, fmt.Sprintf("%s %s@%s", f.ID, f.Package, f.Version))
	}
	return strings.Join(out, ", ")
}

func sameStringSlice(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------------------------------------- Scan périodique de la production (C-057)

func (a *App) scanProduction(proj *core.Project) {
	name := proj.Name
	repo := proj.Repo
	started := nowF()
	now := int64(started)

	type pkgHit struct{ name, version string }
	var hitsOrder []string
	hits := map[string][]pkgHit{}
	details := map[string]*core.OSVVulnerability{}

	err := func() error {
		lockPath := proj.Security.OSV.Lockfile
		if lockPath == "" {
			return &upstreamError{"lockfile non configuré"}
		}
		rawLock, hasLock, err := a.rawFile(repo, lockPath, proj.DefaultBranch)
		if err != nil {
			return err
		}
		var lockDoc *core.NPMLockfile
		if hasLock && strings.TrimSpace(rawLock) != "" {
			var parsed core.NPMLockfile
			if perr := json.Unmarshal([]byte(rawLock), &parsed); perr != nil {
				return perr
			}
			lockDoc = &parsed
		}
		pkgs := core.LockfilePackages(lockDoc)
		if len(pkgs) == 0 {
			return &upstreamError{"package-lock.json absent, vide ou illisible"}
		}
		for i := 0; i < len(pkgs); i += 500 {
			end := i + 500
			if end > len(pkgs) {
				end = len(pkgs)
			}
			chunk := pkgs[i:end]
			queries := make([]OSVQueryItem, len(chunk))
			for j, p := range chunk {
				queries[j] = OSVQueryItem{
					Package: OSVQueryPackage{Name: p.Name, Ecosystem: "npm"},
					Version: p.Version,
				}
			}
			resp, err := osvDecode[OSVQueryBatchResponse](a, "POST", "/v1/querybatch", OSVQueryBatchRequest{Queries: queries})
			if err != nil {
				return err
			}
			if resp.Results == nil {
				return &upstreamError{"réponse OSV querybatch invalide"}
			}
			for j := 0; j < len(chunk) && j < len(resp.Results); j++ {
				for _, vv := range resp.Results[j].Vulns {
					if vv.ID == "" {
						continue
					}
					if _, exists := hits[vv.ID]; !exists {
						hitsOrder = append(hitsOrder, vv.ID)
					}
					hits[vv.ID] = append(hits[vv.ID], pkgHit{chunk[j].Name, chunk[j].Version})
				}
			}
		}
		for _, vid := range hitsOrder {
			vresp, err := osvDecode[core.OSVVulnerability](a, "GET", "/v1/vulns/"+vid, nil)
			if err != nil {
				return err
			}
			vcopy := vresp
			details[vid] = &vcopy
		}
		return nil
	}()
	if err != nil {
		a.S.Mu.Lock()
		if forgot, has := a.forgotten[name]; has && (forgot >= started || started-forgot < forgetScanGraceSeconds) {
			logf("scan de la production de %s, projet oublié il y a %d s : échec non mémorisé (%v)", name, int(started-forgot), err)
			a.S.Mu.Unlock()
			return
		}
		logf("scan de la production de %s : %v", name, err)
		if a.S.Data.SecurityScan == nil {
			a.S.Data.SecurityScan = map[string]*store.SecurityScan{}
		}
		rec := a.S.Data.SecurityScan[name]
		if rec == nil {
			rec = &store.SecurityScan{}
			a.S.Data.SecurityScan[name] = rec
		}
		rec.LastTry = store.Some(store.Timestamp(now))
		rec.Error = store.Some(core.SliceRunes(err.Error(), 200))
		_ = a.S.Save()
		a.S.Mu.Unlock()
		return
	}

	var repPkgs []core.OSVPackageEntry
	for _, vid := range hitsOrder {
		var aliases []string
		if d := details[vid]; d != nil {
			aliases = d.Aliases
		}
		for _, item := range hits[vid] {
			repPkgs = append(repPkgs, core.OSVPackageEntry{
				Package: &core.OSVPackageInfo{Name: item.name, Version: item.version},
				Vulnerabilities: []core.OSVVulnerability{
					{ID: vid, Aliases: aliases},
				},
			})
		}
	}
	report := &core.OSVReport{
		Results: []core.OSVResult{{Packages: repPkgs}},
	}
	allowed := proj.Security.OSV.AllowedVulnerabilities
	if core.HasNonStringAllowedExpires(allowed) {
		// Parité Python (C-011) : `expires: 2099-12-31` non cité est une date YAML nue -> TypeError avant écriture d'état.
		logf("scan de la production de %s : expires non chaîne (TypeError)", name)
		return
	}
	findings := core.OSVFindings(report, allowed, "")
	excepted := core.OSVExcepted(report, allowed, "")
	for i := range findings {
		fixed := core.OSVFixedVersions(details[findings[i].ID], findings[i].Package)
		if fixed == nil {
			fixed = []string{}
		}
		findings[i].Fixed = &fixed
	}

	var newFindings []core.OSVFinding
	a.S.Mu.Lock()
	if forgot, has := a.forgotten[name]; has && forgot >= started {
		logf("scan de la production de %s : projet oublié pendant le scan, résultat ignoré", name)
		a.S.Mu.Unlock()
		return
	}
	delete(a.forgotten, name)
	prevEntry, hasPrev := a.S.Data.VulnBaseline[name]
	prev := prevEntry.Findings
	if a.S.Data.VulnFirstSeen == nil {
		a.S.Data.VulnFirstSeen = map[string]map[string]store.Timestamp{}
	}
	first := a.S.Data.VulnFirstSeen[name]
	if first == nil {
		first = map[string]store.Timestamp{}
		a.S.Data.VulnFirstSeen[name] = first
	}
	keys := map[string]bool{}
	for _, f := range findings {
		k := fmt.Sprintf("%s|%s", f.ID, f.Package)
		keys[k] = true
		if _, exists := first[k]; !exists {
			first[k] = store.Timestamp(now)
		}
	}
	for k := range first {
		if !keys[k] {
			delete(first, k)
		}
	}
	if hasPrev && !prevEntry.IsLegacy() {
		for _, f := range findings {
			matched := false
			for _, b := range prev {
				if sameFinding(f, b) {
					matched = true
					break
				}
			}
			if !matched {
				newFindings = append(newFindings, f)
			}
		}
	}
	newDescs := make([]string, len(newFindings))
	for i, f := range newFindings {
		newDescs[i] = fmt.Sprintf("%s %s@%s", f.ID, f.Package, f.Version)
	}
	if a.S.Data.VulnBaseline == nil {
		a.S.Data.VulnBaseline = map[string]store.VulnBaselineEntry{}
	}
	if a.S.Data.VulnExcepted == nil {
		a.S.Data.VulnExcepted = map[string]store.VulnExceptedEntry{}
	}
	if a.S.Data.SecurityScan == nil {
		a.S.Data.SecurityScan = map[string]*store.SecurityScan{}
	}
	a.S.Data.VulnBaseline[name] = store.NewVulnBaselineEntry(findings)
	a.S.Data.VulnExcepted[name] = store.NewVulnExceptedEntry(excepted)
	a.S.Data.SecurityScan[name] = &store.SecurityScan{
		T:       store.TimestampPtr(now),
		LastTry: store.Some(store.Timestamp(now)),
		Error:   store.Null[string](),
		Found:   int64Ptr(int64(len(findings))),
		New:     newDescs,
	}
	_ = a.S.Save()
	a.S.Mu.Unlock()

	if len(newFindings) > 0 {
		logf("production de %s : %d nouvelle(s) faille(s) publiée(s) : %s", name, len(newFindings), findingNames(newFindings, 8))
	}
}

func (a *App) scanProductionDue() {
	now := nowF()
	for _, proj := range a.projectList() {
		if !a.enabled(proj) {
			continue
		}
		if a.platformPaused() {
			continue
		}
		var last float64
		a.S.Mu.Lock()
		if rec := a.S.Data.SecurityScan[proj.Name]; rec != nil && rec.LastTry.Valid {
			last = float64(rec.LastTry.Value)
		}
		a.S.Mu.Unlock()
		if now-last >= float64(a.Cfg.ProdScanIntervalSeconds) {
			a.scanProduction(proj)
		}
	}
}

// ---------------------------------------------------------------------------------------------- Maintenance fichier de verrouillage (C-058)

func (a *App) lockRefreshCovers(proj *core.Project) bool {
	if proj == nil {
		return false
	}
	a.S.Mu.Lock()
	defer a.S.Mu.Unlock()
	rec := a.S.Data.LockRefresh[proj.Name]
	return rec != nil && len(rec.Reachable) > 0
}

func lockRefreshJob(cronjob *batchv1.CronJob, repo, name string) *batchv1.Job {
	if cronjob == nil {
		return nil
	}
	spec := cronjob.Spec.JobTemplate.Spec.DeepCopy()
	var box *corev1.Container
	for i := range spec.Template.Spec.Containers {
		if spec.Template.Spec.Containers[i].Name == "renovate" {
			box = &spec.Template.Spec.Containers[i]
			break
		}
	}
	if box == nil {
		return nil
	}
	reposVal, _ := store.MarshalPythonDefaultJSON([]string{repo})
	lockVal, _ := store.MarshalPythonDefaultJSON(lockRefreshSettings)
	extra := map[string]string{
		"RENOVATE_REPOSITORIES":          string(reposVal),
		"RENOVATE_LOCK_FILE_MAINTENANCE": string(lockVal),
	}
	var newEnv []corev1.EnvVar
	for _, e := range box.Env {
		if _, replaced := extra[e.Name]; !replaced {
			newEnv = append(newEnv, e)
		}
	}
	for _, k := range []string{"RENOVATE_REPOSITORIES", "RENOVATE_LOCK_FILE_MAINTENANCE"} {
		newEnv = append(newEnv, corev1.EnvVar{Name: k, Value: extra[k]})
	}
	box.Env = newEnv

	var owners []metav1.OwnerReference
	if cronjob.UID != "" {
		cjName := cronjob.Name
		if cjName == "" {
			cjName = "renovate"
		}
		ctrl := true
		blockDel := false
		owners = append(owners, metav1.OwnerReference{
			APIVersion:         "batch/v1",
			Kind:               "CronJob",
			Name:               cjName,
			UID:                cronjob.UID,
			Controller:         &ctrl,
			BlockOwnerDeletion: &blockDel,
		})
	}
	labels := map[string]string{}
	for k, v := range spec.Template.Labels {
		labels[k] = v
	}
	labels["mca.io/lock-refresh"] = core.SliceRunes(name, 63)

	prefix := "renovate-securite-" + name
	if len(prefix) > 50 {
		prefix = prefix[:50]
	}
	prefix = strings.TrimRight(prefix, "-")
	jobName := fmt.Sprintf("%s-%d", prefix, time.Now().Unix())

	return &batchv1.Job{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "batch/v1",
			Kind:       "Job",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:            jobName,
			Namespace:       renovateNS,
			Labels:          labels,
			OwnerReferences: owners,
		},
		Spec: *spec,
	}
}

func (a *App) lockRefreshDue() {
	for _, proj := range a.projectList() {
		if !a.enabled(proj) {
			continue
		}
		func() {
			defer func() {
				if r := recover(); r != nil {
					logf("mise à jour de sécurité du fichier de verrouillage de %s : %v", proj.Name, r)
				}
			}()
			if err := a.lockRefreshProject(proj); err != nil {
				logf("mise à jour de sécurité du fichier de verrouillage de %s : %v", proj.Name, err)
			}
		}()
	}
}

func (a *App) lockRefreshProject(proj *core.Project) error {
	name := proj.Name
	repo := proj.Repo
	now := time.Now().Unix()

	var fixable []core.OSVFinding
	var rec *store.LockRefresh
	var hadRec bool
	a.S.Mu.Lock()
	for _, f := range a.S.Data.VulnBaseline[name].Findings {
		if len(f.FixedVersions()) > 0 {
			fixable = append(fixable, f)
		}
	}
	if cur := a.S.Data.LockRefresh[name]; cur != nil {
		hadRec = true
		if cloned, err := store.CloneJSON(cur); err == nil {
			rec = cloned
		}
	}
	a.S.Mu.Unlock()
	if rec == nil {
		rec = &store.LockRefresh{
			Reachable: []store.LockRefreshSummary{},
			Manual:    []store.LockRefreshSummary{},
		}
	}

	if len(fixable) == 0 {
		if hadRec {
			a.S.Mu.Lock()
			delete(a.S.Data.LockRefresh, name)
			_ = a.S.Save()
			a.S.Mu.Unlock()
		}
		return nil
	}
	mainSHA, err := a.branchHead(repo, proj.DefaultBranch)
	if err != nil {
		return err
	}
	keys := make([]string, len(fixable))
	for i, f := range fixable {
		keys[i] = fmt.Sprintf("%s|%s|%s", f.ID, f.Package, f.Version)
	}
	sort.Strings(keys)

	if rec.Main != mainSHA || !sameStringSlice(rec.Keys, keys) {
		lockPath := proj.Security.OSV.Lockfile
		manifestPath := "package.json"
		if len(proj.Manifests) > 0 {
			manifestPath = proj.Manifests[0]
		}
		rawLock, hasLock, err := a.rawFile(repo, lockPath, mainSHA)
		if err != nil {
			return err
		}
		rawMan, hasMan, err := a.rawFile(repo, manifestPath, mainSHA)
		if err != nil {
			return err
		}
		var lockDoc *core.NPMLockfile
		if hasLock && strings.TrimSpace(rawLock) != "" {
			var parsed core.NPMLockfile
			if perr := json.Unmarshal([]byte(rawLock), &parsed); perr != nil {
				return perr
			}
			lockDoc = &parsed
		}
		var manDoc *core.NPMPackageJSON
		if hasMan && strings.TrimSpace(rawMan) != "" {
			var parsed core.NPMPackageJSON
			if perr := json.Unmarshal([]byte(rawMan), &parsed); perr != nil {
				return perr
			}
			manDoc = &parsed
		}
		plan := core.LockRefreshPlan(lockDoc, manDoc, fixable)
		reach := make([]store.LockRefreshSummary, 0, len(plan.Reachable))
		for _, item := range plan.Reachable {
			reach = append(reach, store.LockRefreshSummary{
				ID:      item.ID,
				Package: item.Package,
				Version: item.Version,
				Target:  item.Target,
			})
		}
		manual := make([]store.LockRefreshSummary, 0, len(plan.Manual))
		for _, item := range plan.Manual {
			manual = append(manual, store.LockRefreshSummary{
				ID:      item.ID,
				Package: item.Package,
				Version: item.Version,
				Target:  item.Target,
				Why:     item.Why,
			})
		}
		rec.Main = mainSHA
		rec.Keys = keys
		rec.Reachable = reach
		rec.Manual = manual
	}

	if len(rec.Reachable) > 0 && !a.platformPaused() {
		prs, _, err := fjDecode[[]ForgejoPR](a, "GET", fmt.Sprintf("/repos/%s/pulls", repo), nil, true, url.Values{"state": {"open"}, "limit": {"50"}}, nil)
		if err != nil {
			return err
		}
		var pr *ForgejoPR
		for i := range prs {
			if prs[i].Head != nil && prs[i].Head.Ref == a.Cfg.LockRefreshBranch {
				pr = &prs[i]
				break
			}
		}
		stale := false
		if pr != nil {
			prNum := pr.Number
			if !prHasLabel(pr, "security") {
				if err := a.addLabel(repo, prNum, "security"); err != nil {
					return err
				}
				logf("%s : PR #%d (fichier de verrouillage) étiquetée security : elle corrige %s", name, prNum, lockRefreshNames(rec.Reachable, 8))
			}
			a.S.Mu.Lock()
			if t := a.S.Data.Tasks[store.TaskKey(repo, prNum)]; t != nil {
				t.SecurityLabel = boolPtr(true)
				stale = t.State == store.TaskStateAwaitingRebase
			}
			a.S.Mu.Unlock()
			rec.PR = store.Some(prNum)
			rec.Blocked = store.Null[string]()
		} else {
			rec.PR = store.Null[int64]()
		}
		var reqAt int64
		if rec.Requested != nil {
			reqAt = rec.Requested.Int64()
		}
		if (pr == nil || stale) && now-reqAt >= int64(a.Cfg.LockRefreshRetrySeconds) {
			var cj *batchv1.CronJob
			if !a.renovateRunning() {
				cj = a.renovateCronJob()
			}
			if cj != nil && cj.Spec.Suspend != nil && *cj.Spec.Suspend {
				rec.Blocked = store.Some("Renovate est suspendu (Pause de la plateforme ou retrait de projet en cours)")
			} else if cj != nil {
				job := lockRefreshJob(cj, repo, name)
				if job == nil {
					rec.Blocked = store.Some("modèle du CronJob renovate inattendu (conteneur « renovate » absent)")
				} else if a.Kube != nil {
					if cerr := a.Kube.CreateRenovateJob(renovateNS, job); cerr != nil {
						st := k8sStatus(cerr)
						rec.Requested = store.TimestampPtr(now)
						rec.Blocked = store.Some(fmt.Sprintf("passage de Renovate refusé par Kubernetes (code %d)", st))
						logf("%s : passage de Renovate refusé par Kubernetes (code %d)", name, st)
					} else {
						rec.Requested = store.TimestampPtr(now)
						rec.Job = job.Name
						rec.Blocked = store.Null[string]()
						logf("%s : passage de Renovate demandé (%s) pour corriger %s", name, job.Name, lockRefreshNames(rec.Reachable, 8))
					}
				}
			}
		}
	}

	a.S.Mu.Lock()
	if a.S.Data.LockRefresh == nil {
		a.S.Data.LockRefresh = map[string]*store.LockRefresh{}
	}
	old := a.S.Data.LockRefresh[name]
	if old == nil || !bytes.Equal(marshalRaw(old), marshalRaw(rec)) {
		a.S.Data.LockRefresh[name] = rec
		_ = a.S.Save()
	}
	a.S.Mu.Unlock()
	return nil
}
