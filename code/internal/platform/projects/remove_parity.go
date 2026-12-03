package projects

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

var (
	publicPreviewDirRe  = regexp.MustCompile(`^demo-public-pr[0-9]+-r[0-9]+$`)
	publicWorkerJobRe   = regexp.MustCompile(`^(repair|ui)-demo-public-[1-9][0-9]*-[0-9a-f]{12}$`)
	publicContractError = "contrat des projets en service illisible : les autres projets doivent être préservés"
)

type projectContractDoc struct {
	Projects []struct {
		Name string    `yaml:"name"`
		Repo string    `yaml:"repo"`
		UI   yaml.Node `yaml:"ui"`
	} `yaml:"projects"`
}

func isPublicPreviewDir(name string) bool {
	return publicPreviewDirRe.MatchString(name)
}

func (d *Deps) applyConfigMapJSON(ns, name string, data map[string]string) error {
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
	if d.RunKubectlStdin != nil {
		_, err = d.RunKubectlStdin(string(raw), "-n", ns, "apply", "-f", "-")
		return err
	}
	tmp, err := os.CreateTemp("", "mca-cm-*.json")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer func() { _ = os.Remove(tmpPath) }()
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	_, err = d.RunKubectl("-n", ns, "apply", "-f", tmpPath)
	return err
}

func (d *Deps) startPlatformIfNeeded() error {
	if os.Getenv("MCA_DEMARRAGE_EN_COURS") == "1" {
		return nil
	}
	if _, err := d.RunKubectl("--request-timeout=5s", "get", "--raw", "/readyz"); err == nil {
		return nil
	}
	if d.StartPlatform != nil {
		return d.StartPlatform()
	}
	if os.Getenv("MCA_SANS_DEMARRAGE") == "1" {
		return errors.New("cluster injoignable : rien n'est démarré")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	bin := filepath.Join(filepath.Dir(exe), "mca-platform")
	if _, err := os.Stat(bin); err != nil {
		return errors.New("plateforme arrêtée : mca-platform platform start (état : mca-platform platform status)")
	}
	cmd := exec.Command(bin, "platform", "ensure-started", "mca-platform projects")
	cmd.Dir = d.Config.Root
	cmd.Env = append(os.Environ(),
		"MCA_PLATFORM_DIR="+d.Config.Root,
		"CLUSTER_NAME="+d.Config.ClusterName,
		"KUBE_CONTEXT="+d.Config.KubeContext,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg != "" {
			return fmt.Errorf("démarrage impossible : %s", msg)
		}
		return fmt.Errorf("démarrage impossible : %w", err)
	}
	return nil
}

func (d *Deps) activeRenovateJobs() []string {
	raw, err := d.RunKubectl("-n", "mca-system", "get", "jobs", "-o", "json")
	if err != nil || strings.TrimSpace(raw) == "" {
		return nil
	}
	var list struct {
		Items []struct {
			Metadata struct {
				Name string `json:"name"`
			} `json:"metadata"`
			Status struct {
				CompletionTime string `json:"completionTime"`
				Conditions     []struct {
					Type   string `json:"type"`
					Status string `json:"status"`
				} `json:"conditions"`
			} `json:"status"`
		} `json:"items"`
	}
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return nil
	}
	var active []string
	for _, item := range list.Items {
		name := item.Metadata.Name
		if !strings.HasPrefix(name, "renovate") {
			continue
		}
		if strings.TrimSpace(item.Status.CompletionTime) != "" {
			continue
		}
		done := false
		for _, c := range item.Status.Conditions {
			if (c.Type == "Complete" || c.Type == "Failed") && c.Status == "True" {
				done = true
				break
			}
		}
		if !done {
			active = append(active, name)
		}
	}
	return active
}

func (d *Deps) stopActiveRenovateJobs(stdout io.Writer) {
	limit := envIntOr("RECETTE_ARRET_RENOVATE_SECONDES", 60)
	if limit <= 0 {
		limit = 60
	}
	all := d.activeRenovateJobs()
	var passages []string
	hasPreflight := false
	for _, name := range all {
		if name == "renovate-preflight" {
			hasPreflight = true
			continue
		}
		passages = append(passages, name)
	}
	if hasPreflight && stdout != nil {
		_, _ = fmt.Fprintln(stdout, "  !   essai à blanc de Renovate en cours (renovate-preflight) : laissé tel quel (il n'écrit rien) ; son verdict peut être faussé par la remise à zéro : relancez --renovate-preflight ensuite si besoin")
	}
	if len(passages) == 0 {
		if stdout != nil {
			_, _ = fmt.Fprintln(stdout, "  ok  aucun passage de Renovate en cours")
		}
		return
	}
	joined := strings.Join(passages, " ")
	if stdout != nil {
		_, _ = fmt.Fprintf(stdout, "  un passage de Renovate est en cours (%s) : arrêt (au plus %d s)…\n", joined, limit)
	}
	delArgs := append([]string{"-n", "mca-system", "delete", "job"}, passages...)
	delArgs = append(delArgs, "--ignore-not-found", "--cascade=foreground", "--wait=true", fmt.Sprintf("--timeout=%ds", limit))
	_, delErr := d.RunKubectl(delArgs...)
	var remaining []string
	for _, name := range passages {
		pods, _ := d.RunKubectl("-n", "mca-system", "get", "pods", "-l", "job-name="+name, "-o", "name")
		if strings.TrimSpace(pods) != "" {
			remaining = append(remaining, name)
		}
	}
	if delErr == nil && len(remaining) == 0 {
		if stdout != nil {
			_, _ = fmt.Fprintln(stdout, "  ok  passage de Renovate arrêté pour démarrer tout de suite ; le prochain passage reprendra son travail")
		}
		return
	}
	if stdout != nil {
		_, _ = fmt.Fprintf(stdout, "  !   le passage de Renovate (%s) n'a pas pu être arrêté en %d s : le travail continue ; ce passage peut échouer sur un dépôt supprimé et `--verify` le signalerait jusqu'au passage suivant\n", joined, limit)
	}
}

func (d *Deps) resumeRenovateWithOutput(stdout io.Writer) {
	state, err := d.RunKubectl("-n", "mca-system", "get", "configmap", "mca-plateforme-etat", "-o", "jsonpath={.data.etat}")
	mode := strings.TrimSpace(state)
	if err != nil || mode != "production" {
		if stdout != nil {
			_, _ = fmt.Fprintln(stdout, "  ok  Renovate laissé suspendu : plateforme en pause (mca-platform platform production)")
		}
		return
	}
	if _, err := d.RunKubectl("-n", "mca-system", "patch", "cronjob", "renovate", "-p", `{"spec":{"suspend":false}}`); err != nil {
		if stdout != nil {
			_, _ = fmt.Fprintf(stdout, "  !   Renovate n'a pas pu être réactivé : kubectl --context %s -n mca-system patch cronjob renovate -p '{\"spec\":{\"suspend\":false}}'\n", d.Config.KubeContext)
		}
		return
	}
	if stdout != nil {
		_, _ = fmt.Fprintln(stdout, "  ok  Renovate réactivé")
	}
}

func (d *Deps) waitControllerHealthz() error {
	limit := 120
	if raw := strings.TrimSpace(os.Getenv("MCA_HEALTHZ_WAIT_SECONDS")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
			limit = n
		}
	}
	deadline := time.Now().Add(time.Duration(limit) * time.Second)
	for attempts := 0; ; attempts++ {
		if err := d.controllerHealthz(); err == nil {
			return nil
		}
		if time.Now().After(deadline) || attempts >= limit {
			return errors.New("délai dépassé en attendant : healthz du contrôleur")
		}
		d.Sleep(time.Second)
	}
}

func (d *Deps) waitNamespaceDisappear(ns string, stdout io.Writer) {
	limit := 300
	if raw := strings.TrimSpace(os.Getenv("RECETTE_ATTENTE_NS_SECONDES")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n >= 0 {
			limit = n
		}
	}
	deadline := time.Now().Add(time.Duration(limit) * time.Second)
	for attempts := 0; ; attempts++ {
		if _, err := d.RunKubectl("get", "ns", ns); err != nil {
			return
		}
		if time.Now().After(deadline) || attempts >= limit {
			if stdout != nil {
				_, _ = fmt.Fprintf(stdout, "  !   namespace %s encore présent (Argo CD le supprime à la prochaine synchronisation)\n", ns)
			}
			return
		}
		d.Sleep(time.Second)
	}
}

func (d *Deps) readLiveProjectsYAML() ([]byte, error) {
	raw, err := d.RunKubectl("-n", "mca-system", "get", "configmap", "mca-projects", "-o", `jsonpath={.data.projects\.yaml}`)
	if err != nil {
		return nil, err
	}
	return []byte(raw), nil
}

func validateProjectsArrayYAML(raw []byte) error {
	var root yaml.Node
	if err := yaml.Unmarshal(raw, &root); err != nil || root.Kind != yaml.DocumentNode || len(root.Content) == 0 {
		return errors.New(publicContractError)
	}
	top := root.Content[0]
	if top.Kind != yaml.MappingNode {
		return errors.New(publicContractError)
	}
	for i := 0; i+1 < len(top.Content); i += 2 {
		if top.Content[i].Value == "projects" {
			if top.Content[i+1].Kind == yaml.SequenceNode {
				return nil
			}
			return errors.New(publicContractError)
		}
	}
	return errors.New(publicContractError)
}

func parseProjectContractDoc(raw []byte) (*projectContractDoc, error) {
	var doc projectContractDoc
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	return &doc, nil
}

func yamlHasProject(raw []byte, name string) (bool, error) {
	doc, err := parseProjectContractDoc(raw)
	if err != nil {
		return false, err
	}
	for _, p := range doc.Projects {
		if p.Name == name {
			return true, nil
		}
	}
	return false, nil
}

func contractFileHasAnyUI(path string) (bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	doc, err := parseProjectContractDoc(raw)
	if err != nil {
		return false, err
	}
	for _, p := range doc.Projects {
		if (p.UI.Kind == yaml.MappingNode || p.UI.Kind == yaml.SequenceNode) && len(p.UI.Content) > 0 {
			return true, nil
		}
	}
	return false, nil
}

func (d *Deps) controllerSecurityDebtHas(name string) (bool, error) {
	rawState, err := d.controllerState()
	if err != nil || len(bytes.TrimSpace(rawState)) == 0 {
		return false, errors.New("NO-GO : le contrat chargé par le contrôleur ne peut pas être vérifié")
	}
	var payload struct {
		SecurityDebt json.RawMessage `json:"security_debt"`
	}
	if err := json.Unmarshal(rawState, &payload); err != nil || len(bytes.TrimSpace(payload.SecurityDebt)) == 0 {
		return false, errors.New("NO-GO : le contrat chargé par le contrôleur ne peut pas être vérifié")
	}
	var debt map[string]json.RawMessage
	if err := json.Unmarshal(payload.SecurityDebt, &debt); err != nil || debt == nil {
		return false, errors.New("NO-GO : le contrat chargé par le contrôleur ne peut pas être vérifié")
	}
	_, ok := debt[name]
	return ok, nil
}

func (d *Deps) publicWorkersJobs() ([]string, error) {
	out, err := d.RunKubectl(
		"-n", "mca-workers", "get", "jobs",
		"-l", "app.kubernetes.io/part-of=mca,mca.io/worker-kind in (repair,ui)",
		"-o", `jsonpath={range .items[*]}{.metadata.name}{"\t"}{.metadata.labels.mca\.io/worker-kind}{"\n"}{end}`,
	)
	if err != nil {
		return nil, err
	}
	var jobs []string
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 {
			continue
		}
		jobName := strings.TrimSpace(parts[0])
		kind := strings.TrimSpace(parts[1])
		if kind != "repair" && kind != "ui" {
			continue
		}
		if strings.HasPrefix(jobName, kind+"-") && publicWorkerJobRe.MatchString(jobName) {
			jobs = append(jobs, jobName)
		}
	}
	return jobs, nil
}

func (d *Deps) checkPublicWorkersUnambiguous(projectsFile string) error {
	raw, err := os.ReadFile(projectsFile)
	if err != nil {
		return errors.New("NO-GO : le nom des Jobs de démonstration ne permet pas de les distinguer de ceux d’un autre dépôt du contrat")
	}
	doc, err := parseProjectContractDoc(raw)
	if err != nil {
		return errors.New("NO-GO : le nom des Jobs de démonstration ne permet pas de les distinguer de ceux d’un autre dépôt du contrat")
	}
	expectedRepo := d.Config.AdminUser + "/demo-public"
	for _, p := range doc.Projects {
		if p.Repo == expectedRepo {
			continue
		}
		parts := strings.Split(p.Repo, "/")
		last := strings.ReplaceAll(strings.ToLower(parts[len(parts)-1]), "_", "-")
		if last == "demo-public" {
			return errors.New("NO-GO : le nom des Jobs de démonstration ne permet pas de les distinguer de ceux d’un autre dépôt du contrat")
		}
	}
	return nil
}

func (d *Deps) publicWorkersRemove(projectsFile string, stdout io.Writer) error {
	jobs, err := d.publicWorkersJobs()
	if err != nil {
		return errors.New("NO-GO : les Jobs du projet de démonstration ne peuvent pas être vérifiés")
	}
	if len(jobs) == 0 {
		return nil
	}
	if err := d.checkPublicWorkersUnambiguous(projectsFile); err != nil {
		return err
	}
	args := append([]string{"-n", "mca-workers", "delete", "job"}, jobs...)
	args = append(args, "--ignore-not-found", "--cascade=foreground", "--wait=true", "--timeout=120s")
	if _, err := d.RunKubectl(args...); err != nil {
		return errors.New("NO-GO : les Jobs de démonstration n’ont pas pu être arrêtés ; relancez le retrait une fois la cause corrigée")
	}
	if stdout != nil {
		_, _ = fmt.Fprintf(stdout, "  ok  Jobs de démonstration et pods associés retirés (%d)\n", len(jobs))
	}
	return nil
}

func (d *Deps) controllerEnvVar(name string) (string, error) {
	out, err := d.RunKubectl("-n", "mca-system", "exec", "deploy/mca-controller", "-c", "controller", "--",
		"sh", "-c", `printf '%s' "${`+name+`:-}"`)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

func (d *Deps) publicUIRunnerRestore(projectsFile string) error {
	img, err := d.RunKubectl("-n", "mca-system", "get", "configmap", "mca-demo-public", "--ignore-not-found", "-o", "jsonpath={.data.uiRunner}")
	if err != nil {
		return err
	}
	img = strings.TrimSpace(img)
	if img == "" {
		return nil
	}
	current, err := d.controllerEnvVar("MCA_IMAGE_UI_RUNNER")
	if err != nil {
		return err
	}
	hasUI, uiErr := contractFileHasAnyUI(projectsFile)
	if uiErr == nil && img == current && !hasUI {
		if _, err := d.RunKubectl("-n", "mca-system", "set", "env", "deployment/mca-controller", "MCA_IMAGE_UI_RUNNER-"); err != nil {
			return err
		}
		if _, err := d.RunKubectl("-n", "mca-system", "rollout", "status", "deployment/mca-controller", "--timeout=300s"); err != nil {
			return err
		}
	}
	_, err = d.RunKubectl("-n", "mca-system", "delete", "configmap", "mca-demo-public", "--ignore-not-found")
	return err
}
