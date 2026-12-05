// Package ops porte en Go la couche d'exploitation et de plateforme MCA (MCA-389, contrats C-110, C-111,
// C-117 à C-123 et C-143) : installation, cache hors ligne, identité/propriété de clone, états de plateforme,
// reprise réseau et /etc/hosts, sauvegarde/restauration Forgejo (image Go dédiée), remise à zéro,
// désinstallation et tempo de recette.
package ops

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/brainztorm/mca/code/internal/platform/drivers"

	"golang.org/x/term"
)

const (
	DefaultClusterName  = "mca-cluster"
	DefaultKubeContext  = "mca-cluster-context"
	DefaultStateCM      = "mca-plateforme-etat"
	DefaultInstallCM    = "mca-installation"
	DefaultForgejoNS    = "forgejo"
	DefaultGatewayNS    = "kiac-gateway"
	DefaultRestoreImage = "local/mca-restore"
	DefaultKubeCacheDir = "/tmp/mca-kubecache"
)

// ProjectRoot détermine la racine du clone courant (MCA_PLATFORM_DIR, ou remontée jusqu'à config/mca.env).
func ProjectRoot() string {
	return projectRoot(os.Getenv("MCA_PLATFORM_DIR"))
}

func projectRoot(root string) string {
	if v := strings.TrimSpace(root); v != "" {
		if abs, err := filepath.Abs(v); err == nil {
			if real, err := filepath.EvalSymlinks(abs); err == nil {
				return real
			}
			return abs
		}
		return v
	}
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	cur := wd
	for {
		if _, err := os.Stat(filepath.Join(cur, "config", "mca.env")); err == nil {
			if real, err := filepath.EvalSymlinks(cur); err == nil {
				return real
			}
			return cur
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	if real, err := filepath.EvalSymlinks(wd); err == nil {
		return real
	}
	return wd
}

// ParseEnvFile lit un fichier clé=valeur de type shell (config/mca.env) sans exécuter de shell.
func ParseEnvFile(path string) (map[string]string, error) {
	home := os.Getenv("HOME")
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	return parseEnvFile(path, home)
}

func parseEnvFile(path, home string) (map[string]string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string)
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "export ") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "export "))
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		v = strings.TrimSpace(v)
		// Retirer commentaire en fin de ligne hors guillemets.
		if len(v) > 0 && v[0] != '"' && v[0] != '\'' {
			if idx := strings.Index(v, " #"); idx >= 0 {
				v = strings.TrimSpace(v[:idx])
			}
		}
		if len(v) >= 2 && ((v[0] == '"' && v[len(v)-1] == '"') || (v[0] == '\'' && v[len(v)-1] == '\'')) {
			v = v[1 : len(v)-1]
		}
		v = strings.ReplaceAll(v, "${HOME}", home)
		v = strings.ReplaceAll(v, "$HOME", home)
		out[k] = v
	}
	return out, sc.Err()
}

// EnvValue retourne la variable d'environnement si elle est définie (même vide si explicitement posée),
// sinon la valeur issue de config/mca.env, sinon def.
func EnvValue(root, key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	if m, err := ParseEnvFile(filepath.Join(root, "config", "mca.env")); err == nil {
		if v, ok := m[key]; ok && v != "" {
			return v
		}
	}
	return def
}

// StateFilePath retourne le chemin du fichier d'état local en respectant strictement MCA_STATE_FILE (C-118).
func StateFilePath(root string) string {
	if p := strings.TrimSpace(os.Getenv("MCA_STATE_FILE")); p != "" {
		return p
	}
	return filepath.Join(root, ".local", "state", "mca-state.json")
}

// ReadStateFile lit le fichier JSON d'état local (retourne une map vide s'il est absent ou illisible).
func ReadStateFile(path string) map[string]any {
	raw, err := os.ReadFile(path)
	if err != nil {
		return map[string]any{}
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil || m == nil {
		return map[string]any{}
	}
	return m
}

// WriteStateFileAtomic écrit le fichier JSON d'état local par fichier temporaire puis renommage atomique.
func WriteStateFileAtomic(path string, data map[string]any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	tmp, err := os.CreateTemp(filepath.Dir(path), ".mca-etat.*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

// UpdateStateFile applique une mutation sur le fichier d'état local en préservant toutes les clés tierces.
func UpdateStateFile(path string, mutate func(m map[string]any)) error {
	m := ReadStateFile(path)
	mutate(m)
	return WriteStateFileAtomic(path, m)
}

type cmdRes struct {
	Stdout   string
	Stderr   string
	ExitCode int
	Err      error
}

// Command describes an external command without changing the process environment.
type Command struct {
	Name      string
	Args      []string
	Dir       string
	ExtraEnv  []string
	Stdin     io.Reader
	Stdout    io.Writer
	Stderr    io.Writer
	KillGroup bool
}

// Runner executes external commands requested by operations.
type Runner interface {
	Run(context.Context, Command) error
}

type execRunner struct{}

func (execRunner) Run(ctx context.Context, call Command) error {
	cmd := exec.CommandContext(ctx, call.Name, call.Args...)
	cmd.Dir = call.Dir
	if len(call.ExtraEnv) > 0 {
		cmd.Env = append(os.Environ(), call.ExtraEnv...)
	}
	if call.KillGroup {
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		cmd.Cancel = func() error {
			return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		cmd.WaitDelay = 500 * time.Millisecond
	}
	cmd.Stdin = call.Stdin
	cmd.Stdout = call.Stdout
	cmd.Stderr = call.Stderr
	return cmd.Run()
}

type commands struct {
	runner Runner
}

func (c commands) execute(ctx context.Context, call Command) error {
	if c.runner == nil {
		return (execRunner{}).Run(ctx, call)
	}
	return c.runner.Run(ctx, call)
}

func (c commands) run(ctx context.Context, extraEnv []string, stdin io.Reader, stdout, stderr io.Writer, name string, args ...string) error {
	return c.execute(ctx, Command{Name: name, Args: args, ExtraEnv: extraEnv, Stdin: stdin, Stdout: stdout, Stderr: stderr})
}

// day0CommandRunner lets operations reuse Day-0 probes with the same runner.
type day0CommandRunner struct{ commands }

func (r day0CommandRunner) Run(ctx context.Context, name string, args ...string) (string, string, error) {
	return r.RunStdin(ctx, nil, name, args...)
}

func (r day0CommandRunner) RunStdin(ctx context.Context, stdin io.Reader, name string, args ...string) (string, string, error) {
	var stdout, stderr bytes.Buffer
	err := r.run(ctx, nil, stdin, &stdout, &stderr, name, args...)
	return stdout.String(), stderr.String(), err
}

func commandExitCode(ctx context.Context, err error) int {
	if err == nil {
		return 0
	}
	var exited interface{ ExitCode() int }
	if errors.As(err, &exited) && ctx.Err() == nil {
		return exited.ExitCode()
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return 124
	}
	return 127
}

func runExec(timeout time.Duration, extraEnv []string, stdin io.Reader, name string, args ...string) cmdRes {
	return (commands{}).capture(context.Background(), timeout, extraEnv, stdin, name, args...)
}

func (c commands) capture(parent context.Context, timeout time.Duration, extraEnv []string, stdin io.Reader, name string, args ...string) cmdRes {
	if timeout <= 0 {
		timeout = 2 * time.Minute
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	var stdout, stderr bytes.Buffer
	err := c.run(ctx, extraEnv, stdin, &stdout, &stderr, name, args...)
	return cmdRes{Stdout: stdout.String(), Stderr: stderr.String(), Err: err, ExitCode: commandExitCode(ctx, err)}
}

func runExecStream(timeout time.Duration, extraEnv []string, stdin io.Reader, stdout, stderr io.Writer, name string, args ...string) int {
	return (commands{}).stream(timeout, extraEnv, stdin, stdout, stderr, name, args...)
}

func (c commands) stream(timeout time.Duration, extraEnv []string, stdin io.Reader, stdout, stderr io.Writer, name string, args ...string) int {
	if timeout <= 0 {
		timeout = 30 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return commandExitCode(ctx, c.run(ctx, extraEnv, stdin, stdout, stderr, name, args...))
}

func (c commands) kubectl(ctxName string, timeout time.Duration, args ...string) cmdRes {
	if ctxName != "" {
		args = append([]string{"--context", ctxName}, args...)
	}
	return c.capture(context.Background(), timeout, nil, nil, "kubectl", args...)
}

func makeDriver(platform string, cfg *FolderConfig) (drivers.Driver, error) {
	opts := drivers.Options{
		ClusterName: cfg.ClusterName,
		KubeContext: cfg.KubeContext,
		GatewayNS:   DefaultGatewayNS,
		LLMBaseURL:  EnvValue(cfg.PlatformDir, "LLM_BASE_URL", ""),
	}
	if p := EnvValue(cfg.PlatformDir, "MCA_LAN_PORT", ""); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 {
			opts.LANPort = n
		}
	}
	return drivers.New(platform, opts)
}

func isYesAnswer(ans string) bool {
	switch strings.TrimSpace(ans) {
	case "o", "O", "oui", "Oui", "OUI":
		return true
	default:
		return false
	}
}

// readConfirmation demande une réponse seulement si stdin est un terminal.
func readConfirmation(stdin io.Reader, promptOut io.Writer, prompt string) (string, bool) {
	file, ok := stdin.(*os.File)
	if !ok || file == nil || !term.IsTerminal(int(file.Fd())) {
		return "", false
	}
	if prompt != "" && promptOut != nil {
		_, _ = fmt.Fprint(promptOut, prompt)
	}
	r := bufio.NewReader(stdin)
	line, err := r.ReadString('\n')
	if err != nil && len(line) == 0 {
		return "", false
	}
	return strings.TrimRight(line, "\r\n"), true
}

func formatDurationFR(seconds int64) string {
	if seconds < 0 {
		seconds = 0
	}
	switch {
	case seconds >= 172800:
		return fmt.Sprintf("%d j", seconds/86400)
	case seconds >= 7200:
		return fmt.Sprintf("%d h", seconds/3600)
	case seconds >= 120:
		return fmt.Sprintf("%d min", seconds/60)
	default:
		return fmt.Sprintf("%d s", seconds)
	}
}

func jsonString(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func jsonBool(m map[string]any, key string) bool {
	v, ok := m[key]
	if !ok || v == nil {
		return false
	}
	b, _ := v.(bool)
	return b
}

func jsonIntPtr(m map[string]any, key string) *int64 {
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	switch n := v.(type) {
	case float64:
		x := int64(n)
		return &x
	case int64:
		x := n
		return &x
	case int:
		x := int64(n)
		return &x
	case string:
		if parsed, err := strconv.ParseInt(strings.TrimSpace(n), 10, 64); err == nil {
			return &parsed
		}
	}
	return nil
}

func parsePlatformFlag(args []string) (platform string, rest []string, err error) {
	rest = make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--platform" {
			if i+1 >= len(args) {
				return "", nil, errors.New("--platform exige une valeur (mac-kiac ou linux-k3s)")
			}
			i++
			platform = args[i]
		} else if strings.HasPrefix(a, "--platform=") {
			platform = strings.TrimPrefix(a, "--platform=")
		} else {
			rest = append(rest, a)
			continue
		}
		if platform != drivers.PlatformMacKiac && platform != drivers.PlatformLinuxK3s {
			return "", nil, fmt.Errorf("plateforme invalide : %q (attendu : %s ou %s)", platform, drivers.PlatformMacKiac, drivers.PlatformLinuxK3s)
		}
	}
	return platform, rest, nil
}

func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	safe := true
	for _, r := range s {
		isSafe := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || strings.ContainsRune("@%_+=:,./-", r)
		if !isSafe {
			safe = false
			break
		}
	}
	if safe {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

func pathExists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func isDirFollow(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
