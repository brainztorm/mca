package worker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/brainztorm/mca/code/internal/openhands"
)

const (
	defaultRepairWorkDir  = "/workspace/repo"
	defaultRepairMaxSteps = 40
	defaultRepairTimeout  = 1800 * time.Second
	defaultShellTimeout   = 900 * time.Second
)

// RepairGitError signale un échec Git sans jamais exposer la sortie Git potentiellement sensible.
type RepairGitError struct {
	Msg string
}

func (e *RepairGitError) Error() string {
	return e.Msg
}

// RunRepairGit exécute Git sans shell et retourne sa sortie complète uniquement sur succès.
func RunRepairGit(ctx context.Context, args []string, cwd, operation string) (string, error) {
	gitCtx, cancel := context.WithTimeout(ctx, defaultShellTimeout)
	defer cancel()

	cmd := exec.CommandContext(gitCtx, "git", args...)
	cmd.Dir = cwd
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		if errors.Is(gitCtx.Err(), context.DeadlineExceeded) {
			return "", &RepairGitError{Msg: fmt.Sprintf("%s : TimeoutExpired", operation)}
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return "", &RepairGitError{Msg: fmt.Sprintf("%s : code %d", operation, exitErr.ExitCode())}
		}
		return "", &RepairGitError{Msg: fmt.Sprintf("%s : OSError", operation)}
	}
	outBytes := stdout.Bytes()
	if !utf8.Valid(outBytes) {
		return "", &RepairGitError{Msg: fmt.Sprintf("%s : UnicodeDecodeError", operation)}
	}
	return string(outBytes), nil
}

func resolveRepairCommit(ctx context.Context, workDir, reference string) (string, error) {
	val, err := RunRepairGit(ctx, []string{"rev-parse", "--verify", reference + "^{commit}"}, workDir, "Référence initiale")
	if err != nil {
		return "", err
	}
	val = strings.TrimSpace(val)
	if val == "" || strings.Contains(val, "\n") {
		return "", &RepairGitError{Msg: "Référence initiale : réponse invalide"}
	}
	return val, nil
}

// InitializeRepairRepository initialise un dépôt Git jetable avant l'installation et mémorise son premier commit.
func InitializeRepairRepository(ctx context.Context, workDir string) (string, error) {
	initSteps := [][]string{
		{"init", "-q"},
		{"config", "user.email", "worker@mca.local"},
		{"config", "user.name", "mca-worker"},
	}
	for _, args := range initSteps {
		if _, err := RunRepairGit(ctx, args, workDir, "Initialisation Git"); err != nil {
			return "", err
		}
	}
	excludePath := filepath.Join(workDir, ".git", "info", "exclude")
	f, err := os.OpenFile(excludePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return "", &RepairGitError{Msg: "Exclusions Git : OSError"}
	}
	_, writeErr := f.WriteString("\nnode_modules/\n.mca/\n")
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		return "", &RepairGitError{Msg: "Exclusions Git : OSError"}
	}

	if _, err := RunRepairGit(ctx, []string{"add", "-A"}, workDir, "Index initial"); err != nil {
		return "", err
	}
	if _, err := RunRepairGit(ctx, []string{"commit", "-q", "-m", "mca: initial snapshot"}, workDir, "Commit initial"); err != nil {
		return "", err
	}
	return resolveRepairCommit(ctx, workDir, "HEAD")
}

// CollectRepairDiff compare l'index final au commit de départ, indépendamment des commits de l'IA.
func CollectRepairDiff(ctx context.Context, workDir, initialCommit string) (string, error) {
	resolved, err := resolveRepairCommit(ctx, workDir, initialCommit)
	if err != nil {
		return "", err
	}
	if resolved != initialCommit {
		return "", &RepairGitError{Msg: "Référence initiale : identifiant différent"}
	}
	if _, err := RunRepairGit(ctx, []string{"add", "-A"}, workDir, "Index final"); err != nil {
		return "", err
	}
	return RunRepairGit(
		ctx,
		[]string{"diff", "--cached", "--binary", "--no-ext-diff", "--no-textconv", "--no-color", initialCommit, "--"},
		workDir,
		"Calcul du correctif",
	)
}

// ShellRunner exécute une commande shell dans workDir et renvoie (codeRetour, sortieCombinéeTronquée4000).
type ShellRunner func(ctx context.Context, cmdStr, cwd string, extraEnv map[string]string, timeout time.Duration) (int, string)

// ErrShellTimeout signale que l'exécution d'une commande shell a dépassé son délai maximal.
var ErrShellTimeout = errors.New("délai de commande shell dépassé")

func signalProcessGroup(pgid int, sig syscall.Signal) {
	// ESRCH (groupe déjà vide) et EPERM (macOS : groupe réduit à des zombies non récoltés) sont ignorés.
	err := syscall.Kill(-pgid, sig)
	if err != nil && !errors.Is(err, syscall.ESRCH) && !errors.Is(err, syscall.EPERM) {
		_ = err
	}
}

func executeShellDetailed(ctx context.Context, cmdStr, cwd string, extraEnv map[string]string, timeout time.Duration) (int, string, string, error) {
	if timeout <= 0 {
		timeout = defaultShellTimeout
	}
	cmdCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.Command("/bin/sh", "-c", cmdStr)
	cmd.Dir = cwd
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if len(extraEnv) > 0 {
		env := append([]string(nil), os.Environ()...)
		for k, v := range extraEnv {
			env = append(env, k+"="+v)
		}
		cmd.Env = env
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		return 127, "", err.Error(), err
	}

	var waitErr error
	done := make(chan struct{})
	go func() {
		waitErr = cmd.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-cmdCtx.Done():
		pgid := cmd.Process.Pid
		signalProcessGroup(pgid, syscall.SIGTERM)
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
		signalProcessGroup(pgid, syscall.SIGKILL)
		<-done
		return 124, stdout.String(), stderr.String(), ErrShellTimeout
	}

	if waitErr == nil {
		return 0, stdout.String(), stderr.String(), nil
	}
	var exitErr *exec.ExitError
	if errors.As(waitErr, &exitErr) {
		return exitErr.ExitCode(), stdout.String(), stderr.String(), nil
	}
	return 1, stdout.String(), stderr.String(), nil
}

// DefaultExecuteShell lance `/bin/sh -c <cmd>` dans un groupe de processus isolé et tronque la sortie aux 4000 derniers caractères.
func DefaultExecuteShell(ctx context.Context, cmdStr, cwd string, extraEnv map[string]string, timeout time.Duration) (int, string) {
	rc, outStr, errStr, _ := executeShellDetailed(ctx, cmdStr, cwd, extraEnv, timeout)
	return rc, lastNChars(outStr+errStr, 4000)
}

// RepairAgentRequest rassemble les paramètres passés à l'agent OpenHands de réparation.
type RepairAgentRequest struct {
	Prompt   string
	WorkDir  string
	Model    string
	BaseURL  string
	APIKey   string
	MaxSteps int
	ExtraEnv map[string]string
}

// RepairAgentRunner exécute l'agent de réparation (par défaut via OpenHands HTTP/WS éphémère, injectable en test).
type RepairAgentRunner interface {
	RunRepairAgent(ctx context.Context, req RepairAgentRequest) error
}

// OpenHandsRepairRunner pilote openhands-agent-server (local éphémère ou externe) pour la réparation.
type OpenHandsRepairRunner struct {
	ServerConfig openhands.ServerConfig
}

func (r OpenHandsRepairRunner) RunRepairAgent(ctx context.Context, req RepairAgentRequest) error {
	srvCfg := r.ServerConfig
	// Ne jamais fixer srvCfg.WorkDir sur le dépôt Git req.WorkDir : openhands-agent-server
	// y créerait workspace/conversations/ qui polluerait git diff (StartServer isole cmd.Dir).
	if len(req.ExtraEnv) > 0 {
		merged := make(map[string]string, len(srvCfg.ExtraEnv)+len(req.ExtraEnv))
		for k, v := range srvCfg.ExtraEnv {
			merged[k] = v
		}
		for k, v := range req.ExtraEnv {
			merged[k] = v
		}
		srvCfg.ExtraEnv = merged
	}

	srv, err := openhands.StartServer(ctx, srvCfg)
	if err != nil {
		return err
	}
	defer func() { _ = srv.Stop() }()

	client := srv.Client()
	convID, err := client.CreateConversation(ctx, openhands.CreateConversationRequest{
		Agent: openhands.AgentConfig{
			LLM: openhands.LLMConfig{
				UsageID: "mca-repair",
				Model:   formatModelIdentifier(req.Model),
				BaseURL: req.BaseURL,
				APIKey:  req.APIKey,
				Timeout: 300,
			},
			Tools: []openhands.ToolSpec{
				{Name: "terminal"},
				{Name: "file_editor"},
			},
		},
		Workspace: openhands.WorkspaceConfig{
			Kind:       "LocalWorkspace",
			WorkingDir: req.WorkDir,
		},
		MaxIterationPerRun: req.MaxSteps,
	})
	if err != nil {
		return err
	}

	sess := openhands.NewSession(client, convID)
	_, err = sess.RunTurn(ctx, req.Prompt, nil)
	return err
}

// RepairConfig regroupe la configuration et les dépendances injectables du worker de réparation.
type RepairConfig struct {
	ControllerURL string
	Token         string
	BaseURL       string
	Model         string
	APIKey        string
	MaxSteps      int
	Timeout       time.Duration
	WorkDir       string
	OpenHands     openhands.ServerConfig

	HTTPClient   *http.Client
	AgentRunner  RepairAgentRunner
	ShellRunner  ShellRunner
	SkipPurgeEnv bool
	Stdout       io.Writer
	Stderr       io.Writer
}

// RepairConfigFromEnv charge la configuration du worker de réparation depuis les variables d'environnement du Job.
func RepairConfigFromEnv() (RepairConfig, error) {
	cfg := RepairConfig{
		ControllerURL: strings.TrimRight(os.Getenv("MCA_URL"), "/"),
		Token:         os.Getenv("MCA_JOB_TOKEN"),
		BaseURL:       os.Getenv("OMLX_BASE_URL"),
		Model:         os.Getenv("OMLX_MODEL"),
		APIKey:        os.Getenv("OMLX_API_KEY"),
		MaxSteps:      defaultRepairMaxSteps,
		Timeout:       defaultRepairTimeout,
		WorkDir:       defaultRepairWorkDir,
		OpenHands:     openhands.ServerConfigFromEnv(),
		Stdout:        os.Stdout,
		Stderr:        os.Stderr,
	}
	if v := strings.TrimSpace(os.Getenv("MCA_WORK_DIR")); v != "" {
		cfg.WorkDir = v
	}
	if v := strings.TrimSpace(os.Getenv("MAX_AGENT_STEPS")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return cfg, fmt.Errorf("MAX_AGENT_STEPS invalide : %q", v)
		}
		cfg.MaxSteps = n
	}
	if v := strings.TrimSpace(os.Getenv("AGENT_TIMEOUT_SECONDS")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			return cfg, fmt.Errorf("AGENT_TIMEOUT_SECONDS invalide : %q", v)
		}
		cfg.Timeout = time.Duration(n) * time.Second
	}
	for _, req := range []struct {
		name string
		val  string
	}{
		{"MCA_JOB_TOKEN", cfg.Token},
		{"OMLX_BASE_URL", cfg.BaseURL},
		{"OMLX_MODEL", cfg.Model},
		{"OMLX_API_KEY", cfg.APIKey},
	} {
		if req.val == "" {
			return cfg, fmt.Errorf("variable d'environnement obligatoire manquante : %s", req.name)
		}
	}
	return cfg, nil
}

// RunRepair exécute le cycle de vie complet du worker de réparation (C-066) et retourne le code de sortie Unix.
func RunRepair(ctx context.Context, cfg RepairConfig) int {
	stdout := cfg.Stdout
	if stdout == nil {
		stdout = os.Stdout
	}
	stderr := cfg.Stderr
	if stderr == nil {
		stderr = os.Stderr
	}
	if cfg.WorkDir == "" {
		cfg.WorkDir = defaultRepairWorkDir
	}
	if cfg.MaxSteps <= 0 {
		cfg.MaxSteps = defaultRepairMaxSteps
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = defaultRepairTimeout
	}
	shell := cfg.ShellRunner
	if shell == nil {
		shell = DefaultExecuteShell
	}
	runner := cfg.AgentRunner
	if runner == nil {
		runner = OpenHandsRepairRunner{ServerConfig: cfg.OpenHands}
	}

	ctrl := NewControllerClient(cfg.ControllerURL, cfg.Token)
	if cfg.HTTPClient != nil {
		ctrl.HTTPClient = cfg.HTTPClient
	}

	report := func(payload RepairReport) {
		status, body, err := ctrl.Do(context.Background(), http.MethodPost, "/api/worker/patch", "", payload, nil, 120*time.Second)
		if err != nil {
			Log(stdout, fmt.Sprintf("Rapport de correction transmis au contrôleur : erreur %v", err))
			return
		}
		preview := truncateString(string(body), 200)
		Log(stdout, fmt.Sprintf("Rapport de correction transmis au contrôleur : HTTP %d %q", status, preview))
	}

	// 1. Préflight LLM
	if ok, reason := LLMPreflight(ctx, cfg.HTTPClient, cfg.BaseURL, cfg.APIKey, cfg.Model); !ok {
		report(RepairReport{Status: "infra", Reason: reason})
		return 0
	}

	// 2. Récupération de la fiche de tâche
	status, body, err := ctrl.Do(ctx, http.MethodGet, "/api/worker/task", "", nil, nil, 120*time.Second)
	if err != nil {
		LogErr(stderr, fmt.Sprintf("Impossible de récupérer la tâche auprès du contrôleur (%v)", err))
		return 1
	}
	if status != http.StatusOK {
		LogErr(stderr, fmt.Sprintf("Impossible de récupérer la tâche auprès du contrôleur (HTTP %d)", status))
		return 1
	}
	var task RepairTask
	if err := json.Unmarshal(body, &task); err != nil {
		LogErr(stderr, fmt.Sprintf("Fiche de tâche JSON invalide : %v", err))
		return 1
	}

	// 3. Téléchargement et extraction sécurisée du snapshot tar.gz
	status, snapshotData, err := ctrl.Do(ctx, http.MethodGet, "/api/worker/snapshot", "", nil, nil, 300*time.Second)
	if err != nil {
		LogErr(stderr, fmt.Sprintf("Impossible de télécharger le snapshot du code (%v)", err))
		return 1
	}
	if status != http.StatusOK {
		LogErr(stderr, fmt.Sprintf("Impossible de télécharger le snapshot du code (HTTP %d)", status))
		return 1
	}
	if err := ExtractTarGzSafe(snapshotData, cfg.WorkDir); err != nil {
		LogErr(stderr, fmt.Sprintf("Extraction sécurisée du snapshot impossible : %v", err))
		return 1
	}

	// 4. Initialisation du dépôt Git local jetable et commit initial
	initialCommit, err := InitializeRepairRepository(ctx, cfg.WorkDir)
	if err != nil {
		report(RepairReport{
			Status: "infra",
			Reason: fmt.Sprintf("Préparation du correctif impossible : %s", err.Error()),
		})
		return 0
	}

	// 5. Purge des secrets de l'environnement avant toute commande du candidat, puis installation locale
	if !cfg.SkipPurgeEnv {
		PurgeSecretsFromEnv()
	}
	contract := task.Contract
	extraEnv := map[string]string{}
	if contract.HasUITest() {
		if uiJSON, err := marshalJSONNoEscape(contract.UITest); err == nil {
			extraEnv["MCA_UI_TEST"] = string(uiJSON)
			_ = os.Setenv("MCA_UI_TEST", string(uiJSON))
		}
	}

	rc, installOutput := shell(ctx, contract.Install, cfg.WorkDir, extraEnv, defaultShellTimeout)
	if rc != 0 {
		report(RepairReport{
			Status: "infra",
			Reason: fmt.Sprintf("Installation locale impossible dans le conteneur worker : %s", lastNChars(installOutput, 300)),
		})
		return 0
	}

	// 6. Rejeu Playwright initial éventuel puis construction du prompt de réparation
	stepVal := ""
	if task.Failure.Step != nil {
		stepVal = *task.Failure.Step
	}
	replayRequired := UIReplayRequired(stepVal, contract)
	uiTimeoutSecs := 0
	if replayRequired {
		uiTimeoutSecs = UITestTimeoutSeconds(contract) + 10
	}
	var initialUIReplay *InitialUIReplay
	if stepVal == "regression" && replayRequired {
		Log(stdout, "Rejeu Playwright du candidat initial avant l'agent")
		uiTimeout := time.Duration(uiTimeoutSecs) * time.Second
		if cfg.ShellRunner == nil {
			replayRC, outStr, errStr, rerr := executeShellDetailed(ctx, "mca-ui-test", cfg.WorkDir, extraEnv, uiTimeout)
			switch {
			case errors.Is(rerr, ErrShellTimeout):
				initialUIReplay = &InitialUIReplay{Output: "Délai du rejeu Playwright initial dépassé."}
			case rerr != nil:
				initialUIReplay = &InitialUIReplay{Output: "Rejeu Playwright initial indisponible (OSError)."}
			default:
				fOut := FilterRepairDiagnostic(outStr, []string{cfg.Token, cfg.APIKey}, 4000)
				fErr := FilterRepairDiagnostic(errStr, []string{cfg.Token, cfg.APIKey}, 4000)
				rcCopy := replayRC
				initialUIReplay = &InitialUIReplay{
					ExitCode: &rcCopy,
					Output:   "stdout:\n" + fOut + "\nstderr:\n" + fErr,
				}
			}
		} else {
			replayRC, replayOut := shell(ctx, "mca-ui-test", cfg.WorkDir, extraEnv, uiTimeout)
			fOut := FilterRepairDiagnostic(replayOut, []string{cfg.Token, cfg.APIKey}, 4000)
			rcCopy := replayRC
			initialUIReplay = &InitialUIReplay{
				ExitCode: &rcCopy,
				Output:   "stdout:\n" + fOut + "\nstderr:\n",
			}
		}
	}
	prompt := BuildRepairPrompt(task.Failure, task.UpdateDiff, contract, initialUIReplay)

	// 8. Exécution supervisée de l'agent OpenHands avec timeout strict
	agentCtx, cancelAgent := context.WithTimeout(ctx, cfg.Timeout)
	defer cancelAgent()

	agentErr := runner.RunRepairAgent(agentCtx, RepairAgentRequest{
		Prompt:   prompt,
		WorkDir:  cfg.WorkDir,
		Model:    cfg.Model,
		BaseURL:  cfg.BaseURL,
		APIKey:   cfg.APIKey,
		MaxSteps: cfg.MaxSteps,
		ExtraEnv: extraEnv,
	})

	if errors.Is(agentCtx.Err(), context.DeadlineExceeded) && (agentErr == nil || errors.Is(agentErr, context.DeadlineExceeded)) {
		st := "no_patch"
		if contract.HasUITest() {
			st = "infra"
		}
		report(RepairReport{
			Status: st,
			Reason: fmt.Sprintf("Délai maximal alloué dépassé (%ds)", int(cfg.Timeout.Seconds())),
		})
		return 0
	}

	if agentErr != nil {
		Log(stdout, fmt.Sprintf("Erreur de l'agent : %s: %s", openhands.ErrorTypeName(agentErr), truncateString(agentErr.Error(), 300)))
		if openhands.IsInfraError(agentErr) {
			report(DecideRepairReport(agentErr, true, 0, ""))
			return 0
		}
		Log(stdout, "Erreur non transitoire : l'arbre de travail est quand même contrôlé (tests de référence, diff).")
	}

	// 9. Validation finale par rejeu des tests de référence
	rc, _ = shell(ctx, contract.Test, cfg.WorkDir, extraEnv, defaultShellTimeout)
	if rc == 0 && replayRequired {
		Log(stdout, "Rejeu local du contrôle d'interface : mca-ui-test")
		uiTimeout := time.Duration(uiTimeoutSecs) * time.Second
		var uiErr error
		if cfg.ShellRunner == nil {
			rc, _, _, uiErr = executeShellDetailed(ctx, "mca-ui-test", cfg.WorkDir, extraEnv, uiTimeout)
		} else {
			rc, _ = shell(ctx, "mca-ui-test", cfg.WorkDir, extraEnv, uiTimeout)
		}
		if errors.Is(uiErr, ErrShellTimeout) {
			report(RepairReport{
				Status: "infra",
				Reason: fmt.Sprintf("Délai du contrôle Playwright local dépassé (%ds)", uiTimeoutSecs),
			})
			return 0
		}
		if uiErr != nil {
			report(RepairReport{
				Status: "infra",
				Reason: "Contrôle Playwright local indisponible (OSError)",
			})
			return 0
		}
		if rc != 0 {
			if rc < 0 || rc == 70 || rc == 126 || rc == 127 || rc == 137 || rc == 143 {
				report(RepairReport{
					Status: "infra",
					Reason: fmt.Sprintf("Contrôle Playwright local indisponible (code %d)", rc),
				})
			} else {
				report(RepairReport{
					Status: "no_patch",
					Reason: "Échec du contrôle Playwright local",
				})
			}
			return 0
		}
	}

	// 10. Extraction du diff git par rapport au commit initial et soumission au contrôleur
	diff := ""
	if rc == 0 {
		diff, err = CollectRepairDiff(ctx, cfg.WorkDir, initialCommit)
		if err != nil {
			report(RepairReport{
				Status: "infra",
				Reason: fmt.Sprintf("Préparation du correctif impossible : %s", err.Error()),
			})
			return 0
		}
	}

	report(DecideRepairReport(agentErr, false, rc, diff))
	return 0
}
