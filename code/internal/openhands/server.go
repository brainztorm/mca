package openhands

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	defaultServerHost      = "127.0.0.1"
	defaultReadyTimeout    = 60 * time.Second
	defaultStopGracePeriod = 5 * time.Second
)

// ServerConfig configure le démarrage ou la connexion à openhands-agent-server.
type ServerConfig struct {
	// BaseURL pointe vers un serveur externe déjà démarré (ex. OPENHANDS_SERVER_URL en test).
	// S'il est renseigné, aucun sous-processus n'est lancé.
	BaseURL string
	// Command remplace la commande par défaut `python3 -m openhands.agent_server`.
	Command []string
	// CommandLine est une ligne de commande issue de OPENHANDS_SERVER_CMD (supporte {host} et {port}).
	CommandLine string
	// Host force l'adresse d'écoute locale (défaut 127.0.0.1).
	Host string
	// Port force un port précis (0 = port éphémère libre).
	Port int
	// SessionAPIKey force le jeton OH_SESSION_API_KEYS_0 / X-Session-API-Key (généré aléatoirement si vide).
	SessionAPIKey string
	// ExtraEnv ajoute des variables au sous-processus.
	ExtraEnv map[string]string
	// WorkDir fixe le répertoire courant du sous-processus (dossier temporaire isolé si vide).
	WorkDir string
	// ReadyTimeout borne l'attente de GET /ready.
	ReadyTimeout time.Duration
	// ReadyInterval fixe l'intervalle d'interrogation de GET /ready.
	ReadyInterval time.Duration
	// StopGracePeriod fixe le délai entre SIGTERM et SIGKILL à l'arrêt.
	StopGracePeriod time.Duration
	// Stdout / Stderr redirigent la sortie du sous-processus.
	Stdout io.Writer
	Stderr io.Writer
}

// ServerConfigFromEnv construit ServerConfig depuis OPENHANDS_SERVER_URL, OPENHANDS_SERVER_CMD et OPENHANDS_SESSION_API_KEY.
func ServerConfigFromEnv() ServerConfig {
	return ServerConfig{
		BaseURL:       strings.TrimSpace(os.Getenv("OPENHANDS_SERVER_URL")),
		CommandLine:   strings.TrimSpace(os.Getenv("OPENHANDS_SERVER_CMD")),
		SessionAPIKey: strings.TrimSpace(os.Getenv("OPENHANDS_SESSION_API_KEY")),
	}
}

// ManagedServer encapsule un client OpenHands et l'éventuel sous-processus éphémère local.
type ManagedServer struct {
	client          *Client
	cmd             *exec.Cmd
	pgid            int
	exitCh          chan error
	ownedTempDir    string
	stopOnce        sync.Once
	stopErr         error
	stopGracePeriod time.Duration
}

// StartServer connecte un serveur externe (si BaseURL est renseigné) ou démarre un sous-processus éphémère sur 127.0.0.1.
func StartServer(ctx context.Context, cfg ServerConfig) (*ManagedServer, error) {
	readyTimeout := cfg.ReadyTimeout
	if readyTimeout <= 0 {
		readyTimeout = defaultReadyTimeout
	}
	stopGrace := cfg.StopGracePeriod
	if stopGrace <= 0 {
		stopGrace = defaultStopGracePeriod
	}

	if cfg.BaseURL != "" {
		client := NewClient(cfg.BaseURL, cfg.SessionAPIKey)
		if cfg.ReadyInterval > 0 {
			client.ReadyInterval = cfg.ReadyInterval
		}
		readyCtx, cancel := context.WithTimeout(ctx, readyTimeout)
		defer cancel()
		if err := client.WaitReady(readyCtx, nil); err != nil {
			return nil, err
		}
		return &ManagedServer{
			client:          client,
			stopGracePeriod: stopGrace,
		}, nil
	}

	host := cfg.Host
	if host == "" {
		host = defaultServerHost
	}
	port := cfg.Port
	if port == 0 {
		p, err := pickFreePort(host)
		if err != nil {
			return nil, fmt.Errorf("allocation port éphémère : %w", err)
		}
		port = p
	}

	sessionKey := cfg.SessionAPIKey
	if sessionKey == "" {
		k, err := randomHexToken(32)
		if err != nil {
			return nil, fmt.Errorf("génération jeton session : %w", err)
		}
		sessionKey = k
	}

	cmd, err := buildServerCommand(cfg, host, port)
	if err != nil {
		return nil, err
	}
	ownedTempDir := ""
	if cfg.WorkDir != "" {
		cmd.Dir = cfg.WorkDir
	} else {
		// Isole le répertoire courant d'openhands-agent-server (workspace/conversations, bash_events)
		// hors du dépôt Git de travail du worker.
		tmpDir, mkErr := os.MkdirTemp("", "mca-oh-server-*")
		if mkErr != nil {
			return nil, fmt.Errorf("création répertoire isolé openhands-agent-server : %w", mkErr)
		}
		ownedTempDir = tmpDir
		cmd.Dir = tmpDir
	}
	cmd.Env = buildSanitizedEnv(sessionKey, cfg.ExtraEnv)
	if cfg.Stdout != nil {
		cmd.Stdout = cfg.Stdout
	}
	if cfg.Stderr != nil {
		cmd.Stderr = cfg.Stderr
	}
	// Groupe de processus dédié : garantit l'arrêt propre de toute l'arborescence (SIGTERM puis SIGKILL).
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	if err := cmd.Start(); err != nil {
		if ownedTempDir != "" {
			_ = os.RemoveAll(ownedTempDir)
		}
		return nil, fmt.Errorf("démarrage openhands-agent-server : %w", err)
	}

	exitCh := make(chan error, 1)
	go func() {
		exitCh <- cmd.Wait()
		close(exitCh)
	}()

	baseURL := fmt.Sprintf("http://%s", net.JoinHostPort(host, strconv.Itoa(port)))
	client := NewClient(baseURL, sessionKey)
	if cfg.ReadyInterval > 0 {
		client.ReadyInterval = cfg.ReadyInterval
	}

	srv := &ManagedServer{
		client:          client,
		cmd:             cmd,
		pgid:            cmd.Process.Pid,
		exitCh:          exitCh,
		ownedTempDir:    ownedTempDir,
		stopGracePeriod: stopGrace,
	}

	readyCtx, cancel := context.WithTimeout(ctx, readyTimeout)
	defer cancel()
	if err := client.WaitReady(readyCtx, exitCh); err != nil {
		_ = srv.Stop()
		return nil, err
	}

	return srv, nil
}

// Client retourne le client HTTP/WS configuré pour ce serveur.
func (s *ManagedServer) Client() *Client {
	return s.client
}

// PID retourne le PID du sous-processus local (0 si serveur externe).
func (s *ManagedServer) PID() int {
	if s.cmd == nil || s.cmd.Process == nil {
		return 0
	}
	return s.cmd.Process.Pid
}

// Stop arrête proprement le groupe de processus (SIGTERM puis SIGKILL après grâce) et nettoie le dossier isolé. Idempotent.
func (s *ManagedServer) Stop() error {
	s.stopOnce.Do(func() {
		defer func() {
			if s.ownedTempDir != "" {
				_ = os.RemoveAll(s.ownedTempDir)
			}
		}()
		if s.cmd == nil || s.cmd.Process == nil {
			return
		}
		// Déjà terminé ?
		select {
		case err := <-s.exitCh:
			s.stopErr = err
			return
		default:
		}

		// Envoie SIGTERM à tout le groupe de processus.
		_ = syscall.Kill(-s.pgid, syscall.SIGTERM)

		timer := time.NewTimer(s.stopGracePeriod)
		defer timer.Stop()
		select {
		case err := <-s.exitCh:
			s.stopErr = err
		case <-timer.C:
			_ = syscall.Kill(-s.pgid, syscall.SIGKILL)
			s.stopErr = <-s.exitCh
		}
	})
	return s.stopErr
}

func buildServerCommand(cfg ServerConfig, host string, port int) (*exec.Cmd, error) {
	portStr := strconv.Itoa(port)
	if len(cfg.Command) > 0 {
		args := make([]string, 0, len(cfg.Command)+4)
		hasHost, hasPort := false, false
		for _, a := range cfg.Command {
			if strings.Contains(a, "{host}") {
				a = strings.ReplaceAll(a, "{host}", host)
				hasHost = true
			}
			if strings.Contains(a, "{port}") {
				a = strings.ReplaceAll(a, "{port}", portStr)
				hasPort = true
			}
			if a == "--host" {
				hasHost = true
			}
			if a == "--port" {
				hasPort = true
			}
			args = append(args, a)
		}
		if !hasHost {
			args = append(args, "--host", host)
		}
		if !hasPort {
			args = append(args, "--port", portStr)
		}
		return exec.Command(args[0], args[1:]...), nil
	}

	if cfg.CommandLine != "" {
		line := cfg.CommandLine
		hasPlaceholder := strings.Contains(line, "{host}") || strings.Contains(line, "{port}")
		line = strings.ReplaceAll(line, "{host}", host)
		line = strings.ReplaceAll(line, "{port}", portStr)
		if !hasPlaceholder {
			line = fmt.Sprintf("%s --host %s --port %s", line, host, portStr)
		}
		return exec.Command("/bin/sh", "-c", "exec "+line), nil
	}

	return exec.Command("python3", "-m", "openhands.agent_server", "--host", host, "--port", portStr), nil
}

func buildSanitizedEnv(sessionKey string, extra map[string]string) []string {
	blocked := map[string]bool{
		"MCA_JOB_TOKEN":      true,
		"OMLX_API_KEY":          true,
		"OH_SESSION_API_KEYS_0": true,
	}
	hasLiteLLMMap := false
	env := make([]string, 0, len(os.Environ())+len(extra)+2)
	for _, entry := range os.Environ() {
		k, _, ok := strings.Cut(entry, "=")
		if !ok || blocked[k] {
			continue
		}
		if k == "LITELLM_LOCAL_MODEL_COST_MAP" {
			hasLiteLLMMap = true
		}
		if _, overridden := extra[k]; overridden {
			continue
		}
		env = append(env, entry)
	}
	if !hasLiteLLMMap {
		env = append(env, "LITELLM_LOCAL_MODEL_COST_MAP=True")
	}
	env = append(env, "OH_SESSION_API_KEYS_0="+sessionKey)
	for k, v := range extra {
		if blocked[k] {
			continue
		}
		env = append(env, k+"="+v)
	}
	return env
}

func pickFreePort(host string) (int, error) {
	ln, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
	if err != nil {
		return 0, err
	}
	defer func() { _ = ln.Close() }()
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		return 0, fmt.Errorf("adresse TCP inattendue : %T", ln.Addr())
	}
	return addr.Port, nil
}

func randomHexToken(numBytes int) (string, error) {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
