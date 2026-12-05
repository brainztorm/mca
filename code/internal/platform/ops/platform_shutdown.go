package ops

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

func (o operation) platformSeconds(key string, fallback int) int {
	n, err := strconv.Atoi(o.getenv(key))
	if err != nil || n < 0 {
		return fallback
	}
	return n
}

func (o operation) waitPlatform(seconds int, ready func() bool) bool {
	deadline := time.Now().Add(time.Duration(seconds) * time.Second)
	step := time.Duration(o.platformSeconds("PLATEFORME_PAS_SECONDES", 3)) * time.Second
	for !ready() {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return false
		}
		time.Sleep(min(remaining, step))
	}
	return true
}

func (o operation) stopRenovateJobs(ctx string, stdout, stderr io.Writer) {
	jobs := o.activeRenovateJobs(ctx)
	if len(jobs) == 0 {
		_, _ = fmt.Fprintln(stdout, "  ✔ aucun passage de Renovate en cours")
		return
	}
	secs := o.platformSeconds("RECETTE_ARRET_RENOVATE_SECONDES", 60)
	names := strings.Join(jobs, " ")
	o.platformMilestone(stdout, "renovate-arret", "Le passage de Renovate en cours est arrêté pour démarrer tout de suite")
	_, _ = fmt.Fprintf(stdout, "  un passage de Renovate est en cours (%s) : arrêt (au plus %d s)…\n", names, secs)
	args := append([]string{"-n", "mca-system", "delete", "job"}, jobs...)
	args = append(args, "--ignore-not-found", "--cascade=foreground", "--wait=true", fmt.Sprintf("--timeout=%ds", secs))
	failed := o.kubectl(ctx, time.Duration(secs+10)*time.Second, args...).Err != nil
	for _, name := range jobs {
		res := o.kubectl(ctx, 6*time.Second, "-n", "mca-system", "get", "pods", "-l", "job-name="+name, "-o", "name")
		if strings.TrimSpace(res.Stdout) != "" {
			failed = true
		}
	}
	if failed {
		_, _ = fmt.Fprintf(stderr, "  ⚠ le passage de Renovate (%s) n'a pas pu être arrêté en %d s : le travail continue ; ce passage peut échouer sur un dépôt supprimé et --verify le signalerait jusqu'au passage suivant\n", names, secs)
	} else {
		_, _ = fmt.Fprintln(stdout, "  ✔ passage de Renovate arrêté pour démarrer tout de suite ; le prochain passage reprendra son travail")
	}
}

func (o operation) saveStoppedServices(cfg *FolderConfig, replicas map[string]int, selfHeal map[string]bool, stderr io.Writer) {
	r, _ := json.Marshal(replicas)
	h, _ := json.Marshal(selfHeal)
	data, _ := json.Marshal(struct {
		Data map[string]string `json:"data"`
	}{map[string]string{"replicas": string(r), "selfheal": string(h)}})
	if res := o.kubectl(cfg.KubeContext, 10*time.Second, "-n", "mca-system", "patch", "configmap", DefaultStateCM, "--type", "merge", "-p", string(data)); res.Err != nil {
		_, _ = fmt.Fprintln(stderr, "  ⚠ état non mis à jour dans le cluster (replicas, selfheal)")
	}
	path := o.stateFilePath(cfg.PlatformDir)
	state := ReadStateFile(path)
	state["replicas"], state["selfheal"] = replicas, selfHeal
	if WriteStateFileAtomic(path, state) != nil {
		_, _ = fmt.Fprintf(stderr, "  ⚠ fichier d'état du Mac non écrit (%s)\n", path)
	}
}

func (o operation) stopPlatformService(ctx string, svc serviceSpec, stdout, stderr io.Writer) bool {
	kube := func(args ...string) cmdRes {
		return o.kubectl(ctx, 15*time.Second, append([]string{"-n", svc.Namespace}, args...)...)
	}
	key := svc.Namespace + "/" + svc.Kind + "/" + svc.Name
	raw := kube("get", svc.Kind, svc.Name, "-o", "json")
	var obj struct {
		Spec struct {
			Selector struct{ MatchLabels map[string]string }
		}
	}
	_ = json.Unmarshal([]byte(raw.Stdout), &obj)
	var labels []string
	for k, v := range obj.Spec.Selector.MatchLabels {
		labels = append(labels, k+"="+v)
	}
	sort.Strings(labels)
	scale := func() {
		if res := kube("scale", svc.Kind, svc.Name, "--replicas=0"); res.Err != nil {
			_, _ = fmt.Fprintf(stderr, "  ⚠ %s non arrêté\n", key)
		}
	}
	scale()
	limit := o.platformSeconds("PLATEFORME_ATTENTE_ARRET_SECONDES", 120)
	stopped := len(labels) == 0 || o.waitPlatform(limit, func() bool {
		count, _ := strconv.Atoi(strings.TrimSpace(kube("get", svc.Kind, svc.Name, "-o", "jsonpath={.spec.replicas}").Stdout))
		if count > 0 {
			_, _ = fmt.Fprintf(stdout, "  %s relancé par Argo CD pendant l'arrêt : remis à 0\n", svc.Name)
			scale()
		}
		return strings.TrimSpace(kube("get", "pods", "-l", strings.Join(labels, ","), "--no-headers").Stdout) == ""
	})
	if !stopped {
		_, _ = fmt.Fprintf(stderr, "  ⚠ %s : des pods tournent encore après %d s ; on continue\n", key, limit)
	}
	_, _ = fmt.Fprintf(stdout, "  ✔ %s arrêté\n", svc.Name)
	return stopped
}

func (o operation) vmMemoryMiB() int64 {
	processes := o.captureCommand(6*time.Second, nil, nil, "pgrep", "-f", "com.apple.Virtualization.VirtualMachine")
	var total int64
	for _, pid := range strings.Fields(processes.Stdout) {
		if _, err := strconv.Atoi(pid); err != nil {
			continue
		}
		res := o.captureCommand(10*time.Second, nil, nil, "top", "-l", "1", "-pid", pid, "-stats", "mem")
		lines := strings.Split(strings.TrimSpace(res.Stdout), "\n")
		value := strings.TrimSpace(lines[len(lines)-1])
		n := strings.TrimLeft(value, "0123456789.")
		amount, err := strconv.ParseFloat(strings.TrimSuffix(value, n), 64)
		if err != nil {
			continue
		}
		switch n {
		case "G":
			amount *= 1024
		case "K":
			amount /= 1024
		case "T":
			amount *= 1024 * 1024
		}
		total += int64(amount)
	}
	return total
}

func freeGBValue(n *int64) int64 {
	if n == nil {
		return 0
	}
	return *n
}

func freeGBLabel(n *int64) string {
	if n == nil {
		return "?"
	}
	return strconv.FormatInt(*n, 10)
}

func (o operation) macFreeGB(root string) *int64 {
	dir := o.envValue(root, "CONTAINER_DATA_DIR", "")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil
		}
		dir = filepath.Join(home, "Library", "Application Support", "com.apple.container")
	}
	res := o.captureCommand(6*time.Second, nil, nil, "df", "-k", dir)
	lines := strings.Split(res.Stdout, "\n")
	if res.Err != nil || len(lines) < 2 {
		return nil
	}
	fields := strings.Fields(lines[1])
	if len(fields) < 4 {
		return nil
	}
	kb, err := strconv.ParseInt(fields[3], 10, 64)
	if err != nil {
		return nil
	}
	gb := kb/1_000_000_000*1024 + kb%1_000_000_000*1024/1_000_000_000
	return &gb
}
