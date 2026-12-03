// Package uitest est le portage Go de `internal/uitest` (MCA-389, lot 4, contrat C-068) : démarre le serveur candidat
// local, attend son contrôle de santé, rejoue les tests Playwright du contrat, puis nettoie les deux groupes de processus dans tous les
// chemins de sortie (succès, échec, délai, signal). Codes : 0 ou celui de Playwright ; 1 serveur jamais en bonne santé ; 70 Playwright
// impossible à démarrer, délai dépassé ou tué par un signal.
package uitest

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Config est le contrat transmis par la variable MCA_UI_TEST.
type Config struct {
	Start          string  `json:"start"`
	HealthPath     string  `json:"health_path"`
	TimeoutSeconds float64 `json:"timeout_seconds"`
	Config         string  `json:"config"`
}

// Stderr reçoit les messages (la sortie d'erreur en production).
var Stderr io.Writer = os.Stderr

type group struct {
	cmd  *exec.Cmd
	done chan struct{}
}

func startGroup(cmd *exec.Cmd) (*group, error) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // nouveau groupe de processus, comme `start_new_session=True`
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	g := &group{cmd: cmd, done: make(chan struct{})}
	go func() { _ = cmd.Wait(); close(g.done) }()
	return g, nil
}

// stop termine le lanceur et tous ses descendants, y compris après la sortie du processus parent : TERM, 2 s de grâce, puis KILL.
func (g *group) stop() {
	pid := g.cmd.Process.Pid
	if err := syscall.Kill(-pid, syscall.SIGTERM); err == nil {
		deadline := time.Now().Add(2 * time.Second)
		gone := false
		for time.Now().Before(deadline) {
			if err := syscall.Kill(-pid, 0); errors.Is(err, syscall.ESRCH) {
				gone = true
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		if !gone {
			_ = syscall.Kill(-pid, syscall.SIGKILL)
		}
	}
	<-g.done
}

func exited(g *group) bool {
	select {
	case <-g.done:
		return true
	default:
		return false
	}
}

// Run joue le contrat et rend le code de sortie.
func Run(cfg Config) int {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		_, _ = fmt.Fprintf(Stderr, "%v\n", err)
		return 1
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	env := envWith(map[string]string{"PORT": strconv.Itoa(port), "HOST": "127.0.0.1", "HOME": "/tmp",
		"BASE_URL": fmt.Sprintf("http://127.0.0.1:%d", port), "CI": "true", "PLAYWRIGHT_HTML_OPEN": "never",
		"NODE_PATH": "/opt/mca/test/node_modules"})
	now := time.Now()
	deadline := now.Add(time.Duration(cfg.TimeoutSeconds * float64(time.Second)))
	healthDeadline := now.Add(15 * time.Second)
	if deadline.Before(healthDeadline) {
		healthDeadline = deadline
	}
	srvCmd := exec.Command("/bin/sh", "-c", cfg.Start)
	srvCmd.Env = env
	server, err := startGroup(srvCmd)
	if err != nil {
		_, _ = fmt.Fprintf(Stderr, "%v\n", err)
		return 1
	}
	defer server.stop()
	healthy := false
	for !exited(server) && time.Now().Before(healthDeadline) {
		if healthOK(port, cfg.HealthPath) {
			healthy = true
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if !healthy {
		_, _ = fmt.Fprintln(Stderr, "Le serveur candidat ne répond pas au contrôle de santé.")
		return 1
	}
	pw := exec.Command("playwright", "test", "--config", cfg.Config, "--output", ".mca/playwright/results")
	pw.Env = env
	tests, err := startGroup(pw)
	if err != nil {
		_, _ = fmt.Fprintf(Stderr, "Impossible de démarrer Playwright : %s\n", osErrorName(err))
		return 70
	}
	defer tests.stop()
	timeout := time.Until(deadline)
	if timeout < 0 {
		timeout = 0
	}
	select {
	case <-tests.done:
		code := pw.ProcessState.ExitCode()
		if code < 0 {
			return 70
		}
		return code
	case <-time.After(timeout):
		_, _ = fmt.Fprintln(Stderr, "Délai des tests Playwright dépassé.")
		return 70
	}
}

func healthOK(port int, path string) bool {
	client := &http.Client{Timeout: time.Second}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d%s", port, path))
	if err != nil {
		return false
	}
	defer func() { _ = resp.Body.Close() }()
	return resp.StatusCode == 200
}

func osErrorName(err error) string {
	switch {
	case errors.Is(err, os.ErrNotExist) || errors.Is(err, exec.ErrNotFound):
		return "FileNotFoundError"
	case errors.Is(err, os.ErrPermission):
		return "PermissionError"
	default:
		return "OSError"
	}
}

func envWith(over map[string]string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if v, ok := over[k]; ok {
			out = append(out, k+"="+v)
			seen[k] = true
		} else {
			out = append(out, kv)
		}
	}
	for k, v := range over {
		if !seen[k] {
			out = append(out, k+"="+v)
		}
	}
	return out
}

// FromEnv lit le contrat dans MCA_UI_TEST ; une variable absente ou illisible est une erreur (code 1).
func FromEnv() (Config, error) {
	raw, ok := os.LookupEnv("MCA_UI_TEST")
	if !ok {
		return Config{}, errors.New("KeyError: 'MCA_UI_TEST'")
	}
	var c Config
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return Config{}, fmt.Errorf("JSONDecodeError: %w", err)
	}
	return c, nil
}
