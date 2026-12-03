package drivers

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"
)

var workerSuffixRe = regexp.MustCompile(`^worker-[0-9]+$`)

// MacKiacDriver pilote un cluster MCA sous macOS via `kiac` et Apple `container` (sans Docker).
type MacKiacDriver struct {
	ClusterName   string
	Context       string
	GatewayNS     string
	LANPort       int
	ExtraKiacArgs []string
	Timeout       time.Duration
}

// NewMacKiacDriver crée un pilote macOS `kiac` + Apple `container`.
func NewMacKiacDriver(opts Options) *MacKiacDriver {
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
			ctx = "mca-cluster-context"
		}
	}
	gw := strings.TrimSpace(opts.GatewayNS)
	if gw == "" {
		gw = "kiac-gateway"
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Minute
	}
	return &MacKiacDriver{
		ClusterName:   name,
		Context:       ctx,
		GatewayNS:     gw,
		LANPort:       opts.LANPort,
		ExtraKiacArgs: append([]string(nil), opts.ExtraKiacArgs...),
		Timeout:       timeout,
	}
}

func (d *MacKiacDriver) Name() string        { return PlatformMacKiac }
func (d *MacKiacDriver) KubeContext() string { return d.Context }
func (d *MacKiacDriver) kiacCtx() string     { return "kiac-" + d.ClusterName }

// CheckPrereqs vérifie la présence de `container`, `kiac`, `kubectl` et l'état du moteur `container`.
func (d *MacKiacDriver) CheckPrereqs() error {
	var missing []string
	for _, bin := range []string{"container", "kiac", "kubectl"} {
		if _, err := exec.LookPath(bin); err != nil {
			missing = append(missing, bin)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("outils manquants pour %s : %s", d.Name(), strings.Join(missing, ", "))
	}
	res := runCommand(30*time.Second, nil, "container", "system", "status")
	if res.Err != nil {
		return fmt.Errorf("le moteur Apple container ne répond pas (container system start) : %s", strings.TrimSpace(res.Stderr))
	}
	return nil
}

// ClusterExists vérifie via `kiac get clusters` si le cluster du nom exact existe.
func (d *MacKiacDriver) ClusterExists() (bool, error) {
	if _, err := exec.LookPath("kiac"); err != nil {
		return false, nil
	}
	res := runCommand(30*time.Second, nil, "kiac", "get", "clusters")
	if res.Err != nil {
		return false, fmt.Errorf("kiac get clusters a échoué : %s", strings.TrimSpace(res.Stderr))
	}
	for _, line := range strings.Split(res.Stdout, "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == d.ClusterName {
			return true, nil
		}
	}
	return false, nil
}

// EnsureCluster démarre Apple `container`, crée le cluster `kiac` s'il est absent et normalise le contexte kubeconfig.
func (d *MacKiacDriver) EnsureCluster() error {
	if res := runCommand(30*time.Second, nil, "container", "system", "status"); res.Err != nil {
		if startRes := runCommand(2*time.Minute, nil, "container", "system", "start"); startRes.Err != nil {
			return fmt.Errorf("échec démarrage moteur container : %s", strings.TrimSpace(startRes.Stderr))
		}
	}
	exists, err := d.ClusterExists()
	if err != nil {
		return err
	}
	if !exists {
		args := []string{
			"create", "cluster",
			"--name", d.ClusterName,
			"--distro", "k3s",
			"--workers", "1",
			"--gateway",
			"--memory", "16G",
			"--cp-memory", "4G",
			"--cpus", "8",
		}
		if d.LANPort > 0 {
			args = append(args, "-p", fmt.Sprintf("%d:%d", d.LANPort, d.LANPort))
		}
		args = append(args, d.ExtraKiacArgs...)
		res := runCommand(d.Timeout, nil, "kiac", args...)
		if res.Err != nil {
			return fmt.Errorf("kiac create cluster (%s) a échoué : %s", d.ClusterName, strings.TrimSpace(res.Stdout+"\n"+res.Stderr))
		}
	}
	return d.NormalizeContext()
}

// NormalizeContext remplace le contexte temporaire `kiac-<cluster>` par le contexte MCA du clone.
func (d *MacKiacDriver) NormalizeContext() error {
	curRes := runCommand(15*time.Second, nil, "kubectl", "config", "current-context")
	curCtx := strings.TrimSpace(curRes.Stdout)

	listRes := runCommand(15*time.Second, nil, "kubectl", "config", "get-contexts", "-o", "name")
	if listRes.Err != nil {
		return nil
	}
	hasKiac := false
	hasTarget := false
	for _, line := range strings.Split(listRes.Stdout, "\n") {
		c := strings.TrimSpace(line)
		if c == d.kiacCtx() {
			hasKiac = true
		}
		if c == d.Context {
			hasTarget = true
		}
	}
	if hasKiac && d.Context != d.kiacCtx() {
		if res := runCommand(15*time.Second, nil, "kubectl", "config", "set-context", d.Context,
			"--cluster="+d.kiacCtx(), "--user="+d.kiacCtx()); res.Err != nil {
			return fmt.Errorf("impossible de configurer le contexte %s : %s", d.Context, strings.TrimSpace(res.Stderr))
		}
		hasTarget = true
		_ = runCommand(15*time.Second, nil, "kubectl", "config", "delete-context", d.kiacCtx())
	}
	if curCtx == d.kiacCtx() && hasTarget {
		_ = runCommand(15*time.Second, nil, "kubectl", "config", "use-context", d.Context)
	}
	return nil
}

// LoadImage charge une archive OCI dans le magasin Apple `container` puis l'injecte dans le cluster `kiac`.
func (d *MacKiacDriver) LoadImage(tarPath string) error {
	if err := validateTarFile(tarPath); err != nil {
		return err
	}
	if res := runCommand(d.Timeout, nil, "container", "image", "load", "--input", tarPath); res.Err != nil {
		return fmt.Errorf("container image load (%s) a échoué : %s", tarPath, strings.TrimSpace(res.Stderr))
	}
	ref := extractImageRefFromOCITar(tarPath)
	if ref == "" {
		ref = tarPath
	}
	if res := runCommand(d.Timeout, nil, "kiac", "load", "image", ref, "--name", d.ClusterName); res.Err != nil {
		return fmt.Errorf("kiac load image (%s) a échoué : %s", ref, strings.TrimSpace(res.Stderr))
	}
	return nil
}

// ClusterIP retourne l'adresse IP du LoadBalancer Traefik de la passerelle kiac.
func (d *MacKiacDriver) ClusterIP() (string, error) {
	res := runCommand(30*time.Second, nil, "kubectl", "--context", d.Context, "-n", d.GatewayNS,
		"get", "service", "traefik", "-o", "jsonpath={.status.loadBalancer.ingress[0].ip}")
	if res.Err != nil {
		return "", fmt.Errorf("impossible de lire l'IP de la passerelle (%s/%s) : %s", d.Context, d.GatewayNS, strings.TrimSpace(res.Stderr))
	}
	ip := strings.TrimSpace(res.Stdout)
	if ip == "" {
		return "", fmt.Errorf("adresse IP de la passerelle absente (%s/%s)", d.Context, d.GatewayNS)
	}
	return ip, nil
}

// RunningNodes liste les nœuds en marche appartenant exactement à ce cluster (control-plane et worker-N).
func (d *MacKiacDriver) RunningNodes() ([]string, error) {
	return d.listContainerNodes(false)
}

// AllNodes liste tous les nœuds (en marche ou arrêtés) appartenant exactement à ce cluster.
func (d *MacKiacDriver) AllNodes() ([]string, error) {
	return d.listContainerNodes(true)
}

func (d *MacKiacDriver) listContainerNodes(all bool) ([]string, error) {
	args := []string{"list", "-q"}
	if all {
		args = []string{"list", "-a", "-q"}
	}
	res := runCommand(20*time.Second, nil, "container", args...)
	if res.Err != nil {
		return nil, res.Err
	}
	prefix := "kiac-" + d.ClusterName + "-"
	var nodes []string
	for _, line := range strings.Split(res.Stdout, "\n") {
		n := strings.TrimSpace(line)
		if !strings.HasPrefix(n, prefix) {
			continue
		}
		rest := strings.TrimPrefix(n, prefix)
		if rest == "control-plane" || workerSuffixRe.MatchString(rest) {
			nodes = append(nodes, n)
		}
	}
	return nodes, nil
}

// Start démarre Apple `container` si nécessaire, reprend le cluster `kiac` et normalise le contexte.
func (d *MacKiacDriver) Start() error {
	if res := runCommand(30*time.Second, nil, "container", "system", "status"); res.Err != nil {
		if startRes := runCommand(2*time.Minute, nil, "container", "system", "start"); startRes.Err != nil {
			return fmt.Errorf("échec démarrage moteur container : %s", strings.TrimSpace(startRes.Stderr))
		}
	}
	res := runCommand(d.Timeout, nil, "kiac", "resume", "cluster", "--name", d.ClusterName)
	normErr := d.NormalizeContext()
	if res.Err != nil {
		return fmt.Errorf("kiac resume cluster (%s) a échoué : %s", d.ClusterName, strings.TrimSpace(res.Stdout+"\n"+res.Stderr))
	}
	return normErr
}

func (d *MacKiacDriver) stopNodes(nodes []string, stderr io.Writer) {
	sort.Sort(sort.Reverse(sort.StringSlice(nodes)))
	for _, node := range nodes {
		if res := runCommand(2*time.Minute, nil, "kiac", "stop", "node", node, "--name", d.ClusterName); res.Err != nil {
			_, _ = fmt.Fprintf(stderr, "  ⚠ arrêt de %s en échec\n", node)
		}
	}
}

// Stop arrête les VM du cluster (workers d'abord, puis control-plane) et vérifie qu'aucune ne reste active.
func (d *MacKiacDriver) Stop() error { return d.StopWithReport(io.Discard) }

func (d *MacKiacDriver) StopWithReport(stderr io.Writer) error {
	var nodes []string
	kRes := runCommand(20*time.Second, nil, "kubectl", "--context", d.Context,
		"get", "nodes", "--no-headers", "-o", "custom-columns=NAME:.metadata.name")
	if kRes.Err == nil {
		for _, line := range strings.Split(kRes.Stdout, "\n") {
			if n := strings.TrimSpace(line); n != "" {
				nodes = append(nodes, n)
			}
		}
	}
	if len(nodes) == 0 {
		nodes, _ = d.RunningNodes()
	}
	d.stopNodes(nodes, stderr)
	rem, err := d.RunningNodes()
	if err == nil && len(rem) > 0 {
		return fmt.Errorf("arrêt inachevé : machine(s) virtuelle(s) encore en marche (%s)", strings.Join(rem, " "))
	}
	return nil
}

// StopForced éteint immédiatement les VM en marche sans interroger l'API Kubernetes.
func (d *MacKiacDriver) StopForced() error { return d.StopForcedWithReport(io.Discard) }

func (d *MacKiacDriver) StopForcedWithReport(stderr io.Writer) error {
	nodes, err := d.RunningNodes()
	if err != nil {
		return err
	}
	d.stopNodes(nodes, stderr)
	rem, err := d.RunningNodes()
	if err == nil && len(rem) > 0 {
		return fmt.Errorf("machine(s) virtuelle(s) encore en marche (%s)", strings.Join(rem, " "))
	}
	return nil
}

// Delete supprime le cluster `kiac` (ou ses nœuds `container` si `kiac` est absent) puis nettoie ses contextes kubeconfig.
func (d *MacKiacDriver) Delete() error {
	return d.DeleteWithReport(io.Discard)
}

// ErrDeleteEngineStopped signale que le diagnostic doit précéder toute autre suppression.
var ErrDeleteEngineStopped = errors.New("le moteur container ne démarre pas. Rien n'a été supprimé")

// DeleteWithReport vérifie la disparition des machines avant de retirer leurs accès.
func (d *MacKiacDriver) DeleteWithReport(out io.Writer) error {
	_, containerErr := exec.LookPath("container")
	if containerErr == nil {
		if res := runCommand(30*time.Second, nil, "container", "system", "status"); res.Err != nil {
			_, _ = fmt.Fprintln(out, "  Moteur container arrêté : démarrage...")
			_ = runCommand(d.Timeout, nil, "container", "system", "start")
			if status := runCommand(30*time.Second, nil, "container", "system", "status"); status.Err != nil {
				return ErrDeleteEngineStopped
			}
		}
	}
	if _, err := exec.LookPath("kiac"); err == nil {
		exists, err := d.ClusterExists()
		if err != nil {
			return fmt.Errorf("kiac ne répond pas : %w. Rien n'a été supprimé : relancez quand kiac répond", err)
		}
		if exists {
			_, _ = fmt.Fprintf(out, "  Suppression du cluster kiac '%s'...\n", d.ClusterName)
			res := runCommand(d.Timeout, nil, "kiac", "delete", "cluster", "--name", d.ClusterName)
			remaining, err := d.ClusterExists()
			if res.Err != nil || err != nil || remaining {
				return fmt.Errorf("suppression du cluster '%s' non confirmée après kiac delete cluster : rien d'autre n'a été supprimé ; relancez la désinstallation", d.ClusterName)
			}
			_, _ = fmt.Fprintf(out, "✔ Cluster '%s' supprimé.\n", d.ClusterName)
		} else {
			_, _ = fmt.Fprintf(out, "  Cluster kiac '%s' non trouvé (déjà supprimé).\n", d.ClusterName)
		}
	} else if containerErr == nil {
		nodes, err := d.AllNodes()
		if err != nil {
			return fmt.Errorf("inventaire des machines virtuelles : %w", err)
		}
		if len(nodes) != 0 {
			_, _ = fmt.Fprintf(out, "  kiac est absent : suppression des machines virtuelles de '%s' par container (%s)...\n", d.ClusterName, strings.Join(nodes, " "))
			_ = runCommand(d.Timeout, nil, "container", append([]string{"rm", "-f"}, nodes...)...)
			remaining, err := d.AllNodes()
			if err != nil || len(remaining) != 0 {
				return fmt.Errorf("disparition des machines virtuelles de '%s' non confirmée après container rm -f (%s) : rien d'autre n'a été supprimé ; relancez la désinstallation", d.ClusterName, strings.Join(remaining, " "))
			}
			_, _ = fmt.Fprintf(out, "✔ Machines virtuelles de '%s' supprimées.\n", d.ClusterName)
		} else {
			_, _ = fmt.Fprintf(out, "  Aucune machine virtuelle de '%s' (kiac est absent) : déjà supprimé.\n", d.ClusterName)
		}
	} else {
		_, _ = fmt.Fprintln(out, "  container absent : aucune machine virtuelle à enlever.")
	}
	if _, err := exec.LookPath("kubectl"); err == nil {
		curRes := runCommand(10*time.Second, nil, "kubectl", "config", "current-context")
		cur := strings.TrimSpace(curRes.Stdout)
		for _, c := range []string{d.Context, d.kiacCtx()} {
			_ = runCommand(10*time.Second, nil, "kubectl", "config", "delete-context", c)
		}
		_ = runCommand(10*time.Second, nil, "kubectl", "config", "delete-cluster", d.kiacCtx())
		_ = runCommand(10*time.Second, nil, "kubectl", "config", "delete-user", d.kiacCtx())
		if cur != "" && (cur == d.Context || cur == d.kiacCtx()) {
			_ = runCommand(10*time.Second, nil, "kubectl", "config", "unset", "current-context")
		}
	}
	return nil
}
