package controller

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/store"
)

// Sous-commandes locales du pod (C-124) : ce que les scripts d'exploitation obtenaient en envoyant un fragment Python au pod du contrôleur
// (`kubectl exec … python3 -c`). Chaque sous-commande reproduit la sortie exacte et le code de sortie de son fragment d'origine.

const localBase = "http://127.0.0.1:8000"

type httpFail struct {
	code int
	body string
}

func (e *httpFail) Error() string { return fmt.Sprintf("HTTP Error %d", e.code) }

type podPyErr struct {
	typ string
	msg string
}

func (e *podPyErr) Error() string { return e.typ + ": " + e.msg }

func podCallRaw(method, path string, body []byte, auth bool, timeout time.Duration) ([]byte, error) {
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, localBase+path, rdr)
	if err != nil {
		return nil, err
	}
	if auth {
		token, ok := os.LookupEnv("MCA_API_TOKEN")
		if !ok {
			return nil, &podPyErr{typ: "KeyError", msg: "'MCA_API_TOKEN'"}
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, &httpFail{resp.StatusCode, string(raw)}
	}
	return raw, nil
}

func trace(errw io.Writer, err error) int {
	_, _ = fmt.Fprintf(errw, "Traceback (most recent call last):\n%v\n", err)
	return 1
}

func printlnPy(out io.Writer, parts ...string) { _, _ = fmt.Fprintln(out, strings.Join(parts, " ")) }

// postRaw écrit le corps de la réponse tel quel (`print(urlopen(req).read().decode())`).
func postRaw(out, errw io.Writer, path string, payload any, timeout time.Duration) int {
	body, err := json.Marshal(payload)
	if err != nil {
		return trace(errw, err)
	}
	req, err := http.NewRequest("POST", localBase+path, bytes.NewReader(body))
	if err != nil {
		return trace(errw, err)
	}
	token, ok := os.LookupEnv("MCA_API_TOKEN")
	if !ok {
		return trace(errw, &podPyErr{typ: "KeyError", msg: "'MCA_API_TOKEN'"})
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: timeout}).Do(req)
	if err != nil {
		return trace(errw, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	_, _ = fmt.Fprintln(out, string(raw))
	if resp.StatusCode >= 400 {
		return 1
	}
	return 0
}

func formatPyHalted(m map[string]store.HaltedEntry) string {
	if len(m) == 0 {
		return "{}"
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, len(keys))
	for i, k := range keys {
		v := m[k]
		switch {
		case v.IsZero():
			parts[i] = fmt.Sprintf("'%s': None", k)
		case len(v.RawObject()) > 0:
			parts[i] = fmt.Sprintf("'%s': %s", k, string(v.RawObject()))
		default:
			parts[i] = fmt.Sprintf("'%s': '%s'", k, v.Reason())
		}
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// PodMain exécute une sous-commande locale du pod.
func PodMain(args []string, out, errw io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprintln(errw, "usage : mca-controller pod <state-test|paused|pause|resume-project|operations|secrets-match|dns-probe|task-state> …")
		return 2
	}
	switch args[0] {
	case "state-test":
		hRaw, err := podCallRaw("GET", "/healthz", nil, false, 0)
		if err != nil {
			return trace(errw, err)
		}
		sRaw, err := podCallRaw("GET", "/api/state", nil, true, 0)
		if err != nil {
			return trace(errw, err)
		}
		var h HealthzResponse
		var s StateViewResponse
		if err := json.Unmarshal(hRaw, &h); err != nil {
			return trace(errw, err)
		}
		if err := json.Unmarshal(sRaw, &s); err != nil {
			return trace(errw, err)
		}
		test := h.Accelerated
		_, _ = fmt.Fprintf(out, "{\"test\": %t}\n", test)
		return 0
	case "paused":
		hRaw, err := podCallRaw("GET", "/healthz", nil, false, 0)
		if err != nil {
			return trace(errw, err)
		}
		var h HealthzResponse
		if err := json.Unmarshal(hRaw, &h); err != nil {
			return trace(errw, err)
		}
		if h.Paused {
			_, _ = fmt.Fprintln(out, "True")
		} else {
			_, _ = fmt.Fprintln(out, "False")
		}
		return 0
	case "pause":
		if len(args) < 2 {
			return trace(errw, &podPyErr{typ: "IndexError", msg: "list index out of range"})
		}
		return postRaw(out, errw, "/api/admin/platform-pause", PlatformPauseRequest{
			Action: args[1],
			Par:    "mca-platform " + args[1],
		}, 120*time.Second)
	case "resume-project":
		if len(args) < 3 {
			return trace(errw, &podPyErr{typ: "IndexError", msg: "list index out of range"})
		}
		return postRaw(out, errw, "/api/admin/resume-project", ResumeProjectRequest{
			Project: args[1],
			Reason:  args[2],
		}, 0)
	case "operations":
		return podOperations(out, errw)
	case "secrets-match":
		if len(args) < 3 {
			return trace(errw, &podPyErr{typ: "IndexError", msg: "list index out of range"})
		}
		keyPath := env("WOODPECKER_SIGNATURE_KEY_FILE", "/etc/mca-secrets/woodpecker-public-key.pem")
		key, err := os.ReadFile(keyPath)
		if err != nil {
			return trace(errw, &podPyErr{typ: "FileNotFoundError", msg: fmt.Sprintf("[Errno 2] No such file or directory: '%s'", keyPath)})
		}
		tk := sha256.Sum256([]byte(env("WOODPECKER_TOKEN", "")))
		kk := sha256.Sum256(key)
		if hex.EncodeToString(tk[:]) == args[1] && hex.EncodeToString(kk[:]) == args[2] {
			return 0
		}
		return 1
	case "dns-probe":
		up := func(h string) bool {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			_, err := net.DefaultResolver.LookupHost(ctx, h)
			return err == nil
		}
		a, b := up("api.osv.dev"), up("github.com")
		switch {
		case a && b:
			_, _ = fmt.Fprintln(out, "up")
		case !a && !b:
			_, _ = fmt.Fprintln(out, "down")
		default:
			_, _ = fmt.Fprintln(out, "partiel")
		}
		return 0
	case "task-state":
		if len(args) < 2 {
			return trace(errw, &podPyErr{typ: "IndexError", msg: "list index out of range"})
		}
		sRaw, err := podCallRaw("GET", "/api/state", nil, true, 0)
		if err != nil {
			return trace(errw, err)
		}
		var s StateViewResponse
		if err := json.Unmarshal(sRaw, &s); err != nil {
			return trace(errw, err)
		}
		t := s.Tasks[args[1]]
		stateStr := "None"
		attStr := "None"
		promStr := "None"
		if t != nil {
			if t.State != "" {
				stateStr = string(t.State)
			}
			attStr = strconv.FormatInt(t.Attempts, 10)
			if t.Promotion != nil && t.Promotion.State != "" {
				promStr = string(t.Promotion.State)
			}
		}
		printlnPy(out, stateStr, "att=", attStr, "prom=", promStr, "halted=", formatPyHalted(s.Halted))
		return 0
	default:
		_, _ = fmt.Fprintf(errw, "mca-controller pod : sous-commande inconnue %q\n", args[0])
		return 2
	}
}

func podOperations(out, errw io.Writer) int {
	hRaw, err := podCallRaw("GET", "/healthz", nil, false, 0)
	if err != nil {
		return trace(errw, err)
	}
	sRaw, err := podCallRaw("GET", "/api/state", nil, true, 0)
	if err != nil {
		return trace(errw, err)
	}
	var s StateViewResponse
	if err := json.Unmarshal(sRaw, &s); err != nil {
		return trace(errw, err)
	}
	mx, perr := strconv.ParseInt(strings.TrimSpace(env("PREVIEW_MAX_AGE_SECONDS", "7200")), 10, 64)
	if perr != nil {
		return trace(errw, perr)
	}
	poll, perr := strconv.ParseInt(strings.TrimSpace(env("CONTROLLER_POLL_SECONDS", "60")), 10, 64)
	if perr != nil {
		return trace(errw, perr)
	}
	now := nowF()
	old := []string{}
	shut := []string{}
	taskKeys := make([]string, 0, len(s.Tasks))
	for k := range s.Tasks {
		taskKeys = append(taskKeys, k)
	}
	sort.Strings(taskKeys)
	for _, k := range taskKeys {
		t := s.Tasks[k]
		if t == nil {
			continue
		}
		if t.Preview != nil && t.Preview.State == store.PreviewStateActive && mx != 0 {
			if now-float64(t.Preview.Created) > float64(mx) {
				old = append(old, k)
			}
		}
		if t.RelaunchFailed != nil && *t.RelaunchFailed {
			shut = append(shut, k)
		}
	}
	halted := s.Halted
	if halted == nil {
		halted = map[string]store.HaltedEntry{}
	}
	payload := PodOperationsOutput{
		Healthz:         json.RawMessage(hRaw),
		Halted:          halted,
		PlatformPause:   s.PlatformPause,
		OldPreviews:     old,
		ReopenFailed:    shut,
		MaxAge:          mx,
		Renovate:        s.Renovate,
		Now:             now,
		Poll:            poll,
	}
	encoded, err := store.MarshalPythonDefaultJSON(payload)
	if err != nil {
		return trace(errw, err)
	}
	_, _ = fmt.Fprintln(out, string(encoded))
	return 0
}
