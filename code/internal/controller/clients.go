package controller

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	batchv1 "k8s.io/api/batch/v1"

	"github.com/brainztorm/mca/code/internal/core"
	"github.com/brainztorm/mca/code/internal/store"
)

func isUpstreamErr(err error) bool {
	var ue *upstreamError
	return errors.As(err, &ue)
}

// fj effectue une requête HTTP vers l'API Forgejo.
// checkOK == false signifie "accepter tout code HTTP" ;
// len(ok) == 0 avec checkOK == true utilise (200, 201, 204).
func (a *App) fj(method, path string, ok []int, checkOK bool, params url.Values, body any) (int, []byte, error) {
	target := a.Cfg.ForgejoAPI + path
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
	req.Header.Set("Authorization", "token "+a.Cfg.ForgejoToken)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := a.http.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil, err
	}
	if checkOK {
		if len(ok) == 0 {
			ok = []int{200, 201, 204}
		}
		matched := false
		for _, s := range ok {
			if resp.StatusCode == s {
				matched = true
				break
			}
		}
		if !matched {
			text := core.SliceRunes(string(raw), 200)
			return resp.StatusCode, raw, &upstreamError{fmt.Sprintf("Forgejo %s %s -> %d: %s", method, path, resp.StatusCode, text)}
		}
	}
	return resp.StatusCode, raw, nil
}

func fjDecode[T any](a *App, method, path string, ok []int, checkOK bool, params url.Values, body any) (T, int, error) {
	var out T
	st, raw, err := a.fj(method, path, ok, checkOK, params, body)
	if err != nil {
		return out, st, err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return out, st, nil
	}
	if uerr := json.Unmarshal(raw, &out); uerr != nil {
		return out, st, uerr
	}
	return out, st, nil
}

func (a *App) sonar(method, path string, ok []int, params url.Values) (int, []byte, error) {
	if a.Cfg.SonarToken == "" {
		return 0, nil, &upstreamError{"jeton SonarQube du contrôleur non configuré"}
	}
	target := a.Cfg.SonarURL + path
	if len(params) > 0 {
		target += "?" + params.Encode()
	}
	req, err := http.NewRequest(method, target, nil)
	if err != nil {
		return 0, nil, err
	}
	req.SetBasicAuth(a.Cfg.SonarToken, "")
	resp, err := a.http.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil, err
	}
	if len(ok) == 0 {
		ok = []int{200}
	}
	for _, s := range ok {
		if resp.StatusCode == s {
			return resp.StatusCode, raw, nil
		}
	}
	text := core.SliceRunes(string(raw), 200)
	return resp.StatusCode, raw, &upstreamError{fmt.Sprintf("SonarQube %s %s -> %d: %s", method, path, resp.StatusCode, text)}
}

func sonarDecode[T any](a *App, method, path string, ok []int, params url.Values) (T, int, error) {
	var out T
	st, raw, err := a.sonar(method, path, ok, params)
	if err != nil {
		return out, st, err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return out, st, nil
	}
	if uerr := json.Unmarshal(raw, &out); uerr != nil {
		return out, st, uerr
	}
	return out, st, nil
}

func osvDecode[T any](a *App, method, path string, body any) (T, error) {
	var out T
	var rdr io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return out, err
		}
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, a.Cfg.OSVAPIURL+path, rdr)
	if err != nil {
		return out, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	cli := &http.Client{Timeout: 60 * time.Second}
	resp, err := cli.Do(req)
	if err != nil {
		return out, err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return out, err
	}
	if resp.StatusCode != 200 {
		return out, &upstreamError{fmt.Sprintf("OSV %s %s -> %d", method, path, resp.StatusCode)}
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, err
	}
	return out, nil
}

func (a *App) restartPipeline(repo string, number int64) (int64, error) {
	wpRepo, _, err := wpDecode[WoodpeckerRepo](a, "GET", "/repos/lookup/"+repo, nil, nil, nil)
	if err != nil {
		return 0, err
	}
	res, _, err := wpDecode[WoodpeckerPipeline](a, "POST", fmt.Sprintf("/repos/%d/pipelines/%d", wpRepo.ID, number), []int{200, 201}, nil, nil)
	if err != nil {
		return 0, err
	}
	return res.Number, nil
}

func decodeStepLogs(entries []WoodpeckerLogEntry) string {
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		dec, err := base64.StdEncoding.DecodeString(entry.Data)
		if err != nil {
			out = append(out, "")
		} else {
			out = append(out, string(dec))
		}
	}
	return strings.Join(out, "\n")
}

func (a *App) woodpeckerPipelineInfo(repo string, number int64) (*WoodpeckerStep, map[string]string, string, int64, error) {
	wpRepo, _, err := wpDecode[WoodpeckerRepo](a, "GET", "/repos/lookup/"+repo, nil, nil, nil)
	if err != nil {
		return nil, nil, "", 0, err
	}
	pv, _, err := wpDecode[WoodpeckerPipeline](a, "GET", fmt.Sprintf("/repos/%d/pipelines/%d", wpRepo.ID, number), nil, nil, nil)
	if err != nil {
		return nil, nil, "", wpRepo.ID, err
	}
	var failed *WoodpeckerStep
	steps := map[string]string{}
	for i := range pv.Workflows {
		for j := range pv.Workflows[i].Children {
			ch := &pv.Workflows[i].Children[j]
			steps[ch.Name] = ch.State
			if (ch.State == "failure" || ch.State == "error" || ch.State == "killed") && failed == nil {
				cp := *ch
				failed = &cp
			}
		}
	}
	logs := ""
	if failed != nil {
		st, raw, err := a.wp("GET", fmt.Sprintf("/repos/%d/logs/%d/%d", wpRepo.ID, number, failed.ID), []int{200, 404}, nil, nil)
		if err != nil {
			return failed, steps, "", wpRepo.ID, err
		}
		if st == 200 {
			var entries []WoodpeckerLogEntry
			if uerr := json.Unmarshal(raw, &entries); uerr == nil {
				logs = decodeStepLogs(entries)
			}
		}
	}
	return failed, steps, logs, wpRepo.ID, nil
}

func (a *App) uploadEvidence(proj *core.Project, pr, pipeline int64, sha, filename string, data []byte) (*EvidenceMeta, error) {
	name := "mca-evidence-" + proj.Name
	version := fmt.Sprintf("pr%d-p%d-%s", pr, pipeline, core.ShortSHA(sha))
	base := strings.Replace(a.Cfg.ForgejoAPI, "/api/v1", "", 1)
	target := fmt.Sprintf("%s/api/packages/%s/generic/%s/%s/%s", base, a.Cfg.EvidenceOwner, name, version, filename)

	putCli := &http.Client{Timeout: 120 * time.Second}
	putReq, err := http.NewRequest("PUT", target, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	putReq.Header.Set("Authorization", "token "+a.Cfg.ForgejoToken)
	putResp, err := putCli.Do(putReq)
	if err != nil {
		return nil, &upstreamError{fmt.Sprintf("upload preuve %s -> %v", filename, err)}
	}
	_, _ = io.ReadAll(putResp.Body)
	_ = putResp.Body.Close()
	if putResp.StatusCode != 201 && putResp.StatusCode != 409 {
		return nil, &upstreamError{fmt.Sprintf("upload preuve %s -> %d", filename, putResp.StatusCode)}
	}

	getCli := &http.Client{Timeout: 60 * time.Second}
	getReq, err := http.NewRequest("GET", target, nil)
	if err != nil {
		return nil, err
	}
	getReq.Header.Set("Authorization", "token "+a.Cfg.ForgejoToken)
	getResp, err := getCli.Do(getReq)
	if err != nil {
		return nil, &upstreamError{fmt.Sprintf("preuve %s non relue à l'identique", filename)}
	}
	got, rerr := io.ReadAll(getResp.Body)
	_ = getResp.Body.Close()
	wantSum := sha256.Sum256(data)
	wantHex := hex.EncodeToString(wantSum[:])
	gotSum := sha256.Sum256(got)
	gotHex := hex.EncodeToString(gotSum[:])
	if rerr != nil || getResp.StatusCode != 200 || gotHex != wantHex {
		return nil, &upstreamError{fmt.Sprintf("preuve %s non relue à l'identique", filename)}
	}
	return &EvidenceMeta{
		Package: name,
		Version: version,
		File:    filename,
		SHA256:  wantHex,
		Bytes:   int64(len(data)),
	}, nil
}

func (a *App) getPR(repo string, pr int64) (*ForgejoPR, error) {
	v, _, err := fjDecode[ForgejoPR](a, "GET", fmt.Sprintf("/repos/%s/pulls/%d", repo, pr), nil, true, nil, nil)
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (a *App) branchHead(repo, branch string) (string, error) {
	v, _, err := fjDecode[ForgejoBranch](a, "GET", fmt.Sprintf("/repos/%s/branches/%s", repo, branch), nil, true, nil, nil)
	if err != nil {
		return "", err
	}
	if v.Commit == nil {
		return "", nil
	}
	return v.Commit.ID, nil
}

func (a *App) rawFile(repo, path, ref string) (string, bool, error) {
	params := url.Values{"ref": {ref}}
	st, raw, err := a.fj("GET", fmt.Sprintf("/repos/%s/raw/%s", repo, path), []int{200, 404}, true, params, nil)
	if err != nil {
		return "", false, err
	}
	if st != 200 {
		return "", false, nil
	}
	return string(raw), true, nil
}

func (a *App) prFiles(repo string, pr int64) ([]string, error) {
	var files []string
	for page := 1; ; page++ {
		params := url.Values{"page": {strconv.Itoa(page)}, "limit": {"50"}}
		chunk, _, err := fjDecode[[]ForgejoPRFile](a, "GET", fmt.Sprintf("/repos/%s/pulls/%d/files", repo, pr), nil, true, params, nil)
		if err != nil {
			return nil, err
		}
		for _, item := range chunk {
			files = append(files, item.Filename)
		}
		if len(chunk) < 50 {
			return files, nil
		}
	}
}

func fixShasOf(task *store.Task) []string {
	var shas []string
	for _, s := range task.FixSHAs {
		if s != "" {
			shas = append(shas, s)
		}
	}
	for _, ev := range task.History {
		if ev.Event == "fix-published" && ev.SHA != "" {
			shas = append(shas, ev.SHA)
		}
	}
	return shas
}

func (a *App) agentFilesOf(repo string, pr int64, shas, signatures []string) ([]string, error) {
	if len(shas) == 0 && len(signatures) == 0 {
		return []string{}, nil
	}
	sigSet := map[string]bool{}
	for _, s := range signatures {
		sigSet[s] = true
	}
	commits, _, err := fjDecode[[]ForgejoCommit](a, "GET", fmt.Sprintf("/repos/%s/pulls/%d/commits", repo, pr), nil, true, url.Values{"limit": {"50"}}, nil)
	if err != nil {
		return nil, err
	}
	fileSet := map[string]bool{}
	for _, c := range commits {
		mine := false
		for _, s := range shas {
			if strings.HasPrefix(c.SHA, s) {
				mine = true
				break
			}
		}
		if !mine && len(sigSet) > 0 && c.Commit != nil && c.Commit.Author != nil && c.Commit.Author.Name == publisherName {
			st, raw, derr := a.fj("GET", fmt.Sprintf("/repos/%s/git/commits/%s.diff", repo, c.SHA), []int{200, 404}, true, nil, nil)
			if derr != nil {
				return nil, derr
			}
			if st == 200 && sigSet[core.DiffSignature(string(raw))] {
				mine = true
			}
		}
		if mine {
			for _, f := range c.Files {
				fileSet[f.Filename] = true
			}
		}
	}
	out := make([]string, 0, len(fileSet))
	for f := range fileSet {
		out = append(out, f)
	}
	sort.Strings(out)
	return out, nil
}

func (a *App) setStatus(repo, sha, state, description, ctxName string) error {
	if ctxName == "" {
		ctxName = "mca/validated"
	}
	_, _, err := a.fj("POST", fmt.Sprintf("/repos/%s/statuses/%s", repo, sha), nil, true, nil, ForgejoStatusRequest{
		State:       state,
		Context:     ctxName,
		Description: core.SliceRunes(description, 140),
		TargetURL:   fmt.Sprintf("%s/%s/pulls", a.Cfg.ForgejoPublic, repo),
	})
	return err
}

func (a *App) ensureLabel(repo, name, color string) (int64, error) {
	if color == "" {
		color = "#d93f0b"
	}
	list, _, err := fjDecode[[]ForgejoLabel](a, "GET", fmt.Sprintf("/repos/%s/labels", repo), nil, true, url.Values{"limit": {"100"}}, nil)
	if err != nil {
		return 0, err
	}
	for _, lab := range list {
		if lab.Name == name {
			return lab.ID, nil
		}
	}
	created, _, err := fjDecode[ForgejoLabel](a, "POST", fmt.Sprintf("/repos/%s/labels", repo), nil, true, nil, ForgejoLabelCreateRequest{
		Name:  name,
		Color: color,
	})
	if err != nil {
		return 0, err
	}
	return created.ID, nil
}

func (a *App) addLabel(repo string, pr int64, name string) error {
	id, err := a.ensureLabel(repo, name, "#d93f0b")
	if err != nil {
		return err
	}
	_, _, err = a.fj("POST", fmt.Sprintf("/repos/%s/issues/%d/labels", repo, pr), nil, true, nil, ForgejoLabelsAttachRequest{
		Labels: []int64{id},
	})
	return err
}

func (a *App) dropLabel(repo string, pr int64, name string) error {
	list, _, err := fjDecode[[]ForgejoLabel](a, "GET", fmt.Sprintf("/repos/%s/issues/%d/labels", repo, pr), nil, true, nil, nil)
	if err != nil {
		return err
	}
	for _, lab := range list {
		if lab.Name == name {
			if _, _, err := a.fj("DELETE", fmt.Sprintf("/repos/%s/issues/%d/labels/%d", repo, pr, lab.ID), nil, true, nil, nil); err != nil {
				return err
			}
		}
	}
	return nil
}

func (a *App) comment(repo string, pr int64, body string) error {
	_, _, err := a.fj("POST", fmt.Sprintf("/repos/%s/issues/%d/comments", repo, pr), nil, true, nil, ForgejoCommentRequest{
		Body: core.SliceRunes(body, 60000),
	})
	return err
}

func (a *App) actorOf(login string) core.PolicyActor {
	if login == "renovate-bot" {
		return core.PolicyActorRenovate
	}
	if login == a.Cfg.ControllerUser {
		return core.PolicyActorAgent
	}
	return core.PolicyActorHuman
}

func (a *App) runningJobs(kind string) int {
	if a.Kube == nil {
		return 0
	}
	jobs, err := a.Kube.ListJobs(workersNS, "mca.io/worker-kind="+kind)
	if err != nil {
		return 0
	}
	n := 0
	for _, j := range jobs {
		if j.Status.Succeeded == 0 && j.Status.Failed == 0 {
			n++
		}
	}
	return n
}

func (a *App) renovateRunning() bool {
	if a.Kube == nil {
		return false
	}
	jobs, err := a.Kube.ListJobs(renovateNS, "app.kubernetes.io/name=renovate")
	if err != nil {
		return false
	}
	for _, j := range jobs {
		if j.Status.Active > 0 {
			return true
		}
	}
	return false
}

func (a *App) renovateCronJob() *batchv1.CronJob {
	if a.Kube == nil {
		return nil
	}
	cj, err := a.Kube.GetCronJob(renovateNS, "renovate")
	if err != nil {
		logf("CronJob renovate illisible : %v", err)
		return nil
	}
	return cj
}

// ---------------------------------------------------------------------------------------------- Git / GitOps

func (a *App) gitCmd(cwd string, check bool, args ...string) (int, string, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	defer cancel()
	full := []string{
		"-c", "http.extraHeader=Authorization: token " + a.Cfg.ForgejoToken,
		"-c", "user.name=" + publisherName,
		"-c", "user.email=" + publisherEmail,
	}
	full = append(full, args...)
	cmd := exec.CommandContext(ctx, "git", full...)
	if cwd != "" {
		cmd.Dir = cwd
	}
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=true")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	rc := 0
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			rc = ee.ExitCode()
		} else {
			return -1, stdout.String(), stderr.String(), err
		}
	}
	if check && rc != 0 {
		msg := stderr.String()
		if len(msg) > 400 {
			msg = msg[len(msg)-400:]
		}
		tok := a.Cfg.ForgejoToken
		if tok == "" {
			tok = "x"
		}
		msg = strings.ReplaceAll(msg, tok, "***")
		sub := ""
		if len(args) > 0 {
			sub = args[0]
		}
		return rc, stdout.String(), stderr.String(), &upstreamError{fmt.Sprintf("git %s a échoué : %s", sub, msg)}
	}
	return rc, stdout.String(), stderr.String(), nil
}

func (a *App) gitopsCommit(files map[string]string, removals []string, message string) (string, error) {
	a.gitopsMu.Lock()
	defer a.gitopsMu.Unlock()
	work, err := os.MkdirTemp("", "gitops-*")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(work) }()
	for attempt := 0; attempt < 3; attempt++ {
		_ = os.RemoveAll(work)
		if err := os.MkdirAll(work, 0o755); err != nil {
			return "", err
		}
		if _, _, _, err := a.gitCmd("", true, "clone", "--depth", "1", fmt.Sprintf("%s/%s.git", a.Cfg.ForgejoGit, a.Cfg.GitopsRepo), work); err != nil {
			return "", err
		}
		for path, content := range files {
			full := filepath.Join(work, path)
			if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
				return "", err
			}
			if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
				return "", err
			}
		}
		for _, path := range removals {
			_ = os.RemoveAll(filepath.Join(work, path))
		}
		if _, _, _, err := a.gitCmd(work, true, "add", "-A"); err != nil {
			return "", err
		}
		rc, _, _, err := a.gitCmd(work, false, "diff", "--cached", "--quiet")
		if err != nil {
			return "", err
		}
		if rc == 0 {
			_, out, _, err := a.gitCmd(work, true, "rev-parse", "HEAD")
			if err != nil {
				return "", err
			}
			return strings.TrimSpace(out), nil
		}
		if _, _, _, err := a.gitCmd(work, true, "commit", "-m", message); err != nil {
			return "", err
		}
		rc, _, _, err = a.gitCmd(work, false, "push", "origin", "HEAD:main")
		if err != nil {
			return "", err
		}
		if rc == 0 {
			_, out, _, err := a.gitCmd(work, true, "rev-parse", "HEAD")
			if err != nil {
				return "", err
			}
			return strings.TrimSpace(out), nil
		}
		time.Sleep(time.Duration(2+attempt*2) * time.Second)
	}
	return "", &upstreamError{"push apps-gitops impossible après 3 essais"}
}

func (a *App) gitopsRead(path string) (string, bool, error) {
	return a.rawFile(a.Cfg.GitopsRepo, path, "main")
}

func (a *App) releasePreview(task *store.Task, pv *store.Preview, message, event string, extra ...store.HistoryEvent) error {
	if pv == nil || pv.State != store.PreviewStateActive {
		return nil
	}
	pid := pv.ID
	if _, err := a.gitopsCommit(nil, []string{"previews/" + pid}, message); err != nil {
		return err
	}
	a.S.Mu.Lock()
	defer a.S.Mu.Unlock()
	pv.State = store.PreviewStateRemoved
	var ev store.HistoryEvent
	if len(extra) > 0 {
		ev = extra[0]
	}
	ev.Event = event
	ev.ID = pid
	a.S.Event(task, ev)
	return a.S.Save()
}

// ---------------------------------------------------------------------------------------------- Argo CD / Déploiement

func (a *App) argoApp(name string) (*ArgoApp, error) {
	if a.Kube == nil {
		return nil, nil
	}
	return a.Kube.GetArgoApp(argoNS, name)
}

func (a *App) argoRefresh(name string) {
	if a.Kube == nil {
		return
	}
	a.Kube.PatchArgoRefresh(argoNS, name)
}

func (a *App) deploymentState(ns, workload, digest string, rolling bool) (string, string) {
	if a.Kube == nil {
		return "pending", "namespace absent"
	}
	pods, err := a.Kube.ListPods(ns, "app.kubernetes.io/name="+workload)
	if err != nil {
		return "pending", "namespace absent"
	}
	if len(pods) == 0 {
		return "pending", "aucun pod"
	}
	ready := 0
	var stale []string
	for _, p := range pods {
		oldVersion := rolling && p.DeletionTimestamp != nil
		for _, cs := range p.Status.ContainerStatuses {
			wrong := cs.ImageID != "" && !strings.HasSuffix(cs.ImageID, digest)
			if rolling && wrong {
				oldVersion = true
			}
			waiting := cs.State.Waiting
			if !oldVersion && ((waiting != nil && (waiting.Reason == "CrashLoopBackOff" || waiting.Reason == "CreateContainerConfigError" || waiting.Reason == "RunContainerError")) || cs.RestartCount > 2) {
				reason := "redémarrages répétés"
				if waiting != nil && waiting.Reason != "" {
					reason = waiting.Reason
				}
				return "crash", fmt.Sprintf("%s: %s", p.Name, reason)
			}
			if wrong && !rolling {
				parts := strings.Split(cs.ImageID, "@")
				got := parts[len(parts)-1]
				return "mismatch", fmt.Sprintf("%s: image %s ≠ %s", p.Name, core.SliceRunes(got, 19), core.SliceRunes(digest, 19))
			}
			if cs.Ready && cs.ImageID != "" && strings.HasSuffix(cs.ImageID, digest) {
				ready++
			}
		}
		if oldVersion {
			stale = append(stale, p.Name)
		}
	}
	if len(stale) > 0 {
		return "pending", fmt.Sprintf("remplacement en cours : %d pod(s) d'une ancienne version (%s)", len(stale), stale[0])
	}
	if ready == len(pods) {
		return "ready", fmt.Sprintf("%d pod(s) prêts au bon digest", ready)
	}
	return "pending", fmt.Sprintf("%d/%d prêts", ready, len(pods))
}

func (a *App) revisionReached(appRev, ours string) bool {
	if appRev == "" || ours == "" {
		return false
	}
	if appRev == ours {
		return true
	}
	cmp, st, err := fjDecode[ForgejoCompare](a, "GET", fmt.Sprintf("/repos/%s/compare/%s...%s", a.Cfg.GitopsRepo, appRev, ours), nil, false, nil, nil)
	if err != nil || st != 200 {
		return false
	}
	return cmp.TotalCommits == 0
}

func (a *App) appSyncedAt(app *ArgoApp, revision string) (bool, string) {
	if app == nil {
		return false, "application Argo CD absente"
	}
	syncStatus := app.Status.Sync.Status
	appRev := app.Status.Sync.Revision
	if syncStatus != "Synced" || !a.revisionReached(appRev, revision) {
		revDisplay := appRev
		if revDisplay == "" {
			revDisplay = "None"
		}
		statusDisplay := syncStatus
		if statusDisplay == "" {
			statusDisplay = "None"
		}
		return false, fmt.Sprintf("sync=%s rev=%s", statusDisplay, core.SliceRunes(revDisplay, 8))
	}
	h := app.Status.Health.Status
	if h != "Healthy" {
		if h == "" {
			h = "None"
		}
		return false, fmt.Sprintf("health=%s", h)
	}
	return true, "Synced+Healthy"
}
