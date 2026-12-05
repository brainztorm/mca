package ops

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var setupStepNames = [...]string{"", "Homebrew", "outils", "moteur", "console", "téléchargements", "oMLX", "adresse", "cache d'images", "Day-0", "jeton", "phase 2", "verdict", "Pause"}

type setupClock struct {
	start     time.Time
	stepStart [len(setupStepNames)]time.Time
	elapsed   [len(setupStepNames)]time.Duration
	current   int
}

func (c *setupClock) begin(step int) {
	now := time.Now()
	if c.current != 0 {
		c.elapsed[c.current] = now.Sub(c.stepStart[c.current])
	}
	c.current = step
	if step != 0 {
		c.stepStart[step] = now
	}
}

func (s operation) setupCommandOutput(name string, args ...string) string {
	r := s.captureCommand(8*time.Second, nil, nil, name, args...)
	if r.Err != nil {
		return ""
	}
	return strings.TrimSpace(r.Stdout)
}

type setupFormula struct{ kind, formula, name, reference, minimum string }

func setupFormulas(root string) []setupFormula {
	raw, _ := os.ReadFile(filepath.Join(root, "config", "Brewfile"))
	var list []setupFormula
	var container setupFormula
	container.name, container.formula, container.kind = "container", "container", "brew"
	for _, line := range strings.Split(string(raw), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		if f[0] != "brew" && f[0] != "cask" {
			for _, mark := range []string{"ref", "min"} {
				if _, v, ok := strings.Cut(line, "# "+mark+" container "); ok {
					vs := strings.Fields(v)
					if len(vs) == 0 {
						continue
					}
					if mark == "ref" {
						container.reference = vs[0]
					} else {
						container.minimum = vs[0]
					}
				}
			}
			continue
		}
		name := strings.Trim(f[1], "\"")
		row := setupFormula{kind: f[0], formula: name, name: filepath.Base(name)}
		for i := 2; i+1 < len(f); i++ {
			switch f[i] {
			case "ref":
				row.reference = f[i+1]
			case "min":
				row.minimum = f[i+1]
			}
		}
		list = append(list, row)
	}
	if container.reference != "" || container.minimum != "" {
		list = append(list, container)
	}
	return list
}

var setupVersionPattern = regexp.MustCompile(`[0-9]+\.[0-9]+\.[0-9]+`)

func (s operation) setupToolVersion(f setupFormula) (version string, managed bool) {
	args := []string{"list"}
	if f.kind == "cask" {
		args = append(args, "--cask")
	}
	args = append(args, "--versions", f.name)
	if fields := strings.Fields(s.setupCommandOutput("brew", args...)); len(fields) >= 2 {
		v, _, _ := strings.Cut(fields[len(fields)-1], "_")
		return v, true
	}
	cmd := map[string][]string{
		"kubernetes-cli": {"kubectl", "version", "--client"},
		"helm":           {"helm", "version", "--short"},
		"kiac":           {"kiac", "version"},
		"crane":          {"crane", "version"},
		"go":             {"go", "version"},
		"golangci-lint":  {"golangci-lint", "--version"},
	}
	call := cmd[f.name]
	if len(call) == 0 {
		call = []string{f.name, "--version"}
	}
	return setupVersionPattern.FindString(s.setupCommandOutput(call[0], call[1:]...)), false
}

func (s operation) setupMacVersions(root string) string {
	var versions, diffs []string
	for _, f := range setupFormulas(root) {
		if f.reference == "" {
			continue
		}
		v, _ := s.setupToolVersion(f)
		if v == "" {
			v = "?"
		}
		line := fmt.Sprintf("%s %s (référence %s)", f.name, v, f.reference)
		versions = append(versions, line)
		if v != "?" && v != f.reference {
			diffs = append(diffs, line)
		}
	}
	app := filepath.Join(s.envValue(root, "MCA_APPLICATIONS_DIR", "/Applications"), "oMLX.app", "Contents", "Info.plist")
	v := s.setupCommandOutput("plutil", "-extract", "CFBundleShortVersionString", "raw", app)
	if v == "" {
		v = "?"
	}
	versions = append(versions, "oMLX "+v)
	if len(diffs) == 0 {
		diffs = []string{"aucun"}
	}
	return "Versions : " + strings.Join(versions, ", ") + "\nÉcarts avec le MacBook Pro de référence : " + strings.Join(diffs, ", ") + "\n"
}

func (c *setupClock) report(runtime operation, root, platform, path, verdict string, stdout, stderr io.Writer) {
	c.begin(0)
	var b strings.Builder
	fmt.Fprintf(&b, "MCA — compte rendu d'installation (%s, plateforme %s", time.Now().Format("2006-01-02 15:04"), platform)
	if platform == "mac-kiac" {
		host := runtime.setupCommandOutput("scutil", "--get", "ComputerName")
		if host == "" {
			host, _ = os.Hostname()
		}
		fmt.Fprintf(&b, ", %s, macOS %s)\n%s", host, runtime.setupCommandOutput("sw_vers", "-productVersion"), runtime.setupMacVersions(root))
	} else {
		b.WriteString(")\n")
	}
	b.WriteString("Durées : ")
	for i, name := range setupStepNames {
		if i == 0 {
			continue
		}
		duration := "—"
		if !c.stepStart[i].IsZero() {
			duration = fmt.Sprintf("%d s", int64(c.elapsed[i].Seconds()))
		}
		fmt.Fprintf(&b, "%d %s %s · ", i, name, duration)
	}
	fmt.Fprintf(&b, "total %d min\nVerdict : %s\n", int64(time.Since(c.start).Minutes()), verdict)
	_, _ = fmt.Fprintln(stdout, "\n"+strings.TrimSuffix(b.String(), "\n"))
	if err := saveSetupReport(path, b.String()); err != nil {
		_, _ = fmt.Fprintf(stderr, "Compte rendu non enregistré dans %s : %v\n", path, err)
	}
}

func saveSetupReport(path, contents string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".setup-report-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	_, err = io.WriteString(tmp, contents)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), path)
}
