// Package diagnostichelper fournit l'exécution bornée, les observations datées et le rapport unique de diagnostic MCA.
package diagnostichelper

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"

)

// Constantes partagées par les observations et les solutions.
const (
	START    = "mca-platform platform start"
	RESTART  = "mca-platform platform stop && mca-platform platform start"
	SYNC     = "mca-platform day0 --finalize"
	TRIM     = "mca-platform day0 --trim-nodes"
	ESCALATE = "Transmettre à un agent ce relevé déjà produit, avec la machine, le dossier et les objets nommés, pour corriger la cause non établie."
)

// IDs est le catalogue fermé d'identifiants de constats.
var IDs = buildIDs()

func buildIDs() map[string]bool {
	base := []string{
		"autre-plateforme-sur-ce-mac", "aucune-plateforme", "autre-dossier",
		"place-disque", "horloge-decalee", "mac-redemarre",
		"moteur-arrete", "kiac-muet", "cluster-disparu", "contexte-absent",
		"arretee-par-arreter", "machines-arretees", "machines-partielles",
		"machines-absentes", "demarrage-inacheve", "api-bloquee-par-macos",
		"api-injoignable", "noeud-pas-pret", "pods-bloques", "pods-en-demarrage",
		"pods-en-echec", "disque-fantome", "passerelle-sans-adresse",
		"noms-du-mac-en-retard", "noms-prives-en-retard", "services-laisses-arretes",
		"service-pas-pret", "forgejo-injoignable", "woodpecker-injoignable",
		"sonarqube-injoignable", "argocd-injoignable", "argo-pas-synchronise",
		"controleur-image-absente", "controleur-pas-pret", "images-decalees",
		"controleur-en-pause",
		"omlx-arrete", "omlx-ecoute-locale", "omlx-modele-ou-cle",
		"jeton-woodpecker-absent", "jeton-woodpecker-inutilisable",
		"woodpecker-sans-agent", "woodpecker-depot-inactif",
		"reseau-mcs-npm", "reseau-mcs-osv", "omlx-depuis-cluster",
		"navigateur-absent", "plateformes-du-mac", "etat",
		"non-reconnu",
	}
	m := make(map[string]bool, len(base))
	for _, id := range base {
		m[id] = true
	}
	return m
}

// Browsers est la liste des navigateurs compatibles sur macOS.
var Browsers = [][2]string{
	{"Chromium.app", "Chromium"},
	{"Brave Browser.app", "Brave Browser"},
	{"Google Chrome.app", "Google Chrome"},
	{"Vivaldi.app", "Vivaldi"},
	{"Microsoft Edge.app", "Microsoft Edge"},
	{"Opera.app", "Opera"},
}

// IdentityVars sont les variables d'identité de la plateforme.
var IdentityVars = []string{
	"MCA_STATE_FILE", "MCA_SOURCE_ONLY", "MCA_MAC_HOSTS_FILE", "OMLX_API_KEY_FILE",
	"RECREATE_CLUSTER", "CONFIRM_RECREATE", "SKIP_BACKUP_CHECK", "CLUSTER_NAME", "KUBE_CONTEXT",
}

var (
	numStrRe     = regexp.MustCompile(`^\d+(\.\d+)?$`)
	bootSecRe    = regexp.MustCompile(`sec\s*=\s*(\d+)`)
	apiServerRe  = regexp.MustCompile(`^https://[0-9.:]+:6443$`)
	sha256Re     = regexp.MustCompile(`sha256:[0-9a-f]{64}`)
	sha256FullRe = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	shlexUnsafe  = regexp.MustCompile(`[^a-zA-Z0-9_@%+=:,./-]`)
)

// Stamp rend l'horodatage UTC ISO-8601 à la milliseconde.
func Stamp() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05.000+00:00")
}

// EpochString convertit une chaîne numérique ou ISO-8601 en secondes Unix flottantes.
func EpochString(v string) (float64, bool) {
	if v == "" {
		return 0, false
	}
	if numStrRe.MatchString(v) {
		f, err := strconv.ParseFloat(v, 64)
		if err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
			return f, true
		}
		return 0, false
	}
	s := strings.ReplaceAll(v, "Z", "+00:00")
	layouts := []string{
		"2006-01-02T15:04:05.999999999-07:00",
		"2006-01-02T15:04:05-07:00",
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02T15:04-07:00",
		"2006-01-02T15:04:05.999999999",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if strings.Contains(layout, "-07:00") {
			if t, err := time.Parse(layout, s); err == nil {
				return float64(t.UnixNano()) / 1e9, true
			}
		} else {
			if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
				return float64(t.UnixNano()) / 1e9, true
			}
		}
	}
	return 0, false
}

// EpochRaw convertit une valeur JSON brute (nombre ou chaîne) en secondes Unix flottantes.
func EpochRaw(raw json.RawMessage) (float64, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return 0, false
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err == nil {
		return EpochString(s)
	}
	var f float64
	if err := json.Unmarshal(trimmed, &f); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
		return f, true
	}
	return 0, false
}

// Epoch convertit un nombre ou une date ISO-8601 en secondes Unix flottantes.
func Epoch(value any) (float64, bool) {
	if value == nil {
		return 0, false
	}
	switch v := value.(type) {
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, false
		}
		return v, true
	case json.Number:
		f, err := strconv.ParseFloat(string(v), 64)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return 0, false
		}
		return f, true
	case json.RawMessage:
		return EpochRaw(v)
	case string:
		return EpochString(v)
	default:
		return 0, false
	}
}

// TableEntry représente une paire clé=valeur ordonnée.
type TableEntry struct {
	Key string
	Val string
}

// OrderedTable conserve les entrées clé=valeur dans l'ordre d'insertion.
type OrderedTable struct {
	Entries []TableEntry
	ByKey   map[string]string
}

// ParseTable lit une chaîne `cle=valeur ...` en ignorant les mots sans `=`.
func ParseTable(value string) *OrderedTable {
	t := &OrderedTable{ByKey: map[string]string{}}
	for _, item := range strings.FieldsFunc(value, unicode.IsSpace) {
		k, v, ok := strings.Cut(item, "=")
		if !ok {
			continue
		}
		if _, exists := t.ByKey[k]; exists {
			for i := range t.Entries {
				if t.Entries[i].Key == k {
					t.Entries[i].Val = v
					break
				}
			}
		} else {
			t.Entries = append(t.Entries, TableEntry{Key: k, Val: v})
		}
		t.ByKey[k] = v
	}
	return t
}

// ParseNumber convertit une chaîne en flottant >= 0, ou renvoie def si illisible.
func ParseNumber(s string, def float64) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return def
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) {
		return def
	}
	if f < 0 {
		return 0
	}
	return f
}

func shlexQuote(s string) string {
	if s == "" {
		return "''"
	}
	if !shlexUnsafe.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

func splitLines(s string) []string {
	var out []string
	var cur strings.Builder
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		switch r {
		case '\n', '\v', '\f', '\x1c', '\x1d', '\x1e', '\u0085', '\u2028', '\u2029':
			out = append(out, cur.String())
			cur.Reset()
		case '\r':
			out = append(out, cur.String())
			cur.Reset()
			if i+1 < len(rs) && rs[i+1] == '\n' {
				i++
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

// OneLine aplatit une chaîne sur une seule ligne.
func OneLine(s string) string {
	return strings.Join(strings.FieldsFunc(s, unicode.IsSpace), " ")
}

// CmdResult représente la sortie d'une commande exécutée sous Budget.
type CmdResult struct {
	Code      int
	Out       string
	Err       string
	Incomplet bool
}

// Budget applique une échéance monotone globale et nettoie le groupe de processus de chaque enfant.
type Budget struct {
	Started       time.Time
	Deadline      time.Time
	mu            sync.Mutex
	activePID     int
	killAttempted bool
	killpgFn      func(pid int, sig syscall.Signal) error
}

// NewBudget crée un budget de seconds secondes à partir de maintenant.
func NewBudget(seconds float64) *Budget {
	now := time.Now()
	return &Budget{
		Started:  now,
		Deadline: now.Add(time.Duration(seconds * float64(time.Second))),
		killpgFn: syscall.Kill,
	}
}

// Kill envoie SIGKILL au groupe de processus actif une seule fois par invocation.
func (b *Budget) Kill(postExit bool) error {
	b.mu.Lock()
	pid := b.activePID
	attempted := b.killAttempted
	if pid > 0 && !attempted {
		b.killAttempted = true
	}
	killFn := b.killpgFn
	b.mu.Unlock()

	if pid <= 0 || attempted {
		return nil
	}
	if killFn == nil {
		killFn = syscall.Kill
	}
	err := killFn(-pid, syscall.SIGKILL)
	if err == nil || errors.Is(err, syscall.ESRCH) {
		return nil
	}
	if errors.Is(err, syscall.EPERM) && postExit {
		return nil
	}
	return err
}

// Run exécute argv avec un délai borné par min(timeout, budget restant - 0.3s).
func (b *Budget) Run(argv []string, timeoutSeconds float64, stdin *string, env []string) CmdResult {
	remaining := time.Until(b.Deadline) - 300*time.Millisecond
	if remaining <= 0 {
		return CmdResult{Code: 124, Out: "", Err: "budget global épuisé", Incomplet: true}
	}
	if len(argv) == 0 {
		return CmdResult{Code: 127, Out: "", Err: "empty command", Incomplet: true}
	}

	limit := time.Duration(timeoutSeconds * float64(time.Second))
	if remaining < limit {
		limit = remaining
	}

	rOut, wOut, err := os.Pipe()
	if err != nil {
		return CmdResult{Code: 127, Out: "", Err: err.Error(), Incomplet: true}
	}
	rErr, wErr, err := os.Pipe()
	if err != nil {
		_ = rOut.Close()
		_ = wOut.Close()
		return CmdResult{Code: 127, Out: "", Err: err.Error(), Incomplet: true}
	}

	cmd := exec.Command(argv[0], argv[1:]...)
	if env != nil {
		cmd.Env = env
	}
	cmd.Stdout = wOut
	cmd.Stderr = wErr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	var wIn *os.File
	if stdin != nil {
		rIn, wi, err := os.Pipe()
		if err != nil {
			_ = rOut.Close()
			_ = wOut.Close()
			_ = rErr.Close()
			_ = wErr.Close()
			return CmdResult{Code: 127, Out: "", Err: err.Error(), Incomplet: true}
		}
		cmd.Stdin = rIn
		wIn = wi
		defer func() { _ = rIn.Close() }()
	}

	if err := cmd.Start(); err != nil {
		_ = rOut.Close()
		_ = wOut.Close()
		_ = rErr.Close()
		_ = wErr.Close()
		if wIn != nil {
			_ = wIn.Close()
		}
		return CmdResult{Code: 127, Out: "", Err: err.Error(), Incomplet: true}
	}

	_ = wOut.Close()
	_ = wErr.Close()

	b.mu.Lock()
	b.activePID = cmd.Process.Pid
	b.killAttempted = false
	b.mu.Unlock()

	if wIn != nil {
		go func(f *os.File, data string) {
			_, _ = io.WriteString(f, data)
			_ = f.Close()
		}(wIn, *stdin)
	}

	var outBuf, errBuf bytes.Buffer
	var ioWG sync.WaitGroup
	ioWG.Add(2)
	go func() {
		defer ioWG.Done()
		_, _ = io.Copy(&outBuf, rOut)
		_ = rOut.Close()
	}()
	go func() {
		defer ioWG.Done()
		_, _ = io.Copy(&errBuf, rErr)
		_ = rErr.Close()
	}()

	waitDone := make(chan error, 1)
	go func() {
		waitDone <- cmd.Wait()
	}()

	timer := time.NewTimer(limit)
	defer timer.Stop()

	var waitErr error
	timedOut := false
	select {
	case waitErr = <-waitDone:
	case <-timer.C:
		timedOut = true
		_ = b.Kill(false)
		waitErr = <-waitDone
	}

	// Post-exit cleanup : aucun descendant ne doit survivre.
	_ = b.Kill(true)
	ioWG.Wait()

	b.mu.Lock()
	b.activePID = 0
	b.mu.Unlock()

	if timedOut {
		return CmdResult{
			Code:      124,
			Out:       outBuf.String(),
			Err:       "délai dépassé ; " + errBuf.String(),
			Incomplet: true,
		}
	}

	code := 0
	if waitErr != nil {
		var ee *exec.ExitError
		if errors.As(waitErr, &ee) {
			if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
				code = -int(ws.Signal())
			} else {
				code = ee.ExitCode()
			}
		} else {
			code = 1
		}
	}
	return CmdResult{Code: code, Out: outBuf.String(), Err: errBuf.String(), Incomplet: false}
}

func podReady(pod K8sPod) bool {
	for _, c := range pod.Status.Conditions {
		if c.Type == "Ready" && c.Status == "True" {
			return true
		}
	}
	return false
}

// Temporal évalue l'état temporel d'un ensemble de pods selon la règle 52.1.
func Temporal(pods []K8sPod, now, limit float64, start *float64) (Status, string) {
	errReasons := map[string]bool{
		"CrashLoopBackOff":           true,
		"ImagePullBackOff":           true,
		"ErrImagePull":               true,
		"ErrImageNeverPull":          true,
		"Error":                      true,
		"OOMKilled":                  true,
		"CreateContainerConfigError": true,
		"CreateContainerError":       true,
		"InvalidImageName":           true,
		"RunContainerError":          true,
	}

	var errs []string
	var origins []float64
	var reasons []string

	for _, pod := range pods {
		if pod.Status.Phase == "Succeeded" || podReady(pod) {
			continue
		}
		containers := make([]K8sContainerStatus, 0, len(pod.Status.InitContainerStatuses)+len(pod.Status.ContainerStatuses))
		containers = append(containers, pod.Status.InitContainerStatuses...)
		containers = append(containers, pod.Status.ContainerStatuses...)
		for _, c := range containers {
			reason := ""
			if c.State.Waiting != nil && c.State.Waiting.Reason != "" {
				reason = c.State.Waiting.Reason
			} else if c.State.Terminated != nil && c.State.Terminated.Reason != "" {
				reason = c.State.Terminated.Reason
			}
			if reason != "" {
				reasons = append(reasons, reason)
			}
			exitCode := 0
			if c.State.Terminated != nil {
				exitCode = c.State.Terminated.ExitCode
			}
			if errReasons[reason] || exitCode != 0 {
				if reason != "" {
					errs = append(errs, reason)
				} else {
					errs = append(errs, "sortie en erreur")
				}
			}
		}
		for _, cond := range pod.Status.Conditions {
			if cond.Type == "PodScheduled" && cond.Status == "False" {
				msg := cond.Message
				if msg == "" {
					msg = cond.Reason
				}
				if msg == "" {
					msg = "placement impossible"
				}
				errs = append(errs, msg)
			}
		}
		if pod.Status.Phase == "Failed" {
			r := pod.Status.Reason
			if r == "" {
				r = "Failed"
			}
			errs = append(errs, r)
		}
		for _, cond := range pod.Status.Conditions {
			if cond.Type == "Ready" && cond.Status == "False" {
				if v, ok := EpochRaw(cond.LastTransitionTime); ok {
					origins = append(origins, v)
				}
			}
		}
	}

	if len(errs) > 0 {
		return StatusFail, "erreur courante : " + strings.Join(errs, ", ")
	}
	var origin *float64
	if start != nil {
		origin = start
	} else if len(origins) > 0 {
		m := origins[0]
		for _, v := range origins[1:] {
			if v < m {
				m = v
			}
		}
		origin = &m
	}
	var elapsed *float64
	if origin != nil {
		e := now - *origin
		if e < 0 {
			e = 0
		}
		elapsed = &e
	}
	if elapsed != nil && *elapsed >= limit {
		return StatusFail, fmt.Sprintf("démarrage trop long, service toujours indisponible ; durée %.0f s, délai %.0f s", *elapsed, limit)
	}
	var base string
	if elapsed != nil {
		base = fmt.Sprintf("démarrage en cours ; durée %.0f s, délai %.0f s", *elapsed, limit)
	} else {
		base = "démarrage en cours ; durée inconnue"
	}
	if len(reasons) > 0 {
		base += "; " + strings.Join(reasons, ", ")
	}
	return StatusPending, base
}

// Render produit le rendu texte unique pour le terminal et les appelants de la console.
func Render(report *Report) string {
	lines := []string{fmt.Sprintf("Diagnostic de la plateforme %s — %s, %s, %s",
		report.Plateforme,
		report.Machine,
		report.Dossier,
		report.Date,
	)}

	for _, item := range report.Constats {
		lines = append(lines, fmt.Sprintf("[%s] %s : %s",
			item.Statut,
			item.ID,
			OneLine(item.Texte),
		))
		lines = append(lines, "  Preuve : "+OneLine(marshalJSONSpaced(item.Preuve)))
		for _, sol := range item.Solutions {
			lines = append(lines, "  Solution : "+OneLine(sol.Texte))
		}
	}

	for _, item := range report.NonReleves {
		lines = append(lines, fmt.Sprintf("Non relevé — %s : %s",
			item.ID,
			OneLine(item.Raison),
		))
	}

	if report.Parcours != nil && *report.Parcours != "" {
		pStr := *report.Parcours
		var uniq []string
		seen := map[string]bool{}
		for _, c := range report.Constats {
			if c.Statut != StatusPending && c.Statut != StatusFail {
				continue
			}
			if !seen[c.ID] {
				seen[c.ID] = true
				uniq = append(uniq, c.ID)
			}
		}
		summary := "aucun obstacle détecté"
		if len(uniq) > 0 {
			summary = strings.Join(uniq, ", ")
		}
		lines = append(lines, fmt.Sprintf("Parcours %s : %s ; contrôles non relevés : %d. Aucun succès futur garanti.",
			pStr, summary, len(report.NonReleves)))
	}

	if report.Verdict == VerdictIncomplete {
		var reserves []string
		seen := map[string]bool{}
		for _, c := range report.Constats {
			if c.Statut == StatusPending && !seen[c.ID] {
				seen[c.ID] = true
				reserves = append(reserves, c.ID)
			}
		}
		if len(reserves) > 0 {
			lines = append(lines, "Réserves : "+strings.Join(reserves, ", "))
		}
	}
	lines = append(lines, "Verdict : "+string(report.Verdict))

	if len(report.Causes) > 0 {
		var causeParts []string
		var solParts []string
		for _, c := range report.Constats {
			if c.Statut == StatusFail {
				causeParts = append(causeParts, c.ID+" — "+OneLine(c.Texte))
				for _, s := range c.Solutions {
					solParts = append(solParts, c.ID+" — "+OneLine(s.Texte))
				}
			}
		}
		lines = append(lines, "Cause : "+strings.Join(causeParts, " ; "))
		lines = append(lines, "Solution : "+strings.Join(solParts, " ; "))
	}
	return strings.Join(lines, "\n")
}

func envMapFromOS() map[string]string {
	m := map[string]string{}
	for _, kv := range os.Environ() {
		k, v, ok := strings.Cut(kv, "=")
		if ok {
			m[k] = v
		}
	}
	return m
}

func mapToEnvSlice(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k, v := range m {
		out = append(out, k+"="+v)
	}
	return out
}

func resolvePath(p string) string {
	abs, err := filepath.Abs(p)
	if err != nil {
		abs = filepath.Clean(p)
	}
	if r, err := filepath.EvalSymlinks(abs); err == nil {
		return r
	}
	return abs
}

// Run exécute la ligne de commande et rend le code de sortie.
func Run(args []string, stdout, stderr io.Writer) int {
	return Main(args, stdout, stderr)
}

// Main exécute la ligne de commande `mca-tools diagnostic-helper`.
func Main(args []string, stdout, stderr io.Writer) int {
	return RunForFolder(args, "", "", stdout, stderr)
}

func RunForFolder(args []string, cluster, kubeContext string, stdout, stderr io.Writer) int {
	if len(args) >= 1 && args[0] == "--run" {
		if len(args) < 3 {
			return 2
		}
		t := ParseNumber(args[1], 1)
		budget := NewBudget(t + 0.4)
		res := budget.Run(args[2:], t, nil, nil)
		_, _ = io.WriteString(stdout, res.Out)
		_, _ = io.WriteString(stderr, res.Err)
		return res.Code
	}

	hasJSON := false
	for _, a := range args {
		if a != "--json" {
			return 2
		}
		hasJSON = true
	}

	env := envMapFromOS()
	if cluster != "" {
		env["CLUSTER_NAME"] = cluster
		env["KUBE_CONTEXT"] = kubeContext
		env["CTX"] = kubeContext
	}
	return runReport(env, nil, hasJSON, stdout, stderr)
}

// ReportFailedStart reprend l'étape et le code initiaux sans modifier l'environnement du processus.
func ReportFailedStart(root, cluster, kubeContext, step string, started int64, rc int, stdout, stderr io.Writer) int {
	env := envMapFromOS()
	env["MCA_DIAG_ROOT"] = root
	env["CLUSTER_NAME"] = cluster
	env["KUBE_CONTEXT"] = kubeContext
	env["CTX"] = kubeContext
	env["MCA_IN_DIAGNOSE"] = "1"
	env["MCA_DIAG_INITIAL_STEP"] = step
	env["MCA_DIAG_INITIAL_RC"] = strconv.Itoa(rc)
	env["MCA_DIAG_START_EPOCH"] = strconv.FormatInt(started, 10)
	return runReport(env, nil, false, stdout, stderr)
}

func runReport(env map[string]string, parcours *string, hasJSON bool, stdout, stderr io.Writer) int {
	if err := loadReportSettings(env); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	diag := NewDiagnostic(env)
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(sigCh)
	done := make(chan struct{})
	go func() {
		select {
		case <-sigCh:
			_ = diag.Budget.Kill(false)
		case <-done:
		}
	}()

	report := diag.Collect(parcours)
	close(done)

	if hasJSON {
		out, err := report.MarshalJSONCompact()
		if err != nil {
			_, _ = fmt.Fprintln(stderr, err.Error())
			return 1
		}
		_, _ = fmt.Fprintln(stdout, out)
	} else {
		_, _ = fmt.Fprintln(stdout, Render(report))
	}
	if len(report.Causes) > 0 {
		return 1
	}
	return 0
}
