package ops

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

var (
	productionDigest = regexp.MustCompile("sha256:[0-9a-f]{12}")
	productionCount  = regexp.MustCompile(`count"?: *([0-9]+)`)
)

func productionVersion(manifest string) string {
	version := productionDigest.FindString(manifest)
	if version == "" {
		version = "aucune version promue"
	}
	count := "?"
	if match := productionCount.FindStringSubmatch(manifest); match != nil {
		count = match[1]
	}
	return fmt.Sprintf("%s, %s réplica(s)", version, count)
}

// restoreProductionPreview compare les deux arbres Git avant la confirmation.
func (c commands) restoreProductionPreview(path, repo, ctxName, ns, pod, reposRoot string, stdout io.Writer) ([]string, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = archive.Close() }()
	tree := "repos/" + repo + ".git"
	if _, err := fs.Stat(archive, tree); errors.Is(err, fs.ErrNotExist) {
		_, _ = fmt.Fprintf(stdout, "  ⚠ dépôt de déploiement %s absent de la sauvegarde : effet sur la production inconnu\n", repo)
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	work, err := os.MkdirTemp("", "mca-restauration-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(work) }()
	bare, err := fs.Sub(archive, tree)
	if err != nil {
		return nil, err
	}
	// Extraire seulement les objets et références utiles à la lecture de HEAD.
	for _, name := range []string{"HEAD", "packed-refs", "refs", "objects"} {
		if err := fs.WalkDir(bare, name, func(path string, d fs.DirEntry, walkErr error) error {
			if errors.Is(walkErr, fs.ErrNotExist) && path == name {
				return nil
			}
			if walkErr != nil {
				return walkErr
			}
			if path == "objects/info" {
				return fs.SkipDir
			}
			dest := filepath.Join(work, filepath.FromSlash(path))
			if d.IsDir() {
				return os.MkdirAll(dest, 0700)
			}
			if !d.Type().IsRegular() {
				return fmt.Errorf("entrée Git irrégulière : %s", path)
			}
			in, err := bare.Open(path)
			if err != nil {
				return err
			}
			defer func() { _ = in.Close() }()
			out, err := os.Create(dest)
			if err != nil {
				return err
			}
			_, err = io.Copy(out, in)
			return errors.Join(err, out.Close())
		}); err != nil {
			return nil, err
		}
	}
	oldGit := func(args ...string) string {
		return c.capture(context.Background(), time.Minute, nil, nil, "git", append([]string{"--git-dir=" + work}, args...)...).Stdout
	}
	currentGit := func(args ...string) string {
		cmd := []string{"-n", ns, "exec", "-c", "forgejo", pod, "--", "git", "--git-dir=" + filepath.Join(reposRoot, repo+".git")}
		return c.kubectl(ctxName, time.Minute, append(cmd, args...)...).Stdout
	}
	apps := strings.Fields(oldGit("ls-tree", "--name-only", "HEAD:production") + "\n" + currentGit("ls-tree", "--name-only", "HEAD:production"))
	sort.Strings(apps)
	var changes []string
	for i, app := range apps {
		if i > 0 && app == apps[i-1] {
			continue
		}
		manifest := "HEAD:production/" + app + "/kustomization.yaml"
		now := productionVersion(currentGit("show", manifest))
		old := productionVersion(oldGit("show", manifest))
		if now != old {
			changes = append(changes, fmt.Sprintf("  ⚠ %s : en production aujourd'hui %s → après restauration %s", app, now, old))
		}
	}
	if len(changes) == 0 {
		_, _ = fmt.Fprintln(stdout, "  production : aucune application ne change de version")
	} else {
		_, _ = fmt.Fprintln(stdout, strings.Join(changes, "\n"))
		_, _ = fmt.Fprintln(stdout, "    Argo CD suit le dépôt de déploiement restauré : ces productions reviendront à la version de la sauvegarde")
		_, _ = fmt.Fprintln(stdout, "    (une faille corrigée depuis peut revenir ; Renovate rouvrira la PR de sécurité au passage suivant).")
	}
	return changes, nil
}
