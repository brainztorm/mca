package ops

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/brainztorm/mca/code/internal/platform/day0"
	"github.com/brainztorm/mca/code/internal/platform/projects"
	"golang.org/x/sync/errgroup"
)

const (
	pannesCMName = "mca-recette-pannes"
)

var panneNames = []string{"osv", "sonar", "omlx", "renovate", "prod"}

func (c commands) readCMData(ctxName, name string) (map[string]string, bool) {
	res := c.kubectl(ctxName, 6*time.Second, "-n", "mca-system", "get", "configmap", name, "-o", "json")
	if res.Err != nil || strings.TrimSpace(res.Stdout) == "" {
		return nil, false
	}
	var cm struct {
		Data map[string]string `json:"data"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &cm); err != nil {
		return nil, false
	}
	return cm.Data, true
}

func (c commands) controllerHealthzFull(ctxName string) (paused bool, ok bool) {
	res := c.kubectl(ctxName, 10*time.Second, "-n", "mca-system", "exec", "deploy/mca-controller",
		"-c", "controller", "--", "sh", "-c", "wget -q -O - http://127.0.0.1:8000/healthz")
	if res.Err != nil {
		return false, false
	}
	var body struct {
		Paused bool `json:"paused"`
	}
	trimmed := strings.TrimSpace(res.Stdout)
	if err := json.Unmarshal([]byte(trimmed), &body); err != nil {
		low := strings.ToLower(trimmed)
		if low == "true" {
			return true, true
		}
		if low == "false" {
			return false, true
		}
		return false, false
	}
	return body.Paused, true
}

func (c commands) controllerStateRaw(ctxName string) (string, error) {
	script := `wget -q -O - --header "Authorization: Bearer $MCA_API_TOKEN" http://127.0.0.1:8000/api/state`
	res := c.kubectl(ctxName, 10*time.Second, "-n", "mca-system", "exec", "deploy/mca-controller",
		"-c", "controller", "--", "sh", "-c", script)
	if res.Err != nil {
		return "", res.Err
	}
	return strings.TrimSpace(res.Stdout), nil
}

func (c commands) controllerActivePromotions(ctxName string) int {
	raw, err := c.controllerStateRaw(ctxName)
	if err != nil || raw == "" {
		return 0
	}
	var state struct {
		Tasks map[string]struct {
			Promotion *struct {
				State string `json:"state"`
			} `json:"promotion"`
		} `json:"tasks"`
	}
	if err := json.Unmarshal([]byte(raw), &state); err != nil {
		return 0
	}
	count := 0
	for _, t := range state.Tasks {
		if t.Promotion != nil && (t.Promotion.State == "committing" || t.Promotion.State == "waiting") {
			count++
		}
	}
	return count
}

func escapeJSONPointerToken(s string) string {
	s = strings.ReplaceAll(s, "~", "~0")
	return strings.ReplaceAll(s, "/", "~1")
}

func (o operation) renovateStaySuspendedReason(ctxName string) string {
	if pannes, ok := o.readCMData(ctxName, pannesCMName); ok && strings.TrimSpace(pannes["renovate"]) != "" {
		return "la panne simulée « renovate » est active (mca-platform reset fault renovate off)"
	}
	stateName := o.readPlatformStateName(ctxName)
	if stateName != "production" && stateName != "test" {
		return "plateforme en pause (mca-platform platform production, ou lancez un test)"
	}
	return ""
}

func (o operation) renovateResume(ctxName string, stdout, stderr io.Writer) {
	if reason := o.renovateStaySuspendedReason(ctxName); reason != "" {
		_, _ = fmt.Fprintf(stdout, "  ✔ Renovate laissé suspendu : %s\n", reason)
		return
	}
	res := o.kubectl(ctxName, 15*time.Second, "-n", "mca-system", "patch", "cronjob", "renovate", "-p", `{"spec":{"suspend":false}}`)
	if res.Err == nil {
		_, _ = fmt.Fprintln(stdout, "  ✔ Renovate réactivé")
		return
	}
	_, _ = fmt.Fprintf(stderr, "  ⚠ Renovate n'a pas pu être réactivé : kubectl --context %s -n mca-system patch cronjob renovate -p '{\"spec\":{\"suspend\":false}}'\n", ctxName)
}

func (o operation) liftGovernanceDerogation(ctxName, reason string, stderr io.Writer) {
	state := o.readStateCM(ctxName)
	if state == nil {
		return
	}
	raw := strings.TrimSpace(state["governance_derogations"])
	if raw == "" {
		return
	}
	found := false
	remaining := make([]string, 0, 2)
	for _, part := range strings.Split(raw, ",") {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		if p == reason {
			found = true
			continue
		}
		remaining = append(remaining, p)
	}
	if !found {
		return
	}
	if len(remaining) > 0 {
		patch, _ := json.Marshal(struct {
			Data struct {
				Derogations string `json:"governance_derogations"`
			} `json:"data"`
		}{
			Data: struct {
				Derogations string `json:"governance_derogations"`
			}{Derogations: strings.Join(remaining, ",")},
		})
		_ = o.kubectl(ctxName, 10*time.Second, "-n", "mca-system", "patch", "configmap", DefaultStateCM, "--type", "merge", "-p", string(patch))
		return
	}
	selfHeal := strings.TrimSpace(state["governance_selfheal"]) != "false"
	appName := strings.TrimSpace(o.getenv("GOVERNANCE_APP_GOUVERNANCE"))
	if appName == "" {
		appName = "mca-services"
	}
	appPatch, _ := json.Marshal(struct {
		Spec struct {
			SyncPolicy struct {
				Automated struct {
					SelfHeal bool `json:"selfHeal"`
				} `json:"automated"`
			} `json:"syncPolicy"`
		} `json:"spec"`
	}{
		Spec: struct {
			SyncPolicy struct {
				Automated struct {
					SelfHeal bool `json:"selfHeal"`
				} `json:"automated"`
			} `json:"syncPolicy"`
		}{
			SyncPolicy: struct {
				Automated struct {
					SelfHeal bool `json:"selfHeal"`
				} `json:"automated"`
			}{
				Automated: struct {
					SelfHeal bool `json:"selfHeal"`
				}{SelfHeal: selfHeal},
			},
		},
	})
	if res := o.kubectl(ctxName, 10*time.Second, "-n", "argocd", "patch", "application", appName, "--type", "merge", "-p", string(appPatch)); res.Err != nil {
		_, _ = fmt.Fprintf(stderr, "  ⚠ réparation automatique de %s non rétablie : kubectl -n argocd patch application %s --type merge -p '{\"spec\":{\"syncPolicy\":{\"automated\":{\"selfHeal\":true}}}}'\n", appName, appName)
	}
	_ = o.kubectl(ctxName, 10*time.Second, "-n", "mca-system", "patch", "configmap", DefaultStateCM, "--type", "merge",
		"-p", `{"data":{"governance_derogations":null,"governance_selfheal":null}}`)
}

type resetHTTPClient struct {
	operation
	forgejoHost        string
	woodpeckerURL      string
	sonarHost          string
	adminUser          string
	adminEmail         string
	adminPass          string
	sonarPass          string
	controllerUsr      string
	renovateUser       string
	platformValuesRepo string
	wpToken            string
}

func (o operation) loadResetSecret(root, key, fallback string) string {
	if v := strings.TrimSpace(o.getenv(key)); v != "" {
		return v
	}
	for _, rel := range []string{
		filepath.Join(".local", "secrets", "mca.secrets.env"),
		filepath.Join("config", "mca.secrets.env.example"),
	} {
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			k, v, ok := strings.Cut(line, "=")
			if ok && strings.TrimSpace(k) == key {
				v = strings.Trim(strings.TrimSpace(v), `"'`)
				if v != "" {
					return v
				}
			}
		}
	}
	return fallback
}

func (o operation) newResetHTTPClient(cfg *FolderConfig) (*resetHTTPClient, error) {
	root := cfg.PlatformDir
	wpTokFile := o.envValue(root, "WOODPECKER_TOKEN_FILE", filepath.Join(root, ".local", "secrets", "woodpecker-token.txt"))
	wpTok := strings.TrimSpace(o.getenv("WOODPECKER_TOKEN"))
	if wpTok == "" {
		if raw, err := os.ReadFile(wpTokFile); err == nil {
			wpTok = strings.TrimSpace(string(raw))
		}
	}
	return &resetHTTPClient{
		operation:          o,
		forgejoHost:        o.envValue(root, "FORGEJO_HOST", "forgejo.mca.local"),
		woodpeckerURL:      "http://" + o.envValue(root, "WOODPECKER_HOST", "woodpecker.mca.local"),
		sonarHost:          o.envValue(root, "SONARQUBE_HOST", "sonarqube.mca.local"),
		adminUser:          o.envValue(root, "ADMIN_USER", "ci-admin"),
		adminEmail:         o.envValue(root, "ADMIN_EMAIL", "ci-admin@example.local"),
		adminPass:          o.loadResetSecret(root, "FORGEJO_ADMIN_PASSWORD", "ChangeMe123!"),
		sonarPass:          o.loadResetSecret(root, "SONAR_ADMIN_PASSWORD", "SonarChangeMe123!"),
		controllerUsr:      o.envValue(root, "CONTROLLER_USER", "mca-controller"),
		renovateUser:       o.envValue(root, "RENOVATE_USER", "renovate-bot"),
		platformValuesRepo: o.envValue(root, "PLATFORM_VALUES_REPO", "platform-values"),
		wpToken:            wpTok,
	}, nil
}

func (o operation) curlSplitHTTP(args ...string) (int, string) {
	full := append([]string{"-s", "-m", "30", "-w", "\n%{http_code}"}, args...)
	res := o.captureCommand(35*time.Second, nil, nil, "curl", full...)
	out := res.Stdout
	idx := strings.LastIndex(out, "\n")
	if idx < 0 {
		code, _ := strconv.Atoi(strings.TrimSpace(out))
		return code, ""
	}
	code, _ := strconv.Atoi(strings.TrimSpace(out[idx+1:]))
	return code, out[:idx]
}

func (c *resetHTTPClient) wpReq(method, path string) (int, string) {
	return c.curlSplitHTTP("-X", method, "-H", "Authorization: Bearer "+c.wpToken, c.woodpeckerURL+"/api"+path)
}

func (c *resetHTTPClient) fjReq(method, path string) (int, string) {
	return c.curlSplitHTTP("-X", method, "-u", c.adminUser+":"+c.adminPass, "http://"+c.forgejoHost+"/api/v1"+path)
}

func (c *resetHTTPClient) fjReqJSON(method, path, body string) (int, string) {
	return c.curlSplitHTTP("-X", method, "-u", c.adminUser+":"+c.adminPass,
		"-H", "Content-Type: application/json", "-d", body, "http://"+c.forgejoHost+"/api/v1"+path)
}

func (c *resetHTTPClient) sonarSearch(q string) (int, []sonarProjectItem) {
	u := "http://" + c.sonarHost + "/api/projects/search?ps=500"
	if q != "" {
		u += "&q=" + q
	}
	code, body := c.curlSplitHTTP("-u", "admin:"+c.sonarPass, u)
	if code != 200 {
		return code, nil
	}
	var resp struct {
		Components []sonarProjectItem `json:"components"`
	}
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		return 0, nil
	}
	return code, resp.Components
}

type sonarProjectItem struct {
	Key              string `json:"key"`
	LastAnalysisDate string `json:"lastAnalysisDate"`
}

func (c *resetHTTPClient) sonarDelete(key string) int {
	code, _ := c.curlSplitHTTP("-X", "POST", "-u", "admin:"+c.sonarPass,
		"--data-urlencode", "project="+key,
		"http://"+c.sonarHost+"/api/projects/delete")
	return code
}

func isProtectedSonarKey(key string, prot map[string]bool) bool {
	if prot[key] {
		return true
	}
	if idx := strings.LastIndex(key, "-pr"); idx > 0 {
		suffix := key[idx+3:]
		if suffix != "" {
			allDigits := true
			for _, r := range suffix {
				if r < '0' || r > '9' {
					allDigits = false
					break
				}
			}
			if allDigits && prot[key[:idx]] {
				return true
			}
		}
	}
	return false
}

func removeProjectFromAppsGitops(ctxName string, c *resetHTTPClient, proj string) error {
	return removeProjectFromAppsGitopsStrict(ctxName, c, proj, io.Discard)
}

func (o operation) panneForget(ctxName, key string) {
	patchBytes, _ := json.Marshal([]struct {
		Op   string `json:"op"`
		Path string `json:"path"`
	}{{Op: "remove", Path: "/data/" + escapeJSONPointerToken(key)}})
	_ = o.kubectl(ctxName, 10*time.Second, "-n", "mca-system", "patch", "configmap", pannesCMName, "--type", "json", "-p", string(patchBytes))
}

const osvDNSProbeScript = `if command -v mca-controller >/dev/null 2>&1; then
  exec mca-controller pod dns-probe
fi
probe() {
  if command -v getent >/dev/null 2>&1; then
    getent hosts "$1" >/dev/null 2>&1
  elif command -v nslookup >/dev/null 2>&1; then
    nslookup "$1" >/dev/null 2>&1
  else
    return 1
  fi
}
a=0; b=0
probe api.osv.dev && a=1
probe github.com && b=1
if [ "$a" -eq 1 ] && [ "$b" -eq 1 ]; then
  echo up
elif [ "$a" -eq 0 ] && [ "$b" -eq 0 ]; then
  echo down
else
  echo partiel
fi`

func (o operation) panneOSVWaitUp(ctxName string, stderr io.Writer) {
	(commands{}).waitForOSV(ctxName, o.platformSeconds("PANNE_WAIT_SECONDS", 120), o.recetteSleepDuration(3), stderr)
}

func (c commands) waitForOSV(ctxName string, limit int, step time.Duration, stderr io.Writer) {
	deadline := time.Now().Add(time.Duration(limit) * time.Second)
	for i := 0; ; i++ {
		res := c.kubectl(ctxName, 10*time.Second, "-n", "mca-system", "exec", "deploy/mca-controller",
			"-c", "controller", "--", "sh", "-c", osvDNSProbeScript)
		state := "inconnu"
		if res.Err == nil && strings.TrimSpace(res.Stdout) != "" {
			state = strings.TrimSpace(res.Stdout)
		}
		if state == "up" {
			return
		}
		if !time.Now().Before(deadline) || (step == 0 && i >= 1) {
			_, _ = fmt.Fprintf(stderr, "  ⚠ api.osv.dev et github.com ne sont toujours pas 'up' vus du cluster après %d s (état : %s) : ne lancez pas le scénario avant\n", limit, state)
			return
		}
		if step > 0 {
			time.Sleep(step)
		}
	}
}

func panneLibelle(name, state, saved string) string {
	since := "depuis ?"
	if ts, err := strconv.ParseInt(strings.TrimSpace(saved), 10, 64); err == nil && ts > 0 {
		since = "depuis " + time.Unix(ts, 0).Format("15:04")
	}
	switch name + ":" + state {
	case "osv:normal":
		return "base de vulnérabilités (OSV) joignable par le cluster           (panne « osv », PANNE-2)"
	case "osv:coupé":
		return fmt.Sprintf("base de vulnérabilités (OSV) rendue injoignable, %s        (panne « osv », PANNE-2)", since)
	case "sonar:normal":
		return "SonarQube en marche                                             (panne « sonar », PANNE-3)"
	case "sonar:coupé":
		return fmt.Sprintf("SonarQube arrêté (réglage d'origine mémorisé : %s)              (panne « sonar », PANNE-3)", saved)
	case "omlx:normal":
		return "IA locale (oMLX) joignable par les agents de réparation         (panne « omlx », PANNE-1)"
	case "omlx:coupé":
		return "IA locale (oMLX) coupée des agents de réparation                (panne « omlx », PANNE-1)"
	case "renovate:normal":
		return "Renovate passe à l'heure prévue                                 (panne « renovate », SEC-9)"
	case "renovate:coupé":
		return fmt.Sprintf("Renovate suspendu, %s                                      (panne « renovate », SEC-9)", since)
	case "prod:normal":
		return "production libre de démarrer une nouvelle version               (panne « prod », CD-3)"
	case "prod:coupé":
		return fmt.Sprintf("production de %s-prod bloquée à 1 pod (nouvelle version impossible) (panne « prod », CD-3)", saved)
	default:
		return name
	}
}

func (o operation) faultStatus(ctxName string, stdout io.Writer) {
	data, _ := o.readCMData(ctxName, pannesCMName)
	_, _ = fmt.Fprintln(stdout, "--- Pannes simulées : certains scénarios coupent volontairement un composant, le temps du test, puis le rétablissent")
	anyActive := 0
	for _, name := range panneNames {
		v := strings.TrimSpace(data[name])
		if v != "" {
			anyActive++
			_, _ = fmt.Fprintf(stdout, "  ⚠ COUPÉ   %s\n", panneLibelle(name, "coupé", v))
		} else {
			_, _ = fmt.Fprintf(stdout, "  ✔ normal  %s\n", panneLibelle(name, "normal", ""))
		}
	}
	if anyActive > 0 {
		_, _ = fmt.Fprintf(stdout, "  → %d panne(s) simulée(s) en cours : à rétablir avant tout autre scénario : mca-platform reset fault off --all\n", anyActive)
	} else {
		_, _ = fmt.Fprintln(stdout, "  → aucune panne simulée en cours : tous les composants fonctionnent normalement, rien à rétablir")
	}
}

// faultOffAll répare chaque panne simulée enregistrée dans mca-recette-pannes avant d'effacer sa clé (H185).
func (o operation) faultOffAll(ctxName string, stdout, stderr io.Writer) error {
	data, ok := o.readCMData(ctxName, pannesCMName)
	if ok {
		for _, name := range panneNames {
			saved := strings.TrimSpace(data[name])
			if saved == "" {
				continue
			}
			switch name {
			case "osv":
				_ = o.kubectl(ctxName, 10*time.Second, "-n", "kube-system", "patch", "configmap", "coredns-custom",
					"--type", "json", "-p", `[{"op":"remove","path":"/data/mca-recette-osv.server"}]`)
				o.panneForget(ctxName, "osv")
				o.panneOSVWaitUp(ctxName, stderr)
				_, _ = fmt.Fprintln(stdout, "  ✔ panne osv levée : api.osv.dev et github.com se résolvent de nouveau (vérifié)")
			case "sonar":
				sh := strings.TrimSpace(strings.TrimPrefix(saved, "selfHeal="))
				if sh != "false" {
					sh = "true"
				}
				if res := o.kubectl(ctxName, 15*time.Second, "-n", "sonarqube", "scale", "statefulset", "sonarqube-sonarqube", "--replicas=1"); res.Err != nil {
					return fmt.Errorf("réparation panne sonar (scale) impossible : %w", res.Err)
				}
				if res := o.kubectl(ctxName, 15*time.Second, "-n", "argocd", "patch", "application", "sonarqube-app", "--type", "merge",
					"-p", fmt.Sprintf(`{"spec":{"syncPolicy":{"automated":{"selfHeal":%s}}}}`, sh)); res.Err != nil {
					return fmt.Errorf("réparation panne sonar (selfHeal) impossible : %w", res.Err)
				}
				o.panneForget(ctxName, "sonar")
				_, _ = fmt.Fprintf(stdout, "  ✔ panne sonar levée : SonarQube redémarre (1 à 3 min), selfHeal=%s rétabli\n", sh)
			case "omlx":
				patch := fmt.Sprintf(`{"spec":%s}`, saved)
				if res := o.kubectl(ctxName, 15*time.Second, "-n", "mca-workers", "patch", "networkpolicy", "workers-common-egress",
					"--type", "merge", "-p", patch); res.Err != nil {
					return fmt.Errorf("réparation panne omlx (NetworkPolicy) impossible : %w", res.Err)
				}
				o.liftGovernanceDerogation(ctxName, "panne-omlx", stderr)
				o.panneForget(ctxName, "omlx")
				_, _ = fmt.Fprintln(stdout, "  ✔ panne omlx levée : politique réseau d'origine rétablie")
			case "renovate":
				o.panneForget(ctxName, "renovate")
				if reason := o.renovateStaySuspendedReason(ctxName); reason != "" {
					_, _ = fmt.Fprintf(stdout, "  ✔ panne renovate levée : CronJob laissé suspendu (%s)\n", reason)
				} else {
					if res := o.kubectl(ctxName, 15*time.Second, "-n", "mca-system", "patch", "cronjob", "renovate",
						"-p", `{"spec":{"suspend":false}}`); res.Err != nil {
						return fmt.Errorf("réparation panne renovate impossible : %w", res.Err)
					}
					_, _ = fmt.Fprintln(stdout, "  ✔ panne renovate levée : CronJob actif")
				}
			case "prod":
				if res := o.kubectl(ctxName, 15*time.Second, "-n", saved+"-prod", "delete", "quota", "mca-recette-prod", "--ignore-not-found"); res.Err != nil {
					return fmt.Errorf("réparation panne prod sur %s-prod impossible : %w", saved, res.Err)
				}
				o.panneForget(ctxName, "prod")
				_, _ = fmt.Fprintf(stdout, "  ✔ panne prod levée sur %s-prod (quota retiré ; reprise du projet : mca-platform day0 --resume-project %s \"…\")\n", saved, saved)
			}
		}
	}
	o.faultStatus(ctxName, stdout)
	return nil
}

// stopRenovateJobsKeepingPreflight arrête les Jobs Renovate actifs sans tuer renovate-preflight (parité `renovate_arreter_passage`, H195).
func (o operation) stopRenovateJobsKeepingPreflight(ctxName string, stdout, stderr io.Writer) {
	all := o.activeRenovateJobs(ctxName)
	var passages []string
	preflightActive := false
	for _, j := range all {
		if j == "renovate-preflight" {
			preflightActive = true
			continue
		}
		passages = append(passages, j)
	}
	if preflightActive {
		_, _ = fmt.Fprintln(stderr, "  ⚠ essai à blanc de Renovate en cours (renovate-preflight) : laissé tel quel (il n'écrit rien) ; son verdict peut être faussé par la remise à zéro : relancez --renovate-preflight ensuite si besoin")
	}
	if len(passages) == 0 {
		_, _ = fmt.Fprintln(stdout, "  ✔ aucun passage de Renovate en cours")
		return
	}
	secs := o.platformSeconds("RECETTE_ARRET_RENOVATE_SECONDES", 60)
	names := strings.Join(passages, " ")
	o.platformMilestone(stdout, "renovate-arret", "Le passage de Renovate en cours est arrêté pour démarrer tout de suite")
	_, _ = fmt.Fprintf(stdout, "  un passage de Renovate est en cours (%s) : arrêt (au plus %d s)…\n", names, secs)
	args := append([]string{"-n", "mca-system", "delete", "job"}, passages...)
	args = append(args, "--ignore-not-found", "--cascade=foreground", "--wait=true", fmt.Sprintf("--timeout=%ds", secs))
	failed := o.kubectl(ctxName, time.Duration(secs+10)*time.Second, args...).Err != nil
	for _, name := range passages {
		res := o.kubectl(ctxName, 6*time.Second, "-n", "mca-system", "get", "pods", "-l", "job-name="+name, "-o", "name")
		if strings.TrimSpace(res.Stdout) != "" {
			failed = true
		}
	}
	if failed {
		_, _ = fmt.Fprintf(stderr, "  ⚠ le passage de Renovate (%s) n'a pas pu être arrêté en %d s : le travail continue ; ce passage peut échouer sur un dépôt supprimé et `--verify` le signalerait jusqu'au passage suivant\n", names, secs)
	} else {
		_, _ = fmt.Fprintln(stdout, "  ✔ passage de Renovate arrêté pour démarrer tout de suite ; le prochain passage reprendra son travail")
	}
}

type renovatePauseGuard struct {
	operation
	ctxName string
	stdout  io.Writer
	stderr  io.Writer
	mu      sync.Mutex
	level   int
	sigCh   chan os.Signal
	stopCh  chan struct{}
}

func (o operation) newRenovatePauseGuard(ctxName string, stdout, stderr io.Writer) *renovatePauseGuard {
	return &renovatePauseGuard{operation: o, ctxName: ctxName, stdout: stdout, stderr: stderr}
}

func (g *renovatePauseGuard) isNested() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.level > 1
}

func (g *renovatePauseGuard) pause() error {
	g.mu.Lock()
	g.level++
	if g.level > 1 {
		g.mu.Unlock()
		return nil
	}
	g.mu.Unlock()

	if res := g.kubectl(g.ctxName, 15*time.Second, "-n", "mca-system", "patch", "cronjob", "renovate", "-p", `{"spec":{"suspend":true}}`); res.Err != nil {
		g.mu.Lock()
		g.level--
		g.mu.Unlock()
		return errors.New("impossible de suspendre le CronJob Renovate : rien n'a été supprimé")
	}

	g.mu.Lock()
	g.sigCh = make(chan os.Signal, 2)
	g.stopCh = make(chan struct{})
	sigCh := g.sigCh
	stopCh := g.stopCh
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		select {
		case <-sigCh:
			g.resumeOnExit()
		case <-stopCh:
		}
	}()
	g.mu.Unlock()

	g.platformMilestone(g.stdout, "renovate-pause", "Le robot des mises à jour (Renovate) est mis en pause")
	_, _ = fmt.Fprintln(g.stdout, "  ✔ Renovate suspendu le temps du travail (réactivé à la fin, même en cas d'erreur)")
	g.stopRenovateJobsKeepingPreflight(g.ctxName, g.stdout, g.stderr)
	return nil
}

func (g *renovatePauseGuard) stopSignalsLocked() {
	if g.sigCh != nil {
		signal.Stop(g.sigCh)
		g.sigCh = nil
	}
	if g.stopCh != nil {
		close(g.stopCh)
		g.stopCh = nil
	}
}

func (g *renovatePauseGuard) resume() {
	g.mu.Lock()
	if g.level <= 0 {
		g.mu.Unlock()
		return
	}
	g.level--
	if g.level > 0 {
		g.mu.Unlock()
		return
	}
	g.stopSignalsLocked()
	g.mu.Unlock()
	g.renovateResume(g.ctxName, g.stdout, g.stderr)
}

func (g *renovatePauseGuard) resumeOnExit() {
	g.mu.Lock()
	if g.level <= 0 {
		g.mu.Unlock()
		return
	}
	g.level = 0
	g.stopSignalsLocked()
	g.mu.Unlock()
	g.renovateResume(g.ctxName, g.stdout, g.stderr)
}

func (o operation) recordResetDurationAndClearTestCoupe(ctxName, stateFile string, dur int64) {
	rawMap := map[string]json.RawMessage{}
	if data, err := os.ReadFile(stateFile); err == nil {
		_ = json.Unmarshal(data, &rawMap)
	}
	if b, err := json.Marshal(dur); err == nil {
		rawMap["duree_remise_recette_s"] = b
	}
	delete(rawMap, "test_coupe")
	if out, err := json.MarshalIndent(rawMap, "", "  "); err == nil {
		if err := os.MkdirAll(filepath.Dir(stateFile), 0o755); err == nil {
			tmp := stateFile + ".tmp"
			if os.WriteFile(tmp, append(out, '\n'), 0o600) == nil {
				_ = os.Rename(tmp, stateFile)
			}
		}
	}
	if cm := o.readStateCM(ctxName); strings.TrimSpace(cm["test_coupe"]) != "" {
		_ = o.kubectl(ctxName, 10*time.Second, "-n", "mca-system", "patch", "configmap", DefaultStateCM,
			"--type", "merge", "-p", `{"data":{"test_coupe":null}}`)
	}
}

func runInternalStopResetTransaction(cfg *FolderConfig, sansTrim bool, stdout, stderr io.Writer) int {
	return (operation{}).runInternalStopResetTransaction(cfg, sansTrim, stdout, stderr)
}

func (o operation) runInternalStopResetTransaction(cfg *FolderConfig, sansTrim bool, stdout, stderr io.Writer) int {
	if _, rc := o.ownerCheck(cfg, "start", stderr); rc != 0 {
		return rc
	}
	return o.runInternalStopResetBody(cfg, sansTrim, stdout, stderr)
}

// runInternalStopReset exécute la remise à zéro interne appelée par `platform stop` (en test) et `platform stop-and-reset`.

func (o operation) runInternalStopReset(cfg *FolderConfig, stdout, stderr io.Writer) int {
	return o.runInternalStopResetTransaction(cfg, true, stdout, stderr)
}

// runInternalStopResetBody exécute le corps complet de la remise à zéro de la recette (parité `remise_a_zero_body`, H185-H196).
func (o operation) runInternalStopResetBody(cfg *FolderConfig, sansTrim bool, stdout, stderr io.Writer) int {
	startWall := time.Now()
	ctxName := cfg.KubeContext
	root := cfg.PlatformDir
	projectsFile := filepath.Join(root, "config", "projects.yaml")
	recetteDir := o.recetteDirectory(root)
	stateFile := o.stateFilePath(root)

	client, err := o.newResetHTTPClient(cfg)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : initialisation client HTTP impossible : %v\n", err)
		return 1
	}

	// 1. Date T0 à l'horloge Forgejo (repli horloge Mac, H192) et préflight Woodpecker AVANT toute destruction.
	t0Platform := client.recetteT0()
	if client.wpToken == "" {
		_, _ = fmt.Fprintln(stderr, "Erreur : jeton Woodpecker absent ou refusé (HTTP ?) : la remise à zéro ne peut ni effacer ni vérifier les historiques de Woodpecker. Rien n'a été fait. Créez le jeton (mca-platform day0 --finalize), puis relancez.")
		return 1
	}
	if wpCode, _ := client.wpReq("GET", "/user"); wpCode != 200 {
		_, _ = fmt.Fprintf(stderr, "Erreur : jeton Woodpecker absent ou refusé (HTTP %d) : la remise à zéro ne peut ni effacer ni vérifier les historiques de Woodpecker. Rien n'a été fait. Créez le jeton (mca-platform day0 --finalize), puis relancez.\n", wpCode)
		return 1
	}

	// 2. Annonce de début et estimation de durée (H196).
	_, _ = fmt.Fprintln(stdout, "\n==> Remise à zéro de la recette : état de départ du Quick Start UAT")
	if last := jsonIntPtr(ReadStateFile(stateFile), "duree_remise_recette_s"); last != nil && *last >= 0 {
		_, _ = fmt.Fprintf(stdout, "  Durée : environ %d min (dernière fois : %d min %d s).\n", (*last+59)/60, *last/60, *last%60)
	} else {
		_, _ = fmt.Fprintln(stdout, "  Durée : environ 2 min (la durée mesurée sera annoncée la prochaine fois).")
	}

	// 3. Levée des retenues et pause Renovate coordonnée (H195).
	pauseGuard := o.newRenovatePauseGuard(ctxName, stdout, stderr)
	defer pauseGuard.resumeOnExit()
	if err := pauseGuard.pause(); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}

	// 4. Inventaire des projets de recette (dossiers avec contract.yaml uniquement) et retrait ciblé (H186-H189).
	recetteProjects, err := projects.RecetteProjects(recetteDir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : inventaire des projets de recette : %v\n", err)
		return 1
	}
	recetteSet := make(map[string]bool, len(recetteProjects))
	var toRemove []string
	for _, n := range recetteProjects {
		if n == "mca" {
			continue
		}
		recetteSet[n] = true
		traces := o.projectTracesReset(ctxName, projectsFile, client, n)
		if len(traces) > 0 {
			_, _ = fmt.Fprintf(stdout, "  %s : en place (%s) → retrait\n", n, strings.Join(traces, ", "))
			toRemove = append(toRemove, n)
		} else {
			_, _ = fmt.Fprintf(stdout, "  ✔ %s : absent, rien à retirer\n", n)
		}
	}
	for _, proj := range toRemove {
		if err := o.removeProjectInReset(cfg, client, proj, stdout, stderr); err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
			return 1
		}
	}

	// 5. Remise à neuf de demo-app (H190).
	if err := o.demoAppANeuf(cfg, client, pauseGuard, stdout, stderr); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}

	// 6. Autres dépôts de la plateforme (infra-gitops, apps-gitops, valeurs) si historique (H191).
	_, _ = fmt.Fprintln(stdout, "\n==> Remise à zéro de la recette : historiques vierges (Forgejo, Woodpecker, SonarQube)")
	o.platformMilestone(stdout, "depots-neufs", "Les dépôts de la plateforme (infra, GitOps, valeurs) sont recréés à neuf s'ils gardent l'historique d'une campagne")
	if err := o.depotsANeufSiHistorique(cfg, client, pauseGuard, []string{"infra-gitops", "apps-gitops", client.platformValuesRepo}, stdout, stderr); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}

	// 7. Suppression des analyses SonarQube antérieures à T0 (H192).
	o.platformMilestone(stdout, "sonar-vierge", "SonarQube est vidé des analyses des campagnes précédentes")
	protectedSonar := buildProtectedSonarSetYAML(root, recetteSet)
	// Les nettoyages SonarQube et des preuves Forgejo ne partagent aucun objet.
	o.platformMilestone(stdout, "traces", "Les traces des tests précédents sont effacées (preuves, comptes de test)")
	if err := runIndependentResetSteps(o.getenv("MCA_RESET_SEQUENTIAL") == "1", stdout,
		func(w io.Writer) error { return client.sonarSupprimerAvant(t0Platform, protectedSonar, w) },
		func(w io.Writer) error {
			_, _ = fmt.Fprintln(w, "\n==> Remise à zéro de la recette : preuves et comptes de test")
			return client.preuvesSupprimer(root, w)
		},
	); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}
	if err := client.comptesDeTestSupprimer(stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}

	// 9. Contrôle final cumulatif GO / NO-GO (H193).
	if err := o.recetteVerifierVierge(cfg, client, t0Platform, protectedSonar, stdout, stderr); err != nil {
		return 1
	}

	// 10. Levée finale des pannes simulées, délais normaux et reprise Renovate (H185, H195).
	_, _ = fmt.Fprintln(stdout, "\n==> Remise à zéro de la recette : pannes simulées")
	o.platformMilestone(stdout, "pannes-delais", "Les pannes simulées et les délais accélérés sont annulés")
	_, _ = fmt.Fprintln(stdout, "  (les scénarios PANNE-1 à 3, SEC-9 et CD-3 coupent volontairement un composant ; une coupure oubliée fausserait les tests suivants)")
	if err := o.faultOffAll(ctxName, stdout, stderr); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}
	pauseGuard.resume()

	// 11. Trim des nœuds sauf si MCA_SANS_TRIM=1 (H196).
	if !sansTrim {
		o.platformMilestone(stdout, "trim", "La place libérée dans les machines virtuelles est rendue au Mac")
		if rc := day0.RunTrimNodes(context.Background(), o.buildDay0ConfigForReset(cfg), day0CommandRunner{o.commands}, stdout, stderr); rc != 0 {
			_, _ = fmt.Fprintln(stderr, "  ⚠ espace des VM non rendu au Mac ; à relancer : mca-platform day0 --trim-nodes")
		}
	}

	o.platformMilestone(stdout, "verify", "Contrôle final de la plateforme")
	if rc := o.runDay0Subcommand([]string{"--root", root, "--verify"}, nil, nil, stdout, stderr); rc != 0 {
		_, _ = fmt.Fprintf(stderr, "Erreur : contrôle final day0 --verify (code %d)\n", rc)
		return 1
	}

	// 12. Durée mesurée, effacement de test_coupe et bilan final Quick Start (H196).
	o.recordResetDurationAndClearTestCoupe(ctxName, stateFile, int64(time.Since(startWall).Seconds()))
	_, _ = fmt.Fprintln(stdout, "\n==> Remise à zéro de la recette : terminée")
	removedSuffix := ""
	if len(toRemove) > 0 {
		removedSuffix = " (retiré(s) : " + strings.Join(toRemove, " ") + ")"
	}
	_, _ = fmt.Fprintf(stdout, "  ✔ aucun projet de démonstration%s, demo-app à neuf, historiques vierges dans Forgejo, Woodpecker et SonarQube, aucune preuve ni compte de test, aucune panne simulée, délais normaux\n", removedSuffix)
	_, _ = fmt.Fprintln(stdout, "  L'installation, les images et la production de demo-app (même image) n'ont pas été touchées.")
	o.platformMilestone(stdout, "fin", "Remise à zéro terminée")
	return 0
}

func runIndependentResetSteps(sequential bool, stdout io.Writer, steps ...func(io.Writer) error) error {
	if sequential {
		for _, step := range steps {
			if err := step(stdout); err != nil {
				return err
			}
		}
		return nil
	}
	var group errgroup.Group
	output := make([]bytes.Buffer, len(steps))
	for i, step := range steps {
		group.Go(func() error { return step(&output[i]) })
	}
	err := group.Wait()
	for i := range output {
		_, _ = output[i].WriteTo(stdout)
	}
	return err
}

func (o operation) waitControllerHealthy(ctxName string) bool {
	deadline := time.Now().Add(120 * time.Second)
	for {
		if _, ok := o.controllerHealthzFull(ctxName); ok {
			return true
		}
		if !time.Now().Before(deadline) {
			return false
		}
		time.Sleep(time.Second)
	}
}
