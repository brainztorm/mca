package projects

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
	"golang.org/x/term"
)

const (
	testPRTitle  = "test: regression volontaire de non-regression MCA"
	testPRCommit = "test: regression volontaire de non-regression MCA"
)

// ForgeCredentials rassemble les paramètres d'accès Forgejo chargés depuis la configuration day0.
type ForgeCredentials struct {
	AdminUser          string
	AdminPass          string
	ForgejoHost        string
	ForgejoBaseURL     string
	ProjectsConfigFile string
}

// CredentialsLoader charge les identifiants Forgejo depuis la configuration et les secrets du dépôt.
type CredentialsLoader func(root string) (ForgeCredentials, error)

// TestPRResult décrit la PR de régression volontaire créée par `mca-platform projects test-pr`.
type TestPRResult struct {
	Project string `json:"project"`
	Repo    string `json:"repo"`
	Branch  string `json:"branch"`
	PR      int    `json:"pr"`
	URL     string `json:"url"`
}

type declaredProjectEntry struct {
	Name          string `yaml:"name"`
	Repo          string `yaml:"repo"`
	DefaultBranch string `yaml:"default_branch"`
	Enabled       *bool  `yaml:"enabled"`
	Paths         struct {
		AgentModifiable []string `yaml:"agent_modifiable"`
	} `yaml:"paths"`
}

type declaredProjectsFile struct {
	Defaults struct {
		ForgeOwner string `yaml:"forge_owner"`
	} `yaml:"defaults"`
	Projects []declaredProjectEntry `yaml:"projects"`
}

func isReaderTTY(r io.Reader) bool {
	if r == nil {
		return false
	}
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	return term.IsTerminal(int(f.Fd()))
}

func confirmProjectAction(yes bool, prompt string, stdin io.Reader, _, stderr io.Writer) error {
	if yes {
		return nil
	}
	if !isReaderTTY(stdin) {
		return errors.New("refusé : confirmation requise hors terminal (ajoutez --yes)")
	}
	if stderr == nil {
		stderr = os.Stderr
	}
	_, _ = fmt.Fprintf(stderr, "%s [o/N] ", prompt)
	line, err := bufio.NewReader(stdin).ReadString('\n')
	if err != nil && len(line) == 0 {
		return errors.New("refusé : confirmation annulée")
	}
	ans := strings.ToLower(strings.TrimSpace(line))
	if ans != "o" && ans != "oui" && ans != "y" && ans != "yes" {
		return errors.New("refusé : confirmation refusée")
	}
	return nil
}

func loadDeclaredEnabledProject(projectsFile, name string) (declaredProjectEntry, error) {
	raw, err := os.ReadFile(projectsFile)
	if err != nil {
		return declaredProjectEntry{}, fmt.Errorf("lecture de %s impossible : %w", projectsFile, err)
	}
	var doc declaredProjectsFile
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return declaredProjectEntry{}, fmt.Errorf("syntaxe YAML invalide dans %s : %w", projectsFile, err)
	}
	for _, p := range doc.Projects {
		if p.Name != name {
			continue
		}
		if p.Enabled != nil && !*p.Enabled {
			return declaredProjectEntry{}, fmt.Errorf("refusé : le projet %q est désactivé dans %s", name, projectsFile)
		}
		if p.DefaultBranch == "" {
			p.DefaultBranch = "main"
		}
		if p.Repo == "" {
			owner := doc.Defaults.ForgeOwner
			if owner == "" {
				owner = "ci-admin"
			}
			p.Repo = owner + "/" + p.Name
		}
		return p, nil
	}
	return declaredProjectEntry{}, fmt.Errorf("refusé : le projet %q n'est pas déclaré dans %s", name, projectsFile)
}

func redactSecret(err error, secret string) error {
	if err == nil || secret == "" {
		return err
	}
	msg := err.Error()
	if !strings.Contains(msg, secret) {
		return err
	}
	return errors.New(strings.ReplaceAll(msg, secret, "[REDACTED]"))
}

func applyDeterministicRegression(path, content string) (string, error) {
	replacements := [][2]string{
		{"res.json({ status: 'ok' })", "res.json({ status: 'broken-for-mca-test' })"},
		{`res.json({ status: "ok" })`, `res.json({ status: "broken-for-mca-test" })`},
		{"status: 'ok'", "status: 'broken-for-mca-test'"},
		{`status: "ok"`, `status: "broken-for-mca-test"`},
	}
	for _, pair := range replacements {
		if strings.Contains(content, pair[0]) {
			return strings.Replace(content, pair[0], pair[1], 1), nil
		}
	}
	return "", fmt.Errorf("aucun motif de régression déterministe trouvé dans %s", path)
}

func selectModifiableTarget(proj declaredProjectEntry) (string, error) {
	if slices.Contains(proj.Paths.AgentModifiable, "app.js") {
		return "app.js", nil
	}
	for _, candidate := range proj.Paths.AgentModifiable {
		if !strings.ContainsAny(candidate, "*?[") && strings.HasSuffix(candidate, ".js") {
			return candidate, nil
		}
	}
	if proj.Name == "demo-app" {
		return "app.js", nil
	}
	return "", fmt.Errorf("refusé : aucun fichier modifiable autorisé identifié pour %q", proj.Name)
}

func (d *Deps) forgejoBasicJSON(baseURL, user, pass, method, path string, payload any) (int, []byte, error) {
	return d.forgejoBasicJSONContext(context.Background(), baseURL, user, pass, method, path, payload)
}

func (d *Deps) forgejoBasicJSONContext(ctx context.Context, baseURL, user, pass, method, path string, payload any) (int, []byte, error) {
	var bodyReader io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return 0, nil, err
		}
		bodyReader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(baseURL, "/")+path, bodyReader)
	if err != nil {
		return 0, nil, redactSecret(err, pass)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	req.SetBasicAuth(user, pass)

	client := d.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second, CheckRedirect: noRedirect}
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, redactSecret(err, pass)
	}
	defer func() { _ = resp.Body.Close() }()
	data, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return resp.StatusCode, nil, redactSecret(readErr, pass)
	}
	return resp.StatusCode, data, nil
}

// TestPR ouvre une PR de régression volontaire sur un projet déclaré et activé dans config/projects.yaml
// pour vérifier la boucle de réparation automatique MCA (décision 13.2).
func TestPR(deps *Deps, name string, yes, asJSON bool, stdin io.Reader, stdout, stderr io.Writer) error {
	return testPR(deps, name, yes, asJSON, 0, stdin, stdout, stderr)
}

func testPR(deps *Deps, name string, yes, asJSON bool, watch time.Duration, stdin io.Reader, stdout, stderr io.Writer) error {
	d := deps.normalize()
	if stdout == nil {
		stdout = io.Discard
	}
	if stderr == nil {
		stderr = io.Discard
	}

	projectsFile := d.Config.ProjectsFile
	adminUser := d.Config.AdminUser
	adminPass := d.Config.AdminPass
	forgejoHost := d.Config.ForgejoHost
	forgejoBaseURL := d.Config.ForgejoBaseURL

	if d.CredentialsLoader != nil {
		creds, err := d.CredentialsLoader(d.Config.Root)
		if err != nil {
			return fmt.Errorf("chargement de la configuration day0 impossible : %w", err)
		}
		if creds.AdminUser != "" {
			adminUser = creds.AdminUser
		}
		if creds.AdminPass != "" {
			adminPass = creds.AdminPass
		}
		if creds.ForgejoHost != "" && forgejoHost == "" {
			forgejoHost = creds.ForgejoHost
		}
		if creds.ForgejoBaseURL != "" && forgejoBaseURL == "" {
			forgejoBaseURL = creds.ForgejoBaseURL
		}
		if creds.ProjectsConfigFile != "" && (deps == nil || deps.Config.ProjectsFile == "") {
			projectsFile = creds.ProjectsConfigFile
		}
	}
	if adminUser == "" {
		adminUser = "ci-admin"
	}
	if forgejoHost == "" {
		forgejoHost = "forgejo.mca.local"
	}
	if forgejoBaseURL == "" {
		forgejoBaseURL = "http://" + forgejoHost
	}

	proj, err := loadDeclaredEnabledProject(projectsFile, name)
	if err != nil {
		return redactSecret(err, adminPass)
	}

	targetPath, err := selectModifiableTarget(proj)
	if err != nil {
		return redactSecret(err, adminPass)
	}

	if err := confirmProjectAction(yes, fmt.Sprintf("Ouvrir une PR de régression volontaire sur %s (%s) ?", proj.Name, proj.Repo), stdin, stdout, stderr); err != nil {
		return redactSecret(err, adminPass)
	}

	if adminPass == "" {
		return errors.New("refusé : mot de passe administrateur Forgejo indisponible (vérifiez .local/secrets/mca.secrets.env)")
	}

	nowFn := d.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	branch := "test-repair-" + nowFn().UTC().Format("20060102-150405")
	repoPrefix := "/api/v1/repos/" + proj.Repo

	// 1. Création de la branche depuis default_branch
	code, _, err := d.forgejoBasicJSON(forgejoBaseURL, adminUser, adminPass, http.MethodPost, repoPrefix+"/branches", map[string]string{
		"new_branch_name": branch,
		"old_branch_name": proj.DefaultBranch,
	})
	if err != nil {
		return redactSecret(fmt.Errorf("création de la branche %s impossible : %w", branch, err), adminPass)
	}
	if code != http.StatusCreated && code != http.StatusOK {
		return fmt.Errorf("création de la branche %s refusée par Forgejo (HTTP %d)", branch, code)
	}

	// 2. Lecture du fichier modifiable autorisé sur la branche
	contentPath := repoPrefix + "/contents/" + targetPath + "?ref=" + url.QueryEscape(branch)
	code, raw, err := d.forgejoBasicJSON(forgejoBaseURL, adminUser, adminPass, http.MethodGet, contentPath, nil)
	if err != nil {
		return redactSecret(fmt.Errorf("lecture de %s impossible : %w", targetPath, err), adminPass)
	}
	if code != http.StatusOK {
		return fmt.Errorf("lecture de %s refusée par Forgejo (HTTP %d)", targetPath, code)
	}
	var fileDoc struct {
		SHA     string `json:"sha"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(raw, &fileDoc); err != nil || fileDoc.SHA == "" {
		return fmt.Errorf("réponse Forgejo invalide lors de la lecture de %s", targetPath)
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(fileDoc.Content, "\n", ""))
	if err != nil {
		return fmt.Errorf("contenu base64 invalide pour %s : %w", targetPath, err)
	}

	mutated, err := applyDeterministicRegression(targetPath, string(decoded))
	if err != nil {
		return err
	}

	// 3. Commit de l'altération via API Contents
	code, _, err = d.forgejoBasicJSON(forgejoBaseURL, adminUser, adminPass, http.MethodPut, repoPrefix+"/contents/"+targetPath, map[string]string{
		"branch":  branch,
		"content": base64.StdEncoding.EncodeToString([]byte(mutated)),
		"sha":     fileDoc.SHA,
		"message": testPRCommit,
	})
	if err != nil {
		return redactSecret(fmt.Errorf("publication du commit sur %s impossible : %w", branch, err), adminPass)
	}
	if code != http.StatusOK && code != http.StatusCreated {
		return fmt.Errorf("publication du commit sur %s refusée par Forgejo (HTTP %d)", branch, code)
	}

	// 4. Ouverture de la Pull Request
	code, prRaw, err := d.forgejoBasicJSON(forgejoBaseURL, adminUser, adminPass, http.MethodPost, repoPrefix+"/pulls", map[string]string{
		"base":  proj.DefaultBranch,
		"head":  branch,
		"title": testPRTitle,
		"body":  "Régression volontaire générée par `mca-platform projects test-pr` pour valider la boucle de réparation automatique MCA.",
	})
	if err != nil {
		return redactSecret(fmt.Errorf("ouverture de la PR sur %s impossible : %w", proj.Repo, err), adminPass)
	}
	if code != http.StatusCreated && code != http.StatusOK {
		return fmt.Errorf("ouverture de la PR sur %s refusée par Forgejo (HTTP %d)", proj.Repo, code)
	}
	var prResp struct {
		Number  int    `json:"number"`
		HTMLURL string `json:"html_url"`
	}
	if err := json.Unmarshal(prRaw, &prResp); err != nil || prResp.Number <= 0 {
		return errors.New("réponse Forgejo invalide lors de la création de la PR")
	}
	if prResp.HTMLURL == "" {
		prResp.HTMLURL = fmt.Sprintf("%s/%s/pulls/%d", strings.TrimRight(forgejoBaseURL, "/"), proj.Repo, prResp.Number)
	}

	res := TestPRResult{
		Project: proj.Name,
		Repo:    proj.Repo,
		Branch:  branch,
		PR:      prResp.Number,
		URL:     prResp.HTMLURL,
	}
	if watch > 0 {
		return d.watchTestPR(res, ForgeCredentials{
			AdminUser: adminUser, AdminPass: adminPass, ForgejoBaseURL: forgejoBaseURL,
		}, watch, asJSON, stdout)
	}
	if asJSON {
		enc, err := json.Marshal(res)
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintln(stdout, string(enc))
		return nil
	}
	_, _ = fmt.Fprintf(stdout, "#%d %s\n", res.PR, res.URL)
	return nil
}
