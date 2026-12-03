package controller

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/brainztorm/mca/code/internal/core"
	"github.com/brainztorm/mca/code/internal/store"
)

var reUIArtifactName = regexp.MustCompile(`[^A-Za-z0-9._-]`)

type uiCandidatePayload struct {
	Repo     string `json:"repo"`
	PR       int64  `json:"pr"`
	SHA      string `json:"sha"`
	Digest   string `json:"digest"`
	Pipeline int64  `json:"pipeline"`
}

func workerSecurityContext(readOnlyRoot bool) *corev1.SecurityContext {
	allowPriv := false
	runNonRoot := true
	uid := int64(10001)
	gid := int64(10001)
	sc := &corev1.SecurityContext{
		AllowPrivilegeEscalation: &allowPriv,
		RunAsNonRoot:             &runNonRoot,
		RunAsUser:                &uid,
		RunAsGroup:               &gid,
		Capabilities: &corev1.Capabilities{
			Drop: []corev1.Capability{"ALL"},
		},
		SeccompProfile: &corev1.SeccompProfile{
			Type: corev1.SeccompProfileTypeRuntimeDefault,
		},
	}
	if readOnlyRoot {
		ro := true
		sc.ReadOnlyRootFilesystem = &ro
	}
	return sc
}

func workerJob(name, kind, image string, command []string, envVars []corev1.EnvVar, cpuLimit, memLimit string, timeout int64) *batchv1.Job {
	backoff := int32(0)
	ttl := int32(7200)
	autoMount := false
	workLimit := resource.MustParse("2Gi")
	tmpLimit := resource.MustParse("1Gi")

	gate := corev1.Container{
		Name:            "netpol-gate",
		Image:           image,
		ImagePullPolicy: corev1.PullIfNotPresent,
		Command:         []string{"/usr/local/bin/mca-netpol-gate"},
		SecurityContext: workerSecurityContext(true),
		Resources: corev1.ResourceRequirements{
			Requests: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse("10m"),
				corev1.ResourceMemory: resource.MustParse("32Mi"),
			},
			Limits: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse("100m"),
				corev1.ResourceMemory: resource.MustParse("64Mi"),
			},
		},
	}
	container := corev1.Container{
		Name:            kind,
		Image:           image,
		ImagePullPolicy: corev1.PullIfNotPresent,
		Command:         command,
		Env:             envVars,
		SecurityContext: workerSecurityContext(true),
		Resources: corev1.ResourceRequirements{
			Requests: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse("250m"),
				corev1.ResourceMemory: resource.MustParse("512Mi"),
			},
			Limits: corev1.ResourceList{
				corev1.ResourceCPU:    resource.MustParse(cpuLimit),
				corev1.ResourceMemory: resource.MustParse(memLimit),
			},
		},
		VolumeMounts: []corev1.VolumeMount{
			{Name: "work", MountPath: "/workspace"},
			{Name: "tmp", MountPath: "/tmp"},
		},
	}

	return &batchv1.Job{
		TypeMeta: metav1.TypeMeta{
			APIVersion: "batch/v1",
			Kind:       "Job",
		},
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: workersNS,
			Labels: map[string]string{
				"app.kubernetes.io/part-of": "mca",
				"mca.io/worker-kind":     kind,
			},
		},
		Spec: batchv1.JobSpec{
			BackoffLimit:            &backoff,
			ActiveDeadlineSeconds:   &timeout,
			TTLSecondsAfterFinished: &ttl,
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						"mca.io/worker-kind": kind,
					},
				},
				Spec: corev1.PodSpec{
					ServiceAccountName:           "mca-worker-sa",
					AutomountServiceAccountToken: &autoMount,
					RestartPolicy:                corev1.RestartPolicyNever,
					HostNetwork:                  false,
					HostPID:                      false,
					InitContainers:               []corev1.Container{gate},
					Containers:                   []corev1.Container{container},
					Volumes: []corev1.Volume{
						{Name: "work", VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{SizeLimit: &workLimit}}},
						{Name: "tmp", VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{SizeLimit: &tmpLimit}}},
					},
				},
			},
		},
	}
}

// newWorkerLocked crée un enregistrement de worker dans task.Workers (l'appelant tient a.S.Mu).
func newWorkerLocked(task *store.Task, kind string, ttl float64) (string, string) {
	token := core.NewToken(32)
	sum := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(sum[:])
	parts := strings.Split(task.Repo, "/")
	shortRepo := parts[len(parts)-1]
	prefix := fmt.Sprintf("%s-%s-%d", kind, shortRepo, task.PR)
	if len(prefix) > 48 {
		prefix = prefix[:48]
	}
	prefix = strings.ReplaceAll(strings.ToLower(prefix), "_", "-")
	name := fmt.Sprintf("%s-%s", prefix, tokenHash[:12])
	var shaCopy *string
	if task.HeadSHA != nil {
		shaCopy = strPtr(*task.HeadSHA)
	}
	if task.Workers == nil {
		task.Workers = map[string]*store.WorkerRecord{}
	}
	task.Workers[name] = &store.WorkerRecord{
		Kind:     kind,
		TokenSHA: tokenHash,
		Expires:  nowF() + ttl + 300,
		SHA:      store.NullableFromPtr(shaCopy),
		Consumed: store.Some(false),
		Created:  store.Timestamp(time.Now().Unix()),
	}
	return name, token
}

func (a *App) llmEnv(model string) []corev1.EnvVar {
	return []corev1.EnvVar{
		{Name: "OMLX_BASE_URL", Value: a.Cfg.OMLXBaseURL},
		{Name: "OMLX_MODEL", Value: model},
		{
			Name: "OMLX_API_KEY",
			ValueFrom: &corev1.EnvVarSource{
				SecretKeyRef: &corev1.SecretKeySelector{
					LocalObjectReference: corev1.LocalObjectReference{Name: "omlx-credentials"},
					Key:                  "api-key",
				},
			},
		},
		{Name: "MAX_AGENT_STEPS", Value: strconv.Itoa(a.Cfg.MaxAgentSteps)},
		{Name: "AGENT_TIMEOUT_SECONDS", Value: strconv.Itoa(a.Cfg.AgentTimeoutSeconds)},
		{Name: "MCA_URL", Value: "http://mca-controller.mca-system.svc.cluster.local:8000"},
		{Name: "HOME", Value: "/tmp"},
	}
}

func retryFailure(task *store.Task) *store.FailureInfo {
	if pf := task.PendingFailure.Ptr(); pf != nil {
		return pf
	}
	if task.LastFailure != nil {
		return task.LastFailure
	}
	return &store.FailureInfo{
		Step:  "retry",
		Class: core.FailureClassCode,
		Logs:  "",
	}
}

func createTarGzWithoutGit(srcDir, dstPath string) (retErr error) {
	f, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()
	gw := gzip.NewWriter(f)
	defer func() {
		if cerr := gw.Close(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()
	tw := tar.NewWriter(gw)
	defer func() {
		if cerr := tw.Close(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	return filepath.Walk(srcDir, func(path string, info os.FileInfo, werr error) error {
		if werr != nil {
			return werr
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		slashRel := filepath.ToSlash(rel)
		for _, part := range strings.Split(slashRel, "/") {
			if part == ".git" {
				if info.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
		}
		var linkTarget string
		if info.Mode()&os.ModeSymlink != 0 {
			linkTarget, err = os.Readlink(path)
			if err != nil {
				return err
			}
		}
		hdr, err := tar.FileInfoHeader(info, linkTarget)
		if err != nil {
			return err
		}
		hdr.Name = "./" + slashRel
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if info.Mode().IsRegular() {
			rf, err := os.Open(path)
			if err != nil {
				return err
			}
			_, copyErr := io.Copy(tw, rf)
			closeErr := rf.Close()
			if copyErr != nil {
				return copyErr
			}
			if closeErr != nil {
				return closeErr
			}
		}
		return nil
	})
}

func (a *App) repairFailed(task *store.Task, spec *store.JobSpec, reason string) {
	proj := a.projectByRepo(task.Repo)
	step := ""
	if spec != nil && spec.Failure != nil {
		step = spec.Failure.Step
	}
	if step == "quality-gate" && securityFirst(task, proj) {
		a.S.Mu.Lock()
		task.QualityWaiver = strVal(task.HeadSHA)
		task.State = store.TaskStateAwaitingCI
		a.S.Event(task, store.HistoryEvent{
			Event:  "quality-waived",
			Reason: core.SliceRunes(reason, 200),
		})
		_ = a.S.Save()
		repo := task.Repo
		pl := int64Val(task.Pipeline)
		a.S.Mu.Unlock()
		if _, err := a.restartPipeline(repo, pl); err == nil {
			return
		} else {
			reason = fmt.Sprintf("%s ; relance du pipeline impossible (%v)", reason, err)
		}
	}
	a.escalate(task, reason, "", false)
}

func (a *App) startRepair(task *store.Task, failure *store.FailureInfo) {
	if a.platformPaused() {
		a.S.Mu.Lock()
		first := task.State != store.TaskStateQueuedFix || !boolVal(task.PauseHeld)
		task.State = store.TaskStateQueuedFix
		task.PendingFailure = store.NullableFromPtr(failure)
		task.PauseHeld = boolPtr(true)
		if first {
			a.S.Event(task, store.HistoryEvent{Event: "fix-held", Reason: "plateforme en pause : réparation à la sortie de la Pause"})
		}
		_ = a.S.Save()
		a.S.Mu.Unlock()
		return
	}
	a.S.Mu.Lock()
	if boolVal(task.PauseHeld) {
		task.PauseHeld = nil
	}
	a.S.Mu.Unlock()

	if blocker := a.securityBlocker(task); blocker != nil {
		a.waitForSecurity(task, blocker, "reparation", failure, 0)
		return
	}
	proj := a.projectByRepo(task.Repo)
	a.S.Mu.Lock()
	att := task.Attempts
	a.S.Mu.Unlock()
	ceiling := int(att) >= a.Cfg.MaxFixAttempts
	if !ceiling {
		busy := a.runningJobs("repair")
		a.S.Mu.Lock()
		if busy >= a.Cfg.MaxConcurrentFixes {
			task.State = store.TaskStateQueuedFix
			task.PendingFailure = store.NullableFromPtr(failure)
			a.S.Event(task, store.HistoryEvent{Event: "fix-queued"})
			_ = a.S.Save()
			a.S.Mu.Unlock()
			return
		}
		a.S.Mu.Unlock()
	}
	if ceiling {
		a.escalate(task, fmt.Sprintf("plafond de %d tentatives de correction atteint", a.Cfg.MaxFixAttempts), "", false)
		return
	}

	repo := task.Repo
	pr := task.PR
	sha := strVal(task.HeadSHA)
	if err := a.addLabel(repo, pr, a.Cfg.StopUpdatingLabel); err != nil {
		panic(err)
	}
	if a.renovateRunning() {
		a.S.Mu.Lock()
		task.State = store.TaskStateRetryFix
		task.RetryAt = float64Ptr(float64(time.Now().Unix() + int64(a.Cfg.InfraRetryDelaySeconds)))
		task.PendingFailure = store.NullableFromPtr(failure)
		if !boolVal(task.WaitingRenovate) {
			task.WaitingRenovate = boolPtr(true)
			a.S.Event(task, store.HistoryEvent{
				Event:  "fix-deferred",
				Reason: "passage de Renovate en cours : réparation reportée au tour suivant",
			})
		}
		_ = a.S.Save()
		a.S.Mu.Unlock()
		return
	}
	a.S.Mu.Lock()
	if boolVal(task.WaitingRenovate) {
		task.WaitingRenovate = boolPtr(false)
	}
	a.S.Mu.Unlock()

	prj, err := a.getPR(repo, pr)
	if err != nil {
		panic(err)
	}
	headSHA := ""
	if prj.Head != nil {
		headSHA = prj.Head.SHA
	}
	if headSHA != sha || prj.State != "open" {
		a.S.Mu.Lock()
		task.State = store.TaskStateObsolete
		a.S.Event(task, store.HistoryEvent{
			Event:  "fix-aborted",
			Reason: "branche modifiée avant le lancement de l'agent",
		})
		_ = a.S.Save()
		a.S.Mu.Unlock()
		return
	}

	work, err := os.MkdirTemp("", "snap-*")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(work) }()
	repoDir := filepath.Join(work, "repo")
	if _, _, _, err := a.gitCmd("", true, "clone", "--quiet", fmt.Sprintf("%s/%s.git", a.Cfg.ForgejoGit, repo), repoDir); err != nil {
		panic(err)
	}
	if _, _, _, err := a.gitCmd(repoDir, true, "checkout", "--quiet", sha); err != nil {
		panic(err)
	}
	bundlesDir := filepath.Join(a.Cfg.StateDir, "bundles")
	if err := os.MkdirAll(bundlesDir, 0o755); err != nil {
		panic(err)
	}
	bundle := filepath.Join(bundlesDir, fmt.Sprintf("%s-%d-%s.tgz", strings.ReplaceAll(repo, "/", "_"), pr, core.SliceRunes(sha, 12)))
	if err := createTarGzWithoutGit(repoDir, bundle); err != nil {
		panic(err)
	}

	_, diffRaw, err := a.fj("GET", fmt.Sprintf("/repos/%s/pulls/%d.diff", repo, pr), nil, true, nil, nil)
	if err != nil {
		panic(err)
	}
	repairTimeout := float64(proj.Limits.RepairTimeoutSeconds)
	uiTest := core.RepairUISettings(proj)

	failStep := ""
	var failCls core.FailureClass
	var failExit *int
	failLogsRaw := ""
	if failure != nil {
		failStep = failure.Step
		failCls = failure.Class
		failExit = failure.ExitCode
		failLogsRaw = failure.Logs
	}
	failLogs := core.FilterLogs(failLogsRaw, 12000)
	failCopy := &store.FailureInfo{
		Step:     failStep,
		Class:    failCls,
		ExitCode: failExit,
		Logs:     failLogs,
	}
	modifiable := append([]string(nil), proj.Paths.AgentModifiable...)
	if modifiable == nil {
		modifiable = []string{}
	}
	forbidden := core.ProtectedPatterns(proj, a.defaults())
	if forbidden == nil {
		forbidden = []string{}
	}
	contract := &store.JobSpecContract{
		Install:    proj.Build.Install,
		Test:       proj.Build.Test,
		Modifiable: modifiable,
		Forbidden:  forbidden,
		UITest:     uiTest,
	}

	a.S.Mu.Lock()
	name, token := newWorkerLocked(task, "repair", repairTimeout)
	nextAtt := task.Attempts + 1
	var pipeCopy *int64
	if task.Pipeline != nil {
		pipeCopy = int64Ptr(*task.Pipeline)
	}
	spec := &store.JobSpec{
		Repo:        repo,
		PR:          pr,
		SHA:         sha,
		Pipeline:    store.NullableFromPtr(pipeCopy),
		Attempt:     nextAtt,
		MaxAttempts: int64(a.Cfg.MaxFixAttempts),
		Failure:     failCopy,
		UpdateDiff:  core.FilterLogs(string(diffRaw), 20000),
		Contract:    contract,
		Bundle:      bundle,
	}
	if task.JobsSpec == nil {
		task.JobsSpec = map[string]*store.JobSpec{}
	}
	task.JobsSpec[name] = spec
	task.Attempts = nextAtt
	task.ActiveJob = strPtr(name)
	task.State = store.TaskStateFixing
	task.PendingFailure = store.Null[store.FailureInfo]()
	task.LastFailure = &store.FailureInfo{
		Step:     failStep,
		Class:    failCls,
		ExitCode: failExit,
		Logs:     failLogsRaw,
	}
	a.S.Event(task, store.HistoryEvent{
		Event:   "repair-job",
		Job:     name,
		Attempt: int64Ptr(nextAtt),
	})
	_ = a.S.Save()
	a.S.Mu.Unlock()

	envVars := append(a.llmEnv(a.Cfg.OMLXCodeModel),
		corev1.EnvVar{Name: "MCA_JOB_TOKEN", Value: token},
		corev1.EnvVar{Name: "MCA_JOB_NAME", Value: name},
	)
	imgKey := "repair_node"
	if uiTest != nil {
		imgKey = "ui_runner"
	}
	mem := proj.Limits.RepairMemory
	if uiTest != nil && mem == "2Gi" {
		mem = "3Gi"
	}
	cpu := proj.Limits.RepairCPU
	ddl := int64(a.Cfg.AgentTimeoutSeconds)
	if int64(repairTimeout) < ddl {
		ddl = int64(repairTimeout)
	}
	job := workerJob(name, "repair", core.LocalImage(imgKey), []string{"/usr/local/bin/mca-worker-repair"}, envVars, cpu, mem, ddl)
	if a.Kube != nil {
		if err := a.Kube.CreateJob(workersNS, job); err != nil {
			panic(err)
		}
	}
	login := ""
	if prj.User != nil {
		login = prj.User.Login
	}
	msg := core.RepairStartedComment(
		failStep,
		failCls,
		int(nextAtt), a.Cfg.MaxFixAttempts,
		core.FailureExcerpt(failLogs, 8, 200),
		a.actorOf(login) == core.PolicyActorRenovate,
	)
	if cerr := a.comment(repo, pr, msg); cerr != nil {
		logf("%s#%d : commentaire de lancement de réparation non posté : %v", repo, pr, cerr)
	}
}

func (a *App) workerTask(r *Request) *Response {
	task, _, jname, ok := a.workerFor(r, "repair")
	if !ok {
		return Err(401, "error", "jeton de job invalide")
	}
	a.S.Mu.Lock()
	orig := task.JobsSpec[jname]
	var spec *store.JobSpec
	if orig != nil {
		if cloned, err := store.CloneJSON(orig); err == nil {
			spec = cloned
		}
	}
	a.S.Mu.Unlock()
	if spec == nil {
		panic("spec introuvable pour " + jname)
	}
	spec.Bundle = ""
	return J(200, spec)
}

func (a *App) workerSnapshot(r *Request) *Response {
	task, _, jname, ok := a.workerFor(r, "repair")
	if !ok {
		return Err(401, "error", "jeton de job invalide")
	}
	a.S.Mu.Lock()
	bundle := ""
	if spec := task.JobsSpec[jname]; spec != nil {
		bundle = spec.Bundle
	}
	a.S.Mu.Unlock()
	if bundle == "" {
		return Err(410, "error", "archive du code supprimée (Job terminé)")
	}
	raw, err := os.ReadFile(bundle)
	if err != nil {
		return Err(410, "error", "archive du code supprimée (Job terminé)")
	}
	return &Response{Status: 200, Type: "application/gzip", Body: raw}
}

func (a *App) validateAndPublish(task *store.Task, spec *store.JobSpec, diff string) (bool, string) {
	proj := a.projectByRepo(task.Repo)
	repo := task.Repo
	pr := task.PR
	sha := spec.SHA
	if len(diff) > maxPatchBytes {
		return false, "diff trop volumineux"
	}
	files := core.DiffFiles(diff)
	if len(files) == 0 {
		return false, "diff vide"
	}
	problems := core.CheckPaths(files, proj, a.defaults(), core.PolicyActorAgent, nil)
	for _, l := range core.NeutralizedTests(diff) {
		problems = append(problems, "neutralisation suspecte : "+l)
	}
	for _, h := range core.ScanSecrets(diff, a.secretValues()) {
		problems = append(problems, fmt.Sprintf("secret détecté (%s)", h))
	}
	if len(problems) > 0 {
		if len(problems) > 8 {
			problems = problems[:8]
		}
		return false, strings.Join(problems, "; ")
	}
	prj, err := a.getPR(repo, pr)
	if err != nil {
		panic(err)
	}
	headSHA := ""
	headRef := ""
	if prj.Head != nil {
		headSHA = prj.Head.SHA
		headRef = prj.Head.Ref
	}
	if prj.State != "open" || headSHA != sha {
		return false, "diff obsolète : la branche distante a changé, rien n'est publié"
	}
	work, err := os.MkdirTemp("", "pub-*")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(work) }()

	if _, _, _, err := a.gitCmd("", true, "clone", "--quiet", fmt.Sprintf("%s/%s.git", a.Cfg.ForgejoGit, repo), work, "--branch", headRef); err != nil {
		panic(err)
	}
	_, curHead, _, err := a.gitCmd(work, true, "rev-parse", "HEAD")
	if err != nil {
		panic(err)
	}
	if strings.TrimSpace(curHead) != sha {
		return false, "diff obsolète (HEAD distant ≠ SHA analysé)"
	}
	pf := filepath.Join(work, "patch.diff")
	if err := os.WriteFile(pf, []byte(diff), 0o644); err != nil {
		panic(err)
	}
	rc, _, _, err := a.gitCmd(work, false, "apply", "--check", pf)
	if err != nil {
		panic(err)
	}
	if rc != 0 {
		return false, "le diff ne s'applique pas proprement"
	}
	manifests := proj.Manifests
	lockfiles := proj.Lockfiles
	before := map[string]string{}
	for _, p := range append(append([]string(nil), manifests...), lockfiles...) {
		full := filepath.Join(work, p)
		if b, rerr := os.ReadFile(full); rerr == nil {
			before[p] = string(b)
		}
	}
	if _, _, _, err := a.gitCmd(work, true, "apply", pf); err != nil {
		panic(err)
	}
	_ = os.Remove(pf)

	for _, p := range manifests {
		braw, ok := before[p]
		if !ok {
			continue
		}
		araw, err := os.ReadFile(filepath.Join(work, p))
		if err != nil {
			panic(err)
		}
		var bd, ad core.NPMPackageJSON
		if err := json.Unmarshal([]byte(braw), &bd); err != nil {
			panic(err)
		}
		if err := json.Unmarshal(araw, &ad); err != nil {
			panic(err)
		}
		if core.ScriptsChanged(&bd, &ad) {
			return false, fmt.Sprintf("%s: modification de 'scripts' interdite", p)
		}
		var lockPairs []core.LockPair
		for _, lp := range lockfiles {
			var bl, al *core.NPMLockfile
			if rawB := strings.TrimSpace(before[lp]); rawB != "" {
				var parsed core.NPMLockfile
				if perr := json.Unmarshal([]byte(rawB), &parsed); perr == nil {
					bl = &parsed
				}
			}
			if rawA, rerr := os.ReadFile(filepath.Join(work, lp)); rerr == nil && len(strings.TrimSpace(string(rawA))) > 0 {
				var parsed core.NPMLockfile
				if perr := json.Unmarshal(rawA, &parsed); perr == nil {
					al = &parsed
				}
			}
			lockPairs = append(lockPairs, core.LockPair{Before: bl, After: al})
		}
		if dg := core.DetectDowngradesAll(&bd, &ad, lockPairs); len(dg) > 0 {
			if len(dg) > 5 {
				dg = dg[:5]
			}
			return false, "rétrogradation interdite : " + strings.Join(dg, ", ")
		}
		if added := core.DetectAddedDependenciesAll(&bd, &ad, lockPairs); len(added) > 0 {
			if len(added) > 5 {
				added = added[:5]
			}
			return false, "ajout de dépendance interdit à l'agent : " + strings.Join(added, ", ")
		}
	}

	if _, _, _, err := a.gitCmd(work, true, "add", "-A"); err != nil {
		panic(err)
	}
	_, cachedOut, _, err := a.gitCmd(work, true, "diff", "--cached", "--name-only")
	if err != nil {
		panic(err)
	}
	var pubFiles []string
	for _, line := range strings.Split(cachedOut, "\n") {
		if strings.TrimSpace(line) != "" {
			pubFiles = append(pubFiles, line)
		}
	}
	a.S.Mu.Lock()
	spec.PublishedFiles = pubFiles
	a.S.Mu.Unlock()

	failStep := ""
	failLogs := ""
	if spec.Failure != nil {
		failStep = spec.Failure.Step
		failLogs = spec.Failure.Logs
	}
	msg := core.FixCommitMessage(
		int(spec.Attempt), int(spec.MaxAttempts), repo, int(pr),
		failStep, sha, pubFiles,
		core.FailureExcerpt(failLogs, 8, 200),
		a.Cfg.OMLXCodeModel,
	)
	if _, _, _, err := a.gitCmd(work, true, "commit", "-m", msg); err != nil {
		panic(err)
	}
	_, newSHAOut, _, err := a.gitCmd(work, true, "rev-parse", "HEAD")
	if err != nil {
		panic(err)
	}
	newSHA := strings.TrimSpace(newSHAOut)
	prc, _, _, err := a.gitCmd(work, false, "push", "origin", "HEAD:refs/heads/"+headRef)
	if err != nil {
		panic(err)
	}
	if prc != 0 {
		return false, "push refusé (branche modifiée entre-temps) : diff non publié"
	}
	return true, newSHA
}

func rawReasonText(raw json.RawMessage, missingDefault string) string {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return missingDefault
	}
	if trimmed == "null" {
		return "None"
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return s
	}
	return trimmed
}

func (a *App) workerPatch(r *Request) *Response {
	task, rec, jname, ok := a.workerFor(r, "repair")
	if ok {
		defer func() {
			a.S.Mu.Lock()
			consumed := rec.IsConsumed()
			a.S.Mu.Unlock()
			if consumed {
				a.compactJobSpec(task, jname)
			}
		}()
	}
	req, err := DecodeJSON[WorkerPatchRequest](r)
	if err != nil {
		panic(err)
	}
	return a.workerPatchReport(task, rec, jname, ok, req)
}

func (a *App) uiPatchMissing(task *store.Task, rec *store.WorkerRecord, name string, spec *store.JobSpec, reason string) *Response {
	step := ""
	if spec.Failure != nil {
		step = spec.Failure.Step
	}
	sha := spec.SHA
	proj := a.projectByRepo(task.Repo)

	var eligible bool
	var waiver *store.UIRepairWaiver

	a.S.Mu.Lock()
	pipeline := spec.Pipeline.Ptr()
	if pipeline == nil {
		pipeline = task.Pipeline
	}
	if rec.IsConsumed() {
		a.S.Mu.Unlock()
		return Err(409, "error", "rapport déjà reçu")
	}
	rec.Consumed = store.Some(true)
	if strVal(task.ActiveJob) != name || strVal(task.HeadSHA) != sha || !sameOptInt64(task.Pipeline, pipeline) {
		_ = a.S.Save()
		a.S.Mu.Unlock()
		return Err(409, "error", "rapport de réparation obsolète")
	}
	task.ActiveJob = nil
	rec.Outcome = "no_patch"

	count := 0
	for k, w := range task.Workers {
		if w == nil || w.Outcome != "no_patch" || strVal(w.SHA.Ptr()) != sha {
			continue
		}
		js := task.JobsSpec[k]
		if js != nil && js.Failure != nil && js.Failure.Step == step {
			jp := js.Pipeline.Ptr()
			if jp == nil {
				jp = pipeline
			}
			if sameOptInt64(jp, pipeline) {
				count++
			}
		}
	}
	att := task.Attempts
	a.S.Event(task, store.HistoryEvent{
		Event:   "repair-no-patch",
		Reason:  core.SliceRunes(reason, 200),
		Attempt: int64Ptr(att),
		Step:    step,
	})
	if int(att) < a.Cfg.MaxFixAttempts {
		task.State = store.TaskStateRetryFix
		task.RetryAt = float64Ptr(float64(time.Now().Unix() + int64(a.infraRetryDelay(1))))
		_ = a.S.Save()
		a.S.Mu.Unlock()
		return J(200, OrderedJSON{{Key: "accepted", Value: "nouvelle tentative planifiée"}})
	}
	var sec *store.SecurityResult
	if task.Results != nil {
		sec = task.Results.Security
	}
	pol := core.PolicyFor(proj, task.Actor)
	stepTolerated := false
	for _, s := range pol.ToleratedSteps {
		if string(s) == step {
			stepTolerated = true
			break
		}
	}
	eligible = count >= a.Cfg.MaxFixAttempts && securityFirst(task, proj) &&
		sec != nil && strVal(sec.SHA) == sha &&
		(sec.Verdict == "pass" || sec.Verdict == "degraded") &&
		stepTolerated
	if eligible {
		waiver = &store.UIRepairWaiver{
			SHA:      sha,
			Step:     step,
			Pipeline: int64Val(pipeline),
			Reason:   core.SliceRunes(reason, 300),
			Dispatch: "pending",
		}
		if task.Results == nil {
			task.Results = &store.TaskResults{}
		}
		task.Results.UIRepairWaiver = waiver
		task.State = store.TaskStateAwaitingCI
		a.S.Event(task, store.HistoryEvent{
			Event:    "ui-repair-waived",
			Step:     step,
			Pipeline: pipeline,
		})
	}
	_ = a.S.Save()
	a.S.Mu.Unlock()

	if eligible {
		a.resumeUIRestart(task, waiver)
	} else {
		a.escalate(task, reason, "", false)
	}
	return J(200, OrderedJSON{{Key: "accepted", Value: "aucun diff"}})
}

func (a *App) resumeUIRestart(task *store.Task, waiver *store.UIRepairWaiver) {
	repo := task.Repo
	sha := waiver.SHA
	source := waiver.Pipeline
	prj, err := a.getPR(repo, task.PR)
	if err != nil {
		panic(err)
	}
	headSHA := ""
	if prj.Head != nil {
		headSHA = prj.Head.SHA
	}
	var send bool
	a.S.Mu.Lock()
	if task.Results == nil || task.Results.UIRepairWaiver != waiver || waiver.Dispatch == "confirmed" {
		a.S.Mu.Unlock()
		return
	}
	if strVal(task.HeadSHA) != sha || prj.State != "open" || headSHA != sha {
		task.Results.UIRepairWaiver = nil
		if strVal(task.HeadSHA) == sha {
			task.State = store.TaskStateObsolete
		}
		_ = a.S.Save()
		a.S.Mu.Unlock()
		return
	}
	send = waiver.Dispatch == "pending" && int64Val(task.Pipeline) == source
	if send {
		waiver.Dispatch = "sent"
		waiver.SentAt = store.Timestamp(time.Now().Unix())
		_ = a.S.Save()
	}
	a.S.Mu.Unlock()

	var child int64
	if send {
		c, rerr := a.restartPipeline(repo, source)
		if rerr != nil {
			return
		}
		child = c
	} else {
		rv, _, rerr := wpDecode[WoodpeckerRepo](a, "GET", "/repos/lookup/"+repo, nil, nil, nil)
		if rerr != nil {
			panic(rerr)
		}
		rows, _, rerr := wpDecode[[]WoodpeckerPipeline](a, "GET", fmt.Sprintf("/repos/%d/pipelines", rv.ID), nil, url.Values{"page": {"1"}, "perPage": {"50"}}, nil)
		if rerr != nil {
			panic(rerr)
		}
		for i := range rows {
			if rows[i].Parent == source && rows[i].EffectiveSHA() == sha {
				child = rows[i].Number
				break
			}
		}
	}

	escalateNow := false
	a.S.Mu.Lock()
	if task.Results == nil || task.Results.UIRepairWaiver != waiver || waiver.Dispatch != "sent" {
		a.S.Mu.Unlock()
		return
	}
	if child != 0 {
		waiver.Dispatch = "confirmed"
		waiver.Child = child
		_ = a.S.Save()
		a.S.Mu.Unlock()
		return
	}
	sentAt := float64(waiver.SentAt)
	if send || nowF()-sentAt <= 300 {
		a.S.Mu.Unlock()
		return
	}
	waiver.Dispatch = "unconfirmed"
	_ = a.S.Save()
	escalateNow = true
	a.S.Mu.Unlock()

	if escalateNow {
		a.escalate(task, "relance du pipeline d'interface non confirmée par Woodpecker", "", false)
	}
}

func (a *App) workerPatchReport(task *store.Task, rec *store.WorkerRecord, jname string, ok bool, body WorkerPatchRequest) *Response {
	if !ok {
		return Err(401, "error", "jeton de job invalide")
	}
	a.S.Mu.Lock()
	spec := task.JobsSpec[jname]
	a.S.Mu.Unlock()
	if spec == nil {
		panic("spec introuvable : " + jname)
	}
	failStep := ""
	if spec.Failure != nil {
		failStep = spec.Failure.Step
	}
	uiFailure := tolerableSteps[core.TolerableStep(failStep)]
	if uiFailure && body.Status == "no_patch" {
		reason := rawReasonText(body.Reason, "aucun correctif")
		return a.uiPatchMissing(task, rec, jname, spec, reason)
	}

	a.S.Mu.Lock()
	if rec.IsConsumed() {
		a.S.Mu.Unlock()
		return Err(409, "error", "rapport déjà reçu")
	}
	rec.Consumed = store.Some(true)
	specPipeline := spec.Pipeline.Ptr()
	if specPipeline == nil {
		specPipeline = task.Pipeline
	}
	if uiFailure && (strVal(task.ActiveJob) != jname || strVal(task.HeadSHA) != spec.SHA || !sameOptInt64(task.Pipeline, specPipeline)) {
		_ = a.S.Save()
		a.S.Mu.Unlock()
		return Err(409, "error", "rapport de réparation obsolète")
	}
	task.ActiveJob = nil
	_ = a.S.Save()
	a.S.Mu.Unlock()

	if body.Status == "infra" {
		reasonText := rawReasonText(body.Reason, "None")
		a.S.Mu.Lock()
		task.Attempts--
		task.InfraRetries++
		ir := task.InfraRetries
		a.S.Event(task, store.HistoryEvent{Event: "repair-infra", Reason: reasonText})
		if int(ir) <= a.Cfg.InfraRetryLimit {
			task.State = store.TaskStateRetryFix
			task.RetryAt = float64Ptr(float64(time.Now().Unix() + int64(2*a.infraRetryDelay(int(ir)))))
			_ = a.S.Save()
			a.S.Mu.Unlock()
			return J(200, OrderedJSON{{Key: "accepted", Value: "retry planifié, aucun commit"}})
		}
		a.S.Mu.Unlock()
		a.repairFailed(task, spec, fmt.Sprintf("agent injoignable/indisponible (%s) après %d essais techniques ; aucun commit effectué", reasonText, a.Cfg.InfraRetryLimit))
		return J(200, OrderedJSON{{Key: "accepted", Value: "escaladé"}})
	}

	if body.Status != "patch" || body.Diff == "" {
		reasonDetail := rawReasonText(body.Reason, "sans détail")
		reason := fmt.Sprintf("l'agent n'a produit aucun correctif (%s)", reasonDetail)
		a.S.Mu.Lock()
		att := task.Attempts
		a.S.Mu.Unlock()
		if int(att) < a.Cfg.MaxFixAttempts && failStep != "quality-gate" {
			a.S.Mu.Lock()
			task.State = store.TaskStateRetryFix
			task.RetryAt = float64Ptr(float64(time.Now().Unix() + int64(a.infraRetryDelay(1))))
			a.S.Event(task, store.HistoryEvent{
				Event:   "repair-no-patch",
				Reason:  core.SliceRunes(reason, 200),
				Attempt: int64Ptr(att),
			})
			_ = a.S.Save()
			repo := task.Repo
			pr := task.PR
			a.S.Mu.Unlock()
			cmsg := fmt.Sprintf("**MCA : la tentative %d/%d de réparation n'a pas abouti** (%s). Nouvelle tentative dans quelques secondes ; aucun commit n'a été publié.", att, a.Cfg.MaxFixAttempts, reason)
			if cerr := a.comment(repo, pr, cmsg); cerr != nil {
				logf("%s#%d : commentaire de nouvelle tentative non posté : %v", repo, pr, cerr)
			}
			return J(200, OrderedJSON{{Key: "accepted", Value: "nouvelle tentative planifiée"}})
		}
		finalReason := reason
		if int(att) >= a.Cfg.MaxFixAttempts {
			finalReason = fmt.Sprintf("%s ; plafond de %d tentatives atteint", reason, a.Cfg.MaxFixAttempts)
		}
		a.repairFailed(task, spec, finalReason)
		return J(200, OrderedJSON{{Key: "accepted", Value: "aucun diff"}})
	}

	pubOK, msg := a.validateAndPublish(task, spec, body.Diff)
	a.S.Mu.Lock()
	if pubOK {
		task.HeadSHA = strPtr(msg)
		task.FixSHAs = append(task.FixSHAs, msg)
		task.FixSignatures = append(task.FixSignatures, core.DiffSignature(body.Diff))
		task.State = store.TaskStateAwaitingCI
		task.Results = &store.TaskResults{}
		a.S.Event(task, store.HistoryEvent{
			Event:   "fix-published",
			SHA:     core.SliceRunes(msg, 12),
			Attempt: int64Ptr(task.Attempts),
		})
		_ = a.S.Save()
	} else {
		a.S.Event(task, store.HistoryEvent{Event: "fix-rejected", Reason: msg})
		_ = a.S.Save()
	}
	repo := task.Repo
	pr := task.PR
	pubFiles := append([]string(nil), spec.PublishedFiles...)
	specAtt := spec.Attempt
	specMax := spec.MaxAttempts
	a.S.Mu.Unlock()

	if pubOK {
		cmsg := core.FixPublishedComment(int(specAtt), int(specMax), msg, pubFiles)
		if cerr := a.comment(repo, pr, cmsg); cerr != nil {
			logf("%s#%d : commentaire de publication non posté : %v", repo, pr, cerr)
		}
		return J(200, OrderedJSON{{Key: "published", Value: msg}})
	}
	if strings.HasPrefix(msg, "diff obsolète") {
		a.S.Mu.Lock()
		if task.State != store.TaskStateQueuedFix {
			task.State = store.TaskStateObsolete
		}
		_ = a.S.Save()
		a.S.Mu.Unlock()
	} else {
		a.repairFailed(task, spec, "correctif rejeté par la politique : "+msg)
	}
	return Err(422, "rejected", msg)
}

// ---------------------------------------------------------------------------------------------- Agent UI (C-033 à C-036)

func (a *App) uiAgentRequest(r *Request) *Response {
	if !a.authOK(r) {
		return unauthorized()
	}
	req, err := DecodeJSON[UIAgentBodyRequest](r)
	if err != nil {
		panic(err)
	}
	proj, repo, pr := a.fetchCtx(req.Repo, req.PR)
	if proj == nil {
		return Err(403, "error", "dépôt ou PR inconnu")
	}

	var name, token string
	var uiTimeout float64
	var journeys []core.UIJourney

	a.S.Mu.Lock()
	t := a.S.Task(repo, pr)
	pv := t.Preview
	if pv == nil || pv.Digest != req.Digest || pv.URL != req.URL ||
		pv.SHA != req.SHA || pv.Pipeline != req.Pipeline.Value {
		a.S.Mu.Unlock()
		return Err(409, "error", "candidat/préproduction ne correspondent pas")
	}
	if !core.UIAIEnabled(proj) {
		a.S.Mu.Unlock()
		return J(200, OrderedJSON{{Key: "job", Value: nil}, {Key: "skipped", Value: true}})
	}
	required := true
	if proj.UI != nil && proj.UI.AI != nil && proj.UI.AI.Required != nil {
		required = *proj.UI.AI.Required
	}
	if !required && a.Cfg.OMLXUIModel == "" {
		if t.Results == nil {
			t.Results = &store.TaskResults{}
		}
		t.Results.UIAI = &store.UIAIResult{Verdict: "skipped"}
		_ = a.S.Save()
		a.S.Mu.Unlock()
		return J(200, OrderedJSON{{Key: "job", Value: nil}, {Key: "skipped", Value: true}})
	}
	uiTimeout = float64(proj.Limits.UITimeoutSeconds)
	name, token = newWorkerLocked(t, "ui", uiTimeout)
	t.UIJob = name
	if t.Pipeline != nil {
		t.Workers[name].Pipeline = int64Ptr(*t.Pipeline)
	}
	if t.Results != nil {
		t.Results.UIAI = nil
	}
	a.S.Event(t, store.HistoryEvent{Event: "ui-job", Job: name})
	_ = a.S.Save()
	if proj.UI != nil && proj.UI.AI != nil {
		journeys = proj.UI.AI.Journeys
	}
	a.S.Mu.Unlock()

	candBytes, _ := store.MarshalPythonDefaultJSON(uiCandidatePayload{
		Repo:     repo,
		PR:       pr,
		SHA:      req.SHA,
		Digest:   req.Digest,
		Pipeline: req.Pipeline.Value,
	})
	journeysBytes, _ := store.MarshalPythonDefaultJSON(journeys)
	envVars := append(a.llmEnv(a.Cfg.OMLXUIModel),
		corev1.EnvVar{Name: "MCA_JOB_TOKEN", Value: token},
		corev1.EnvVar{Name: "TARGET_URL", Value: req.URL},
		corev1.EnvVar{Name: "CANDIDATE", Value: string(candBytes)},
		corev1.EnvVar{Name: "JOURNEYS", Value: string(journeysBytes)},
	)
	job := workerJob(name, "ui", core.LocalImage("ui_runner"), []string{"/usr/local/bin/mca-worker-ui"}, envVars, "1", "2Gi", int64(uiTimeout))
	if a.Kube != nil {
		if err := a.Kube.CreateJob(workersNS, job); err != nil {
			panic(err)
		}
	}
	return J(202, OrderedJSON{{Key: "job", Value: name}})
}

func currentUIWorker(task *store.Task, rec *store.WorkerRecord) bool {
	if task.Workers[task.UIJob] != rec {
		return false
	}
	if !sameOptStr(rec.SHA.Ptr(), task.HeadSHA) {
		return false
	}
	rp := rec.Pipeline
	if rp == nil {
		rp = task.Pipeline
	}
	return sameOptInt64(rp, task.Pipeline)
}

func (a *App) uiJobArtifacts(task *store.Task, rec *store.WorkerRecord, job string) string {
	key := uiArtifactKey(task.Repo, strconv.FormatInt(task.PR, 10))
	path := filepath.Join(a.Cfg.StateDir, "ui-artifacts", key, core.SliceRunes(strVal(rec.SHA.Ptr()), 12))
	if rec.Pipeline != nil {
		return filepath.Join(path, job)
	}
	return path
}

func (a *App) uiArtifact(r *Request) *Response {
	task, rec, _, ok := a.workerFor(r, "ui")
	if !ok {
		return Err(401, "error", "jeton de job invalide")
	}
	a.S.Mu.Lock()
	if rec.IsConsumed() || !currentUIWorker(task, rec) {
		a.S.Mu.Unlock()
		return Err(409, "error", "job UI obsolète")
	}
	job := task.UIJob
	dir := a.uiJobArtifacts(task, rec, job)
	a.S.Mu.Unlock()

	rawName := "artifact.bin"
	if r.Query.Has("name") {
		rawName = r.Query.Get("name")
	}
	name := core.SliceRunes(reUIArtifactName.ReplaceAllString(rawName, "_"), 80)
	if len(r.Body) > 20*1024*1024 {
		return Err(413, "error", "artefact trop gros")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), r.Body, 0o644); err != nil {
		panic(err)
	}
	return J(200, OrderedJSON{{Key: "stored", Value: name}, {Key: "bytes", Value: int64(len(r.Body))}})
}

func evaluateUIReport(proj *core.Project, task *store.Task, rep UIReportRequest) (string, string) {
	if !core.UIAIEnabled(proj) {
		return "fail", "inspection IA inactive dans le contrat du projet"
	}
	pvDigest := ""
	if task.Preview != nil {
		pvDigest = task.Preview.Digest
	}
	candSHA := ""
	candDigest := ""
	if rep.Candidate != nil {
		candSHA = rep.Candidate.SHA
		candDigest = rep.Candidate.Digest
	}
	if candSHA != strVal(task.HeadSHA) || candDigest != pvDigest {
		return "fail", "rapport ne correspond pas au candidat/digest courant"
	}
	if rep.Status != "pass" && rep.Status != "fail" && rep.Status != "inconclusive" {
		return "inconclusive", "statut du rapport invalide"
	}
	done := map[string]*UIReportJourney{}
	for i := range rep.Journeys {
		done[rep.Journeys[i].ID] = &rep.Journeys[i]
	}
	var aiJourneys []core.UIJourney
	if proj.UI != nil && proj.UI.AI != nil {
		aiJourneys = proj.UI.AI.Journeys
	}
	for _, jd := range aiJourneys {
		r := done[jd.ID]
		if r == nil || !r.Executed {
			return "inconclusive", "parcours obligatoire non exécuté : " + jd.ID
		}
		if len(r.Screenshots) == 0 {
			return "inconclusive", "aucune capture pour le parcours " + jd.ID
		}
		found := map[string]bool{}
		for _, chk := range r.Checks {
			found[chk.Text] = chk.Found
		}
		for _, must := range jd.MustObserve {
			if !found[must] {
				v := "fail"
				if rep.Status == "inconclusive" {
					v = "inconclusive"
				}
				return v, fmt.Sprintf("élément attendu non observé (%s): %s", jd.ID, must)
			}
		}
	}
	if rep.Status == "pass" && !rep.ConsoleErrorsBlocking {
		return "pass", "tous les parcours obligatoires exécutés avec preuves"
	}
	if rep.Status == "fail" || rep.ConsoleErrorsBlocking {
		return "fail", "verdict du rapport"
	}
	return "inconclusive", "verdict du rapport"
}

func (a *App) uiReport(r *Request) *Response {
	task, rec, _, ok := a.workerFor(r, "ui")
	if !ok {
		return Err(401, "error", "jeton de job invalide")
	}
	req, err := DecodeJSON[UIReportRequest](r)
	if err != nil {
		panic(err)
	}
	proj := a.projectByRepo(task.Repo)
	var sha, job, dir string
	var pipeline, pr int64
	a.S.Mu.Lock()
	if rec.IsConsumed() {
		a.S.Mu.Unlock()
		return Err(409, "error", "rapport déjà reçu")
	}
	if !currentUIWorker(task, rec) {
		a.S.Mu.Unlock()
		return Err(409, "error", "job UI obsolète")
	}
	if proj == nil || !core.UIAIEnabled(proj) {
		a.S.Mu.Unlock()
		return J(200, OrderedJSON{{Key: "verdict", Value: "skipped"}, {Key: "why", Value: "inspection inactive dans le contrat courant"}})
	}
	rec.Consumed = store.Some(true)
	sha = strVal(task.HeadSHA)
	pipeline = int64Val(task.Pipeline)
	job = task.UIJob
	pr = task.PR
	dir = a.uiJobArtifacts(task, rec, job)
	a.S.Mu.Unlock()

	var verdict, why string
	if req.Status == "infra" {
		verdict = "infra"
		why = req.Reason
	} else {
		verdict, why = evaluateUIReport(proj, task, req)
	}

	meta := []*store.EvidenceRecord{}
	uploadErr := func() error {
		var repBytes []byte
		var merr error
		if len(r.JSONRaw) > 0 {
			repBytes, merr = store.FormatPythonIndent1JSON(r.JSONRaw)
		} else {
			repBytes, merr = store.MarshalStateJSON(req)
		}
		if merr != nil {
			return merr
		}
		m0, uerr := a.uploadEvidence(proj, pr, pipeline, sha, "ui-ai-report.json", repBytes)
		if uerr != nil {
			return uerr
		}
		meta = append(meta, m0)
		files := []string{}
		if entries, derr := os.ReadDir(dir); derr == nil {
			for _, e := range entries {
				if !e.IsDir() {
					files = append(files, e.Name())
				}
			}
			sort.Strings(files)
			if len(files) > 40 {
				files = files[:40]
			}
			for _, fn := range files {
				data, rerr := os.ReadFile(filepath.Join(dir, fn))
				if rerr != nil {
					return rerr
				}
				m, uerr := a.uploadEvidence(proj, pr, pipeline, sha, "ui-ai-"+fn, data)
				if uerr != nil {
					return uerr
				}
				meta = append(meta, m)
			}
		}
		if verdict == "pass" || verdict == "fail" {
			fileSet := make(map[string]bool, len(files))
			for _, fn := range files {
				fileSet[fn] = true
			}
			for _, journey := range req.Journeys {
				for _, name := range journey.Screenshots {
					if !fileSet[name] {
						verdict = "inconclusive"
						why = "capture citée dans le rapport mais absente des preuves du job"
						break
					}
				}
				if verdict == "inconclusive" {
					break
				}
			}
		}
		return nil
	}()
	if uploadErr != nil {
		if isUpstreamErr(uploadErr) {
			verdict = "inconclusive"
			why = fmt.Sprintf("preuves non conservées : %v", uploadErr)
			meta = []*store.EvidenceRecord{}
		} else {
			panic(uploadErr)
		}
	}

	a.S.Mu.Lock()
	if !currentUIWorker(task, rec) {
		a.S.Mu.Unlock()
		return Err(409, "error", "job UI obsolète")
	}
	if task.Results == nil {
		task.Results = &store.TaskResults{}
	}
	task.Results.UIAI = &store.UIAIResult{
		Verdict:  verdict,
		Why:      why,
		Evidence: meta,
		SHA:      sha,
		Pipeline: pipeline,
	}
	a.S.Event(task, store.HistoryEvent{Event: "ui-ai", Verdict: verdict, Why: why})
	_ = a.S.Save()
	a.S.Mu.Unlock()

	return J(200, OrderedJSON{{Key: "verdict", Value: verdict}, {Key: "why", Value: why}})
}

func (a *App) uiAgentStatus(r *Request) *Response {
	if !a.authOK(r) {
		return unauthorized()
	}
	job := r.Params["job"]
	a.S.Mu.Lock()
	var task *store.Task
	for _, t := range a.S.Data.Tasks {
		if t != nil && t.UIJob == job {
			task = t
			break
		}
	}
	if task == nil {
		a.S.Mu.Unlock()
		return Err(404, "error", "job inconnu")
	}
	var res *store.UIAIResult
	if task.Results != nil && task.Results.UIAI != nil {
		if cloned, err := store.CloneJSON(task.Results.UIAI); err == nil {
			res = cloned
		}
	}
	repo := task.Repo
	consumed := false
	if w := task.Workers[job]; w != nil {
		consumed = w.IsConsumed()
	}
	a.S.Mu.Unlock()

	proj := a.projectByRepo(repo)
	if proj == nil || !core.UIAIEnabled(proj) {
		return Err(200, "verdict", "skipped", "why", "inspection inactive dans le contrat courant")
	}
	required := true
	if proj.UI != nil && proj.UI.AI != nil && proj.UI.AI.Required != nil {
		required = *proj.UI.AI.Required
	}
	optional := !required
	if res == nil {
		if a.Kube != nil {
			if j, err := a.Kube.GetJob(workersNS, job); err == nil && j.Status.Failed > 0 && !consumed {
				code := 422
				if optional {
					code = 200
				}
				return Err(code, "verdict", "inconclusive", "why", "job UI terminé sans rapport")
			}
		}
		return Err(202, "running", true)
	}
	verdict := res.Verdict
	codes := map[string]int{"pass": 200, "skipped": 200, "fail": 409, "inconclusive": 422, "infra": 422}
	code := codes[verdict]
	if optional && (verdict == "inconclusive" || verdict == "infra") {
		code = 200
	}
	return J(code, OrderedJSON{{Key: "verdict", Value: verdict}, {Key: "why", Value: res.Why}})
}
