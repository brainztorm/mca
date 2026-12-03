package day0

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os/exec"
	"sort"
	"strings"
	"time"
)

type forgejoCollaboratorReq struct {
	Permission string `json:"permission"`
}

type forgejoLabel struct {
	Name string `json:"name"`
}

type forgejoCreateLabelReq struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type forgejoMergeSettingsReq struct {
	AllowMergeCommits           bool   `json:"allow_merge_commits"`
	AllowRebase                 bool   `json:"allow_rebase"`
	AllowRebaseExplicit         bool   `json:"allow_rebase_explicit"`
	AllowSquashMerge            bool   `json:"allow_squash_merge"`
	AllowFastForwardOnlyMerge   bool   `json:"allow_fast_forward_only_merge"`
	DefaultMergeStyle           string `json:"default_merge_style"`
	DefaultDeleteBranchAfterMrg bool   `json:"default_delete_branch_after_merge"`
}

// renderCoreDNSCustomServer produit le bloc CoreDNS `local-hosts.server` pour les noms *.mca.local.
func renderCoreDNSCustomServer(cfg *Config, clusterIP string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s:53 %s:53 %s:53 %s:53 {\n",
		cfg.ForgejoHost, cfg.WoodpeckerHost, cfg.SonarQubeHost, cfg.ArgoCDHost)
	b.WriteString("  errors\n")
	b.WriteString("  hosts {\n")
	fmt.Fprintf(&b, "    %s %s\n", clusterIP, cfg.ForgejoHost)
	fmt.Fprintf(&b, "    %s %s\n", clusterIP, cfg.WoodpeckerHost)
	fmt.Fprintf(&b, "    %s %s\n", clusterIP, cfg.SonarQubeHost)
	fmt.Fprintf(&b, "    %s %s\n", clusterIP, cfg.ArgoCDHost)
	b.WriteString("    fallthrough\n")
	b.WriteString("  }\n")
	b.WriteString("}\n")
	return b.String()
}

func readTraefikClusterIP(ctx context.Context, cfg *Config, r Runner) (string, error) {
	ns := firstNonEmpty(cfg.GatewayNS, "kube-system")
	out, serr, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", ns, "get", "service", "traefik", "-o", "jsonpath={.spec.clusterIP}")...)
	if err != nil {
		return "", fmt.Errorf("ClusterIP du service Traefik illisible : %w (%s)", err, strings.TrimSpace(serr))
	}
	ip := strings.TrimSpace(out)
	if net.ParseIP(ip) == nil {
		return "", errors.New("ClusterIP du service Traefik absente ou invalide")
	}
	return ip, nil
}

// setupGatewayDNS attend Traefik, mémorise son IP LoadBalancer et configure CoreDNS (`coredns-custom`).
func setupGatewayDNS(ctx context.Context, cfg *Config, r Runner, stdout io.Writer) (string, string, error) {
	ns := firstNonEmpty(cfg.GatewayNS, "kube-system")
	if _, serr, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", ns, "rollout", "status", "deployment/traefik", "--timeout=300s")...); err != nil {
		return "", "", fmt.Errorf("attente du déploiement Traefik : %w (%s)", err, strings.TrimSpace(serr))
	}
	lbIP := strings.TrimSpace(cfg.TraefikLBIP)
	if lbIP == "" {
		if err := waitForCondition(ctx, cfg, "service Traefik LoadBalancer", 180*time.Second, 3*time.Second, func() (bool, string) {
			ip := ResolveTraefikLBIP(ctx, cfg, r)
			if net.ParseIP(ip) != nil {
				lbIP = ip
				return true, ""
			}
			return false, "IP LoadBalancer absente"
		}); err != nil {
			return "", "", err
		}
	}
	if lbIP != "" {
		cfg.TraefikLBIP = lbIP
	}

	clusterIP, err := readTraefikClusterIP(ctx, cfg, r)
	if err != nil {
		return lbIP, "", err
	}

	if stdout != nil {
		_, _ = fmt.Fprintf(stdout, "\n=== Gateway Traefik, DNS local et CoreDNS ===\n")
		_, _ = fmt.Fprintf(stdout, "  IP Gateway (Mac) : %s   IP interne (pods/nœuds) : %s\n", lbIP, clusterIP)
	}

	desired := renderCoreDNSCustomServer(cfg, clusterIP)
	curOut, _, _ := r.Run(ctx, "kubectl", cfg.KubectlArgs(
		"-n", "kube-system", "get", "configmap", "coredns-custom",
		"-o", "jsonpath={.data.local-hosts\\.server}",
	)...)
	if curOut != desired {
		if err := applyConfigMapData(ctx, cfg, r, "kube-system", "coredns-custom", map[string]string{
			"local-hosts.server": desired,
		}); err != nil {
			return lbIP, clusterIP, fmt.Errorf("mise à jour ConfigMap coredns-custom : %w", err)
		}
		if _, serr, err := r.Run(ctx, "kubectl", cfg.KubectlArgs(
			"-n", "kube-system", "rollout", "restart", "deployment", "coredns",
		)...); err != nil {
			return lbIP, clusterIP, fmt.Errorf("redémarrage CoreDNS : %w (%s)", err, strings.TrimSpace(serr))
		}
	}
	if _, serr, err := r.Run(ctx, "kubectl", cfg.KubectlArgs(
		"-n", "kube-system", "rollout", "status", "deployment/coredns", "--timeout=600s",
	)...); err != nil {
		return lbIP, clusterIP, fmt.Errorf("attente CoreDNS : %w (%s)", err, strings.TrimSpace(serr))
	}
	if stdout != nil {
		_, _ = fmt.Fprintln(stdout, "  ✔ CoreDNS conforme.")
	}
	return lbIP, clusterIP, nil
}

func renderNodeRegistryDaemonSet(cfg *Config, clusterIP string) string {
	alpineImg := firstNonEmpty(cfg.Images.Alpine, cfg.AlpineImage, "docker.io/library/alpine:3.19.1")
	return fmt.Sprintf(`apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: mca-node-registry
  namespace: kube-system
  labels: {app.kubernetes.io/part-of: mca}
spec:
  selector:
    matchLabels: {app: mca-node-registry}
  template:
    metadata:
      labels: {app: mca-node-registry}
    spec:
      hostPID: true
      tolerations: [{operator: Exists}]
      containers:
        - name: apply
          image: %s
          imagePullPolicy: IfNotPresent
          securityContext: {privileged: true}
          env:
            - {name: GATEWAY_IP, value: %q}
          command: ["/bin/sh", "-c"]
          args:
            - |
              set -eu
              REG='mirrors:
                "%s":
                  endpoint:
                    - "http://%s"'
              printf '%%s\n' "$REG" > /tmp/registries.new
              HOSTLINE="$GATEWAY_IP %s"
              RESULT=unchanged
              nsenter -t 1 -m -- sh -c 'mkdir -p /etc/rancher/k3s; touch /etc/rancher/k3s/registries.yaml'
              CUR="$(nsenter -t 1 -m -- cat /etc/rancher/k3s/registries.yaml)"
              if [ "$CUR" != "$REG" ]; then
                cat /tmp/registries.new | nsenter -t 1 -m -- sh -c 'cat > /etc/rancher/k3s/registries.yaml'
                RESULT=changed
              fi
              if [ "$RESULT" = unchanged ] && ! nsenter -t 1 -m -- test -f "/var/lib/rancher/k3s/agent/etc/containerd/certs.d/%s/hosts.toml"; then RESULT=changed; fi
              nsenter -t 1 -m -- sh -c "grep -q '^$HOSTLINE$' /etc/hosts" || {
                nsenter -t 1 -m -- sh -c "grep -v '[[:space:]]%s$' /etc/hosts > /tmp/hosts.new; echo '$HOSTLINE' >> /tmp/hosts.new; cat /tmp/hosts.new > /etc/hosts"
              }
              if [ "$RESULT" = changed ]; then
                if nsenter -t 1 -m -u -i -n -p -- sh -c 'command -v systemctl >/dev/null && (systemctl restart k3s 2>/dev/null || systemctl restart k3s-agent 2>/dev/null)'; then RESULT=changed-restarted
                elif nsenter -t 1 -m -u -i -n -p -- sh -c 'command -v rc-service >/dev/null && (rc-service k3s restart 2>/dev/null || rc-service k3s-agent restart 2>/dev/null)'; then RESULT=changed-restarted
                else RESULT=changed-manual; fi
              fi
              echo "MCA_RESULT=$RESULT"
              sleep 3600
`, alpineImg, clusterIP, cfg.ForgejoHost, cfg.ForgejoHost, cfg.ForgejoHost, cfg.ForgejoHost, cfg.ForgejoHost)
}

func renderNodeHostsDaemonSet(cfg *Config, clusterIP string) string {
	alpineImg := firstNonEmpty(cfg.Images.Alpine, cfg.AlpineImage, "docker.io/library/alpine:3.19.1")
	return fmt.Sprintf(`apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: mca-node-hosts
  namespace: kube-system
  labels: {app.kubernetes.io/part-of: mca}
spec:
  selector:
    matchLabels: {app: mca-node-hosts}
  template:
    metadata:
      labels: {app: mca-node-hosts}
    spec:
      hostPID: true
      automountServiceAccountToken: false
      tolerations: [{operator: Exists}]
      containers:
        - name: hosts
          image: %s
          imagePullPolicy: IfNotPresent
          securityContext: {privileged: true}
          resources:
            requests: {cpu: 5m, memory: 8Mi}
            limits: {cpu: 50m, memory: 32Mi}
          env:
            - {name: HOSTLINE, value: %q}
          command: ["/bin/sh", "-c"]
          args:
            - |
              while true; do
                nsenter -t 1 -m -- sh -c "grep -qx '$HOSTLINE' /etc/hosts" || {
                  nsenter -t 1 -m -- sh -c "grep -v '[[:space:]]%s$' /etc/hosts > /tmp/hosts.mca; echo '$HOSTLINE' >> /tmp/hosts.mca; cat /tmp/hosts.mca > /etc/hosts"
                  echo "ligne rétablie : $HOSTLINE"
                }
                sleep 30
              done
`, alpineImg, clusterIP+" "+cfg.ForgejoHost, cfg.ForgejoHost)
}

// setupNodeRegistry configure /etc/rancher/k3s/registries.yaml et /etc/hosts sur les nœuds kiac pour le registre HTTP forgejo.mca.local.
func setupNodeRegistry(ctx context.Context, cfg *Config, r Runner, clusterIP string, stdout io.Writer) (string, error) {
	if cfg.Platform != PlatformMacOSKiac {
		return clusterIP, nil
	}
	if net.ParseIP(clusterIP) == nil {
		return clusterIP, errors.New("ClusterIP du service Traefik absente ou invalide")
	}
	if stdout != nil {
		_, _ = fmt.Fprintf(stdout, "\n=== Registre HTTP %s sur les nœuds (K3s) ===\n", cfg.ForgejoHost)
	}
	deleteRegistryDaemonSet := func() error {
		_, serr, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "kube-system", "delete", "daemonset", "mca-node-registry", "--ignore-not-found")...)
		if err != nil {
			return fmt.Errorf("suppression du DaemonSet mca-node-registry : %w (%s)", err, strings.TrimSpace(serr))
		}
		return nil
	}
	if err := deleteRegistryDaemonSet(); err != nil {
		return clusterIP, err
	}
	if _, serr, err := r.RunStdin(ctx, strings.NewReader(renderNodeRegistryDaemonSet(cfg, clusterIP)),
		"kubectl", cfg.KubectlArgs("apply", "-f", "-")...); err != nil {
		return clusterIP, fmt.Errorf("application DaemonSet mca-node-registry : %w (%s)", err, strings.TrimSpace(serr))
	}
	cleaned := false
	defer func() {
		if !cleaned {
			_ = deleteRegistryDaemonSet()
		}
	}()
	if _, serr, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "kube-system", "rollout", "status", "daemonset/mca-node-registry", "--timeout=180s")...); err != nil {
		return clusterIP, fmt.Errorf("attente DaemonSet mca-node-registry : %w (%s)", err, strings.TrimSpace(serr))
	}

	podsOut, serr, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "kube-system", "get", "pods", "-l", "app=mca-node-registry", "-o", "name")...)
	if err != nil {
		return clusterIP, fmt.Errorf("lecture des pods mca-node-registry : %w (%s)", err, strings.TrimSpace(serr))
	}
	pods := strings.Fields(podsOut)
	if len(pods) == 0 {
		return clusterIP, errors.New("aucun pod mca-node-registry")
	}
	changed := false
	manual := false
	for _, pod := range pods {
		resLine := ""
		if err := waitForCondition(ctx, cfg, "résultat "+pod, 120*time.Second, 3*time.Second, func() (bool, string) {
			logs, serr, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "kube-system", "logs", pod)...)
			if err != nil {
				return false, strings.TrimSpace(serr)
			}
			for _, line := range strings.Split(logs, "\n") {
				if result, ok := strings.CutPrefix(strings.TrimSpace(line), "MCA_RESULT="); ok {
					resLine = result
					return true, ""
				}
			}
			return false, "en attente MCA_RESULT"
		}); err != nil {
			return clusterIP, err
		}
		if stdout != nil {
			_, _ = fmt.Fprintf(stdout, "  %s : MCA_RESULT=%s\n", pod, resLine)
		}
		switch resLine {
		case "unchanged":
		case "changed-manual":
			changed = true
			manual = true
		case "changed-restarted":
			changed = true
		default:
			return clusterIP, fmt.Errorf("résultat du pod %s invalide : %q", pod, resLine)
		}
	}
	if err := deleteRegistryDaemonSet(); err != nil {
		return clusterIP, err
	}
	cleaned = true

	if changed {
		if manual {
			if stdout != nil {
				_, _ = fmt.Fprintln(stdout, "  Redémarrage des VM de nœuds (kiac stop/resume) pour que K3s relise registries.yaml...")
			}
			nodesOut, serr, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("get", "nodes", "-o", "jsonpath={.items[*].metadata.name}")...)
			if err != nil {
				return clusterIP, fmt.Errorf("lecture des nœuds pour le registre : %w (%s)", err, strings.TrimSpace(serr))
			}
			nodes := strings.Fields(nodesOut)
			if len(nodes) == 0 {
				return clusterIP, errors.New("aucun nœud à redémarrer pour le registre")
			}
			sort.Sort(sort.Reverse(sort.StringSlice(nodes)))
			var restartErr error
			for _, n := range nodes {
				if _, serr, err := r.Run(ctx, "kiac", "stop", "node", n, "--name", cfg.ClusterName); err != nil {
					restartErr = fmt.Errorf("arrêt du nœud %s : %w (%s)", n, err, strings.TrimSpace(serr))
					break
				}
			}
			if _, serr, err := r.Run(ctx, "kiac", "resume", "cluster", "--name", cfg.ClusterName); err != nil {
				return clusterIP, errors.Join(restartErr, fmt.Errorf("kiac resume cluster %s : %w (%s)", cfg.ClusterName, err, strings.TrimSpace(serr)))
			}
			if restartErr != nil {
				return clusterIP, restartErr
			}
			if err := NormalizeContext(ctx, cfg, r); err != nil {
				return clusterIP, err
			}
			// Réinitialiser TraefikLBIP : les VM peuvent changer d'IP au redémarrage.
			cfg.TraefikLBIP = ""
		}
		if err := waitForCondition(ctx, cfg, "API Kubernetes après redémarrage", 420*time.Second, 3*time.Second, func() (bool, string) {
			_, serr, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("get", "nodes")...)
			if err == nil {
				return true, ""
			}
			return false, strings.TrimSpace(serr)
		}); err != nil {
			return clusterIP, err
		}
		if _, serr, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("wait", "--for=condition=Ready", "nodes", "--all", "--timeout=420s")...); err != nil {
			return clusterIP, fmt.Errorf("nœuds non Ready après redémarrage : %w (%s)", err, strings.TrimSpace(serr))
		}
		_, newClusterIP, err := setupGatewayDNS(ctx, cfg, r, stdout)
		if err != nil {
			return clusterIP, err
		}
		if newClusterIP != "" {
			clusterIP = newClusterIP
		}
	}

	if _, serr, err := r.RunStdin(ctx, strings.NewReader(renderNodeHostsDaemonSet(cfg, clusterIP)),
		"kubectl", cfg.KubectlArgs("apply", "-f", "-")...); err != nil {
		return clusterIP, fmt.Errorf("application DaemonSet mca-node-hosts : %w (%s)", err, strings.TrimSpace(serr))
	}
	if _, serr, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "kube-system", "rollout", "status", "daemonset/mca-node-hosts", "--timeout=180s")...); err != nil {
		return clusterIP, fmt.Errorf("attente DaemonSet mca-node-hosts : %w (%s)", err, strings.TrimSpace(serr))
	}
	if stdout != nil {
		_, _ = fmt.Fprintln(stdout, "  ✔ Configuration du registre sur les nœuds appliquée.")
	}
	return clusterIP, nil
}

// waitForArgoCDWorkloads attend la synchronisation réelle de Woodpecker et de son agent MCA via Argo CD.
func waitForArgoCDWorkloads(ctx context.Context, cfg *Config, r Runner, clusterIP string, stdout io.Writer) error {
	if strings.TrimSpace(clusterIP) == "" {
		return nil
	}
	if stdout != nil {
		_, _ = fmt.Fprintln(stdout, "\n=== Attente des services déployés par Argo CD (Woodpecker) ===")
	}
	if err := waitForCondition(ctx, cfg, "StatefulSet woodpecker-server", 900*time.Second, 5*time.Second, func() (bool, string) {
		_, serr, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "woodpecker", "get", "statefulset", "woodpecker-server")...)
		if err == nil {
			return true, ""
		}
		return false, strings.TrimSpace(serr)
	}); err != nil {
		return err
	}
	if _, serr, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "woodpecker", "rollout", "status", "statefulset/woodpecker-server", "--timeout=600s")...); err != nil {
		return fmt.Errorf("woodpecker-server non prêt : %w (%s)", err, strings.TrimSpace(serr))
	}
	if err := waitForCondition(ctx, cfg, "StatefulSet woodpecker-mca-agent", 600*time.Second, 5*time.Second, func() (bool, string) {
		_, serr, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-ci", "get", "statefulset", "woodpecker-mca-agent")...)
		if err == nil {
			return true, ""
		}
		return false, strings.TrimSpace(serr)
	}); err != nil {
		return err
	}
	if _, serr, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-ci", "rollout", "status", "statefulset/woodpecker-mca-agent", "--timeout=600s")...); err != nil {
		return fmt.Errorf("woodpecker-mca-agent non prêt : %w (%s)", err, strings.TrimSpace(serr))
	}
	if stdout != nil {
		_, _ = fmt.Fprintln(stdout, "  ✔ Woodpecker et agent MCA prêts.")
	}
	return nil
}

// Les sorties et l'erreur d'une commande authentifiée peuvent répéter ses arguments.
func privateCommandFailure(operation string, err error) error {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr != nil && exitErr.ProcessState != nil {
		return fmt.Errorf("%s : code de sortie %d", operation, exitErr.ExitCode())
	}
	return fmt.Errorf("%s : échec de la commande", operation)
}

func isLoopbackHost(host string) bool {
	h := strings.TrimSpace(host)
	return h == "localhost" || strings.HasPrefix(h, "localhost:") ||
		strings.HasPrefix(h, "127.") || strings.HasPrefix(h, "[::1]")
}

// buildGitAuthResolveArgs retourne les options `-c` git pour authentifier et résoudre Forgejo via TRAEFIK_LB_IP
// sans nécessiter que `/etc/hosts` du Mac soit déjà à jour.
func buildGitAuthResolveArgs(cfg *Config, lbIP string) []string {
	var args []string
	if lbIP != "" && !isLoopbackHost(cfg.ForgejoHost) && !strings.Contains(cfg.ForgejoHost, ":") {
		args = append(args,
			"-c", fmt.Sprintf("url.http://%s/.insteadOf=http://%s/", lbIP, cfg.ForgejoHost),
			"-c", fmt.Sprintf("http.extraHeader=Host: %s", cfg.ForgejoHost),
		)
	}
	cred := base64.StdEncoding.EncodeToString([]byte(cfg.AdminUser + ":" + cfg.AdminPass))
	args = append(args, "-c", "http.extraHeader=Authorization: Basic "+cred)
	return args
}

func runForgejoGit(ctx context.Context, cfg *Config, r Runner, dir, operation string, args ...string) error {
	var argv []string
	if dir != "" {
		argv = append(argv, "-C", dir)
	}
	argv = append(argv, buildGitAuthResolveArgs(cfg, ResolveTraefikLBIP(ctx, cfg, r))...)
	argv = append(argv, operation)
	if _, _, err := r.Run(ctx, "git", append(argv, args...)...); err != nil {
		return privateCommandFailure("git "+operation, err)
	}
	return nil
}

func addForgejoCollaborator(ctx context.Context, cfg *Config, r Runner, fullRepo, username string) error {
	if strings.TrimSpace(username) == "" {
		return fmt.Errorf("compte collaborateur absent pour %s", fullRepo)
	}
	body, err := json.Marshal(forgejoCollaboratorReq{Permission: "write"})
	if err != nil {
		return err
	}
	code, _ := forgejoAPI(ctx, cfg, r, "PUT", "/repos/"+fullRepo+"/collaborators/"+username, string(body))
	if code != 200 && code != 201 && code != 204 {
		return fmt.Errorf("ajout collaborateur %s sur %s : HTTP %d", username, fullRepo, code)
	}
	return nil
}

func ensureForgejoRepoLabels(ctx context.Context, cfg *Config, r Runner, fullRepo string) error {
	path := "/repos/" + fullRepo + "/labels"
	have := map[string]bool{}
	for page := 1; !have["renovate"] || !have["security"]; page++ {
		const limit = 50
		code, body := forgejoAPI(ctx, cfg, r, "GET", fmt.Sprintf("%s?limit=%d&page=%d", path, limit, page), "")
		if code != 200 {
			return fmt.Errorf("liste des labels Forgejo de %s : HTTP %d", fullRepo, code)
		}
		var labels []forgejoLabel
		if err := json.Unmarshal([]byte(body), &labels); err != nil || labels == nil {
			return fmt.Errorf("liste des labels Forgejo de %s illisible", fullRepo)
		}
		for _, label := range labels {
			have[label.Name] = true
		}
		if len(labels) < limit {
			break
		}
	}
	for _, want := range []forgejoCreateLabelReq{
		{Name: "renovate", Color: "#0e8a16"},
		{Name: "security", Color: "#d93f0b"},
	} {
		if have[want.Name] {
			continue
		}
		raw, _ := json.Marshal(want)
		code, _ := forgejoAPI(ctx, cfg, r, "POST", path, string(raw))
		if code != 201 {
			return fmt.Errorf("création du label Forgejo %s sur %s : HTTP %d", want.Name, fullRepo, code)
		}
	}
	return nil
}

func setForgejoRepoMergeSettings(ctx context.Context, cfg *Config, r Runner, fullRepo string) error {
	raw, _ := json.Marshal(forgejoMergeSettingsReq{
		AllowMergeCommits:           false,
		AllowRebase:                 false,
		AllowRebaseExplicit:         false,
		AllowSquashMerge:            false,
		AllowFastForwardOnlyMerge:   true,
		DefaultMergeStyle:           "fast-forward-only",
		DefaultDeleteBranchAfterMrg: true,
	})
	code, _ := forgejoAPI(ctx, cfg, r, "PATCH", "/repos/"+fullRepo, string(raw))
	if code != 200 {
		return fmt.Errorf("réglage Forgejo fast-forward-only de %s : HTTP %d", fullRepo, code)
	}
	return nil
}
