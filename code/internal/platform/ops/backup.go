package ops

import (
	"archive/zip"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/brainztorm/mca/code/internal/platform/drivers"
	corev1 "k8s.io/api/core/v1"
)

var errDumpMissingSQL = errors.New("aucun export SQL")

var (
	dumpSQLNameRe = regexp.MustCompile(`^[^/]+-db\.sql$`)
	dumpRepoRe    = regexp.MustCompile(`^repos/([^/]+/[^/]+\.git)/`)
)

func dumpUsage() string {
	return `Sauvegarde complète de Forgejo (forgejo dump) vers un fichier zip local (C-121) :
  dump [FICHIER.zip]    défaut : .local/backups/forgejo-dump.zip dans le dossier du projet
  dump -h|--help        affiche cette aide
La sauvegarde contient la base de données, les dépôts, comptes, PR, issues et le registre de paquets.
Forgejo reste en service. La sauvegarde contient des secrets (app.ini) : git l’ignore, ne la partagez pas.
L’ancienne sauvegarde est remplacée une fois la nouvelle rapatriée et vérifiée (archive lisible, export SQL présent).
`
}

func restoreUsage() string {
	return `Restauration de Forgejo par remplacement complet (image dédiée local/mca-restore, C-121) :
  restore [FICHIER.zip] [--oui]    défaut : .local/backups/forgejo-dump.zip ; --oui sans confirmation
  restore -h|--help                affiche cette aide
Un aperçu indique les dépôts et les productions qui vont changer, puis une confirmation est demandée.
Une sauvegarde de sécurité de l’état actuel (forgejo-dump-avant-restauration-AAAAMMJJ-HHMMSS.zip) précède l’arrêt.
Le pod d’aide reconstruit la base depuis l’export SQL, la contrôle et remplace les fichiers. Forgejo redémarre et sa santé est vérifiée.
Si le redémarrage échoue, les données précédentes sont remises automatiquement. Forgejo est indisponible pendant l’opération.
Utilisez une sauvegarde de la même installation (docs/manuals/administrator/backup-restore.md).
`
}

type zipInspectInfo struct {
	SQLName  string
	DumpDate string
	Repos    []string
	Size     int64
}

func inspectDumpZip(zipPath string) (*zipInspectInfo, error) {
	return inspectDumpZipInLocation(zipPath, time.Local)
}

func inspectDumpZipInLocation(zipPath string, location *time.Location) (*zipInspectInfo, error) {
	st, err := os.Stat(zipPath)
	if err != nil || st.IsDir() || st.Size() == 0 {
		return nil, fmt.Errorf("archive vide ou introuvable : %s", zipPath)
	}
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("archive illisible ou incomplète : %s (%w)", zipPath, err)
	}
	defer func() { _ = zr.Close() }()

	info := &zipInspectInfo{Size: st.Size()}
	repoSet := map[string]bool{}
	for _, f := range zr.File {
		if err := verifyDumpEntry(f); err != nil {
			return nil, fmt.Errorf("archive illisible ou incomplète : %s (%s : %w)", zipPath, f.Name, err)
		}
		name := filepath.ToSlash(f.Name)
		if info.SQLName == "" && dumpSQLNameRe.MatchString(name) {
			info.SQLName = name
			if !f.Modified.IsZero() {
				info.DumpDate = dumpEntryTime(f, location).Format("02/01/2006 à 15:04")
			} else {
				info.DumpDate = st.ModTime().Format("02/01/2006 à 15:04")
			}
		}
		if m := dumpRepoRe.FindStringSubmatch(name); m != nil {
			repoSet[m[1]] = true
		}
	}
	if info.SQLName == "" {
		return nil, fmt.Errorf("%w dans %s : sauvegarde inutilisable", errDumpMissingSQL, zipPath)
	}
	for r := range repoSet {
		info.Repos = append(info.Repos, r)
	}
	sort.Strings(info.Repos)
	return info, nil
}

// unzip -l affiche les dates Unix dans le fuseau local, les dates DOS en heure murale.
func dumpEntryTime(file *zip.File, location *time.Location) time.Time {
	for extra := file.Extra; len(extra) >= 4; {
		tag := binary.LittleEndian.Uint16(extra)
		size := int(binary.LittleEndian.Uint16(extra[2:]))
		if size > len(extra)-4 {
			break
		}
		field := extra[4 : 4+size]
		switch tag {
		case 0x5455: // extended timestamp, drapeau de présence du mtime
			if len(field) >= 5 && field[0]&1 != 0 {
				return time.Unix(int64(int32(binary.LittleEndian.Uint32(field[1:]))), 0).In(location)
			}
		case 0x5855: // Info-ZIP Unix, atime suivi du mtime
			if len(field) >= 8 {
				return time.Unix(int64(int32(binary.LittleEndian.Uint32(field[4:]))), 0).In(location)
			}
		}
		extra = extra[4+size:]
	}
	return file.Modified
}

func verifyDumpEntry(file *zip.File) error {
	reader, err := file.Open()
	if err != nil {
		return err
	}
	_, readErr := io.Copy(io.Discard, reader)
	return errors.Join(readErr, reader.Close())
}

func (c commands) findForgejoPod(ctxName, ns string) string {
	res := c.kubectl(ctxName, 15*time.Second, "-n", ns, "get", "pods",
		"-l", "app.kubernetes.io/instance=forgejo",
		"--field-selector=status.phase=Running",
		"-o", "jsonpath={.items[0].metadata.name}")
	if res.Err != nil {
		return ""
	}
	return strings.TrimSpace(res.Stdout)
}

func (c commands) ensurePlatformForBackup(reason string, assured bool, script string, stdin io.Reader, stdout, stderr io.Writer) int {
	if assured {
		return 0
	}
	if script != "" {
		return c.stream(10*time.Minute, nil, stdin, stdout, stderr, script, "ensure-started", reason)
	}
	return RunPlatform([]string{"ensure-started", reason}, stdin, stdout, stderr)
}

// RunDump porte `mca-platform dump` (C-121).
func RunDump(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return (operation{}).dump(ProjectRoot(), os.Getenv("MCA_PLATEFORME_ASSUREE") == "1", strings.TrimSpace(os.Getenv("MCA_PLATEFORME_SCRIPT")), args, stdin, stdout, stderr)
}

func (c operation) dump(root string, assured bool, script string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	cfg, err := c.loadFolder(root)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	ns := c.envValue(cfg.PlatformDir, "FORGEJO_NAMESPACE", DefaultForgejoNS)

	localDump := ""
	if len(args) > 0 {
		a := args[0]
		switch {
		case a == "-h" || a == "--help":
			_, _ = fmt.Fprint(stdout, dumpUsage())
			return 0
		case strings.HasPrefix(a, "-"):
			_, _ = fmt.Fprintf(stderr, "❌ option inconnue : %s (mca-platform dump --help)\n", a)
			return 1
		default:
			localDump = a
		}
	}
	defaultDestination := localDump == ""
	if defaultDestination {
		localDump = filepath.Join(cfg.PlatformDir, ".local", "backups", "forgejo-dump.zip")
	} else if !filepath.IsAbs(localDump) {
		if wd, err := os.Getwd(); err == nil {
			localDump = filepath.Join(wd, localDump)
		}
	}
	partial := localDump + ".partiel"

	if rc := c.ensurePlatformForBackup("sauvegarde de Forgejo", assured, script, stdin, stdout, stderr); rc != 0 {
		if rc == 2 {
			return 2
		}
		_, _ = fmt.Fprintln(stderr, "❌ démarrage impossible : la sauvegarde n'a pas été lancée.")
		return 1
	}
	if _, rc := c.ownerCheck(cfg, "mutate", stderr); rc != 0 {
		return rc
	}

	if defaultDestination {
		if err := os.MkdirAll(filepath.Dir(localDump), 0o755); err != nil {
			_, _ = fmt.Fprintf(stderr, "❌ dossier cible impossible : %v\n", err)
			return 1
		}
	}

	_, _ = fmt.Fprintln(stdout, "🔍 Recherche du pod Forgejo...")
	pod := c.findForgejoPod(cfg.KubeContext, ns)
	if pod == "" {
		_, _ = fmt.Fprintf(stderr, "❌ aucun pod Forgejo en service (namespace %s, contexte %s).\n", ns, cfg.KubeContext)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "📦 Pod : %s\n", pod)

	_, _ = fmt.Fprintln(stdout, "🚀 Génération du dump...")
	dumpRes := c.kubectl(cfg.KubeContext, 10*time.Minute, "exec", "-n", ns, "-c", "forgejo", pod, "--",
		"forgejo", "dump", "-c", "/data/gitea/conf/app.ini", "-f", "/tmp/forgejo-dump.zip")
	if dumpRes.Err != nil {
		if msg := strings.TrimSpace(dumpRes.Stdout + "\n" + dumpRes.Stderr); msg != "" {
			_, _ = fmt.Fprintln(stderr, msg)
		}
		_, _ = fmt.Fprintln(stderr, "❌ forgejo dump en échec (journal ci-dessus) : l'ancienne sauvegarde, s'il y en a une, est intacte.")
		return 1
	}

	_, _ = fmt.Fprintln(stdout, "📥 Rapatriement de l'archive...")
	_ = os.Remove(partial)
	cpRes := c.kubectl(cfg.KubeContext, 10*time.Minute, "cp", "-n", ns, "-c", "forgejo",
		pod+":/tmp/forgejo-dump.zip", partial)
	_ = c.kubectl(cfg.KubeContext, 30*time.Second, "exec", "-n", ns, "-c", "forgejo", pod, "--",
		"rm", "-f", "/tmp/forgejo-dump.zip")
	if cpRes.Err != nil {
		_ = os.Remove(partial)
		_, _ = fmt.Fprintf(stderr, "❌ rapatriement de l'archive en échec : %s (l'ancienne sauvegarde, s'il y en a une, est intacte.)\n", strings.TrimSpace(cpRes.Stderr))
		return 1
	}

	_, _ = fmt.Fprintln(stdout, "🔎 Vérification de l'archive...")
	info, err := inspectDumpZip(partial)
	if err != nil {
		if errors.Is(err, errDumpMissingSQL) {
			_, _ = fmt.Fprintf(stderr, "❌ aucun export SQL dans %s : sauvegarde inutilisable (l'ancienne est intacte).\n", partial)
		} else {
			_, _ = fmt.Fprintf(stderr, "❌ %v (l'ancienne sauvegarde, s'il y en a une, est intacte).\n", err)
		}
		return 1
	}
	if err := os.MkdirAll(filepath.Dir(localDump), 0o755); err != nil {
		_, _ = fmt.Fprintf(stderr, "❌ dossier cible impossible : %v\n", err)
		return 1
	}
	if err := os.Rename(partial, localDump); err != nil {
		_, _ = fmt.Fprintf(stderr, "❌ remplacement de la sauvegarde impossible : %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "✅ Sauvegarde terminée : %s (%s, %d dépôts)\n", localDump, c.humanDiskUsage(localDump, info.Size), len(info.Repos))
	return 0
}

const restorePodBinaryPath = "/usr/local/bin/mca-restore"

func qualifyRestoreImageRef(ref string) string {
	ref = strings.TrimSpace(ref)
	if strings.HasPrefix(ref, "local/") {
		return "docker.io/" + ref
	}
	return ref
}

// resolveRestoreHelperImage choisit l'image Go dédiée `local/mca-restore`,
// strictement découplée de l'image du contrôleur (C-121), et la qualifie
// systématiquement (`local/...` → `docker.io/local/...`) quelle que soit sa source.
// Priorité : RESTORE_HELPER_IMAGE, puis LOCALIMAGE\trestore-go, puis LOCALIMAGE\trestore
// dans .local/offline-images/versions.lock, puis restore-image.ref, et enfin DefaultRestoreImage.
func (c operation) resolveRestoreHelperImage(root string) string {
	return qualifyRestoreImageRef(c.selectRestoreHelperImage(root))
}

func (c operation) selectRestoreHelperImage(root string) string {
	if v := strings.TrimSpace(c.getenv("RESTORE_HELPER_IMAGE")); v != "" {
		return v
	}
	lockPath := filepath.Join(root, ".local", "offline-images", "versions.lock")
	if raw, err := os.ReadFile(lockPath); err == nil {
		var restoreGoRef, restoreRef string
		for _, line := range strings.Split(string(raw), "\n") {
			cols := strings.Split(strings.TrimRight(line, "\r"), "\t")
			if len(cols) != 3 || cols[0] != "LOCALIMAGE" {
				continue
			}
			ref := strings.TrimSpace(cols[2])
			if ref == "" {
				continue
			}
			switch cols[1] {
			case "restore-go":
				if restoreGoRef == "" {
					restoreGoRef = ref
				}
			case "restore":
				if restoreRef == "" {
					restoreRef = ref
				}
			}
		}
		if restoreGoRef != "" {
			return restoreGoRef
		}
		if restoreRef != "" {
			return restoreRef
		}
	}
	if raw, err := os.ReadFile(filepath.Join(root, ".local", "bin", "mca-go", "restore-image.ref")); err == nil {
		if ref := strings.TrimSpace(string(raw)); ref != "" {
			return ref
		}
	}
	return DefaultRestoreImage
}

func restoreNodeEligible(node corev1.Node) bool {
	if node.Spec.Unschedulable || node.DeletionTimestamp != nil {
		return false
	}
	for _, taint := range node.Spec.Taints {
		if taint.Effect == corev1.TaintEffectNoSchedule || taint.Effect == corev1.TaintEffectNoExecute {
			return false
		}
	}
	for _, condition := range node.Status.Conditions {
		if condition.Type == corev1.NodeReady {
			return condition.Status == corev1.ConditionTrue
		}
	}
	return false
}

func expectedContainerdImageRef(image string) string {
	want := qualifyRestoreImageRef(image)
	if want == "" {
		return ""
	}
	if !strings.ContainsAny(want[strings.LastIndexByte(want, '/')+1:], ":@") {
		want += ":latest"
	}
	return want
}

func hasRestoreImage(names []string, image string) bool {
	want := expectedContainerdImageRef(image)
	if want == "" {
		return false
	}
	for _, name := range names {
		if strings.TrimSpace(name) == want {
			return true
		}
	}
	return false
}

func restoreNodeReportsImage(node corev1.Node, image string) bool {
	for _, entry := range node.Status.Images {
		if hasRestoreImage(entry.Names, image) {
			return true
		}
	}
	return false
}

func (c operation) kiacRestoreImagePresent(node, image string) (bool, error) {
	res := c.capture(context.Background(), 20*time.Second, nil, nil, "container", "exec", node, "ctr", "-a", "/run/k3s/containerd/containerd.sock", "-n", "k8s.io", "images", "ls", "-q")
	if res.Err != nil {
		return false, fmt.Errorf("vérification de l'image %s sur le nœud %s impossible : %w (%s)", image, node, res.Err, strings.TrimSpace(res.Stderr))
	}
	return hasRestoreImage(strings.Fields(res.Stdout), image), nil
}

// ensureRestoreHelperImageLoaded confirme l'image sur chaque nœud où le pod d'aide peut être planifié.
func (c operation) ensureRestoreHelperImageLoaded(cfg *FolderConfig, helperImg string) error {
	helperImg = qualifyRestoreImageRef(helperImg)
	nodesRes := c.kubectl(cfg.KubeContext, 15*time.Second, "get", "nodes", "-o", "json")
	if nodesRes.Err != nil {
		return fmt.Errorf("liste des nœuds illisible : %w (%s)", nodesRes.Err, strings.TrimSpace(nodesRes.Stderr))
	}
	var nodes corev1.NodeList
	if err := json.Unmarshal([]byte(nodesRes.Stdout), &nodes); err != nil {
		return fmt.Errorf("liste des nœuds illisible : %w", err)
	}
	var eligibleNodes []string
	var missing []string
	for _, node := range nodes.Items {
		if !restoreNodeEligible(node) {
			continue
		}
		eligibleNodes = append(eligibleNodes, node.Name)
		if !restoreNodeReportsImage(node, helperImg) {
			missing = append(missing, node.Name)
		}
	}
	if len(eligibleNodes) == 0 {
		return errors.New("aucun nœud éligible pour le pod d'aide")
	}
	if c.defaultPlatform() == drivers.PlatformLinuxK3s {
		if len(missing) == 0 {
			return nil
		}
		// Le runtime local ne prouve rien sur un nœud distant, même unique dans le kubeconfig.
		machineID, err := os.ReadFile("/etc/machine-id")
		localID := strings.TrimSpace(string(machineID))
		if len(nodes.Items) == 1 && err == nil && localID != "" && localID == nodes.Items[0].Status.NodeInfo.MachineID {
			res := c.capture(context.Background(), 20*time.Second, nil, nil, "k3s", "ctr", "-n", "k8s.io", "images", "ls", "-q")
			if res.Err == nil && hasRestoreImage(strings.Fields(res.Stdout), helperImg) {
				return nil
			}
		}
		return fmt.Errorf("image %s non confirmée sur les nœuds k3s : %s", helperImg, strings.Join(missing, ", "))
	}

	// Sur kiac, l'inventaire Node.status.images peut être périmé ou incomplet :
	// vérifier le runtime containerd de chaque nœud éligible avant tout arrêt de Forgejo.
	loadNodes := make([]string, 0, len(eligibleNodes))
	for _, node := range eligibleNodes {
		present, err := c.kiacRestoreImagePresent(node, helperImg)
		if err != nil {
			return err
		}
		if !present {
			loadNodes = append(loadNodes, node)
		}
	}
	if len(loadNodes) == 0 {
		return nil
	}
	if strings.HasPrefix(helperImg, "docker.io/local/") {
		shortRef := strings.TrimPrefix(helperImg, "docker.io/")
		_ = c.capture(context.Background(), 15*time.Second, nil, nil, "container", "image", "tag", shortRef, helperImg)
	}
	if res := c.capture(context.Background(), 3*time.Minute, nil, nil, "kiac", "load", "image", "--name", cfg.ClusterName, helperImg); res.Err != nil {
		return fmt.Errorf("chargement de l'image %s dans %s (nœuds : %s) : %w (%s)", helperImg, cfg.ClusterName, strings.Join(loadNodes, ", "), res.Err, strings.TrimSpace(res.Stderr))
	}
	for _, node := range loadNodes {
		present, err := c.kiacRestoreImagePresent(node, helperImg)
		if err != nil {
			return err
		}
		if !present {
			return fmt.Errorf("image %s absente du nœud %s après chargement", helperImg, node)
		}
	}
	return nil
}

func buildRestoreHelperExecArgs(ns, helperName, reposRoot, action string, extra ...string) []string {
	cmdArgs := make([]string, 0, 12+len(extra))
	cmdArgs = append(cmdArgs, "-n", ns, "exec", "-c", "aide", helperName, "--", restorePodBinaryPath, action)
	cmdArgs = append(cmdArgs, extra...)
	cmdArgs = append(cmdArgs, "--data", "/data", "--repos", reposRoot)
	return cmdArgs
}

func buildRestoreHelperPodYAML(ns, helperName, image, pvcName, helperUID string) string {
	return fmt.Sprintf(`apiVersion: v1
kind: Pod
metadata:
  name: %s
  namespace: %s
  labels:
    app.kubernetes.io/name: %s
spec:
  restartPolicy: Never
  securityContext:
    runAsUser: %s
    runAsGroup: %s
    fsGroup: %s
    runAsNonRoot: true
    seccompProfile:
      type: RuntimeDefault
  containers:
    - name: aide
      image: %s
      imagePullPolicy: IfNotPresent
      command: ["sleep", "3600"]
      securityContext:
        allowPrivilegeEscalation: false
        capabilities:
          drop: ["ALL"]
      volumeMounts:
        - name: data
          mountPath: /data
  volumes:
    - name: data
      persistentVolumeClaim:
        claimName: %s
`, helperName, ns, helperName, helperUID, helperUID, helperUID, image, pvcName)
}

// RunRestore porte `mca-platform restore` en utilisant l'image dédiée `local/mca-restore` (C-121).
func RunRestore(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return (operation{}).restore(args, stdin, stdout, stderr)
}

func (c operation) restore(args []string, stdin io.Reader, stdout, stderr io.Writer) (rc int) {
	cfg, err := c.loadFolder(c.projectRoot())
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	ns := c.envValue(cfg.PlatformDir, "FORGEJO_NAMESPACE", DefaultForgejoNS)
	helperName := "forgejo-restauration"
	helperUID := c.envValue(cfg.PlatformDir, "RESTORE_HELPER_UID", "1000")
	readyTimeout := c.envValue(cfg.PlatformDir, "RESTORE_READY_TIMEOUT", "300s")

	dumpPath := ""
	yes := false
	for _, a := range args {
		switch {
		case a == "--oui":
			yes = true
		case a == "-h" || a == "--help":
			_, _ = fmt.Fprint(stdout, restoreUsage())
			return 0
		case strings.HasPrefix(a, "-"):
			_, _ = fmt.Fprintf(stderr, "❌ option inconnue : %s (mca-platform restore --help)\n", a)
			return 1
		default:
			if dumpPath != "" {
				_, _ = fmt.Fprintln(stderr, "❌ un seul fichier de sauvegarde à la fois")
				return 1
			}
			dumpPath = a
		}
	}
	if dumpPath == "" {
		dumpPath = filepath.Join(cfg.PlatformDir, ".local", "backups", "forgejo-dump.zip")
	} else if !filepath.IsAbs(dumpPath) {
		if wd, err := os.Getwd(); err == nil {
			dumpPath = filepath.Join(wd, dumpPath)
		}
	}

	// 1. Validation locale avant de toucher au cluster.
	_, _ = fmt.Fprintln(stdout, "\n=== 1. Sauvegarde à restaurer ===")
	info, err := inspectDumpZip(dumpPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "❌ %v : rien n'a été modifié.\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "✔ %s : sauvegarde du %s, %d dépôts, %d octets\n", dumpPath, info.DumpDate, len(info.Repos), info.Size)

	if _, rc := c.ownerCheck(cfg, "start", stderr); rc != 0 {
		return rc
	}
	if rc := c.ensurePlatformForBackup("restauration de Forgejo", c.getenv("MCA_PLATEFORME_ASSUREE") == "1", strings.TrimSpace(c.getenv("MCA_PLATEFORME_SCRIPT")), stdin, stdout, stderr); rc != 0 {
		if rc == 2 {
			return 2
		}
		_, _ = fmt.Fprintln(stderr, "❌ démarrage impossible : la restauration n'a pas été lancée.")
		return 1
	}

	// 2. Aperçu
	_, _ = fmt.Fprintln(stdout, "\n=== 2. Ce que la restauration va changer ===")
	pod := c.findForgejoPod(cfg.KubeContext, ns)
	if pod == "" {
		_, _ = fmt.Fprintf(stderr, "❌ Forgejo ne tourne pas (namespace %s, contexte %s) : rien n'a été modifié.\n", ns, cfg.KubeContext)
		return 1
	}
	reposRoot := strings.TrimSpace(c.kubectl(cfg.KubeContext, 15*time.Second, "-n", ns, "exec", "-c", "forgejo", pod, "--",
		"sed", "-n", `s/^ROOT *= *//p`, "/data/gitea/conf/app.ini").Stdout)
	if reposRoot == "" {
		reposRoot = "/data/git/gitea-repositories"
	} else if idx := strings.IndexByte(reposRoot, '\n'); idx >= 0 {
		reposRoot = strings.TrimSpace(reposRoot[:idx])
	}

	curRepos := c.listRemoteRepos(cfg.KubeContext, ns, pod, reposRoot)
	gone, back := diffSortedStrings(curRepos, info.Repos)
	for _, r := range gone {
		_, _ = fmt.Fprintf(stdout, "  dépôt SUPPRIMÉ (créé après la sauvegarde) : %s\n", r)
	}
	for _, r := range back {
		_, _ = fmt.Fprintf(stdout, "  dépôt RECRÉÉ (supprimé depuis la sauvegarde) : %s\n", r)
	}
	if len(gone) == 0 && len(back) == 0 {
		_, _ = fmt.Fprintf(stdout, "  dépôts : mêmes dépôts ; leur contenu, les PR, issues, comptes et paquets reviennent à l'état du %s\n", info.DumpDate)
	}
	repo := c.envValue(cfg.PlatformDir, "GITOPS_REPO", "ci-admin/apps-gitops")
	changes, err := c.restoreProductionPreview(dumpPath, repo, cfg.KubeContext, ns, pod, reposRoot, stdout)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "❌ aperçu de production impossible : %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintln(stdout, "  Forgejo sera INDISPONIBLE pendant la restauration (quelques minutes) ; une sauvegarde de sécurité de l'état actuel est prise avant.")

	if !yes {
		ans, hasTTY := readConfirmation(stdin, stdout, fmt.Sprintf("\nTapez RESTAURER pour remplacer Forgejo par la sauvegarde du %s : ", info.DumpDate))
		if !hasTTY {
			_, _ = fmt.Fprintln(stderr, "❌ confirmation requise : relancez avec --oui (aucune question possible sans terminal) ; rien n'a été modifié.")
			return 1
		}
		if ans != "RESTAURER" {
			_, _ = fmt.Fprintln(stderr, "❌ abandon : rien n'a été modifié.")
			return 1
		}
	}

	// 3. Sauvegarde de sécurité de l'état actuel
	_, _ = fmt.Fprintln(stdout, "\n=== 3. Sauvegarde de sécurité de l'état actuel ===")
	safetyPath := filepath.Join(cfg.PlatformDir, ".local", "backups",
		fmt.Sprintf("forgejo-dump-avant-restauration-%s.zip", time.Now().Format("20060102-150405")))
	if err := os.MkdirAll(filepath.Dir(safetyPath), 0755); err != nil {
		_, _ = fmt.Fprintf(stderr, "❌ dossier de sauvegarde de sécurité : %v\n", err)
		return 1
	}
	dumpRC := c.dump(cfg.PlatformDir, true, "", []string{safetyPath}, stdin, stdout, stderr)
	if dumpRC != 0 {
		_, _ = fmt.Fprintln(stderr, "❌ sauvegarde de sécurité impossible : restauration abandonnée, rien n'a été modifié.")
		return 1
	}

	// 4. Arrêt de Forgejo et remplacement via pod d'aide Go dédié (`local/mca-restore`, C-121)
	pvc := strings.TrimSpace(c.kubectl(cfg.KubeContext, 15*time.Second, "-n", ns, "get", "deploy", "forgejo",
		"-o", `jsonpath={.spec.template.spec.volumes[?(@.persistentVolumeClaim)].persistentVolumeClaim.claimName}`).Stdout)
	if pvc == "" {
		_, _ = fmt.Fprintln(stderr, "❌ volume de Forgejo introuvable : rien n'a été modifié.")
		return 1
	}
	helperImg := c.resolveRestoreHelperImage(cfg.PlatformDir)
	if err := c.ensureRestoreHelperImageLoaded(cfg, helperImg); err != nil {
		_, _ = fmt.Fprintf(stderr, "❌ image du pod d'aide : %v ; aucune donnée de Forgejo modifiée.\n", err)
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	stage := "arret"
	defer func() {
		if ctx.Err() != nil {
			rc = 1
		}
		if rc != 0 && stage != "" {
			_, _ = fmt.Fprintf(stderr, "\n⚠ Restauration interrompue (étape : %s). État et reprise :\n", stage)
			_, _ = fmt.Fprintf(stderr, "  - sauvegarde de sécurité de l'état d'avant : %s\n", safetyPath)
			_, _ = fmt.Fprintf(stderr, "  - pod d'aide éventuel : kubectl --context %s -n %s delete pod %s\n", cfg.KubeContext, ns, helperName)
			_, _ = fmt.Fprintf(stderr, "  - redémarrer Forgejo : kubectl --context %s -n %s scale deploy/forgejo --replicas=1\n", cfg.KubeContext, ns)
		}
	}()
	kc := func(timeout time.Duration, args ...string) cmdRes {
		return c.capture(ctx, timeout, nil, nil, "kubectl", append([]string{"--context", cfg.KubeContext}, args...)...)
	}
	helperStop := func() error {
		if res := kc(1*time.Minute, "-n", ns, "delete", "pod", helperName, "--ignore-not-found", "--wait=true"); res.Err != nil {
			return fmt.Errorf("arrêt du pod d'aide non confirmé : %w (%s)", res.Err, strings.TrimSpace(res.Stderr))
		}
		return nil
	}
	helperStart := func() error {
		if err := helperStop(); err != nil {
			return err
		}
		podYAML := buildRestoreHelperPodYAML(ns, helperName, helperImg, pvc, helperUID)
		if res := c.capture(ctx, 30*time.Second, nil, strings.NewReader(podYAML), "kubectl", "--context", cfg.KubeContext, "apply", "-f", "-"); res.Err != nil {
			return fmt.Errorf("création pod d'aide (%s) : %s", helperImg, strings.TrimSpace(res.Stderr))
		}
		if res := kc(3*time.Minute, "-n", ns, "wait", "--for=condition=Ready", "pod/"+helperName, "--timeout=180s"); res.Err != nil {
			return fmt.Errorf("pod d'aide non prêt : %s", strings.TrimSpace(res.Stderr))
		}
		return nil
	}
	helperRun := func(action string, extra ...string) cmdRes {
		return kc(10*time.Minute, buildRestoreHelperExecArgs(ns, helperName, reposRoot, action, extra...)...)
	}
	forgejoStop := func() (scaled bool, err error) {
		if res := kc(30*time.Second, "-n", ns, "scale", "deploy/forgejo", "--replicas=0"); res.Err != nil {
			return false, fmt.Errorf("mise à zéro des réplicas de Forgejo : %w (%s)", res.Err, strings.TrimSpace(res.Stderr))
		}
		const selector = "app.kubernetes.io/instance=forgejo"
		if res := kc(3*time.Minute, "-n", ns, "wait", "--for=delete", "pod", "-l", selector, "--timeout=180s"); res.Err != nil {
			return true, fmt.Errorf("attente de la suppression des pods Forgejo : %w (%s)", res.Err, strings.TrimSpace(res.Stderr))
		}
		pods := kc(15*time.Second, "-n", ns, "get", "pods", "-l", selector, "-o", "name")
		if pods.Err != nil {
			return true, fmt.Errorf("vérification de l'absence des pods Forgejo : %w (%s)", pods.Err, strings.TrimSpace(pods.Stderr))
		}
		if remaining := strings.TrimSpace(pods.Stdout); remaining != "" {
			return true, fmt.Errorf("pods Forgejo encore présents : %s", remaining)
		}
		return true, nil
	}
	forgejoStart := func() bool {
		if res := kc(30*time.Second, "-n", ns, "scale", "deploy/forgejo", "--replicas=1"); res.Err != nil {
			return false
		}
		if res := kc(5*time.Minute, "-n", ns, "rollout", "status", "deploy/forgejo", "--timeout="+readyTimeout); res.Err != nil {
			return false
		}
		sleepDur := 2 * time.Second
		if c.getenv("PLATEFORME_PAS_SECONDES") == "0" {
			sleepDur = 0
		}
		maxChecks := 30
		if c.getenv("PLATEFORME_PAS_SECONDES") == "0" {
			maxChecks = 3
		}
		for i := 0; i < maxChecks; i++ {
			p := c.findForgejoPod(cfg.KubeContext, ns)
			if p != "" {
				hRes := kc(10*time.Second, "-n", ns, "exec", "-c", "forgejo", p, "--",
					"wget", "-q", "-O-", "http://127.0.0.1:3000/api/healthz")
				if hRes.Err == nil && strings.Contains(hRes.Stdout, `"pass"`) {
					return true
				}
			}
			if sleepDur > 0 {
				select {
				case <-ctx.Done():
					return false
				case <-time.After(sleepDur):
				}
			}
		}
		return false
	}

	_, _ = fmt.Fprintln(stdout, "\n=== 4. Arrêt de Forgejo et remplacement des données ===")
	t0 := time.Now()
	if scaled, err := forgejoStop(); err != nil {
		_, _ = fmt.Fprintf(stderr, "❌ arrêt de Forgejo non confirmé : %v ; aucune donnée de Forgejo modifiée.\n", err)
		if scaled {
			if forgejoStart() {
				_, _ = fmt.Fprintln(stderr, "✔ Forgejo est relancé.")
			} else {
				_, _ = fmt.Fprintf(stderr, "❌ Forgejo ne redémarre pas ; sauvegarde de sécurité : %s\n", safetyPath)
			}
		}
		return 1
	}
	_, _ = fmt.Fprintln(stdout, "✔ Forgejo arrêté")

	recoverBeforeReplacement := func(cause error) int {
		_, _ = fmt.Fprintf(stderr, "❌ %v\n", cause)
		if err := helperStop(); err != nil {
			_, _ = fmt.Fprintf(stderr, "❌ %v ; sauvegarde de sécurité : %s\n", err, safetyPath)
		} else if !forgejoStart() {
			_, _ = fmt.Fprintf(stderr, "❌ Forgejo ne redémarre pas ; sauvegarde de sécurité : %s\n", safetyPath)
		}
		return 1
	}
	if err := helperStart(); err != nil {
		return recoverBeforeReplacement(err)
	}
	if cpRes := kc(5*time.Minute, "-n", ns, "cp", "-c", "aide",
		dumpPath, helperName+":/tmp/mca-restauration.zip"); cpRes.Err != nil {
		return recoverBeforeReplacement(fmt.Errorf("copie de l'archive dans le pod d'aide impossible : %w (%s)", cpRes.Err, strings.TrimSpace(cpRes.Stderr)))
	}

	stage = "echange"
	prepRes := helperRun("preparer", "--zip", "/tmp/mca-restauration.zip")
	stopErr := helperStop()
	if stopErr != nil {
		_, _ = fmt.Fprintf(stderr, "❌ %v ; sauvegarde de sécurité : %s\n", stopErr, safetyPath)
		return 1
	}
	if prepRes.Err != nil {
		if msg := strings.TrimSpace(prepRes.Stderr); msg != "" {
			_, _ = fmt.Fprintln(stderr, msg)
		}
		if !forgejoStart() {
			_, _ = fmt.Fprintf(stderr, "❌ sauvegarde refusée ET Forgejo ne redémarre pas : voir kubectl --context %s -n %s get pods\n", cfg.KubeContext, ns)
			return 1
		}
		stage = ""
		_, _ = fmt.Fprintln(stderr, "❌ sauvegarde refusée (message ci-dessus) : les données de Forgejo n'ont PAS été modifiées, Forgejo est relancé.")
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "✔ Données remplacées : %s\n", strings.TrimSpace(prepRes.Stdout))

	// 5. Redémarrage et vérification avec retour arrière automatique si Forgejo ne redémarre pas sain
	_, _ = fmt.Fprintln(stdout, "\n=== 5. Redémarrage de Forgejo sur la sauvegarde ===")
	stage = "redemarrage"
	if !forgejoStart() {
		if ctx.Err() != nil {
			return 1
		}
		_, _ = fmt.Fprintln(stderr, "⚠ Forgejo ne redémarre pas sain sur la sauvegarde : remise des données d'avant…")
		rollbackFailure := func(cause error) int {
			_, _ = fmt.Fprintf(stderr, "❌ retour arrière non confirmé : %v ; sauvegarde de sécurité : %s\n", cause, safetyPath)
			return 1
		}
		if err := c.ensureRestoreHelperImageLoaded(cfg, helperImg); err != nil {
			return rollbackFailure(err)
		}
		if _, err := forgejoStop(); err != nil {
			return rollbackFailure(err)
		}
		if err := helperStart(); err != nil {
			return rollbackFailure(errors.Join(err, helperStop()))
		}
		undoRes := helperRun("annuler")
		stopErr := helperStop()
		if undoRes.Err != nil {
			return rollbackFailure(errors.Join(fmt.Errorf("remise des données d'avant : %w (%s)", undoRes.Err, strings.TrimSpace(undoRes.Stderr)), stopErr))
		}
		if stopErr != nil {
			return rollbackFailure(stopErr)
		}
		if !forgejoStart() {
			_, _ = fmt.Fprintf(stderr, "❌ retour arrière fait mais Forgejo ne redémarre pas : voir kubectl --context %s -n %s get pods ; sauvegarde de sécurité : %s\n", cfg.KubeContext, ns, safetyPath)
			return 1
		}
		stage = ""
		_, _ = fmt.Fprintf(stderr, "❌ restauration ANNULÉE : Forgejo est revenu à l'état d'avant (journal : kubectl --context %s -n %s logs deploy/forgejo).\n", cfg.KubeContext, ns)
		return 1
	}

	pod = c.findForgejoPod(cfg.KubeContext, ns)
	if hRes := kc(1*time.Minute, "-n", ns, "exec", "-c", "forgejo", pod, "--",
		"forgejo", "admin", "regenerate", "hooks", "-c", "/data/gitea/conf/app.ini"); hRes.Err != nil {
		_, _ = fmt.Fprintf(stderr, "⚠ régénération des crochets git impossible : kubectl --context %s -n %s exec deploy/forgejo -- forgejo admin regenerate hooks -c /data/gitea/conf/app.ini\n", cfg.KubeContext, ns)
	}
	afterRepos := c.listRemoteRepos(cfg.KubeContext, ns, pod, reposRoot)
	if ctx.Err() != nil {
		return 1
	}
	if !equalStringSlices(afterRepos, info.Repos) {
		_, _ = fmt.Fprintln(stderr, "⚠ les dépôts présents ne correspondent pas à la sauvegarde ; les données d'avant restent dans /data/.mca-restauration-precedente")
		stage = ""
		_, _ = fmt.Fprintln(stderr, "❌ vérification en échec : comparez les dépôts présents et la sauvegarde.")
		return 1
	}
	if res := kc(30*time.Second, "-n", ns, "exec", "-c", "forgejo", pod, "--",
		"rm", "-rf", "/data/.mca-restauration-precedente"); res.Err != nil {
		_, _ = fmt.Fprintf(stderr, "❌ nettoyage des données précédentes : %v\n", res.Err)
		return 1
	}
	stage = ""

	_, _ = fmt.Fprintf(stdout, "✔ Forgejo sain sur la sauvegarde du %s (%d dépôts) ; indisponibilité : %d s\n",
		info.DumpDate, len(afterRepos), int(time.Since(t0).Seconds()))
	if len(changes) > 0 {
		_, _ = fmt.Fprintln(stdout, "Productions qui vont revenir à la version de la sauvegarde :")
		_, _ = fmt.Fprintln(stdout, strings.Join(changes, "\n"))
	}
	_, _ = fmt.Fprintf(stdout, "\n✅ Restauration terminée. Sauvegarde de sécurité de l'état d'avant : %s\n", safetyPath)
	_, _ = fmt.Fprintln(stdout, "   À faire maintenant : mca-platform day0 --verify")
	return 0
}

func (c operation) listRemoteRepos(ctxName, ns, pod, reposRoot string) []string {
	res := c.kubectl(ctxName, 30*time.Second, "-n", ns, "exec", "-c", "forgejo", pod, "--",
		"find", reposRoot, "-mindepth", "2", "-maxdepth", "2", "-name", "*.git")
	if res.Err != nil {
		return nil
	}
	prefix := strings.TrimRight(reposRoot, "/") + "/"
	seen := map[string]bool{}
	var out []string
	for _, line := range strings.Split(res.Stdout, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		rel := strings.TrimPrefix(line, prefix)
		if !seen[rel] {
			seen[rel] = true
			out = append(out, rel)
		}
	}
	sort.Strings(out)
	return out
}

func diffSortedStrings(current, backup []string) (gone, back []string) {
	curMap := map[string]bool{}
	bakMap := map[string]bool{}
	for _, s := range current {
		curMap[s] = true
	}
	for _, s := range backup {
		bakMap[s] = true
	}
	for _, s := range current {
		if !bakMap[s] {
			gone = append(gone, s)
		}
	}
	for _, s := range backup {
		if !curMap[s] {
			back = append(back, s)
		}
	}
	sort.Strings(gone)
	sort.Strings(back)
	return gone, back
}

func equalStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (c operation) humanDiskUsage(path string, fallbackBytes int64) string {
	res := c.capture(context.Background(), 5*time.Second, nil, nil, "du", "-h", path)
	if res.Err == nil {
		line := strings.TrimSpace(res.Stdout)
		if idx := strings.IndexAny(line, " \t"); idx > 0 {
			return strings.TrimSpace(line[:idx])
		}
	}
	if fallbackBytes < 1024 {
		return "4.0K"
	}
	return fmt.Sprintf("%dK", (fallbackBytes+1023)/1024)
}
