package ops

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

var (
	offlineLatest      = regexp.MustCompile(`[:@]latest\b`)
	offlineGrep        = regexp.MustCompile(`grep -[a-zA-Z]*E`)
	offlineRegistryRef = regexp.MustCompile(`(?:docker\.io|ghcr\.io|quay\.io|mcr\.microsoft\.com|code\.forgejo\.org|public\.ecr\.aws)/[A-Za-z0-9._/-]+:[A-Za-z0-9._-]+`)
	offlineCopyFrom    = regexp.MustCompile(`COPY\s+--from=([^\s]+)`)
	offlineChartImage  = regexp.MustCompile(`image:\s*"?([^"\s]+)`)
)

type offlineInventory struct {
	required map[string]bool
	latest   []string
}

func (inv *offlineInventory) scan(root, rel string) error {
	return filepath.WalkDir(filepath.Join(root, rel), func(path string, d fs.DirEntry, err error) error {
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "node_modules" || d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		dockerfile := strings.HasPrefix(d.Name(), "Dockerfile")
		ext := filepath.Ext(path)
		if !dockerfile && !slices.Contains([]string{".yaml", ".yml", ".sh", ".py", ".json"}, ext) {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		parts := strings.Split(relative, string(filepath.Separator))
		checkLatest := !slices.Contains(parts, "acceptance") && rel != "mca-platform day0"
		checkRefs := !slices.Contains(parts, "locks") && ext != ".yml"
		for n, line := range strings.Split(string(raw), "\n") {
			if checkLatest && offlineLatest.MatchString(line) && !offlineGrep.MatchString(line) {
				inv.latest = append(inv.latest, fmt.Sprintf("%s:%d:%s", relative, n+1, line))
			}
			if checkRefs {
				for _, ref := range offlineRegistryRef.FindAllString(line, -1) {
					inv.required[ref] = true
				}
			}
			if dockerfile {
				fields := strings.Fields(line)
				if len(fields) > 1 && fields[0] == "FROM" && !strings.HasPrefix(fields[1], "$") && !strings.HasPrefix(fields[1], "--") {
					inv.required[fields[1]] = true
				}
				for _, match := range offlineCopyFrom.FindAllStringSubmatch(line, -1) {
					inv.required[match[1]] = true
				}
			}
		}
		return nil
	})
}

func (inv *offlineInventory) renderCharts(c commands, root, work string) error {
	const sonarValues = `community:
  enabled: true
  buildNumber: "25.1.0.102122"
image:
  repository: sonarqube
  tag: "25.1.0.102122-community"
initSysctl:
  enabled: true
initFs:
  enabled: true
monitoringPasscode: "drift-detection"
postgresql:
  enabled: true
  image:
    registry: docker.io
    repository: bitnamilegacy/postgresql
    tag: "17.6.0-debian-12-r4"
`
	sonar := filepath.Join(work, "sonar.yaml")
	if err := os.WriteFile(sonar, []byte(sonarValues), 0600); err != nil {
		return err
	}
	cache := filepath.Join(work, "helm", "repository")
	if err := os.MkdirAll(cache, 0700); err != nil {
		return err
	}
	registry := filepath.Join(work, "registry")
	if err := os.Mkdir(registry, 0700); err != nil {
		return err
	}
	config := filepath.Join(registry, "config.json")
	if err := os.WriteFile(config, []byte(`{"auths":{}}`), 0600); err != nil {
		return err
	}
	env := []string{"HELM_CONFIG_HOME=" + filepath.Dir(cache), "HELM_REPOSITORY_CACHE=" + cache, "HELM_REPOSITORY_CONFIG=" + filepath.Join(filepath.Dir(cache), "repositories.yaml"), "DOCKER_CONFIG=" + registry, "HELM_REGISTRY_CONFIG=" + config}
	for _, args := range [][]string{{"repo", "add", "argo", "https://argoproj.github.io/argo-helm"}, {"repo", "add", "woodpecker", "https://woodpecker-ci.org/"}, {"repo", "add", "sonarqube", "https://SonarSource.github.io/helm-chart-sonarqube"}, {"repo", "update"}} {
		if res := c.capture(context.Background(), 5*time.Minute, env, nil, "helm", args...); res.Err != nil {
			return fmt.Errorf("helm %s : %w, %s", strings.Join(args, " "), res.Err, res.Stderr)
		}
	}
	wood := filepath.Join(root, "code/gitops/infra-gitops/woodpecker/helm-values")
	for _, args := range [][]string{
		{"template", "argocd", "argo/argo-cd", "--version", offlineArgoCDChartVersion, "--namespace", "argocd", "--set", "server.extraArgs={--insecure}"},
		{"template", "woodpecker", "woodpecker/woodpecker", "--version", offlineWoodpeckerChartVersion, "--namespace", "woodpecker", "--values", filepath.Join(wood, "woodpecker-values.yaml")},
		{"template", "woodpecker-mca", "woodpecker/woodpecker", "--version", offlineWoodpeckerChartVersion, "--namespace", "mca-ci", "--values", filepath.Join(wood, "woodpecker-mca-agent-values.yaml")},
		{"template", "sonarqube", "sonarqube/sonarqube", "--version", offlineSonarQubeChartVersion, "--namespace", "sonarqube", "--values", sonar},
		{"template", "forgejo", "oci://code.forgejo.org/forgejo-helm/forgejo", "--version", offlineForgejoChartVersion, "--namespace", "forgejo", "--values", filepath.Join(root, "config/forgejo-values.yaml"), "--set", "ingress.enabled=false", "--set", "test.enabled=false", "--set-string", "image.fullOverride=code.forgejo.org/forgejo/forgejo:16.0.2-rootless", "--set", "image.rootless=true"},
	} {
		res := c.capture(context.Background(), 5*time.Minute, env, nil, "helm", args...)
		if res.Err != nil {
			return fmt.Errorf("rendu Helm %s : %w, %s", args[1], res.Err, res.Stderr)
		}
		if strings.TrimSpace(res.Stdout) == "" {
			return fmt.Errorf("rendu Helm vide pour %s", args[1])
		}
		for _, line := range strings.Split(res.Stdout, "\n") {
			for _, match := range offlineChartImage.FindAllStringSubmatch(line, -1) {
				inv.required[match[1]] = true
			}
		}
	}
	return nil
}

// La liste contrôle aussi les images prérequises des ressources UI quand leur construction est désactivée.
func (o operation) checkOfflineRequirements(root, targetArch string, specs []localImageSpec, targeted bool, stdout, stderr io.Writer) error {
	inv := offlineInventory{required: map[string]bool{}}
	for _, rel := range []string{"code/cmd", "code/internal", "code/images", "code/gitops", "code/demo-app"} {
		if err := inv.scan(root, rel); err != nil {
			return err
		}
	}
	if len(inv.latest) > 0 {
		return fmt.Errorf("tag 'latest' trouvé dans des ressources générées :\n%s", strings.Join(inv.latest, "\n"))
	}
	_, _ = fmt.Fprintln(stdout, "  ✔ Aucun tag latest.")
	if targeted {
		_, _ = fmt.Fprintln(stdout, "Détection de dérive ignorée (--only controller ; un passage complet la refait).")
		return nil
	}
	work, err := os.MkdirTemp("", "mca-drift-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(work) }()
	if err := inv.renderCharts(o.commands, root, work); err != nil {
		return err
	}
	known := map[string]bool{}
	for _, ref := range append(slices.Clone(offlineBaseRemoteImages), offlinePlaywrightImage) {
		known[ref] = true
		known[strings.TrimPrefix(ref, "docker.io/")] = true
		known[strings.TrimPrefix(ref, "docker.io/library/")] = true
	}
	for _, spec := range specs {
		name := "local/" + spec.imageName + ":"
		for ref := range inv.required {
			normalized := strings.TrimPrefix(ref, "docker.io/")
			if strings.HasPrefix(normalized, name) {
				local, err := resolveLocalImage(root, targetArch, spec)
				if err != nil {
					return err
				}
				known[local.ref] = true
				known[strings.TrimPrefix(local.ref, "docker.io/")] = true
				break
			}
		}
	}
	var missing []string
	for ref := range inv.required {
		if !known[ref] {
			missing = append(missing, ref)
		}
	}
	slices.Sort(missing)
	if len(missing) == 0 {
		_, _ = fmt.Fprintln(stdout, "  ✔ Aucune dérive : la liste couvre les charts, manifests, pipelines, Dockerfiles et ressources.")
		return nil
	}
	for _, ref := range missing {
		_, _ = fmt.Fprintln(stdout, "  ⚠ image exigée mais ABSENTE de la liste :", ref)
	}
	_, _ = fmt.Fprintln(stderr, "Ajoutez ces images à la liste du cache, puis relancez.")
	if strict := o.getenv("STRICT_DRIFT"); strict == "" || strict == "1" {
		return fmt.Errorf("dérive de la liste des images")
	}
	return nil
}
