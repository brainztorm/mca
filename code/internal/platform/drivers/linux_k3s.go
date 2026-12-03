package drivers

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	DefaultK3sKubeConfig = "/etc/rancher/k3s/k3s.yaml"
	DefaultK3sAirgapDir  = "/var/lib/rancher/k3s/agent/images"
	DefaultK3sService    = "k3s"
	DefaultK3sUninstall  = "/usr/local/bin/k3s-uninstall.sh"
)

// LinuxK3sDriver pilote un cluster `k3s` natif systemd sans Docker sur Linux x86_64/arm64 (C-143).
type LinuxK3sDriver struct {
	ClusterName     string
	Context         string
	GatewayNS       string
	KubeConfigPath  string
	AirgapImagesDir string
	K3sService      string
	InstallScript   string
	UninstallScript string
	LLMBaseURL      string
	ArchOverride    string
	Timeout         time.Duration
}

// NewLinuxK3sDriver crée un pilote Linux `k3s` natif sans Docker.
func NewLinuxK3sDriver(opts Options) *LinuxK3sDriver {
	name := strings.TrimSpace(opts.ClusterName)
	if name == "" {
		if v := strings.TrimSpace(os.Getenv("CLUSTER_NAME")); v != "" {
			name = v
		} else {
			name = "mca-cluster"
		}
	}
	ctx := strings.TrimSpace(opts.KubeContext)
	if ctx == "" {
		if v := strings.TrimSpace(os.Getenv("KUBE_CONTEXT")); v != "" {
			ctx = v
		} else {
			ctx = "default"
		}
	}
	kc := strings.TrimSpace(opts.KubeConfigPath)
	if kc == "" {
		if v := strings.TrimSpace(os.Getenv("K3S_KUBECONFIG")); v != "" {
			kc = v
		} else if v := strings.TrimSpace(os.Getenv("KUBECONFIG")); v != "" {
			kc = v
		} else {
			kc = DefaultK3sKubeConfig
		}
	}
	airgap := strings.TrimSpace(opts.AirgapImagesDir)
	if airgap == "" {
		if v := strings.TrimSpace(os.Getenv("K3S_AIRGAP_IMAGES_DIR")); v != "" {
			airgap = v
		} else {
			airgap = DefaultK3sAirgapDir
		}
	}
	svc := strings.TrimSpace(opts.K3sService)
	if svc == "" {
		svc = DefaultK3sService
	}
	gw := strings.TrimSpace(opts.GatewayNS)
	if gw == "" {
		gw = "kiac-gateway"
	}
	uninstall := strings.TrimSpace(opts.K3sUninstallScript)
	if uninstall == "" {
		if v := strings.TrimSpace(os.Getenv("K3S_UNINSTALL_SCRIPT")); v != "" {
			uninstall = v
		} else {
			uninstall = DefaultK3sUninstall
		}
	}
	install := strings.TrimSpace(opts.K3sInstallScript)
	if install == "" {
		install = strings.TrimSpace(os.Getenv("K3S_INSTALL_SCRIPT"))
	}
	llm := strings.TrimSpace(opts.LLMBaseURL)
	if llm == "" {
		llm = strings.TrimSpace(os.Getenv("LLM_BASE_URL"))
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Minute
	}
	return &LinuxK3sDriver{
		ClusterName:     name,
		Context:         ctx,
		GatewayNS:       gw,
		KubeConfigPath:  kc,
		AirgapImagesDir: airgap,
		K3sService:      svc,
		InstallScript:   install,
		UninstallScript: uninstall,
		LLMBaseURL:      llm,
		ArchOverride:    strings.TrimSpace(opts.ArchOverride),
		Timeout:         timeout,
	}
}

func (d *LinuxK3sDriver) Name() string        { return PlatformLinuxK3s }
func (d *LinuxK3sDriver) KubeContext() string { return d.Context }
func (d *LinuxK3sDriver) KubeConfig() string  { return d.KubeConfigPath }

func (d *LinuxK3sDriver) effectiveArch() string {
	if d.ArchOverride != "" {
		return d.ArchOverride
	}
	return runtime.GOARCH
}

func (d *LinuxK3sDriver) kubectlArgs(extra ...string) (string, []string) {
	if _, err := exec.LookPath("kubectl"); err == nil {
		args := []string{"--kubeconfig", d.KubeConfigPath}
		if d.Context != "" {
			args = append(args, "--context", d.Context)
		}
		return "kubectl", append(args, extra...)
	}
	args := []string{"kubectl", "--kubeconfig", d.KubeConfigPath}
	if d.Context != "" {
		args = append(args, "--context", d.Context)
	}
	return "k3s", append(args, extra...)
}

// CheckPrereqs vérifie les prérequis Linux natifs (architecture x86_64/arm64, systemd, k3s ou installateur, API OpenAI externe si configurée). Aucun Docker n'est requis.
func (d *LinuxK3sDriver) CheckPrereqs() error {
	arch := d.effectiveArch()
	switch arch {
	case "amd64", "x86_64", "arm64", "aarch64":
	default:
		return fmt.Errorf("architecture non prise en charge pour %s : %s (attendu : x86_64/amd64 ou arm64)", d.Name(), arch)
	}
	var missing []string
	if _, err := exec.LookPath("systemctl"); err != nil {
		missing = append(missing, "systemctl")
	}
	_, hasK3s := exec.LookPath("k3s")
	_, hasKubectl := exec.LookPath("kubectl")
	if hasK3s != nil && d.InstallScript == "" {
		missing = append(missing, "k3s")
	}
	if hasK3s != nil && hasKubectl != nil {
		missing = append(missing, "kubectl")
	}
	if len(missing) > 0 {
		return fmt.Errorf("outils manquants pour %s : %s", d.Name(), strings.Join(missing, ", "))
	}
	if d.LLMBaseURL != "" {
		if _, _, err := parseLLMURL(d.LLMBaseURL); err != nil {
			return fmt.Errorf("LLM_BASE_URL invalide : %w", err)
		}
	}
	return nil
}

// ClusterExists vérifie si le service systemd `k3s` existe ou si le kubeconfig `k3s.yaml` est présent.
func (d *LinuxK3sDriver) ClusterExists() (bool, error) {
	if _, err := os.Stat(d.KubeConfigPath); err == nil {
		return true, nil
	}
	if _, err := exec.LookPath("systemctl"); err != nil {
		return false, nil
	}
	res := runCommand(15*time.Second, nil, "systemctl", "cat", d.K3sService)
	if res.Err == nil {
		return true, nil
	}
	// Code 4 = unit not found (systemd) ; autre erreur = unité présente mais inactive ou non chargée.
	res2 := runCommand(15*time.Second, nil, "systemctl", "is-active", d.K3sService)
	if strings.TrimSpace(res2.Stdout) == "active" {
		return true, nil
	}
	return false, nil
}

// EnsureCluster installe (si script local fourni) ou démarre le service systemd `k3s` sans Docker et vérifie `/readyz`.
func (d *LinuxK3sDriver) EnsureCluster() error {
	exists, err := d.ClusterExists()
	if err != nil {
		return err
	}
	if !exists {
		if d.InstallScript == "" {
			return fmt.Errorf("k3s n'est pas installé (définir K3S_INSTALL_SCRIPT ou exécuter l'installation k3s airgap --disable traefik)")
		}
		if _, err := os.Stat(d.InstallScript); err != nil {
			return fmt.Errorf("script d'installation k3s introuvable (%s) : %w", d.InstallScript, err)
		}
		res := runCommand(d.Timeout, []string{
			"INSTALL_K3S_SKIP_DOWNLOAD=true",
			"INSTALL_K3S_EXEC=--disable traefik",
		}, "/bin/sh", d.InstallScript)
		if res.Err != nil {
			return fmt.Errorf("installation k3s en échec : %s", strings.TrimSpace(res.Stdout+"\n"+res.Stderr))
		}
	}
	return d.Start()
}

// LoadImage charge une archive d'image OCI/Docker dans `k3s` via `k3s ctr images import` ou dépôt dans `/var/lib/rancher/k3s/agent/images/`.
func (d *LinuxK3sDriver) LoadImage(tarPath string) error {
	if err := validateTarFile(tarPath); err != nil {
		return err
	}
	var importErr error
	if _, err := exec.LookPath("k3s"); err == nil {
		res := runCommand(d.Timeout, nil, "k3s", "ctr", "images", "import", tarPath)
		if res.Err == nil {
			return nil
		}
		importErr = fmt.Errorf("k3s ctr images import (%s) a échoué : %s", tarPath, strings.TrimSpace(res.Stderr))
	}
	// Repli ou mode pré-chargement airgap : copie atomique dans /var/lib/rancher/k3s/agent/images/.
	if d.AirgapImagesDir != "" {
		if err := copyFileAtomic(tarPath, filepath.Join(d.AirgapImagesDir, filepath.Base(tarPath))); err == nil {
			return nil
		} else if importErr != nil {
			return fmt.Errorf("%w ; copie airgap dans %s également en échec : %w", importErr, d.AirgapImagesDir, err)
		} else {
			return fmt.Errorf("copie airgap dans %s en échec : %w", d.AirgapImagesDir, err)
		}
	}
	if importErr != nil {
		return importErr
	}
	return errors.New("k3s absent et aucun répertoire airgap configuré")
}

// ClusterIP résout l'adresse de la passerelle Traefik (LoadBalancer/ExternalIP) ou l'adresse interne du nœud k3s.
func (d *LinuxK3sDriver) ClusterIP() (string, error) {
	bin, args := d.kubectlArgs("-n", d.GatewayNS, "get", "service", "traefik", "-o", "jsonpath={.status.loadBalancer.ingress[0].ip}")
	if res := runCommand(20*time.Second, nil, bin, args...); res.Err == nil {
		if ip := strings.TrimSpace(res.Stdout); ip != "" {
			return ip, nil
		}
	}
	bin, args = d.kubectlArgs("get", "nodes", "-o", `jsonpath={.items[0].status.addresses[?(@.type=="InternalIP")].address}`)
	if res := runCommand(20*time.Second, nil, bin, args...); res.Err == nil {
		if ip := strings.TrimSpace(res.Stdout); ip != "" {
			return ip, nil
		}
	}
	return "", fmt.Errorf("impossible de déterminer l'IP du cluster k3s (%s)", d.KubeConfigPath)
}

// Start démarre le service systemd `k3s` et vérifie la disponibilité de l'API `/readyz`.
func (d *LinuxK3sDriver) Start() error {
	if res := runCommand(2*time.Minute, nil, "systemctl", "start", d.K3sService); res.Err != nil {
		return fmt.Errorf("systemctl start %s a échoué : %s", d.K3sService, strings.TrimSpace(res.Stderr))
	}
	bin, args := d.kubectlArgs("get", "--raw", "/readyz")
	if res := runCommand(30*time.Second, nil, bin, args...); res.Err != nil {
		return fmt.Errorf("API Kubernetes k3s non prête après démarrage : %s", strings.TrimSpace(res.Stderr))
	}
	return nil
}

// Stop arrête proprement le service systemd `k3s` en conservant les volumes persistants (`/var/lib/rancher/k3s/storage/`).
func (d *LinuxK3sDriver) Stop() error {
	if res := runCommand(2*time.Minute, nil, "systemctl", "stop", d.K3sService); res.Err != nil {
		return fmt.Errorf("systemctl stop %s a échoué : %s", d.K3sService, strings.TrimSpace(res.Stderr))
	}
	return nil
}

// Delete désinstalle `k3s` via son script officiel s'il est présent, sinon arrête et désactive le service systemd.
func (d *LinuxK3sDriver) Delete() error {
	if d.UninstallScript != "" {
		if _, err := os.Stat(d.UninstallScript); err == nil {
			res := runCommand(d.Timeout, nil, "/bin/sh", d.UninstallScript)
			if res.Err != nil {
				return fmt.Errorf("désinstallation k3s (%s) en échec : %s", d.UninstallScript, strings.TrimSpace(res.Stderr))
			}
			return nil
		}
	}
	_ = runCommand(1*time.Minute, nil, "systemctl", "stop", d.K3sService)
	if res := runCommand(30*time.Second, nil, "systemctl", "disable", d.K3sService); res.Err != nil {
		return fmt.Errorf("systemctl disable %s a échoué : %s", d.K3sService, strings.TrimSpace(res.Stderr))
	}
	return nil
}

func parseLLMURL(raw string) (host string, port int, err error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return "", 0, err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", 0, fmt.Errorf("schéma non supporté : %q (http ou https attendu)", u.Scheme)
	}
	host = u.Hostname()
	if host == "" {
		return "", 0, errors.New("hôte absent dans l'URL")
	}
	if p := u.Port(); p != "" {
		var n int
		if _, scanErr := fmt.Sscanf(p, "%d", &n); scanErr != nil || n < 1 || n > 65535 {
			return "", 0, fmt.Errorf("port invalide : %q", p)
		}
		port = n
	} else if u.Scheme == "https" {
		port = 443
	} else {
		port = 80
	}
	return host, port, nil
}

// WorkerNetworkPolicy génère la NetworkPolicy dédiée aux pods workers sous Linux (C-069, C-143) :
// elle autorise la sortie vers le contrôleur MCA, le DNS kube-system et l'API OpenAI externe configurée
// (`LLM_BASE_URL`), tout en maintenant le blocage fermé de l'API Kubernetes (vérifié par `netpol-gate`).
func (d *LinuxK3sDriver) WorkerNetworkPolicy(namespace, llmBaseURL string) (string, error) {
	if strings.TrimSpace(namespace) == "" {
		namespace = "mca-workers"
	}
	if strings.TrimSpace(llmBaseURL) == "" {
		llmBaseURL = d.LLMBaseURL
	}
	if strings.TrimSpace(llmBaseURL) == "" {
		return "", errors.New("LLM_BASE_URL est requis pour générer la NetworkPolicy des workers Linux")
	}
	host, port, err := parseLLMURL(llmBaseURL)
	if err != nil {
		return "", fmt.Errorf("LLM_BASE_URL invalide : %w", err)
	}

	var llmRule string
	if ip := net.ParseIP(host); ip != nil && ip.To4() != nil {
		llmRule = fmt.Sprintf(`    - to:
        - ipBlock:
            cidr: %s/32
      ports:
        - protocol: TCP
          port: %d`, ip.To4().String(), port)
	} else {
		llmRule = fmt.Sprintf(`    - to:
        - ipBlock:
            cidr: 0.0.0.0/0
            except:
              - 10.0.0.0/8
              - 172.16.0.0/12
              - 192.168.0.0/16
              - 169.254.0.0/16
      ports:
        - protocol: TCP
          port: %d`, port)
	}

	return fmt.Sprintf(`apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: mca-worker-linux-llm-egress
  namespace: %s
  annotations:
    mca.io/llm-host: %q
spec:
  podSelector:
    matchLabels:
      app.kubernetes.io/part-of: mca-worker
  policyTypes:
    - Egress
  egress:
    - to:
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: mca-system
      ports:
        - protocol: TCP
          port: 8000
    - to:
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: kube-system
      ports:
        - protocol: UDP
          port: 53
        - protocol: TCP
          port: 53
%s
`, namespace, host, llmRule), nil
}

func copyFileAtomic(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()

	tmp, err := os.CreateTemp(filepath.Dir(dst), ".k3s-img-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := io.Copy(tmp, in); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, dst); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}
