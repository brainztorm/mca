package ops

import (
	"context"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/platform/day0"
	"github.com/brainztorm/mca/code/internal/platform/drivers"
)

type operation struct {
	commands
	env                map[string]string
	lookup             func(string) (string, error)
	driver             func(string, *FolderConfig) (drivers.Driver, error)
	reportStartFailure func(string, string, string, string, int64, int, io.Writer, io.Writer) int
}

func (s operation) getenv(key string) string {
	if s.env != nil {
		return s.env[key]
	}
	return os.Getenv(key)
}

func (s operation) setenv(key, value string) error {
	if s.env != nil {
		s.env[key] = value
		return nil
	}
	return os.Setenv(key, value)
}

func (s operation) environment() map[string]string {
	if s.env != nil {
		return maps.Clone(s.env)
	}
	return day0.CurrentEnvMap()
}

func (s operation) envValue(root, key, fallback string) string {
	if s.env == nil {
		return EnvValue(root, key, fallback)
	}
	if value, ok := s.env[key]; ok {
		return value
	}
	values, err := parseEnvFile(filepath.Join(root, "config", "mca.env"), s.env["HOME"])
	if err == nil && values[key] != "" {
		return values[key]
	}
	return fallback
}

func (s operation) projectRoot() string {
	return projectRoot(s.getenv("MCA_PLATFORM_DIR"))
}

func (s operation) loadFolder(root string) (*FolderConfig, error) {
	return loadPlatformFolder(root, s.envValue, s.getenv)
}

func (s operation) lookPath(name string) (string, error) {
	if s.lookup != nil {
		return s.lookup(name)
	}
	if s.env != nil {
		return "", fmt.Errorf("outil %s absent de l’environnement d’exécution", name)
	}
	return exec.LookPath(name)
}

func (s operation) brewPath() string {
	if s.env == nil && s.lookup == nil {
		return brewExecutable()
	}
	if path, err := s.lookPath("brew"); err == nil {
		return path
	}
	prefix := s.getenv("MCA_BREW_PREFIX")
	if prefix == "" {
		prefix = "/opt/homebrew"
	}
	path, _ := s.lookPath(filepath.Join(prefix, "bin", "brew"))
	return path
}

func (s operation) captureCommand(timeout time.Duration, env []string, stdin io.Reader, name string, args ...string) cmdRes {
	return s.capture(context.Background(), timeout, env, stdin, name, args...)
}

func (s operation) modelBasePath(root string) string {
	return resolveModelBasePath(s.envValue(root, "OMLX_BASE_PATH", ""), s.getenv("HOME"))
}

func (s operation) defaultPlatform() string {
	if name := strings.TrimSpace(s.getenv("MCA_PLATFORM")); name != "" {
		return name
	}
	if runtime.GOOS == "linux" {
		return drivers.PlatformLinuxK3s
	}
	return drivers.PlatformMacKiac
}

func (s operation) makeDriver(platform string, cfg *FolderConfig) (drivers.Driver, error) {
	if s.driver != nil {
		return s.driver(platform, cfg)
	}
	return makeDriver(platform, cfg)
}

func (s operation) stateFilePath(root string) string {
	if name := strings.TrimSpace(s.getenv("MCA_STATE_FILE")); name != "" {
		return name
	}
	return filepath.Join(root, ".local", "state", "mca-state.json")
}
