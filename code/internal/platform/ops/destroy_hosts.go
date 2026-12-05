package ops

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/brainztorm/mca/code/internal/platform/hostsfile"
)

func (o operation) folderHostNames(cfg *FolderConfig) []string {
	return []string{
		o.envValue(cfg.PlatformDir, "FORGEJO_HOST", "forgejo.mca.local"),
		o.envValue(cfg.PlatformDir, "WOODPECKER_HOST", "woodpecker.mca.local"),
		o.envValue(cfg.PlatformDir, "SONARQUBE_HOST", "sonarqube.mca.local"),
		o.envValue(cfg.PlatformDir, "ARGOCD_HOST", "argocd.mca.local"),
	}
}

// removeDestroyHosts vérifie le contenu final, y compris après un refus du mot de passe.
func removeDestroyHosts(cfg *FolderConfig, stdin io.Reader, stdout, stderr io.Writer) {
	path, _ := resolveHostsFile(cfg)
	hosts := (operation{}).folderHostNames(cfg)
	data, err := os.ReadFile(path)
	if err == nil && CountManagedHostLines(string(data), hosts) > 0 {
		content := RenderHostsContent(string(data), "", hosts)
		err = hostsfile.Write(context.Background(), path, content, string(data), "", hosts, platformPrivateHosts(cfg, path), stdin, stdout, stderr)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "⚠ %s : %v\n", path, err)
		}
		data, err = os.ReadFile(path)
	}
	switch {
	case err != nil && !os.IsNotExist(err):
		_, _ = fmt.Fprintf(stderr, "⚠ Cluster supprimé, vérification de %s impossible : %v\n", path, err)
	case CountManagedHostLines(string(data), hosts) > 0:
		_, _ = fmt.Fprintf(stderr, "⚠ Cluster supprimé, mais des lignes MCA restent dans %s : lancez dans un terminal mca-platform day0 --update-hosts (mot de passe du Mac demandé).\n", path)
	default:
		_, _ = fmt.Fprintln(stdout, "✔ Système remis à l'état originel sans laisser de trace.")
	}
}
