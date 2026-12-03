// Package sonargate est le portage Go du script `apply_gate.py` du Job PostSync de SonarQube (MCA-389, lot 3, contrat C-064) :
// applique la porte de qualité décrite dans gate.json, de façon idempotente (crée ce qui manque, corrige ce qui diffère, retire les
// conditions en trop, la met par défaut). Mêmes variables d'environnement, mêmes appels, mêmes messages, mêmes codes de sortie.
package sonargate

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Out et Err reçoivent la sortie standard et la sortie d'erreur.
var (
	Out io.Writer = os.Stdout
	Err io.Writer = os.Stderr
)

type exitError struct{ msg string }

func (e exitError) Error() string { return e.msg }

func die(format string, a ...any) { panic(exitError{fmt.Sprintf(format, a...)}) }

type gate struct {
	Name       string `json:"name"`
	Conditions []struct {
		Metric string `json:"metric"`
		Op     string `json:"op"`
		Error  string `json:"error"`
	} `json:"conditions"`
	Default bool `json:"default"`
}

type systemStatusResponse struct {
	Status string `json:"status"`
}

type authValidateResponse struct {
	Valid bool `json:"valid"`
}

// flexString décode une valeur JSON chaîne, nombre ou booléen sous forme textuelle (ex. id ou seuil de condition SonarQube).
type flexString string

func (f *flexString) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		*f = ""
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		*f = flexString(s)
		return nil
	}
	*f = flexString(trimmed)
	return nil
}

type qualityGateCondition struct {
	ID     flexString `json:"id"`
	Metric string     `json:"metric"`
	Op     string     `json:"op"`
	Error  flexString `json:"error"`
}

type qualityGateShowResponse struct {
	Conditions []qualityGateCondition `json:"conditions"`
}

type client struct {
	base, auth string
}

// call fait un appel : formulaire dans le corps pour POST, paramètres dans l'adresse pour GET, champs dans l'ordre d'écriture.
func (c *client) call(method, path string, dst any, fields ...[2]string) int {
	var form []string
	for _, f := range fields {
		form = append(form, url.QueryEscape(f[0])+"="+url.QueryEscape(f[1]))
	}
	target := c.base + path
	var body io.Reader
	if method == http.MethodPost {
		body = strings.NewReader(strings.Join(form, "&"))
	} else if len(form) > 0 {
		target += "?" + strings.Join(form, "&")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		panic(err)
	}
	req.Header.Set("Authorization", c.auth)
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	resp, err := (&http.Client{Transport: &http.Transport{DisableCompression: true}}).Do(req)
	if err != nil {
		panic(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return resp.StatusCode
	}
	if dst != nil && strings.TrimSpace(string(raw)) != "" {
		if err := json.Unmarshal(raw, dst); err != nil {
			panic(err)
		}
	}
	return resp.StatusCode
}

func envOr(name, def string) string {
	if v, ok := os.LookupEnv(name); ok {
		return v
	}
	return def
}

func (c *client) waitReadyLoop(delay int, pause float64) {
	deadline := time.Now().Add(time.Duration(delay) * time.Second)
	for time.Now().Before(deadline) {
		if c.isReady() {
			return
		}
		time.Sleep(time.Duration(pause * float64(time.Second)))
	}
	die("SonarQube ou son mot de passe d'administration n'est pas prêt après %d s", delay)
}

func (c *client) isReady() (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			ok = false
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, c.base+"/api/system/status", nil)
	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		return false
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 400 {
		return false
	}
	var st systemStatusResponse
	if json.NewDecoder(resp.Body).Decode(&st) != nil || st.Status != "UP" {
		return false
	}
	var auth authValidateResponse
	code := c.call(http.MethodGet, "/api/authentication/validate", &auth)
	return code == http.StatusOK && auth.Valid
}

// Main applique la porte et rend le code de sortie (0, ou 1 avec le message sur la sortie d'erreur).
func Main() (code int) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(exitError); ok {
				_, _ = fmt.Fprintln(Err, e.msg)
			} else {
				_, _ = fmt.Fprintf(Err, "erreur : %v\n", r)
			}
			code = 1
		}
	}()
	base := envOr("SONAR_URL", "http://sonarqube-sonarqube.sonarqube.svc.cluster.local:9000")
	raw, err := os.ReadFile(envOr("GATE_FILE", "/etc/sonar-quality-gate/gate.json"))
	if err != nil {
		panic(err)
	}
	var g gate
	if err := json.Unmarshal(raw, &g); err != nil {
		panic(err)
	}
	pw, err := os.ReadFile(envOr("PASSWORD_FILE", "/etc/sonar-admin/password"))
	if err != nil {
		panic(err)
	}
	delay, err := strconv.Atoi(strings.TrimSpace(envOr("ATTENTE_SECONDES", "1500")))
	if err != nil {
		panic(err)
	}
	pause, err := strconv.ParseFloat(strings.TrimSpace(envOr("PAUSE_SECONDES", "10")), 64)
	if err != nil {
		panic(err)
	}
	c := &client{base: base, auth: "Basic " + base64.StdEncoding.EncodeToString([]byte("admin:"+strings.TrimSpace(string(pw))))}
	c.waitReadyLoop(delay, pause)
	name := g.Name
	var gateBody qualityGateShowResponse
	status := c.call(http.MethodGet, "/api/qualitygates/show", &gateBody, [2]string{"name", name})
	if status == http.StatusNotFound || status == http.StatusBadRequest {
		if st := c.call(http.MethodPost, "/api/qualitygates/create", nil, [2]string{"name", name}); st != http.StatusOK {
			die("création de la porte %s impossible (HTTP %d)", name, st)
		}
		_, _ = fmt.Fprintf(Out, "porte %s créée\n", name)
		gateBody = qualityGateShowResponse{}
		status = c.call(http.MethodGet, "/api/qualitygates/show", &gateBody, [2]string{"name", name})
	}
	if status != http.StatusOK {
		die("lecture de la porte %s impossible (HTTP %d)", name, status)
	}
	wanted := map[string]struct{ op, err string }{}
	for _, cond := range g.Conditions {
		wanted[cond.Metric] = struct{ op, err string }{cond.Op, cond.Error}
	}
	// Une porte neuve hérite de conditions « nouveau code » : seules les voulues restent.
	for _, cond := range gateBody.Conditions {
		w, has := wanted[cond.Metric]
		if !has || cond.Op != w.op || string(cond.Error) != w.err {
			if st := c.call(http.MethodPost, "/api/qualitygates/delete_condition", nil, [2]string{"id", string(cond.ID)}); st != http.StatusOK && st != http.StatusNoContent {
				die("suppression de la condition %s impossible (HTTP %d)", cond.Metric, st)
			}
			_, _ = fmt.Fprintf(Out, "condition %s retirée\n", cond.Metric)
		}
	}
	var after qualityGateShowResponse
	c.call(http.MethodGet, "/api/qualitygates/show", &after, [2]string{"name", name})
	present := map[string]bool{}
	for _, cond := range after.Conditions {
		present[cond.Metric] = true
	}
	for _, cond := range g.Conditions {
		if !present[cond.Metric] {
			if st := c.call(http.MethodPost, "/api/qualitygates/create_condition", nil, [2]string{"gateName", name}, [2]string{"metric", cond.Metric},
				[2]string{"op", cond.Op}, [2]string{"error", cond.Error}); st != http.StatusOK {
				die("condition %s impossible (HTTP %d)", cond.Metric, st)
			}
			_, _ = fmt.Fprintf(Out, "condition %s posée\n", cond.Metric)
		}
	}
	if g.Default {
		if st := c.call(http.MethodPost, "/api/qualitygates/set_as_default", nil, [2]string{"name", name}); st != http.StatusOK && st != http.StatusNoContent {
			die("porte %s non définie par défaut (HTTP %d)", name, st)
		}
	}
	metrics := make([]string, 0, len(wanted))
	for m := range wanted {
		metrics = append(metrics, m)
	}
	sort.Strings(metrics)
	_, _ = fmt.Fprintf(Out, "porte %s par défaut : %s\n", name, strings.Join(metrics, ", "))
	return 0
}
