// Package hostsfile met à jour les entrées MCA du fichier hosts du Mac.
package hostsfile

import (
	"context"
	"errors"
	"fmt"
	"golang.org/x/term"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// ManagedHosts liste les noms d'hôtes gérés par MCA dans le fichier hosts (C-120).
var ManagedHosts = []string{
	"forgejo.mca.local",
	"woodpecker.mca.local",
	"sonarqube.mca.local",
	"argocd.mca.local",
}

func managedHostsSet(hosts []string) map[string]bool {
	if len(hosts) == 0 {
		hosts = ManagedHosts
	}
	m := make(map[string]bool, len(hosts))
	for _, h := range hosts {
		m[h] = true
	}
	return m
}

func lineMentionsManagedHost(line string, managed map[string]bool) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, "#") {
		return false
	}
	if idx := strings.IndexByte(trimmed, '#'); idx >= 0 {
		trimmed = strings.TrimSpace(trimmed[:idx])
	}
	fields := strings.Fields(trimmed)
	if len(fields) < 2 {
		return false
	}
	for _, f := range fields[1:] {
		if managed[f] {
			return true
		}
	}
	return false
}

// RenderHostsContent produit le nouveau contenu d'un fichier hosts en préservant
// intégralement toutes les entrées étrangères, commentaires et lignes vides (C-120).
// Si ip est vide, les entrées MCA sont simplement retirées.
func RenderHostsContent(existing, ip string, hosts []string) string {
	if len(hosts) == 0 {
		hosts = ManagedHosts
	}
	managed := managedHostsSet(hosts)
	var kept []string
	if existing != "" {
		lines := strings.Split(strings.TrimSuffix(existing, "\n"), "\n")
		for _, line := range lines {
			if lineMentionsManagedHost(line, managed) {
				continue
			}
			kept = append(kept, line)
		}
	}
	if strings.TrimSpace(ip) != "" {
		for _, h := range hosts {
			kept = append(kept, fmt.Sprintf("%s %s", strings.TrimSpace(ip), h))
		}
	}
	if len(kept) == 0 {
		return ""
	}
	return strings.Join(kept, "\n") + "\n"
}

// HostsMatchIP vérifie que tous les noms gérés résolvent vers l'adresse ip dans le contenu donné.
func HostsMatchIP(content, ip string, hosts []string) bool {
	if strings.TrimSpace(ip) == "" {
		return false
	}
	if len(hosts) == 0 {
		hosts = ManagedHosts
	}
	resolved := hostAddresses(content)
	for _, h := range hosts {
		if resolved[h] != strings.TrimSpace(ip) {
			return false
		}
	}
	return true
}

func hostAddresses(content string) map[string]string {
	resolved := map[string]string{}
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if idx := strings.IndexByte(trimmed, '#'); idx >= 0 {
			trimmed = strings.TrimSpace(trimmed[:idx])
		}
		fields := strings.Fields(trimmed)
		if len(fields) < 2 {
			continue
		}
		for _, h := range fields[1:] {
			resolved[h] = fields[0]
		}
	}
	return resolved
}

// CountManagedHostLines compte les lignes actives (non commentées) mentionnant un hôte géré par MCA.
func CountManagedHostLines(content string, hosts []string) int {
	managed := managedHostsSet(hosts)
	n := 0
	for _, line := range strings.Split(content, "\n") {
		if lineMentionsManagedHost(line, managed) {
			n++
		}
	}
	return n
}

var ErrNoTerminal = errors.New("pas de terminal pour demander le mot de passe")

func Write(ctx context.Context, path, content, old, ip string, hosts []string, private bool, stdin io.Reader, stdout, stderr io.Writer) error {
	dir := os.Getenv("MCA_MAC_HOSTS_TMPDIR")
	if private {
		dir = filepath.Dir(path)
	}
	tmp, err := os.CreateTemp(dir, "mca-hosts.*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	_, err = tmp.WriteString(content)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if private {
		if err := os.Chmod(tmp.Name(), 0644); err != nil {
			return err
		}
		if err := os.Rename(tmp.Name(), path); err != nil {
			return err
		}
		if ip == "" {
			_, _ = fmt.Fprintf(stdout, "✔ lignes MCA retirées de %s\n", path)
		}
		return nil
	}

	_, _ = fmt.Fprintf(stdout, "Mise à jour de %s : mot de passe administrateur du Mac nécessaire.\n", path)
	if ip == "" {
		_, _ = fmt.Fprintln(stdout, "  Pourquoi : le cluster MCA n'existe plus.")
	} else {
		_, _ = fmt.Fprintf(stdout, "  Pourquoi : %s doivent mener au cluster MCA pour votre navigateur et certains outils. Les machines virtuelles changent d'adresse au redémarrage.\n", strings.Join(hosts, ", "))
		addresses := hostAddresses(old)
		for _, host := range hosts {
			current := addresses[host]
			if current == "" {
				current = "(absent)"
			}
			_, _ = fmt.Fprintf(stdout, "  Aujourd'hui : %s → %s ; adresse actuelle du cluster : %s\n", host, current, ip)
		}
	}
	managed := managedHostsSet(hosts)
	for _, line := range strings.Split(old, "\n") {
		if lineMentionsManagedHost(line, managed) {
			_, _ = fmt.Fprintf(stdout, "  ligne retirée : %s\n", line)
		}
	}
	if ip != "" {
		for _, host := range hosts {
			_, _ = fmt.Fprintf(stdout, "  ligne ajoutée : %s %s\n", ip, host)
		}
	}
	const script = `test -s "$1" && /bin/cp "$2" "$2.avant-mca" && /bin/cat "$1" > "$2"`
	_, _ = fmt.Fprintf(stdout, "  copie de sauvegarde : %s.avant-mca\n  sudo /bin/sh -c '%s' sh %q %q\n", path, script, tmp.Name(), path)
	f, ok := stdin.(*os.File)
	if !ok || f == nil || !term.IsTerminal(int(f.Fd())) {
		probe, cancel := context.WithTimeout(ctx, 10*time.Second)
		err := exec.CommandContext(probe, "sudo", "-n", "true").Run()
		cancel()
		if err != nil {
			return fmt.Errorf("%w : lignes laissées", ErrNoTerminal)
		}
	}
	prompt, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(prompt, "sudo", "-p", "Mot de passe administrateur du Mac : ", "/bin/sh", "-c", script, "sh", tmp.Name(), path)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("mise à jour refusée ou en échec : %w", err)
	}
	if ip == "" {
		_, _ = fmt.Fprintf(stdout, "✔ lignes MCA retirées de %s (sauvegarde : %s.avant-mca)\n", path, path)
	}
	return nil
}
