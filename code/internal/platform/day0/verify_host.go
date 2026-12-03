package day0

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/term"
)

func verifyMacHosts(ctx context.Context, cfg *Config, r Runner, summary *StatusSummary) {
	ip := ResolveTraefikLBIP(ctx, cfg, r)
	if ip == "" {
		summary.AddFailed(cfg.MacHostsFile + " : adresse de la passerelle du cluster illisible")
		return
	}
	if HostsMatchIP(cfg, ip) {
		summary.AddTested(fmt.Sprintf("%s : %s → %s (adresse actuelle du cluster)", cfg.MacHostsFile, strings.Join(managedHostsNames(cfg), " "), ip))
		return
	}
	current := firstNonEmpty(HostsCurrentIP(cfg, cfg.ForgejoHost), "absent")
	msg := fmt.Sprintf("%s en retard sur l'adresse du cluster (%s ; aujourd'hui : %s → %s) : lancez mca-platform day0 --update-hosts", cfg.MacHostsFile, ip, cfg.ForgejoHost, current)
	hosts, err := resolvedFile(cfg.MacHostsFile)
	private, _ := resolvedFile(filepath.Join(cfg.RootDir, ".local", "hosts"))
	if err == nil && hosts == private || term.IsTerminal(int(os.Stdin.Fd())) {
		summary.AddFailed(msg)
	} else {
		summary.AddPending(msg)
	}
}

func diskThreshold(cfg *Config, name string) int64 {
	n, err := strconv.ParseInt(cfg.Env[name], 10, 64)
	if err != nil {
		return 50
	}
	return n
}

func verifyVMDisks(ctx context.Context, cfg *Config, r Runner, summary *StatusSummary, stderr io.Writer) {
	path := containerDataDir(cfg)
	freeGB, available := macFreeSpace(ctx, r, path)
	freeLabel := formatFreeSpace(freeGB, available)
	if available {
		// NSURL fournit la même capacité que le Finder pour le volume du dossier container.
		const finder = `ObjC.import("Foundation"); function run(args) { const url = $.NSURL.fileURLWithPath(args[0]); const key = "NSURLVolumeAvailableCapacityForImportantUsageKey"; const values = url.resourceValuesForKeysError($([key]), null); return Math.floor(values.objectForKey(key).js / 1e9); }`
		raw, _, err := r.Run(ctx, "osascript", "-l", "JavaScript", "-e", finder, path)
		finderGB, parseErr := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		if err == nil && parseErr == nil && finderGB > freeGB+1 {
			freeLabel += fmt.Sprintf(" (macOS en affiche %d : il y ajoute %d Go « purgeables », libérables à la demande seulement)", finderGB, finderGB-freeGB)
		}
	}
	minFree := diskThreshold(cfg, "MAC_FREE_WARN_GB")
	if available && freeGB < minFree {
		_, _ = fmt.Fprintf(stderr, "  ⚠ espace libre du Mac : %s (< %d Go) : lancez mca-platform day0 --trim-nodes (docs/manuals/administrator/operating-principles.md)\n", freeLabel, minFree)
		printSnapshotHint(ctx, r, stderr)
	} else {
		summary.AddTested("espace libre du Mac : " + freeLabel)
	}
	nodes, _, _ := r.Run(ctx, "kubectl", cfg.KubectlArgs("get", "nodes", "-o", "jsonpath={.items[*].metadata.name}")...)
	maxGap := diskThreshold(cfg, "PHANTOM_WARN_GB")
	for _, node := range strings.Fields(nodes) {
		gap := ReclaimableNodeGiB(ctx, cfg, r, path, node)
		if gap > maxGap {
			_, _ = fmt.Fprintf(stderr, "  ⚠ disque « fantôme » de %s : %d Go alloués sur le Mac et déjà libres dans la VM (> %d Go) : mca-platform day0 --trim-nodes les rend\n", node, gap, maxGap)
		} else {
			summary.AddTested(fmt.Sprintf("disque de %s : écart alloué/utilisé %d Go (≤ %d Go)", node, gap, maxGap))
		}
	}
}

func containerDataDir(cfg *Config) string {
	return firstNonEmpty(cfg.Env["CONTAINER_DATA_DIR"], filepath.Join(cfg.Env["HOME"], "Library", "Application Support", "com.apple.container"))
}

func macFreeSpace(ctx context.Context, r Runner, path string) (int64, bool) {
	raw, _, err := r.Run(ctx, "df", "-k", path)
	lines := strings.Split(strings.TrimSpace(raw), "\n")
	if err == nil && len(lines) > 1 {
		fields := strings.Fields(lines[1])
		if len(fields) >= 4 {
			k, err := strconv.ParseInt(fields[3], 10, 64)
			return k * 1024 / 1_000_000_000, err == nil
		}
	}
	return 0, false
}

func formatFreeSpace(gb int64, available bool) string {
	if !available {
		return "? Go"
	}
	return fmt.Sprintf("%d Go", gb)
}

// ReclaimableNodeGiB mesure les blocs du disque du Mac déjà libres dans la VM.
func ReclaimableNodeGiB(ctx context.Context, cfg *Config, r Runner, path, node string) int64 {
	return max(int64(0), allocatedNodeBytes(ctx, r, path, node)-usedNodeBytes(ctx, cfg, r, node)) / (1 << 30)
}

func allocatedNodeBytes(ctx context.Context, r Runner, path, node string) int64 {
	disk := filepath.Join(path, "containers", node, "rootfs.ext4")
	var blocks int64
	if info, err := os.Stat(disk); err == nil && info.Mode().IsRegular() {
		raw, _, _ := r.Run(ctx, "stat", "-f", "%b", disk)
		blocks, _ = strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	}
	return blocks * 512
}

func usedNodeBytes(ctx context.Context, cfg *Config, r Runner, node string) int64 {
	var v struct {
		Node struct {
			FS struct {
				Used int64 `json:"usedBytes"`
			} `json:"fs"`
		} `json:"node"`
	}
	raw, _, _ := r.Run(ctx, "kubectl", cfg.KubectlArgs("get", "--raw", "/api/v1/nodes/"+node+"/proxy/stats/summary")...)
	_ = json.Unmarshal([]byte(raw), &v)
	return v.Node.FS.Used
}

func verifyNeighbors(ctx context.Context, cfg *Config, r Runner, summary *StatusSummary, stdout io.Writer) {
	var report strings.Builder
	if RunPlatformsCheck(ctx, cfg, r, &report, &report) == 0 {
		summary.AddTested("plateformes du Mac : aucune ne gêne l’autre (PLATEFORMES : GO)")
		return
	}
	_, _ = fmt.Fprint(stdout, report.String())
	var reasons []string
	for _, line := range strings.Split(report.String(), "\n") {
		if reason, ok := strings.CutPrefix(strings.TrimSpace(line), "✖ "); ok {
			reasons = append(reasons, reason)
		}
	}
	summary.addFailureWithGuidance("plateformes du Mac : "+strings.Join(reasons, " ; "), "mca-platform day0 --platforms-check", "")
}

func verifyInternet(ctx context.Context, cfg *Config, r Runner, summary *StatusSummary) {
	var id [8]byte
	if _, err := rand.Read(id[:]); err != nil {
		summary.AddFailed("accès Internet sortant : création de la sonde impossible")
		return
	}
	name := fmt.Sprintf("verify-net-%x", id)
	probe, cancel := context.WithTimeout(ctx, 2*time.Minute)
	_, _, err := r.Run(probe, "kubectl", cfg.KubectlArgs("run", name, "--rm", "-i", "--restart=Never", "--quiet", "--image=docker.io/library/alpine:3.19.1", "--", "wget", "-q", "-O", "/dev/null", "-T", "8", "https://registry.npmjs.org/vary")...)
	cancel()
	cleanup, done := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer done()
	_, _, delErr := r.Run(cleanup, "kubectl", cfg.KubectlArgs("delete", "pod", name, "--ignore-not-found", "--wait=true", "--timeout=25s")...)
	if delErr != nil {
		summary.AddFailed("nettoyage du pod " + name + " impossible")
	}
	if err != nil {
		summary.AddFailed("accès Internet sortant (registre npm) en échec")
	} else {
		summary.AddTested("accès Internet sortant du cluster (registre npm) opérationnel")
	}
}
