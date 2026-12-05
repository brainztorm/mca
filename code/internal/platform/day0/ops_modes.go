package day0

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/brainztorm/mca/code/internal/platform/projects"
	"golang.org/x/term"
)

// curlRoundTripper exécute une requête *http.Request via `curl` (via le Runner) afin de
// respecter les façades `.local` en bac à sable comme sur cluster réel.
type curlRoundTripper struct {
	ctx          context.Context
	r            Runner
	resolveIP    string
	resolveHosts []string
}

func (rt *curlRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()
	if ctx == nil {
		ctx = rt.ctx
	}
	args := []string{"-sS", "-X", req.Method, "--max-time", "20", "-w", "\n%{http_code}"}
	if ip := strings.TrimSpace(rt.resolveIP); ip != "" {
		for _, h := range rt.resolveHosts {
			if h = strings.TrimSpace(h); h != "" {
				args = append(args, "--resolve", fmt.Sprintf("%s:80:%s", h, ip))
			}
		}
	}
	for k, vals := range req.Header {
		for _, v := range vals {
			args = append(args, "-H", fmt.Sprintf("%s: %s", k, v))
		}
	}
	var bodyReader io.Reader
	if req.Body != nil {
		raw, err := io.ReadAll(req.Body)
		_ = req.Body.Close()
		if err != nil {
			return nil, err
		}
		if len(raw) > 0 {
			args = append(args, "--data-binary", "@-")
			bodyReader = bytes.NewReader(raw)
		}
	}
	args = append(args, req.URL.String())

	var out, serr string
	var err error
	if bodyReader != nil {
		out, serr, err = rt.r.RunStdin(ctx, bodyReader, "curl", args...)
	} else {
		out, serr, err = rt.r.Run(ctx, "curl", args...)
	}
	if err != nil && strings.TrimSpace(out) == "" {
		return nil, fmt.Errorf("curl %s %s : %w (%s)", req.Method, req.URL.String(), err, strings.TrimSpace(serr))
	}
	idx := strings.LastIndex(out, "\n")
	codeStr := strings.TrimSpace(out)
	bodyStr := ""
	if idx >= 0 {
		bodyStr = out[:idx]
		codeStr = strings.TrimSpace(out[idx+1:])
	}
	statusCode, perr := strconv.Atoi(codeStr)
	if perr != nil || statusCode == 0 {
		return nil, fmt.Errorf("curl %s %s : réponse HTTP invalide (%q, %s)", req.Method, req.URL.String(), codeStr, strings.TrimSpace(serr))
	}
	return &http.Response{
		StatusCode: statusCode,
		Status:     fmt.Sprintf("%d %s", statusCode, http.StatusText(statusCode)),
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(bodyStr)),
		Request:    req,
	}, nil
}

// RunRemoveProject exécute `--remove-project NOM` en Go natif via `internal/platform/projects` (C-122).
func RunRemoveProject(ctx context.Context, cfg *Config, processEnv map[string]string, r Runner, name string, stdin io.Reader, stdout, stderr io.Writer) int {
	name = strings.TrimSpace(name)
	if name == "" {
		_, _ = fmt.Fprintln(stderr, "Erreur : --remove-project demande un nom de projet")
		return 2
	}
	if name == "demo-app" {
		_, _ = fmt.Fprintln(stderr, "Erreur : demo-app n'est pas un projet à retirer (application de démonstration de la plateforme).")
		return 1
	}

	names, err := projects.ProjectNames(cfg.ProjectsConfigFile)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %s illisible : %v. Rien n'a été fait.\n", cfg.ProjectsConfigFile, err)
		return 1
	}
	if !slices.Contains(names, name) {
		_, _ = fmt.Fprintf(stderr, "Refusé : le projet « %s » n'est pas déclaré dans %s (déclarés : %s). Rien n'a été fait.\n", name, cfg.ProjectsConfigFile, strings.Join(names, " "))
		return 1
	}
	_, _ = fmt.Fprintf(stdout, `⚠ Le projet « %[1]s » va être RETIRÉ de la plateforme, sans retour :
   - son dépôt Forgejo %[2]s/%[1]s avec ses PR et ses issues, et son enregistrement Woodpecker (pipelines compris) ;
   - sa base et sa production dans apps-gitops (bases/%[1]s, production/%[1]s) ;
   - ses projets SonarQube (%[1]s et %[1]s-prN) ;
   - sa mémoire dans le contrôleur (tâches, dettes, scans) et les copies de son code ;
   - sa déclaration dans %[3]s (une copie du fichier d'origine est gardée dans un dossier jetable, son chemin est affiché).
`, name, cfg.AdminUser, cfg.ProjectsConfigFile)
	answer := processEnv["CONFIRM_REMOVE_PROJECT"]
	if answer == "" {
		answer = terminalAnswer(stdin, stderr, fmt.Sprintf("Pour confirmer, tapez le nom du projet (%s) : ", name))
	}
	if answer != name {
		_, _ = fmt.Fprintf(stderr, "Retrait refusé : confirmation absente ou différente de « %s ». Hors terminal : CONFIRM_REMOVE_PROJECT=%s. Rien n'a été fait.\n", name, name)
		return 1
	}
	recetteDir := filepath.Join(cfg.RootDir, "code", "mca", "acceptance")

	// Lecture du mot de passe SonarQube (admin ou secret).
	sonarPass := cfg.SonarAdminPass
	if sonarPass == "" {
		sonarPass = "admin"
	}

	sonarWait := 300
	sonarWaitSet := false
	if v := strings.TrimSpace(processEnv["RECETTE_SONAR_ATTENTE_SECONDES"]); v != "" {
		if n, nerr := strconv.Atoi(v); nerr == nil && n >= 0 {
			sonarWait = n
			sonarWaitSet = true
		}
	}

	var traefikIP string
	transport := &curlRoundTripper{
		ctx:          ctx,
		r:            r,
		resolveHosts: []string{cfg.ForgejoHost, cfg.WoodpeckerHost, cfg.SonarQubeHost, cfg.ArgoCDHost},
	}
	ownerErrCode := 0
	deps := &projects.Deps{
		Config: projects.Config{
			Root:               cfg.RootDir,
			RecetteDir:         recetteDir,
			ProjectsFile:       cfg.ProjectsConfigFile,
			ClusterName:        cfg.ClusterName,
			KubeContext:        cfg.KubeContext,
			AdminUser:          cfg.AdminUser,
			AdminEmail:         cfg.AdminEmail,
			AdminPass:          cfg.AdminPass,
			ControllerUser:     "mca-controller",
			ForgejoHost:        cfg.ForgejoHost,
			WoodpeckerHost:     cfg.WoodpeckerHost,
			SonarHost:          cfg.SonarQubeHost,
			SonarAdminPass:     sonarPass,
			PlatformValuesRepo: cfg.PlatformValuesRepo,
			RenovateInterval:   cfg.RenovateIntervalMinutes,
			SonarWaitSeconds:   sonarWait,
			SonarWaitSet:       sonarWaitSet,
		},
		HTTPClient: &http.Client{
			Transport: transport,
			Timeout:   25 * time.Second,
		},
		EnsureCluster: func(forMutation bool, config *projects.Config) error {
			if forMutation {
				if rc := CheckOwner(ctx, cfg, r, "start", stderr); rc != 0 {
					ownerErrCode = rc
					return fmt.Errorf("contrôle de propriété refusé (code %d)", rc)
				}
				if err := ensurePlatformRunningForReason(ctx, cfg, r, ModeRemoveProject, "acceptance_mca.sh project remove-declared "+name, stdin, stdout, stderr); err != nil {
					return err
				}
				if rc := CheckOwner(ctx, cfg, r, "mutate", stderr); rc != 0 {
					ownerErrCode = rc
					return fmt.Errorf("contrôle de propriété refusé (code %d)", rc)
				}
			}
			if err := NormalizeContext(ctx, cfg, r); err != nil {
				return err
			}
			if !HasContext(ctx, cfg, r) {
				return fmt.Errorf("contexte %s introuvable : la plateforme n'est pas installée (docs/manuals/administrator/quick-start.md)", cfg.KubeContext)
			}
			if _, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("--request-timeout=5s", "get", "--raw", "/readyz")...); err != nil {
				return fmt.Errorf("plateforme arrêtée : mca-platform platform start (état : mca-platform platform status)")
			}
			if !forMutation {
				if rc := CheckOwner(ctx, cfg, r, "read", stderr); rc != 0 {
					ownerErrCode = rc
					return fmt.Errorf("contrôle de propriété refusé (code %d)", rc)
				}
			}
			traefikIP = ResolveTraefikLBIP(ctx, cfg, r)
			transport.resolveIP = traefikIP
			config.TraefikLBIP = traefikIP
			if raw, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "get", "secret", "mca-forgejo-token", "-o", "jsonpath={.data.token}")...); err == nil && strings.TrimSpace(raw) != "" {
				if dec, derr := base64.StdEncoding.DecodeString(strings.TrimSpace(raw)); derr == nil {
					config.ForgejoToken = strings.TrimSpace(string(dec))
				}
			}
			return nil
		},
		RunKubectl: func(args ...string) (string, error) {
			out, serr, kerr := r.Run(ctx, "kubectl", cfg.KubectlArgs(args...)...)
			if kerr != nil {
				return out + serr, kerr
			}
			return out, nil
		},
		RunKubectlStdin: func(stdinStr string, args ...string) (string, error) {
			out, serr, kerr := r.RunStdin(ctx, strings.NewReader(stdinStr), "kubectl", cfg.KubectlArgs(args...)...)
			if kerr != nil {
				return out + serr, kerr
			}
			return out, nil
		},
		HasContext: func() bool {
			return HasContext(ctx, cfg, r)
		},
		LoadWoodpeckerTok: func() (string, error) {
			for _, candidate := range []string{
				processEnv["WOODPECKER_TOKEN_FILE"],
				cfg.WoodpeckerTokenFile,
				filepath.Join(cfg.SecretsDir, "woodpecker-token.txt"),
			} {
				if strings.TrimSpace(candidate) == "" {
					continue
				}
				if raw, rerr := os.ReadFile(candidate); rerr == nil && strings.TrimSpace(string(raw)) != "" {
					return strings.TrimSpace(string(raw)), nil
				}
			}
			// Fallback : secret Kubernetes woodpecker-token si présent.
			if raw, _, kerr := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "get", "secret", "mca-woodpecker-token", "-o", "jsonpath={.data.token}")...); kerr == nil && strings.TrimSpace(raw) != "" {
				if dec, derr := base64.StdEncoding.DecodeString(strings.TrimSpace(raw)); derr == nil && strings.TrimSpace(string(dec)) != "" {
					return strings.TrimSpace(string(dec)), nil
				}
			}
			return "", fmt.Errorf("jeton Woodpecker absent ou refusé")
		},
		RunDay0: func(localContract bool, args ...string) error {
			childEnv := make(map[string]string, len(processEnv)+1)
			for k, v := range processEnv {
				childEnv[k] = v
			}
			if localContract {
				childEnv["MCA_CONTRAT_LOCAL"] = "1"
			} else {
				childEnv["MCA_CONTRAT_LOCAL"] = "0"
			}
			rc := RunDay0Context(ctx, args, childEnv, r, stdin, stdout, stderr)
			if rc != 0 {
				return fmt.Errorf("day0 %s a retourné %d", strings.Join(args, " "), rc)
			}
			return nil
		},
		ApplyLocalContr: func(projectsFile string) error {
			raw, rerr := os.ReadFile(projectsFile)
			if rerr != nil {
				return rerr
			}
			return applyGovernedProjectsContract(ctx, cfg, r, raw, traefikIP)
		},
		RenovateConfig: func(projectsFile string) (string, error) {
			projs, perr := LoadAndValidateProjects(projectsFile)
			if perr != nil {
				return "", perr
			}
			return liveRenovateConfig(ctx, cfg, r, projs)
		},
		TrimNodes: func() error {
			if rc := RunTrimNodes(ctx, cfg, r, stdout, stderr); rc != 0 {
				return fmt.Errorf("trim-nodes a échoué (code %d)", rc)
			}
			return nil
		},
	}

	// Le contrat interne de RemoveDeclaredProject exige CONFIRM_MCA=1 dans l'environnement du processus.
	prevConfirm, hadConfirm := os.LookupEnv("CONFIRM_MCA")
	_ = os.Setenv("CONFIRM_MCA", "1")
	defer func() {
		if hadConfirm {
			_ = os.Setenv("CONFIRM_MCA", prevConfirm)
		} else {
			_ = os.Unsetenv("CONFIRM_MCA")
		}
	}()

	if err := projects.RemoveDeclaredProject(deps, name, stdout, stderr); err != nil {
		if ownerErrCode != 0 {
			return ownerErrCode
		}
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}
	return 0
}

// applyConfigMapData crée ou met à jour une ConfigMap via `kubectl apply -f -` en JSON propre.
func applyConfigMapData(ctx context.Context, cfg *Config, r Runner, ns, name string, data map[string]string) error {
	payload := struct {
		APIVersion string `json:"apiVersion"`
		Kind       string `json:"kind"`
		Metadata   struct {
			Name      string `json:"name"`
			Namespace string `json:"namespace"`
		} `json:"metadata"`
		Data map[string]string `json:"data"`
	}{
		APIVersion: "v1",
		Kind:       "ConfigMap",
		Data:       data,
	}
	payload.Metadata.Name = name
	payload.Metadata.Namespace = ns
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, serr, err := r.RunStdin(ctx, bytes.NewReader(raw), "kubectl", cfg.KubectlArgs("apply", "-f", "-")...)
	if err != nil {
		return fmt.Errorf("apply configmap %s/%s : %w (%s)", ns, name, err, strings.TrimSpace(serr))
	}
	return nil
}

// RunTrimNodes exécute `--trim-nodes` sur tous les nœuds du cluster via `kubectl debug` (C-113).
func RunTrimNodes(ctx context.Context, cfg *Config, r Runner, stdout, stderr io.Writer) int {
	if err := NormalizeContext(ctx, cfg, r); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}
	return TrimClusterNodes(ctx, cfg, r, stdout, stderr)
}

// TrimClusterNodes libère la place dans les VM du contexte déjà choisi.
func TrimClusterNodes(ctx context.Context, cfg *Config, r Runner, stdout, stderr io.Writer) int {
	out, serr, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("get", "nodes", "-o", "jsonpath={.items[*].metadata.name}")...)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : lecture des nœuds impossible : %v (%s)\n", err, strings.TrimSpace(serr))
		return 1
	}
	nodes := strings.Fields(out)
	if len(nodes) == 0 {
		_, _ = fmt.Fprintln(stderr, "Erreur : aucun nœud trouvé dans le cluster.")
		return 1
	}

	alpineImg := cfg.Images.Alpine
	if alpineImg == "" {
		alpineImg = "docker.io/library/alpine:3.19.1"
	}

	rc := 0
	_, _ = fmt.Fprintln(stdout, "==> Libération d'espace disque des nœuds (--trim-nodes)")
	path := containerDataDir(cfg)
	freeBefore := formatFreeSpace(macFreeSpace(ctx, r, path))
	type result struct {
		message string
		err     string
	}
	trimNode := func(node string) result {
		before := allocatedNodeBytes(ctx, r, path, node)
		dbgOut, dbgErr, derr := r.Run(ctx, "kubectl", cfg.KubectlArgs(
			"debug", "node/"+node, "-q", "--attach", "--profile=sysadmin",
			"--image="+alpineImg, "--image-pull-policy=IfNotPresent",
			"--", "sh", "-c", "sleep 2; fstrim -v /host",
		)...)
		if derr != nil {
			return result{err: fmt.Sprintf("  ✗ %s : échec fstrim (%s)\n", node, strings.TrimSpace(dbgErr))}
		}
		var evidence string
		for _, line := range strings.Split(dbgOut+"\n"+dbgErr, "\n") {
			if line = strings.TrimSpace(line); strings.HasPrefix(line, "/host:") && strings.Contains(line, "trimmed") {
				evidence = line
				break
			}
		}
		if evidence == "" {
			return result{err: fmt.Sprintf("  ✗ %s : fstrim terminé sans résultat confirmé\n", node)}
		}
		after := allocatedNodeBytes(ctx, r, path, node)
		used := usedNodeBytes(ctx, cfg, r, node)
		return result{message: fmt.Sprintf("  ✓ %s : alloué sur le Mac %d Go → %d Go (utilisé dans la VM : %d Go) — %s\n", node, before>>30, after>>30, used>>30, evidence)}
	}

	var pending sync.WaitGroup
	results := make([]result, len(nodes))
	seen := make(map[string]bool, len(nodes))
	for i, node := range nodes {
		if seen[node] {
			continue
		}
		seen[node] = true
		if cfg.Env["MCA_RESET_SEQUENTIAL"] == "1" {
			results[i] = trimNode(node)
			cleanupNodeDebuggerPods(ctx, cfg, r, node)
		} else {
			pending.Go(func() { results[i] = trimNode(node) })
		}
	}
	pending.Wait()
	if cfg.Env["MCA_RESET_SEQUENTIAL"] != "1" {
		// Node names can share a prefix. Clean up after every debugger has exited.
		for _, node := range nodes {
			if seen[node] {
				cleanupNodeDebuggerPods(ctx, cfg, r, node)
				delete(seen, node)
			}
		}
	}
	for _, item := range results {
		if item.err != "" {
			_, _ = io.WriteString(stderr, item.err)
			rc = 1
		} else {
			_, _ = io.WriteString(stdout, item.message)
		}
	}
	freeAfter := formatFreeSpace(macFreeSpace(ctx, r, path))
	_, _ = fmt.Fprintf(stdout, "  espace libre sur le Mac : %s → %s\n", freeBefore, freeAfter)
	if rc == 0 {
		cfg.summary.AddTested("disques des VM : espace libéré rendu au Mac (" + freeBefore + " → " + freeAfter + " libres)")
	} else {
		cfg.summary.AddFailed("--trim-nodes : fstrim en échec sur au moins un nœud")
	}
	printSnapshotHint(ctx, r, stderr)
	return rc
}

func printSnapshotHint(ctx context.Context, r Runner, stderr io.Writer) {
	raw, _, err := r.Run(ctx, "tmutil", "listlocalsnapshots", "/System/Volumes/Data")
	if err != nil {
		return
	}
	var dates []string
	for _, line := range strings.Fields(raw) {
		name, ok := strings.CutPrefix(line, "com.apple.TimeMachine.")
		date, local := strings.CutSuffix(name, ".local")
		if _, err := time.Parse("2006-01-02-150405", date); ok && local && err == nil {
			dates = append(dates, date)
		}
	}
	if len(dates) > 0 {
		_, _ = fmt.Fprintf(stderr, "  ⚠ %d instantané(s) Time Machine local(aux) peuvent retenir l'espace rendu (l'exclusion du dossier container ne les concerne pas : ils portent sur tout le volume). Si l'espace libre ne remonte pas : for d in %s; do sudo tmutil deletelocalsnapshots $d; done\n", len(dates), strings.Join(dates, " "))
	}
}

// cleanupNodeDebuggerPods supprime les pods éphémères `node-debugger-<node>-*` dans `default` et `kube-system`.
func cleanupNodeDebuggerPods(ctx context.Context, cfg *Config, r Runner, node string) {
	prefix := "node-debugger-" + node + "-"
	for _, ns := range []string{"default", "kube-system"} {
		podsRaw, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", ns, "get", "pods", "-o", "name")...)
		if err != nil || strings.TrimSpace(podsRaw) == "" {
			continue
		}
		for _, line := range strings.Split(podsRaw, "\n") {
			line = strings.TrimSpace(line)
			if strings.Contains(line, prefix) {
				_, _, _ = r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", ns, "delete", line, "--ignore-not-found")...)
			}
		}
	}
}

func applyGovernedProjectsContract(ctx context.Context, cfg *Config, r Runner, localRaw []byte, traefikIP string) error {
	return applyGovernedProjectsContractWithReload(ctx, cfg, r, localRaw, traefikIP, false)
}

func applyGovernedProjectsContractWithReload(ctx context.Context, cfg *Config, r Runner, localRaw []byte, traefikIP string, restart bool) error {
	addr := traefikIP
	if !isValidEndpoint(addr) {
		return fmt.Errorf("adresse de la passerelle illisible : contrat conservé")
	}
	ref := firstNonEmpty(cfg.InfraRevision, "main")
	endpoint := fmt.Sprintf("http://%s/api/v1/repos/%s/infra-gitops/raw/mca/services/files/projects.yaml?ref=%s", addr, url.PathEscape(cfg.AdminUser), url.QueryEscape(ref))
	published, _, err := r.Run(ctx, "curl", "-sS", "-f", "-m", "10", "-H", "Host: "+cfg.ForgejoHost, endpoint)
	if err != nil || strings.TrimSpace(published) == "" {
		return fmt.Errorf("contrat publié illisible : contrat conservé")
	}
	if _, err := ParseAndValidateProjects([]byte(published)); err != nil {
		return fmt.Errorf("contrat publié invalide : contrat conservé")
	}
	aligned := sha256.Sum256(localRaw) == sha256.Sum256([]byte(published))

	var state struct {
		Data struct {
			Reasons  string `json:"governance_derogations"`
			SelfHeal string `json:"governance_selfheal"`
		} `json:"data"`
	}
	stateRaw, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "get", "configmap", "mca-plateforme-etat", "--ignore-not-found", "-o", "json")...)
	if err != nil || (stateRaw != "" && json.Unmarshal([]byte(stateRaw), &state) != nil) {
		return fmt.Errorf("état de la dérogation de gouvernance illisible : contrat conservé")
	}
	reasons := strings.FieldsFunc(state.Data.Reasons, func(r rune) bool { return r == ',' })
	for i := range reasons {
		reasons[i] = strings.TrimSpace(reasons[i])
	}
	hasContract := slices.Contains(reasons, "contrat")
	originalSelfHeal := state.Data.SelfHeal
	if originalSelfHeal != "" && originalSelfHeal != "false" && originalSelfHeal != "true" {
		return fmt.Errorf("état initial de la réparation automatique illisible : contrat conservé")
	}

	run := func(action string, args ...string) error {
		if _, serr, err := r.Run(ctx, "kubectl", cfg.KubectlArgs(args...)...); err != nil {
			return fmt.Errorf("%s : %w (%s)", action, err, strings.TrimSpace(serr))
		}
		return nil
	}
	setSelfHeal := func(enabled bool) error {
		return run("réglage de la réparation automatique de la gouvernance", "-n", "argocd", "patch", "application", "mca-services", "--type", "merge", "-p",
			fmt.Sprintf(`{"spec":{"syncPolicy":{"automated":{"selfHeal":%t}}}}`, enabled))
	}
	setDerogation := func(patch string) error {
		return run("mise à jour de la dérogation de gouvernance", "-n", "mca-system", "patch", "configmap", "mca-plateforme-etat", "--type", "merge", "-p", patch)
	}
	if !aligned {
		if !hasContract {
			if len(reasons) == 0 {
				heal, _, readErr := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "argocd", "get", "application", "mca-services", "-o", "jsonpath={.spec.syncPolicy.automated.selfHeal}")...)
				heal = strings.TrimSpace(heal)
				if readErr != nil || (heal != "" && heal != "true" && heal != "false") {
					return fmt.Errorf("réparation automatique de la gouvernance illisible : contrat conservé")
				}
				originalSelfHeal = firstNonEmpty(heal, "true")
			}
			reasons = append(reasons, "contrat")
			if stateRaw == "" {
				if err := run("création de l’état de la dérogation", "-n", "mca-system", "create", "configmap", "mca-plateforme-etat", "--from-literal=governance_derogations=contrat", "--from-literal=governance_selfheal="+originalSelfHeal); err != nil {
					return err
				}
			} else if err := setDerogation(fmt.Sprintf(`{"data":{"governance_selfheal":%q,"governance_derogations":%q}}`, originalSelfHeal, strings.Join(reasons, ","))); err != nil {
				return err
			}
		}
		if err := setSelfHeal(false); err != nil {
			return err
		}
	}

	live, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "get", "configmap", "mca-projects", "--ignore-not-found", "-o", "jsonpath={.data.projects\\.yaml}")...)
	if err != nil {
		return fmt.Errorf("contrat en service illisible : %w", err)
	}
	if strings.TrimRight(live, "\n") != strings.TrimRight(string(localRaw), "\n") {
		if err := applyConfigMapData(ctx, cfg, r, "mca-system", "mca-projects", map[string]string{"projects.yaml": string(localRaw)}); err != nil {
			return err
		}
		if restart {
			if err := run("redémarrage du contrôleur", "-n", "mca-system", "rollout", "restart", "deployment/mca-controller"); err != nil {
				return err
			}
		}
	}
	if !aligned || !hasContract {
		return nil
	}
	remaining := slices.DeleteFunc(reasons, func(reason string) bool { return reason == "contrat" })
	if len(remaining) > 0 {
		return setDerogation(fmt.Sprintf(`{"data":{"governance_derogations":%q}}`, strings.Join(remaining, ",")))
	}
	if err := setSelfHeal(originalSelfHeal != "false"); err != nil {
		return err
	}
	if err := run("rafraîchissement de la gouvernance", "-n", "argocd", "annotate", "application", "mca-services", "argocd.argoproj.io/refresh=hard", "--overwrite"); err != nil {
		return err
	}
	// Conserver le motif et la valeur d'origine jusqu'au rafraîchissement réussi permet de reprendre la levée.
	return setDerogation(`{"data":{"governance_derogations":null,"governance_selfheal":null}}`)
}

// RunReload loads and publishes the controller image.
func RunReload(ctx context.Context, cfg *Config, r Runner, stdout, stderr io.Writer) int {
	return RunReloadRole(ctx, cfg, r, "controller", stdout, stderr)
}

// RunReloadRole verifies the archive, loads the image, and publishes it through a checked PR.
func RunReloadRole(ctx context.Context, cfg *Config, r Runner, role string, stdout, stderr io.Writer) int {
	if err := NormalizeContext(ctx, cfg, r); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}
	// A targeted rebuild may have changed versions.lock since LoadConfig.
	if err := cfg.LoadLocalImageRefs(); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}
	key := ReloadImageKey(role)
	image := map[string]string{
		"controller": cfg.Images.Controller, "ciTools": cfg.Images.CITools,
		"repairNode": cfg.Images.RepairNode, "uiRunner": cfg.Images.UIRunner,
		"renovate": cfg.Images.Renovate, "restore": cfg.Images.Restore,
	}[key]
	if image == "" {
		_, _ = fmt.Fprintf(stderr, "Erreur : image du rôle %q introuvable dans versions.lock.\n", role)
		return 1
	}

	_, _ = fmt.Fprintf(stdout, "==> Rechargement de l'image %s : %s\n", role, image)
	tarPath, marker, err := reloadArchive(cfg, image)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}
	if cfg.Platform == PlatformMacOSKiac {
		if _, _, err := r.Run(ctx, "container", "image", "inspect", image); err != nil {
			if _, _, err := r.Run(ctx, "container", "image", "load", "--input", tarPath); err != nil {
				_, _ = fmt.Fprintf(stderr, "Erreur : import %s : %v\n", image, err)
				return 1
			}
			if _, _, err := r.Run(ctx, "container", "image", "inspect", image); err != nil {
				_, _ = fmt.Fprintf(stderr, "Erreur : image %s absente du magasin.\n", image)
				return 1
			}
		}
		_, _, err = r.Run(ctx, "kiac", "load", "image", image, "--name", cfg.ClusterName)
	} else {
		_, _, err = r.Run(ctx, "k3s", "ctr", "images", "import", tarPath)
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : injection de %s : %v\n", image, err)
		return 1
	}
	if cfg.Platform == PlatformMacOSKiac {
		if err := refreshExistingImageLoadMarker(ctx, cfg, r, marker); err != nil {
			_, _ = fmt.Fprintln(stderr, err)
			return 1
		}
	}
	pr, err := PublishInfraPR(ctx, cfg, r, "Update "+role+" image", func(repo string) error {
		path := filepath.Join(repo, publishedImagesPath)
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s doit être un fichier ordinaire", publishedImagesPath)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		data, err := updatePublishedImage(raw, key, image)
		if err != nil {
			return err
		}
		if bytes.Equal(raw, data) {
			return errInfraAlreadyCurrent
		}
		return os.WriteFile(path, data, info.Mode().Perm())
	})
	if err != nil && !errors.Is(err, errInfraAlreadyCurrent) {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}
	if pr > 0 {
		_, _ = fmt.Fprintf(stdout, "  ✓ Image %s publiée par la PR infra-gitops %d\n", image, pr)
	} else {
		_, _ = fmt.Fprintf(stdout, "  ✓ Image %s déjà publiée\n", image)
	}
	return 0
}

const renovatePreflightMaxMi = 3584

var memMiRe = regexp.MustCompile(`^([0-9]+(?:\.[0-9]+)?)(Ki|Mi|Gi|K|M|G)?$`)

func parseMemoryMi(s string) int {
	m := memMiRe.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return 0
	}
	n, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0
	}
	switch m[2] {
	case "Gi":
		n *= 1024
	case "Ki":
		n /= 1024
	}
	return int(n)
}

type k8sJobStatus struct {
	Metadata struct {
		UID string `json:"uid"`
	} `json:"metadata"`
	Status struct {
		Active     int `json:"active"`
		Succeeded  int `json:"succeeded"`
		Failed     int `json:"failed"`
		Conditions []struct {
			Type   string `json:"type"`
			Status string `json:"status"`
		} `json:"conditions"`
	} `json:"status"`
}

type k8sPodList struct {
	Items []struct {
		Metadata struct {
			Name            string `json:"name"`
			OwnerReferences []struct {
				UID        string `json:"uid"`
				Controller bool   `json:"controller"`
			} `json:"ownerReferences"`
		} `json:"metadata"`
		Spec struct {
			NodeName string `json:"nodeName"`
		} `json:"spec"`
		Status struct {
			Phase      string `json:"phase"`
			Conditions []struct {
				Type    string `json:"type"`
				Status  string `json:"status"`
				Reason  string `json:"reason"`
				Message string `json:"message"`
			} `json:"conditions"`
			ContainerStatuses []struct {
				State struct {
					Terminated *struct {
						ExitCode int    `json:"exitCode"`
						Reason   string `json:"reason"`
					} `json:"terminated"`
				} `json:"state"`
			} `json:"containerStatuses"`
		} `json:"status"`
	} `json:"items"`
}

// RunRenovatePreflight exécute `--renovate-preflight` (C-113) :
// crée ConfigMap candidate + Job `renovate-preflight` (`RENOVATE_DRY_RUN=full`), mesure le pic mémoire,
// vérifie `ownerReferences.uid == JOB_UID` + exit 0 + pic sous le seuil configuré, nettoie TOUJOURS,
// et ne promeut `renovate-config` qu'en cas de GO.
func RunRenovatePreflight(ctx context.Context, cfg *Config, r Runner, stdout, stderr io.Writer) int {
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, 1700*time.Second)
	defer cancel()
	limit := envInt(cfg.Env, "RENOVATE_PREFLIGHT_MAX_MI", renovatePreflightMaxMi)
	node := "?"
	fail := func(reason string) int {
		msg := fmt.Sprintf("Renovate : essai à blanc en échec en %d s sur %s (%s) ; configuration actuelle conservée", int(time.Since(start).Seconds()), node, reason)
		cfg.summary.AddFailed(msg)
		_, _ = fmt.Fprintln(stdout, "  ✗", msg)
		return 1
	}
	if err := NormalizeContext(ctx, cfg, r); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}
	projects, err := loadProjectsForRun(ctx, cfg, r)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : lecture des projets : %v\n", err)
		return 1
	}
	candidateJSON, err := renderRenovateConfig(ctx, cfg, r, projects)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : génération de la configuration Renovate : %v\n", err)
		return 1
	}

	cleaned := false
	cleanup := func() {
		if cleaned {
			return
		}
		cleanCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer stop()
		_, _, _ = r.Run(cleanCtx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "delete", "job", "renovate-preflight", "--ignore-not-found")...)
		_, _, _ = r.Run(cleanCtx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "delete", "configmap", "renovate-config-candidate", "--ignore-not-found")...)
		cleaned = true
	}
	defer cleanup()
	if _, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "delete", "job", "renovate-preflight", "--ignore-not-found")...); err != nil {
		return fail("suppression de l’ancien Job : " + err.Error())
	}
	printLogs := func() {
		if logs, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "logs", "job/renovate-preflight", "--tail=15")...); err == nil && logs != "" {
			_, _ = fmt.Fprintln(stderr, strings.TrimSpace(logs))
		}
	}
	_, _ = fmt.Fprintln(stdout, "==> Essai à blanc Renovate (--renovate-preflight)")
	if err := applyConfigMapData(ctx, cfg, r, "mca-system", "renovate-config-candidate", map[string]string{
		"config.json": candidateJSON,
	}); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : création de renovate-config-candidate : %v\n", err)
		return 1
	}

	jobSpec, err := preflightJob(ctx, cfg, r)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}
	if _, serr, err := r.RunStdin(ctx, bytes.NewReader(jobSpec), "kubectl", cfg.KubectlArgs("apply", "-f", "-")...); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : création du Job renovate-preflight : %v (%s)\n", err, strings.TrimSpace(serr))
		return 1
	}

	peakMi := 0
	jobUID := ""
	completed := false
	failed := false
	unschedReason := ""

	interval, _ := pollStepConfig(cfg, 10*time.Second)
	for i := 0; i < 170; i++ {
		rawJob, _, jerr := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "get", "job", "renovate-preflight", "-o", "json")...)
		var js k8sJobStatus
		if jerr != nil || json.Unmarshal([]byte(rawJob), &js) != nil {
			return fail("Job renovate-preflight illisible")
		}
		if js.Metadata.UID == "" || (jobUID != "" && jobUID != js.Metadata.UID) {
			_, _ = fmt.Fprintln(stderr, "Erreur : identité du Job renovate-preflight perdue.")
			return 1
		}
		jobUID = js.Metadata.UID
		for _, c := range js.Status.Conditions {
			if c.Type == "Complete" && c.Status == "True" && js.Status.Succeeded > 0 {
				completed = true
			}
			if c.Type == "Failed" && c.Status == "True" {
				failed = true
			}
		}
		if js.Status.Failed > 0 {
			failed = true
		}

		if completed || failed {
			break
		}

		// Mesure mémoire par `kubectl top pod`
		if topOut, _, terr := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "top", "pod", "-l", "job-name=renovate-preflight", "--no-headers")...); terr == nil {
			for _, line := range strings.Split(strings.TrimSpace(topOut), "\n") {
				fields := strings.Fields(line)
				if len(fields) >= 3 {
					mi := parseMemoryMi(fields[2])
					if mi > peakMi {
						peakMi = mi
					}
				}
			}
		}

		// Détection Unschedulable
		if rawPods, _, perr := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "get", "pods", "-l", "job-name=renovate-preflight", "-o", "json")...); perr == nil {
			var pl k8sPodList
			if json.Unmarshal([]byte(rawPods), &pl) == nil {
				for _, p := range pl.Items {
					if !podOwnedByJob(p.Metadata.OwnerReferences, jobUID) {
						continue
					}
					if p.Spec.NodeName != "" {
						node = p.Spec.NodeName
					}
					if i+1 < 12 || p.Status.Phase != "Pending" {
						continue
					}
					unschedReason = "Pending"
					for _, c := range p.Status.Conditions {
						if c.Type == "PodScheduled" && c.Status == "False" && c.Reason == "Unschedulable" {
							unschedReason = c.Message
							if unschedReason == "" {
								unschedReason = "Unschedulable"
							}
						}
					}
				}
			}
		}

		if unschedReason != "" {
			if unschedReason == "Pending" {
				event, _, _ := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "get", "events", "--field-selector", "reason=FailedScheduling", "-o", "jsonpath={.items[-1].message}")...)
				if text := []rune(strings.TrimSpace(event)); len(text) > 0 {
					unschedReason = string(text[:min(200, len(text))])
				}
			}
			break
		}
		select {
		case <-ctx.Done():
			return 1
		case <-time.After(interval):
		}
	}

	// Vérification anti-stale-pod : un pod appartenant à `jobUID` (ownerReferences.uid == jobUID && controller == true)
	// doit avoir terminé avec exitCode == 0 et sans OOMKilled.
	podOK := true
	owned := 0
	rawPods, _, perr := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "get", "pods", "-l", "job-name=renovate-preflight", "-o", "json")...)
	var pods k8sPodList
	if perr == nil && json.Unmarshal([]byte(rawPods), &pods) == nil {
		for _, p := range pods.Items {
			if !podOwnedByJob(p.Metadata.OwnerReferences, jobUID) {
				continue
			}
			owned++
			if owned == 1 && p.Spec.NodeName != "" {
				node = p.Spec.NodeName
			}
			if p.Status.Phase != "Succeeded" || len(p.Status.ContainerStatuses) == 0 {
				podOK = false
			}
			for _, cs := range p.Status.ContainerStatuses {
				if cs.State.Terminated == nil || cs.State.Terminated.ExitCode != 0 {
					podOK = false
				}
			}
		}
	}
	if failed || !completed {
		printLogs()
		if unschedReason != "" {
			return fail(fmt.Sprintf("le Pod n'a pas pu être planifié en 2 min (%s) : la mémoire demandée dépasse celle du nœud où est lié le volume de cache ?", unschedReason))
		}
		return fail(fmt.Sprintf("Job renovate-preflight non terminé avec succès (completed=%v failed=%v)", completed, failed))
	}

	if !podOK || owned == 0 {
		printLogs()
		return fail(fmt.Sprintf("aucun pod Succeeded rattaché au Job UID %s", jobUID))
	}
	if peakMi >= limit {
		return fail(fmt.Sprintf("pic mémoire %d Mi >= seuil %d Mi", peakMi, limit))
	}
	cleanup()
	liveJSON, err := liveRenovateConfig(ctx, cfg, r, projects)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : configuration active de Renovate : %v\n", err)
		return 1
	}
	if err := applyConfigMapData(ctx, cfg, r, "mca-system", "renovate-config", map[string]string{
		"config.json": liveJSON,
	}); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : promotion de renovate-config : %v\n", err)
		return 1
	}
	memory := "pic mémoire non mesuré (metrics-server indisponible), code de sortie 0"
	if peakMi > 0 {
		memory = fmt.Sprintf("pic mémoire %d Mi < %d Mi", peakMi, limit)
	}
	msg := fmt.Sprintf("Renovate : essai à blanc réussi en %d s sur %s (%s) ; configuration activée (les ressources du CronJob sont celles de la gouvernance)", int(time.Since(start).Seconds()), node, memory)
	cfg.summary.AddTested(msg)
	_, _ = fmt.Fprintln(stdout, "  ✓", msg)
	return 0
}

func podOwnedByJob(refs []struct {
	UID        string `json:"uid"`
	Controller bool   `json:"controller"`
}, jobUID string) bool {
	if jobUID == "" {
		return false
	}
	for _, ref := range refs {
		if ref.UID == jobUID && ref.Controller {
			return true
		}
	}
	return false
}

func terminalAnswer(stdin io.Reader, stderr io.Writer, prompt string) string {
	f, ok := stdin.(*os.File)
	if !ok || f == nil || !term.IsTerminal(int(f.Fd())) {
		return ""
	}
	_, _ = fmt.Fprint(stderr, prompt)
	line, _ := bufio.NewReader(f).ReadString('\n')
	return strings.TrimRight(line, "\r\n")
}

func runReinstallInfraRepo(ctx context.Context, cfg *Config, processEnv map[string]string, r Runner, stdin io.Reader, stdout, stderr io.Writer) int {
	if rc := checkLocalOwnerOnly(cfg, stderr); rc != 0 {
		return rc
	}
	answer := processEnv["CONFIRM_REINSTALL_INFRA"]
	if answer == "" {
		answer = terminalAnswer(stdin, stderr, fmt.Sprintf("Outil de développement : efface l'historique du dépôt d'infra de cette plateforme.\nPour confirmer, tapez le nom du cluster (%s) : ", cfg.ClusterName))
	}
	if answer != cfg.ClusterName || answer == "" {
		_, _ = fmt.Fprintf(stderr, "recréation refusée : définissez CONFIRM_REINSTALL_INFRA=%s (outil de développement : efface l'historique du dépôt d'infra de cette plateforme). Rien n'a été fait.\n", cfg.ClusterName)
		return 1
	}
	if rc := CheckOwner(ctx, cfg, r, "mutate", stderr); rc != 0 {
		return rc
	}

	if err := ensureDay0Running(ctx, cfg, r, ModeReinstall, stdin, stdout, stderr); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}
	if err := prepareReinstall(ctx, cfg, r, stdout); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}

	workDir, err := os.MkdirTemp("", "mca-reinstall-infra-*")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : dossier temporaire impossible : %v\n", err)
		return 1
	}
	defer func() { _ = os.RemoveAll(workDir) }()

	nodeSubnet := detectNodeSubnet(ctx, cfg, r)
	if err := publishInfraGitOpsRepo(ctx, cfg, r, workDir, nodeSubnet, true, stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : recréation du dépôt d'infra en échec : %v\n", err)
		return 1
	}
	if err := waitReinstalledController(ctx, cfg, r, stdout); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	cfg.summary.AddTested("contrôleur : pod = dépôt")
	cfg.summary.AddConfigured("dépôt d’infra recréé et protégé")
	reapplyPause(ctx, cfg, r, stdout, stderr)
	rep, err := collectInfraSync(ctx, cfg, r)
	if err != nil || rep.Verdict != "À JOUR" {
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur : synchronisation Argo CD illisible : %v\n", err)
		} else {
			_, _ = fmt.Fprintf(stderr, "Erreur : infrastructure GitOps %s : %s\n", rep.Verdict, strings.Join(rep.Issues, " ; "))
		}
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "  ✓ Dépôt d'infra %s/infra-gitops recréé et réconcilié.\n", cfg.AdminUser)
	return 0
}
