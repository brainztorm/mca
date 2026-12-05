package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	// stagingPrefix nomme le dossier de préparation, créé sous le kit pour que la publication reste un renommage.
	stagingPrefix = ".staging-"
	// maxBuildWorkers borne les `go build` simultanés : chacun parallélise déjà sa propre compilation.
	maxBuildWorkers = 8
	// stagingMaxAge : au-delà, un dossier de préparation vient d'une fabrication interrompue.
	stagingMaxAge = time.Hour
)

type buildJob struct {
	osName, arch, cmd string
}

func (j buildJob) target() string { return j.osName + "/" + j.arch }
func (j buildJob) rel() string    { return j.osName + "-" + j.arch + "/" + j.cmd }

// compileFunc fabrique l'exécutable de job dans le fichier out.
type compileFunc func(job buildJob, out string) error

// kitBuilder fabrique le kit en trois temps : compilation en parallèle dans un dossier de préparation,
// puis publication des exécutables et du manifeste seulement si tout a réussi. Un échec laisse le kit antérieur intact.
type kitBuilder struct {
	outRoot string
	workers int
	compile compileFunc
	rename  func(from, to string) error
	stdout  io.Writer
}

func buildWorkers() int {
	return max(1, min(runtime.NumCPU(), maxBuildWorkers))
}

// buildEnv respecte GOMODCACHE et GOPATH déjà posés (worktree, intégration) et se replie sinon sur .local/.
func buildEnv(environ []string, root, osName, arch string) []string {
	set := map[string]bool{}
	for _, kv := range environ {
		if key, value, ok := strings.Cut(kv, "="); ok && strings.TrimSpace(value) != "" {
			set[key] = true
		}
	}
	env := append(append([]string{}, environ...),
		"CGO_ENABLED=0", "GOTOOLCHAIN=local", "GOPROXY=off", "GOFLAGS=-mod=readonly", "GOOS="+osName, "GOARCH="+arch)
	if !set["GOMODCACHE"] {
		env = append(env, "GOMODCACHE="+filepath.Join(root, ".local", "go-cache"))
	}
	if !set["GOPATH"] {
		env = append(env, "GOPATH="+filepath.Join(root, ".local", "go-path"))
	}
	return env
}

func goCompile(root string) compileFunc {
	return func(job buildJob, out string) error {
		cmd := exec.Command("go", "build", "-trimpath", "-ldflags", "-s -w", "-o", out, "./cmd/"+job.cmd)
		cmd.Dir = filepath.Join(root, "code")
		cmd.Env = buildEnv(os.Environ(), root, job.osName, job.arch)
		if b, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("%w\n%s", err, b)
		}
		return nil
	}
}

func buildJobs(targets, cmds []string) ([]buildJob, error) {
	var jobs []buildJob
	seen := map[string]bool{}
	for _, target := range targets {
		osName, arch, ok := strings.Cut(strings.TrimSpace(target), "/")
		if !ok || osName == "" || arch == "" {
			return nil, fmt.Errorf("cible invalide %q (attendu os/arch)", target)
		}
		for _, c := range cmds {
			job := buildJob{osName: osName, arch: arch, cmd: strings.TrimSpace(c)}
			if job.cmd == "" || job.cmd != filepath.Base(job.cmd) {
				return nil, fmt.Errorf("commande invalide %q", c)
			}
			if !seen[job.rel()] {
				seen[job.rel()] = true
				jobs = append(jobs, job)
			}
		}
	}
	return jobs, nil
}

func (b kitBuilder) build(targets, cmds []string) error {
	jobs, err := buildJobs(targets, cmds)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(b.outRoot, 0o755); err != nil {
		return err
	}
	purgeStaleStaging(b.outRoot, time.Now())
	staging, err := os.MkdirTemp(b.outRoot, stagingPrefix)
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(staging) }()

	sums, err := b.compileAll(jobs, filepath.Join(staging, "new"))
	if err != nil {
		return err
	}
	manifest := filepath.Join(b.outRoot, "MANIFEST.sha256")
	known, err := readManifest(manifest) // une fabrication partielle complète le manifeste existant, elle ne l'écrase pas
	if err != nil {
		return err
	}
	for i, job := range jobs {
		known[job.rel()] = sums[i]
	}
	if err := b.publish(jobs, staging, manifest, known); err != nil {
		return err
	}
	for i, job := range jobs {
		_, _ = fmt.Fprintf(b.stdout, "ok %-14s %-22s %s\n", job.target(), job.cmd, sums[i][:12])
	}
	_, _ = fmt.Fprintln(b.stdout, "manifeste :", manifest)
	return nil
}

// compileAll compile chaque exécutable dans newDir et rend son empreinte ; au premier échec, plus aucun travail ne démarre.
func (b kitBuilder) compileAll(jobs []buildJob, newDir string) ([]string, error) {
	sums := make([]string, len(jobs))
	errs := make([]error, len(jobs))
	queue := make(chan int)
	stop := make(chan struct{})
	var stopOnce sync.Once
	var wg sync.WaitGroup
	for range max(1, min(b.workers, len(jobs))) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range queue {
				job := jobs[i]
				out := filepath.Join(newDir, filepath.FromSlash(job.rel()))
				err := os.MkdirAll(filepath.Dir(out), 0o755)
				if err == nil {
					err = b.compile(job, out)
				}
				if err == nil {
					sums[i], err = checkFormat(out, job.osName, job.arch)
				}
				if err != nil {
					errs[i] = fmt.Errorf("go build %s pour %s : %w", job.cmd, job.target(), err)
					stopOnce.Do(func() { close(stop) })
				}
			}
		}()
	}
feed:
	for i := range jobs {
		select {
		case <-stop:
			break feed
		case queue <- i:
		}
	}
	close(queue)
	wg.Wait()
	return sums, errors.Join(errs...)
}

// publish remplace les exécutables puis le manifeste par renommage ; au moindre refus, tout ce qui a été remplacé est remis en place.
func (b kitBuilder) publish(jobs []buildJob, staging, manifest string, known map[string]string) (err error) {
	type move struct{ dest, backup string }
	var done []move
	defer func() {
		if err == nil {
			return
		}
		for i := len(done) - 1; i >= 0; i-- {
			m := done[i]
			if rmErr := os.Remove(m.dest); rmErr != nil && !os.IsNotExist(rmErr) {
				err = errors.Join(err, fmt.Errorf("retour arrière de %s : %w", m.dest, rmErr))
				continue
			}
			if m.backup != "" {
				if backErr := os.Rename(m.backup, m.dest); backErr != nil {
					err = errors.Join(err, fmt.Errorf("retour arrière de %s : %w", m.dest, backErr))
				}
			}
		}
	}()

	next := filepath.Join(staging, "MANIFEST.sha256")
	if err := writeManifest(next, known); err != nil {
		return err
	}
	for _, job := range jobs {
		rel := filepath.FromSlash(job.rel())
		dest := filepath.Join(b.outRoot, rel)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		m := move{dest: dest}
		if _, statErr := os.Lstat(dest); statErr == nil {
			m.backup = filepath.Join(staging, "old", rel)
			if err := os.MkdirAll(filepath.Dir(m.backup), 0o755); err != nil {
				return err
			}
			if err := os.Rename(dest, m.backup); err != nil {
				return fmt.Errorf("mise de côté de %s : %w", dest, err)
			}
		} else if !os.IsNotExist(statErr) {
			return statErr
		}
		done = append(done, m)
		if err := b.rename(filepath.Join(staging, "new", rel), dest); err != nil {
			return fmt.Errorf("publication de %s : %w", dest, err)
		}
	}
	if err := b.rename(next, manifest); err != nil {
		return fmt.Errorf("publication de %s : %w", manifest, err)
	}
	return nil
}

func readManifest(path string) (map[string]string, error) {
	known := map[string]string{}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return known, nil
	}
	if err != nil {
		return nil, err
	}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if sum, rel, ok := strings.Cut(line, "  "); ok {
			known[rel] = sum
		}
	}
	return known, nil
}

// writeManifest écrit le manifeste trié par chemin.
func writeManifest(path string, known map[string]string) error {
	rels := make([]string, 0, len(known))
	for rel := range known {
		rels = append(rels, rel)
	}
	sort.Strings(rels)
	var sb strings.Builder
	for _, rel := range rels {
		sb.WriteString(known[rel] + "  " + rel + "\n")
	}
	return os.WriteFile(path, []byte(sb.String()), 0o644)
}

// purgeStaleStaging retire les dossiers de préparation laissés par une fabrication interrompue.
func purgeStaleStaging(outRoot string, now time.Time) {
	entries, err := os.ReadDir(outRoot)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), stagingPrefix) {
			continue
		}
		if info, err := e.Info(); err == nil && now.Sub(info.ModTime()) > stagingMaxAge {
			_ = os.RemoveAll(filepath.Join(outRoot, e.Name()))
		}
	}
}
