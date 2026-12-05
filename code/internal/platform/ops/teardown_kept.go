package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/platform/drivers"
)

func brewExecutable() string {
	if name, err := exec.LookPath("brew"); err == nil {
		return name
	}
	prefix := os.Getenv("MCA_BREW_PREFIX")
	if prefix == "" {
		prefix = "/opt/homebrew"
	}
	name, err := exec.LookPath(filepath.Join(prefix, "bin", "brew"))
	if err != nil {
		return ""
	}
	return name
}

func resolveModelBasePath(base, home string) string {
	if base != "" {
		return base
	}
	if raw, err := os.ReadFile(filepath.Join(home, "Library/Application Support/oMLX/base-path")); err == nil {
		first, _, _ := strings.Cut(string(raw), "\n")
		if base := strings.TrimSpace(first); base != "" {
			return base
		}
	}
	return filepath.Join(home, ".omlx")
}

type modelDirectories struct {
	Dirs []string `json:"model_dirs"`
	Dir  string   `json:"model_dir"`
}

func modelStoragePathForHome(base, home string) string {
	var doc struct {
		Model modelDirectories `json:"model"`
	}
	if raw, err := os.ReadFile(filepath.Join(base, "settings.json")); err == nil {
		_ = json.Unmarshal(raw, &doc)
	}
	path := doc.Model.Dir
	if len(doc.Model.Dirs) > 0 && doc.Model.Dirs[0] != "" {
		path = doc.Model.Dirs[0]
	}
	switch {
	case path == "":
		return filepath.Join(base, "models")
	case path == "~":
		return home
	case strings.HasPrefix(path, "~/"):
		return filepath.Join(home, path[2:])
	default:
		return path
	}
}

func (o operation) reportKeptMac(cfg *FolderConfig, stdout io.Writer) {
	_, _ = fmt.Fprintln(stdout, "Ce qui reste sur le Mac. Les commandes suivantes sont à lancer à la main si vous souhaitez enlever ces éléments. Ces logiciels et données peuvent vous appartenir et servir à d’autres projets.")
	count := 0
	line := func(label, command string) { _, _ = fmt.Fprintf(stdout, "  - %s : %s\n", label, command); count++ }
	brew := o.brewPath()
	if brew != "" {
		raw, _ := os.ReadFile(filepath.Join(cfg.PlatformDir, "config", "Brewfile"))
		for _, entry := range strings.Split(string(raw), "\n") {
			fields := strings.Fields(entry)
			if len(fields) < 2 || fields[0] != "brew" && fields[0] != "cask" {
				continue
			}
			formula := strings.Trim(fields[1], "\"")
			name := filepath.Base(formula)
			options := []string{"list"}
			remove := "brew uninstall "
			if fields[0] == "cask" {
				options = append(options, "--cask")
				remove += "--cask "
			}
			version := o.capture(context.Background(), 15*time.Second, nil, nil, brew, append(options, "--versions", name)...)
			if v := strings.TrimSpace(version.Stdout); v != "" && version.Err == nil {
				line(name+" ("+v+")", remove+shellQuote(formula)+"   # d’autres travaux peuvent en dépendre")
			}
		}
	}
	containerFromBrew := false
	if brew != "" {
		res := o.capture(context.Background(), 15*time.Second, nil, nil, brew, "list", "--versions", "container")
		containerFromBrew = res.Err == nil && strings.TrimSpace(res.Stdout) != ""
	}
	uninstall := o.envValue(cfg.PlatformDir, "MCA_CONTAINER_UNINSTALL", "/usr/local/bin/uninstall-container.sh")
	if containerFromBrew {
		line("container (Homebrew)", "container system stop && brew uninstall container")
	} else if pathExists(uninstall) {
		line("container (paquet d'Apple)", shellQuote(uninstall)+" -d   # demande le mot de passe du Mac et efface les images et machines virtuelles de tous les projets")
	}
	if _, err := o.lookPath("container"); err == nil {
		line("builder de container (≈ 23 Go, partagé par les autres projets)", "container builder stop && container builder delete")
	}
	home := o.getenv("HOME")
	apps := o.envValue(cfg.PlatformDir, "MCA_APPLICATIONS_DIR", "/Applications")
	app := filepath.Join(apps, "oMLX.app")
	if isDirFollow(app) {
		line("oMLX", shellQuote(filepath.Join(app, "Contents/MacOS/omlx-cli"))+" stop; rm -rf "+shellQuote(app))
	}
	base := o.modelBasePath(cfg.PlatformDir)
	model := filepath.Join(modelStoragePathForHome(base, home), "mlx-community/Qwen3.5-9B-MLX-4bit")
	if isDirFollow(model) {
		line("modèle de la plateforme rangé par MCA", "rm -rf "+shellQuote(model))
	}
	settings := filepath.Join(base, "settings.json")
	if pathExists(settings + ".avant-mca") {
		line("rétablir les réglages d’oMLX", "mv "+shellQuote(settings+".avant-mca")+" "+shellQuote(settings))
	}
	reportCopies := func(dir, prefix, label, command string) {
		entries, _ := os.ReadDir(dir)
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), prefix) {
				line(label, command+shellQuote(filepath.Join(dir, entry.Name())))
			}
		}
	}
	reportCopies(apps, ".oMLX-installation.", "copie d’oMLX interrompue", "rm -rf ")
	if pathExists(filepath.Join(home, ".omlx")) || pathExists(filepath.Join(home, "Library/Application Support/oMLX")) {
		line("données d’oMLX (réglages, clé et modèles) ", `rm -rf ~/.omlx "$HOME/Library/Application Support/oMLX"   # à garder si vous utilisez oMLX`)
	}
	key := cfg.KeyFile
	if key == "" {
		key = o.envValue(cfg.PlatformDir, "OMLX_API_KEY_FILE", filepath.Join(home, ".omlx", "api_key"))
	}
	reportCopies(filepath.Dir(key), filepath.Base(key)+".avant-mca.", "ancien fichier de clé mis de côté par MCA", "rm ")
	if pathExists(filepath.Join(home, ".kiac")) {
		line("données de kiac", "rm -rf ~/.kiac   # efface aussi vos autres clusters kiac")
	}
	if profile, _ := os.ReadFile(filepath.Join(home, ".zprofile")); strings.Contains(string(profile), "brew shellenv") {
		line("ligne Homebrew du shell", `sed -i '' '/brew shellenv/d' ~/.zprofile`)
	}
	if brew != "" {
		line("Homebrew", `NONINTERACTIVE=1 /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/uninstall.sh)"   # retire tous vos logiciels Homebrew`)
	}
	if count == 0 {
		_, _ = fmt.Fprintln(stdout, "  (rien : aucun outil, oMLX ni donnée de MCA sur ce Mac)")
	}
}

func (o operation) reportTeardownKept(cfg *FolderConfig, platform string, stdout io.Writer) {
	if platform == drivers.PlatformMacKiac {
		o.reportKeptMac(cfg, stdout)
	}
	_, _ = fmt.Fprintln(stdout, "Gardé exprès pour réinstaller (à enlever à la main seulement si vous ne réinstallerez pas) :")
	for _, rel := range []string{".local/downloads", ".local/offline-images", ".local/venv-console"} {
		path := filepath.Join(cfg.PlatformDir, rel)
		if !isDirFollow(path) {
			continue
		}
		if platform != drivers.PlatformMacKiac {
			_, _ = fmt.Fprintf(stdout, "  - %s/ : rm -rf %q\n", rel, path)
			continue
		}
		res := o.capture(context.Background(), 30*time.Second, nil, nil, "du", "-sh", path)
		size := "taille inconnue"
		if fields := strings.Fields(res.Stdout); res.Err == nil && len(fields) > 0 {
			size = fields[0]
		}
		_, _ = fmt.Fprintf(stdout, "  - %s/ (%s) : rm -rf %s\n", rel, size, shellQuote(path))
	}
}
