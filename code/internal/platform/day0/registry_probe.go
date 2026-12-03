package day0

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// Le résolveur du Mac doit renvoyer exclusivement l'adresse de cette plateforme.
func macRegistryMatches(ctx context.Context, cfg *Config, r Runner) bool {
	gateway, err := netip.ParseAddr(ResolveTraefikLBIP(ctx, cfg, r))
	if err != nil {
		return false
	}
	if ip, err := netip.ParseAddr(cfg.ForgejoHost); err == nil {
		return ip == gateway
	}
	raw, _, err := r.Run(ctx, "dscacheutil", "-q", "host", "-a", "name", cfg.ForgejoHost)
	if err != nil {
		return false
	}
	found := false
	for _, line := range strings.Split(raw, "\n") {
		key, value, _ := strings.Cut(strings.TrimSpace(line), ":")
		if key != "ip_address" && key != "ipv6_address" {
			continue
		}
		for _, address := range strings.Fields(value) {
			ip, err := netip.ParseAddr(address)
			if err != nil || ip != gateway {
				return false
			}
			found = true
		}
	}
	return found
}

func nodeImageCommand(cfg *Config, node string) (string, []string) {
	if cfg.Platform == PlatformLinuxK3s {
		return "k3s", []string{"ctr", "-n", "k8s.io", "images"}
	}
	return "container", []string{"exec", node, "ctr", "-a", "/run/k3s/containerd/containerd.sock", "-n", "k8s.io", "images"}
}

func pushRegistryProbe(ctx context.Context, cfg *Config, r Runner, nodes []string, ref string, stdout io.Writer) error {
	encoded, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "get", "secret", "mca-registry-token", "-o", "jsonpath={.data.token}")...)
	if err != nil || strings.TrimSpace(encoded) == "" {
		return fmt.Errorf("secret mca-registry-token introuvable")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	token := strings.TrimSpace(string(raw))
	if err != nil || token == "" {
		return fmt.Errorf("décodage mca-registry-token impossible")
	}
	if cfg.Platform == PlatformMacOSKiac {
		if macRegistryMatches(ctx, cfg, r) {
			return pushRegistryProbeFromMac(ctx, cfg, r, ref, token)
		}
		_, _ = fmt.Fprintln(stdout, "Test registre depuis le Mac exempté : le DNS de ce Mac ne vise pas cette plateforme (ses noms *.local mènent à une autre) ; amorçage depuis un nœud.")
	}
	arch := "arm64"
	if cfg.Platform == PlatformLinuxK3s {
		arch = runtime.GOARCH
	}
	command, args := nodeImageCommand(cfg, nodes[0])
	alpine := firstNonEmpty(cfg.Images.Alpine, cfg.AlpineImage, "docker.io/library/alpine:3.19.1")
	args = append(args, "push", "--local", "--plain-http", "--platform", "linux/"+arch, "--user", cfg.AdminUser+":"+token, ref, alpine)
	if _, _, err := r.Run(ctx, command, args...); err != nil {
		cleanupRegistryProbe(ctx, cfg, r, nodes)
		return privateCommandFailure("push registre "+ref, err)
	}
	return nil
}

func pushRegistryProbeFromMac(ctx context.Context, cfg *Config, r Runner, ref, token string) (result error) {
	if _, _, err := r.Run(ctx, "crane", "version"); err != nil {
		return fmt.Errorf("crane absent : test de registre impossible")
	}
	dir, err := os.MkdirTemp("", "mca-pulltest-")
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, os.RemoveAll(dir)) }()
	layout := filepath.Join(dir, "oci")
	if err := os.Mkdir(layout, 0700); err != nil {
		return err
	}
	if _, _, err := r.Run(ctx, "tar", "-xf", filepath.Join(cfg.ImagesDir, "docker.io_library_alpine_3.19.1.tar"), "-C", layout); err != nil {
		return fmt.Errorf("extraction de l’image de sonde : %w", err)
	}
	type credentials struct {
		Auth string `json:"auth"`
	}
	auth := base64.StdEncoding.EncodeToString([]byte(cfg.AdminUser + ":" + token))
	data, err := json.Marshal(struct {
		Auths map[string]credentials `json:"auths"`
	}{map[string]credentials{cfg.ForgejoHost: {auth}}})
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "config.json"), data, 0600); err != nil {
		return err
	}
	_, detail, err := r.Run(ctx, "env", "DOCKER_CONFIG="+dir, "crane", "--insecure", "push", layout, ref)
	if err != nil {
		for _, private := range []string{token, url.QueryEscape(token), base64.StdEncoding.EncodeToString([]byte(token)), auth, "Authorization:"} {
			if strings.Contains(detail, private) {
				detail = "diagnostic d’authentification masqué"
				break
			}
		}
		hint := ""
		if strings.Contains(detail, "no route to host") {
			hint = " ; si ping et curl -sk https://<IP VM>:6443/healthz passent, vérifiez Réglages Système → Confidentialité et sécurité → Réseau local. Quittez complètement l’application du terminal (Cmd+Q), puis relancez-la ; sinon autorisez-la dans Réseau local ou essayez un autre terminal."
		}
		lines := strings.Split(strings.TrimSpace(detail), "\n")
		last := []rune(lines[len(lines)-1])
		return fmt.Errorf("push vers le registre Forgejo refusé : %s%s", string(last[:min(200, len(last))]), hint)
	}
	return nil
}

func cleanupRegistryProbe(ctx context.Context, cfg *Config, r Runner, nodes []string) {
	path := "/packages/" + url.PathEscape(cfg.AdminUser)
	code, body := forgejoAPI(ctx, cfg, r, "GET", path+"?type=container&q=mca-pulltest&limit=50", "")
	var packages []struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	}
	if code == 200 && json.Unmarshal([]byte(body), &packages) == nil {
		for _, pkg := range packages {
			if pkg.Name == "mca-pulltest" && pkg.Version != "" {
				_, _ = forgejoAPI(ctx, cfg, r, "DELETE", path+"/container/mca-pulltest/"+url.PathEscape(pkg.Version), "")
			}
		}
	}
	for _, node := range nodes {
		command, args := nodeImageCommand(cfg, node)
		raw, _, _ := r.Run(ctx, command, append(args, "ls", "-q")...)
		for _, ref := range strings.Fields(raw) {
			if strings.Contains(ref, "/mca-pulltest:") || strings.Contains(ref, "/mca-pulltest@") {
				_, _, _ = r.Run(ctx, command, append(args, "rm", ref)...)
			}
		}
	}
}

var invalidProbeName = regexp.MustCompile("[^a-z0-9]")

func testRegistryPull(ctx context.Context, cfg *Config, r Runner, stdout, stderr io.Writer) (int, int, error) {
	_, _ = fmt.Fprintln(stdout, "\n=== Registre : push puis pull réel depuis chaque nœud ===")
	if _, err := readTraefikClusterIP(ctx, cfg, r); err != nil {
		return 0, 0, err
	}
	out, serr, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("get", "nodes", "-o", "jsonpath={.items[*].metadata.name}")...)
	if err != nil {
		return 0, 0, fmt.Errorf("lecture des nœuds : %w (%s)", err, strings.TrimSpace(serr))
	}
	nodes := strings.Fields(out)
	if len(nodes) == 0 {
		return 0, 0, fmt.Errorf("aucun nœud pour le test du registre")
	}
	ref := fmt.Sprintf("%s/%s/mca-pulltest:pulltest-%d", cfg.ForgejoHost, cfg.AdminUser, time.Now().UnixNano())
	if err := pushRegistryProbe(ctx, cfg, r, nodes, ref, stdout); err != nil {
		return 0, len(nodes), err
	}
	defer cleanupRegistryProbe(ctx, cfg, r, nodes)
	var failed []string
	for _, node := range nodes {
		if err := pullRegistryProbe(ctx, cfg, r, node, ref); err != nil {
			_, _ = fmt.Fprintf(stderr, "  ⚠ nœud %s : pull ÉCHEC (%v)\n", node, err)
			failed = append(failed, node)
		} else {
			_, _ = fmt.Fprintf(stdout, "  ✔ nœud %s : image téléchargée depuis %s (HTTP)\n", node, cfg.ForgejoHost)
		}
	}
	ok := len(nodes) - len(failed)
	if len(failed) > 0 {
		return ok, len(nodes), fmt.Errorf("échec du tirage d'image depuis le registre sur : %s", strings.Join(failed, ", "))
	}
	return ok, len(nodes), nil
}

func pullRegistryProbe(ctx context.Context, cfg *Config, r Runner, node, ref string) (err error) {
	suffix := invalidProbeName.ReplaceAllString(node, "-")
	pod := "mca-pulltest-" + suffix[:min(30, len(suffix))]
	deletePod := func() error {
		_, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-workers", "delete", "pod", pod, "--ignore-not-found")...)
		return err
	}
	if err := deletePod(); err != nil {
		return err
	}
	manifest := fmt.Sprintf(`apiVersion: v1
kind: Pod
metadata:
  name: %s
  namespace: mca-workers
spec:
  nodeName: %s
  restartPolicy: Never
  automountServiceAccountToken: false
  securityContext: {runAsNonRoot: true, runAsUser: 10001, seccompProfile: {type: RuntimeDefault}}
  containers:
    - name: pulltest
      image: %s
      imagePullPolicy: Always
      command: ["true"]
      securityContext: {allowPrivilegeEscalation: false, capabilities: {drop: [ALL]}}
`, pod, node, ref)
	if _, detail, err := r.RunStdin(ctx, strings.NewReader(manifest), "kubectl", cfg.KubectlArgs("apply", "-f", "-")...); err != nil {
		return fmt.Errorf("création de la sonde : %w (%s)", err, strings.TrimSpace(detail))
	}
	defer func() {
		if cleanupErr := deletePod(); err == nil {
			err = cleanupErr
		}
	}()
	var phase, reason string
	waitErr := waitForCondition(ctx, cfg, "pod "+pod, 120*time.Second, 3*time.Second, func() (bool, string) {
		raw, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-workers", "get", "pod", pod, "-o", "json")...)
		var pp k8sPodPhase
		if err != nil || json.Unmarshal([]byte(raw), &pp) != nil {
			return false, "lecture pod"
		}
		phase = pp.Status.Phase
		if len(pp.Status.ContainerStatuses) > 0 && pp.Status.ContainerStatuses[0].State.Waiting != nil {
			reason = pp.Status.ContainerStatuses[0].State.Waiting.Message
		}
		return phase == "Succeeded" || phase == "Failed", phase
	})
	if phase == "Succeeded" {
		return nil
	}
	if reason != "" {
		rs := []rune(reason)
		return fmt.Errorf("%s", string(rs[:min(200, len(rs))]))
	}
	if waitErr != nil {
		return waitErr
	}
	return fmt.Errorf("phase %s", phase)
}
