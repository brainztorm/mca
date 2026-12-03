// Package cistep implémente les 12 sous-commandes Go du binaire mca-ci-step (contrat E1 + netpol-probe B2).
package cistep

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultMCAURL est l'adresse interne par défaut du contrôleur MCA.
	DefaultMCAURL = "http://mca-controller.mca-system.svc.cluster.local:8000"

	// ExitOK indique un succès.
	ExitOK = 0
	// ExitFail indique un refus fonctionnel ou un échec 4xx.
	ExitFail = 1
	// ExitVerdictFail indique un verdict bloquant (422).
	ExitVerdictFail = 3
	// ExitInfra indique une erreur d'infrastructure, réseau, 5xx ou délai dépassé.
	ExitInfra = 70

	mcaDirName = ".mca"
)

// Config regroupe les variables d'environnement lues par mca-ci-step.
type Config struct {
	MCAURL            string
	MCAToken          string
	CIRepo            string
	CICommitSHA       string
	CICommitPR        string
	CIPipelineNumber  string
	CIPipelineStatus  string
	CIWorkspace       string
}

// ConfigFromEnv lit la configuration depuis l'environnement du processus.
func ConfigFromEnv() Config {
	u := strings.TrimSpace(os.Getenv("MCA_URL"))
	if u == "" {
		u = DefaultMCAURL
	}
	return Config{
		MCAURL:           u,
		MCAToken:         os.Getenv("MCA_TOKEN"),
		CIRepo:           os.Getenv("CI_REPO"),
		CICommitSHA:      os.Getenv("CI_COMMIT_SHA"),
		CICommitPR:       os.Getenv("CI_COMMIT_PULL_REQUEST"),
		CIPipelineNumber: os.Getenv("CI_PIPELINE_NUMBER"),
		CIPipelineStatus: os.Getenv("CI_PIPELINE_STATUS"),
		CIWorkspace:      os.Getenv("CI_WORKSPACE"),
	}
}

// CmdFunc exécute une commande externe dans dir et retourne stdout, stderr et l'erreur éventuelle.
type CmdFunc func(ctx context.Context, dir, name string, args ...string) ([]byte, []byte, error)

// Runner exécute les sous-commandes de mca-ci-step avec dépendances injectables pour les tests.
type Runner struct {
	Cfg          Config
	WorkDir      string
	Stdout       io.Writer
	Stderr       io.Writer
	Transport    http.RoundTripper
	Sleep        func(time.Duration)
	RunCmd       CmdFunc
	ProbeTargets []ProbeTarget
	TokenPath    string
}

// NewRunner crée un Runner prêt pour la production.
func NewRunner(cfg Config) *Runner {
	return &Runner{
		Cfg:     cfg,
		WorkDir: ".",
		Stdout:  os.Stdout,
		Stderr:  os.Stderr,
		Sleep:   time.Sleep,
		RunCmd:  defaultRunCmd,
	}
}

func (r *Runner) stdout() io.Writer {
	if r.Stdout != nil {
		return r.Stdout
	}
	return os.Stdout
}

func (r *Runner) stderr() io.Writer {
	if r.Stderr != nil {
		return r.Stderr
	}
	return os.Stderr
}

func (r *Runner) sleep(d time.Duration) {
	if r.Sleep != nil {
		r.Sleep(d)
		return
	}
	time.Sleep(d)
}

func (r *Runner) baseURL() string {
	u := strings.TrimSpace(r.Cfg.MCAURL)
	if u == "" {
		u = DefaultMCAURL
	}
	return strings.TrimRight(u, "/")
}

func (r *Runner) mcaDir() string {
	wd := r.WorkDir
	if wd == "" {
		wd = "."
	}
	return filepath.Join(wd, mcaDirName)
}

func (r *Runner) ensureMCADir() (string, error) {
	dir := r.mcaDir()
	if err := os.MkdirAll(dir, 0o777); err != nil {
		return "", err
	}
	if err := os.Chmod(dir, 0o777); err != nil {
		return "", err
	}
	return dir, nil
}

func (r *Runner) httpClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout:   timeout,
		Transport: r.Transport,
	}
}

// Run dispatche les arguments CLI et retourne le code de sortie exact.
func (r *Runner) Run(args []string) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintln(r.stderr(), "usage: mca-ci-step <subcommand> [args...]")
		return ExitFail
	}
	sub := args[0]
	rest := args[1:]
	switch sub {
	case "call":
		return r.cmdCall(rest)
	case "security-gate":
		return r.cmdSecurityGate()
	case "security-reference":
		return r.cmdSecurityReference()
	case "quality-gate":
		return r.cmdQualityGate()
	case "preview-request":
		return r.cmdPreviewRequest()
	case "preview-ready":
		return r.cmdPreviewReady(rest)
	case "ui-agent-request":
		return r.cmdUIAgentRequest()
	case "publish-evidence":
		return r.cmdPublishEvidence()
	case "infra-check":
		return r.cmdInfraCheck()
	case "apps-gitops-validate":
		return r.cmdAppsGitopsValidate()
	case "noop":
		return r.cmdNoop()
	case "netpol-probe":
		return r.cmdNetpolProbe()
	default:
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: sous-commande inconnue: %s\n", sub)
		return ExitFail
	}
}

type basePayload struct {
	Repo     string `json:"repo"`
	SHA      string `json:"sha"`
	PR       int    `json:"pr"`
	Pipeline int    `json:"pipeline"`
	Status   string `json:"status"`
}

func parseIntOrZero(s string) int {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return v
}

func (r *Runner) basePayload() basePayload {
	return basePayload{
		Repo:     r.Cfg.CIRepo,
		SHA:      r.Cfg.CICommitSHA,
		PR:       parseIntOrZero(r.Cfg.CICommitPR),
		Pipeline: parseIntOrZero(r.Cfg.CIPipelineNumber),
		Status:   r.Cfg.CIPipelineStatus,
	}
}

func isTransientStatus(code int) bool {
	switch code {
	case http.StatusRequestTimeout,
		http.StatusTooManyRequests,
		http.StatusInternalServerError,
		http.StatusBadGateway,
		http.StatusServiceUnavailable,
		http.StatusGatewayTimeout:
		return true
	default:
		return false
	}
}

type retryPolicy int

const (
	retryNone retryPolicy = iota
	retryTransient
	retryAllNon2xx
)

type httpResult struct {
	statusCode int
	body       []byte
	err        error
}

func (r *Runner) doOnce(client *http.Client, method, targetURL string, headers map[string]string, body []byte) httpResult {
	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, targetURL, bodyReader)
	if err != nil {
		return httpResult{err: err}
	}
	if r.Cfg.MCAToken != "" {
		req.Header.Set("Authorization", "Bearer "+r.Cfg.MCAToken)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return httpResult{err: err}
	}
	data, readErr := io.ReadAll(resp.Body)
	closeErr := resp.Body.Close()
	if readErr != nil {
		return httpResult{err: readErr}
	}
	if closeErr != nil {
		return httpResult{err: closeErr}
	}
	return httpResult{statusCode: resp.StatusCode, body: data}
}

func (r *Runner) doWithRetry(method, targetURL string, headers map[string]string, body []byte, timeout time.Duration, maxAttempts int, policy retryPolicy) httpResult {
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	client := r.httpClient(timeout)
	backoff := time.Second
	var last httpResult
	for attempt := 0; attempt < maxAttempts; attempt++ {
		last = r.doOnce(client, method, targetURL, headers, body)
		shouldRetry := false
		switch policy {
		case retryNone:
			shouldRetry = false
		case retryTransient:
			shouldRetry = last.err != nil || isTransientStatus(last.statusCode)
		case retryAllNon2xx:
			shouldRetry = last.err != nil || last.statusCode < 200 || last.statusCode >= 300
		}
		if !shouldRetry || attempt == maxAttempts-1 {
			return last
		}
		r.sleep(backoff)
		backoff *= 2
	}
	return last
}

func (r *Runner) writeAndPrintResp(filePath string, body []byte) error {
	if err := os.WriteFile(filePath, body, 0o644); err != nil {
		return err
	}
	if len(body) > 0 {
		_, _ = r.stdout().Write(body)
	}
	_, _ = fmt.Fprintln(r.stdout())
	return nil
}

func (r *Runner) callEndpoint(endpoint string, payloadBytes []byte) (int, []byte) {
	dir, err := r.ensureMCADir()
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: impossible de créer %s: %v\n", mcaDirName, err)
		return ExitInfra, nil
	}
	res := r.doWithRetry(
		http.MethodPost,
		r.baseURL()+endpoint,
		map[string]string{"Content-Type": "application/json"},
		payloadBytes,
		180*time.Second,
		4,
		retryTransient,
	)
	if res.err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: erreur réseau sur %s: %v\n", endpoint, res.err)
		return ExitInfra, nil
	}
	if err := r.writeAndPrintResp(filepath.Join(dir, "resp.json"), res.body); err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: écriture resp.json: %v\n", err)
		return ExitInfra, nil
	}
	switch {
	case res.statusCode >= 200 && res.statusCode < 300:
		return ExitOK, res.body
	case res.statusCode >= 400 && res.statusCode < 500:
		return ExitFail, res.body
	default:
		return ExitInfra, res.body
	}
}

func (r *Runner) cmdCall(args []string) int {
	if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
		_, _ = fmt.Fprintln(r.stderr(), "usage: mca-ci-step call <endpoint>")
		return ExitFail
	}
	body, err := json.Marshal(r.basePayload())
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: encodage JSON: %v\n", err)
		return ExitInfra
	}
	code, _ := r.callEndpoint(args[0], body)
	return code
}

func readTrimmedOrDefault(path, def string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return def
	}
	s := strings.TrimSpace(string(b))
	if s == "" {
		return def
	}
	return s
}

func readOSVBody(dir string) []byte {
	b, err := os.ReadFile(filepath.Join(dir, "osv.json"))
	if err != nil || len(bytes.TrimSpace(b)) == 0 {
		return []byte("null")
	}
	return b
}

func (r *Runner) cmdSecurityGate() int {
	dir, err := r.ensureMCADir()
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: impossible de créer %s: %v\n", mcaDirName, err)
		return ExitInfra
	}
	rc := readTrimmedOrDefault(filepath.Join(dir, "osv.rc"), "127")
	body := readOSVBody(dir)

	q := url.Values{}
	q.Set("repo", r.Cfg.CIRepo)
	q.Set("pr", r.Cfg.CICommitPR)
	q.Set("sha", r.Cfg.CICommitSHA)
	q.Set("pipeline", r.Cfg.CIPipelineNumber)
	q.Set("osv_rc", rc)

	target := r.baseURL() + "/api/candidate/security-gate?" + q.Encode()
	res := r.doWithRetry(
		http.MethodPost,
		target,
		map[string]string{"Content-Type": "application/json"},
		body,
		120*time.Second,
		4,
		retryTransient,
	)
	if res.err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: security-gate erreur réseau: %v\n", res.err)
		return ExitInfra
	}
	if err := r.writeAndPrintResp(filepath.Join(dir, "resp.json"), res.body); err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: écriture resp.json: %v\n", err)
		return ExitInfra
	}
	switch {
	case res.statusCode >= 200 && res.statusCode < 300:
		return ExitOK
	case res.statusCode == http.StatusConflict:
		return ExitFail
	case res.statusCode == http.StatusUnprocessableEntity:
		return ExitVerdictFail
	default:
		return ExitInfra
	}
}

func (r *Runner) cmdSecurityReference() int {
	dir, err := r.ensureMCADir()
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: impossible de créer %s: %v\n", mcaDirName, err)
		return ExitInfra
	}
	rc := readTrimmedOrDefault(filepath.Join(dir, "osv.rc"), "127")
	body := readOSVBody(dir)

	q := url.Values{}
	q.Set("repo", r.Cfg.CIRepo)
	q.Set("sha", r.Cfg.CICommitSHA)
	q.Set("pipeline", r.Cfg.CIPipelineNumber)
	q.Set("osv_rc", rc)

	target := r.baseURL() + "/api/reference/security?" + q.Encode()
	res := r.doWithRetry(
		http.MethodPost,
		target,
		map[string]string{"Content-Type": "application/json"},
		body,
		120*time.Second,
		4,
		retryAllNon2xx,
	)
	if res.err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: security-reference erreur réseau: %v\n", res.err)
		return ExitInfra
	}
	if err := r.writeAndPrintResp(filepath.Join(dir, "resp.json"), res.body); err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: écriture resp.json: %v\n", err)
		return ExitInfra
	}
	switch {
	case res.statusCode >= 200 && res.statusCode < 300:
		return ExitOK
	case res.statusCode >= 400 && res.statusCode < 500:
		return ExitFail
	default:
		return ExitInfra
	}
}

func extractCETaskID(reportPath string) string {
	b, err := os.ReadFile(reportPath)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "ceTaskId=") {
			return strings.TrimSpace(strings.TrimPrefix(line, "ceTaskId="))
		}
	}
	return ""
}

func (r *Runner) cmdQualityGate() int {
	dir, err := r.ensureMCADir()
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: impossible de créer %s: %v\n", mcaDirName, err)
		return ExitInfra
	}
	rc := readTrimmedOrDefault(filepath.Join(dir, "sonar.rc"), "127")
	ceTask := extractCETaskID(filepath.Join(dir, "report-task.txt"))

	q := url.Values{}
	q.Set("repo", r.Cfg.CIRepo)
	q.Set("pr", r.Cfg.CICommitPR)
	q.Set("sha", r.Cfg.CICommitSHA)
	q.Set("pipeline", r.Cfg.CIPipelineNumber)
	q.Set("scan_rc", rc)
	q.Set("ce_task", ceTask)

	target := r.baseURL() + "/api/candidate/quality-gate?" + q.Encode()
	// Aucune reprise pour quality-gate, timeout 330 s.
	res := r.doWithRetry(http.MethodPost, target, nil, nil, 330*time.Second, 1, retryNone)
	if res.err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: quality-gate erreur réseau: %v\n", res.err)
		return ExitInfra
	}
	if err := r.writeAndPrintResp(filepath.Join(dir, "sonar.json"), res.body); err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: écriture sonar.json: %v\n", err)
		return ExitInfra
	}
	switch {
	case res.statusCode >= 200 && res.statusCode < 300:
		return ExitOK
	case res.statusCode == http.StatusConflict:
		return ExitFail
	case res.statusCode == http.StatusUnprocessableEntity:
		return ExitVerdictFail
	default:
		return ExitInfra
	}
}

func (r *Runner) cmdPreviewRequest() int {
	dir, err := r.ensureMCADir()
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: impossible de créer %s: %v\n", mcaDirName, err)
		return ExitInfra
	}
	digestBytes, err := os.ReadFile(filepath.Join(dir, "image.digest"))
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: lecture image.digest: %v\n", err)
		return ExitFail
	}
	digest := strings.TrimSpace(string(digestBytes))
	payload := struct {
		basePayload
		Digest string `json:"digest"`
	}{
		basePayload: r.basePayload(),
		Digest:      digest,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: encodage JSON: %v\n", err)
		return ExitInfra
	}

	const maxAttempts = 120
	client := r.httpClient(180 * time.Second)
	target := r.baseURL() + "/api/preview"
	headers := map[string]string{"Content-Type": "application/json"}

	for attempt := 0; attempt < maxAttempts; attempt++ {
		res := r.doOnce(client, http.MethodPost, target, headers, body)
		if res.err == nil {
			switch {
			case res.statusCode >= 200 && res.statusCode < 300 && res.statusCode != http.StatusAccepted:
				if err := r.writeAndPrintResp(filepath.Join(dir, "resp.json"), res.body); err != nil {
					_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: écriture resp.json: %v\n", err)
					return ExitInfra
				}
				var parsed struct {
					URL       string `json:"url"`
					PreviewID string `json:"preview_id"`
				}
				if err := json.Unmarshal(res.body, &parsed); err != nil {
					_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: réponse preview JSON invalide: %v\n", err)
					return ExitInfra
				}
				if err := os.WriteFile(filepath.Join(dir, "preview.url"), []byte(parsed.URL+"\n"), 0o644); err != nil {
					_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: écriture preview.url: %v\n", err)
					return ExitInfra
				}
				if err := os.WriteFile(filepath.Join(dir, "preview.id"), []byte(parsed.PreviewID+"\n"), 0o644); err != nil {
					_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: écriture preview.id: %v\n", err)
					return ExitInfra
				}
				return ExitOK
			case res.statusCode >= 400 && res.statusCode < 500:
				_ = r.writeAndPrintResp(filepath.Join(dir, "resp.json"), res.body)
				return ExitFail
			}
		}
		if attempt < maxAttempts-1 {
			r.sleep(10 * time.Second)
		}
	}
	return ExitInfra
}

func (r *Runner) cmdPreviewReady(args []string) int {
	fs := flag.NewFlagSet("preview-ready", flag.ContinueOnError)
	fs.SetOutput(r.stderr())
	loops := fs.Int("loops", 1, "nombre maximal de vérifications de readiness")
	if err := fs.Parse(args); err != nil {
		return ExitFail
	}
	if *loops < 1 {
		*loops = 1
	}

	dir, err := r.ensureMCADir()
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: impossible de créer %s: %v\n", mcaDirName, err)
		return ExitInfra
	}
	digestBytes, err := os.ReadFile(filepath.Join(dir, "image.digest"))
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: lecture image.digest: %v\n", err)
		return ExitFail
	}
	pidBytes, err := os.ReadFile(filepath.Join(dir, "preview.id"))
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: lecture preview.id: %v\n", err)
		return ExitFail
	}
	digest := strings.TrimSpace(string(digestBytes))
	pid := strings.TrimSpace(string(pidBytes))

	q := url.Values{}
	q.Set("digest", digest)
	target := r.baseURL() + "/api/preview/" + url.PathEscape(pid) + "/status?" + q.Encode()
	client := r.httpClient(30 * time.Second)

	for attempt := 0; attempt < *loops; attempt++ {
		res := r.doOnce(client, http.MethodGet, target, nil, nil)
		if res.err == nil {
			_ = os.WriteFile(filepath.Join(dir, "ready.json"), res.body, 0o644)
			switch res.statusCode {
			case http.StatusOK:
				if err := r.writeAndPrintResp(filepath.Join(dir, "ready.json"), res.body); err != nil {
					return ExitInfra
				}
				return ExitOK
			case http.StatusConflict:
				_ = r.writeAndPrintResp(filepath.Join(dir, "ready.json"), res.body)
				return ExitFail
			}
		}
		if attempt < *loops-1 {
			r.sleep(5 * time.Second)
		}
	}
	_, _ = fmt.Fprintln(r.stdout(), "délai de readiness dépassé")
	return ExitInfra
}

func (r *Runner) cmdUIAgentRequest() int {
	dir, err := r.ensureMCADir()
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: impossible de créer %s: %v\n", mcaDirName, err)
		return ExitInfra
	}
	digestBytes, err := os.ReadFile(filepath.Join(dir, "image.digest"))
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: lecture image.digest: %v\n", err)
		return ExitFail
	}
	urlBytes, err := os.ReadFile(filepath.Join(dir, "preview.url"))
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: lecture preview.url: %v\n", err)
		return ExitFail
	}
	payload := struct {
		basePayload
		Digest string `json:"digest"`
		URL    string `json:"url"`
	}{
		basePayload: r.basePayload(),
		Digest:      strings.TrimSpace(string(digestBytes)),
		URL:         strings.TrimSpace(string(urlBytes)),
	}
	body, err := json.Marshal(payload)
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: encodage JSON: %v\n", err)
		return ExitInfra
	}
	code, respBody := r.callEndpoint("/api/ui-agent", body)
	if code != ExitOK {
		return code
	}

	var parsed struct {
		Job *string `json:"job"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: réponse ui-agent JSON invalide: %v\n", err)
		return ExitInfra
	}
	if parsed.Job == nil {
		return ExitOK
	}
	job := strings.TrimSpace(*parsed.Job)
	if job == "" || job == "null" {
		return ExitOK
	}

	const maxAttempts = 180
	client := r.httpClient(60 * time.Second)
	target := r.baseURL() + "/api/ui-agent/" + url.PathEscape(job)

	for attempt := 0; attempt < maxAttempts; attempt++ {
		res := r.doOnce(client, http.MethodGet, target, nil, nil)
		if res.err == nil {
			switch res.statusCode {
			case http.StatusOK:
				if err := r.writeAndPrintResp(filepath.Join(dir, "resp.json"), res.body); err != nil {
					return ExitInfra
				}
				return ExitOK
			case http.StatusConflict:
				_ = r.writeAndPrintResp(filepath.Join(dir, "resp.json"), res.body)
				return ExitFail
			case http.StatusUnprocessableEntity:
				_ = r.writeAndPrintResp(filepath.Join(dir, "resp.json"), res.body)
				var v struct {
					Verdict string `json:"verdict"`
				}
				if err := json.Unmarshal(res.body, &v); err == nil && v.Verdict == "infra" {
					return ExitInfra
				}
				return ExitVerdictFail
			}
		}
		if attempt < maxAttempts-1 {
			r.sleep(10 * time.Second)
		}
	}
	return ExitInfra
}

// CreateEvidenceArchive génère un flux tar.gz contenant le dossier dir en excluant evidence.tgz.
func CreateEvidenceArchive(dir string) ([]byte, error) {
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gw)

	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		slashRel := filepath.ToSlash(rel)
		if slashRel == "evidence.tgz" || strings.HasPrefix(slashRel, "evidence.tgz/") {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		// Ne suivre aucun lien symbolique : copier le lien tel quel s'il existe.
		linkTarget := ""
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
		hdr.Name = slashRel
		if info.IsDir() && !strings.HasSuffix(hdr.Name, "/") {
			hdr.Name += "/"
		}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(tw, f)
		closeErr := f.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
	if err != nil {
		_ = tw.Close()
		_ = gw.Close()
		return nil, err
	}
	if err := tw.Close(); err != nil {
		_ = gw.Close()
		return nil, err
	}
	if err := gw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (r *Runner) cmdPublishEvidence() int {
	dir, err := r.ensureMCADir()
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: impossible de créer %s: %v\n", mcaDirName, err)
		return ExitInfra
	}
	archiveBytes, err := CreateEvidenceArchive(dir)
	if err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: création evidence.tgz: %v\n", err)
		return ExitInfra
	}
	archivePath := filepath.Join(dir, "evidence.tgz")
	if err := os.WriteFile(archivePath, archiveBytes, 0o644); err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: écriture evidence.tgz: %v\n", err)
		return ExitInfra
	}

	headers := map[string]string{
		"X-Mca-Repo":     r.Cfg.CIRepo,
		"X-Mca-Pr":       r.Cfg.CICommitPR,
		"X-Mca-Pipeline": r.Cfg.CIPipelineNumber,
		"X-Mca-Sha":      r.Cfg.CICommitSHA,
	}
	res := r.doWithRetry(
		http.MethodPost,
		r.baseURL()+"/api/evidence",
		headers,
		archiveBytes,
		300*time.Second,
		4,
		retryAllNon2xx,
	)
	if res.err != nil {
		_, _ = fmt.Fprintf(r.stderr(), "mca-ci-step: publish-evidence erreur réseau: %v\n", res.err)
		return ExitInfra
	}
	if len(res.body) > 0 {
		_, _ = r.stdout().Write(res.body)
		_, _ = fmt.Fprintln(r.stdout())
	}
	switch {
	case res.statusCode >= 200 && res.statusCode < 300:
		return ExitOK
	case res.statusCode >= 400 && res.statusCode < 500:
		return ExitFail
	default:
		return ExitInfra
	}
}

func (r *Runner) cmdNoop() int {
	_, _ = fmt.Fprintln(r.stdout(), "push hors branche principale : la validation MCA se fait sur la pull request")
	return ExitOK
}

// ErrCommandFailed est renvoyé quand une commande externe échoue.
var ErrCommandFailed = errors.New("commande externe en échec")
