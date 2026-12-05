package ops

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/platform/day0"
	"github.com/brainztorm/mca/code/internal/platform/projects"
	"go.yaml.in/yaml/v3"
)

var (
	publicPreviewRe = regexp.MustCompile(`^demo-mcs-public-pr[0-9]+-r[0-9]+$`)
	mcaCommitRe     = regexp.MustCompile(`^Mca-Commit: [0-9a-f]{7,40}$`)
	publicWorkerRe  = regexp.MustCompile(`^(repair|ui)-demo-mcs-public-[1-9][0-9]*-[0-9a-f]{12}$`)
	isoFracRe       = regexp.MustCompile(`\.[0-9]+`)
	isoOffsetRe     = regexp.MustCompile(`^(.*)([+-])([0-9]{2}):?([0-9]{2})$`)
)

func parseISOTimestamp(raw string) (int64, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, false
	}
	s = isoFracRe.ReplaceAllString(s, "")
	if strings.HasSuffix(s, "Z") {
		t, err := time.Parse("2006-01-02T15:04:05Z", s)
		if err != nil {
			return 0, false
		}
		return t.Unix(), true
	}
	if m := isoOffsetRe.FindStringSubmatch(s); len(m) == 5 {
		t, err := time.Parse("2006-01-02T15:04:05Z", m[1]+"Z")
		if err != nil {
			return 0, false
		}
		hh, errH := strconv.Atoi(m[3])
		mm, errM := strconv.Atoi(m[4])
		if errH != nil || errM != nil {
			return 0, false
		}
		delta := int64(hh*3600 + mm*60)
		if m[2] == "+" {
			return t.Unix() - delta, true
		}
		return t.Unix() + delta, true
	}
	return 0, false
}

func (o operation) recetteSleepDuration(defaultSec int) time.Duration {
	if raw := strings.TrimSpace(o.getenv("RECETTE_ATTENTE_SECONDES")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
			return time.Duration(n) * time.Second
		}
	}
	return time.Duration(defaultSec) * time.Second
}

// recetteT0 lit l'horloge HTTP de Forgejo (en-tête Date de /api/healthz), avec repli sur l'horloge locale (H192).
func (c *resetHTTPClient) recetteT0() int64 {
	res := runExec(18*time.Second, nil, nil, "curl", "-sI", "-m", "15", "http://"+c.forgejoHost+"/api/healthz")
	if res.Err == nil && res.Stdout != "" {
		for _, line := range strings.Split(strings.ReplaceAll(res.Stdout, "\r", ""), "\n") {
			if len(line) >= 6 && strings.EqualFold(line[:6], "date: ") {
				val := strings.TrimSpace(line[6:])
				if t, err := http.ParseTime(val); err == nil {
					return t.Unix()
				}
				break
			}
		}
	}
	return time.Now().Unix()
}

func (o operation) recetteDirectory(root string) string {
	return projects.RecetteDirectory(root, o.getenv("RECETTE_DIR"))
}

func (c *resetHTTPClient) recetteClosedRepos(root string) []string {
	repos, _ := projects.ClosedRepos(c.recetteDirectory(root), c.platformValuesRepo)
	return slices.DeleteFunc(repos, func(name string) bool { return name == "mca" })
}

func (c *resetHTTPClient) depotAutorise(root, name string) error {
	return projects.AuthorizeRepo(c.recetteDirectory(root), c.platformValuesRepo, name)
}

// buildProtectedSonarSetYAML construit l'ensemble des projets SonarQube protégés depuis le parseur YAML (H192).
func buildProtectedSonarSetYAML(root string, recetteSet map[string]bool) map[string]bool {
	prot := map[string]bool{
		"mca":          true,
		"ci-admin_mca": true,
	}
	names, err := projects.ProjectNames(filepath.Join(root, "config", "projects.yaml"))
	if err != nil {
		return prot
	}
	for _, name := range names {
		if name != "" && name != "demo-app" && !recetteSet[name] {
			prot[name] = true
		}
	}
	return prot
}

func (c *resetHTTPClient) gitAuthHeader(user, pass string) string {
	return "http.extraHeader=Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte(user+":"+pass))
}

func (c *resetHTTPClient) gitControllerCreds(ctxName string) (string, string) {
	tokRes := c.kubectl(ctxName, 8*time.Second, "-n", "mca-system", "get", "secret", "mca-forgejo-token",
		"-o", "jsonpath={.data.token}")
	if tokRes.Err == nil && strings.TrimSpace(tokRes.Stdout) != "" {
		if dec, err := base64.StdEncoding.DecodeString(strings.TrimSpace(tokRes.Stdout)); err == nil && len(dec) > 0 {
			return c.controllerUsr, strings.TrimSpace(string(dec))
		}
	}
	return c.adminUser, c.adminPass
}

func (c *resetHTTPClient) sonarUp() bool {
	code, body := c.curlSplitHTTP("http://" + c.sonarHost + "/api/system/status")
	return code == 200 && strings.Contains(body, `"status":"UP"`)
}

func (c *resetHTTPClient) sonarWait(stdout io.Writer) error {
	if c.sonarUp() {
		return nil
	}
	limit := c.platformSeconds("RECETTE_SONAR_ATTENTE_SECONDES", 300)
	if limit <= 0 {
		limit = 300
	}
	_, _ = fmt.Fprintf(stdout, "  SonarQube ne répond pas encore (il redémarre en 1 à 3 min après une panne simulée) : attente de %d s au plus\n", limit)
	deadline := time.Now().Add(time.Duration(limit) * time.Second)
	step := c.recetteSleepDuration(1)
	if step <= 0 {
		step = 10 * time.Millisecond
	}
	for i := 0; ; i++ {
		if c.sonarUp() {
			return nil
		}
		if !time.Now().Before(deadline) || i >= limit {
			return fmt.Errorf("délai dépassé en attendant : SonarQube (http://%s/api/system/status : UP)", c.sonarHost)
		}
		time.Sleep(step)
	}
}

func (c *resetHTTPClient) sonarDeleteProjectKeys(proj string, stdout io.Writer) error {
	if err := c.sonarWait(stdout); err != nil {
		return err
	}
	sCode, items := c.sonarSearch(proj)
	if sCode != 200 {
		return fmt.Errorf("SonarQube : liste des projets impossible (HTTP %d) : les projets %s* ne sont pas supprimés", sCode, proj)
	}
	prRe := regexp.MustCompile(`^` + regexp.QuoteMeta(proj) + `(-pr[0-9]+)?$`)
	for _, it := range items {
		if !prRe.MatchString(it.Key) {
			continue
		}
		dCode := c.sonarDelete(it.Key)
		if dCode != 200 && dCode != 204 && dCode != 404 {
			return fmt.Errorf("SonarQube : suppression du projet SonarQube %s refusée (HTTP %d)", it.Key, dCode)
		}
		_, _ = fmt.Fprintf(stdout, "  ✔ projet SonarQube %s supprimé\n", it.Key)
	}
	return nil
}

func (c *resetHTTPClient) wpEnregistrementRetirer(repoFull string, stdout io.Writer) (removed bool, err error) {
	if c.wpToken == "" {
		return false, fmt.Errorf("jeton Woodpecker absent ou refusé : l'enregistrement de %s n'est pas retiré et rien n'est supprimé", repoFull)
	}
	wpCode, wpBody := c.wpReq("GET", "/repos/lookup/"+repoFull)
	switch wpCode {
	case 200:
		var wpRepo struct {
			ID int64 `json:"id"`
		}
		if json.Unmarshal([]byte(wpBody), &wpRepo) != nil || wpRepo.ID == 0 {
			return false, fmt.Errorf("enregistrement Woodpecker de %s illisible : rien n'est supprimé", repoFull)
		}
		delCode, _ := c.wpReq("DELETE", fmt.Sprintf("/repos/%d?remove=true", wpRepo.ID))
		if delCode != 200 && delCode != 204 && delCode != 404 {
			return false, fmt.Errorf("retrait de l'enregistrement Woodpecker %d de %s -> HTTP %d : rien d'autre n'est supprimé", wpRepo.ID, repoFull, delCode)
		}
		chkCode, _ := c.wpReq("GET", "/repos/lookup/"+repoFull)
		if chkCode != 404 {
			return false, fmt.Errorf("enregistrement Woodpecker de %s encore lisible (HTTP %d) après son retrait : rien d'autre n'est supprimé", repoFull, chkCode)
		}
		_, _ = fmt.Fprintf(stdout, "  ✔ enregistrement Woodpecker %d de %s supprimé (pipelines compris, confirmé par un 404)\n", wpRepo.ID, repoFull)
		return true, nil
	case 404:
		_, _ = fmt.Fprintf(stdout, "  ✔ aucun enregistrement Woodpecker pour %s\n", repoFull)
		return false, nil
	default:
		return false, fmt.Errorf("service Woodpecker injoignable pour %s (HTTP %d) : rien n'est supprimé", repoFull, wpCode)
	}
}

func (o operation) publicWorkersJobs(ctxName string) ([]string, error) {
	res := o.kubectl(ctxName, 10*time.Second, "-n", "mca-workers", "get", "jobs",
		"-l", "app.kubernetes.io/part-of=mca,mca.io/worker-kind in (repair,ui)",
		"-o", `jsonpath={range .items[*]}{.metadata.name}{"\t"}{.metadata.labels.mca\.io/worker-kind}{"\n"}{end}`)
	if res.Err != nil {
		return nil, res.Err
	}
	var out []string
	for _, line := range strings.Split(res.Stdout, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			continue
		}
		if (parts[1] == "repair" || parts[1] == "ui") && publicWorkerRe.MatchString(parts[0]) {
			out = append(out, parts[0])
		}
	}
	return out, nil
}

// projectTracesReset relève toutes les traces d'un projet (parité `recette_traces`, H186/H188/H193).
func (o operation) projectTracesReset(ctxName, projectsFile string, c *resetHTTPClient, name string) []string {
	var traces []string
	if has, err := projects.ContractHas(name, projectsFile); err == nil && has {
		traces = append(traces, "contrat dans config/projects.yaml")
	}
	repo := c.adminUser + "/" + name
	if code, _ := c.fjReq("GET", "/repos/"+repo); code == 200 {
		traces = append(traces, "dépôt Forgejo")
	}
	if code, _ := c.fjReq("GET", fmt.Sprintf("/repos/%s/apps-gitops/contents/bases/%s", c.adminUser, name)); code == 200 {
		traces = append(traces, "base GitOps")
	}
	if valData, ok := o.readCMData(ctxName, "mca-validated-projects"); ok {
		var vals []string
		if json.Unmarshal([]byte(valData["projects"]), &vals) == nil && slices.Contains(vals, name) {
			traces = append(traces, "projet validé")
		}
	}
	if res := o.kubectl(ctxName, 6*time.Second, "get", "ns", name+"-prod"); res.Err == nil {
		traces = append(traces, fmt.Sprintf("namespace %s-prod", name))
	}
	if c.wpToken != "" {
		wpCode, _ := c.wpReq("GET", "/repos/lookup/"+repo)
		switch wpCode {
		case 200:
			traces = append(traces, "enregistrement Woodpecker")
		case 404:
		default:
			traces = append(traces, fmt.Sprintf("Woodpecker non vérifiable (HTTP %d)", wpCode))
		}
	} else {
		traces = append(traces, "Woodpecker non vérifiable (jeton absent ou refusé)")
	}
	sCode, sItems := c.sonarSearch(name)
	if sCode == 200 {
		prRe := regexp.MustCompile(`^` + regexp.QuoteMeta(name) + `(-pr[0-9]+)?$`)
		for _, it := range sItems {
			if prRe.MatchString(it.Key) {
				traces = append(traces, "projet SonarQube "+it.Key)
			}
		}
	} else {
		traces = append(traces, "SonarQube non vérifiable (liste des projets impossible)")
	}
	if rawState, err := o.controllerStateRaw(ctxName); err == nil && rawState != "" {
		var parsed struct {
			Tasks map[string]struct {
				Repo    string `json:"repo"`
				Project string `json:"project"`
			} `json:"tasks"`
		}
		if json.Unmarshal([]byte(rawState), &parsed) != nil {
			traces = append(traces, "état du contrôleur illisible")
		} else {
			count := 0
			for _, t := range parsed.Tasks {
				if t.Repo == repo || t.Project == name {
					count++
				}
			}
			if count > 0 {
				traces = append(traces, fmt.Sprintf("%d tâche(s) du contrôleur", count))
			}
		}
	} else {
		traces = append(traces, "état du contrôleur illisible")
	}
	if name == "demo-mcs-public" {
		if jobs, err := o.publicWorkersJobs(ctxName); err == nil {
			for _, j := range jobs {
				traces = append(traces, "Job de démonstration "+j)
			}
		} else {
			traces = append(traces, "Jobs de démonstration non vérifiables")
		}
	}
	return traces
}

// removeProjectFromAppsGitopsStrict retire un projet d'apps-gitops en propageant toute erreur git (H189).
func removeProjectFromAppsGitopsStrict(ctxName string, c *resetHTTPClient, proj string, stdout io.Writer) error {
	user, pass := c.gitControllerCreds(ctxName)
	tmpDir, err := os.MkdirTemp("", "mca-gitops-rm-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()
	repoDir := filepath.Join(tmpDir, "repo")
	remote := url.URL{Scheme: "http", Host: c.forgejoHost, Path: "/" + c.adminUser + "/apps-gitops.git"}
	repoURL := remote.String()
	authHeader := c.gitAuthHeader(user, pass)
	if res := c.capture(context.Background(), 30*time.Second, nil, nil, "git", "-c", authHeader, "clone", "-q", repoURL, repoDir); res.Err != nil {
		return fmt.Errorf("git clone apps-gitops : code de sortie %d", res.ExitCode)
	}
	changed := false
	for _, rel := range []string{filepath.Join("bases", proj), filepath.Join("production", proj)} {
		p := filepath.Join(repoDir, rel)
		if _, err := os.Stat(p); err == nil {
			_ = os.RemoveAll(p)
			changed = true
		}
	}
	previewsDir := filepath.Join(repoDir, "previews")
	if entries, err := os.ReadDir(previewsDir); err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			if proj == "demo-mcs-public" {
				if publicPreviewRe.MatchString(e.Name()) {
					_ = os.RemoveAll(filepath.Join(previewsDir, e.Name()))
					changed = true
				}
			} else if strings.Contains(e.Name(), proj) {
				_ = os.RemoveAll(filepath.Join(previewsDir, e.Name()))
				changed = true
			}
		}
	}
	if !changed {
		_, _ = fmt.Fprintln(stdout, "  ✔ apps-gitops : rien à changer")
		return nil
	}
	if res := c.capture(context.Background(), 10*time.Second, nil, nil, "git", "-C", repoDir, "config", "user.name", user); res.Err != nil {
		return fmt.Errorf("git config user.name apps-gitops : code de sortie %d", res.ExitCode)
	}
	if res := c.capture(context.Background(), 10*time.Second, nil, nil, "git", "-C", repoDir, "config", "user.email", user+"@example.local"); res.Err != nil {
		return fmt.Errorf("git config user.email apps-gitops : code de sortie %d", res.ExitCode)
	}
	if res := c.capture(context.Background(), 10*time.Second, nil, nil, "git", "-C", repoDir, "add", "-A"); res.Err != nil {
		return fmt.Errorf("git add apps-gitops : code de sortie %d", res.ExitCode)
	}
	if diffRes := c.capture(context.Background(), 10*time.Second, nil, nil, "git", "-C", repoDir, "diff", "--cached", "--quiet"); diffRes.Err == nil {
		_, _ = fmt.Fprintln(stdout, "  ✔ apps-gitops : rien à changer")
		return nil
	}
	msg := fmt.Sprintf("recette(%s): retrait de la base, de la production et des préproductions", proj)
	if res := c.capture(context.Background(), 15*time.Second, nil, nil, "git", "-C", repoDir, "commit", "-q", "-m", msg); res.Err != nil {
		return fmt.Errorf("git commit apps-gitops : code de sortie %d", res.ExitCode)
	}
	if res := c.capture(context.Background(), 30*time.Second, nil, nil, "git", "-C", repoDir, "-c", authHeader, "push", "-q", repoURL, "main"); res.Err != nil {
		return fmt.Errorf("git push apps-gitops : code de sortie %d", res.ExitCode)
	}
	_, _ = fmt.Fprintf(stdout, "  ✔ apps-gitops : %s\n", msg)
	return nil
}

func (o operation) controllerForgetProjectWithBody(ctxName, proj, reason string) (string, error) {
	payload, err := json.Marshal(struct {
		Project string `json:"project"`
		Reason  string `json:"reason"`
	}{Project: proj, Reason: reason})
	if err != nil {
		return "", err
	}
	script := `wget -q -O - --header "Authorization: Bearer $MCA_API_TOKEN" --header 'Content-Type: application/json' --post-data ` +
		shSingleQuote(string(payload)) + ` http://127.0.0.1:8000/api/admin/forget-project`
	res := o.kubectl(ctxName, 15*time.Second, "-n", "mca-system", "exec", "deploy/mca-controller",
		"-c", "controller", "--", "sh", "-c", script)
	return strings.TrimSpace(res.Stdout), res.Err
}

func projectsHaveAnyUI(projectsFile string) bool {
	raw, err := os.ReadFile(projectsFile)
	if err != nil {
		return true
	}
	var doc struct {
		Projects []struct {
			UI map[string]yaml.Node `yaml:"ui"`
		} `yaml:"projects"`
	}
	if yaml.Unmarshal(raw, &doc) != nil {
		return true
	}
	for _, p := range doc.Projects {
		if len(p.UI) > 0 {
			return true
		}
	}
	return false
}

func buildDay0ConfigForReset(cfg *FolderConfig) *day0.Config {
	return (operation{}).buildDay0ConfigForReset(cfg)
}

func (o operation) buildDay0ConfigForReset(cfg *FolderConfig) *day0.Config {
	envMap := o.environment()
	envMap["CLUSTER_NAME"] = cfg.ClusterName
	envMap["KUBE_CONTEXT"] = cfg.KubeContext
	opts := &day0.Options{RootDir: cfg.PlatformDir}
	if loaded, err := day0.LoadConfig(opts, envMap); err == nil {
		// Les appels délégués au Day-0 doivent viser les mêmes services que le client de remise à zéro.
		loaded.ForgejoHost = o.envValue(cfg.PlatformDir, "FORGEJO_HOST", loaded.ForgejoHost)
		loaded.WoodpeckerHost = o.envValue(cfg.PlatformDir, "WOODPECKER_HOST", loaded.WoodpeckerHost)
		loaded.SonarQubeHost = o.envValue(cfg.PlatformDir, "SONARQUBE_HOST", loaded.SonarQubeHost)
		loaded.KubeContext = cfg.KubeContext
		loaded.KubeCacheDir = DefaultKubeCacheDir
		return loaded
	}
	return &day0.Config{
		RootDir:            cfg.PlatformDir,
		ClusterName:        cfg.ClusterName,
		KubeContext:        cfg.KubeContext,
		KubeCacheDir:       DefaultKubeCacheDir,
		AdminUser:          o.envValue(cfg.PlatformDir, "ADMIN_USER", "ci-admin"),
		AdminEmail:         o.envValue(cfg.PlatformDir, "ADMIN_EMAIL", "ci-admin@example.local"),
		AdminPass:          o.loadResetSecret(cfg.PlatformDir, "FORGEJO_ADMIN_PASSWORD", "ChangeMe123!"),
		ControllerUser:     o.envValue(cfg.PlatformDir, "CONTROLLER_USER", "mca-controller"),
		ForgejoHost:        o.envValue(cfg.PlatformDir, "FORGEJO_HOST", "forgejo.mca.local"),
		WoodpeckerHost:     o.envValue(cfg.PlatformDir, "WOODPECKER_HOST", "woodpecker.mca.local"),
		PlatformValuesRepo: o.envValue(cfg.PlatformDir, "PLATFORM_VALUES_REPO", "platform-values"),
		InfraCheckContext:  o.envValue(cfg.PlatformDir, "INFRA_CHECK_CONTEXT", "ci/woodpecker/pr/lint"),
		ProjectsConfigFile: filepath.Join(cfg.PlatformDir, "config", "projects.yaml"),
		Env:                envMap,
	}
}

func (o operation) applyRenovateConfigFromProjects(ctxName, clusterName, projectsFile string) error {
	projects, err := day0.LoadProjectsMinimal(projectsFile)
	if err != nil {
		return err
	}
	day0Cfg := &day0.Config{
		ClusterName:  clusterName,
		KubeContext:  ctxName,
		KubeCacheDir: DefaultKubeCacheDir,
	}
	rendered, err := day0.RenderRenovateConfig(context.Background(), day0Cfg, day0CommandRunner{o.commands}, projects)
	if err != nil {
		return err
	}
	cmObj, _ := json.Marshal(struct {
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
		Metadata: struct {
			Name      string `json:"name"`
			Namespace string `json:"namespace"`
		}{Name: "renovate-config", Namespace: "mca-system"},
		Data: map[string]string{"config.json": rendered},
	})
	if res := o.captureCommand(15*time.Second, nil, strings.NewReader(string(cmObj)),
		"kubectl", "--context", ctxName, "--cache-dir", DefaultKubeCacheDir, "apply", "-f", "-"); res.Err != nil {
		return fmt.Errorf("mise à jour de renovate-config impossible : %w", res.Err)
	}
	return nil
}

// removeProjectInReset retire intégralement un projet de recette dans le cluster (H187, H188, H189).
func (o operation) removeProjectInReset(cfg *FolderConfig, c *resetHTTPClient, proj string, stdout, stderr io.Writer) error {
	if err := c.depotAutorise(cfg.PlatformDir, proj); err != nil {
		return err
	}
	ctxName := cfg.KubeContext
	projectsFile := filepath.Join(cfg.PlatformDir, "config", "projects.yaml")
	repoFull := c.adminUser + "/" + proj

	_, _ = fmt.Fprintf(stdout, "\n==> Retrait du projet %s\n", proj)
	o.platformMilestone(stdout, "retrait-projet", fmt.Sprintf("L'ancienne application de démonstration %s est retirée (dépôt, PR, pipelines, analyses, production)", proj))

	if _, err := c.wpEnregistrementRetirer(repoFull, stdout); err != nil {
		return err
	}

	changed := false
	if fjCode, _ := c.fjReq("GET", "/repos/"+repoFull); fjCode == 200 {
		delCode, _ := c.fjReq("DELETE", "/repos/"+repoFull)
		if delCode != 204 && delCode != 404 {
			return fmt.Errorf("suppression Forgejo de %s -> HTTP %d", repoFull, delCode)
		}
		_, _ = fmt.Fprintf(stdout, "  ✔ dépôt Forgejo %s supprimé (PR et issues comprises)\n", repoFull)
		changed = true
	} else {
		_, _ = fmt.Fprintf(stdout, "  ✔ dépôt Forgejo %s déjà absent\n", repoFull)
	}

	if err := removeProjectFromAppsGitopsStrict(ctxName, c, proj, stdout); err != nil {
		return err
	}

	if valData, ok := o.readCMData(ctxName, "mca-validated-projects"); ok {
		var vals []string
		if json.Unmarshal([]byte(valData["projects"]), &vals) == nil && slices.Contains(vals, proj) {
			filtered := make([]string, 0, len(vals))
			for _, v := range vals {
				if v != proj {
					filtered = append(filtered, v)
				}
			}
			rawVals, _ := json.Marshal(filtered)
			patch, _ := json.Marshal(struct {
				Data map[string]string `json:"data"`
			}{Data: map[string]string{"projects": string(rawVals)}})
			if res := o.kubectl(ctxName, 10*time.Second, "-n", "mca-system", "patch", "configmap", "mca-validated-projects",
				"--type", "merge", "-p", string(patch)); res.Err != nil {
				return fmt.Errorf("retrait de %s des projets validés impossible : %w", proj, res.Err)
			}
			_, _ = fmt.Fprintf(stdout, "  ✔ %s retiré des projets validés\n", proj)
			changed = true
		}
	}

	if err := c.sonarDeleteProjectKeys(proj, stdout); err != nil {
		return err
	}

	forgetRaw, forgetErr := o.controllerForgetProjectWithBody(ctxName, proj, "retrait du projet de recette")
	var forgetResp struct {
		Forgotten *struct {
			Tasks int `json:"tasks"`
			Files int `json:"files"`
		} `json:"forgotten"`
	}
	if forgetErr == nil && json.Unmarshal([]byte(forgetRaw), &forgetResp) == nil && forgetResp.Forgotten != nil {
		_, _ = fmt.Fprintf(stdout, "  ✔ contrôleur : projet %s oublié (%d tâche(s), %d copie(s) du code effacée(s), arrêt et dettes effacés)\n",
			proj, forgetResp.Forgotten.Tasks, forgetResp.Forgotten.Files)
	} else {
		_, _ = fmt.Fprintf(stderr, "  ⚠ contrôleur : impossible de faire oublier %s (image du contrôleur antérieure à MCA-340 ? cycle court conseillé) ; la vérification finale le dira\n", proj)
	}

	removedDecl, _, declErr := projects.ContractWithdrawDeclaration(proj, projectsFile, stdout)
	if declErr != nil {
		return declErr
	}
	if removedDecl {
		_, _ = fmt.Fprintf(stdout, "  ✔ déclaration de %s retirée de %s\n", proj, projectsFile)
		changed = true
	}

	if changed {
		if proj != "demo-mcs-public" {
			if err := o.applyRenovateConfigFromProjects(ctxName, cfg.ClusterName, projectsFile); err != nil {
				return err
			}
		}
		if proj == "demo-mcs-ui" && !projectsHaveAnyUI(projectsFile) {
			_ = o.kubectl(ctxName, 15*time.Second, "-n", "mca-system", "set", "env", "deployment/mca-controller", "MCA_IMAGE_UI_RUNNER-")
		}
		day0Cfg := o.buildDay0ConfigForReset(cfg)
		if err := day0.ApplyLocalContractBestEffort(context.Background(), day0Cfg, day0CommandRunner{o.commands}, projectsFile, false, stdout, stderr); err != nil {
			return err
		}
		if res := o.kubectl(ctxName, 15*time.Second, "-n", "mca-system", "rollout", "restart", "deployment/mca-controller"); res.Err != nil {
			return fmt.Errorf("redémarrage du contrôleur impossible : %w", res.Err)
		}
		if res := o.kubectl(ctxName, 310*time.Second, "-n", "mca-system", "rollout", "status", "deployment/mca-controller", "--timeout=300s"); res.Err != nil {
			return errors.New("le contrôleur ne redevient pas prêt")
		}
		if !o.waitControllerHealthy(ctxName) {
			return errors.New("délai dépassé en attendant : healthz du contrôleur")
		}
		if proj == "demo-mcs-public" {
			_, _ = fmt.Fprintln(stdout, "  ✔ contrat des projets rechargé, contrôleur redémarré")
		} else {
			_, _ = fmt.Fprintln(stdout, "  ✔ contrat des projets et configuration Renovate rechargés, contrôleur redémarré")
		}
	}

	// Attente de la disparition du namespace <proj>-prod par Argo CD (jamais de delete ns direct, H188).
	nsLimit := o.platformSeconds("RECETTE_ATTENTE_NS_SECONDES", 300)
	if res := o.kubectl(ctxName, 6*time.Second, "get", "ns", proj+"-prod"); res.Err == nil {
		deadline := time.Now().Add(time.Duration(nsLimit) * time.Second)
		step := o.recetteSleepDuration(5)
		if step <= 0 {
			step = 50 * time.Millisecond
		}
		gone := false
		for time.Now().Before(deadline) {
			time.Sleep(step)
			if gRes := o.kubectl(ctxName, 6*time.Second, "get", "ns", proj+"-prod"); gRes.Err != nil {
				gone = true
				break
			}
		}
		if !gone {
			_, _ = fmt.Fprintf(stderr, "  ⚠ namespace %s-prod encore présent (Argo CD le supprime à la prochaine synchronisation)\n", proj)
		}
	}

	traces := o.projectTracesReset(ctxName, projectsFile, c, proj)
	if proj == "demo-mcs-public" && (forgetErr != nil || forgetResp.Forgotten == nil) {
		traces = append(traces, "oubli du projet par le contrôleur non confirmé")
	}
	if len(traces) > 0 {
		for _, tr := range traces {
			_, _ = fmt.Fprintf(stderr, "  ✗ il reste : %s\n", tr)
		}
		return fmt.Errorf("NO-GO : il reste des traces du projet %s (ci-dessus). Relancez la même commande une fois la cause corrigée", proj)
	}
	_, _ = fmt.Fprintf(stdout, "  ✔ GO : il ne reste rien du projet %s (contrat, dépôt Forgejo, enregistrement Woodpecker, base GitOps, projets SonarQube, tâches du contrôleur, namespace). Contrôle conseillé : mca-platform day0 --verify\n", proj)
	return nil
}

func countFilesInDir(dir string) int {
	n := 0
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			n++
		}
		return nil
	})
	return n
}

func (c *resetHTTPClient) attendreBrancheMain(name string, attempts int) bool {
	if attempts <= 0 {
		attempts = 15
	}
	step := c.recetteSleepDuration(1)
	for i := 1; i <= attempts; i++ {
		if code, _ := c.fjReq("GET", fmt.Sprintf("/repos/%s/%s/branches/main", c.adminUser, name)); code == 200 {
			return true
		}
		if i < attempts && step > 0 {
			time.Sleep(step)
		}
	}
	return false
}

// demoAppANeuf recrée demo-app avec le même code de main, un seul commit, sans historique et réenregistré (H190).
func (o operation) demoAppANeuf(cfg *FolderConfig, c *resetHTTPClient, pauseGuard *renovatePauseGuard, stdout, stderr io.Writer) error {
	ctxName := cfg.KubeContext
	repoFull := c.adminUser + "/demo-app"
	_, _ = fmt.Fprintln(stdout, "\n==> Remise à neuf de demo-app (code de main conservé, historique de test effacé)")
	o.platformMilestone(stdout, "demo-app-neuf", "demo-app est recréée à neuf (même code, aucun historique)")

	tmpDir, err := os.MkdirTemp("", "mca-demo-app-neuf-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()
	repoDir := filepath.Join(tmpDir, "repo")
	remoteURL := fmt.Sprintf("http://%s/%s.git", c.forgejoHost, repoFull)
	authHeader := c.gitAuthHeader(c.adminUser, c.adminPass)
	if res := o.captureCommand(30*time.Second, nil, nil, "git", "-c", authHeader, "clone", "-q", remoteURL, repoDir); res.Err != nil {
		return errors.New("copie de demo-app impossible : rien n'a été supprimé")
	}
	_ = os.RemoveAll(filepath.Join(repoDir, ".git"))
	if st, err := os.Stat(filepath.Join(repoDir, "package.json")); err != nil || st.IsDir() {
		return errors.New("copie de demo-app incomplète : rien n'a été supprimé")
	}
	_, _ = fmt.Fprintf(stdout, "  ✔ code actuel de demo-app/main mis de côté (%d fichiers)\n", countFilesInDir(repoDir))

	if err := pauseGuard.pause(); err != nil {
		return err
	}
	defer pauseGuard.resume()

	if _, err := c.wpEnregistrementRetirer(repoFull, stdout); err != nil {
		return err
	}

	delCode, _ := c.fjReq("DELETE", "/repos/"+repoFull)
	if delCode != 204 {
		return fmt.Errorf("suppression du dépôt demo-app refusée (HTTP %d)", delCode)
	}
	_, _ = fmt.Fprintln(stdout, "  ✔ dépôt demo-app supprimé (PR, issues, commentaires)")

	if err := c.sonarDeleteProjectKeys("demo-app", stdout); err != nil {
		return err
	}

	if _, err := o.controllerForgetProjectWithBody(ctxName, "demo-app", "remise à zéro de la recette"); err == nil {
		_, _ = fmt.Fprintln(stdout, "  ✔ contrôleur : tâches et dettes de demo-app oubliées")
	} else {
		_, _ = fmt.Fprintln(stderr, "  ⚠ contrôleur : demo-app non oublié")
	}

	createBody, _ := json.Marshal(struct {
		Name          string `json:"name"`
		Description   string `json:"description"`
		Private       bool   `json:"private"`
		DefaultBranch string `json:"default_branch"`
	}{
		Name:          "demo-app",
		Description:   "Application de démonstration de la boucle MCA",
		Private:       false,
		DefaultBranch: "main",
	})
	crCode, _ := c.fjReqJSON("POST", "/user/repos", string(createBody))
	if crCode != 201 {
		return fmt.Errorf("création du dépôt demo-app refusée (HTTP %d)", crCode)
	}

	if err := o.gitInitCommitPush(repoDir, c.adminUser, c.adminEmail,
		[]string{"feat: demo-app, état de départ de la recette (code de main conservé, historique de test effacé)"},
		authHeader, remoteURL); err != nil {
		return errors.New("poussée de demo-app impossible : relancez mca-platform day0 --add-project demo-app après avoir poussé le code")
	}
	_, _ = fmt.Fprintln(stdout, "  ✔ demo-app recréé : un seul commit, même code")

	if !c.attendreBrancheMain("demo-app", 15) {
		return errors.New("branche main de demo-app toujours invisible dans Forgejo : relancez mca-platform day0 --add-project demo-app")
	}

	if err := o.reregisterDemoApp(cfg, stderr); err != nil {
		return err
	}
	_, _ = fmt.Fprintln(stdout, "  ✔ demo-app réenregistré dans la chaîne (protections, Woodpecker, surveillance Renovate)")

	if pauseGuard.isNested() {
		_ = o.kubectl(ctxName, 15*time.Second, "-n", "mca-system", "patch", "cronjob", "renovate", "-p", `{"spec":{"suspend":true}}`)
	}
	return nil
}

func (o operation) gitInitCommitPush(repoDir, user, email string, messages []string, authHeader, remoteURL string) error {
	if res := o.captureCommand(15*time.Second, nil, nil, "git", "-C", repoDir, "init", "-q", "-b", "main"); res.Err != nil {
		return res.Err
	}
	if res := o.captureCommand(10*time.Second, nil, nil, "git", "-C", repoDir, "config", "user.name", user); res.Err != nil {
		return res.Err
	}
	if res := o.captureCommand(10*time.Second, nil, nil, "git", "-C", repoDir, "config", "user.email", email); res.Err != nil {
		return res.Err
	}
	if res := o.captureCommand(15*time.Second, nil, nil, "git", "-C", repoDir, "add", "-A"); res.Err != nil {
		return res.Err
	}
	commitArgs := []string{"-C", repoDir, "commit", "-q"}
	for _, m := range messages {
		if m != "" {
			commitArgs = append(commitArgs, "-m", m)
		}
	}
	if res := o.captureCommand(15*time.Second, nil, nil, "git", commitArgs...); res.Err != nil {
		return res.Err
	}
	if res := o.captureCommand(30*time.Second, nil, nil, "git", "-C", repoDir, "-c", authHeader, "push", "-q", "-u", remoteURL, "main"); res.Err != nil {
		return res.Err
	}
	return nil
}

func (o operation) reregisterDemoApp(cfg *FolderConfig, stderr io.Writer) error {
	var logBuf strings.Builder
	if day0Script := strings.TrimSpace(o.getenv("MCA_DAY0_SCRIPT")); day0Script != "" {
		rc := o.stream(15*time.Minute, []string{
			"CLUSTER_NAME=" + cfg.ClusterName,
			"KUBE_CONTEXT=" + cfg.KubeContext,
			"MCA_CONTRAT_LOCAL=1",
		}, nil, &logBuf, &logBuf, day0Script, "--add-project", "demo-app")
		if rc != 0 {
			writeTail(&logBuf, stderr, 20)
			return errors.New("réenregistrement de demo-app en échec (journal ci-dessus)")
		}
		return nil
	}
	envMap := o.environment()
	envMap["CLUSTER_NAME"] = cfg.ClusterName
	envMap["KUBE_CONTEXT"] = cfg.KubeContext
	envMap["MCA_CONTRAT_LOCAL"] = "1"
	envMap["MCA_CONTRACT_BEST_EFFORT"] = "1"
	rc := day0.RunDay0Context(context.Background(), []string{"--root", cfg.PlatformDir, "--add-project", "demo-app"}, envMap, day0CommandRunner{o.commands}, nil, &logBuf, &logBuf)
	if rc != 0 {
		writeTail(&logBuf, stderr, 20)
		return errors.New("réenregistrement de demo-app en échec (journal ci-dessus)")
	}
	return nil
}

func writeTail(src *strings.Builder, dst io.Writer, maxLines int) {
	lines := strings.Split(strings.TrimRight(src.String(), "\n"), "\n")
	if len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}
	for _, l := range lines {
		if l != "" {
			_, _ = fmt.Fprintln(dst, l)
		}
	}
}

// depotTraces relève les traces antérieures à t0 sur un dépôt de la liste fermée (H191, H193).
func depotTraces(root string, c *resetHTTPClient, name string, t0 int64) []string {
	if err := c.depotAutorise(root, name); err != nil {
		return []string{err.Error()}
	}
	repoFull := c.adminUser + "/" + name
	if code, _ := c.fjReq("GET", "/repos/"+repoFull); code != 200 {
		return nil
	}
	var traces []string

	// 1. Commits sur main avant t0 (au-delà du commit unique de départ)
	cmCode, cmBody := c.fjReq("GET", fmt.Sprintf("/repos/%s/commits?sha=main&limit=50&stat=false&verification=false&files=false", repoFull))
	switch cmCode {
	case 200:
		var commits []struct {
			Commit struct {
				Committer struct {
					Date string `json:"date"`
				} `json:"committer"`
			} `json:"commit"`
		}
		if json.Unmarshal([]byte(cmBody), &commits) != nil {
			traces = append(traces, repoFull+" : commits illisibles")
		} else {
			count := 0
			for _, cm := range commits {
				if ts, ok := parseISOTimestamp(cm.Commit.Committer.Date); ok && ts < t0 {
					count++
				}
			}
			if count > 1 {
				traces = append(traces, fmt.Sprintf("%s : %d commits antérieurs (au-delà du commit de départ)", repoFull, count))
			}
		}
	case 409:
		// dépôt vide : aucun commit
	default:
		traces = append(traces, fmt.Sprintf("%s : commits illisibles (HTTP %d)", repoFull, cmCode))
	}

	// 2. Pull requests créées avant t0
	prCode, prBody := c.fjReq("GET", fmt.Sprintf("/repos/%s/pulls?state=all&sort=oldest&limit=50", repoFull))
	if prCode == 200 {
		var prs []struct {
			CreatedAt string `json:"created_at"`
		}
		if json.Unmarshal([]byte(prBody), &prs) != nil {
			traces = append(traces, repoFull+" : PR illisibles")
		} else {
			count := 0
			for _, pr := range prs {
				if ts, ok := parseISOTimestamp(pr.CreatedAt); ok && ts < t0 {
					count++
				}
			}
			if count > 0 {
				traces = append(traces, fmt.Sprintf("%s : %d PR antérieure(s)", repoFull, count))
			}
		}
	} else {
		traces = append(traces, repoFull+" : PR illisibles")
	}

	// 3. Issues créées avant t0
	isCode, isBody := c.fjReq("GET", fmt.Sprintf("/repos/%s/issues?state=all&type=issues&sort=oldest&limit=50", repoFull))
	if isCode == 200 {
		var issues []struct {
			CreatedAt string `json:"created_at"`
		}
		if json.Unmarshal([]byte(isBody), &issues) != nil {
			traces = append(traces, repoFull+" : issues illisibles")
		} else {
			count := 0
			for _, is := range issues {
				if ts, ok := parseISOTimestamp(is.CreatedAt); ok && ts < t0 {
					count++
				}
			}
			if count > 0 {
				traces = append(traces, fmt.Sprintf("%s : %d issue(s) antérieure(s)", repoFull, count))
			}
		}
	} else {
		traces = append(traces, repoFull+" : issues illisibles")
	}

	// 4. Pipelines Woodpecker créés avant t0
	if c.wpToken != "" {
		wpCode, wpBody := c.wpReq("GET", "/repos/lookup/"+repoFull)
		switch wpCode {
		case 200:
			var wpRepo struct {
				ID int64 `json:"id"`
			}
			if json.Unmarshal([]byte(wpBody), &wpRepo) != nil || wpRepo.ID == 0 {
				traces = append(traces, repoFull+" : pipelines Woodpecker illisibles")
			} else {
				pCode, pBody := c.wpReq("GET", fmt.Sprintf("/repos/%d/pipelines?perPage=50", wpRepo.ID))
				if pCode != 200 {
					traces = append(traces, repoFull+" : pipelines Woodpecker illisibles")
				} else {
					var pipes []struct {
						Created int64 `json:"created"`
					}
					if json.Unmarshal([]byte(pBody), &pipes) != nil {
						traces = append(traces, repoFull+" : pipelines Woodpecker illisibles")
					} else {
						count := 0
						for _, p := range pipes {
							if p.Created < t0 {
								count++
							}
						}
						if count > 0 {
							traces = append(traces, fmt.Sprintf("%s : %d pipeline(s) Woodpecker antérieur(s)", repoFull, count))
						}
					}
				}
			}
		case 404:
		default:
			traces = append(traces, fmt.Sprintf("%s : Woodpecker non vérifiable (HTTP %d)", repoFull, wpCode))
		}
	} else {
		traces = append(traces, repoFull+" : Woodpecker non vérifiable (jeton absent ou refusé)")
	}
	return traces
}

// activiteTraces parcourt le fil d'activité paginé de ci-admin sur la liste fermée (H191, H193).
func activiteTraces(root string, c *resetHTTPClient, t0 int64) []string {
	allowed := map[string]bool{}
	for _, n := range c.recetteClosedRepos(root) {
		allowed[c.adminUser+"/"+n] = true
	}
	var traces []string
	for page := 1; page <= 60; page++ {
		code, body := c.fjReq("GET", fmt.Sprintf("/users/%s/activities/feeds?limit=50&page=%d", c.adminUser, page))
		if code != 200 {
			traces = append(traces, fmt.Sprintf("fil d'activité illisible (HTTP %d)", code))
			return traces
		}
		var entries []struct {
			OpType  string `json:"op_type"`
			Created string `json:"created"`
			Repo    struct {
				FullName string `json:"full_name"`
			} `json:"repo"`
		}
		if json.Unmarshal([]byte(body), &entries) != nil {
			break
		}
		for _, e := range entries {
			if !allowed[e.Repo.FullName] {
				continue
			}
			ts, ok := parseISOTimestamp(e.Created)
			if !ok || ts >= t0 {
				continue
			}
			if e.OpType == "create_repo" || e.OpType == "commit_repo" {
				continue
			}
			traces = append(traces, fmt.Sprintf("%s : entrée d'activité antérieure (%s, %s)", e.Repo.FullName, e.OpType, e.Created))
		}
		if len(entries) < 50 {
			break
		}
	}
	return traces
}

// depotANeuf recrée un dépôt de plateforme à neuf en gardant contenu, visibilité, description et trailer Mca-Commit (H191).
func (o operation) depotANeuf(cfg *FolderConfig, c *resetHTTPClient, pauseGuard *renovatePauseGuard, name string, stdout io.Writer) (wpActive bool, hasArgoRoot bool, err error) {
	if err := c.depotAutorise(cfg.PlatformDir, name); err != nil {
		return false, false, err
	}
	repoFull := c.adminUser + "/" + name
	fjCode, fjBody := c.fjReq("GET", "/repos/"+repoFull)
	if fjCode != 200 {
		return false, false, fmt.Errorf("dépôt %s illisible (HTTP %d) : rien n'est supprimé", repoFull, fjCode)
	}
	var meta struct {
		Private     bool   `json:"private"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal([]byte(fjBody), &meta); err != nil {
		return false, false, fmt.Errorf("métadonnées de %s illisibles : rien n'est supprimé", repoFull)
	}

	tmpDir, err := os.MkdirTemp("", "mca-neuf-"+name+"-*")
	if err != nil {
		return false, false, err
	}
	_ = os.Chmod(tmpDir, 0o700)
	defer func() { _ = os.RemoveAll(tmpDir) }()

	repoDir := filepath.Join(tmpDir, "repo")
	remoteURL := fmt.Sprintf("http://%s/%s.git", c.forgejoHost, repoFull)
	authHeader := c.gitAuthHeader(c.adminUser, c.adminPass)
	if res := o.captureCommand(30*time.Second, nil, nil, "git", "-c", authHeader, "clone", "-q", "--branch", "main", remoteURL, repoDir); res.Err != nil {
		return false, false, fmt.Errorf("copie de %s impossible : rien n'est supprimé", repoFull)
	}
	trailer := ""
	if logRes := o.captureCommand(10*time.Second, nil, nil, "git", "-C", repoDir, "log", "-1", "--format=%B"); logRes.Err == nil {
		for _, line := range strings.Split(logRes.Stdout, "\n") {
			trimmed := strings.TrimSpace(line)
			if mcaCommitRe.MatchString(trimmed) {
				trailer = trimmed
				break
			}
		}
	}
	_ = os.RemoveAll(filepath.Join(repoDir, ".git"))
	entries, err := os.ReadDir(repoDir)
	if err != nil || len(entries) == 0 {
		return false, false, fmt.Errorf("copie de %s vide : rien n'est supprimé", repoFull)
	}

	// Copie de secours en mode 0600, conservée si la poussée échoue.
	sauveFile, err := os.CreateTemp("", "mca-neuf-"+name+".*")
	if err != nil {
		return false, false, fmt.Errorf("copie de secours de %s impossible : rien n'est supprimé", repoFull)
	}
	sauvePath := sauveFile.Name()
	_ = sauveFile.Chmod(0o600)
	_ = sauveFile.Close()
	if res := o.captureCommand(30*time.Second, nil, nil, "tar", "-C", repoDir, "-czf", sauvePath, "."); res.Err != nil {
		_ = os.Remove(sauvePath)
		return false, false, fmt.Errorf("copie de secours de %s impossible : rien n'est supprimé", repoFull)
	}
	_, _ = fmt.Fprintf(stdout, "  ✔ contenu actuel de %s/main mis de côté (%d fichiers)\n", repoFull, countFilesInDir(repoDir))

	if err := pauseGuard.pause(); err != nil {
		_ = os.Remove(sauvePath)
		return false, false, err
	}
	defer pauseGuard.resume()

	if name == "infra-gitops" {
		if res := o.kubectl(cfg.KubeContext, 8*time.Second, "-n", "argocd", "get", "application", "mca-root"); res.Err == nil {
			hasArgoRoot = true
		}
	}

	wpActive, err = c.wpEnregistrementRetirer(repoFull, stdout)
	if err != nil {
		_ = os.Remove(sauvePath)
		return false, false, err
	}

	delCode, _ := c.fjReq("DELETE", "/repos/"+repoFull)
	if delCode != 204 {
		return false, false, fmt.Errorf("suppression de %s refusée (HTTP %d) : copie de secours dans %s", repoFull, delCode, sauvePath)
	}
	_, _ = fmt.Fprintf(stdout, "  ✔ dépôt %s supprimé (PR, issues, commentaires)\n", repoFull)

	createBody, _ := json.Marshal(struct {
		Name          string `json:"name"`
		Description   string `json:"description"`
		Private       bool   `json:"private"`
		DefaultBranch string `json:"default_branch"`
	}{
		Name:          name,
		Description:   meta.Description,
		Private:       meta.Private,
		DefaultBranch: "main",
	})
	crCode, _ := c.fjReqJSON("POST", "/user/repos", string(createBody))
	if crCode != 201 {
		return false, false, fmt.Errorf("création de %s refusée (HTTP %d) : copie de secours dans %s", repoFull, crCode, sauvePath)
	}

	msgs := []string{"mca: dépôt recréé à neuf par la remise à zéro de la recette (même contenu, historique effacé)"}
	if trailer != "" {
		msgs = append(msgs, trailer)
	}
	if err := o.gitInitCommitPush(repoDir, c.adminUser, c.adminEmail, msgs, authHeader, remoteURL); err != nil {
		return false, false, fmt.Errorf("poussée de %s impossible : son contenu est dans %s (lisible par vous seul ; à supprimer après usage)", repoFull, sauvePath)
	}
	_ = os.Remove(sauvePath)
	_, _ = fmt.Fprintf(stdout, "  ✔ dépôt %s recréé : un seul commit, même contenu, même visibilité, même description\n", repoFull)
	if !c.attendreBrancheMain(name, 15) {
		return false, false, fmt.Errorf("branche main de %s toujours invisible dans Forgejo", name)
	}
	return wpActive, hasArgoRoot, nil
}

// depotANeufRemettre rétablit protections, accès, Woodpecker et racine Argo CD (H191).
func (o operation) depotANeufRemettre(cfg *FolderConfig, c *resetHTTPClient, name string, wpActive, hasArgoRoot bool, stdout, stderr io.Writer) error {
	day0Cfg := o.buildDay0ConfigForReset(cfg)
	r := day0CommandRunner{o.commands}
	ctx := context.Background()
	repoFull := c.adminUser + "/" + name

	switch name {
	case "infra-gitops":
		if err := day0.ProtectInfraRepo(ctx, day0Cfg, r); err != nil {
			return err
		}
	case "apps-gitops":
		if err := day0.ProtectAppsGitOpsRepo(ctx, day0Cfg, r); err != nil {
			return err
		}
		if res := o.kubectl(cfg.KubeContext, 8*time.Second, "-n", "argocd", "get", "secret", "repo-apps-gitops"); res.Err == nil {
			_, _ = fmt.Fprintln(stdout, "  ✔ secret Argo CD repo-apps-gitops inchangé (même adresse, même compte)")
		} else {
			_, _ = fmt.Fprintln(stderr, "  ⚠ secret Argo CD repo-apps-gitops absent : mca-platform day0 --finalize le recrée")
		}
	case c.platformValuesRepo:
		if err := day0.EnsurePlatformValuesAccess(ctx, day0Cfg, r); err != nil {
			return err
		}
	}
	if wpActive && name != c.platformValuesRepo {
		if err := day0.ActivateWoodpeckerRepoAndVerifyWebhook(ctx, day0Cfg, r, c.wpToken, repoFull); err != nil {
			return err
		}
	}
	if name == "infra-gitops" {
		if hasArgoRoot {
			timeout := o.platformSeconds("RECETTE_GOUVERNANCE_ATTENTE_SECONDES", 900)
			if err := day0.ApplyRootApplicationAndWaitInfra(ctx, day0Cfg, r, timeout); err != nil {
				return err
			}
			_, _ = fmt.Fprintln(stdout, "  ✔ gouvernance À JOUR sur le dépôt d'infra recréé")
		} else {
			_, _ = fmt.Fprintln(stdout, "  ✔ aucune application racine mca-root sur cette plateforme : rien à réappliquer (la gouvernance n'y est pas installée)")
		}
	}
	return nil
}

// depotsANeufSiHistorique inspecte et recrée infra-gitops, apps-gitops et PLATFORM_VALUES_REPO si besoin (H191).
func (o operation) depotsANeufSiHistorique(cfg *FolderConfig, c *resetHTTPClient, pauseGuard *renovatePauseGuard, names []string, stdout, stderr io.Writer) error {
	t0Future := time.Now().Unix() + 86400
	act := activiteTraces(cfg.PlatformDir, c, t0Future)
	for _, n := range names {
		if err := c.depotAutorise(cfg.PlatformDir, n); err != nil {
			return err
		}
		prefix := c.adminUser + "/" + n + " : "
		if code, _ := c.fjReq("GET", "/repos/"+c.adminUser+"/"+n); code != 200 {
			_, _ = fmt.Fprintf(stdout, "  ✔ %s : dépôt absent sur cette plateforme, rien à recréer\n", n)
			continue
		}
		traces := depotTraces(cfg.PlatformDir, c, n, t0Future)
		for _, a := range act {
			if strings.HasPrefix(a, prefix) {
				traces = append(traces, a)
			}
		}
		if len(traces) == 0 {
			_, _ = fmt.Fprintf(stdout, "  ✔ %s : un seul commit, aucune PR, aucune issue, aucun pipeline, aucune entrée d'activité : déjà vierge\n", n)
			continue
		}
		short := make([]string, 0, len(traces))
		for _, tr := range traces {
			short = append(short, strings.TrimPrefix(tr, prefix))
		}
		_, _ = fmt.Fprintf(stdout, "  %s : historique (%s) → recréé à neuf\n", n, strings.Join(short, ", "))
		wpActive, hasRoot, err := o.depotANeuf(cfg, c, pauseGuard, n, stdout)
		if err != nil {
			return err
		}
		if err := o.depotANeufRemettre(cfg, c, n, wpActive, hasRoot, stdout, stderr); err != nil {
			return err
		}
	}
	return nil
}

func (c *resetHTTPClient) sonarProjetsAvant(t0 int64, prot map[string]bool) ([]string, error) {
	code, items := c.sonarSearch("")
	if code != 200 {
		return nil, fmt.Errorf("liste des projets impossible (HTTP %d)", code)
	}
	var keys []string
	for _, it := range items {
		if isProtectedSonarKey(it.Key, prot) {
			continue
		}
		var ts int64
		if strings.TrimSpace(it.LastAnalysisDate) != "" {
			if parsed, ok := parseISOTimestamp(it.LastAnalysisDate); ok {
				ts = parsed
			}
		}
		if ts < t0 {
			keys = append(keys, it.Key)
		}
	}
	return keys, nil
}

func (c *resetHTTPClient) sonarSupprimerAvant(t0 int64, prot map[string]bool, stdout io.Writer) error {
	if err := c.sonarWait(stdout); err != nil {
		return err
	}
	keys, err := c.sonarProjetsAvant(t0, prot)
	if err != nil {
		return fmt.Errorf("échec SonarQube (%w) : les analyses antérieures ne sont pas supprimées. Relancez la même commande une fois SonarQube rétabli", err)
	}
	for _, key := range keys {
		dCode := c.sonarDelete(key)
		if dCode != 200 && dCode != 204 && dCode != 404 {
			return fmt.Errorf("SonarQube : suppression du projet SonarQube %s refusée (HTTP %d)", key, dCode)
		}
		_, _ = fmt.Fprintf(stdout, "  ✔ projet SonarQube %s supprimé\n", key)
	}
	if len(keys) == 0 {
		_, _ = fmt.Fprintln(stdout, "  ✔ SonarQube : aucune analyse d'une campagne précédente")
	}
	return nil
}

func (o operation) tachesAvant(ctxName, root string, c *resetHTTPClient, t0 int64) []string {
	raw, err := o.controllerStateRaw(ctxName)
	if err != nil || raw == "" {
		return []string{"état du contrôleur illisible"}
	}
	var state struct {
		Tasks map[string]struct {
			Repo    string          `json:"repo"`
			PR      json.RawMessage `json:"pr"`
			State   string          `json:"state"`
			Created int64           `json:"created"`
		} `json:"tasks"`
	}
	if json.Unmarshal([]byte(raw), &state) != nil {
		return []string{"état du contrôleur illisible"}
	}
	allowed := map[string]bool{}
	for _, n := range c.recetteClosedRepos(root) {
		allowed[c.adminUser+"/"+n] = true
	}
	var traces []string
	for _, t := range state.Tasks {
		if allowed[t.Repo] && t.Created < t0 {
			traces = append(traces, fmt.Sprintf("%s : tâche du contrôleur antérieure (PR %s, %s)", t.Repo, strings.TrimSpace(string(t.PR)), t.State))
		}
	}
	return traces
}

// recetteVerifierVierge cumule toutes les traces d'une campagne précédente avant verdict GO / NO-GO (H193).
func (o operation) recetteVerifierVierge(cfg *FolderConfig, c *resetHTTPClient, t0 int64, prot map[string]bool, stdout, stderr io.Writer) error {
	root := cfg.PlatformDir
	projectsFile := filepath.Join(root, "config", "projects.yaml")
	recetteDir := o.recetteDirectory(root)
	_, _ = fmt.Fprintf(stdout, "\n==> Vérification : aucune trace d'une campagne précédente (avant %s)\n", time.Unix(t0, 0).Format("15:04:05"))
	o.platformMilestone(stdout, "verif-vierge", "Vérification finale : aucune trace des campagnes précédentes dans Forgejo, Woodpecker et SonarQube")

	closed := c.recetteClosedRepos(root)
	var traces []string
	for _, n := range closed {
		if projects.RecetteKnown(recetteDir, n) {
			for _, tr := range o.projectTracesReset(cfg.KubeContext, projectsFile, c, n) {
				traces = append(traces, fmt.Sprintf("%s/%s : %s", c.adminUser, n, tr))
			}
		} else {
			traces = append(traces, depotTraces(root, c, n, t0)...)
		}
	}
	traces = append(traces, activiteTraces(root, c, t0)...)
	if keys, err := c.sonarProjetsAvant(t0, prot); err == nil {
		for _, k := range keys {
			traces = append(traces, fmt.Sprintf("projet SonarQube %s : analyse antérieure", k))
		}
	} else {
		traces = append(traces, "SonarQube non vérifiable (liste des projets impossible)")
	}
	traces = append(traces, o.tachesAvant(cfg.KubeContext, root, c, t0)...)

	if len(traces) > 0 {
		for _, tr := range traces {
			_, _ = fmt.Fprintf(stdout, "  ✗ %s\n", tr)
		}
		_, _ = fmt.Fprintf(stdout, "Verdict : NO-GO — %d trace(s) d'une campagne précédente (ci-dessus).\n", len(traces))
		_, _ = fmt.Fprintln(stderr, "Erreur : NO-GO : la remise à zéro laisse des traces d'une campagne précédente (ci-dessus). Si une trace de Forgejo ne peut pas être effacée par son API, la base de données n'est pas modifiée : la trace est à noter au fil de l'issue.")
		return fmt.Errorf("NO-GO : %d trace(s) résiduelle(s)", len(traces))
	}
	_, _ = fmt.Fprintf(stdout, "Verdict : GO — Forgejo, Woodpecker, SonarQube et le contrôleur ne gardent aucune trace d'une campagne précédente (dépôts : %s).\n", strings.Join(closed, " "))
	return nil
}

// resetInventory snapshots the complete Forgejo listing before callers mutate it.
func resetInventory[T comparable](c *resetHTTPClient, query string) ([]T, error) {
	var inventory []T
	seen := make(map[T]bool)
	for page := 1; ; page++ {
		status, body := c.fjReq("GET", fmt.Sprintf("%s&page=%d", query, page))
		if status != http.StatusOK {
			return nil, fmt.Errorf("inventaire Forgejo page %d : HTTP %d", page, status)
		}
		var objects []T
		if err := json.Unmarshal([]byte(body), &objects); err != nil {
			return nil, fmt.Errorf("inventaire Forgejo page %d illisible : %w", page, err)
		}
		if objects == nil {
			return nil, fmt.Errorf("inventaire Forgejo page %d : tableau attendu", page)
		}
		for _, object := range objects {
			if seen[object] {
				return nil, fmt.Errorf("inventaire Forgejo page %d : objet en double", page)
			}
			seen[object] = true
			inventory = append(inventory, object)
		}
		if len(objects) == 0 {
			return inventory, nil
		}
	}
}

// preuvesSupprimer deletes only evidence for repositories in the acceptance scope.
func (c *resetHTTPClient) preuvesSupprimer(root string, stdout io.Writer) error {
	owner := strings.TrimSpace(c.getenv("EVIDENCE_OWNER"))
	if owner == "" {
		owner = c.controllerUsr
	}
	closed, err := projects.ClosedRepos(c.recetteDirectory(root), c.platformValuesRepo)
	if err != nil {
		return err
	}
	targets := make(map[string]bool, len(closed))
	for _, name := range closed {
		if name != "mca" {
			targets["mca-evidence-"+name] = true
		}
	}

	type evidence struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	path := "/packages/" + url.PathEscape(owner)
	query := path + "?type=generic&limit=50"
	inventory, err := resetInventory[evidence](c, query)
	if err != nil {
		return err
	}
	deleted := 0
	protected := make(map[evidence]bool)
	for _, item := range inventory {
		if !targets[item.Name] {
			protected[item] = true
			continue
		}
		status, _ := c.fjReq("DELETE", path+"/generic/"+url.PathEscape(item.Name)+"/"+url.PathEscape(item.Version))
		if status != http.StatusNoContent {
			return fmt.Errorf("preuve %s/%s non supprimée (HTTP %d)", item.Name, item.Version, status)
		}
		deleted++
	}
	remaining, err := resetInventory[evidence](c, query)
	if err != nil {
		return err
	}
	for _, item := range remaining {
		if targets[item.Name] {
			return fmt.Errorf("preuve de recette résiduelle : %s/%s", item.Name, item.Version)
		}
		delete(protected, item)
	}
	if len(protected) != 0 {
		return fmt.Errorf("preuves protégées disparues : %d", len(protected))
	}
	_, _ = fmt.Fprintf(stdout, "  ✔ preuves de pipelines supprimées : %d version(s)\n", deleted)
	return nil
}

// comptesDeTestSupprimer supprime les comptes hors plateforme en rapportant succès et refus HTTP (H194).
func (c *resetHTTPClient) comptesDeTestSupprimer(stdout io.Writer) error {
	type account struct {
		Login string `json:"login"`
	}
	const query = "/admin/users?limit=50"
	isTarget := func(login string) bool {
		return login != c.adminUser && login != c.controllerUsr && login != c.renovateUser &&
			(strings.HasPrefix(login, "test-") || strings.HasPrefix(login, "recette-"))
	}
	before, err := resetInventory[account](c, query)
	if err != nil {
		return fmt.Errorf("liste des comptes Forgejo : %w", err)
	}
	protected := make(map[string]bool)
	for _, user := range before {
		if user.Login == "" {
			return fmt.Errorf("liste des comptes Forgejo : identifiant vide")
		}
		if !isTarget(user.Login) {
			protected[user.Login] = true
		}
	}

	deleted := 0
	for _, user := range before {
		if !isTarget(user.Login) {
			continue
		}
		status, _ := c.fjReq("DELETE", "/admin/users/"+url.PathEscape(user.Login)+"?purge=true")
		switch status {
		case http.StatusNoContent:
			_, _ = fmt.Fprintf(stdout, "  ✔ compte de test %s supprimé\n", user.Login)
			deleted++
		case http.StatusNotFound:
		default:
			return fmt.Errorf("compte %s non supprimé (HTTP %d)", user.Login, status)
		}
	}

	after, err := resetInventory[account](c, query)
	if err != nil {
		return fmt.Errorf("relecture des comptes Forgejo : %w", err)
	}
	var failures []error
	for _, user := range after {
		if user.Login == "" {
			return fmt.Errorf("relecture des comptes Forgejo : identifiant vide")
		}
		if isTarget(user.Login) {
			failures = append(failures, fmt.Errorf("compte de recette %s subsiste", user.Login))
		}
		delete(protected, user.Login)
	}
	for _, user := range before {
		if protected[user.Login] {
			failures = append(failures, fmt.Errorf("compte protégé %s a disparu", user.Login))
		}
	}
	if err := errors.Join(failures...); err != nil {
		return err
	}
	if deleted == 0 {
		_, _ = fmt.Fprintln(stdout, "  ✔ aucun compte de test")
	}
	return nil
}
