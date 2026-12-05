package ops

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (s operation) setupBrewPrefix(root string) string {
	return s.envValue(root, "MCA_BREW_PREFIX", "/opt/homebrew")
}

func (s operation) enableSetupBrew(root string) (func(), error) {
	prefix := s.setupBrewPrefix(root)
	path := s.getenv("PATH")
	restore := func() { _ = s.setenv("PATH", path) }
	if _, err := s.lookPath("brew"); err != nil {
		if s.brewPath() == "" {
			return restore, fmt.Errorf("commande Homebrew absente après installation")
		}
		if err := s.setenv("PATH", filepath.Join(prefix, "bin")+string(os.PathListSeparator)+path); err != nil {
			return restore, err
		}
	}
	profile := filepath.Join(s.getenv("HOME"), ".zprofile")
	raw, err := os.ReadFile(profile)
	if err != nil && !os.IsNotExist(err) {
		return restore, err
	}
	if strings.Contains(string(raw), "brew shellenv") {
		return restore, nil
	}
	f, err := os.OpenFile(profile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return restore, err
	}
	brew := filepath.Join(prefix, "bin", "brew")
	if strings.ContainsAny(brew, " \t'\"$`\\") {
		brew = "'" + strings.ReplaceAll(brew, "'", "'\\''") + "'"
	}
	_, err = fmt.Fprintf(f, "\neval \"$(%s shellenv zsh)\"\n", brew)
	cerr := f.Close()
	if err != nil {
		return restore, err
	}
	return restore, cerr
}

func (s operation) installSetupBrew(in io.Reader, out, errOut io.Writer) error {
	_, _ = fmt.Fprintln(out, "Mot de passe du Mac : pour installer Homebrew.")
	if s.stream(2*time.Minute, nil, in, out, errOut, "sudo", "-v") != 0 {
		return fmt.Errorf("mot de passe du Mac refusé ou absent : relancez setup dans un terminal")
	}
	const address = "https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh"
	r := s.captureCommand(5*time.Minute, nil, nil, "curl", "-fsSL", address)
	if r.Err != nil || r.Stdout == "" {
		return fmt.Errorf("téléchargement de l’installeur Homebrew impossible")
	}
	if s.stream(30*time.Minute, []string{"NONINTERACTIVE=1"}, strings.NewReader(r.Stdout), out, errOut, "/bin/bash", "-s") != 0 {
		return fmt.Errorf("installation de Homebrew en échec")
	}
	return nil
}

type brewUpgrade struct {
	f       setupFormula
	version string
	managed bool
}
type setupTools struct {
	bundle, container bool
	upgrades          []brewUpgrade
}

func (s operation) inspectSetupTools(root string) setupTools {
	var tools setupTools
	for _, cmd := range []string{"kubectl", "helm", "crane", "kiac", "go", "golangci-lint"} {
		if _, err := s.lookPath(cmd); err != nil {
			tools.bundle = true
		}
	}
	_, err := s.lookPath("container")
	tools.container = err != nil
	for _, f := range setupFormulas(root) {
		if f.minimum == "" {
			continue
		}
		v, managed := s.setupToolVersion(f)
		if v != "" && compareSetupVersion(v, f.minimum) < 0 {
			tools.upgrades = append(tools.upgrades, brewUpgrade{f, v, managed})
		}
	}
	return tools
}

func (u brewUpgrade) command(verb string) []string {
	args := []string{verb}
	if u.f.kind == "cask" {
		args = append(args, "--cask")
	}
	return append(args, u.f.formula)
}

func (u brewUpgrade) description(runtime operation, root string) string {
	text := fmt.Sprintf("%s %s sous le minimum %s", u.f.name, u.version, u.f.minimum)
	if u.managed {
		return text + " : brew " + strings.Join(u.command("upgrade"), " ")
	}
	fix := "retirez-le, puis : brew " + strings.Join(u.command("install"), " ")
	if u.f.name == "container" {
		fix = runtime.envValue(root, "MCA_CONTAINER_UNINSTALL", "/usr/local/bin/uninstall-container.sh") + " -d (enlève les images et les machines), puis : brew install container"
	}
	return text + " hors Homebrew : " + fix
}

func (s setupTools) actions(runtime operation, root string) []string {
	var result []string
	if s.bundle {
		result = append(result, "brew bundle --file config/Brewfile --no-upgrade")
	}
	if s.container {
		result = append(result, "brew install container")
	}
	for _, u := range s.upgrades {
		result = append(result, u.description(runtime, root))
	}
	return result
}

func (s operation) installSetupTools(root string, in io.Reader, out, errOut io.Writer) error {
	tools := s.inspectSetupTools(root)
	run := func(args ...string) error {
		if s.stream(45*time.Minute, nil, in, out, errOut, "brew", args...) != 0 {
			return fmt.Errorf("brew %s en échec", strings.Join(args, " "))
		}
		return nil
	}
	if tools.bundle {
		if err := run("bundle", "--file", filepath.Join(root, "config", "Brewfile"), "--no-upgrade"); err != nil {
			return err
		}
	}
	if tools.container {
		if err := run("install", "container"); err != nil {
			return err
		}
	}
	for _, u := range s.inspectSetupTools(root).upgrades {
		if !u.managed {
			return fmt.Errorf("%s", u.description(s, root))
		}
		if err := run(u.command("upgrade")...); err != nil {
			return err
		}
	}
	if pending := s.inspectSetupTools(root).actions(s, root); len(pending) > 0 {
		return fmt.Errorf("un outil de config/Brewfile ou container manque après installation, ou sa version est insuffisante : %s", strings.Join(pending, " ; "))
	}
	return nil
}
