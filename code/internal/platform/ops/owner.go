package ops

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/platform/drivers"
	"github.com/brainztorm/mca/code/internal/platform/kit"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// FolderConfig porte l'identité publique du dossier de travail MCA (C-117, portage de platform_folder.sh).
type FolderConfig struct {
	PlatformDir string
	Origin      string
	ClusterName string
	KubeContext string
	HostsFile   string
	KeyFile     string
}

// OwnerReceipt est le reçu public écrit dans `.local/state/platform-installation.json` et dans la ConfigMap `mca-installation`.
type OwnerReceipt struct {
	rawTrace       json.RawMessage
	Directory      string `json:"directory"`
	Platform       string `json:"platform"`
	Context        string `json:"context"`
	InstallationID string `json:"installation_id"`
	SourceCommit   string `json:"source_commit"`
	CreatedAt      string `json:"created_at"`
	State          string `json:"state,omitempty"`
}

// LoadPlatformFolder charge l'identité mono-plateforme du dossier (`config/mca.env`, environnement).
func LoadPlatformFolder(root string) (*FolderConfig, error) {
	if root == "" {
		root = ProjectRoot()
	}
	return loadPlatformFolder(root, EnvValue, os.Getenv)
}

func loadPlatformFolder(root string, envValue func(string, string, string) string, getenv func(string) string) (*FolderConfig, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if real, err := filepath.EvalSymlinks(abs); err == nil {
		abs = real
	}

	cfg := &FolderConfig{
		PlatformDir: abs,
		Origin:      "environnement ou config/mca.env",
		ClusterName: envValue(abs, "CLUSTER_NAME", DefaultClusterName),
		KubeContext: envValue(abs, "KUBE_CONTEXT", DefaultKubeContext),
		HostsFile:   getenv("MCA_MAC_HOSTS_FILE"),
		KeyFile:     getenv("OMLX_API_KEY_FILE"),
	}
	return cfg, nil
}

// ReceiptPath retourne le chemin canonique du reçu local de propriété.
func (c *FolderConfig) ReceiptPath() string {
	return filepath.Join(c.PlatformDir, ".local", "state", "platform-installation.json")
}

// OwnerMatches vérifie que le reçu ou la trace correspond exactement à ce dossier, cette plateforme et ce contexte.
func OwnerMatches(rec *OwnerReceipt, cfg *FolderConfig) bool {
	if rec == nil || cfg == nil {
		return false
	}
	return rec.Directory == cfg.PlatformDir &&
		rec.Platform == cfg.ClusterName &&
		rec.Context == cfg.KubeContext &&
		rec.InstallationID != "" &&
		rec.SourceCommit != "" &&
		rec.CreatedAt != ""
}

func readOwnerReceiptFile(path string) (*OwnerReceipt, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("reçu local symbolique interdit")
	}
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

func saveOwnerReceiptAtomic(path string, rec *OwnerReceipt) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	if rec.rawTrace != nil {
		raw = rec.rawTrace
	}
	raw = append(raw, '\n')
	tmp, err := os.CreateTemp(filepath.Dir(path), ".platform-installation.*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, path)
}

// OwnerProbe interroge la ConfigMap `mca-installation` du cluster.
// Retourne (trace, apiAvailable). Une API joignable sans ConfigMap retourne (nil, true).
func OwnerProbe(cfg *FolderConfig) (*OwnerReceipt, bool) {
	return (commands{}).ownerProbe(cfg)
}

func (c commands) ownerProbe(cfg *FolderConfig) (*OwnerReceipt, bool) {
	res := c.capture(context.Background(), 5*time.Second, nil, nil, "kubectl",
		"--context", cfg.KubeContext,
		"--cache-dir", DefaultKubeCacheDir,
		"--request-timeout=3s",
		"-n", "mca-system",
		"get", "configmap", DefaultInstallCM,
		"--ignore-not-found", "-o", "json")
	if res.Err != nil {
		return nil, false
	}
	trimmed := strings.TrimSpace(res.Stdout)
	if trimmed == "" {
		return nil, true
	}
	var cm struct {
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal([]byte(trimmed), &cm); err != nil || len(cm.Data) == 0 || string(cm.Data) == "null" {
		return nil, false
	}
	var rec OwnerReceipt
	if err := json.Unmarshal(cm.Data, &rec); err != nil {
		return nil, false
	}
	rec.rawTrace = cm.Data
	return &rec, true
}

func otherOwnerFolders(cfg *FolderConfig, lanDirs string) []string {
	seen := map[string]bool{cfg.PlatformDir: true}
	var others []string
	check := func(dir string) {
		if dir == "" {
			return
		}
		if real, err := filepath.EvalSymlinks(dir); err == nil {
			dir = real
		}
		if seen[dir] {
			return
		}
		recPath := filepath.Join(dir, ".local", "state", "platform-installation.json")
		if st, err := os.Lstat(recPath); err == nil && st.Mode()&os.ModeSymlink == 0 && st.Mode().IsRegular() {
			seen[dir] = true
			others = append(others, dir)
		}
	}
	for _, entry := range strings.Fields(lanDirs) {
		if _, d, ok := strings.Cut(entry, "="); ok {
			check(d)
		}
	}
	for _, pat := range []string{"mca*", "MCA*"} {
		if matches, err := filepath.Glob(filepath.Join(filepath.Dir(cfg.PlatformDir), pat)); err == nil {
			for _, m := range matches {
				if st, err := os.Stat(m); err == nil && st.IsDir() {
					check(m)
				}
			}
		}
	}
	return others
}

func ownerError(cfg *FolderConfig, stderr io.Writer, detail string) int {
	_, _ = fmt.Fprintf(stderr, "Refus : plateforme %s, dossier courant %s ; %s. Relancez depuis le dossier indiqué.\n",
		cfg.ClusterName, cfg.PlatformDir, detail)
	return 2
}

// OwnerCheck contrôle la propriété de la plateforme avant lecture, mutation, démarrage ou installation (C-117).
// Retourne (trace, code) où code == 0 autorise et code == 2 refuse.
func OwnerCheck(cfg *FolderConfig, mode string, stderr io.Writer) (*OwnerReceipt, int) {
	return (operation{}).ownerCheck(cfg, mode, stderr)
}

func (c operation) ownerCheck(cfg *FolderConfig, mode string, stderr io.Writer) (*OwnerReceipt, int) {
	receiptPath := cfg.ReceiptPath()
	_, receiptExists := os.Lstat(receiptPath)
	hasReceipt := receiptExists == nil

	if mode == "start" {
		others := otherOwnerFolders(cfg, c.getenv("MCA_LAN_DIRS"))
		if hasReceipt || len(others) > 0 {
			macDrv := drivers.NewMacKiacDriver(drivers.Options{ClusterName: cfg.ClusterName, KubeContext: cfg.KubeContext})
			running, _ := macDrv.RunningNodes()
			if len(running) == 0 {
				if hasReceipt {
					rec, err := readOwnerReceiptFile(receiptPath)
					if err != nil || !OwnerMatches(rec, cfg) {
						return nil, ownerError(cfg, stderr, "reçu local incohérent")
					}
					return rec, 0
				}
				return nil, ownerError(cfg, stderr, "autre plateforme MCA sur ce Mac : lancez mca-platform platform start depuis "+strings.Join(others, " "))
			}
		}
	}

	if trace, apiOK := c.ownerProbe(cfg); apiOK {
		if trace == nil {
			if mode != "read" && hasReceipt {
				return nil, ownerError(cfg, stderr, "trace attendue absente du cluster")
			}
			return nil, 0
		}
		if !OwnerMatches(trace, cfg) {
			dir := trace.Directory
			if dir == "" {
				dir = "inconnu"
			}
			if mode == "read" {
				_, _ = fmt.Fprintf(stderr, "Attention : plateforme installée depuis %s ; lecture depuis %s.\n", dir, cfg.PlatformDir)
				return trace, 0
			}
			return nil, ownerError(cfg, stderr, "installée depuis "+dir)
		}
		if mode != "read" && hasReceipt {
			rec, err := readOwnerReceiptFile(receiptPath)
			if err != nil || !OwnerMatches(rec, cfg) || rec.InstallationID != trace.InstallationID {
				return nil, ownerError(cfg, stderr, "reçu local et trace du cluster incohérents")
			}
		}
		return trace, 0
	}

	// API injoignable
	if mode == "read" {
		if hasReceipt {
			if rec, err := readOwnerReceiptFile(receiptPath); err == nil && OwnerMatches(rec, cfg) {
				return rec, 0
			}
		}
		return nil, 0
	}

	if hasReceipt {
		rec, err := readOwnerReceiptFile(receiptPath)
		if err != nil || !OwnerMatches(rec, cfg) {
			return nil, ownerError(cfg, stderr, "reçu local incohérent")
		}
		if mode == "start" {
			return rec, 0
		}
		return nil, ownerError(cfg, stderr, "API injoignable : démarrer en premier avec mca-platform platform start pour contrôler la trace")
	}

	if mode == "start" {
		if res := c.capture(context.Background(), 10*time.Second, nil, nil, "container", "system", "status"); res.Err == nil {
			kRes := c.capture(context.Background(), 15*time.Second, nil, nil, "kiac", "get", "clusters")
			if kRes.Err != nil {
				return nil, ownerError(cfg, stderr, "inventaire indisponible et reçu absent : démarrage refusé, propriété non prouvée")
			}
			var others []string
			for _, line := range strings.Split(kRes.Stdout, "\n") {
				f := strings.Fields(line)
				if len(f) > 0 && strings.HasPrefix(f[0], "mca-") && f[0] != cfg.ClusterName {
					others = append(others, f[0])
				}
			}
			if len(others) > 0 {
				return nil, ownerError(cfg, stderr, fmt.Sprintf("autre plateforme MCA sur ce Mac (%s) : utilisez son dossier d'installation", strings.Join(others, "\n")))
			}
		}
		if c.getenv("MCA_ADOPT_START") == cfg.ClusterName {
			return nil, 0
		}
		return nil, ownerError(cfg, stderr, fmt.Sprintf("API injoignable et reçu absent : démarrage refusé. Pour rattacher cette plateforme à ce dossier : CONFIRM_ADOPT=%s mca-platform day0 --adopt-platform (démarre la plateforme, lit sa trace, refuse si elle appartient à un autre dossier)", cfg.ClusterName))
	}

	// Absence de contexte : installation neuve ou commandes sans cluster.
	if !c.hasKubeContext(cfg.KubeContext) {
		if _, err := c.lookPath("kiac"); err != nil {
			return nil, 0
		}
		kRes := c.capture(context.Background(), 15*time.Second, nil, nil, "kiac", "get", "clusters")
		if kRes.Err != nil {
			return nil, ownerError(cfg, stderr, "impossible de vérifier les plateformes existantes")
		}
		for _, line := range strings.Split(kRes.Stdout, "\n") {
			if f := strings.Fields(line); len(f) > 0 && f[0] == cfg.ClusterName {
				return nil, ownerError(cfg, stderr, "plateforme du même nom existante, mais contexte ou API indisponible")
			}
		}
		return nil, 0
	}

	return nil, ownerError(cfg, stderr, "API injoignable et reçu absent : propriété impossible à vérifier")
}

func (c commands) hasKubeContext(ctxName string) bool {
	res := c.capture(context.Background(), 10*time.Second, nil, nil, "kubectl", "config", "get-contexts", "-o", "name")
	if res.Err != nil {
		return false
	}
	for _, line := range strings.Split(res.Stdout, "\n") {
		if strings.TrimSpace(line) == ctxName {
			return true
		}
	}
	return false
}

func newUUIDv4() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// OwnerReserve crée le reçu local à l'état "reserved" avant création du cluster (C-117).
func OwnerReserve(cfg *FolderConfig) (*OwnerReceipt, error) {
	receiptPath := cfg.ReceiptPath()
	if _, err := os.Lstat(receiptPath); err == nil {
		rec, err := readOwnerReceiptFile(receiptPath)
		if err != nil || !OwnerMatches(rec, cfg) {
			return nil, errors.New("réservation locale incohérente")
		}
		return rec, nil
	}
	commit := "unknown"
	if res := runExec(10*time.Second, nil, nil, "git", "-C", cfg.PlatformDir, "rev-parse", "HEAD"); res.Err == nil {
		if c := strings.TrimSpace(res.Stdout); c != "" {
			commit = c
		}
	}
	rec := &OwnerReceipt{
		Directory:      cfg.PlatformDir,
		Platform:       cfg.ClusterName,
		Context:        cfg.KubeContext,
		InstallationID: newUUIDv4(),
		SourceCommit:   commit,
		CreatedAt:      time.Now().UTC().Format(time.RFC3339),
		State:          "reserved",
	}
	if err := saveOwnerReceiptAtomic(receiptPath, rec); err != nil {
		return nil, err
	}
	return rec, nil
}

// OwnerPublish publie la trace dans la ConfigMap `mca-installation` puis met à jour le reçu local.
func OwnerPublish(cfg *FolderConfig, state string) error {
	rec, err := readOwnerReceiptFile(cfg.ReceiptPath())
	if err != nil || !OwnerMatches(rec, cfg) {
		return errors.New("reçu local absent ou incohérent")
	}
	rec.State = state

	nsYAML := "apiVersion: v1\nkind: Namespace\nmetadata:\n  name: mca-system\n"
	if res := runExec(15*time.Second, nil, strings.NewReader(nsYAML), "kubectl", "--context", cfg.KubeContext, "apply", "-f", "-"); res.Err != nil {
		return fmt.Errorf("création namespace mca-system : %s", strings.TrimSpace(res.Stderr))
	}
	cmObj := corev1.ConfigMap{
		TypeMeta:   metav1.TypeMeta{APIVersion: "v1", Kind: "ConfigMap"},
		ObjectMeta: metav1.ObjectMeta{Name: DefaultInstallCM, Namespace: "mca-system"},
		Data: map[string]string{
			"directory":       rec.Directory,
			"platform":        rec.Platform,
			"context":         rec.Context,
			"installation_id": rec.InstallationID,
			"source_commit":   rec.SourceCommit,
			"created_at":      rec.CreatedAt,
			"state":           rec.State,
		},
	}
	cmJSON, _ := json.Marshal(cmObj)
	if res := runExec(15*time.Second, nil, strings.NewReader(string(cmJSON)), "kubectl", "--context", cfg.KubeContext, "create", "-f", "-"); res.Err != nil {
		return fmt.Errorf("publication ConfigMap %s : %s", DefaultInstallCM, strings.TrimSpace(res.Stderr))
	}
	return saveOwnerReceiptAtomic(cfg.ReceiptPath(), rec)
}

// OwnerAdopt rattache une plateforme existante à ce dossier après confirmation explicite du nom du cluster (C-117).
func OwnerAdopt(cfg *FolderConfig, platform string, stdin io.Reader, stdout, stderr io.Writer) error {
	if os.Getenv("CONFIRM_ADOPT") != cfg.ClusterName {
		_, _ = fmt.Fprintf(stderr, "Adoption refusée : confirmez le nom exact avec CONFIRM_ADOPT=%s.\n", cfg.ClusterName)
		return errors.New("confirmation d'adoption absente ou erronée")
	}
	trace, apiOK := OwnerProbe(cfg)
	started := !apiOK
	if started {
		if res := runExec(30*time.Second, nil, nil, "container", "system", "status"); res.Err != nil {
			_ = runExec(2*time.Minute, nil, nil, "container", "system", "start")
		}
		inventory := runExec(30*time.Second, nil, nil, "kiac", "get", "clusters")
		if inventory.Err != nil {
			return errors.New("adoption impossible : inventaire kiac indisponible")
		}
		found := false
		for _, line := range strings.Split(inventory.Stdout, "\n") {
			if fields := strings.Fields(line); len(fields) > 0 && fields[0] == cfg.ClusterName {
				found = true
				break
			}
		}
		if !found {
			return errors.New("adoption impossible : aucune plateforme de ce nom")
		}
		exe, err := kit.PlatformExecutable()
		if err != nil {
			return err
		}
		args := []string{"platform", "start"}
		if platform != "" {
			args = append(args, "--platform", platform)
		}
		env := []string{"MCA_ADOPT_START=" + cfg.ClusterName, "MCA_PLATFORM_DIR=" + cfg.PlatformDir, "CLUSTER_NAME=" + cfg.ClusterName, "KUBE_CONTEXT=" + cfg.KubeContext}
		rc := runExecStream(30*time.Minute, env, stdin, stdout, stderr, exe, args...)
		trace, apiOK = OwnerProbe(cfg)
		if !apiOK {
			return fmt.Errorf("adoption impossible : API injoignable après le démarrage (code %d)", rc)
		}
	}
	if trace != nil {
		if !OwnerMatches(trace, cfg) {
			ownerError(cfg, stderr, "déjà installée depuis "+trace.Directory)
			if started {
				_, _ = fmt.Fprintln(stderr, "La plateforme reste démarrée : arrêtez-la depuis ce dossier avec la commande platform stop.")
			}
			return errors.New("plateforme déjà possédée par un autre dossier")
		}
		return saveOwnerReceiptAtomic(cfg.ReceiptPath(), trace)
	}
	if _, err := OwnerReserve(cfg); err != nil {
		return err
	}
	return OwnerPublish(cfg, "adopted")
}

func physicalPath(p string) (string, error) {
	dir, err := filepath.EvalSymlinks(filepath.Dir(p))
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, filepath.Base(p)), nil
}
