package check

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/brainztorm/mca/code/internal/tools/checkprojectrules"
)

const homebrewGolangciLint = "/opt/homebrew/bin/golangci-lint"

// CheckUnit représente une unité exécutable pour la suite Go native ou les tests personnalisés.
type CheckUnit struct {
	Name  string
	Title string
	Run   func(root string) (string, error)
}

// CheckAllOptions configure l'exécution du contrôle qualité natif Go.
type CheckAllOptions struct {
	Root            string
	Sequential      bool
	NoAutoContainer bool
	Targeted        bool
	TargetNames     []string
	Processes       int
	CustomUnits     []CheckUnit // si non vide, utilisé au lieu de la suite Go par défaut (tests unitaires)
}

func runCheckAllCLI(args []string, stdout, stderr io.Writer) int {
	var opts CheckAllOptions
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--all":
			opts.Targeted = false
		case arg == "--sequential":
			opts.Sequential = true
		case arg == "--no-auto-container":
			opts.NoAutoContainer = true
		case arg == "--only":
			opts.Targeted = true
			for i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				i++
				for _, part := range strings.Split(args[i], ",") {
					if p := strings.TrimSpace(part); p != "" {
						opts.TargetNames = append(opts.TargetNames, p)
					}
				}
			}
		case strings.HasPrefix(arg, "--only="):
			opts.Targeted = true
			for _, part := range strings.Split(strings.TrimPrefix(arg, "--only="), ",") {
				if p := strings.TrimSpace(part); p != "" {
					opts.TargetNames = append(opts.TargetNames, p)
				}
			}
		case arg == "--root":
			if i+1 >= len(args) {
				_, _ = fmt.Fprintln(stderr, "option --root requiert une valeur")
				return 2
			}
			i++
			opts.Root = args[i]
		case strings.HasPrefix(arg, "--root="):
			opts.Root = strings.TrimPrefix(arg, "--root=")
		case arg == "--processes":
			if i+1 >= len(args) {
				_, _ = fmt.Fprintln(stderr, "option --processes requiert un entier")
				return 2
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil || n <= 0 {
				_, _ = fmt.Fprintf(stderr, "valeur --processes invalide : %q\n", args[i])
				return 2
			}
			opts.Processes = n
		case strings.HasPrefix(arg, "--processes="):
			raw := strings.TrimPrefix(arg, "--processes=")
			n, err := strconv.Atoi(raw)
			if err != nil || n <= 0 {
				_, _ = fmt.Fprintf(stderr, "valeur --processes invalide : %q\n", raw)
				return 2
			}
			opts.Processes = n
		case arg == "-h" || arg == "--help":
			_, _ = fmt.Fprint(stdout, usageText)
			return 0
		default:
			_, _ = fmt.Fprintf(stderr, "option inconnue : %s (voir mca-check --help)\n", arg)
			return 2
		}
	}
	if opts.Root == "" {
		root, err := RepoRoot("")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, err)
			return 1
		}
		opts.Root = root
	}
	return RunCheckAll(opts, stdout, stderr)
}

// RunCheckAll exécute les contrôles natifs Go selon opts et écrit les marqueurs standards sur stdout/stderr.
func RunCheckAll(opts CheckAllOptions, stdout, stderr io.Writer) int {
	ctx, stop := signalContext()
	defer stop()

	lock, err := AcquireCheckLock(ctx, stderr)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	defer func() { _ = lock.Close() }()

	if opts.Root != "" {
		for _, name := range purgeStaleTestTmp(opts.Root, time.Now()) {
			_, _ = fmt.Fprintf(stdout, "Dossier temporaire obsolète purgé : .local/test-tmp/%s\n", name)
		}
	}

	if opts.Processes <= 0 {
		opts.Processes, _ = strconv.Atoi(os.Getenv("MCA_CHECK_PROCESSES"))
	}
	if opts.Processes <= 0 {
		opts.Processes = runtime.NumCPU()
		if opts.Processes < 1 {
			opts.Processes = 4
		}
	}
	env, cleanup := isolatedGoEnv(opts.Root)
	defer cleanup()

	units := opts.CustomUnits
	if len(units) == 0 {
		units = buildBuiltinUnits(ctx, opts.Root, env)
	}
	if len(opts.TargetNames) != 0 || !opts.Targeted && (opts.Sequential || os.Getenv("MCA_MAP") == "0") {
		return runUnits(ctx, units, opts, stdout, stderr)
	}
	snapshot, err := collectCheckInputs(opts.Root)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	path := filepath.Join(opts.Root, ".local", "test-tmp", "go-test-map.json")
	var previous checkInputMap
	raw, readErr := os.ReadFile(path)
	if opts.Targeted && !opts.Sequential && readErr == nil && json.Unmarshal(raw, &previous) == nil && previous.Version == snapshot.Version && previous.Files != nil {
		paths := snapshot.changes(previous)
		selected := selectedGoUnits(units, paths)
		if len(opts.CustomUnits) == 0 {
			for i, u := range selected {
				if u.Name == "go-test" {
					selected[i].Run = func(root string) (string, error) {
						dir := filepath.Join(root, "code")
						pkgs, err := affectedGoPackages(ctx, dir, env, paths)
						if err != nil || len(pkgs) == 0 {
							return "", err
						}
						return testGoPackages(ctx, dir, env, pkgs)
					}
				}
			}
		}
		_, _ = fmt.Fprintf(stdout, "Carte des tests : %d fichier(s) modifié(s), %d contrôle(s) sur %d.\n", len(paths), len(selected), len(units))
		return runSelectedUnits(ctx, selected, len(units), opts, stdout, stderr)
	}
	if opts.Targeted {
		_, _ = fmt.Fprintln(stdout, "Carte des tests absente ou inutilisable : contrôle complet pour la produire.")
		opts.Targeted = false
	}
	rc := runUnits(ctx, units, opts, stdout, stderr)
	if rc == 0 && !opts.Sequential && os.Getenv("MCA_MAP") != "0" {
		if err := storeCheckMap(path, snapshot); err != nil {
			_, _ = fmt.Fprintln(stderr, err)
			return 1
		}
	}
	return rc
}

func isolatedGoEnv(root string) ([]string, func()) {
	env := make([]string, 0, len(os.Environ())+3)
	stateExplicit := strings.TrimSpace(os.Getenv("MCA_STATE_FILE")) != ""
	for _, kv := range os.Environ() {
		if !stateExplicit && strings.HasPrefix(kv, "MCA_STATE_FILE=") {
			continue
		}
		env = append(env, kv)
	}
	var cleanupDir string
	if !stateExplicit {
		if dir, err := os.MkdirTemp("", "mca-check-state-*"); err == nil {
			cleanupDir = dir
			env = append(env, "MCA_STATE_FILE="+filepath.Join(dir, "mca-state.json"))
		}
	}
	if root != "" {
		if strings.TrimSpace(os.Getenv("GOMODCACHE")) == "" {
			localCache := filepath.Join(root, ".local", "go-cache")
			if st, err := os.Stat(localCache); err == nil && st.IsDir() {
				env = append(env, "GOMODCACHE="+localCache)
			}
		}
		if strings.TrimSpace(os.Getenv("GOPATH")) == "" {
			localGoPath := filepath.Join(root, ".local", "go-path")
			if st, err := os.Stat(localGoPath); err == nil && st.IsDir() {
				env = append(env, "GOPATH="+localGoPath)
			}
		}
	}
	return env, func() {
		if cleanupDir != "" {
			_ = os.RemoveAll(cleanupDir)
		}
	}
}

func allGoPackages(ctx context.Context, codeDir string, env []string) ([]string, error) {
	cmd := exec.CommandContext(ctx, "go", "list", "./...")
	cmd.Dir = codeDir
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("go list ./... : %w\n%s", err, strings.TrimSpace(string(out)))
	}
	var pkgs []string
	for _, line := range strings.Split(string(out), "\n") {
		pkg := strings.TrimSpace(line)
		if pkg == "" {
			continue
		}
		pkgs = append(pkgs, pkg)
	}
	if len(pkgs) == 0 {
		return nil, errors.New("aucun paquet Go trouvé dans " + codeDir)
	}
	return pkgs, nil
}

func testGoPackages(ctx context.Context, codeDir string, env, pkgs []string) (string, error) {
	args := append([]string{"test", "-race", "-count=1"}, pkgs...)
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir, cmd.Env = codeDir, env
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func findGolangciLint() (string, error) {
	if p, err := exec.LookPath("golangci-lint"); err == nil {
		return p, nil
	}
	if st, err := os.Stat(homebrewGolangciLint); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 {
		return homebrewGolangciLint, nil
	}
	return "", fmt.Errorf("golangci-lint introuvable dans PATH ni dans %s", homebrewGolangciLint)
}

func buildBuiltinUnits(ctx context.Context, root string, env []string) []CheckUnit {
	if ctx == nil {
		ctx = context.Background()
	}
	units := []CheckUnit{
		{
			Name:  "go-vet",
			Title: "Analyse statique Go (go vet ./...)",
			Run: func(r string) (string, error) {
				cmd := exec.CommandContext(ctx, "go", "vet", "./...")
				cmd.Dir = filepath.Join(r, "code")
				cmd.Env = env
				out, err := cmd.CombinedOutput()
				return string(out), err
			},
		},
		{
			Name:  "go-test",
			Title: "Tests unitaires Go (go test -race -count=1)",
			Run: func(r string) (string, error) {
				codeDir := filepath.Join(r, "code")
				pkgs, err := allGoPackages(ctx, codeDir, env)
				if err != nil {
					return "", err
				}
				return testGoPackages(ctx, codeDir, env, pkgs)
			},
		},
		{
			Name:  "golangci-lint",
			Title: "Linter Go (golangci-lint run ./...)",
			Run: func(r string) (string, error) {
				bin, err := findGolangciLint()
				if err != nil {
					return "", err
				}
				cmd := exec.CommandContext(ctx, bin, "run", "./...")
				cmd.Dir = filepath.Join(r, "code")
				cmd.Env = env
				out, err := cmd.CombinedOutput()
				return string(out), err
			},
		},
		{
			Name:  "check-project-rules",
			Title: "Règles du projet (check-project-rules)",
			Run: func(r string) (string, error) {
				var outBuf, errBuf bytes.Buffer
				rc := checkprojectrules.Run([]string{"--root", r}, &outBuf, &errBuf)
				combined := strings.TrimSpace(outBuf.String() + "\n" + errBuf.String())
				if rc != 0 {
					return combined, fmt.Errorf("check-project-rules en échec (code %d)", rc)
				}
				return combined, nil
			},
		},
	}

	docPath := filepath.Join(root, "docs", "architecture", "controller.md")
	srcDir := filepath.Join(root, "code", "internal", "controller")
	if docSt, err1 := os.Stat(docPath); err1 == nil && !docSt.IsDir() {
		if srcSt, err2 := os.Stat(srcDir); err2 == nil && srcSt.IsDir() {
			units = append(units, CheckUnit{
				Name:  "controller-doc",
				Title: "Documentation du contrôleur Go (controller-doc)",
				Run: func(r string) (string, error) {
					return RunControllerDoc(
						filepath.Join(r, "docs", "architecture", "controller.md"),
						filepath.Join(r, "code", "internal", "controller"),
					)
				},
			})
		}
	}

	return units
}

func runUnits(ctx context.Context, allUnits []CheckUnit, opts CheckAllOptions, stdout, stderr io.Writer) int {
	selected := allUnits
	if opts.Targeted && len(opts.TargetNames) > 0 {
		selected = nil
		matchedTargets := make(map[string]bool)
		for _, u := range allUnits {
			for _, target := range opts.TargetNames {
				if unitMatches(u, target) {
					selected = append(selected, u)
					matchedTargets[target] = true
					break
				}
			}
		}
		var unknown []string
		for _, t := range opts.TargetNames {
			if !matchedTargets[t] {
				unknown = append(unknown, t)
			}
		}
		if len(unknown) > 0 {
			_, _ = fmt.Fprintf(stderr, "cible(s) inconnue(s) : %s\n", strings.Join(unknown, ", "))
			_, _ = fmt.Fprintf(stdout, "\nCONTRÔLE CIBLÉ EN ÉCHEC : cible inconnue (%s) — le contrôle complet reste exigé avant commit\n", strings.Join(unknown, ", "))
			return 1
		}
	}

	return runSelectedUnits(ctx, selected, len(allUnits), opts, stdout, stderr)
}

func runSelectedUnits(ctx context.Context, selected []CheckUnit, total int, opts CheckAllOptions, stdout, stderr io.Writer) int {
	type result struct {
		unit CheckUnit
		out  string
		err  error
	}
	results := make([]result, len(selected))

	if opts.Sequential || opts.Processes <= 1 {
		for i, u := range selected {
			if ctx != nil && ctx.Err() != nil {
				results[i] = result{unit: u, err: ctx.Err()}
				continue
			}
			_, _ = fmt.Fprintf(stdout, "\n=== %s ===\n", u.Title)
			out, err := u.Run(opts.Root)
			results[i] = result{unit: u, out: out, err: err}
			if out != "" {
				_, _ = fmt.Fprintln(stdout, strings.TrimRight(out, "\n"))
			}
			if err != nil {
				_, _ = fmt.Fprintf(stdout, "  ÉCHEC  %s (%v)\n", u.Title, err)
			} else {
				_, _ = fmt.Fprintf(stdout, "  OK  %s\n", u.Title)
			}
		}
	} else {
		sem := make(chan struct{}, opts.Processes)
		var wg sync.WaitGroup
		for i, u := range selected {
			wg.Add(1)
			go func(idx int, unit CheckUnit) {
				defer wg.Done()
				if ctx != nil {
					select {
					case sem <- struct{}{}:
					case <-ctx.Done():
						results[idx] = result{unit: unit, err: ctx.Err()}
						return
					}
				} else {
					sem <- struct{}{}
				}
				defer func() { <-sem }()
				if ctx != nil && ctx.Err() != nil {
					results[idx] = result{unit: unit, err: ctx.Err()}
					return
				}
				out, err := unit.Run(opts.Root)
				results[idx] = result{unit: unit, out: out, err: err}
			}(i, u)
		}
		wg.Wait()
		for _, r := range results {
			_, _ = fmt.Fprintf(stdout, "\n=== %s ===\n", r.unit.Title)
			if r.err != nil {
				if r.out != "" {
					_, _ = fmt.Fprintln(stdout, strings.TrimRight(r.out, "\n"))
				}
				_, _ = fmt.Fprintf(stdout, "  ÉCHEC  %s (%v)\n", r.unit.Title, r.err)
			} else {
				_, _ = fmt.Fprintf(stdout, "  OK  %s\n", r.unit.Title)
			}
		}
	}

	allGreen := true
	for _, r := range results {
		if r.err != nil {
			allGreen = false
			break
		}
	}
	if ctx != nil && ctx.Err() != nil {
		allGreen = false
	}
	_, _ = fmt.Fprintln(stdout)
	if opts.Targeted {
		if allGreen {
			_, _ = fmt.Fprintf(stdout, "CONTRÔLE CIBLÉ VERT : %d tests sur %d — ce n'est pas le contrôle complet exigé avant commit et compte rendu\n", len(selected), total)
			return 0
		}
		_, _ = fmt.Fprintf(stdout, "CONTRÔLE CIBLÉ EN ÉCHEC : au moins un des %d tests joués (sur %d) est en échec — le contrôle complet reste exigé avant commit\n", len(selected), total)
		return 1
	}
	if allGreen {
		_, _ = fmt.Fprintln(stdout, "TOUS LES CONTRÔLES SONT VERTS")
		return 0
	}
	_, _ = fmt.Fprintln(stdout, "AU MOINS UN CONTRÔLE EN ÉCHEC")
	return 1
}

func unitMatches(u CheckUnit, target string) bool {
	if u.Name == target {
		return true
	}
	return strings.Contains(strings.ToLower(u.Title), strings.ToLower(target))
}
