package day0

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// OwnerReceipt décrit le reçu de propriété d'une plateforme (`.local/state/platform-installation.json`
// et ConfigMap `mca-installation`).
type OwnerReceipt struct {
	SchemaVersion  int    `json:"schema_version"`
	Platform       string `json:"platform"`
	Directory      string `json:"directory"`
	Context        string `json:"context"`
	InstallationID string `json:"installation_id"`
	SourceCommit   string `json:"source_commit"`
	CreatedAt      string `json:"created_at"`
	State          string `json:"state,omitempty"`
}

func resolvedDir(p string) string {
	abs, err := filepath.Abs(p)
	if err != nil {
		return filepath.Clean(p)
	}
	if realP, err := filepath.EvalSymlinks(abs); err == nil {
		return filepath.Clean(realP)
	}
	return filepath.Clean(abs)
}

func resolvedFile(p string) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	dir, err := filepath.EvalSymlinks(filepath.Dir(abs))
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, filepath.Base(abs)), nil
}

func ownerReceiptPath(cfg *Config) string {
	return filepath.Join(cfg.RootDir, ".local", "state", "platform-installation.json")
}

func readOwnerReceipt(path string) (*OwnerReceipt, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var rec OwnerReceipt
	if err := json.Unmarshal(raw, &rec); err != nil {
		return nil, err
	}
	return &rec, nil
}

func writeOwnerReceiptAtomic(path string, rec *OwnerReceipt) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func ownerMatches(rec *OwnerReceipt, cfg *Config) bool {
	if rec == nil || rec.Platform == "" || rec.Directory == "" {
		return false
	}
	if rec.Platform != cfg.ClusterName {
		return false
	}
	if rec.Context != "" && rec.Context != cfg.KubeContext {
		return false
	}
	return resolvedDir(rec.Directory) == resolvedDir(cfg.RootDir)
}

func ownerRefuse(cfg *Config, stderr io.Writer, detail string) int {
	_, _ = fmt.Fprintf(stderr, "Refusé : plateforme « %s » (contexte %s) : %s (dossier courant : %s).\n",
		cfg.ClusterName, cfg.KubeContext, detail, cfg.RootDir)
	return 2
}

// CheckOwner vérifie la propriété du dossier courant vis-à-vis de la plateforme.
// mode: "read" | "start" | "mutate" | "install". Retourne 0 si autorisé, 2 si refusé.
func CheckOwner(ctx context.Context, cfg *Config, r Runner, mode string, stderr io.Writer) int {
	receiptPath := ownerReceiptPath(cfg)
	rec, recErr := readOwnerReceipt(receiptPath)
	hasReceipt := recErr == nil

	// Refus local immédiat (zéro appel kubectl/kiac/container) si le reçu local contredit le dossier courant.
	if hasReceipt && !ownerMatches(rec, cfg) {
		if mode == "read" {
			_, _ = fmt.Fprintf(stderr, "Attention : reçu local pour %s (%s) différent de %s (%s).\n",
				rec.Platform, rec.Directory, cfg.ClusterName, cfg.RootDir)
			return 0
		}
		return ownerRefuse(cfg, stderr, fmt.Sprintf("reçu local incohérent (dossier propriétaire : %s)", rec.Directory))
	}

	// Si le contexte existe, vérifier la ConfigMap mca-installation si l'API répond.
	if HasContext(ctx, cfg, r) {
		out, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "get", "configmap", "mca-installation", "-o", "json")...)
		if err == nil && strings.TrimSpace(out) != "" {
			var cm struct {
				Data map[string]string `json:"data"`
			}
			if json.Unmarshal([]byte(out), &cm) == nil && cm.Data["platform"] != "" {
				trace := &OwnerReceipt{
					Platform:       cm.Data["platform"],
					Directory:      cm.Data["directory"],
					Context:        cm.Data["context"],
					InstallationID: cm.Data["installation_id"],
					SourceCommit:   cm.Data["source_commit"],
					CreatedAt:      cm.Data["created_at"],
				}
				if !ownerMatches(trace, cfg) {
					if mode == "read" {
						_, _ = fmt.Fprintf(stderr, "Attention : plateforme installée depuis %s ; lecture depuis %s.\n",
							trace.Directory, cfg.RootDir)
						return 0
					}
					return ownerRefuse(cfg, stderr, "installée depuis "+trace.Directory)
				}
				if mode != "read" && hasReceipt && rec.InstallationID != "" && trace.InstallationID != "" && rec.InstallationID != trace.InstallationID {
					return ownerRefuse(cfg, stderr, "reçu local et trace du cluster incohérents")
				}
			}
		}
	}
	return 0
}

func newOwnerUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func currentSourceCommit(ctx context.Context, cfg *Config, r Runner) string {
	out, _, err := r.Run(ctx, "git", "-C", cfg.RootDir, "rev-parse", "--short=8", "HEAD")
	if err != nil {
		return "unknown"
	}
	s := strings.TrimSpace(out)
	if s == "" {
		return "unknown"
	}
	return s
}

// PublishOwner écrit le reçu local `.local/state/platform-installation.json` et la ConfigMap `mca-installation`.
func PublishOwner(ctx context.Context, cfg *Config, r Runner, state string) error {
	path := ownerReceiptPath(cfg)
	rec, err := readOwnerReceipt(path)
	if err != nil || !ownerMatches(rec, cfg) {
		rec = &OwnerReceipt{
			SchemaVersion:  1,
			Platform:       cfg.ClusterName,
			Directory:      resolvedDir(cfg.RootDir),
			Context:        cfg.KubeContext,
			InstallationID: newOwnerUUID(),
			SourceCommit:   currentSourceCommit(ctx, cfg, r),
			CreatedAt:      time.Now().UTC().Format(time.RFC3339),
		}
	}
	rec.State = state
	if err := writeOwnerReceiptAtomic(path, rec); err != nil {
		return err
	}
	if HasContext(ctx, cfg, r) {
		manifest, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgs("-n", "mca-system", "create", "configmap", "mca-installation",
			"--from-literal=installation_id="+rec.InstallationID,
			"--from-literal=platform="+rec.Platform,
			"--from-literal=context="+rec.Context,
			"--from-literal=directory="+rec.Directory,
			"--from-literal=source_commit="+rec.SourceCommit,
			"--from-literal=created_at="+rec.CreatedAt,
			"--from-literal=state="+rec.State,
			"--dry-run=client", "-o", "yaml")...)
		if err == nil && strings.TrimSpace(manifest) != "" {
			_, _, _ = r.RunStdin(ctx, strings.NewReader(manifest), "kubectl", cfg.KubectlArgs("apply", "-f", "-")...)
		}
	}
	return nil
}

type kiacClusterInfo struct {
	Name    string
	Running bool
}

func parseKiacClusters(out string) []kiacClusterInfo {
	lines := strings.Split(out, "\n")
	var res []kiacClusterInfo
	for idx, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if idx == 0 && strings.EqualFold(fields[0], "NAME") {
			continue
		}
		res = append(res, kiacClusterInfo{
			Name:    fields[0],
			Running: strings.Contains(strings.ToLower(line), "running"),
		})
	}
	return res
}

// RunPlatformsCheck implémente `--platforms-check` (lecture seule stricte).
func RunPlatformsCheck(ctx context.Context, cfg *Config, r Runner, stdout, _ io.Writer) int {
	n0 := cfg.ClusterName
	c0 := cfg.KubeContext
	ecarts := 0
	pcKO := func(msg string) {
		_, _ = fmt.Fprintf(stdout, "  ✖ %s\n", msg)
		ecarts++
	}

	_, _ = fmt.Fprintf(stdout, "Plateformes de ce Mac (lecture seule) : cette plateforme est « %s » (contexte %s), dossier %s\n", n0, c0, cfg.RootDir)

	var clusters []kiacClusterInfo
	var names []string
	var running []string
	out, _, listErr := r.Run(ctx, "kiac", "get", "clusters")
	if errors.Is(listErr, exec.ErrNotFound) || errors.Is(listErr, os.ErrNotExist) {
		_, _ = fmt.Fprintln(stdout, "  · kiac est absent : aucune autre plateforme à comparer")
	} else {
		clusters = parseKiacClusters(out)
		for _, cl := range clusters {
			names = append(names, cl.Name)
			if cl.Running {
				running = append(running, cl.Name)
			}
		}
		if len(names) == 0 {
			_, _ = fmt.Fprintln(stdout, "  · plateformes connues de kiac : aucune")
		} else {
			_, _ = fmt.Fprintf(stdout, "  · plateformes connues de kiac : %s\n", strings.Join(names, " "))
		}
	}

	// (1) Préfixes de noms, deux à deux, y compris avec cette plateforme si pas encore créée.
	hasN0 := false
	for _, n := range names {
		if n == n0 {
			hasN0 = true
			break
		}
	}
	allNames := append([]string{}, names...)
	if !hasN0 {
		allNames = append(allNames, n0)
	}
	prefixes := 0
	for _, a := range allNames {
		for _, b := range allNames {
			if a == b {
				continue
			}
			if strings.HasPrefix(b, a+"-") {
				pcKO(fmt.Sprintf("le nom « %s » est le début du nom « %s » suivi d'un tiret : kiac, qui agit par préfixe de nom, les confondrait", a, b))
				prefixes++
			}
		}
	}
	if prefixes == 0 {
		_, _ = fmt.Fprintln(stdout, "  ✔ aucun nom de plateforme n'est le début d'un autre")
	}

	// (2) Contexte de cette plateforme.
	ctxsOut, _, _ := r.Run(ctx, "kubectl", "config", "get-contexts", "-o", "name")
	ctxs := splitNonEmptyLines(ctxsOut)
	if hasN0 {
		if !containsLine(ctxs, c0) {
			pcKO(fmt.Sprintf("le contexte « %s » de la plateforme « %s » n'existe pas dans ~/.kube/config", c0, n0))
		} else {
			nodesOut, _, err := r.Run(ctx, "kubectl", cfg.KubectlArgsForContext(c0, "--request-timeout=5s", "get", "nodes", "-o", "jsonpath={.items[*].metadata.name}")...)
			nodes := strings.Fields(nodesOut)
			if err != nil || len(nodes) == 0 {
				_, _ = fmt.Fprintf(stdout, "  · plateforme « %s » arrêtée ou injoignable : le contexte n'a pas pu être relié à ses nœuds\n", n0)
			} else {
				foreign := false
				for _, nd := range nodes {
					if !strings.HasPrefix(nd, "kiac-"+n0+"-") {
						foreign = true
						break
					}
				}
				if foreign {
					pcKO(fmt.Sprintf("le contexte « %s » mène à d'autres nœuds que ceux de « %s » (%s)", c0, n0, strings.Join(nodes, " ")))
				} else {
					_, _ = fmt.Fprintf(stdout, "  ✔ le contexte « %s » mène aux nœuds de « %s »\n", c0, n0)
				}
			}
		}
	} else {
		if containsLine(ctxs, c0) {
			pcKO(fmt.Sprintf("le contexte « %s » existe alors que la plateforme « %s » n'existe pas : un contexte périmé ou d'un autre cluster", c0, n0))
		} else {
			_, _ = fmt.Fprintf(stdout, "  · la plateforme « %s » n'est pas encore installée : rien à relier\n", n0)
		}
	}

	// (3) Adresses Traefik et (4) dossiers pour les plateformes en marche.
	type platMeta struct {
		name string
		ip   string
		dir  string
	}
	var metas []platMeta
	for _, nom := range running {
		ct := nom + "-context"
		if !containsLine(ctxs, ct) {
			ct = "kiac-" + nom
		}
		if !containsLine(ctxs, ct) {
			_, _ = fmt.Fprintf(stdout, "  · plateforme « %s » : aucun contexte connu, adresse et dossier non relevés\n", nom)
			continue
		}
		ipOut, _, _ := r.Run(ctx, "kubectl", cfg.KubectlArgsForContext(ct, "--request-timeout=5s", "-n", cfg.GatewayNS, "get", "svc", "traefik", "-o", "jsonpath={.status.loadBalancer.ingress[0].ip}")...)
		dirOut, _, _ := r.Run(ctx, "kubectl", cfg.KubectlArgsForContext(ct, "--request-timeout=5s", "-n", "mca-system", "get", "configmap", "mca-installation", "--ignore-not-found", "-o", "jsonpath={.data.directory}")...)
		ip := strings.TrimSpace(ipOut)
		dir := strings.TrimSpace(dirOut)
		metas = append(metas, platMeta{name: nom, ip: ip, dir: dir})
		_, _ = fmt.Fprintf(stdout, "  · plateforme « %s » : adresse du Traefik %s, dossier %s\n", nom, firstNonEmpty(ip, "inconnue"), firstNonEmpty(dir, "inconnu"))
	}

	dupIP := 0
	for i := 0; i < len(metas); i++ {
		for j := i + 1; j < len(metas); j++ {
			if metas[i].ip != "" && metas[i].ip == metas[j].ip {
				pcKO(fmt.Sprintf("les plateformes « %s » et « %s » ont la même adresse de Traefik (%s) : le navigateur et les commandes ne sauraient pas laquelle ils joignent", metas[i].name, metas[j].name, metas[i].ip))
				dupIP++
			}
		}
	}
	if dupIP == 0 {
		_, _ = fmt.Fprintln(stdout, "  ✔ aucune adresse de Traefik n'est partagée par deux plateformes en marche")
	}

	dupDir := 0
	for i := 0; i < len(metas); i++ {
		for j := i + 1; j < len(metas); j++ {
			if metas[i].dir != "" && resolvedDir(metas[i].dir) == resolvedDir(metas[j].dir) {
				pcKO(fmt.Sprintf("les plateformes « %s » et « %s » se disent installées depuis le même dossier (%s) : un dossier ne porte qu'une plateforme", metas[i].name, metas[j].name, metas[i].dir))
				dupDir++
			}
		}
	}
	if rec, err := readOwnerReceipt(ownerReceiptPath(cfg)); err == nil && rec.Platform != "" && rec.Platform != n0 {
		pcKO(fmt.Sprintf("le reçu de ce dossier (.local/state/platform-installation.json) est celui de « %s », alors que l'identité de ce dossier est « %s »", rec.Platform, n0))
		dupDir++
	}
	if dupDir == 0 {
		_, _ = fmt.Fprintln(stdout, "  ✔ un dossier, une plateforme")
	}

	ip, _, _ := r.Run(ctx, "awk", fmt.Sprintf(`$2 == %q && $1 !~ /^#/ {print $1; exit}`, cfg.ForgejoHost), "/etc/hosts")
	if ip = strings.TrimSpace(ip); ip != "" {
		dest := "aucune plateforme en marche relevée"
		for _, m := range metas {
			if ip == m.ip {
				dest = "plateforme « " + m.name + " »"
			}
		}
		_, _ = fmt.Fprintf(stdout, "  · le navigateur (/etc/hosts) mène %s à %s : %s\n", cfg.ForgejoHost, ip, dest)
	}

	_, _ = fmt.Fprintln(stdout)
	if ecarts == 0 {
		_, _ = fmt.Fprintln(stdout, "PLATEFORMES : GO")
		return 0
	}
	plural := ""
	if ecarts > 1 {
		plural = "s"
	}
	_, _ = fmt.Fprintf(stdout, "PLATEFORMES : NO-GO (%d écart%s)\n", ecarts, plural)
	return 1
}
