package ops

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/platform/drivers"
	"github.com/brainztorm/mca/code/internal/platform/hostsfile"
)

var ManagedHosts = hostsfile.ManagedHosts

func RenderHostsContent(existing, ip string, hosts []string) string {
	return hostsfile.RenderHostsContent(existing, ip, hosts)
}

func HostsMatchIP(content, ip string, hosts []string) bool {
	return hostsfile.HostsMatchIP(content, ip, hosts)
}

func CountManagedHostLines(content string, hosts []string) int {
	return hostsfile.CountManagedHostLines(content, hosts)
}

func resolveHostsFile(cfg *FolderConfig) (path string, isPrivate bool) {
	return (operation{}).resolveHostsFile(cfg)
}

func (o operation) resolveHostsFile(cfg *FolderConfig) (path string, isPrivate bool) {
	if cfg != nil && cfg.HostsFile != "" {
		return cfg.HostsFile, cfg.HostsFile != "/etc/hosts"
	}
	if v := strings.TrimSpace(o.getenv("MCA_MAC_HOSTS_FILE")); v != "" {
		return v, v != "/etc/hosts"
	}
	return "/etc/hosts", false
}

func platformPrivateHosts(cfg *FolderConfig, path string) bool {
	actual, actualErr := physicalPath(path)
	private, privateErr := physicalPath(filepath.Join(cfg.PlatformDir, ".local", "hosts"))
	return actualErr == nil && privateErr == nil && actual == private
}

// UpdateHostsFile met à jour le fichier hosts (atomiquement s'il est privé/inscriptible)
// en préservant les entrées étrangères ; si l'autorisation locale manque, affiche le geste exact et rend 3.
func UpdateHostsFile(hostsPath, ip string, isPrivate bool, stdout, stderr io.Writer) int {
	existingBytes, err := os.ReadFile(hostsPath)
	if err != nil && !os.IsNotExist(err) {
		_, _ = fmt.Fprintf(stderr, "Erreur : lecture de %s impossible : %v\n", hostsPath, err)
		return 1
	}
	existing := string(existingBytes)
	if ip != "" && HostsMatchIP(existing, ip, ManagedHosts) {
		_, _ = fmt.Fprintf(stdout, "✔ %s déjà à jour (%s).\n", hostsPath, ip)
		return 0
	}
	if ip == "" && CountManagedHostLines(existing, ManagedHosts) == 0 {
		return 0
	}

	updated := RenderHostsContent(existing, ip, ManagedHosts)
	dir := filepath.Dir(hostsPath)
	if isPrivate {
		_ = os.MkdirAll(dir, 0o755)
	}
	tmp, err := os.CreateTemp(dir, ".mca-hosts.*")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "⚠ Autorisation locale manquante pour modifier %s : lancez dans un terminal :\n", hostsPath)
		_, _ = fmt.Fprintf(stderr, "  TRAEFIK_LB_IP=%s mca-platform day0 --update-hosts\n", ip)
		return 3
	}
	tmpName := tmp.Name()
	if _, err := tmp.WriteString(updated); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		_, _ = fmt.Fprintf(stderr, "Erreur : écriture temporaire de %s : %v\n", hostsPath, err)
		return 1
	}
	_ = tmp.Chmod(0o644)
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return 1
	}
	if err := os.Rename(tmpName, hostsPath); err != nil {
		_ = os.Remove(tmpName)
		_, _ = fmt.Fprintf(stderr, "⚠ Autorisation locale manquante pour remplacer %s : lancez dans un terminal :\n", hostsPath)
		_, _ = fmt.Fprintf(stderr, "  TRAEFIK_LB_IP=%s mca-platform day0 --update-hosts\n", ip)
		return 3
	}
	if ip != "" {
		_, _ = fmt.Fprintf(stdout, "✔ %s mis à jour (%s : %s).\n", hostsPath, ip, strings.Join(ManagedHosts, ", "))
	} else {
		_, _ = fmt.Fprintf(stdout, "✔ Lignes MCA retirées de %s.\n", hostsPath)
	}
	return 0
}

func (o operation) updateResumeHosts(cfg *FolderConfig, path, ip string, stdin io.Reader, stdout, stderr io.Writer) int {
	private := platformPrivateHosts(cfg, path)
	data, err := os.ReadFile(path)
	if err != nil && (!private || !os.IsNotExist(err)) {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	hosts := o.folderHostNames(cfg)
	if HostsMatchIP(string(data), ip, hosts) {
		_, _ = fmt.Fprintf(stdout, "✔ %s est à jour : %s → %s\n", path, strings.Join(hosts, " "), ip)
		return 0
	}
	err = hostsfile.Write(context.Background(), path, RenderHostsContent(string(data), ip, hosts), string(data), ip, hosts, private, stdin, stdout, stderr)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		if errors.Is(err, hostsfile.ErrNoTerminal) {
			return 3
		}
		return 1
	}
	check, err := os.ReadFile(path)
	if err != nil || !HostsMatchIP(string(check), ip, hosts) {
		_, _ = fmt.Fprintf(stderr, "après la mise à jour, %s ne mène toujours pas au cluster (%s)\n", path, ip)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "  ✔ %s → %s\n", strings.Join(hosts, " "), ip)
	return 0
}

func hostsUsage() string {
	return `Usage :
  hosts [--platform mac-kiac|linux-k3s]   reprise du cluster, attente passerelle et mise à jour du fichier hosts
  hosts --update-hosts [IP]               met à jour le fichier hosts vers IP (ou TRAEFIK_LB_IP)
  hosts --remove                          retire les entrées MCA du fichier hosts
  hosts --check [IP]                      vérifie que le fichier hosts pointe vers IP
  hosts -h|--help                         affiche cette aide
`
}

func (o operation) syncKiacContext(clusterName, mcaCtx string) {
	kiacCtx := "kiac-" + clusterName
	curCtx := strings.TrimSpace(o.captureCommand(5*time.Second, nil, nil, "kubectl", "config", "current-context").Stdout)
	if o.hasKubeContext(kiacCtx) {
		_ = o.captureCommand(10*time.Second, nil, nil, "kubectl", "config", "set-context", mcaCtx, "--cluster="+kiacCtx, "--user="+kiacCtx)
		if curCtx == kiacCtx {
			_ = o.captureCommand(10*time.Second, nil, nil, "kubectl", "config", "use-context", mcaCtx)
		}
		_ = o.captureCommand(10*time.Second, nil, nil, "kubectl", "config", "delete-context", kiacCtx)
	}
}

func (o operation) runKiacResumeAttempt(cfg *FolderConfig, timeout time.Duration, stdout io.Writer, extraArgs ...string) (output string, exitCode int) {
	cmdArgs := append([]string{"resume", "cluster", "--name", cfg.ClusterName}, extraArgs...)
	res := o.captureCommand(timeout, nil, nil, "kiac", cmdArgs...)
	combined := strings.TrimSpace(strings.TrimSpace(res.Stdout) + "\n" + strings.TrimSpace(res.Stderr))
	combined = strings.TrimSpace(combined)
	if combined != "" {
		_, _ = fmt.Fprintln(stdout, combined)
	}
	if res.ExitCode != 0 {
		lastLine := combined
		if idx := strings.LastIndexByte(combined, '\n'); idx >= 0 {
			lastLine = combined[idx+1:]
		}
		_, _ = fmt.Fprintf(stdout, "  ⚠ kiac resume a échoué (code %d) : %s\n", res.ExitCode, lastLine)
	}
	o.syncKiacContext(cfg.ClusterName, cfg.KubeContext)
	return combined, res.ExitCode
}

func (o operation) waitResumeRaw(ctxName, rawPath string, sleepDur time.Duration) (ok bool, traefikIP string, lastErr string) {
	for attempt := 0; attempt < 6; attempt++ {
		t0 := time.Now()
		res := o.kubectl(ctxName, 8*time.Second, "--request-timeout=5s", "get", "--raw", rawPath)
		if res.Err == nil {
			if rawPath == "/readyz" {
				return true, "", ""
			}
			var svc struct {
				Status struct {
					LoadBalancer struct {
						Ingress []struct {
							IP string `json:"ip"`
						} `json:"ingress"`
					} `json:"loadBalancer"`
				} `json:"status"`
			}
			if err := json.Unmarshal([]byte(res.Stdout), &svc); err == nil && len(svc.Status.LoadBalancer.Ingress) > 0 {
				if ip := strings.TrimSpace(svc.Status.LoadBalancer.Ingress[0].IP); ip != "" {
					return true, ip, ""
				}
			}
			lastErr = "le service Traefik ne fournit pas d’adresse IP"
		} else {
			msg := strings.TrimSpace(res.Stdout + " " + res.Stderr)
			if msg == "" {
				msg = "aucune réponse de kubectl"
			}
			lastErr = msg
		}
		if attempt < 5 && sleepDur > 0 {
			rem := sleepDur - time.Since(t0)
			if rem > 0 {
				time.Sleep(rem)
			}
		}
	}
	return false, "", lastErr
}

func (o operation) writeResumeFailureReport(cfg *FolderConfig, reportPath, cause, lastErr, solution string, stderr io.Writer) int {
	kiacCtx := "kiac-" + cfg.ClusterName
	srvRes := o.captureCommand(5*time.Second, nil, nil, "kubectl", "config", "view", "-o",
		fmt.Sprintf(`jsonpath={.clusters[?(@.name=="%s")].cluster.server}`, kiacCtx))
	server := strings.TrimSpace(srvRes.Stdout)
	apiPart := ""
	if server != "" {
		apiPart = ", API " + server
	}
	flatErr := strings.ReplaceAll(strings.TrimSpace(lastErr), "\n", " ")
	report := fmt.Sprintf("Cause : %s (contexte %s%s). Dernière observation : %s\nSolution : %s\n",
		cause, cfg.KubeContext, apiPart, flatErr, solution)
	if reportPath != "" {
		_ = os.MkdirAll(filepath.Dir(reportPath), 0o755)
		_ = os.WriteFile(reportPath, []byte(report), 0o644)
	} else {
		_, _ = fmt.Fprint(stderr, report)
	}
	return 1
}

// RunHosts porte `mca-platform hosts` et la gestion du fichier hosts (C-120).
func RunHosts(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return (operation{}).hosts(args, stdin, stdout, stderr)
}

func (o operation) hosts(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	platform, rest, err := parsePlatformFlag(args)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 2
	}
	mode := "resume"
	explicitIP := ""
	for i := 0; i < len(rest); i++ {
		switch rest[i] {
		case "-h", "--help":
			_, _ = fmt.Fprint(stdout, hostsUsage())
			return 0
		case "--update-hosts":
			mode = "update"
			if i+1 < len(rest) && !strings.HasPrefix(rest[i+1], "-") {
				i++
				explicitIP = rest[i]
			}
		case "--remove":
			mode = "remove"
		case "--check":
			mode = "check"
			if i+1 < len(rest) && !strings.HasPrefix(rest[i+1], "-") {
				i++
				explicitIP = rest[i]
			}
		default:
			_, _ = fmt.Fprintf(stderr, "Option inconnue : %s\n", rest[i])
			return 2
		}
	}

	cfg, err := o.loadFolder(o.projectRoot())
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	hostsPath, isPrivate := o.resolveHostsFile(cfg)

	switch mode {
	case "check":
		ip := explicitIP
		if ip == "" {
			ip = strings.TrimSpace(o.getenv("TRAEFIK_LB_IP"))
		}
		raw, err := os.ReadFile(hostsPath)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur : lecture de %s impossible : %v\n", hostsPath, err)
			return 1
		}
		if ip == "" {
			n := CountManagedHostLines(string(raw), ManagedHosts)
			_, _ = fmt.Fprintf(stdout, "%s : %d ligne(s) MCA.\n", hostsPath, n)
			return 0
		}
		if HostsMatchIP(string(raw), ip, ManagedHosts) {
			_, _ = fmt.Fprintf(stdout, "✔ %s conforme pour %s.\n", hostsPath, ip)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "✖ %s en retard pour %s.\n", hostsPath, ip)
		return 1
	case "update":
		ip := explicitIP
		if ip == "" {
			ip = strings.TrimSpace(o.getenv("TRAEFIK_LB_IP"))
		}
		if ip == "" {
			_, _ = fmt.Fprintln(stderr, "Erreur : IP de la passerelle manquante (TRAEFIK_LB_IP ou argument).")
			return 1
		}
		return UpdateHostsFile(hostsPath, ip, isPrivate, stdout, stderr)
	case "remove":
		return UpdateHostsFile(hostsPath, "", isPrivate, stdout, stderr)
	}

	// Mode par défaut : reprise réseau complète (`resume-and-update-kiac-ips.sh`, C-120, MCA-399).
	if _, rc := o.ownerCheck(cfg, "start", stderr); rc != 0 {
		return rc
	}
	drv, err := o.makeDriver(platform, cfg)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 2
	}

	return o.resumeClusterNetwork(drv, cfg, o.getenv("MCA_REPRISE_SANS_VERIF_FORGEJO") == "1", o.getenv("MCA_REPRISE_RAPPORT"), stdin, stdout, stderr)
}

func (o operation) resumeClusterNetwork(drv drivers.Driver, cfg *FolderConfig, skipForgejo bool, reportPath string, stdin io.Reader, stdout, stderr io.Writer) int {
	hostsPath, _ := o.resolveHostsFile(cfg)
	sleepDur := 5 * time.Second
	if o.getenv("PLATEFORME_PAS_SECONDES") == "0" {
		sleepDur = 0
	}

	_, _ = fmt.Fprintf(stdout, "=== 1. Reprise du cluster %s (%s) ===\n", drv.Name(), cfg.ClusterName)
	apiHealthyInVM := false
	if drv.Name() == drivers.PlatformMacKiac {
		if st := o.captureCommand(15*time.Second, nil, nil, "container", "system", "status"); st.Err != nil {
			_ = o.captureCommand(1*time.Minute, nil, nil, "container", "system", "start")
		}
		kiacOut, _ := o.runKiacResumeAttempt(cfg, 5*time.Minute, stdout)
		apiHealthyInVM = strings.Contains(kiacOut, "though it is healthy inside the VM")
	} else {
		if err := drv.Start(); err != nil {
			_, _ = fmt.Fprintf(stdout, "  ⚠ reprise a signalé une erreur : %v\n", err)
		}
	}

	_, _ = fmt.Fprintln(stdout, "=== 2. Attente de l'API Kubernetes et de la Gateway ===")
	apiReady, _, lastErr := o.waitResumeRaw(cfg.KubeContext, "/readyz", sleepDur)
	if !apiReady && apiHealthyInVM && drv.Name() == drivers.PlatformMacKiac {
		_, _ = fmt.Fprintln(stdout, "  L’API répond dans la VM mais le Mac ne la joint pas. MCA retente la reprise réseau une fois.")
		_, _ = o.runKiacResumeAttempt(cfg, 25*time.Second, stdout, "--wait", "20s")
		apiReady, _, lastErr = o.waitResumeRaw(cfg.KubeContext, "/readyz", sleepDur)
	}
	if !apiReady {
		if drv.Name() == drivers.PlatformMacKiac {
			diagRes := o.captureCommand(10*time.Second, nil, nil, "kiac", "verify", "cluster", "--name", cfg.ClusterName, "--timeout", "3s")
			diag := diagRes.Stdout + "\n" + diagRes.Stderr
			switch {
			case strings.Contains(diag, "✗ Kubernetes API"):
				return o.writeResumeFailureReport(cfg, reportPath,
					"Kubernetes ne répond pas correctement dans la VM selon Kiac",
					lastErr,
					fmt.Sprintf("Exécutez kiac verify cluster --name %s pour identifier le service en échec, puis relancez mca-platform platform start.", cfg.ClusterName),
					stderr)
			case apiHealthyInVM || strings.Contains(diag, "Kubernetes API readyz returned ok"):
				return o.writeResumeFailureReport(cfg, reportPath,
					"Le Mac ne parvient pas à joindre l’API Kubernetes, qui répond dans la VM",
					lastErr,
					"Quittez complètement l’application qui lance la console (Cmd+Q), rouvrez-la et relancez Vérifier. Si le blocage persiste, essayez depuis Terminal.app avec mca-platform platform start.",
					stderr)
			default:
				return o.writeResumeFailureReport(cfg, reportPath,
					"L’API Kubernetes est injoignable depuis le Mac et son état dans la VM reste indéterminé",
					lastErr,
					fmt.Sprintf("Exécutez kiac verify cluster --name %s pour contrôler l’API dans la VM et depuis le Mac.", cfg.ClusterName),
					stderr)
			}
		}
		return o.writeResumeFailureReport(cfg, reportPath,
			"L’API Kubernetes est injoignable",
			lastErr,
			"Contrôlez l'état du service Kubernetes puis relancez platform start.",
			stderr)
	}
	_, _ = fmt.Fprintf(stdout, "  ✔ API Kubernetes joignable depuis le Mac (%s)\n", cfg.KubeContext)

	if _, rc := o.ownerCheck(cfg, "mutate", stderr); rc != 0 {
		return rc
	}

	rawSvcPath := "/api/v1/namespaces/" + DefaultGatewayNS + "/services/traefik"
	gwOK, ip, gwErr := o.waitResumeRaw(cfg.KubeContext, rawSvcPath, sleepDur)
	if !gwOK {
		if drv.Name() != drivers.PlatformMacKiac {
			if v, err := drv.ClusterIP(); err == nil && v != "" {
				ip = v
				gwOK = true
			}
		}
	}
	if !gwOK || ip == "" {
		if rCheck := o.kubectl(cfg.KubeContext, 8*time.Second, "--request-timeout=5s", "get", "--raw", "/readyz"); rCheck.Err != nil {
			errMsg := strings.TrimSpace(rCheck.Stdout + " " + rCheck.Stderr)
			if errMsg == "" {
				errMsg = "aucune réponse de kubectl"
			}
			return o.writeResumeFailureReport(cfg, reportPath,
				"L’accès à l’API Kubernetes a été perdu pendant l’attente de Traefik",
				errMsg,
				fmt.Sprintf("Exécutez kiac verify cluster --name %s pour contrôler l’accès, puis relancez mca-platform platform start.", cfg.ClusterName),
				stderr)
		}
		return o.writeResumeFailureReport(cfg, reportPath,
			"L’API Kubernetes répond mais la passerelle Traefik est indisponible ou sans adresse",
			gwErr,
			fmt.Sprintf("Exécutez kubectl --context %s --request-timeout=5s -n %s describe service traefik pour relever l’état de la passerelle.", cfg.KubeContext, DefaultGatewayNS),
			stderr)
	}
	_, _ = fmt.Fprintf(stdout, "✔ IP de la Gateway : %s\n", ip)

	_, _ = fmt.Fprintf(stdout, "=== 3. Mise à jour de %s ===\n", hostsPath)
	hostsRC := 0
	if day0Script := strings.TrimSpace(o.getenv("MCA_DAY0_SCRIPT")); day0Script != "" {
		hostsRC = o.stream(2*time.Minute, []string{"TRAEFIK_LB_IP=" + ip}, stdin, stdout, stderr, day0Script, "--update-hosts")
	} else {
		hostsRC = o.updateResumeHosts(cfg, hostsPath, ip, stdin, stdout, stderr)
	}
	if hostsRC != 0 {
		_, _ = fmt.Fprintf(stdout, "  ⚠ %s non mis à jour : relancez mca-platform day0 --update-hosts dans un terminal.\n", hostsPath)
	}

	_, _ = fmt.Fprintln(stdout, "=== 4. Vérification ===")
	if res := o.kubectl(cfg.KubeContext, 305*time.Second, "wait", "--for=condition=Ready", "nodes", "--all", "--timeout=300s"); res.Err != nil {
		_, _ = fmt.Fprintln(stderr, strings.TrimSpace(res.Stderr))
		return res.ExitCode
	}
	if skipForgejo {
		_, _ = fmt.Fprintln(stdout, "  (contrôle de Forgejo : à la fin du démarrage)")
	} else {
		cRes := o.captureCommand(15*time.Second, nil, nil, "curl", "-s", "-o", "/dev/null", "-m", "15", "-w", "%{http_code}", "http://forgejo.mca.local/api/healthz")
		if cRes.Err == nil && strings.TrimSpace(cRes.Stdout) != "" {
			_, _ = fmt.Fprintf(stdout, "  Forgejo : HTTP %s\n", strings.TrimSpace(cRes.Stdout))
		} else {
			_, _ = fmt.Fprintln(stdout, "  Forgejo : injoignable")
		}
	}

	stateMap := ReadStateFile(o.stateFilePath(cfg.PlatformDir))
	if !skipForgejo && jsonBool(stateMap, "arretee") {
		_, _ = fmt.Fprintln(stdout, "  VM reprises ; services et état : lancez mca-platform platform start")
	}
	_, _ = fmt.Fprintln(stdout, "=== Terminé. Contrôles complets : mca-platform day0 --verify ===")
	return 0
}
