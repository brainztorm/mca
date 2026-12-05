package day0

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/yamlcompat"
)

// Runner abstrait l'exécution des commandes externes (`kubectl`, `helm`, `git`, `curl`, etc.).
type Runner interface {
	Run(ctx context.Context, name string, args ...string) (stdout, stderr string, err error)
	RunStdin(ctx context.Context, stdin io.Reader, name string, args ...string) (stdout, stderr string, err error)
}

// ReloadImageBuilder prepares the requested image using the platform CLI build implementation.
type ReloadImageBuilder interface {
	BuildReloadImage(context.Context, *Config, string, io.Writer, io.Writer) int
}

// ExecRunner exécute les commandes réelles via le PATH du processus.
type ExecRunner struct {
	Dir           string
	Env           []string
	PrepareReload func(context.Context, *Config, string, io.Writer, io.Writer) int
}

func (e *ExecRunner) BuildReloadImage(ctx context.Context, cfg *Config, role string, stdout, stderr io.Writer) int {
	if e.PrepareReload == nil {
		return 0
	}
	return e.PrepareReload(ctx, cfg, role, stdout, stderr)
}

func (e *ExecRunner) Run(ctx context.Context, name string, args ...string) (string, string, error) {
	return e.RunStdin(ctx, nil, name, args...)
}

func (e *ExecRunner) RunStdin(ctx context.Context, stdin io.Reader, name string, args ...string) (string, string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if e.Dir != "" {
		cmd.Dir = e.Dir
	}
	if len(e.Env) > 0 {
		cmd.Env = e.Env
	}
	cmd.Stdin = stdin
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	return outBuf.String(), errBuf.String(), err
}

// RunDay0Context permet d'injecter un contexte, un environnement et un Runner (tests et orchestrateur).
func RunDay0Context(ctx context.Context, args []string, processEnv map[string]string, r Runner, stdin io.Reader, stdout, stderr io.Writer) int {
	if r == nil {
		r = &ExecRunner{}
	}
	opts, err := ParseArgs(args)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err.Error())
		return 2
	}
	return RunOptions(ctx, opts, processEnv, r, stdin, stdout, stderr)
}

// RunOptions exécute les options déjà analysées par le répartiteur du Day-0.
func RunOptions(ctx context.Context, opts *Options, processEnv map[string]string, r Runner, stdin io.Reader, stdout, stderr io.Writer) int {
	if opts.Mode == ModeHelp {
		_, _ = fmt.Fprint(stdout, HelpText)
		return 0
	}

	cfg, err := LoadConfig(opts, processEnv)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err.Error())
		var ue *UsageError
		if errors.As(err, &ue) {
			return 2
		}
		return 1
	}

	// MCA_SOURCE_ONLY=1 : charge la configuration sans déclencher d'installation ni d'effet (C-112).
	if processEnv["MCA_SOURCE_ONLY"] == "1" {
		return 0
	}

	if opts.Mode == ModeInstall || opts.Mode == ModeReconcile && cfg.Platform == PlatformMacOSKiac {
		if err := validateInstallInputs(cfg); err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
			return 1
		}
		if cfg.Platform == PlatformMacOSKiac {
			path := cfg.EffectiveLLMAPIKeyFile()
			if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
				_, _ = fmt.Fprintf(stderr, "Erreur : OMLX_API_KEY_FILE (%s) absent ou vide : la clé oMLX est requise\n", path)
				return 1
			}
		}
	}

	banner := func() {
		if opts.Mode != ModeAdopt {
			_, _ = fmt.Fprintln(stdout, "=========================================================================")
			_, _ = fmt.Fprintf(stdout, " DAY-0 MCA (%s) : FORGEJO + WOODPECKER + ARGO CD + MCA (mode : %s)\n", cfg.Platform, opts.Mode)
			_, _ = fmt.Fprintln(stdout, "=========================================================================")
		}
	}
	verifyOnMac := opts.Mode == ModeVerify && cfg.Platform == PlatformMacOSKiac
	if verifyOnMac {
		banner()
		if err := verifyMacInputs(ctx, cfg, r, stdout); err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
			return 1
		}
	}

	// Garde de propriété du dossier (C-117) : refuse immédiatement (code 2) avant toute mutation
	// si la plateforme appartient à un autre dossier. Pour `--reinstall-infra-repo`, on vérifie
	// d'abord le refus local sans appel outil, puis la confirmation avant tout appel cluster.
	if modeNeedsOwnerGuard(opts.Mode) {
		ownerMode := "mutate"
		if opts.Mode == ModeInstall {
			ownerMode = "install"
		}
		if opts.Mode == ModeVerify {
			ownerMode = "start"
		}
		if rc := CheckOwner(ctx, cfg, r, ownerMode, stderr); rc != 0 {
			return rc
		}
	}

	if !verifyOnMac {
		banner()
	}

	if opts.Mode != ModeReinstall {
		if err := ensureDay0Running(ctx, cfg, r, opts.Mode, stdin, stdout, stderr); err != nil {
			_, _ = fmt.Fprintln(stderr, err)
			return 1
		}
	}
	if opts.Mode == ModeVerify {
		if rc := CheckOwner(ctx, cfg, r, "mutate", stderr); rc != 0 {
			return rc
		}
	}
	rc := dispatchDay0(ctx, cfg, opts, processEnv, r, stdin, stdout, stderr)
	if slices.Contains([]Mode{ModeTrim, ModeReload, ModeRenovatePreflight, ModeReinstall, ModeResume}, opts.Mode) {
		if rc == 0 || len(cfg.summary.Failed) > 0 {
			cfg.summary.PrintSummary(stdout, cfg)
			if rc == 0 {
				rc = cfg.summary.ExitCode()
			}
		}
	}
	return rc
}

func dispatchDay0(ctx context.Context, cfg *Config, opts *Options, processEnv map[string]string, r Runner, stdin io.Reader, stdout, stderr io.Writer) int {
	switch opts.Mode {
	case ModeHelp:
		return 0
	case ModePlatformsCheck:
		return RunPlatformsCheck(ctx, cfg, r, stdout, stderr)
	case ModeHosts:
		return runUpdateHosts(ctx, cfg, r, stdin, stdout, stderr)
	case ModeVerify:
		_ = NormalizeContext(ctx, cfg, r)
		return Verify(ctx, cfg, r, stdout, stderr)
	case ModeFinalizeCheck:
		_ = NormalizeContext(ctx, cfg, r)
		if Phase2Done(ctx, cfg, r) {
			return 0
		}
		return 1
	case ModeFinalize:
		_ = NormalizeContext(ctx, cfg, r)
		return runFinalize(ctx, cfg, r, stdin, stdout, stderr)
	case ModeReconcile:
		return runReconcile(ctx, cfg, r, opts.ProjectArg, stdout, stderr)
	case ModeRemoveProject:
		return RunRemoveProject(ctx, cfg, processEnv, r, opts.ProjectArg, stdin, stdout, stderr)
	case ModeResume:
		_ = NormalizeContext(ctx, cfg, r)
		return runResume(ctx, cfg, r, opts.ProjectArg, opts.ResumeReason, stdout, stderr)
	case ModeRenovatePreflight:
		return RunRenovatePreflight(ctx, cfg, r, stdout, stderr)
	case ModeReload:
		if builder, ok := r.(ReloadImageBuilder); ok {
			if rc := builder.BuildReloadImage(ctx, cfg, opts.ReloadRole, stdout, stderr); rc != 0 {
				return rc
			}
		}
		return RunReloadRole(ctx, cfg, r, opts.ReloadRole, stdout, stderr)
	case ModeTrim:
		return RunTrimNodes(ctx, cfg, r, stdout, stderr)
	case ModeReinstall:
		return runReinstallInfraRepo(ctx, cfg, processEnv, r, stdin, stdout, stderr)
	case ModeDestroy, ModeAdopt:
		return 2 // Ces modes passent exclusivement par ops.RunDay0.
	case ModeInstall:
		return runInstallFull(ctx, cfg, r, stdin, stdout, stderr)
	}
	return 2
}

func modeNeedsOwnerGuard(m Mode) bool {
	switch m {
	case ModeInstall, ModeFinalize, ModeReconcile, ModeResume,
		ModeRenovatePreflight, ModeReload, ModeTrim, ModeDestroy, ModeVerify,
		ModeHosts:
		return true
	case ModeHelp, ModeAdopt, ModePlatformsCheck, ModeRemoveProject, ModeReinstall,
		ModeFinalizeCheck:
		return false
	}
	return false
}

func checkLocalOwnerOnly(cfg *Config, stderr io.Writer) int {
	rec, err := readOwnerReceipt(ownerReceiptPath(cfg))
	if err != nil {
		return 0
	}
	if !ownerMatches(rec, cfg) {
		return ownerRefuse(cfg, stderr, fmt.Sprintf("reçu local (%s) lié à %s (%s)", ownerReceiptPath(cfg), rec.Directory, rec.Platform))
	}
	return 0
}

func emitJalon(cfg *Config, w io.Writer, id, text string) {
	if cfg.JalonsEnabled {
		_, _ = fmt.Fprintf(w, "::jalon:: %s [%s] %s\n", id, time.Now().Format(time.RFC3339Nano), text)
	}
}

// validateInstallInputs vérifie les prérequis de configuration avant installation (C-113).
func validateInstallInputs(cfg *Config) error {
	if !isValidDNSLabel(cfg.ClusterName) {
		return fmt.Errorf("CLUSTER_NAME invalide : une étiquette DNS est requise (%q)", cfg.ClusterName)
	}
	llmURL := cfg.EffectiveLLMBaseURL()
	if llmURL == "" {
		return fmt.Errorf("OMLX_BASE_URL / LLM_BASE_URL est obligatoire (URL complète avec /v1)")
	}
	if !strings.HasSuffix(llmURL, "/v1") {
		return fmt.Errorf("URL LLM doit se terminer par /v1 : %s", llmURL)
	}
	if cfg.EffectiveLLMCodeModel() == "" {
		return fmt.Errorf("OMLX_CODE_MODEL / LLM_CODE_MODEL est obligatoire")
	}
	if cfg.Platform == PlatformMacOSKiac {
		if cfg.EffectiveLLMUIModel() == "" {
			return fmt.Errorf("OMLX_UI_MODEL est obligatoire")
		}
		if cfg.EffectiveLLMAllowCIDR() == "" {
			return fmt.Errorf("OMLX_BASE_URL utilise un nom d'hôte : fournissez OMLX_ALLOW_CIDR pour la NetworkPolicy des workers")
		}
	}
	if cfg.RenovateIntervalMinutes < 1 {
		return fmt.Errorf("RENOVATE_INTERVAL_MINUTES invalide")
	}
	if cfg.OSVDBCheckMinutes < 0 {
		return fmt.Errorf("OSV_DB_CHECK_MINUTES invalide (entier >= 0)")
	}
	if cfg.OSVDBAlertHours < 1 {
		return fmt.Errorf("OSV_DB_ALERT_HOURS invalide (entier >= 1)")
	}
	return nil
}

func (cfg *Config) projectYAML() ([]byte, error) {
	if cfg.governedProjects != nil {
		return cfg.governedProjects, nil
	}
	return os.ReadFile(cfg.ProjectsConfigFile)
}

func selectProjects(ctx context.Context, cfg *Config, r Runner, requireLive bool) ([]Project, error) {
	return selectProjectsForTarget(ctx, cfg, r, requireLive, "")
}

func selectProjectsForTarget(ctx context.Context, cfg *Config, r Runner, requireLive bool, targetName string) ([]Project, error) {
	if !cfg.LocalContract {
		live, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "get", "configmap", "mca-projects", "-o", "jsonpath={.data.projects\\.yaml}")...)
		if err == nil && strings.TrimSpace(live) != "" {
			raw := []byte(live)
			if encoded, parseErr := yamlcompat.ToJSONBytes(raw); parseErr == nil {
				projects, err := parseProjectList(encoded, targetName)
				if err != nil {
					return nil, fmt.Errorf("contrat des projets en service (ConfigMap mca-projects) : %w", err)
				}
				cfg.governedProjects = raw
				return projects, nil
			}
		}
		if requireLive {
			return nil, fmt.Errorf("contrat des projets en service illisible (ConfigMap mca-projects)")
		}
	}
	raw, err := os.ReadFile(cfg.ProjectsConfigFile)
	if err != nil {
		return nil, fmt.Errorf("PROJECTS_CONFIG_FILE introuvable : %s (%w)", cfg.ProjectsConfigFile, err)
	}
	return ParseProjectsValidatingTarget(raw, targetName)
}

func loadProjectsForRun(ctx context.Context, cfg *Config, r Runner) ([]Project, error) {
	return selectProjects(ctx, cfg, r, false)
}

func detectNodeSubnet(ctx context.Context, cfg *Config, r Runner) string {
	out, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("get", "nodes", "-o", "jsonpath={.items[0].status.addresses[?(@.type==\"InternalIP\")].address}")...)
	ip := strings.TrimSpace(out)
	if err == nil && isValidIPv4(ip) {
		parts := strings.Split(ip, ".")
		return fmt.Sprintf("%s.%s.%s.0/24", parts[0], parts[1], parts[2])
	}
	if cfg.Platform == PlatformLinuxK3s {
		return "10.42.0.0/16"
	}
	return "192.168.64.0/24"
}

// runFinalize exécute `--finalize` (phase 2 : token Woodpecker, secrets, activation dépôts, contrôleur, C-113).
func runFinalize(ctx context.Context, cfg *Config, r Runner, stdin io.Reader, stdout, stderr io.Writer) int {
	if !HasContext(ctx, cfg, r) {
		_, _ = fmt.Fprintf(stderr, "Erreur : contexte %s introuvable : exécutez d'abord l'installation.\n", cfg.KubeContext)
		return 1
	}
	projects, err := loadProjectsForRun(ctx, cfg, r)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}
	summary := &cfg.summary
	if err := runFinalizeInternal(ctx, cfg, r, projects, summary, stdin, stdout, stderr); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		if !errors.Is(err, errWoodpeckerPending) {
			summary.AddFailed(err.Error())
		}
		summary.PrintSummary(stdout, cfg)
		return 1
	}
	summary.PrintSummary(stdout, cfg)
	return 0
}

func runFinalizeInternal(ctx context.Context, cfg *Config, r Runner, projects []Project, summary *StatusSummary, stdin io.Reader, stdout, stderr io.Writer) error {
	_, _ = fmt.Fprintln(stdout, "\n=== Phase 2 : finalisation Woodpecker et contrôleur ===")
	apiTok, regTok, err := readFinalizationCredentials(ctx, cfg, r)
	if err != nil {
		return err
	}
	tok, login, err := finalizationWoodpeckerToken(ctx, cfg, r, stdin, stdout, stderr)
	if err != nil {
		summary.AddPending("activation de la boucle MCA : en attente du token Woodpecker (" + cfg.WoodpeckerTokenFile + ")")
		return err
	}
	_, _ = fmt.Fprintf(stdout, "  ✔ token Woodpecker valide (%s)\n", login)

	// Récupération de la clé publique Ed25519 Woodpecker.
	pemCode, pemBody := woodpeckerAPI(ctx, cfg, r, tok, "GET", "/signature/public-key", "")
	pemBody = strings.TrimRight(pemBody, "\n")
	if pemCode != 200 || !strings.Contains(pemBody, "BEGIN PUBLIC KEY") {
		return fmt.Errorf("clé publique Woodpecker illisible (HTTP %d)", pemCode)
	}
	_, _ = fmt.Fprintf(stdout, "  empreinte de la clé : %.16s (à comparer avec l'interface Woodpecker)\n", credentialSHA256(pemBody))

	changed := false
	for _, credential := range []struct{ name, key, value string }{
		{"woodpecker-signature-key", "woodpecker-public-key.pem", pemBody},
		{"mca-woodpecker-api", "token", tok},
	} {
		if readKubeSecretKey(ctx, cfg, r, "mca-system", credential.name, credential.key) == credential.value {
			continue
		}
		if err := applyKubeSecret(ctx, cfg, r, "mca-system", credential.name, credential.key, credential.value); err != nil {
			return err
		}
		changed = true
	}
	if changed || cfg.GitOpsManaged {
		if _, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "rollout", "restart", "deployment/mca-controller")...); err != nil {
			return fmt.Errorf("redémarrage du contrôleur : %w", err)
		}
		if err := waitControllerRollout(ctx, cfg, r); err != nil {
			return err
		}
	}
	ops, err := queryControllerOperations(ctx, cfg, r)
	if err != nil {
		return fmt.Errorf("contrôleur injoignable après redémarrage : %w", err)
	}
	if !ops.controllerCredentialsPresent() {
		return fmt.Errorf("le contrôleur ne voit pas la clé/le token (signature_key=%s woodpecker_token=%s)", observedFlag(ops.Healthz.SignatureKey), observedFlag(ops.Healthz.WoodpeckerToken))
	}
	_, _ = fmt.Fprintln(stdout, "  ✔ contrôleur : clé de signature et token chargés")
	if cfg.GitOpsManaged {
		if err := checkMountedWoodpeckerCredentials(ctx, cfg, r, tok, pemBody); err != nil {
			return err
		}
	}

	// Activation des dépôts Woodpecker.
	repos := []string{cfg.AdminUser + "/apps-gitops", cfg.AdminUser + "/infra-gitops"}
	for _, p := range projects {
		if p.Name == "demo-app" && !cfg.DemoEnabled {
			continue
		}
		repos = append(repos, p.Repo)
	}
	for _, repo := range repos {
		if err := activateWoodpeckerRepo(ctx, cfg, r, tok, repo); err != nil {
			return err
		}
		if err := verifyWebhook(ctx, cfg, r, repo); err != nil {
			return err
		}
	}

	// Secrets Woodpecker.
	for _, sec := range [][2]string{
		{"registry_user", cfg.AdminUser},
		{"registry_token", regTok},
		{"mca_api_token", apiTok},
	} {
		if err := setWoodpeckerSecret(ctx, cfg, r, tok, sec[0], sec[1]); err != nil {
			return err
		}
	}
	if SonarEnabledCount(projects) > 0 {
		sonarTokPath := filepath.Join(cfg.SecretsDir, "sonar-token.txt")
		raw, err := os.ReadFile(sonarTokPath)
		if err != nil || strings.TrimSpace(string(raw)) == "" {
			return fmt.Errorf("%s absent : jeton SonarQube requis", sonarTokPath)
		}
		if err := setWoodpeckerSecret(ctx, cfg, r, tok, "sonar_token", strings.TrimSpace(string(raw))); err != nil {
			return err
		}
	}
	summary.AddConfigured("dépôts activés dans Woodpecker, clé publique Ed25519 chargée et secrets définis")
	for _, p := range projects {
		if p.Name == "demo-app" && !cfg.DemoEnabled {
			continue
		}
		if err := validateProjectReference(ctx, cfg, r, tok, p, projects); err != nil {
			summary.AddFailed(err.Error())
		} else {
			summary.AddTested("projet " + p.Name + " : référence validée")
		}
	}
	names, err := validatedProjectNames(ctx, cfg, r)
	if err != nil {
		return err
	}
	if len(names) > 0 && RunRenovatePreflight(ctx, cfg, r, stdout, stderr) != 0 {
		return fmt.Errorf("essai à blanc Renovate en échec")
	}
	reapplyPause(ctx, cfg, r, stdout, stderr)
	if len(summary.Failed) > 0 {
		return fmt.Errorf("finalisation non concluante")
	}
	return nil
}

// runReconcile exécute `--reconcile-projects` et `--add-project NOM` (C-113).
func runReconcile(ctx context.Context, cfg *Config, r Runner, projectArg string, stdout, stderr io.Writer) int {
	projects, err := selectProjectsForTarget(ctx, cfg, r, true, projectArg)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}
	if err := NormalizeContext(ctx, cfg, r); err != nil || !HasContext(ctx, cfg, r) {
		_, _ = fmt.Fprintf(stderr, "Erreur : contexte %s introuvable.\n", cfg.KubeContext)
		return 1
	}

	var targets []Project
	if projectArg != "" {
		found := false
		for _, p := range projects {
			if p.Name == projectArg {
				targets = append(targets, p)
				found = true
				break
			}
		}
		if !found {
			_, _ = fmt.Fprintf(stderr, "Erreur : projet '%s' non déclaré dans le contrat des projets lu (%s).\n", projectArg, cfg.ProjectsConfigFile)
			return 1
		}
	} else {
		targets = projects
	}

	if err := reconcileProjectRepositories(ctx, cfg, r, targets); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}
	if err := reconcileProjectConfiguration(ctx, cfg, r, projects, projectArg); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	tok, err := readWoodpeckerToken(cfg)
	tok = strings.Join(strings.Fields(tok), "")
	var login string
	if err == nil && tok != "" {
		_, login = woodpeckerTokenOwner(ctx, cfg, r, tok)
	}
	if login == "" {
		_, _ = fmt.Fprintf(stderr, "Erreur : jeton Woodpecker requis pour activer le projet (%s).\n", cfg.WoodpeckerTokenFile)
		return 1
	}
	summary := &cfg.summary
	for _, p := range targets {
		if p.Name == "demo-app" && !cfg.DemoEnabled {
			continue
		}
		if err := activateWoodpeckerRepo(ctx, cfg, r, tok, p.Repo); err != nil {
			_, _ = fmt.Fprintln(stderr, err)
			return 1
		}
		if err := verifyWebhook(ctx, cfg, r, p.Repo); err != nil {
			_, _ = fmt.Fprintln(stderr, err)
			return 1
		}
		if err := validateProjectReference(ctx, cfg, r, tok, p, projects); err != nil {
			summary.AddFailed(err.Error())
		} else {
			summary.AddConfigured("projet " + p.Name + " réconcilié et validé")
		}
	}
	if projectArg != "demo-mcs-public" {
		reapplyPause(ctx, cfg, r, stdout, stderr)
	}
	summary.PrintSummary(stdout, cfg)
	return summary.ExitCode()
}

// runResume exécute `--resume-project NOM RAISON` via le texte `sh -c` commun C-124 (zéro Python).
func runResume(ctx context.Context, cfg *Config, r Runner, projectName, reason string, stdout, stderr io.Writer) int {
	if !HasContext(ctx, cfg, r) {
		_, _ = fmt.Fprintf(stderr, "Erreur : contexte %s introuvable : exécutez d'abord l'installation.\n", cfg.KubeContext)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "\n=== Reprise du projet %s ===\n", projectName)
	payload, _ := json.Marshal(struct {
		Project string `json:"project"`
		Reason  string `json:"reason"`
	}{Project: projectName, Reason: reason})
	out, serr, err := postControllerJSON(ctx, cfg, r, "/api/admin/resume-project", payload, 0)
	if strings.TrimSpace(out) != "" {
		_, _ = fmt.Fprintln(stdout, strings.TrimSpace(out))
	}
	if err != nil {
		if strings.TrimSpace(serr) != "" {
			_, _ = fmt.Fprintln(stderr, strings.TrimSpace(serr))
		}
		_, _ = fmt.Fprintln(stderr, "Erreur : reprise refusée.")
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "  ✔ Projet %s repris : les promotions automatiques sont de nouveau possibles.\n", projectName)
	return waitRepromotion(ctx, cfg, r, out, stdout, stderr)
}

// --- Helpers HTTP (curl) et Secrets Kubernetes ---

func curlWithResolve(ctx context.Context, cfg *Config, r Runner, extraArgs ...string) (string, string, error) {
	ip := ResolveTraefikLBIP(ctx, cfg, r)
	args := make([]string, 0, len(extraArgs)+8)
	if ip != "" {
		args = append(args,
			"--resolve", fmt.Sprintf("%s:80:%s", cfg.ForgejoHost, ip),
			"--resolve", fmt.Sprintf("%s:80:%s", cfg.WoodpeckerHost, ip),
			"--resolve", fmt.Sprintf("%s:80:%s", cfg.SonarQubeHost, ip),
			"--resolve", fmt.Sprintf("%s:80:%s", cfg.ArgoCDHost, ip),
		)
	}
	args = append(args, extraArgs...)
	return r.Run(ctx, "curl", args...)
}

func forgejoAPI(ctx context.Context, cfg *Config, r Runner, method, path, body string) (int, string) {
	args := []string{"-sS", "-m", "60", "-w", "\n%{http_code}", "-X", method,
		"-u", cfg.AdminUser + ":" + cfg.AdminPass,
		"-H", "Content-Type: application/json"}
	if body != "" {
		args = append(args, "-d", body)
	}
	args = append(args, fmt.Sprintf("http://%s/api/v1%s", cfg.ForgejoHost, path))
	out, _, err := curlWithResolve(ctx, cfg, r, args...)
	if err != nil {
		return 0, ""
	}
	return splitHTTPResponse(out)
}

func woodpeckerAPI(ctx context.Context, cfg *Config, r Runner, token, method, path, body string) (int, string) {
	args := []string{"-sS", "-m", "60", "-w", "\n%{http_code}", "-X", method,
		"-H", "Authorization: Bearer " + token,
		"-H", "Content-Type: application/json"}
	if body != "" {
		args = append(args, "-d", body)
	}
	args = append(args, fmt.Sprintf("http://%s/api%s", cfg.WoodpeckerHost, path))
	out, _, err := curlWithResolve(ctx, cfg, r, args...)
	if err != nil {
		return 0, ""
	}
	return splitHTTPResponse(out)
}

func splitHTTPResponse(out string) (int, string) {
	trimmed := strings.TrimRight(out, "\r\n")
	idx := strings.LastIndexByte(trimmed, '\n')
	if idx < 0 {
		code, err := strconv.Atoi(strings.TrimSpace(trimmed))
		if err != nil {
			return 0, trimmed
		}
		return code, ""
	}
	code, err := strconv.Atoi(strings.TrimSpace(trimmed[idx+1:]))
	if err != nil {
		return 0, trimmed
	}
	return code, trimmed[:idx]
}

type woodpeckerRepoResp struct {
	ID            int    `json:"id"`
	Active        bool   `json:"active"`
	ForgeRemoteID string `json:"forge_remote_id"`
}

func activateWoodpeckerRepo(ctx context.Context, cfg *Config, r Runner, token, repoFullName string) error {
	code, body := forgejoAPI(ctx, cfg, r, "GET", "/repos/"+repoFullName, "")
	var forgeRepo forgejoRepoResp
	if code != 200 || json.Unmarshal([]byte(body), &forgeRepo) != nil || forgeRepo.ID <= 0 {
		return fmt.Errorf("identité Forgejo de %s illisible (HTTP %d)", repoFullName, code)
	}
	forgeRemoteID := strconv.Itoa(forgeRepo.ID)
	lookup := func() (*woodpeckerRepoResp, error) {
		code, body := woodpeckerAPI(ctx, cfg, r, token, "GET", "/repos/lookup/"+repoFullName, "")
		if code == 404 {
			return nil, nil
		}
		var wp woodpeckerRepoResp
		if code != 200 || json.Unmarshal([]byte(body), &wp) != nil || wp.ID <= 0 {
			return nil, fmt.Errorf("enregistrement Woodpecker de %s illisible (HTTP %d)", repoFullName, code)
		}
		return &wp, nil
	}
	wantsRepo := func(wp *woodpeckerRepoResp) bool {
		return wp != nil && wp.Active && wp.ForgeRemoteID == forgeRemoteID
	}
	wp, err := lookup()
	if err != nil {
		return err
	}
	if wantsRepo(wp) {
		return nil
	}
	if wp != nil && wp.Active {
		code, _ = woodpeckerAPI(ctx, cfg, r, token, "POST", fmt.Sprintf("/repos/%d/move?to=%s", wp.ID, url.QueryEscape(repoFullName)), "")
		if code != 200 && code != 204 && code != 409 {
			return fmt.Errorf("rattachement Woodpecker de %s en échec (HTTP %d)", repoFullName, code)
		}
	} else {
		if wp != nil {
			code, _ = woodpeckerAPI(ctx, cfg, r, token, "DELETE", fmt.Sprintf("/repos/%d?remove=true", wp.ID), "")
			if code != 200 && code != 204 {
				return fmt.Errorf("suppression de l’enregistrement Woodpecker inactif de %s en échec (HTTP %d)", repoFullName, code)
			}
		}
		code, _ = woodpeckerAPI(ctx, cfg, r, token, "POST", "/repos?forge_remote_id="+url.QueryEscape(forgeRemoteID), "")
		if code != 200 && code != 201 && code != 409 {
			return fmt.Errorf("activation Woodpecker de %s en échec (HTTP %d)", repoFullName, code)
		}
	}
	wp, err = lookup()
	if err != nil {
		return err
	}
	if !wantsRepo(wp) {
		return fmt.Errorf("enregistrement Woodpecker actif de %s non confirmé pour le dépôt Forgejo %s", repoFullName, forgeRemoteID)
	}
	return nil
}

func setWoodpeckerSecret(ctx context.Context, cfg *Config, r Runner, token, name, value string) error {
	payload, _ := json.Marshal(woodpeckerSecretReq{
		Name:   name,
		Value:  value,
		Events: []string{"push", "pull_request", "manual"},
		Images: []string{},
	})
	code, _ := woodpeckerAPI(ctx, cfg, r, token, "POST", "/secrets", string(payload))
	if code != 200 && code != 201 {
		code, _ = woodpeckerAPI(ctx, cfg, r, token, "PATCH", "/secrets/"+name, string(payload))
	}
	if code != 200 && code != 201 {
		return fmt.Errorf("secret Woodpecker %s -> HTTP %d", name, code)
	}
	return nil
}

func applyKubeSecret(ctx context.Context, cfg *Config, r Runner, ns, name, key, value string) error {
	manifest, serr, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", ns, "create", "secret", "generic", name,
		fmt.Sprintf("--from-literal=%s=%s", key, value), "--dry-run=client", "-o", "yaml")...)
	if err != nil {
		return fmt.Errorf("création secret %s/%s : %w (%s)", ns, name, err, strings.TrimSpace(serr))
	}
	if _, serr, err := r.RunStdin(ctx, strings.NewReader(manifest), "kubectl", cfg.KubectlArgs("apply", "-f", "-")...); err != nil {
		return fmt.Errorf("application secret %s/%s : %w (%s)", ns, name, err, strings.TrimSpace(serr))
	}
	return nil
}

func readKubeSecretKey(ctx context.Context, cfg *Config, r Runner, ns, name, key string) string {
	out, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", ns, "get", "secret", name, fmt.Sprintf("-o=jsonpath={.data.%s}", strings.ReplaceAll(key, ".", `\.`)))...)
	if err != nil || strings.TrimSpace(out) == "" {
		return ""
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(out))
	if err != nil {
		return ""
	}
	return string(decoded)
}
