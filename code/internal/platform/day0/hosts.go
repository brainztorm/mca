package day0

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/platform/hostsfile"
)

// managedHostsNames retourne la liste ordonnée des noms locaux gérés dans le fichier hosts.
func managedHostsNames(cfg *Config) []string {
	return []string{
		cfg.ForgejoHost,
		cfg.WoodpeckerHost,
		cfg.SonarQubeHost,
		cfg.ArgoCDHost,
	}
}

// ResolveTraefikLBIP lit l'adresse IP du LoadBalancer Traefik (ou `cfg.TraefikLBIP` si déjà fixée).
func ResolveTraefikLBIP(ctx context.Context, cfg *Config, r Runner) string {
	if strings.TrimSpace(cfg.TraefikLBIP) != "" {
		return strings.TrimSpace(cfg.TraefikLBIP)
	}
	ns := cfg.GatewayNS
	if ns == "" {
		ns = "kiac-gateway"
	}
	out, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", ns, "get", "svc", "traefik",
		"-o", "jsonpath={.status.loadBalancer.ingress[0].ip}")...)
	if err == nil && strings.TrimSpace(out) != "" {
		return strings.TrimSpace(out)
	}
	return ""
}

// HostsCurrentIP retourne la dernière IP associée à `host` dans `cfg.MacHostsFile`.
func HostsCurrentIP(cfg *Config, host string) string {
	raw, err := os.ReadFile(cfg.MacHostsFile)
	if err != nil {
		return ""
	}
	last := ""
	for _, line := range strings.Split(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) < 2 {
			continue
		}
		for _, f := range fields[1:] {
			if f == host {
				last = fields[0]
			}
		}
	}
	return last
}

// HostsMatchIP vérifie que tous les noms gérés pointent vers `ip` dans `cfg.MacHostsFile`.
func HostsMatchIP(cfg *Config, ip string) bool {
	if ip == "" {
		return false
	}
	for _, h := range managedHostsNames(cfg) {
		if HostsCurrentIP(cfg, h) != ip {
			return false
		}
	}
	return true
}

// updateInstallHosts attend l'intervention de l'administrateur en cas d'installation sans terminal.
func updateInstallHosts(ctx context.Context, cfg *Config, r Runner, stdin io.Reader, stdout, stderr io.Writer) error {
	ip := ResolveTraefikLBIP(ctx, cfg, r)
	if ip == "" {
		return fmt.Errorf("adresse de la passerelle du cluster illisible : %s non modifié", cfg.MacHostsFile)
	}
	err := syncHosts(ctx, cfg, ip, stdin, stdout, stderr)
	if !errors.Is(err, hostsfile.ErrNoTerminal) {
		return err
	}

	_, _ = fmt.Fprintf(stderr, "  ⚠ %v. Lancez dans un terminal : mca-platform day0 --update-hosts\n", err)
	_, _ = fmt.Fprintln(stdout, "  En attente (10 min max)...")
	const timeout = 600 * time.Second
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := waitForCondition(waitCtx, cfg, cfg.MacHostsFile, timeout, 5*time.Second, func() (bool, string) {
		return HostsMatchIP(cfg, ip), ""
	}); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(stdout, "  ✓ %s → %s\n", strings.Join(managedHostsNames(cfg), " "), ip)
	return nil
}

func syncHosts(ctx context.Context, cfg *Config, ip string, stdin io.Reader, stdout, stderr io.Writer) error {
	path := cfg.MacHostsFile
	actual, actualErr := resolvedFile(path)
	local, localErr := resolvedFile(filepath.Join(cfg.RootDir, ".local", "hosts"))
	private := actualErr == nil && localErr == nil && actual == local
	raw, err := os.ReadFile(path)
	if err != nil && (!private || !os.IsNotExist(err)) {
		return err
	}
	hosts := managedHostsNames(cfg)
	current := string(raw)
	if hostsfile.HostsMatchIP(current, ip, hosts) {
		_, _ = fmt.Fprintf(stdout, "  ✓ %s est à jour : %s → %s\n", path, strings.Join(hosts, " "), ip)
		return nil
	}
	if ip != "" || hostsfile.CountManagedHostLines(current, hosts) > 0 {
		updated := hostsfile.RenderHostsContent(current, ip, hosts)
		if err := hostsfile.Write(ctx, path, updated, current, ip, hosts, private, stdin, stdout, stderr); err != nil {
			return err
		}
		raw, err = os.ReadFile(path)
		if err != nil {
			return err
		}
	}
	if ip == "" {
		if hostsfile.CountManagedHostLines(string(raw), hosts) > 0 {
			return fmt.Errorf("des lignes MCA restent dans %s", path)
		}
		_, _ = fmt.Fprintf(stdout, "  ✓ aucune ligne MCA dans %s\n", path)
	} else {
		if !hostsfile.HostsMatchIP(string(raw), ip, hosts) {
			return fmt.Errorf("après la mise à jour, %s ne mène toujours pas au cluster (%s)", path, ip)
		}
		_, _ = fmt.Fprintf(stdout, "  ✓ %s → %s\n", strings.Join(hosts, " "), ip)
	}
	return nil
}

func runUpdateHosts(ctx context.Context, cfg *Config, r Runner, stdin io.Reader, stdout, stderr io.Writer) int {
	if err := NormalizeContext(ctx, cfg, r); err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}
	ip := ""
	if HasContext(ctx, cfg, r) {
		ip = ResolveTraefikLBIP(ctx, cfg, r)
		if ip == "" {
			_, _ = fmt.Fprintf(stderr, "adresse de la passerelle du cluster illisible (cluster arrêté ?) : %s non modifié.\n", cfg.MacHostsFile)
			return 1
		}
	} else {
		_, _ = fmt.Fprintf(stdout, "Contexte %s absent : pas de cluster MCA ; les lignes MCA éventuelles sont retirées.\n", cfg.KubeContext)
	}
	if err := syncHosts(ctx, cfg, ip, stdin, stdout, stderr); err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		if errors.Is(err, hostsfile.ErrNoTerminal) {
			_, _ = fmt.Fprintln(stderr, "Lancez dans un terminal : mca-platform day0 --update-hosts")
			return 3
		}
		return 1
	}
	if cfg.Env["MCA_DEMARRAGE_EN_COURS"] != "1" {
		var state struct {
			Incomplete bool `json:"demarrage_inacheve"`
		}
		raw, _ := os.ReadFile(cfg.StateFile)
		if json.Unmarshal(raw, &state) == nil && state.Incomplete {
			_, _ = fmt.Fprintln(stdout, "  ⚠ démarrage inachevé : lancez mca-platform platform start pour le finir (quelques secondes si tout tourne déjà).")
		}
	}
	return 0
}
