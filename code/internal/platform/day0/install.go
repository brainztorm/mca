package day0

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

type branchProtectionRule struct {
	BranchName               string   `json:"branch_name"`
	RuleName                 string   `json:"rule_name"`
	EnablePush               bool     `json:"enable_push"`
	EnablePushWhitelist      bool     `json:"enable_push_whitelist"`
	PushWhitelistUsernames   []string `json:"push_whitelist_usernames,omitempty"`
	EnableMergeWhitelist     bool     `json:"enable_merge_whitelist"`
	MergeWhitelistUsernames  []string `json:"merge_whitelist_usernames,omitempty"`
	RequiredApprovals        int      `json:"required_approvals"`
	EnableStatusCheck        bool     `json:"enable_status_check"`
	StatusCheckContexts      []string `json:"status_check_contexts,omitempty"`
	BlockOnOutdatedBranch    bool     `json:"block_on_outdated_branch"`
	ApplyToAdmins            bool     `json:"apply_to_admins"`
	BlockOnOfficialReview    bool     `json:"block_on_official_review_requests,omitempty"`
	EnableApprovalsWhitelist bool     `json:"enable_approvals_whitelist,omitempty"`
}

type forgejoCreateRepoReq struct {
	Name          string `json:"name"`
	Description   string `json:"description,omitempty"`
	Private       bool   `json:"private"`
	AutoInit      bool   `json:"auto_init"`
	DefaultBranch string `json:"default_branch"`
}

type forgejoRepoResp struct {
	ID       int    `json:"id"`
	FullName string `json:"full_name"`
	Private  *bool  `json:"private"`
}

type woodpeckerSecretReq struct {
	Name   string   `json:"name"`
	Value  string   `json:"value"`
	Events []string `json:"events"`
	Images []string `json:"images"`
}

type k8sPodPhase struct {
	Status struct {
		Phase             string `json:"phase"`
		ContainerStatuses []struct {
			State struct {
				Waiting *struct {
					Message string `json:"message"`
				} `json:"waiting"`
				Terminated *struct {
					ExitCode int    `json:"exitCode"`
					Reason   string `json:"reason"`
				} `json:"terminated"`
			} `json:"state"`
		} `json:"containerStatuses"`
	} `json:"status"`
}

type sonarStatusResp struct {
	Status string `json:"status"`
}

type sonarValidateResp struct {
	Valid bool `json:"valid"`
}

type sonarTokenResp struct {
	Token string `json:"token"`
}

// ensureCluster crée ou reprend le cluster cible avant déploiement (C-112).
func ensureCluster(ctx context.Context, cfg *Config, r Runner, stdout, stderr io.Writer) (bool, error) {
	if cfg.Platform == PlatformLinuxK3s {
		if !HasContext(ctx, cfg, r) {
			return false, fmt.Errorf("contexte %s introuvable sur linux-k3s", cfg.KubeContext)
		}
		if err := NormalizeContext(ctx, cfg, r); err != nil {
			return false, err
		}
		return false, nil
	}

	// macOS/kiac : vérifier que le service container tourne.
	if _, _, err := r.Run(ctx, "container", "system", "status"); err != nil {
		if _, serr, serr2 := r.Run(ctx, "container", "system", "start"); serr2 != nil {
			return false, fmt.Errorf("démarrage container impossible : %w (%s)", serr2, strings.TrimSpace(serr))
		}
	}

	out, _, _ := r.Run(ctx, "kiac", "get", "clusters")
	existing := false
	for _, c := range parseKiacClusters(out) {
		if c.Name == cfg.ClusterName {
			existing = true
			break
		}
	}

	if existing && cfg.RecreateCluster {
		if cfg.ConfirmRecreate != cfg.ClusterName {
			return false, fmt.Errorf("RECREATE_CLUSTER=1 exige CONFIRM_RECREATE=%s", cfg.ClusterName)
		}
		_, _ = fmt.Fprintf(stdout, "==> Suppression du cluster existant %s (RECREATE_CLUSTER=1)\n", cfg.ClusterName)
		if _, serr, err := r.Run(ctx, "kiac", "delete", "cluster", "--name", cfg.ClusterName); err != nil {
			return false, fmt.Errorf("kiac delete cluster : %w (%s)", err, strings.TrimSpace(serr))
		}
		ForgetContext(ctx, cfg, r)
		existing = false
	}

	created := false
	if !existing {
		_, _ = fmt.Fprintf(stdout, "==> Création du cluster kiac %s\n", cfg.ClusterName)
		createArgs := []string{
			"create", "cluster",
			"--name", cfg.ClusterName,
			"--distro", "k3s",
			"--workers", "1",
			"--gateway",
			"--memory", "16G",
			"--cp-memory", "4G",
			"--cpus", "8",
		}
		if _, serr, err := r.Run(ctx, "kiac", createArgs...); err != nil {
			return false, fmt.Errorf("kiac create cluster %s : %w (%s)", cfg.ClusterName, err, strings.TrimSpace(serr))
		}
		created = true
	} else if !HasContext(ctx, cfg, r) {
		_, _, _ = r.Run(ctx, "kiac", "resume", "cluster", "--name", cfg.ClusterName)
	}

	if err := NormalizeContext(ctx, cfg, r); err != nil {
		_, _ = fmt.Fprintf(stderr, "  ! avertissement normalisation contexte : %v\n", err)
	}
	if !HasContext(ctx, cfg, r) {
		return created, fmt.Errorf("contexte %s introuvable après création/reprise du cluster", cfg.KubeContext)
	}
	return created, nil
}

// parseManifestImages lit images.txt et retourne la liste ordonnée des références d'images et leurs archives éventuelles.
func parseManifestImages(imagesDir, manifestPath string) ([]string, map[string]string, error) {
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, map[string]string{}, nil
		}
		return nil, nil, err
	}
	var refs []string
	tars := map[string]string{}
	seen := map[string]bool{}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		ref := ""
		tarName := ""
		if strings.HasSuffix(fields[0], ".tar") && len(fields) >= 2 {
			tarName = fields[0]
			ref = fields[1]
		} else {
			ref = fields[0]
			for _, f := range fields[1:] {
				if strings.HasSuffix(f, ".tar") {
					tarName = f
					break
				}
			}
		}
		if ref == "" || seen[ref] {
			continue
		}
		seen[ref] = true
		refs = append(refs, ref)
		if tarName != "" {
			full := filepath.Join(imagesDir, tarName)
			if _, serr := os.Stat(full); serr == nil {
				tars[ref] = full
			}
		}
	}
	return refs, tars, nil
}

func runtimeOfflineImages(refs []string) []string {
	var runtime []string
	for _, ref := range refs {
		switch {
		case strings.HasPrefix(ref, "ghcr.io/renovatebot/renovate:"), strings.HasPrefix(ref, "docker.io/library/python:"),
			strings.HasPrefix(ref, "mcr.microsoft.com/playwright:"):
			continue
		}
		runtime = append(runtime, ref)
	}
	return runtime
}

func injectOfflineImages(ctx context.Context, cfg *Config, r Runner, clusterCreated bool, stdout io.Writer, storeReady bool) (int, error) {
	if cfg.Platform != PlatformMacOSKiac {
		return 0, nil
	}
	rawManifest, err := os.ReadFile(cfg.Manifest)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	sum := sha256.Sum256(rawManifest)
	shortHash := hex.EncodeToString(sum[:])[:16]

	refs, tars, err := parseManifestImages(cfg.ImagesDir, cfg.Manifest)
	if err != nil || len(refs) == 0 {
		return 0, err
	}
	if !storeReady {
		if err := prepareOfflineStore(ctx, cfg, r, refs, tars); err != nil {
			return 0, err
		}
	}
	local, err := alignCachedLocalStore(ctx, cfg, r)
	if err != nil {
		return 0, err
	}

	if !clusterCreated && !cfg.ForceImageLoad {
		cur, _, kerr := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "kube-system", "get", "configmap", "mca-image-load", "-o", "jsonpath={.data.manifest}")...)
		if kerr == nil && strings.TrimSpace(cur) == shortHash {
			if err := alignLocalNodes(ctx, cfg, r, local, stdout); err != nil {
				return 0, err
			}
			_, _ = fmt.Fprintf(stdout, "  ✔ Images déjà injectées pour ce manifeste (%s).\n", shortHash)
			return 0, nil
		}
	}

	refs = runtimeOfflineImages(refs)

	_, _ = fmt.Fprintf(stdout, "==> Injection de %d images hors ligne dans les nœuds (%s)\n", len(refs), cfg.ClusterName)
	args := append([]string{"load", "image"}, refs...)
	args = append(args, "--name", cfg.ClusterName)
	if _, serr, err := r.Run(ctx, "kiac", args...); err != nil {
		return 0, fmt.Errorf("kiac load image : %w (%s)", err, strings.TrimSpace(serr))
	}
	_ = applyConfigMapData(ctx, cfg, r, "kube-system", "mca-image-load", map[string]string{
		"manifest": shortHash,
	})
	return len(refs), nil
}

// ensureNamespaces crée les namespaces cœur et de production de la plateforme.
func ensureNamespaces(ctx context.Context, cfg *Config, r Runner, projects []Project) error {
	seen := map[string]bool{}
	names := []string{"forgejo", "woodpecker", "argocd", "sonarqube", "mca-system", "mca-ci", "mca-workers"}
	for _, p := range projects {
		ns := p.GitOps.ProductionNamespace
		if ns == "" {
			ns = p.Name + "-prod"
		}
		names = append(names, ns)
	}
	var docs []string
	for _, ns := range names {
		if ns == "" || seen[ns] {
			continue
		}
		seen[ns] = true
		docs = append(docs, fmt.Sprintf("apiVersion: v1\nkind: Namespace\nmetadata:\n  name: %s\n", ns))
	}
	_, serr, err := r.RunStdin(ctx, strings.NewReader(strings.Join(docs, "---\n")), "kubectl", cfg.KubectlArgs("apply", "-f", "-")...)
	if err != nil {
		return fmt.Errorf("création des namespaces : %w (%s)", err, strings.TrimSpace(serr))
	}
	return nil
}

func forgejoGitURL(cfg *Config, owner, repoName string) string {
	return fmt.Sprintf("http://%s/%s/%s.git", cfg.ForgejoHost, owner, repoName)
}

func setBranchProtection(ctx context.Context, cfg *Config, r Runner, fullRepo string, rule branchProtectionRule) error {
	raw, err := json.Marshal(rule)
	if err != nil {
		return err
	}
	code, _ := forgejoAPI(ctx, cfg, r, "GET", "/repos/"+fullRepo+"/branch_protections/"+rule.BranchName, "")
	if code == 200 {
		code, _ = forgejoAPI(ctx, cfg, r, "PATCH", "/repos/"+fullRepo+"/branch_protections/"+rule.BranchName, string(raw))
	} else {
		code, _ = forgejoAPI(ctx, cfg, r, "POST", "/repos/"+fullRepo+"/branch_protections", string(raw))
	}
	if code != 200 && code != 201 {
		return fmt.Errorf("protection de branche %s/%s : HTTP %d", fullRepo, rule.BranchName, code)
	}
	return nil
}

func deleteBranchProtectionIfExists(ctx context.Context, cfg *Config, r Runner, fullRepo, branch string) {
	_, _ = forgejoAPI(ctx, cfg, r, "DELETE", "/repos/"+fullRepo+"/branch_protections/"+branch, "")
}

// ensureForgejoRepoAndPush crée le dépôt dans Forgejo s'il manque et pousse le contenu de srcDir sur main.
func ensureForgejoRepoAndPush(ctx context.Context, cfg *Config, r Runner, owner, repoName, srcDir, commitMsg string, forcePush bool) error {
	return ensureForgejoRepoAndPushWithMeta(ctx, cfg, r, owner, repoName, "", srcDir, commitMsg, "", forcePush)
}

func ensureForgejoRepoAndPushWithMeta(ctx context.Context, cfg *Config, r Runner, owner, repoName, description, srcDir, commitMsg, commitTrailer string, forcePush bool) error {
	full := owner + "/" + repoName
	code, _ := forgejoAPI(ctx, cfg, r, "GET", "/repos/"+full, "")
	if code != 200 && code != 404 {
		return fmt.Errorf("lecture du dépôt %s : HTTP %d", full, code)
	}
	if code == 404 {
		reqBody, _ := json.Marshal(forgejoCreateRepoReq{
			Name:          repoName,
			Description:   description,
			Private:       false,
			AutoInit:      false,
			DefaultBranch: "main",
		})
		ccode, cbody := forgejoAPI(ctx, cfg, r, "POST", "/user/repos", string(reqBody))
		if ccode != 200 && ccode != 201 && ccode != 409 && ccode != 422 {
			return fmt.Errorf("création dépôt Forgejo %s : HTTP %d (%s)", full, ccode, strings.TrimSpace(cbody))
		}
	}
	if !forcePush {
		exists, err := forgejoMainExists(ctx, cfg, r, "/repos/"+full)
		if err != nil || exists {
			return err
		}
	}
	return pushForgejoRepoWithTrailer(ctx, cfg, r, owner, repoName, srcDir, commitMsg, commitTrailer, forcePush)
}

func forgejoMainExists(ctx context.Context, cfg *Config, r Runner, repoPath string) (bool, error) {
	code, _ := forgejoAPI(ctx, cfg, r, "GET", repoPath+"/branches/main", "")
	switch code {
	case 200:
		return true, nil
	case 404:
		return false, nil
	default:
		return false, fmt.Errorf("lecture de main dans %s : HTTP %d", repoPath, code)
	}
}

func pushForgejoRepo(ctx context.Context, cfg *Config, r Runner, owner, repoName, srcDir, commitMsg string, forcePush bool) error {
	return pushForgejoRepoWithTrailer(ctx, cfg, r, owner, repoName, srcDir, commitMsg, "", forcePush)
}

func pushForgejoRepoWithTrailer(ctx context.Context, cfg *Config, r Runner, owner, repoName, srcDir, commitMsg, commitTrailer string, forcePush bool) error {
	// Si le dépôt existait déjà et a une protection de branche, on la retire temporairement pour le push initial/reinstall.
	if forcePush {
		deleteBranchProtectionIfExists(ctx, cfg, r, owner+"/"+repoName, "main")
	}

	// Copie propre dans un sous-dossier temporaire pour git init / commit / push sans modifier srcDir.
	gitDir, err := os.MkdirTemp("", "mca-git-push-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(gitDir) }()
	if err := copyDirTree(srcDir, gitDir); err != nil {
		return err
	}
	_ = os.RemoveAll(filepath.Join(gitDir, ".git"))

	runGit := func(operation string, args ...string) error {
		if operation == "push" {
			return runForgejoGit(ctx, cfg, r, gitDir, operation, args...)
		}
		fullArgs := []string{"-C", gitDir, operation}
		_, _, err := r.Run(ctx, "git", append(fullArgs, args...)...)
		if err != nil {
			return privateCommandFailure("git "+operation, err)
		}
		return nil
	}
	if err := runGit("init", "-b", "main"); err != nil {
		return err
	}
	if err := runGit("config", "user.name", cfg.AdminUser); err != nil {
		return err
	}
	if err := runGit("config", "user.email", cfg.AdminEmail); err != nil {
		return err
	}
	if err := runGit("add", "-A"); err != nil {
		return err
	}
	commitArgs := []string{"-m", commitMsg}
	if commitTrailer != "" {
		commitArgs = append(commitArgs, "-m", commitTrailer)
	}
	if err := runGit("commit", commitArgs...); err != nil {
		return err
	}
	remoteURL := forgejoGitURL(cfg, owner, repoName)
	if err := runGit("remote", "add", "origin", remoteURL); err != nil {
		return err
	}
	var pushArgs []string
	if forcePush {
		pushArgs = append(pushArgs, "--force")
	}
	pushArgs = append(pushArgs, "-u", "origin", "main")
	if err := runGit("push", pushArgs...); err != nil {
		return err
	}
	return nil
}

func registrationToken(ctx context.Context, cfg *Config, r Runner) string {
	token, err := readWoodpeckerToken(cfg)
	if err != nil || token == "" {
		return ""
	}
	code, body := woodpeckerAPI(ctx, cfg, r, token, "GET", "/user", "")
	var user struct {
		Login string `json:"login"`
	}
	if code != 200 || json.Unmarshal([]byte(body), &user) != nil || user.Login == "" || (cfg.Env["GITOPS_MANAGED"] == "1" && user.Login != cfg.AdminUser) {
		return ""
	}
	return token
}

func removeInfraRepository(ctx context.Context, cfg *Config, r Runner, full string, stdout io.Writer) error {
	if token := registrationToken(ctx, cfg, r); token != "" {
		code, body := woodpeckerAPI(ctx, cfg, r, token, "GET", "/repos/lookup/"+full, "")
		if code == 200 {
			var old woodpeckerRepoResp
			if json.Unmarshal([]byte(body), &old) != nil || old.ID <= 0 {
				return fmt.Errorf("identité Woodpecker de %s illisible", full)
			}
			code, _ = woodpeckerAPI(ctx, cfg, r, token, "DELETE", fmt.Sprintf("/repos/%d?remove=true", old.ID), "")
			if code != 200 {
				return fmt.Errorf("suppression de l'ancien enregistrement Woodpecker de %s : HTTP %d", full, code)
			}
			_, _ = fmt.Fprintf(stdout, "  ✓ ancien enregistrement Woodpecker de %s retiré avant la recréation\n", full)
		}
	}
	code, _ := forgejoAPI(ctx, cfg, r, "DELETE", "/repos/"+full, "")
	if code != 204 && code != 404 {
		return fmt.Errorf("suppression du dépôt %s : HTTP %d", full, code)
	}
	return nil
}

// publishInfraGitOpsRepo rend et publie `ci-admin/infra-gitops`, pose sa protection de branche et réconcilie Argo CD.
func publishInfraGitOpsRepo(ctx context.Context, cfg *Config, r Runner, workDir, nodeSubnet string, forceRecreate bool, stdout io.Writer) error {
	govTreeDir := filepath.Join(workDir, "infra-gitops")
	if err := RenderGovernanceTree(cfg, govTreeDir, nodeSubnet); err != nil {
		return fmt.Errorf("rendu gouvernance : %w", err)
	}
	full := cfg.AdminUser + "/infra-gitops"
	if forceRecreate {
		if err := removeInfraRepository(ctx, cfg, r, full, stdout); err != nil {
			return err
		}
	}
	mcaFullOut, _, _ := r.Run(ctx, "git", "-C", cfg.RootDir, "rev-parse", "HEAD")
	mcaShortOut, _, _ := r.Run(ctx, "git", "-C", cfg.RootDir, "rev-parse", "--short", "HEAD")
	mcaFull := strings.TrimSpace(mcaFullOut)
	mcaShort := strings.TrimSpace(mcaShortOut)
	if mcaShort == "" && len(mcaFull) >= 7 {
		mcaShort = mcaFull[:7]
	}
	const infraDescription = "Dépôt d'infra GitOps de cette plateforme MCA : créé par l'installation, ensuite à l'administrateur"
	commitMsg := fmt.Sprintf("mca: création du dépôt d'infra (mca %s)", mcaShort)
	commitTrailer := "Mca-Commit: " + mcaFull
	if err := ensureForgejoRepoAndPushWithMeta(ctx, cfg, r, cfg.AdminUser, "infra-gitops", infraDescription, govTreeDir, commitMsg, commitTrailer, false); err != nil {
		return err
	}
	if err := setBranchProtection(ctx, cfg, r, cfg.AdminUser+"/infra-gitops", branchProtectionRule{
		BranchName:              "main",
		RuleName:                "main",
		EnablePush:              false,
		EnableMergeWhitelist:    true,
		MergeWhitelistUsernames: []string{cfg.AdminUser},
		EnableStatusCheck:       true,
		StatusCheckContexts:     []string{cfg.InfraCheckContext},
		RequiredApprovals:       0,
		ApplyToAdmins:           true,
	}); err != nil {
		return err
	}

	if forceRecreate {
		if token := registrationToken(ctx, cfg, r); token != "" {
			if err := activateWoodpeckerRepo(ctx, cfg, r, token, full); err != nil {
				return err
			}
			if err := verifyWebhook(ctx, cfg, r, full); err != nil {
				return err
			}
		} else {
			_, _ = fmt.Fprintln(stdout, "  ⚠ jeton Woodpecker absent : le contrôle des PR du dépôt d'infra n'est pas activé (--finalize)")
		}
	}

	rootURL := infraRepoURL(cfg)
	rootManifest, err := RenderRootApplication(cfg, rootURL)
	if err != nil {
		return fmt.Errorf("rendu mca-root : %w", err)
	}
	if _, serr, err := r.RunStdin(ctx, strings.NewReader(rootManifest), "kubectl", cfg.KubectlArgs("apply", "-f", "-")...); err != nil {
		return fmt.Errorf("application mca-root : %w (%s)", err, strings.TrimSpace(serr))
	}
	// Déclenche la réconciliation immédiate côté Argo CD (y compris dans le cluster simulé).
	_, _, _ = r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "argocd", "annotate", "application", "mca-root",
		"argocd.argoproj.io/refresh=hard", "--overwrite")...)
	if stdout != nil {
		_, _ = fmt.Fprintf(stdout, "  ✔ Dépôt %s/infra-gitops publié et protégé (mca-root appliqué).\n", cfg.AdminUser)
	}
	return nil
}

// ensurePrivatePlatformValuesRepo vérifie la visibilité auprès de Forgejo avant toute publication.
func ensurePrivatePlatformValuesRepo(ctx context.Context, cfg *Config, r Runner, repoPath string) error {
	code, raw := forgejoAPI(ctx, cfg, r, "GET", repoPath, "")
	if code == 404 {
		body, _ := json.Marshal(forgejoCreateRepoReq{
			Name: cfg.PlatformValuesRepo, Private: true, DefaultBranch: "main",
		})
		code, _ = forgejoAPI(ctx, cfg, r, "POST", "/user/repos", string(body))
		switch code {
		case 200, 201, 409, 422:
			// Une autre installation a pu créer le dépôt entre le GET et le POST.
			code, raw = forgejoAPI(ctx, cfg, r, "GET", repoPath, "")
		default:
			return fmt.Errorf("création privée de %s : HTTP %d", cfg.PlatformValuesRepo, code)
		}
	}
	var repo forgejoRepoResp
	if code != 200 || json.Unmarshal([]byte(raw), &repo) != nil || repo.Private == nil {
		return fmt.Errorf("visibilité de %s non confirmée : HTTP %d", cfg.PlatformValuesRepo, code)
	}
	if !*repo.Private {
		code, _ = forgejoAPI(ctx, cfg, r, "PATCH", repoPath, `{"private":true}`)
		if code != 200 {
			return fmt.Errorf("modification de la visibilité de %s : HTTP %d", cfg.PlatformValuesRepo, code)
		}
		code, raw = forgejoAPI(ctx, cfg, r, "GET", repoPath, "")
		repo = forgejoRepoResp{}
		if code != 200 || json.Unmarshal([]byte(raw), &repo) != nil || repo.Private == nil || !*repo.Private {
			return fmt.Errorf("visibilité privée de %s non confirmée : HTTP %d", cfg.PlatformValuesRepo, code)
		}
	}
	return nil
}

func ensurePlatformValuesReader(ctx context.Context, cfg *Config, r Runner, repoPath string) error {
	if strings.TrimSpace(cfg.ControllerUser) == "" {
		return fmt.Errorf("compte du contrôleur absent pour l'accès en lecture à %s", cfg.PlatformValuesRepo)
	}
	path := repoPath + "/collaborators/" + url.PathEscape(cfg.ControllerUser)
	code, _ := forgejoAPI(ctx, cfg, r, "PUT", path, `{"permission":"read"}`)
	if code != 204 {
		return fmt.Errorf("attribution de la lecture de %s au contrôleur : HTTP %d", cfg.PlatformValuesRepo, code)
	}
	code, raw := forgejoAPI(ctx, cfg, r, "GET", path+"/permission", "")
	var access forgejoCollaboratorReq
	if code != 200 || json.Unmarshal([]byte(raw), &access) != nil || access.Permission != "read" {
		return fmt.Errorf("droit de lecture seule de %s pour le contrôleur non confirmé : HTTP %d", cfg.PlatformValuesRepo, code)
	}
	return nil
}

// publishPlatformValuesRepo crée et publie le dépôt privé `ci-admin/platform-values`.
func publishPlatformValuesRepo(ctx context.Context, cfg *Config, r Runner, workDir, nodeSubnet string) error {
	repoPath := "/repos/" + url.PathEscape(cfg.AdminUser) + "/" + url.PathEscape(cfg.PlatformValuesRepo)
	if err := ensurePrivatePlatformValuesRepo(ctx, cfg, r, repoPath); err != nil {
		return err
	}
	if err := ensurePlatformValuesReader(ctx, cfg, r, repoPath); err != nil {
		return err
	}
	if err := ensureArgoCDRepoSecret(ctx, cfg, r, cfg.PlatformValuesRepo); err != nil {
		return err
	}
	dir := filepath.Join(workDir, "platform-values")
	exists, err := forgejoMainExists(ctx, cfg, r, repoPath)
	if err != nil {
		return err
	}
	if exists {
		if err := runForgejoGit(ctx, cfg, r, "", "clone", "--depth", "1", "--branch", "main", forgejoGitURL(cfg, cfg.AdminUser, cfg.PlatformValuesRepo), dir); err != nil {
			return err
		}
	} else if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "values.yaml"), []byte(RenderPlatformValues(cfg, nodeSubnet)), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "values-sonarqube.yaml"), []byte(RenderPlatformSonarValues(cfg)), 0o644); err != nil {
		return err
	}
	const message = "day0: publication de platform-values"
	if !exists {
		return pushForgejoRepo(ctx, cfg, r, cfg.AdminUser, cfg.PlatformValuesRepo, dir, message, false)
	}
	changed, _, err := r.Run(ctx, "git", "-C", dir, "status", "--porcelain", "--", "values.yaml", "values-sonarqube.yaml")
	if err != nil {
		return privateCommandFailure("git status", err)
	}
	if strings.TrimSpace(changed) == "" {
		return nil
	}
	if _, _, err := r.Run(ctx, "git", "-C", dir, "add", "--", "values.yaml", "values-sonarqube.yaml"); err != nil {
		return privateCommandFailure("git add", err)
	}
	if _, _, err := r.Run(ctx, "git", "-C", dir, "-c", "user.name="+cfg.AdminUser, "-c", "user.email="+cfg.AdminEmail, "commit", "-m", message); err != nil {
		return privateCommandFailure("git commit", err)
	}
	return runForgejoGit(ctx, cfg, r, dir, "push", "origin", "HEAD:main")
}

// publishAppsGitOpsRepo crée et publie `ci-admin/apps-gitops` avec bases/production/previews et protection whitelist contrôleur.
func publishAppsGitOpsRepo(ctx context.Context, cfg *Config, r Runner, workDir string, projects []Project) error {
	dir := filepath.Join(workDir, "apps-gitops")
	if err := os.MkdirAll(filepath.Join(dir, "previews"), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "previews", ".gitkeep"), []byte(""), 0o644); err != nil {
		return err
	}
	for _, p := range projects {
		baseDir := filepath.Join(dir, "bases", p.Name)
		prodDir := filepath.Join(dir, "production", p.Name)
		if err := os.MkdirAll(baseDir, 0o755); err != nil {
			return err
		}
		if err := os.MkdirAll(prodDir, 0o755); err != nil {
			return err
		}
		srcBase := filepath.Join(cfg.RootDir, "code", "gitops", "apps-gitops", "bases", p.Name)
		if _, err := os.Stat(srcBase); err == nil {
			_ = copyDirTree(srcBase, baseDir)
		} else {
			_ = os.WriteFile(filepath.Join(baseDir, "kustomization.yaml"),
				[]byte("apiVersion: kustomize.config.k8s.io/v1beta1\nkind: Kustomization\nresources: []\n"), 0o644)
		}
		srcProd := filepath.Join(cfg.RootDir, "code", "gitops", "apps-gitops", "production", p.Name)
		if _, err := os.Stat(srcProd); err == nil {
			_ = copyDirTree(srcProd, prodDir)
		} else {
			_ = os.WriteFile(filepath.Join(prodDir, "kustomization.yaml"),
				[]byte(RenderProjectProductionKustomization(cfg, p)), 0o644)
		}
	}
	if err := ensureForgejoRepoAndPush(ctx, cfg, r, cfg.AdminUser, "apps-gitops", dir, "day0: publication de apps-gitops", false); err != nil {
		return err
	}
	if err := addForgejoCollaborator(ctx, cfg, r, cfg.AdminUser+"/apps-gitops", cfg.ControllerUser); err != nil {
		return err
	}
	return setBranchProtection(ctx, cfg, r, cfg.AdminUser+"/apps-gitops", branchProtectionRule{
		BranchName:             "main",
		RuleName:               "main",
		EnablePush:             true,
		EnablePushWhitelist:    true,
		PushWhitelistUsernames: []string{cfg.ControllerUser},
		ApplyToAdmins:          true,
	})
}

func configureProjectRepository(ctx context.Context, cfg *Config, r Runner, fullRepo string) error {
	for _, user := range []string{cfg.RenovateUser, cfg.ControllerUser} {
		if err := addForgejoCollaborator(ctx, cfg, r, fullRepo, user); err != nil {
			return err
		}
	}
	if err := ensureForgejoRepoLabels(ctx, cfg, r, fullRepo); err != nil {
		return err
	}
	if err := setForgejoRepoMergeSettings(ctx, cfg, r, fullRepo); err != nil {
		return err
	}
	if err := setBranchProtection(ctx, cfg, r, fullRepo, branchProtectionRule{
		BranchName:              "main",
		RuleName:                "main",
		EnablePush:              false,
		EnableMergeWhitelist:    true,
		MergeWhitelistUsernames: []string{cfg.ControllerUser},
		EnableStatusCheck:       true,
		StatusCheckContexts:     []string{"mca/validated"},
		BlockOnOutdatedBranch:   true,
		ApplyToAdmins:           true,
	}); err != nil {
		return err
	}
	return nil
}

func renderMCARBACManifests() string {
	return `apiVersion: v1
kind: ServiceAccount
metadata:
  name: mca-controller-sa
  namespace: mca-system
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: mca-worker-sa
  namespace: mca-workers
automountServiceAccountToken: false
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: mca-controller-workers
  namespace: mca-workers
rules:
  - apiGroups: [batch]
    resources: [jobs]
    verbs: [create, get, list, watch, delete]
  - apiGroups: [""]
    resources: [pods, pods/log]
    verbs: [get, list]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: mca-controller-workers
  namespace: mca-workers
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: mca-controller-workers
subjects:
  - kind: ServiceAccount
    name: mca-controller-sa
    namespace: mca-system
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: mca-controller-self
  namespace: mca-system
rules:
  - apiGroups: [batch]
    resources: [jobs]
    verbs: [get, list, create]
  - apiGroups: [batch]
    resources: [cronjobs]
    verbs: [get]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: mca-controller-self
  namespace: mca-system
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: mca-controller-self
subjects:
  - kind: ServiceAccount
    name: mca-controller-sa
    namespace: mca-system
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: mca-controller-argocd
  namespace: argocd
rules:
  - apiGroups: [argoproj.io]
    resources: [applications]
    verbs: [get, list, patch]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: mca-controller-argocd
  namespace: argocd
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: mca-controller-argocd
subjects:
  - kind: ServiceAccount
    name: mca-controller-sa
    namespace: mca-system
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: mca-controller-renovate-logs
  namespace: mca-system
rules:
  - apiGroups: [""]
    resources: [pods/log]
    verbs: [get]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: mca-controller-renovate-logs
  namespace: mca-system
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: mca-controller-renovate-logs
subjects:
  - kind: ServiceAccount
    name: mca-controller-sa
    namespace: mca-system
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  name: mca-controller-read-pods
rules:
  - apiGroups: [""]
    resources: [pods]
    verbs: [get, list]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: mca-controller-read-pods
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: mca-controller-read-pods
subjects:
  - kind: ServiceAccount
    name: mca-controller-sa
    namespace: mca-system
`
}

func renderMCAControllerManifests(cfg *Config, rawProjects []byte) string {
	projSum := sha256.Sum256(rawProjects)
	projHash := hex.EncodeToString(projSum[:])[:16]

	alpineImg := firstNonEmpty(cfg.Images.Alpine, cfg.AlpineImage, "docker.io/library/alpine:3.19.1")
	ctlImg := firstNonEmpty(cfg.Images.Controller, "docker.io/local/mca-controller:latest")
	ciToolsImg := firstNonEmpty(cfg.Images.CITools, "docker.io/local/mca-ci-tools-go:latest")
	repairNodeImg := firstNonEmpty(cfg.Images.RepairNode, "docker.io/local/mca-worker-go:latest")
	sonarScannerImg := firstNonEmpty(cfg.Images.SonarScanner, "docker.io/local/mca-sonar-scanner-go:latest")

	uiRunnerEnv := ""
	if strings.TrimSpace(cfg.Images.UIRunner) != "" {
		uiRunnerEnv = fmt.Sprintf("            - {name: MCA_IMAGE_UI_RUNNER, value: %q}\n", cfg.Images.UIRunner)
	}

	return fmt.Sprintf(`apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: mca-state-pvc
  namespace: mca-system
  annotations:
    helm.sh/resource-policy: keep
    argocd.argoproj.io/sync-options: Prune=false,Delete=false
spec:
  accessModes: [ReadWriteOnce]
  resources:
    requests:
      storage: 1Gi
---
apiVersion: v1
kind: Service
metadata:
  name: mca-controller
  namespace: mca-system
spec:
  selector:
    app: mca-controller
  ports:
    - port: 8000
      targetPort: 8000
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: mca-controller
  namespace: mca-system
  labels:
    app.kubernetes.io/part-of: mca
spec:
  replicas: 1
  strategy:
    type: Recreate
  selector:
    matchLabels:
      app: mca-controller
  template:
    metadata:
      labels:
        app: mca-controller
      annotations:
        checksum/projects: %q
    spec:
      serviceAccountName: mca-controller-sa
      securityContext:
        runAsNonRoot: true
        runAsUser: 10001
        runAsGroup: 10001
        seccompProfile:
          type: RuntimeDefault
      initContainers:
        - name: state-perms
          image: %q
          imagePullPolicy: IfNotPresent
          command: ["sh", "-c", "chown -R 10001:10001 /var/mca-state"]
          securityContext:
            runAsNonRoot: false
            runAsUser: 0
            allowPrivilegeEscalation: false
            capabilities:
              drop: [ALL]
              add: [CHOWN, DAC_OVERRIDE, FOWNER]
          volumeMounts:
            - name: state
              mountPath: /var/mca-state
      containers:
        - name: controller
          image: %q
          imagePullPolicy: IfNotPresent
          ports:
            - containerPort: 8000
          securityContext:
            allowPrivilegeEscalation: false
            readOnlyRootFilesystem: true
            capabilities:
              drop: [ALL]
          resources:
            requests:
              cpu: 100m
              memory: 256Mi
            limits:
              cpu: "1"
              memory: 1Gi
          readinessProbe:
            httpGet:
              path: /healthz
              port: 8000
            periodSeconds: 5
          livenessProbe:
            httpGet:
              path: /healthz
              port: 8000
            initialDelaySeconds: 20
            periodSeconds: 20
          env:
            - {name: MCA_IMAGE_CI_TOOLS, value: %q}
            - {name: MCA_IMAGE_REPAIR_NODE, value: %q}
            - {name: MCA_IMAGE_SONAR_SCANNER, value: %q}
%s            - {name: MCA_STATE_DIR, value: /var/mca-state}
            - {name: PROJECTS_CONFIG_FILE, value: /etc/mca/projects.yaml}
            - {name: HOME, value: /tmp}
            - {name: MAX_FIX_ATTEMPTS, value: %q}
            - {name: MAX_AGENT_STEPS, value: %q}
            - {name: AGENT_TIMEOUT_SECONDS, value: %q}
            - {name: INFRA_RETRY_LIMIT, value: %q}
            - {name: CONTROLLER_POLL_SECONDS, value: %q}
            - {name: RENOVATE_INTERVAL_MINUTES, value: %q}
            - {name: MAX_CONCURRENT_FIXES, value: %q}
            - {name: MAX_CONCURRENT_PREVIEWS, value: %q}
            - {name: ARTIFACT_RETENTION_DAYS, value: %q}
            - {name: OMLX_BASE_URL, value: %q}
            - {name: OMLX_CODE_MODEL, value: %q}
            - {name: OMLX_UI_MODEL, value: %q}
            - {name: FORGEJO_TOKEN, valueFrom: {secretKeyRef: {name: mca-forgejo-token, key: token}}}
            - {name: MCA_API_TOKEN, valueFrom: {secretKeyRef: {name: mca-api-token, key: token}}}
            - {name: WOODPECKER_TOKEN, valueFrom: {secretKeyRef: {name: mca-woodpecker-api, key: token, optional: true}}}
            - {name: SONAR_URL, value: "http://sonarqube-sonarqube.sonarqube.svc.cluster.local:9000"}
            - {name: SONAR_TOKEN, valueFrom: {secretKeyRef: {name: mca-sonar-token, key: token, optional: true}}}
            - {name: OMLX_API_KEY, valueFrom: {secretKeyRef: {name: omlx-credentials, key: api-key}}}
          volumeMounts:
            - {name: projects, mountPath: /etc/mca, readOnly: true}
            - {name: sigkey, mountPath: /etc/mca-secrets, readOnly: true}
            - {name: state, mountPath: /var/mca-state}
            - {name: tmp, mountPath: /tmp}
      volumes:
        - {name: projects, configMap: {name: mca-projects}}
        - {name: sigkey, secret: {secretName: woodpecker-signature-key, optional: true}}
        - {name: state, persistentVolumeClaim: {claimName: mca-state-pvc}}
        - {name: tmp, emptyDir: {sizeLimit: 2Gi}}
`,
		projHash, alpineImg, ctlImg,
		ciToolsImg, repairNodeImg, sonarScannerImg, uiRunnerEnv,
		strconv.Itoa(cfg.MaxFixAttempts),
		strconv.Itoa(cfg.MaxAgentSteps),
		strconv.Itoa(cfg.AgentTimeoutSeconds),
		strconv.Itoa(cfg.InfraRetryLimit),
		strconv.Itoa(cfg.ControllerPollSeconds),
		strconv.Itoa(cfg.RenovateIntervalMinutes),
		strconv.Itoa(cfg.MaxConcurrentFixes),
		strconv.Itoa(cfg.MaxConcurrentPreviews),
		strconv.Itoa(cfg.ArtifactRetentionDays),
		cfg.EffectiveLLMBaseURL(),
		cfg.EffectiveLLMCodeModel(),
		cfg.EffectiveLLMUIModel(),
	)
}

func renderRenovateManifests(cfg *Config, suspendVal string) string {
	interval := cfg.RenovateIntervalMinutes
	if interval < 1 {
		interval = 15
	}
	schedule := fmt.Sprintf("*/%d * * * *", interval)
	if interval >= 60 {
		schedule = fmt.Sprintf("0 */%d * * *", interval/60)
	}

	renImg := publishedRenovateImage(cfg)
	cmdYAML := `["/usr/local/bin/mca-osv-refresh", "/usr/local/sbin/renovate-entrypoint.sh", "renovate"]`
	osvScriptMount := ""
	osvScriptVol := ""

	return fmt.Sprintf(`apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: renovate-cache-w1
  namespace: mca-system
  annotations:
    helm.sh/resource-policy: keep
    argocd.argoproj.io/sync-options: Prune=false,Delete=false
spec:
  accessModes: [ReadWriteOnce]
  resources:
    requests:
      storage: 2Gi
---
apiVersion: batch/v1
kind: CronJob
metadata:
  name: renovate
  namespace: mca-system
  labels:
    app.kubernetes.io/name: renovate
spec:
  schedule: %q
  concurrencyPolicy: Forbid
  suspend: %s
  successfulJobsHistoryLimit: 1
  failedJobsHistoryLimit: 1
  jobTemplate:
    spec:
      backoffLimit: 0
      activeDeadlineSeconds: 1500
      ttlSecondsAfterFinished: 3600
      template:
        metadata:
          labels:
            app.kubernetes.io/name: renovate
        spec:
          restartPolicy: Never
          automountServiceAccountToken: false
          securityContext:
            runAsNonRoot: true
            runAsUser: 12021
            runAsGroup: 0
            fsGroup: 0
            seccompProfile:
              type: RuntimeDefault
          containers:
            - name: renovate
              image: %q
              imagePullPolicy: IfNotPresent
              securityContext:
                allowPrivilegeEscalation: false
                capabilities:
                  drop: [ALL]
              resources:
                requests:
                  cpu: 100m
                  memory: 5Gi
                limits:
                  cpu: "2"
                  memory: 5Gi
              command: %s
              env:
                - {name: OSV_DB_ROOT, value: /tmp/renovate-cache/mca-osv}
                - {name: OSV_OFFLINE_ROOT_DIR, value: /tmp/osv-offline}
                - {name: OSV_OFFLINE_DISABLE_DOWNLOAD, value: "true"}
                - {name: OSV_DB_CHECK_MINUTES, value: %q}
                - {name: OSV_DB_ALERT_HOURS, value: %q}
                - {name: RENOVATE_CONFIG_FILE, value: /etc/renovate/config.json}
                - {name: RENOVATE_ENDPOINT, value: "http://forgejo-http.forgejo.svc.cluster.local:3000/api/v1/"}
                - {name: RENOVATE_TOKEN, valueFrom: {secretKeyRef: {name: renovate-forgejo-token, key: token}}}
                - {name: RENOVATE_BASE_DIR, value: /tmp/renovate}
                - {name: RENOVATE_CACHE_DIR, value: /tmp/renovate-cache}
                - {name: LOG_LEVEL, value: info}
                - {name: NODE_OPTIONS, value: "--max-old-space-size=3072"}
              volumeMounts:
                - {name: config, mountPath: /etc/renovate, readOnly: true}
                - {name: cache, mountPath: /tmp/renovate-cache}
                - {name: tmp, mountPath: /tmp/renovate}
%s                - {name: osv-work, mountPath: /tmp/osv-offline}
          volumes:
            - {name: config, configMap: {name: renovate-config}}
            - {name: cache, persistentVolumeClaim: {claimName: renovate-cache-w1}}
            - {name: tmp, emptyDir: {}}
%s            - {name: osv-work, emptyDir: {medium: Memory, sizeLimit: 1500Mi}}
`,
		schedule, suspendVal, renImg, cmdYAML,
		strconv.Itoa(cfg.OSVDBCheckMinutes),
		strconv.Itoa(cfg.OSVDBAlertHours),
		osvScriptMount, osvScriptVol,
	)
}

func renderApplicationSetsManifests(cfg *Config) string {
	appsRepoURL := fmt.Sprintf("http://%s/%s/apps-gitops.git", cfg.ForgejoHost, cfg.AdminUser)
	return fmt.Sprintf(`apiVersion: argoproj.io/v1alpha1
kind: ApplicationSet
metadata:
  name: apps-previews
  namespace: argocd
spec:
  generators:
    - git:
        repoURL: %s
        revision: HEAD
        requeueAfterSeconds: 30
        directories:
          - path: previews/*
  template:
    metadata:
      name: 'preview-{{path.basename}}'
      finalizers:
        - resources-finalizer.argocd.argoproj.io
      labels:
        mca.io/kind: preview
    spec:
      project: default
      source:
        repoURL: %s
        targetRevision: HEAD
        path: '{{path}}'
      destination:
        server: https://kubernetes.default.svc
        namespace: 'preview-{{path.basename}}'
      syncPolicy:
        automated:
          prune: true
          selfHeal: true
---
apiVersion: argoproj.io/v1alpha1
kind: ApplicationSet
metadata:
  name: apps-production
  namespace: argocd
spec:
  generators:
    - git:
        repoURL: %s
        revision: HEAD
        requeueAfterSeconds: 30
        directories:
          - path: production/*
  template:
    metadata:
      name: 'prod-{{path.basename}}'
      labels:
        mca.io/kind: production
    spec:
      project: default
      source:
        repoURL: %s
        targetRevision: HEAD
        path: '{{path}}'
      destination:
        server: https://kubernetes.default.svc
        namespace: '{{path.basename}}-prod'
      syncPolicy:
        automated:
          prune: true
          selfHeal: true
`, appsRepoURL, appsRepoURL, appsRepoURL, appsRepoURL)
}

// deployMCASystem crée/met à jour les ressources mca-system sans écraser un état production/test existant.
func deployMCASystem(ctx context.Context, cfg *Config, r Runner, projects []Project) error {
	if err := initializeValidatedProjects(ctx, cfg, r); err != nil {
		return err
	}
	rawProjects, err := cfg.projectYAML()
	if err != nil {
		return err
	}
	if cfg.governedProjects == nil {
		if err := applyConfigMapData(ctx, cfg, r, "mca-system", "mca-projects", map[string]string{"projects.yaml": string(rawProjects)}); err != nil {
			return err
		}
	}

	// Ne pas écraser mca-plateforme-etat s'il existe déjà (préserve production/test lors d'une relance setup/day0).
	if _, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "get", "configmap", "mca-plateforme-etat")...); err != nil {
		_ = applyConfigMapData(ctx, cfg, r, "mca-system", "mca-plateforme-etat", map[string]string{
			"etat":   "pause",
			"depuis": fmt.Sprintf("%d", time.Now().Unix()),
			"geste":  "install",
		})
	}

	// ConfigMap renovate-config.
	renCfg, err := liveRenovateConfig(ctx, cfg, r, projects)
	if err != nil {
		return err
	}
	if err := applyConfigMapData(ctx, cfg, r, "mca-system", "renovate-config", map[string]string{
		"config.json": renCfg,
	}); err != nil {
		return err
	}

	if err := ensureArgoCDAppsRepoSecret(ctx, cfg, r); err != nil {
		return err
	}
	if err := ensureSonarAdminSecret(ctx, cfg, r); err != nil {
		return err
	}

	names, err := validatedProjectNames(ctx, cfg, r)
	if err != nil {
		return err
	}
	suspendVal := strconv.FormatBool(len(names) == 0 || !renovateMayRun(ctx, cfg, r))

	systemManifests := strings.Join([]string{
		renderMCARBACManifests(),
		renderMCAControllerManifests(cfg, rawProjects),
		renderRenovateManifests(cfg, suspendVal),
		renderApplicationSetsManifests(cfg),
	}, "---\n")

	if _, serr, err := r.RunStdin(ctx, strings.NewReader(systemManifests), "kubectl", cfg.KubectlArgs("apply", "-f", "-")...); err != nil {
		return fmt.Errorf("déploiement mca-system : %w (%s)", err, strings.TrimSpace(serr))
	}
	_, _, _ = r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "rollout", "status", "deployment/mca-controller", "--timeout=300s")...)
	return nil
}

func sonarAPI(ctx context.Context, cfg *Config, r Runner, method, path string, form map[string]string) (int, string) {
	pass := firstNonEmpty(cfg.SonarAdminPass, "admin")
	args := []string{"-sS", "-m", "30", "-w", "\n%{http_code}", "-X", method, "-u", "admin:" + pass}
	targetURL := fmt.Sprintf("http://%s%s", cfg.SonarQubeHost, path)
	if len(form) > 0 {
		vals := url.Values{}
		for k, v := range form {
			vals.Set(k, v)
		}
		if method == "GET" {
			targetURL += "?" + vals.Encode()
		} else {
			args = append(args, "-d", vals.Encode())
		}
	}
	args = append(args, targetURL)
	out, _, err := curlWithResolve(ctx, cfg, r, args...)
	if err != nil {
		return 0, ""
	}
	return splitHTTPResponse(out)
}

func sonarTokenValid(ctx context.Context, cfg *Config, r Runner, token string) bool {
	if strings.TrimSpace(token) == "" {
		return false
	}
	targetURL := fmt.Sprintf("http://%s/api/authentication/validate", cfg.SonarQubeHost)
	out, _, err := curlWithResolve(ctx, cfg, r, "-sS", "-m", "15", "-w", "\n%{http_code}", "-u", token+":", targetURL)
	if err != nil {
		return false
	}
	code, body := splitHTTPResponse(out)
	if code != 200 {
		return false
	}
	var resp sonarValidateResp
	return json.Unmarshal([]byte(body), &resp) == nil && resp.Valid
}

func waitForSonarQubeReady(ctx context.Context, cfg *Config, r Runner) error {
	if err := waitForCondition(ctx, cfg, "SonarQube UP", 1200*time.Second, 5*time.Second, func() (bool, string) {
		code, body := sonarAPI(ctx, cfg, r, "GET", "/api/system/status", nil)
		if code != 200 {
			return false, fmt.Sprintf("HTTP %d", code)
		}
		var st sonarStatusResp
		if err := json.Unmarshal([]byte(body), &st); err != nil || st.Status != "UP" {
			return false, fmt.Sprintf("status=%q", st.Status)
		}
		return true, ""
	}); err != nil {
		return fmt.Errorf("SonarQube indisponible : %w", err)
	}

	if err := waitForCondition(ctx, cfg, "authentification administrateur SonarQube", 300*time.Second, 5*time.Second, func() (bool, string) {
		code, body := sonarAPI(ctx, cfg, r, "GET", "/api/authentication/validate", nil)
		if code != 200 {
			return false, fmt.Sprintf("HTTP %d", code)
		}
		var resp sonarValidateResp
		if err := json.Unmarshal([]byte(body), &resp); err != nil || !resp.Valid {
			return false, "identifiants admin non valides"
		}
		return true, ""
	}); err != nil {
		return fmt.Errorf("authentification administrateur SonarQube : %w", err)
	}
	return nil
}

// initSonarQube attend SonarQube UP, initialise la porte de qualité MCA et génère `.local/secrets/sonar-token.txt` (C-112).
func initSonarQube(ctx context.Context, cfg *Config, r Runner, stdout io.Writer) error {
	if err := waitForSonarQubeReady(ctx, cfg, r); err != nil {
		return err
	}

	// Porte de qualité MCA alignée sur sonarqube/resources/quality-gate.yaml.
	gCode, gBody := sonarAPI(ctx, cfg, r, "GET", "/api/qualitygates/show", map[string]string{"name": "MCA"})
	if gCode == 404 || gCode == 400 {
		cCode, _ := sonarAPI(ctx, cfg, r, "POST", "/api/qualitygates/create", map[string]string{"name": "MCA"})
		if cCode != 200 && cCode != 201 {
			return fmt.Errorf("création porte SonarQube MCA : HTTP %d", cCode)
		}
		_, gBody = sonarAPI(ctx, cfg, r, "GET", "/api/qualitygates/show", map[string]string{"name": "MCA"})
	}
	var gate struct {
		Conditions []struct {
			ID     string `json:"id"`
			Metric string `json:"metric"`
			Op     string `json:"op"`
			Error  string `json:"error"`
		} `json:"conditions"`
	}
	_ = json.Unmarshal([]byte(gBody), &gate)
	wanted := map[string][2]string{
		"bugs":            {"GT", "0"},
		"vulnerabilities": {"GT", "0"},
	}
	present := map[string]bool{}
	for _, c := range gate.Conditions {
		w, ok := wanted[c.Metric]
		if !ok || c.Op != w[0] || c.Error != w[1] {
			_, _ = sonarAPI(ctx, cfg, r, "POST", "/api/qualitygates/delete_condition", map[string]string{"id": c.ID})
		} else {
			present[c.Metric] = true
		}
	}
	for metric, w := range wanted {
		if !present[metric] {
			_, _ = sonarAPI(ctx, cfg, r, "POST", "/api/qualitygates/create_condition", map[string]string{
				"gateName": "MCA",
				"metric":   metric,
				"op":       w[0],
				"error":    w[1],
			})
		}
	}
	_, _ = sonarAPI(ctx, cfg, r, "POST", "/api/qualitygates/set_as_default", map[string]string{"name": "MCA"})

	// Jeton SonarQube local (.local/secrets/sonar-token.txt).
	if err := os.MkdirAll(cfg.SecretsDir, 0o700); err != nil {
		return err
	}
	sonarTokPath := filepath.Join(cfg.SecretsDir, "sonar-token.txt")
	existingTok := ""
	if raw, err := os.ReadFile(sonarTokPath); err == nil {
		candidate := strings.TrimSpace(string(raw))
		if candidate != "" && sonarTokenValid(ctx, cfg, r, candidate) {
			existingTok = candidate
		}
	}
	if existingTok == "" {
		_, _ = sonarAPI(ctx, cfg, r, "POST", "/api/user_tokens/revoke", map[string]string{"name": "mca-day0"})
		tCode, tBody := sonarAPI(ctx, cfg, r, "POST", "/api/user_tokens/generate", map[string]string{"name": "mca-day0"})
		var tokResp sonarTokenResp
		if (tCode != 200 && tCode != 201) || json.Unmarshal([]byte(tBody), &tokResp) != nil || strings.TrimSpace(tokResp.Token) == "" {
			return fmt.Errorf("génération du jeton SonarQube impossible (HTTP %d)", tCode)
		}
		existingTok = strings.TrimSpace(tokResp.Token)
		if err := os.WriteFile(sonarTokPath, []byte(existingTok+"\n"), 0o600); err != nil {
			return err
		}
	}
	if err := applyKubeSecretData(ctx, cfg, r, "mca-system", "mca-sonar-token", nil, map[string]string{
		"token": existingTok,
	}); err != nil {
		return err
	}
	if stdout != nil {
		_, _ = fmt.Fprintln(stdout, "  ✔ SonarQube initialisé (porte MCA par défaut + jeton écrit).")
	}
	return nil
}

// execControllerSh exécute un fragment `sh -c` pur (zéro Python, C-124) dans le pod mca-controller.
func execControllerSh(ctx context.Context, cfg *Config, r Runner, script string, args ...string) (string, string, error) {
	kargs := []string{"-n", "mca-system", "exec", "deploy/mca-controller", "--", "sh", "-c", script}
	if len(args) > 0 {
		kargs = append(kargs, "sh")
		kargs = append(kargs, args...)
	}
	return r.Run(ctx, "kubectl", cfg.KubectlArgs(kargs...)...)
}

// postControllerJSON conserve le corps des refus métier et ne rejoue jamais une action.
// Les anciennes images Go embarquent BusyBox. Le jeton reste dans le pod.
func postControllerJSON(ctx context.Context, cfg *Config, r Runner, path string, body []byte, timeoutSeconds int) (string, string, error) {
	timeout := ""
	if timeoutSeconds > 0 {
		timeout = fmt.Sprintf(" -T %d", timeoutSeconds)
	}
	quotedBody := "'" + strings.ReplaceAll(string(body), "'", `'"'"'`) + "'"
	// Détecter le client avant le POST permet de ne jamais renvoyer une action.
	help, details, _ := execControllerSh(ctx, cfg, r, "wget --help")
	options := "--content-on-error --tries=1 --max-redirect=0 --no-proxy"
	if strings.Contains(help+details, "BusyBox") {
		options = "-Y off"
	}
	script := "wget " + options + " -O -" + timeout +
		` --header "Authorization: Bearer $MCA_API_TOKEN" --header 'Content-Type: application/json' --post-data ` +
		quotedBody + " http://127.0.0.1:8000" + path
	return execControllerSh(ctx, cfg, r, script)
}

// queryControllerOperations lit `/healthz`, `/api/state` et les variables de délai via le texte `sh -c` commun C-124.
func queryControllerOperations(ctx context.Context, cfg *Config, r Runner) (*ControllerOperations, error) {
	const shScript = `wget -q -O - http://127.0.0.1:8000/healthz; printf '\n'; wget -q -O - --header "Authorization: Bearer $MCA_API_TOKEN" http://127.0.0.1:8000/api/state; printf '\n%s\n%s\n' "${PREVIEW_MAX_AGE_SECONDS:-7200}" "${CONTROLLER_POLL_SECONDS:-60}"; date +%s`
	out, serr, err := execControllerSh(ctx, cfg, r, shScript)
	if err != nil {
		return nil, fmt.Errorf("%w (%s)", err, strings.TrimSpace(serr))
	}
	ops := &ControllerOperations{
		MaxAge: 7200,
		Poll:   60,
	}
	dec := json.NewDecoder(strings.NewReader(out))
	var rawHealthz json.RawMessage
	if err := dec.Decode(&rawHealthz); err != nil {
		return nil, fmt.Errorf("healthz illisible : %w", err)
	}
	if !bytes.HasPrefix(bytes.TrimSpace(rawHealthz), []byte("{")) {
		return nil, fmt.Errorf("healthz illisible : objet JSON attendu")
	}
	if err := json.Unmarshal(rawHealthz, &ops.Healthz); err != nil {
		return nil, fmt.Errorf("healthz illisible : %w", err)
	}
	var rawState json.RawMessage
	if err := dec.Decode(&rawState); err != nil {
		return nil, fmt.Errorf("state illisible : %w", err)
	}
	if !bytes.HasPrefix(bytes.TrimSpace(rawState), []byte("{")) {
		return nil, fmt.Errorf("state illisible : objet JSON attendu")
	}
	var st struct {
		Halted        map[string]json.RawMessage `json:"halted"`
		PlatformPause *struct {
			Pose json.RawMessage `json:"pose"`
			Par  string          `json:"par"`
		} `json:"platform_pause"`
		Tasks map[string]struct {
			RelaunchFailed bool `json:"relaunch_failed"`
			Preview        *struct {
				State   string   `json:"state"`
				Created *float64 `json:"created"`
			} `json:"preview"`
		} `json:"tasks"`
		Renovate *renovateWitness `json:"renovate"`
	}
	if err := json.Unmarshal(rawState, &st); err != nil {
		return nil, fmt.Errorf("state illisible : %w", err)
	}
	ops.Halted = st.Halted
	ops.PlatformPause = st.PlatformPause
	ops.Renovate = st.Renovate
	rest := strings.TrimPrefix(out[dec.InputOffset():], "\r")
	rest = strings.TrimPrefix(rest, "\n")
	rest = strings.TrimRight(rest, "\r\n")
	var tail []string
	if rest != "" {
		tail = strings.Split(rest, "\n")
	}
	if len(tail) >= 1 && strings.TrimSpace(tail[0]) != "" {
		n, nerr := strconv.Atoi(strings.TrimSpace(tail[0]))
		if nerr != nil {
			return nil, fmt.Errorf("PREVIEW_MAX_AGE_SECONDS illisible : %w", nerr)
		}
		ops.MaxAge = n
	}
	if len(tail) >= 2 && strings.TrimSpace(tail[1]) != "" {
		n, nerr := strconv.Atoi(strings.TrimSpace(tail[1]))
		if nerr != nil {
			return nil, fmt.Errorf("CONTROLLER_POLL_SECONDS illisible : %w", nerr)
		}
		ops.Poll = n
	}
	if len(tail) >= 3 && strings.TrimSpace(tail[2]) != "" {
		n, err := strconv.ParseFloat(strings.TrimSpace(tail[2]), 64)
		if err != nil {
			return nil, fmt.Errorf("horodatage contrôleur illisible : %w", err)
		}
		ops.Now = &n
	}
	for _, key := range slices.Sorted(maps.Keys(st.Tasks)) {
		task := st.Tasks[key]
		if task.RelaunchFailed {
			ops.ReopenFailed = append(ops.ReopenFailed, key)
		}
		if preview := task.Preview; preview != nil && preview.State == "active" && ops.MaxAge != 0 && ops.Now != nil {
			if preview.Created == nil {
				return nil, fmt.Errorf("date de création de la préproduction %s illisible", key)
			}
			if *ops.Now-*preview.Created > float64(ops.MaxAge) {
				ops.OldPreviews = append(ops.OldPreviews, key)
			}
		}
	}
	return ops, nil
}

// runInstallFull exécute l'installation complète Day-0 (cluster, images, namespaces, hosts, Forgejo, comptes/jetons, OAuth2 Woodpecker, Argo CD, GitOps, mca-system, SonarQube, contrôles, finalisation, propriétaire).
func runInstallFull(ctx context.Context, cfg *Config, r Runner, stdin io.Reader, stdout, stderr io.Writer) int {
	summary := &cfg.summary
	projects, err := selectProjects(ctx, cfg, r, false)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}
	if _, err := os.Stat(filepath.Join(cfg.ImagesDir, "versions.lock")); err == nil {
		if err := cfg.LoadLocalImageRefs(); err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
			return 1
		}
	}

	storeReady := cfg.Platform == PlatformMacOSKiac
	if storeReady {
		refs, archives, err := validateOfflineCache(cfg)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur : cache hors-ligne : %v ; contrôlez avec mca-platform offline-images.\n", err)
			return 1
		}
		if err := prepareOfflineStore(ctx, cfg, r, refs, archives); err != nil {
			_, _ = fmt.Fprintln(stderr, err)
			return 1
		}
	}

	// 1. Cluster kiac / k3s.
	created, err := ensureCluster(ctx, cfg, r, stdout, stderr)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}
	if created {
		summary.AddInstalled(fmt.Sprintf("cluster %s créé", cfg.ClusterName))
	}

	// 2. Injection des images hors ligne.
	loadedCount, err := injectOfflineImages(ctx, cfg, r, created, stdout, storeReady)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}
	if loadedCount > 0 {
		summary.AddInstalled(fmt.Sprintf("%d images injectées dans les nœuds", loadedCount))
	}

	// 3. Namespaces cœur et production.
	if err := ensureNamespaces(ctx, cfg, r, projects); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}

	// 3b. Gateway Traefik + CoreDNS local (noms *.local et forge propre dans le cluster).
	_, clusterIP, err := setupGatewayDNS(ctx, cfg, r, stdout)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : Gateway/CoreDNS : %v\n", err)
		summary.AddFailed("configuration Gateway/CoreDNS en échec")
		summary.PrintSummary(stdout, cfg)
		return 1
	}

	// 3c. Registre HTTP forgejo.mca.local sur les nœuds (K3s registries.yaml + DaemonSet mca-node-hosts).
	clusterIP, err = setupNodeRegistry(ctx, cfg, r, clusterIP, stdout)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : registre sur les nœuds : %v\n", err)
		summary.AddFailed("configuration du registre sur les nœuds en échec")
		summary.PrintSummary(stdout, cfg)
		return 1
	}

	// 4. Mise à jour du fichier hosts (confiné si MCA_MAC_HOSTS_FILE est défini).
	if cfg.Platform == PlatformMacOSKiac || cfg.MacHostsFile != "/etc/hosts" {
		if err := updateInstallHosts(ctx, cfg, r, stdin, stdout, stderr); err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur : %s non mis à jour : %v\n", cfg.MacHostsFile, err)
			return 1
		}
	}

	// 5. Déploiement réel de Forgejo (Helm + HTTPRoute + /api/healthz + compte admin).
	if err := deployForgejo(ctx, cfg, r, summary, stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : Forgejo : %v\n", err)
		summary.AddFailed("Forgejo non installé")
		summary.PrintSummary(stdout, cfg)
		return 1
	}

	// 6. Comptes à moindre privilège, vrais jetons API Forgejo, mca-api-token et omlx-credentials.
	if err := setupAccounts(ctx, cfg, r, summary, stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : comptes et secrets : %v\n", err)
		summary.AddFailed("configuration des comptes et secrets en échec")
		summary.PrintSummary(stdout, cfg)
		return 1
	}

	// 7. OAuth2 Woodpecker et secrets d'agents.
	if err := setupWoodpeckerCredentials(ctx, cfg, r, summary, stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : OAuth2 Woodpecker : %v\n", err)
		summary.AddFailed("configuration OAuth2 Woodpecker en échec")
		summary.PrintSummary(stdout, cfg)
		return 1
	}

	workDir, err := os.MkdirTemp("", "mca-day0-*")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : dossier temporaire impossible : %v\n", err)
		return 1
	}
	defer func() { _ = os.RemoveAll(workDir) }()

	nodeSubnet := detectNodeSubnet(ctx, cfg, r)

	// 8. Déploiement Argo CD via Helm + HTTPRoute.
	_, _ = fmt.Fprintln(stdout, "\n=== Argo CD ===")
	argoValsPath := filepath.Join(workDir, "argocd-values.yaml")
	if err := os.WriteFile(argoValsPath, []byte(RenderArgoCDValues()), 0o644); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}
	_, _, _ = r.Run(ctx, "helm", "--kube-context", cfg.KubeContext, "repo", "add", "argo", "https://argoproj.github.io/argo-helm")
	_, _, _ = r.Run(ctx, "helm", "--kube-context", cfg.KubeContext, "repo", "update", "argo")
	if _, serr, err := r.Run(ctx, "helm", "--kube-context", cfg.KubeContext,
		"upgrade", "--install", "argocd", "argo/argo-cd",
		"--version", cfg.ArgoCDChartVersion,
		"--namespace", "argocd", "--create-namespace",
		"-f", argoValsPath,
		"--set", "global.image.repository=quay.io/argoproj/argocd",
		"--set", "global.image.tag=v2.12.3",
		"--set", "global.image.imagePullPolicy=IfNotPresent",
		"--set", "server.extraArgs={--insecure}",
		"--wait", "--timeout", "10m"); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : installation Argo CD en échec : %v (%s)\n", err, strings.TrimSpace(serr))
		summary.AddFailed("Argo CD non installé")
		summary.PrintSummary(stdout, cfg)
		return 1
	}
	if _, serr, err := r.RunStdin(ctx, strings.NewReader(RenderArgoCDHTTPRoute(cfg)), "kubectl", cfg.KubectlArgs("apply", "-f", "-")...); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : HTTPRoute Argo CD : %v (%s)\n", err, strings.TrimSpace(serr))
		summary.AddFailed("HTTPRoute Argo CD en échec")
		summary.PrintSummary(stdout, cfg)
		return 1
	}
	summary.AddInstalled(fmt.Sprintf("Argo CD (chart %s)", cfg.ArgoCDChartVersion))

	// 9. Publication des dépôts Forgejo : platform-values, infra-gitops, apps-gitops, projets.
	_, _ = fmt.Fprintln(stdout, "\n=== Gouvernance et dépôts GitOps ===")
	if err := publishPlatformValuesRepo(ctx, cfg, r, workDir, nodeSubnet); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : publication platform-values : %v\n", err)
		summary.AddFailed("publication du dépôt platform-values")
		summary.PrintSummary(stdout, cfg)
		return 1
	}
	if err := publishInfraGitOpsRepo(ctx, cfg, r, workDir, nodeSubnet, false, stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : publication infra-gitops : %v\n", err)
		summary.AddFailed("publication du dépôt infra-gitops")
		summary.PrintSummary(stdout, cfg)
		return 1
	}
	if err := publishAppsGitOpsRepo(ctx, cfg, r, workDir, projects); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : publication apps-gitops : %v\n", err)
		summary.AddFailed("publication du dépôt apps-gitops")
		summary.PrintSummary(stdout, cfg)
		return 1
	}
	if err := ensureArgoCDAppsRepoSecret(ctx, cfg, r); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : secret repo-apps-gitops : %v\n", err)
		summary.AddFailed("secret Argo CD repo-apps-gitops")
		summary.PrintSummary(stdout, cfg)
		return 1
	}
	if err := reconcileProjectRepositories(ctx, cfg, r, projects); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : publication dépôts projets : %v\n", err)
		summary.AddFailed("publication des dépôts projets")
		summary.PrintSummary(stdout, cfg)
		return 1
	}
	summary.AddConfigured("dépôts GitOps (platform-values, infra-gitops, apps-gitops, projets) publiés et protégés")

	// 9b. Attente des services déployés par Argo CD (Woodpecker + agent MCA) sur cluster réel.
	if err := waitForArgoCDWorkloads(ctx, cfg, r, clusterIP, stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : Woodpecker via Argo CD : %v\n", err)
		summary.AddFailed("déploiement Woodpecker via Argo CD")
		summary.PrintSummary(stdout, cfg)
		return 1
	}

	// 10. Déploiement mca-system (préserve l'état production/test s'il existe déjà).
	if err := deployMCASystem(ctx, cfg, r, projects); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : mca-system : %v\n", err)
		summary.AddFailed("déploiement mca-system")
		summary.PrintSummary(stdout, cfg)
		return 1
	}

	// 11. Initialisation SonarQube (attente UP + porte MCA + .local/secrets/sonar-token.txt).
	if err := initSonarQube(ctx, cfg, r, stdout); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : SonarQube : %v\n", err)
		summary.AddFailed("initialisation SonarQube")
		summary.PrintSummary(stdout, cfg)
		return 1
	}
	summary.AddConfigured("SonarQube initialisé (porte MCA + jeton local)")

	// 12. Contrôle registre (pull sur les nœuds) + isolation réseau.
	if okNodes, totNodes, err := testRegistryPull(ctx, cfg, r, stdout, stderr); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : registre local : %v\n", err)
		summary.AddFailed(fmt.Sprintf("pull depuis le registre local en échec (%d/%d nœuds)", okNodes, totNodes))
	} else {
		summary.AddTested(fmt.Sprintf("pull registre local vérifié sur %d/%d nœuds", okNodes, totNodes))
	}

	if !verifyNetworkIsolation(ctx, cfg, r, stdout, stderr) {
		_, _ = fmt.Fprintln(stderr, "Erreur : isolation réseau des workers non conforme")
		summary.AddFailed("isolation réseau des workers non conforme")
	} else {
		summary.AddTested(fmt.Sprintf("NetworkPolicy workers %s vérifiée", cfg.Platform))
	}

	// 13. Préflight LLM (code 3 = oMLX indisponible -> non bloquant pour l'installation).
	if !cfg.SkipLLMPreflight {
		llmRC, llmMsg := PreflightLLM(ctx, cfg, r, stdout, stderr)
		switch llmRC {
		case 0:
			summary.AddTested("préflight IA (oMLX) réussi")
		case 3:
			summary.AddSkipped("préflight IA (oMLX) : " + llmMsg)
		default:
			summary.AddFailed("préflight IA (oMLX) en échec : " + llmMsg)
		}
	}

	// 14. Une plateforme installée reste disponible si elle attend le jeton Woodpecker.
	err = runFinalizeInternal(ctx, cfg, r, projects, summary, stdin, stdout, stderr)
	pauseReapplied := err == nil
	if err != nil && !errors.Is(err, errWoodpeckerPending) {
		_, _ = fmt.Fprintf(stderr, "Erreur : finalisation : %v\n", err)
		summary.AddFailed("finalisation Woodpecker en échec")
	}

	if !pauseReapplied {
		reapplyPause(ctx, cfg, r, stdout, stderr)
	}
	RunTrimNodes(ctx, cfg, r, stdout, stderr)

	// 15. Enregistrement du reçu de propriété du dossier (C-117).
	if err := PublishOwner(ctx, cfg, r, "installed"); err != nil {
		_, _ = fmt.Fprintf(stderr, "  ! avertissement reçu de propriété : %v\n", err)
	}

	summary.PrintSummary(stdout, cfg)
	if len(summary.Failed) > 0 {
		return 1
	}
	return 0
}
