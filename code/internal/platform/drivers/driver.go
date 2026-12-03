// Package drivers isole le pilote d'hébergement Kubernetes de la plateforme MCA (MCA-389, C-110..C-123, C-143) :
//   - MacKiacDriver  : pilote macOS (`kiac` + Apple `container`, sans Docker)
//   - LinuxK3sDriver : pilote Linux autonome `x86_64`/`arm64` (`k3s` natif systemd sans Docker, API OpenAI externe)
package drivers

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	PlatformMacKiac  = "mac-kiac"
	PlatformLinuxK3s = "linux-k3s"
)

// Driver définit l'interface commune aux pilotes d'hébergement de cluster MCA.
type Driver interface {
	Name() string
	CheckPrereqs() error
	ClusterExists() (bool, error)
	EnsureCluster() error
	LoadImage(tarPath string) error
	KubeContext() string
	ClusterIP() (string, error)
	Start() error
	Stop() error
	Delete() error
}

// Options regroupe les paramètres de construction d'un pilote.
type Options struct {
	ClusterName        string
	KubeContext        string
	GatewayNS          string
	KubeConfigPath     string
	AirgapImagesDir    string
	K3sService         string
	K3sInstallScript   string
	K3sUninstallScript string
	LLMBaseURL         string
	ArchOverride       string
	LANPort            int
	ExtraKiacArgs      []string
	Timeout            time.Duration
}

// DefaultPlatform déduit le pilote par défaut depuis MCA_PLATFORM ou runtime.GOOS.
func DefaultPlatform() string {
	if p := strings.TrimSpace(os.Getenv("MCA_PLATFORM")); p != "" {
		return p
	}
	if runtime.GOOS == "linux" {
		return PlatformLinuxK3s
	}
	return PlatformMacKiac
}

// New instancie le pilote correspondant au nom de plateforme demandé (`mac-kiac` ou `linux-k3s`).
func New(platform string, opts Options) (Driver, error) {
	if strings.TrimSpace(platform) == "" {
		platform = DefaultPlatform()
	}
	switch platform {
	case PlatformMacKiac:
		return NewMacKiacDriver(opts), nil
	case PlatformLinuxK3s:
		return NewLinuxK3sDriver(opts), nil
	default:
		return nil, fmt.Errorf("plateforme inconnue : %q (attendu : %s ou %s)", platform, PlatformMacKiac, PlatformLinuxK3s)
	}
}

type cmdOutput struct {
	Stdout   string
	Stderr   string
	ExitCode int
	Err      error
}

func runCommand(timeout time.Duration, env []string, name string, args ...string) cmdOutput {
	if timeout <= 0 {
		timeout = 2 * time.Minute
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	if len(env) > 0 {
		cmd.Env = append(os.Environ(), env...)
	}
	var outBuf, errBuf bytes.Buffer
	cmd.Stdout = &outBuf
	cmd.Stderr = &errBuf
	err := cmd.Run()
	res := cmdOutput{
		Stdout: outBuf.String(),
		Stderr: errBuf.String(),
	}
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) && ctx.Err() == nil {
			res.ExitCode = ee.ExitCode()
			res.Err = err
			return res
		}
		res.ExitCode = -1
		res.Err = err
	}
	return res
}

func validateTarFile(tarPath string) error {
	if strings.TrimSpace(tarPath) == "" {
		return errors.New("chemin d'archive vide")
	}
	info, err := os.Stat(tarPath)
	if err != nil {
		return fmt.Errorf("archive introuvable (%s) : %w", tarPath, err)
	}
	if info.IsDir() || info.Size() == 0 {
		return fmt.Errorf("archive invalide ou vide : %s", tarPath)
	}
	return nil
}

// extractImageRefFromOCITar lit `org.opencontainers.image.ref.name` dans `index.json` si présent.
func extractImageRefFromOCITar(tarPath string) string {
	f, err := os.Open(tarPath)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()

	var reader io.Reader = f
	hdr := make([]byte, 2)
	if n, err := f.Read(hdr); err == nil && n == 2 {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return ""
		}
		if hdr[0] == 0x1f && hdr[1] == 0x8b {
			gz, err := gzip.NewReader(f)
			if err != nil {
				return ""
			}
			defer func() { _ = gz.Close() }()
			reader = gz
		}
	}

	tr := tar.NewReader(reader)
	for {
		h, err := tr.Next()
		if err != nil {
			return ""
		}
		clean := strings.TrimPrefix(filepath.ToSlash(h.Name), "./")
		if clean == "index.json" && h.Typeflag == tar.TypeReg && h.Size <= 1024*1024 {
			raw, err := io.ReadAll(tr)
			if err != nil {
				return ""
			}
			var idx struct {
				Manifests []struct {
					Annotations map[string]string `json:"annotations"`
				} `json:"manifests"`
			}
			if json.Unmarshal(raw, &idx) == nil && len(idx.Manifests) > 0 {
				if ref := strings.TrimSpace(idx.Manifests[0].Annotations["org.opencontainers.image.ref.name"]); ref != "" {
					return ref
				}
			}
			return ""
		}
	}
}
