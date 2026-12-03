package check

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

type checkInputMap struct {
	Version int               `json:"version"`
	Files   map[string]string `json:"files"`
}

var excludedRepoPrefixes = []string{".git/", ".local/", "node_modules/"}

func isExcludedRepoPath(rel string) bool {
	for _, pref := range excludedRepoPrefixes {
		if strings.HasPrefix(rel, pref) {
			return true
		}
	}
	return false
}

func canonicalPath(p string) string {
	abs, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	if realPath, err := filepath.EvalSymlinks(abs); err == nil {
		return realPath
	}
	return abs
}

// trackedRepoFiles renvoie les chemins relatifs (slash POSIX) des fichiers suivis par git
// ou nouveaux non ignorés ; hors dépôt git, parcourt le dossier en écartant .git/, .local/ et node_modules/.
func trackedRepoFiles(root string) []string {
	topCmd := exec.Command("git", "rev-parse", "--show-toplevel")
	topCmd.Dir = root
	if topOut, err := topCmd.Output(); err == nil {
		top := strings.TrimSpace(string(topOut))
		if top != "" && canonicalPath(top) == canonicalPath(root) {
			lsCmd := exec.Command("git", "ls-files", "-co", "--exclude-standard", "-z")
			lsCmd.Dir = root
			if lsOut, err := lsCmd.Output(); err == nil {
				seen := map[string]bool{}
				res := []string{}
				for _, part := range bytes.Split(lsOut, []byte{0}) {
					if len(part) == 0 {
						continue
					}
					n := string(part)
					if seen[n] || isExcludedRepoPath(n) {
						continue
					}
					seen[n] = true
					if fi, err := os.Stat(filepath.Join(root, filepath.FromSlash(n))); err == nil && fi.Mode().IsRegular() {
						res = append(res, n)
					}
				}
				sort.Strings(res)
				return res
			}
		}
	}

	var found []string
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil || rel == "." {
			return nil
		}
		relSlash := filepath.ToSlash(rel)
		if d.IsDir() {
			if isExcludedRepoPath(relSlash + "/") {
				return filepath.SkipDir
			}
			return nil
		}
		if !isExcludedRepoPath(relSlash) {
			found = append(found, relSlash)
		}
		return nil
	})
	sort.Strings(found)
	return found
}

func collectCheckInputs(root string) (checkInputMap, error) {
	snapshot := checkInputMap{Version: 1, Files: map[string]string{}}
	for _, rel := range trackedRepoFiles(root) {
		path := filepath.Join(root, filepath.FromSlash(rel))
		info, err := os.Lstat(path)
		if err != nil {
			return snapshot, err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		file, err := os.Open(path)
		if err != nil {
			return snapshot, err
		}
		h := sha256.New()
		_, err = io.Copy(h, file)
		closed := file.Close()
		if err != nil {
			return snapshot, err
		}
		if closed != nil {
			return snapshot, closed
		}
		snapshot.Files[rel] = hex.EncodeToString(h.Sum(nil))
	}
	return snapshot, nil
}

func (m checkInputMap) changes(old checkInputMap) []string {
	var paths []string
	for path, digest := range m.Files {
		if old.Files[path] != digest {
			paths = append(paths, path)
		}
	}
	for path := range old.Files {
		if _, ok := m.Files[path]; !ok {
			paths = append(paths, path)
		}
	}
	slices.Sort(paths)
	return paths
}

func storeCheckMap(path string, snapshot checkInputMap) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".check-go-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	err = json.NewEncoder(tmp).Encode(snapshot)
	closed := tmp.Close()
	if err != nil {
		return err
	}
	if closed != nil {
		return closed
	}
	return os.Rename(tmp.Name(), path)
}

func selectedGoUnits(units []CheckUnit, paths []string) []CheckUnit {
	wanted := map[string]bool{}
	for _, path := range paths {
		wanted["check-project-rules"] = true
		goFile := strings.HasPrefix(path, "code/") && strings.HasSuffix(path, ".go")
		switch {
		case goFile || path == "code/go.mod" || path == "code/go.sum":
			wanted["go-vet"], wanted["go-test"], wanted["golangci-lint"] = true, true, true
		case strings.Contains(path, ".golangci."):
			wanted["golangci-lint"] = true
		case strings.HasPrefix(path, "config/") || strings.HasPrefix(path, "code/") ||
			path == "docs/manuals/commands/all-commands.md":
			wanted["go-test"] = true
		}
		if path == "docs/architecture/controller.md" || strings.HasPrefix(path, "code/internal/controller/") || strings.HasPrefix(path, "code/internal/check/") {
			wanted["controller-doc"] = true
		}
	}
	var selected []CheckUnit
	for _, u := range units {
		if wanted[u.Name] {
			selected = append(selected, u)
		}
	}
	return selected
}

// go list apporte les dépendances transitives de chaque paquet, y compris les imports de ses tests.
func affectedGoPackages(ctx context.Context, codeDir string, env, paths []string) ([]string, error) {
	changed := map[string]bool{}
	for _, path := range paths {
		if !strings.HasPrefix(path, "code/") || !strings.HasSuffix(path, ".go") {
			return allGoPackages(ctx, codeDir, env)
		}
		changed[canonicalPath(filepath.Join(codeDir, filepath.Dir(strings.TrimPrefix(path, "code/"))))] = true
	}
	cmd := exec.CommandContext(ctx, "go", "list", "-f", `{{.Dir}}|{{.ImportPath}}|{{join .Deps " "}}|{{join .TestImports " "}} {{join .XTestImports " "}}`, "./...")
	cmd.Dir, cmd.Env = codeDir, env
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("lecture des dépendances Go : %w", err)
	}
	type unit struct {
		pkg         string
		deps, tests []string
	}
	var units []unit
	affected := map[string]bool{}
	unseen := len(changed)
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f := strings.Split(line, "|")
		if len(f) != 4 {
			return nil, fmt.Errorf("paquet Go illisible : %s", line)
		}
		if changed[canonicalPath(f[0])] {
			affected[f[1]] = true
			unseen--
		}
		units = append(units, unit{f[1], strings.Fields(f[2]), strings.Fields(f[3])})
	}
	// Un paquet supprimé ou déplacé peut avoir changé les dépendances.
	if unseen != 0 {
		return allGoPackages(ctx, codeDir, env)
	}
	impacted := map[string]bool{}
	for _, u := range units {
		impacted[u.pkg] = affected[u.pkg] || slices.ContainsFunc(u.deps, func(d string) bool { return affected[d] })
	}
	var selected []string
	for _, u := range units {
		if impacted[u.pkg] || slices.ContainsFunc(u.tests, func(d string) bool { return impacted[d] }) {
			selected = append(selected, u.pkg)
		}
	}
	return selected, nil
}
