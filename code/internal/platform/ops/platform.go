package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/platform/day0"
	"github.com/brainztorm/mca/code/internal/platform/drivers"
	"github.com/brainztorm/mca/code/internal/tools/diagnostichelper"
	"golang.org/x/term"
)

type serviceSpec struct {
	Namespace string
	Kind      string
	Name      string
}

// servicesStopOrder suit l'ordre exact d'arrêt de `mca-platform platform` (le démarrage le parcourt à l'envers).
var servicesStopOrder = []serviceSpec{
	{"mca-system", "deploy", "mca-controller"},
	{"mca-ci", "sts", "woodpecker-mca-agent"},
	{"woodpecker", "sts", "woodpecker-server"},
	{"sonarqube", "sts", "sonarqube-sonarqube"},
	{"sonarqube", "sts", "sonarqube-postgresql"},
	{"forgejo", "deploy", "forgejo"},
}

var argoAppsToSuspend = []string{
	"sonarqube-app",
	"sonarqube-resources",
	"woodpecker-app",
	"woodpecker-mca-agent",
}

// PlatformIdentity représente le bloc `identite` du JSON `status --json` (C-117, C-118).
type PlatformIdentity struct {
	Plateforme          string  `json:"plateforme"`
	Contexte            string  `json:"contexte"`
	Dossier             string  `json:"dossier"`
	Origine             string  `json:"origine"`
	DossierInstallation *string `json:"dossier_installation"`
}

// PlatformStatus est la structure JSON exacte émise par `platform status --json [--work]` (C-118).
type runningMacNodes interface {
	RunningNodes() ([]string, error)
}

type macShutdown interface {
	StopWithReport(io.Writer) error
}

type macForcedShutdown interface {
	StopForcedWithReport(io.Writer) error
}

type PlatformStatus struct {
	Etat                string            `json:"etat"`
	DernierEtat         *string           `json:"dernier_etat"`
	Depuis              *int64            `json:"depuis"`
	Geste               string            `json:"geste"`
	FinTestPrevue       *int64            `json:"fin_test_prevue"`
	TestCoupe           *int64            `json:"test_coupe"`
	Source              string            `json:"source"`
	Arretee             bool              `json:"arretee"`
	ServicesArretes     bool              `json:"services_arretes"`
	DureeDemarrageS     *int64            `json:"duree_demarrage_s"`
	DureeRemiseRecetteS *int64            `json:"duree_remise_recette_s"`
	MemoireRendueGo     *int64            `json:"memoire_rendue_go"`
	MacGoLibres         *int64            `json:"mac_go_libres"`
	DemarrageInacheve   bool              `json:"demarrage_inacheve"`
	TravailEnCours      []string          `json:"travail_en_cours,omitempty"`
	PlaceARendreGo      *int64            `json:"place_a_rendre_go,omitempty"`
	Identite            *PlatformIdentity `json:"identite,omitempty"`
}

func (o operation) platformMilestone(stdout io.Writer, id, text string) {
	if o.getenv("MCA_JALONS") == "1" {
		_, _ = fmt.Fprintf(stdout, "::jalon:: %s %s\n", id, text)
	}
}

func platformUsage() string {
	return `platform — porte d'entrée unique des états de la plateforme MCA :
  platform status [--json [--work]]        état et durée en Pause, en Production ou en Test.
  platform diagnose [--json] [--for=quick-start]
      Diagnostic borné, en lecture seule, sans démarrage ni réparation. Présente les preuves et solutions.
      Consulte le cluster, puis déduit l'état de ce qui existe, puis consulte le fichier d'état du Mac.
  platform pause
      Tout reste allumé. Renovate est suspendu, les pipelines attendent une approbation.
      Réparations, fusions, mises en production et scans sont retenus. Un test en cours prend fin, les délais normaux reprennent.
  platform production
      Reprend les mises à jour de sécurité, la CI et les déploiements. Un passage de Renovate part aussitôt.
      Production est refusée pendant un test. Quittez d'abord le test.
      Pause et Production se font sans confirmation en ligne de commande. La console pose sa propre question Oui/Non.
  platform stop
      Coupe le travail en cours, qui reprendra en Production. Quitte d'abord le test en cours.
      Attend le cluster s'il est figé, arrête proprement les services avec données, rend la place au Mac et éteint les VM.
      Confirmation o/N sur le terminal, ou CONFIRM_PLATEFORME=1.
  platform stop-and-reset
      Remet les tests à zéro puis arrête la plateforme comme stop. Une seule confirmation.
  platform force-stop
      Éteint immédiatement les VM sans arrêt propre, comme une coupure de courant. Confirmation o/N.
  platform start [--for-pause]
      Rallume les VM et les services en Pause ou, après une coupure en Production, en Production.
      Contrôle GO / NO-GO à la fin. Mot de passe du Mac si l'adresse change.
  platform ensure-started [raison]
      Annonce le démarrage si la plateforme est arrêtée. Ne fait rien si elle tourne.
  platform --help                          cette aide
`
}

func (o operation) apiResponds(ctxName string) bool {
	res := o.kubectl(ctxName, 6*time.Second, "--request-timeout=5s", "get", "--raw", "/readyz")
	return res.Err == nil
}

func (o operation) readStateCM(ctxName string) map[string]string {
	res := o.kubectl(ctxName, 6*time.Second, "--request-timeout=6s", "-n", "mca-system",
		"get", "configmap", DefaultStateCM, "-o", "json")
	if res.Err != nil || strings.TrimSpace(res.Stdout) == "" {
		return nil
	}
	var cm struct {
		Data map[string]string `json:"data"`
	}
	if err := json.Unmarshal([]byte(res.Stdout), &cm); err != nil {
		return nil
	}
	return cm.Data
}

func (o operation) patchStateCM(ctxName string, updates map[string]any) error {
	patchBytes, _ := json.Marshal(map[string]any{"data": updates})
	res := o.kubectl(ctxName, 10*time.Second, "-n", "mca-system", "patch", "configmap", DefaultStateCM,
		"--type", "merge", "-p", string(patchBytes))
	if res.Err != nil {
		// Créer la ConfigMap si absente.
		data := map[string]string{}
		for k, v := range updates {
			if s, ok := v.(string); ok {
				data[k] = s
			}
		}
		cmObj := struct {
			APIVersion string `json:"apiVersion"`
			Kind       string `json:"kind"`
			Metadata   struct {
				Name      string `json:"name"`
				Namespace string `json:"namespace"`
			} `json:"metadata"`
			Data map[string]string `json:"data"`
		}{
			APIVersion: "v1",
			Kind:       "ConfigMap",
			Metadata: struct {
				Name      string `json:"name"`
				Namespace string `json:"namespace"`
			}{Name: DefaultStateCM, Namespace: "mca-system"},
			Data: data,
		}
		raw, _ := json.Marshal(cmObj)
		res = o.captureCommand(10*time.Second, nil, strings.NewReader(string(raw)), "kubectl", "--context", ctxName, "apply", "-f", "-")
	}
	return res.Err
}

func (o operation) writePlatformState(ctxName, stateFile, etat, geste string) {
	now := time.Now().Unix()
	depuis := now
	if cm := o.readStateCM(ctxName); cm != nil && cm["etat"] == etat {
		if d, err := strconv.ParseInt(cm["depuis"], 10, 64); err == nil && d > 0 {
			depuis = d
		}
	}
	_ = o.patchStateCM(ctxName, map[string]any{
		"etat":            etat,
		"depuis":          strconv.FormatInt(depuis, 10),
		"geste":           geste,
		"fin_test_prevue": "",
	})
	_ = UpdateStateFile(stateFile, func(m map[string]any) {
		m["etat"] = etat
		m["depuis"] = depuis
		m["geste"] = geste
		m["maj"] = now
		delete(m, "fin_test_prevue")
	})
}

func (c commands) deducePlatformState(ctxName string) (etat, geste string) {
	if c.kubectl(ctxName, 6*time.Second, "-n", "mca-system", "get", "cronjob", "renovate").Err != nil {
		return "pause", "installation"
	}
	projects := c.kubectl(ctxName, 6*time.Second, "-n", "mca-system", "get", "configmap", "mca-validated-projects", "-o", "jsonpath={.data.projects}")
	var names []string
	if projects.Err != nil || json.Unmarshal([]byte(projects.Stdout), &names) != nil || len(names) == 0 {
		return "pause", "installation"
	}
	susp := strings.TrimSpace(c.kubectl(ctxName, 6*time.Second, "-n", "mca-system",
		"get", "cronjob", "renovate", "-o", "jsonpath={.spec.suspend}").Stdout)
	fault := strings.TrimSpace(c.kubectl(ctxName, 6*time.Second, "-n", "mca-system",
		"get", "configmap", pannesCMName, "-o", "jsonpath={.data.renovate}").Stdout)
	if susp == "true" && fault == "" {
		return "pause", "suspendu"
	}
	return "production", "production"
}

func (o operation) readPlatformStateName(ctxName string) string {
	if cm := o.readStateCM(ctxName); cm != nil && cm["etat"] != "" {
		return cm["etat"]
	}
	e, _ := o.deducePlatformState(ctxName)
	return e
}

func (o operation) isTestInProgress(ctxName string) bool {
	return o.readPlatformStateName(ctxName) == "test"
}

func shSingleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'"
}

func (o operation) controllerHealthz(ctxName string) (paused bool, ok bool) {
	p, valid := o.controllerHealthzFull(ctxName)
	return p, valid
}

type pauseAPIResponse struct {
	Error      string           `json:"error"`
	NonRetenus []string         `json:"non_retenus"`
	Approuves  map[string][]int `json:"approuves"`
	Erreurs    []string         `json:"erreurs"`
}

func (o operation) controllerPauseAPI(ctxName, action string) (*pauseAPIResponse, error) {
	payloadBytes, _ := json.Marshal(struct {
		Action string `json:"action"`
		Par    string `json:"par"`
	}{Action: action, Par: "platform " + action})
	script := `wget -q -O - --header "Authorization: Bearer $MCA_API_TOKEN" --header 'Content-Type: application/json' --post-data ` +
		shSingleQuote(string(payloadBytes)) + ` http://127.0.0.1:8000/api/admin/platform-pause`
	res := o.kubectl(ctxName, 15*time.Second, "-n", "mca-system", "exec", "deploy/mca-controller",
		"-c", "controller", "--", "sh", "-c", script)
	var parsed pauseAPIResponse
	_ = json.Unmarshal([]byte(strings.TrimSpace(res.Stdout)), &parsed)
	if res.Err != nil {
		errMsg := strings.TrimSpace(res.Stderr)
		if parsed.Error != "" {
			errMsg = parsed.Error
		}
		return &parsed, fmt.Errorf("%s", errMsg)
	}
	return &parsed, nil
}

func probePlatformStatus(drv drivers.Driver, cfg *FolderConfig) PlatformStatus {
	return (operation{}).probePlatformStatus(drv, cfg)
}

func (o operation) probePlatformStatus(drv drivers.Driver, cfg *FolderConfig) PlatformStatus {
	fm := ReadStateFile(o.stateFilePath(cfg.PlatformDir))
	st := PlatformStatus{
		Arretee:             jsonBool(fm, "arretee"),
		TestCoupe:           jsonIntPtr(fm, "test_coupe"),
		DemarrageInacheve:   jsonBool(fm, "demarrage_inacheve"),
		DureeDemarrageS:     jsonIntPtr(fm, "duree_demarrage_s"),
		DureeRemiseRecetteS: jsonIntPtr(fm, "duree_remise_recette_s"),
		MemoireRendueGo:     jsonIntPtr(fm, "memoire_rendue_go"),
	}

	exists, existsErr := drv.ClusterExists()
	ctxPresent := o.hasKubeContext(cfg.KubeContext)
	if drv.Name() == drivers.PlatformLinuxK3s && exists {
		ctxPresent = true
	}
	if (existsErr == nil && !exists) || !ctxPresent {
		st.Etat = "aucun-cluster"
		st.Source = "mac"
		st.Arretee = false
		st.DemarrageInacheve = false
		return st
	}

	nodesRunning := true
	if macDrv, ok := drv.(runningMacNodes); ok {
		running, _ := macDrv.RunningNodes()
		nodesRunning = len(running) > 0
	}

	if nodesRunning && o.apiResponds(cfg.KubeContext) {
		cm := o.readStateCM(cfg.KubeContext)
		if cm != nil && cm["etat"] != "" {
			st.Etat = cm["etat"]
			st.Geste = cm["geste"]
			st.Source = "cluster"
			if d, err := strconv.ParseInt(cm["depuis"], 10, 64); err == nil {
				st.Depuis = &d
			}
			if f, err := strconv.ParseInt(cm["fin_test_prevue"], 10, 64); err == nil {
				st.FinTestPrevue = &f
			}
			if tc, err := strconv.ParseInt(cm["test_coupe"], 10, 64); err == nil {
				st.TestCoupe = &tc
			} else {
				st.TestCoupe = nil
			}
			if cm["replicas"] != "" || cm["arretee_par"] != "" || st.Arretee {
				st.ServicesArretes = true
			}
		} else {
			e, g := o.deducePlatformState(cfg.KubeContext)
			st.Etat = e
			st.Geste = g
			st.Source = "deduit"
		}
		st.Arretee = false
		return st
	}

	// Cluster injoignable ou arrêté -> relecture fichier d'état local (C-118).
	st.Source = "mac"
	if der := jsonString(fm, "etat"); der != "" {
		st.DernierEtat = &der
	}
	st.Geste = jsonString(fm, "geste")
	if st.Arretee {
		st.Etat = "arretee"
		if d := jsonIntPtr(fm, "arretee_depuis"); d != nil {
			st.Depuis = d
		} else {
			st.Depuis = jsonIntPtr(fm, "quand")
		}
	} else {
		st.Etat = "coupure"
		st.Depuis = jsonIntPtr(fm, "depuis")
		if st.DernierEtat == nil && nodesRunning {
			st.Etat = "inconnu"
		}
	}
	if st.Etat == "" {
		st.Etat = "inconnu"
	}
	return st
}

func (c commands) activeRenovateJobs(ctxName string) []string {
	res := c.kubectl(ctxName, 6*time.Second, "-n", "mca-system", "get", "jobs", "-o", "json")
	var jobs struct {
		Items []struct {
			Metadata struct{ Name string }
			Status   struct {
				CompletionTime string
				Conditions     []struct{ Type, Status string }
			}
		}
	}
	if res.Err != nil || json.Unmarshal([]byte(res.Stdout), &jobs) != nil {
		return nil
	}
	var names []string
	for _, job := range jobs.Items {
		if !strings.HasPrefix(job.Metadata.Name, "renovate") || job.Status.CompletionTime != "" {
			continue
		}
		finished := false
		for _, cond := range job.Status.Conditions {
			if (cond.Type == "Complete" || cond.Type == "Failed") && cond.Status == "True" {
				finished = true
				break
			}
		}
		if !finished {
			names = append(names, job.Metadata.Name)
		}
	}
	return names
}

func (o operation) platformWork(ctxName string) ([]string, int64) {
	data := o.getenv("CONTAINER_DATA_DIR")
	if data == "" {
		data = filepath.Join(o.getenv("HOME"), "Library", "Application Support", "com.apple.container")
	}
	return o.probeActiveWork(ctxName, data)
}

func (c commands) probeActiveWork(ctxName, data string) ([]string, int64) {
	work := []string{}
	for _, name := range c.activeRenovateJobs(ctxName) {
		work = append(work, fmt.Sprintf("passage de Renovate en cours (%s)", name))
	}
	// 2. Jobs workers IA actifs
	wRes := c.kubectl(ctxName, 6*time.Second, "-n", "mca-workers", "get", "jobs", "-o", "json")
	if wRes.Err == nil {
		var list struct {
			Items []struct {
				Status struct{ Active int } `json:"status"`
			} `json:"items"`
		}
		if json.Unmarshal([]byte(wRes.Stdout), &list) == nil {
			n := 0
			for _, it := range list.Items {
				if it.Status.Active > 0 {
					n++
				}
			}
			if n > 0 {
				work = append(work, fmt.Sprintf("%d réparation(s) par l'IA en cours", n))
			}
		}
	}
	// 3. Pipelines CI en cours
	pRes := c.kubectl(ctxName, 6*time.Second, "-n", "mca-ci", "get", "pods", "--no-headers")
	if pRes.Err == nil {
		n := 0
		for _, line := range strings.Split(pRes.Stdout, "\n") {
			f := strings.Fields(line)
			if len(f) >= 3 && !strings.Contains(f[0], "woodpecker-mca-agent") && f[2] == "Running" {
				n++
			}
		}
		if n > 0 {
			work = append(work, fmt.Sprintf("%d pipeline(s) en cours", n))
		}
	}
	// 4. Mises en production actives dans le contrôleur (/api/state)
	if n := c.controllerActivePromotions(ctxName); n > 0 {
		work = append(work, fmt.Sprintf("%d mise(s) en production en cours", n))
	}
	nodes := c.kubectl(ctxName, 6*time.Second, "get", "nodes", "--no-headers", "-o", "custom-columns=NAME:.metadata.name")
	cfg := &day0.Config{KubeContext: ctxName, KubeCacheDir: DefaultKubeCacheDir}
	var reclaimable int64
	for _, node := range strings.Fields(nodes.Stdout) {
		reclaimable += day0.ReclaimableNodeGiB(context.Background(), cfg, day0CommandRunner{c}, data, node)
	}
	return work, reclaimable
}

// RunPlatform porte `mca-platform platform` (C-117, C-118, C-119).
func RunPlatform(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return (operation{}).platform(args, stdin, stdout, stderr)
}

func (o operation) platform(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	platform, rest, err := parsePlatformFlag(args)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 2
	}
	if len(rest) == 0 {
		_, _ = fmt.Fprint(stderr, platformUsage())
		return 2
	}
	sub := rest[0]
	subArgs := rest[1:]

	switch sub {
	case "-h", "--help":
		_, _ = fmt.Fprint(stdout, platformUsage())
		return 0
	case "diagnose":
		if rc := validateDiagnoseArgs(subArgs, stderr); rc != 0 {
			return rc
		}
		root := o.projectRoot()
		if o.getenv("MCA_DIAG_ROOT") == "" {
			_ = o.setenv("MCA_DIAG_ROOT", root)
		}
		folder, err := o.loadFolder(o.getenv("MCA_DIAG_ROOT"))
		if err != nil {
			_, _ = fmt.Fprintln(stderr, err)
			return 2
		}
		return diagnostichelper.RunForFolder(subArgs, folder.ClusterName, folder.KubeContext, stdout, stderr)
	}

	cfg, err := o.loadFolder(o.projectRoot())
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 2
	}
	drv, err := o.makeDriver(platform, cfg)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 2
	}

	switch sub {
	case "status":
		return o.runPlatformStatus(drv, cfg, subArgs, stdout, stderr)
	case "pause":
		return o.runPlatformPause(drv, cfg, stdin, stdout, stderr)
	case "production":
		return o.runPlatformProduction(drv, cfg, stdin, stdout, stderr)
	case "stop":
		return o.runPlatformStop(drv, cfg, false, stdin, stdout, stderr)
	case "stop-and-reset":
		return o.runPlatformStop(drv, cfg, true, stdin, stdout, stderr)
	case "force-stop":
		return o.runPlatformForceStop(drv, cfg, stdin, stdout, stderr)
	case "start":
		return o.runPlatformStart(drv, cfg, subArgs, stdin, stdout, stderr)
	case "ensure-started":
		if _, rc := o.ownerCheck(cfg, "start", stderr); rc != 0 {
			return rc
		}
		reason := "une commande"
		if len(subArgs) > 0 && subArgs[0] != "" {
			reason = subArgs[0]
		}
		return o.runPlatformEnsureStarted(drv, cfg, reason, "", stdin, stdout, stderr)
	default:
		_, _ = fmt.Fprint(stderr, platformUsage())
		return 2
	}
}

func validateDiagnoseArgs(args []string, stderr io.Writer) int {
	seenJSON, seenFor := false, false
	for _, a := range args {
		switch a {
		case "--json":
			if seenJSON {
				return 2
			}
			seenJSON = true
		case "--for=quick-start":
			if seenFor {
				return 2
			}
			seenFor = true
		default:
			_, _ = fmt.Fprintf(stderr, "Argument diagnose invalide : %s\n", a)
			return 2
		}
	}
	return 0
}

func (o operation) runPlatformStatus(drv drivers.Driver, cfg *FolderConfig, args []string, stdout, stderr io.Writer) int {
	wantJSON := len(args) > 0 && args[0] == "--json"
	wantWork := len(args) > 1 && args[1] == "--work"
	st := o.probePlatformStatus(drv, cfg)
	var trace *OwnerReceipt
	if st.Source == "cluster" || st.Source == "deduit" {
		var rc int
		trace, rc = o.ownerCheck(cfg, "read", stderr)
		if rc != 0 {
			return rc
		}
	} else if rec, err := readOwnerReceiptFile(cfg.ReceiptPath()); err == nil && OwnerMatches(rec, cfg) {
		trace = rec
	}

	if wantJSON {
		if wantWork {
			if st.Source == "cluster" || st.Source == "deduit" {
				work, place := o.platformWork(cfg.KubeContext)
				st.TravailEnCours = work
				st.PlaceARendreGo = &place
			} else {
				zero := int64(0)
				st.TravailEnCours = []string{}
				st.PlaceARendreGo = &zero
			}
		}
		st.MacGoLibres = o.macFreeGB(cfg.PlatformDir)
		var installDir *string
		if trace != nil && trace.Directory != "" {
			d := trace.Directory
			installDir = &d
		}
		st.Identite = &PlatformIdentity{
			Plateforme:          cfg.ClusterName,
			Contexte:            cfg.KubeContext,
			Dossier:             cfg.PlatformDir,
			Origine:             cfg.Origin,
			DossierInstallation: installDir,
		}
		raw, err := json.Marshal(st)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "Erreur JSON : %v\n", err)
			return 1
		}
		if wantWork && st.TravailEnCours != nil && len(st.TravailEnCours) == 0 {
			var obj map[string]any
			if json.Unmarshal(raw, &obj) == nil {
				obj["travail_en_cours"] = []string{}
				raw, _ = json.Marshal(obj)
			}
		}
		_, _ = fmt.Fprintln(stdout, string(raw))
		return 0
	}

	age := ""
	if st.Depuis != nil && *st.Depuis > 0 {
		age = " depuis " + formatDurationFR(time.Now().Unix()-*st.Depuis)
	}
	if st.ServicesArretes {
		_, _ = fmt.Fprintln(stdout, "SERVICES ARRÊTÉS (arrêt ou démarrage inachevé) : mca-platform platform start pour les remettre en route")
	} else {
		switch st.Etat {
		case "pause":
			_, _ = fmt.Fprintf(stdout, "EN PAUSE%s — aucune mise à jour de sécurité n'est appliquée ; tout reste allumé (mca-platform platform production pour la mettre en service)\n", age)
		case "production":
			_, _ = fmt.Fprintf(stdout, "EN PRODUCTION%s\n", age)
		case "test":
			_, _ = fmt.Fprintf(stdout, "EN TEST%s (mca-platform reset quit pour quitter le test)\n", age)
		case "arretee":
			_, _ = fmt.Fprintf(stdout, "ARRÊTÉE%s (par Arrêter) : mca-platform platform start pour la rallumer\n", age)
		case "coupure":
			der := "inconnu"
			if st.DernierEtat != nil && *st.DernierEtat != "" {
				der = *st.DernierEtat
			}
			_, _ = fmt.Fprintf(stdout, "arrêtée (Mac redémarré ?)%s — dernier état connu : %s ; mca-platform platform start pour la rallumer\n", age, der)
		case "aucun-cluster":
			_, _ = fmt.Fprintln(stdout, "plateforme non installée (aucun cluster : mca-platform setup)")
		default:
			_, _ = fmt.Fprintln(stdout, "état inconnu (cluster injoignable et aucun fichier d'état sur ce Mac)")
		}
	}
	if st.DemarrageInacheve && st.Etat != "aucun-cluster" {
		_, _ = fmt.Fprintln(stdout, "  ⚠ démarrage inachevé : mca-platform platform start pour le finir")
	}
	switch st.Source {
	case "deduit":
		_, _ = fmt.Fprintln(stdout, "  (état non encore enregistré : déduit de ce qui existe ; il sera enregistré au prochain Day-0 ou geste)")
	case "mac":
		if st.Etat != "aucun-cluster" {
			_, _ = fmt.Fprintln(stdout, "  (cluster injoignable : d'après le fichier d'état du Mac)")
		}
	}
	if st.TestCoupe != nil {
		_, _ = fmt.Fprintln(stdout, "  Un test a été coupé : mca-platform reset acceptance pour remettre les tests à zéro")
	}
	return 0
}

func (o operation) runPlatformPause(drv drivers.Driver, cfg *FolderConfig, stdin io.Reader, stdout, stderr io.Writer) int {
	if _, rc := o.ownerCheck(cfg, "mutate", stderr); rc != 0 {
		return rc
	}
	if rc := o.runPlatformEnsureStarted(drv, cfg, "pause", "--for-pause", stdin, stdout, stderr); rc != 0 {
		return rc
	}
	if rc := o.requirePlatformCluster(cfg, stderr); rc != 0 {
		return rc
	}
	_, _ = fmt.Fprintln(stdout, "=== Pause de la plateforme ===")
	alreadyPaused := o.readPlatformStateName(cfg.KubeContext) == "pause"
	o.platformMilestone(stdout, "pause-pose", "Les pipelines attendent une approbation, le contrôleur n'entreprend plus rien")
	res, err := o.controllerPauseAPI(cfg.KubeContext, "poser")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : Pause refusée par le contrôleur : %v ; rien n'a changé.\n", err)
		return 1
	}
	if res != nil && len(res.NonRetenus) > 0 {
		_, _ = fmt.Fprintf(stderr, "  ⚠ dépôt(s) inconnu(s) de Woodpecker, non retenu(s) : %s\n", strings.Join(res.NonRetenus, " "))
	}
	o.platformMilestone(stdout, "pause-renovate", "Renovate est suspendu (un passage déjà lancé va à son terme)")
	if pRes := o.kubectl(cfg.KubeContext, 15*time.Second, "-n", "mca-system", "patch", "cronjob", "renovate",
		"-p", `{"spec":{"suspend":true}}`); pRes.Err != nil {
		_, _ = fmt.Fprintln(stderr, "Erreur : impossible de suspendre le CronJob Renovate (Pause du contrôleur déjà posée : mca-platform platform production pour la lever).")
		return 1
	}
	o.writePlatformState(cfg.KubeContext, o.stateFilePath(cfg.PlatformDir), "pause", "Pause")
	if alreadyPaused {
		_, _ = fmt.Fprintln(stdout, "  ✔ déjà en pause (Pause du contrôleur reposée : idempotent)")
	} else {
		_, _ = fmt.Fprintln(stdout, "  ✔ plateforme en pause : plus aucune mise à jour de sécurité ; tout reste allumé")
	}
	_, _ = fmt.Fprintln(stdout, "  Pour la remettre en service : mca-platform platform production")
	return 0
}

func (o operation) runPlatformProduction(drv drivers.Driver, cfg *FolderConfig, stdin io.Reader, stdout, stderr io.Writer) int {
	if _, rc := o.ownerCheck(cfg, "mutate", stderr); rc != 0 {
		return rc
	}
	if rc := o.runPlatformEnsureStarted(drv, cfg, "production", "", stdin, stdout, stderr); rc != 0 {
		return rc
	}
	return o.enterProduction(cfg, stdout, stderr)
}

func (o operation) enterProduction(cfg *FolderConfig, stdout, stderr io.Writer) int {
	if rc := o.requirePlatformCluster(cfg, stderr); rc != 0 {
		return rc
	}
	if o.isTestInProgress(cfg.KubeContext) {
		_, _ = fmt.Fprintln(stderr, "Erreur : un test est en cours : quittez-le d'abord (mca-platform reset quit) ; la plateforme passera en Pause, puis : mca-platform platform production. Rien n'a été modifié.")
		return 1
	}
	paused, _ := o.controllerHealthz(cfg.KubeContext)
	if o.readPlatformStateName(cfg.KubeContext) == "production" && !paused {
		_, _ = fmt.Fprintln(stdout, "  ✔ déjà en production")
		return 0
	}
	_, _ = fmt.Fprintln(stdout, "=== Production : fonctionnement normal ===")
	o.platformMilestone(stdout, "production-pause-levee", "La Pause est levée : les pipelines en attente partent, la plateforme travaille de nouveau")
	if res, err := o.controllerPauseAPI(cfg.KubeContext, "lever"); err == nil {
		approved := 0
		if res != nil {
			for _, lst := range res.Approuves {
				approved += len(lst)
			}
		}
		_, _ = fmt.Fprintf(stdout, "  ✔ Pause levée (%d pipeline(s) en attente approuvé(s))\n", approved)
		if res != nil && len(res.Erreurs) != 0 {
			_, _ = fmt.Fprintf(stderr, "  ⚠ Pause levée avec des erreurs : %s\n", strings.Join(res.Erreurs, " ; "))
		}
	} else {
		_, _ = fmt.Fprintf(stderr, "  ⚠ la Pause du contrôleur n'a pas pu être levée (%v) : mca-platform platform production à relancer\n", err)
	}
	o.writePlatformState(cfg.KubeContext, o.stateFilePath(cfg.PlatformDir), "production", "Production")
	o.platformMilestone(stdout, "production-renovate", "Renovate est remis en marche")
	o.resumeProductionRenovate(cfg, stdout, stderr)
	o.reportOldVulnerabilityDB(cfg.KubeContext, stdout)
	_, _ = fmt.Fprintln(stdout, "  ✔ plateforme en production")
	return 0
}

func (o operation) confirmPlatformAction(cfg *FolderConfig, lines []string, stdin io.Reader, stderr io.Writer) int {
	if o.getenv("CONFIRM_PLATEFORME") == "1" {
		_, rc := o.ownerCheck(cfg, "mutate", stderr)
		return rc
	}
	for _, l := range lines {
		_, _ = fmt.Fprintln(stderr, l)
	}
	ans, hasTTY := readConfirmation(stdin, stderr, "   Continuer ? [o/N] ")
	if !hasTTY {
		_, _ = fmt.Fprintln(stderr, "Refusé : pas de terminal pour confirmer. Relancez avec CONFIRM_PLATEFORME=1. Rien n'a été fait.")
		return 1
	}
	if !isYesAnswer(ans) {
		_, _ = fmt.Fprintf(stderr, "Refusé : réponse « %s ». Rien n'a été fait.\n", ans)
		return 1
	}
	_, rc := o.ownerCheck(cfg, "mutate", stderr)
	return rc
}

func longKind(k string) string {
	switch k {
	case "deploy":
		return "Deployment"
	case "sts":
		return "StatefulSet"
	default:
		return k
	}
}

func (o operation) discoverArgoAppsToSuspend(ctxName string) []string {
	targets := make(map[string]bool, len(servicesStopOrder))
	for _, s := range servicesStopOrder {
		targets[s.Namespace+"/"+longKind(s.Kind)+"/"+s.Name] = true
	}
	candidates := map[string]bool{}
	for _, a := range argoAppsToSuspend {
		candidates[a] = true
	}
	res := o.kubectl(ctxName, 10*time.Second, "-n", "argocd", "get", "application", "-o", "json")
	if res.Err == nil && strings.TrimSpace(res.Stdout) != "" {
		var list struct {
			Items []struct {
				Metadata struct {
					Name string `json:"name"`
				} `json:"metadata"`
				Status struct {
					Resources []struct {
						Namespace string `json:"namespace"`
						Kind      string `json:"kind"`
						Name      string `json:"name"`
					} `json:"resources"`
				} `json:"status"`
			} `json:"items"`
		}
		if json.Unmarshal([]byte(res.Stdout), &list) == nil {
			for _, it := range list.Items {
				for _, r := range it.Status.Resources {
					if targets[r.Namespace+"/"+r.Kind+"/"+r.Name] {
						candidates[it.Metadata.Name] = true
						break
					}
				}
			}
		}
	}
	names := make([]string, 0, len(candidates))
	for n := range candidates {
		names = append(names, n)
	}
	sort.Strings(names)
	var present []string
	for _, n := range names {
		if gRes := o.kubectl(ctxName, 6*time.Second, "-n", "argocd", "get", "application", n); gRes.Err == nil {
			present = append(present, n)
		}
	}
	return present
}

func (o operation) runPlatformStop(drv drivers.Driver, cfg *FolderConfig, withReset bool, stdin io.Reader, stdout, stderr io.Writer) int {
	var promptLines []string
	if withReset {
		promptLines = []string{
			"⚠  Arrêter et remettre à zéro : les tests sont remis à zéro (projets de démonstration retirés, demo-app à neuf, preuves et comptes de test effacés,",
			"   pannes levées, délais normaux ; durée : " + announcedDuration(jsonIntPtr(ReadStateFile(o.stateFilePath(cfg.PlatformDir)), "duree_remise_recette_s"), "environ 2 min") + "), puis le cluster est éteint tout de suite",
			"   (travail en cours coupé, relancé en Production). L'installation et la production de demo-app sont gardées.",
		}
	} else {
		promptLines = []string{
			"⚠  Arrêter : le cluster est éteint tout de suite. Le travail en cours est coupé (passage de Renovate, pipeline, mise en production, réparation par l'IA) ;",
			"   la plateforme le relance d'elle-même au retour en Production. Un test en cours est d'abord quitté (recette remise à zéro, délais normaux).",
			"   Rien n'est effacé d'autre ; « mca-platform platform start » reprend tout. L'IA locale n'est pas touchée.",
		}
	}
	if rc := o.confirmPlatformAction(cfg, promptLines, stdin, stderr); rc != 0 {
		return rc
	}

	if o.getenv("MCA_FLEET_RESTORE") == "1" {
		cur := o.probePlatformStatus(drv, cfg)
		switch cur.Etat {
		case "arretee", "coupure":
			if macDrv, ok := drv.(runningMacNodes); ok {
				if nodes, err := macDrv.RunningNodes(); err == nil && len(nodes) > 0 {
					_, _ = fmt.Fprintln(stderr, "Erreur : restauration refusée : des machines tournent avec une API injoignable.")
					return 1
				}
			}
			return 0
		case "pause":
			if o.isTestInProgress(cfg.KubeContext) {
				_, _ = fmt.Fprintln(stderr, "Erreur : restauration refusée : un test est en cours.")
				return 1
			}
		default:
			_, _ = fmt.Fprintf(stderr, "Erreur : restauration refusée : état courant %s.\n", cur.Etat)
			return 1
		}
	}

	stateFile := o.stateFilePath(cfg.PlatformDir)
	if !o.hasKubeContext(cfg.KubeContext) {
		_, _ = fmt.Fprintf(stderr, "plateforme non installée : contexte %s introuvable (mca-platform setup).\n", cfg.KubeContext)
		return 1
	}
	_, _ = fmt.Fprintln(stdout, "=== Arrêter la plateforme ===")

	if !o.apiResponds(cfg.KubeContext) {
		running := false
		if macDrv, ok := drv.(runningMacNodes); ok {
			if nodes, err := macDrv.RunningNodes(); err == nil && len(nodes) > 0 {
				running = true
			}
		}
		if !running {
			detail := "d'après le fichier du Mac"
			if since := jsonIntPtr(ReadStateFile(stateFile), "arretee_depuis"); since != nil {
				detail = fmt.Sprintf("depuis %d s", time.Now().Unix()-*since)
			}
			_, _ = fmt.Fprintf(stdout, "  ✔ plateforme déjà arrêtée (%s)\n", detail)
			return 0
		}
		limit := o.platformSeconds("PLATEFORME_ATTENTE_API_SECONDES", 180)
		_, _ = fmt.Fprintf(stdout, "  Le cluster ne répond pas encore : j'attends qu'il réponde pour un arrêt propre (au plus %d s).\n", limit)
		if !o.waitPlatform(limit, func() bool { return o.apiResponds(cfg.KubeContext) }) {
			_, _ = fmt.Fprintln(stderr, "Erreur : le cluster ne répond pas : arrêt propre impossible. Pour éteindre quand même les machines sans arrêt propre : mca-platform platform force-stop")
			return 1
		}
	}

	memoryBefore := o.vmMemoryMiB()
	freeBefore := o.macFreeGB(cfg.PlatformDir)
	testCoupe := false
	var warnings []string
	if withReset || o.isTestInProgress(cfg.KubeContext) {
		if o.getenv("MCA_FLEET_RESTORE") == "1" {
			_, _ = fmt.Fprintln(stderr, "Erreur : restauration refusée : un test est en cours.")
			return 1
		}
		o.platformMilestone(stdout, "arret-tests", "Les tests sont remis à zéro avant l'arrêt")
		var resetRC int
		if recScript := strings.TrimSpace(o.getenv("MCA_RECETTE_SCRIPT")); recScript != "" {
			resetRC = o.stream(10*time.Minute, []string{"CONFIRM_RECETTE=1", "MCA_SANS_TRIM=1"}, stdin, stdout, stderr, recScript, "reset")
		} else {
			resetRC = o.runInternalStopReset(cfg, stdout, stderr)
		}
		if resetRC != 0 {
			_, _ = fmt.Fprintln(stderr, "  ⚠ remise à zéro des tests incomplète : l'arrêt continue ; à relancer après Démarrer (mca-platform reset acceptance)")
			testCoupe = true
			warnings = append(warnings, "remise à zéro des tests incomplète")
		}
	}

	o.platformMilestone(stdout, "arret-travail", "Le travail automatique est coupé : Renovate, pipelines en attente, contrôleur en pause")
	if res := o.kubectl(cfg.KubeContext, 15*time.Second, "-n", "mca-system", "patch", "cronjob", "renovate", "-p", `{"spec":{"suspend":true}}`); res.Err != nil {
		_, _ = fmt.Fprintln(stderr, "  ⚠ CronJob Renovate non suspendu")
	}
	o.stopRenovateJobs(cfg.KubeContext, stdout, stderr)
	pausePosee := true
	if _, err := o.controllerPauseAPI(cfg.KubeContext, "poser"); err != nil {
		pausePosee = false
		warnings = append(warnings, "Pause du contrôleur non posée")
		_, _ = fmt.Fprintln(stderr, "  ⚠ Pause du contrôleur non posée : elle sera reposée au démarrage")
	}
	o.writePlatformState(cfg.KubeContext, stateFile, "pause", "Arrêter")

	o.platformMilestone(stdout, "arret-services", "Les services qui gardent des données sont arrêtés proprement (CI, SonarQube, Forgejo…)")
	// Sauvegarde selfHeal Argo CD et replicas avant mise à 0 (ne jamais écraser une valeur déjà mémorisée).
	fm := ReadStateFile(stateFile)
	cm := o.readStateCM(cfg.KubeContext)
	replicas := loadStringIntMap(cm, fm, "replicas")
	selfHeal := loadStringBoolMap(cm, fm, "selfheal")

	for _, app := range o.discoverArgoAppsToSuspend(cfg.KubeContext) {
		if _, exists := selfHeal[app]; !exists {
			v := strings.TrimSpace(o.kubectl(cfg.KubeContext, 6*time.Second, "-n", "argocd", "get", "application", app,
				"-o", "jsonpath={.spec.syncPolicy.automated.selfHeal}").Stdout)
			selfHeal[app] = (v == "true")
		}
		if res := o.kubectl(cfg.KubeContext, 10*time.Second, "-n", "argocd", "patch", "application", app,
			"--type", "merge", "-p", `{"spec":{"syncPolicy":{"automated":{"selfHeal":false}}}}`); res.Err != nil {
			_, _ = fmt.Fprintf(stderr, "  ⚠ réparation automatique de %s non suspendue\n", app)
		}
	}

	for _, svc := range servicesStopOrder {
		key := fmt.Sprintf("%s/%s/%s", svc.Namespace, svc.Kind, svc.Name)
		if res := o.kubectl(cfg.KubeContext, 6*time.Second, "-n", svc.Namespace, "get", svc.Kind, svc.Name); res.Err != nil {
			_, _ = fmt.Fprintf(stderr, "  ⚠ %s absent : ignoré\n", key)
			continue
		}
		if _, exists := replicas[key]; !exists {
			curStr := strings.TrimSpace(o.kubectl(cfg.KubeContext, 6*time.Second, "-n", svc.Namespace, "get", svc.Kind, svc.Name,
				"-o", "jsonpath={.spec.replicas}").Stdout)
			cur, err := strconv.Atoi(curStr)
			if err != nil {
				cur = 1
			}
			replicas[key] = cur
		}
		o.saveStoppedServices(cfg, replicas, selfHeal, stderr)
		if !o.stopPlatformService(cfg.KubeContext, svc, stdout, stderr) {
			warnings = append(warnings, svc.Name+" encore actif")
		}
	}

	o.platformMilestone(stdout, "arret-place", "La place libérée dans les machines virtuelles est rendue au Mac")
	trimCfg := &day0.Config{KubeContext: cfg.KubeContext, KubeCacheDir: DefaultKubeCacheDir, Env: o.environment()}
	trimFailed := day0.TrimClusterNodes(context.Background(), trimCfg, day0CommandRunner{o.commands}, stdout, stderr) != 0
	if trimFailed {
		warnings = append(warnings, "place non rendue")
	}

	repJSON, _ := json.Marshal(replicas)
	shJSON, _ := json.Marshal(selfHeal)
	now := time.Now().Unix()
	cmUpdates := map[string]any{
		"replicas":       string(repJSON),
		"selfheal":       string(shJSON),
		"arretee_par":    "Arrêter",
		"arretee_depuis": strconv.FormatInt(now, 10),
	}
	if testCoupe {
		cmUpdates["test_coupe"] = strconv.FormatInt(now, 10)
	} else {
		cmUpdates["test_coupe"] = nil
	}
	_ = o.patchStateCM(cfg.KubeContext, cmUpdates)

	_ = UpdateStateFile(stateFile, func(m map[string]any) {
		m["replicas"] = replicas
		m["selfheal"] = selfHeal
		m["arretee"] = true
		m["par"] = "Arrêter"
		m["quand"] = now
		m["arretee_depuis"] = now
		m["etat"] = "pause"
		m["pause_posee"] = pausePosee
		m["place_non_rendue"] = trimFailed
		if testCoupe {
			m["test_coupe"] = now
		}
	})

	o.platformMilestone(stdout, "arret-vm", "Les machines virtuelles du cluster sont éteintes")
	var stopErr error
	if mac, ok := drv.(macShutdown); ok {
		stopErr = mac.StopWithReport(stderr)
	} else {
		stopErr = drv.Stop()
	}
	if stopErr != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", stopErr)
		return 1
	}
	memoryFreed := (memoryBefore - o.vmMemoryMiB() + 512) / 1024
	freeAfter := o.macFreeGB(cfg.PlatformDir)
	local := ReadStateFile(stateFile)
	local["memoire_rendue_go"] = memoryFreed
	local["place_rendue_go"] = freeGBValue(freeAfter) - freeGBValue(freeBefore)
	_ = WriteStateFileAtomic(stateFile, local)
	_, _ = fmt.Fprintf(stdout, "  ✔ plateforme arrêtée : mémoire rendue au Mac ≈ %d Go, place libre sur le Mac %s Go → %s Go\n", memoryFreed, freeGBLabel(freeBefore), freeGBLabel(freeAfter))
	if trimFailed {
		_, _ = fmt.Fprintln(stdout, "  Place non rendue : mca-platform day0 --trim-nodes au prochain démarrage.")
	}
	if len(warnings) > 0 {
		_, _ = fmt.Fprintf(stdout, "  À noter : %s ;\n", strings.Join(warnings, " ; "))
	}
	_, _ = fmt.Fprintln(stdout, "  Pour reprendre : mca-platform platform start")
	if withReset && testCoupe {
		return 1
	}
	return 0
}

func (o operation) runPlatformForceStop(drv drivers.Driver, cfg *FolderConfig, stdin io.Reader, stdout, stderr io.Writer) int {
	lines := []string{
		"⚠  Forcer l'arrêt : les machines virtuelles sont éteintes TOUT DE SUITE, sans arrêt propre : les services qui gardent des données (Forgejo, CI, SonarQube)",
		"   sont coupés comme par une coupure de courant. Rien n'est effacé ; la plateforme repartira en Pause au prochain Démarrer.",
	}
	if rc := o.confirmPlatformAction(cfg, lines, stdin, stderr); rc != 0 {
		return rc
	}
	_, _ = fmt.Fprintln(stdout, "=== Forcer l'arrêt (sans arrêt propre) ===")
	var err error
	if macDrv, ok := drv.(macForcedShutdown); ok {
		err = macDrv.StopForcedWithReport(stderr)
	} else {
		err = drv.Stop()
	}
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : %v\n", err)
		return 1
	}
	now := time.Now().Unix()
	_ = UpdateStateFile(o.stateFilePath(cfg.PlatformDir), func(m map[string]any) {
		m["arretee"] = true
		m["par"] = "force-stop"
		m["quand"] = now
		m["arretee_depuis"] = now
	})
	_, _ = fmt.Fprintln(stdout, "  ✔ machines virtuelles éteintes (sans arrêt propre) ; place non rendue : elle le sera au prochain Arrêter")
	_, _ = fmt.Fprintln(stdout, "  Pour reprendre : mca-platform platform start")
	return 0
}

func (o operation) allNodesReady(ctxName string) bool {
	res := o.kubectl(ctxName, 8*time.Second, "get", "nodes", "--no-headers")
	if res.Err != nil {
		return false
	}
	for _, line := range strings.Split(res.Stdout, "\n") {
		f := strings.Fields(line)
		if len(f) >= 2 && f[1] != "Ready" {
			return false
		}
	}
	return true
}

func (o operation) rienDArrete(ctxName string, fm map[string]any) bool {
	if !o.apiResponds(ctxName) {
		return false
	}
	if jsonBool(fm, "arretee") {
		return false
	}
	if cm := o.readStateCM(ctxName); cm != nil {
		if cm["replicas"] != "" || cm["selfheal"] != "" || cm["arretee_par"] != "" {
			return false
		}
	}
	return o.allNodesReady(ctxName)
}

func (o operation) dejaDemarree(ctxName string, fm map[string]any) bool {
	return o.rienDArrete(ctxName, fm) && !jsonBool(fm, "demarrage_inacheve")
}

func (o operation) forceDeleteStaleTerminatingPods(ctxName string, stdout io.Writer) {
	res := o.kubectl(ctxName, 10*time.Second, "get", "pods", "-A", "-o", "json")
	if res.Err != nil || strings.TrimSpace(res.Stdout) == "" {
		return
	}
	var list struct {
		Items []struct {
			Metadata struct {
				Namespace         string `json:"namespace"`
				Name              string `json:"name"`
				DeletionTimestamp string `json:"deletionTimestamp"`
			} `json:"metadata"`
		} `json:"items"`
	}
	if json.Unmarshal([]byte(res.Stdout), &list) != nil {
		return
	}
	now := time.Now()
	for _, it := range list.Items {
		if it.Metadata.DeletionTimestamp == "" {
			continue
		}
		ts, err := time.Parse(time.RFC3339, it.Metadata.DeletionTimestamp)
		if err != nil {
			continue
		}
		if now.Sub(ts) > 60*time.Second {
			_, _ = fmt.Fprintf(stdout, "  ⚠ pod %s resté Terminating : suppression forcée\n", it.Metadata.Name)
			_ = o.kubectl(ctxName, 10*time.Second, "-n", it.Metadata.Namespace, "delete", "pod", it.Metadata.Name,
				"--grace-period=0", "--force")
		}
	}
}

func (o operation) runPlatformStart(drv drivers.Driver, cfg *FolderConfig, args []string, stdin io.Reader, stdout, stderr io.Writer) (result int) {
	started := time.Now().Unix()
	step := "vérification du dossier"
	reportDir := ""
	defer func() {
		if result != 0 && o.getenv("MCA_IN_DIAGNOSE") != "1" {
			report := o.reportStartFailure
			if report == nil {
				report = diagnostichelper.ReportFailedStart
			}
			if report(cfg.PlatformDir, cfg.ClusterName, cfg.KubeContext, step, started, result, stdout, stderr) == 127 {
				_, _ = fmt.Fprintln(stderr, "(diagnostic : kiac doctor)")
			}
		}
		if reportDir != "" {
			path := filepath.Join(reportDir, "reprise-diagnostic")
			if raw, err := os.ReadFile(path); err == nil {
				_, _ = stderr.Write(raw)
			}
			_ = os.Remove(path)
			_ = os.Remove(reportDir)
		}
	}()
	if _, rc := o.ownerCheck(cfg, "start", stderr); rc != 0 {
		return rc
	}
	pour := ""
	for _, a := range args {
		switch a {
		case "--for-pause":
			pour = "pause"
		default:
			_, _ = fmt.Fprint(stderr, platformUsage())
			return 2
		}
	}

	stateFile := o.stateFilePath(cfg.PlatformDir)
	_, _ = fmt.Fprintln(stdout, "=== Démarrer la plateforme ===")

	step = "démarrage du moteur et inventaire kiac"
	o.platformMilestone(stdout, "demarrage-existe", "Le cluster est retrouvé")
	if drv.Name() == drivers.PlatformMacKiac {
		if status := o.captureCommand(15*time.Second, nil, nil, "container", "system", "status"); status.Err != nil {
			_ = o.captureCommand(time.Minute, nil, nil, "container", "system", "start")
		}
		if !o.hasKubeContext(cfg.KubeContext) {
			_, _ = fmt.Fprintln(stderr, "Erreur : aucun cluster : installer d'abord (mca-platform setup).")
			return 1
		}
	}
	exists, err := drv.ClusterExists()
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Erreur : kiac ne répond pas, même après le démarrage du moteur : %v\n", err)
		return 1
	}
	if !exists {
		_, _ = fmt.Fprintln(stderr, "Erreur : aucun cluster : installer d'abord (mca-platform setup).")
		return 1
	}

	fm := ReadStateFile(stateFile)
	if o.dejaDemarree(cfg.KubeContext, fm) {
		curState := o.readPlatformStateName(cfg.KubeContext)
		_, _ = fmt.Fprintf(stdout, "  ✔ plateforme déjà démarrée (état : %s) : contrôle seulement\n", curState)
		step = "contrôle de la plateforme déjà démarrée"
		return o.goNoGoCheck(drv, cfg, curState, stdin, stdout, stderr)
	}

	_, _ = fmt.Fprintf(stdout, "  Démarrage : %s.\n", announcedDuration(jsonIntPtr(fm, "duree_demarrage_s"), "5 à 8 min"))
	reel := !o.rienDArrete(cfg.KubeContext, fm)
	var avantEtat, avantDepuis, avantGeste string
	if !reel {
		if cm0 := o.readStateCM(cfg.KubeContext); cm0 != nil {
			avantEtat = cm0["etat"]
			avantDepuis = cm0["depuis"]
			avantGeste = cm0["geste"]
		}
	}

	_ = UpdateStateFile(stateFile, func(m map[string]any) {
		m["demarrage_inacheve"] = true
		if reel {
			m["demarrage_reel"] = true
		}
	})

	t0 := time.Now()
	step = "reprise des machines virtuelles"
	o.platformMilestone(stdout, "demarrage-vm", "Les machines virtuelles du cluster sont rallumées")
	reportDir, err = os.MkdirTemp("", "mca-start-*")
	if err != nil {
		_, _ = fmt.Fprintln(stderr, err)
		return 1
	}
	reportPath := filepath.Join(reportDir, "reprise-diagnostic")
	if repriseScript := strings.TrimSpace(o.getenv("MCA_REPRISE_SCRIPT")); repriseScript != "" {
		if rc := o.stream(10*time.Minute, []string{"MCA_REPRISE_SANS_VERIF_FORGEJO=1", "MCA_REPRISE_RAPPORT=" + reportPath}, stdin, stdout, stderr, repriseScript); rc != 0 {
			_, _ = fmt.Fprintln(stderr, "Erreur : reprise des machines virtuelles en échec.")
			return 1
		}
	} else if rc := o.resumeClusterNetwork(drv, cfg, true, reportPath, stdin, stdout, stderr); rc != 0 {
		_, _ = fmt.Fprintln(stderr, "Erreur : reprise des machines virtuelles en échec.")
		return 1
	}

	if _, rc := o.ownerCheck(cfg, "mutate", stderr); rc != 0 {
		return rc
	}

	if ip := o.startGatewayIP(drv, cfg); ip != "" {
		path, _ := o.resolveHostsFile(cfg)
		file, _ := stdin.(*os.File)
		if file == nil || !term.IsTerminal(int(file.Fd())) {
			if msg := checkStartHosts(path, platformPrivateHosts(cfg, path), ip, stdin, stdout); msg != "" {
				_, _ = fmt.Fprintln(stderr, "hôtes privés de la plateforme en retard : mca-platform day0 --update-hosts")
				return 1
			}
		}
	}
	if !o.waitPlatform(300, func() bool { return o.kubectl(cfg.KubeContext, 10*time.Second, "get", "nodes").Err == nil }) {
		_, _ = fmt.Fprintf(stderr, "API Kubernetes (%s) indisponible après 300 s\n", cfg.KubeContext)
		return 1
	}
	if res := o.kubectl(cfg.KubeContext, 305*time.Second, "wait", "--for=condition=Ready", "nodes", "--all", "--timeout=300s"); res.Err != nil {
		_, _ = fmt.Fprintln(stderr, "  ⚠ tous les nœuds ne sont pas encore prêts")
	}
	step = "reprise des services"
	o.platformMilestone(stdout, "demarrage-services", "Les services sont remis en route (Forgejo, CI, SonarQube, contrôleur…)")
	o.restartLocalModelIfNeeded(cfg, stdout, stderr)
	// Remise en route des services dans l'ordre inverse de l'arrêt (Forgejo d'abord).
	cm := o.readStateCM(cfg.KubeContext)
	replicas := loadStringIntMap(cm, fm, "replicas")
	selfHeal := loadStringBoolMap(cm, fm, "selfheal")

	var warnings []string
	readySeconds := o.platformSeconds("PLATEFORME_ATTENTE_PRETS_SECONDES", 600)
	for i := len(servicesStopOrder) - 1; i >= 0; i-- {
		svc := servicesStopOrder[i]
		key := fmt.Sprintf("%s/%s/%s", svc.Namespace, svc.Kind, svc.Name)
		if res := o.kubectl(cfg.KubeContext, 6*time.Second, "-n", svc.Namespace, "get", svc.Kind, svc.Name); res.Err != nil {
			continue
		}
		if r, ok := replicas[key]; ok {
			if res := o.kubectl(cfg.KubeContext, 15*time.Second, "-n", svc.Namespace, "scale", svc.Kind, svc.Name, fmt.Sprintf("--replicas=%d", r)); res.Err != nil {
				_, _ = fmt.Fprintf(stderr, "  ⚠ %s non remis en route\n", key)
			}
		}
		if res := o.kubectl(cfg.KubeContext, time.Duration(readySeconds+5)*time.Second, "-n", svc.Namespace, "rollout", "status", fmt.Sprintf("%s/%s", svc.Kind, svc.Name), fmt.Sprintf("--timeout=%ds", readySeconds)); res.Err != nil {
			_, _ = fmt.Fprintf(stderr, "  ⚠ %s pas prêt après %d s\n", svc.Name, readySeconds)
			warnings = append(warnings, svc.Name+" pas prêt")
		}
		_, _ = fmt.Fprintf(stdout, "  ✔ %s prêt\n", svc.Name)
	}
	for app, val := range selfHeal {
		if res := o.kubectl(cfg.KubeContext, 10*time.Second, "-n", "argocd", "patch", "application", app,
			"--type", "merge", "-p", fmt.Sprintf(`{"spec":{"syncPolicy":{"automated":{"selfHeal":%t}}}}`, val)); res.Err != nil {
			_, _ = fmt.Fprintf(stderr, "  ⚠ réparation automatique de %s non rétablie\n", app)
		}
	}
	o.forceDeleteStaleTerminatingPods(cfg.KubeContext, stdout)
	_ = o.patchStateCM(cfg.KubeContext, map[string]any{"replicas": nil, "selfheal": nil})
	_ = UpdateStateFile(stateFile, func(m map[string]any) {
		delete(m, "replicas")
		delete(m, "selfheal")
	})

	// Détermination de l'état d'arrivée (C-119) :
	cmEtat := ""
	cmPar := ""
	if cm != nil {
		cmEtat = cm["etat"]
		cmPar = cm["arretee_par"]
	}
	if cmPar == "" && jsonBool(fm, "arretee") {
		cmPar = jsonString(fm, "par")
		if cmPar == "" {
			cmPar = "Arrêter"
		}
	}

	o.platformMilestone(stdout, "demarrage-etat", "La plateforme arrive dans son état de départ (Pause, ou Production après une coupure en Production)")
	arrivee := "pause"
	testCoupe := false
	switch {
	case cmPar != "" || pour == "pause" || cmEtat == "pause":
		arrivee = "pause"
	case cmEtat == "production":
		arrivee = "production"
	case cmEtat == "test":
		arrivee = "pause"
		testCoupe = true
	default:
		arrivee = "pause"
	}
	if pour == "pause" && cmEtat == "test" && cmPar == "" {
		testCoupe = true
	}

	now := time.Now().Unix()
	switch arrivee {
	case "pause":
		if res := o.kubectl(cfg.KubeContext, 15*time.Second, "-n", "mca-system", "patch", "cronjob", "renovate",
			"-p", `{"spec":{"suspend":true}}`); res.Err != nil {
			_, _ = fmt.Fprintln(stderr, "  ⚠ CronJob Renovate non suspendu")
		}
		if _, err := o.controllerPauseAPI(cfg.KubeContext, "poser"); err != nil {
			_, _ = fmt.Fprintln(stderr, "  ⚠ Pause du contrôleur non posée : mca-platform platform pause")
		}
		o.writePlatformState(cfg.KubeContext, stateFile, "pause", "Démarrer")
		if testCoupe {
			_ = o.patchStateCM(cfg.KubeContext, map[string]any{"test_coupe": strconv.FormatInt(now, 10)})
			_ = UpdateStateFile(stateFile, func(m map[string]any) {
				m["test_coupe"] = now
			})
			_, _ = fmt.Fprintln(stdout, "  Un test a été coupé : projets de démonstration laissés en place ; mca-platform reset acceptance pour remettre les tests à zéro.")
		}
	case "production":
		_, _ = fmt.Fprintln(stdout, "  La plateforme était en production avant la coupure : reprise en production.")
		o.writePlatformState(cfg.KubeContext, stateFile, "production", "Démarrer")
		if rc := o.enterProduction(cfg, stdout, stderr); rc != 0 {
			return rc
		}
	}

	_ = o.patchStateCM(cfg.KubeContext, map[string]any{
		"depuis":         strconv.FormatInt(now, 10),
		"geste":          "Démarrer",
		"arretee_par":    nil,
		"arretee_depuis": nil,
	})
	_ = UpdateStateFile(stateFile, func(m map[string]any) {
		m["arretee"] = false
		m["depuis"] = now
		m["geste"] = "Démarrer"
		m["pause_posee"] = (arrivee == "pause")
		delete(m, "par")
		delete(m, "quand")
		delete(m, "arretee_depuis")
	})

	// MCA-372 : rejeu d'un démarrage inachevé alors que rien n'était arrêté -> conserver date et geste d'origine.
	if !reel && !jsonBool(fm, "demarrage_reel") && arrivee == avantEtat && avantDepuis != "" {
		if dNum, err := strconv.ParseInt(avantDepuis, 10, 64); err == nil {
			_ = o.patchStateCM(cfg.KubeContext, map[string]any{
				"depuis": avantDepuis,
				"geste":  avantGeste,
			})
			_ = UpdateStateFile(stateFile, func(m map[string]any) {
				m["depuis"] = dNum
				m["geste"] = avantGeste
			})
			_, _ = fmt.Fprintln(stdout, "  (rien n'était arrêté : la date et le geste de l'état sont gardés)")
		}
	}

	step = "contrôle de fin de démarrage"
	o.platformMilestone(stdout, "demarrage-controle", "Contrôle de fin de démarrage")
	rc := o.goNoGoCheck(drv, cfg, arrivee, stdin, stdout, stderr)
	dur := int64(time.Since(t0).Seconds())
	_ = UpdateStateFile(stateFile, func(m map[string]any) {
		if rc == 0 {
			delete(m, "demarrage_inacheve")
			delete(m, "demarrage_reel")
		}
		m["duree_demarrage_s"] = dur
	})
	if rc == 0 {
		_, _ = fmt.Fprintf(stdout, "  Plateforme démarrée en %d min %d s ; état : mca-platform platform status\n", dur/60, dur%60)
	}
	if len(warnings) > 0 {
		_, _ = fmt.Fprintf(stdout, "  À noter : %s ;\n", strings.Join(warnings, " ; "))
	}
	return rc
}

func checkStartHosts(hostsPath string, isPrivate bool, gatewayIP string, stdin io.Reader, stdout io.Writer) string {
	raw, err := os.ReadFile(hostsPath)
	if err == nil && HostsMatchIP(string(raw), gatewayIP, ManagedHosts) {
		return ""
	}
	file, isFile := stdin.(*os.File)
	if isPrivate || (isFile && term.IsTerminal(int(file.Fd()))) {
		return "/etc/hosts en retard : mca-platform day0 --update-hosts"
	}
	_, _ = fmt.Fprintln(stdout, "  ⚠ navigateur habituel à remettre à jour : mca-platform day0 --update-hosts ; le démarrage sans terminal continue")
	return ""
}

func (o operation) startGatewayIP(drv drivers.Driver, cfg *FolderConfig) string {
	namespace := DefaultGatewayNS
	if drv.Name() == drivers.PlatformLinuxK3s {
		namespace = "kube-system"
	}
	namespace = o.envValue(cfg.PlatformDir, "GATEWAY_NS", namespace)
	res := o.kubectl(cfg.KubeContext, 8*time.Second, "--cache-dir", DefaultKubeCacheDir,
		"-n", namespace, "get", "svc", "traefik", "-o", "jsonpath={.status.loadBalancer.ingress[0].ip}")
	ip := strings.TrimSpace(res.Stdout)
	if res.Err != nil || net.ParseIP(ip) == nil {
		return ""
	}
	return ip
}

func (o operation) goNoGoCheck(drv drivers.Driver, cfg *FolderConfig, expectedState string, stdin io.Reader, stdout, stderr io.Writer) int {
	var problems []string
	count := o.startArgoStatus(cfg)
	if count > 0 {
		problems = append(problems, fmt.Sprintf("%d application(s) Argo CD pas encore Synced/Healthy", count))
	}
	// Nœuds Ready
	if nRes := o.kubectl(cfg.KubeContext, 10*time.Second, "get", "nodes", "--no-headers"); nRes.Err == nil {
		for _, line := range strings.Split(nRes.Stdout, "\n") {
			f := strings.Fields(line)
			if len(f) >= 2 && f[1] != "Ready" {
				problems = append(problems, "nœud(s) non prêt(s)")
				break
			}
		}
	}
	// IP LoadBalancer Traefik (si joignable) : permet de sonder Forgejo même si /etc/hosts
	// n'a pas pu être mis à jour en mode non-interactif après changement d'IP DHCP Kiac.
	traefikIP := o.startGatewayIP(drv, cfg)
	if traefikIP == "" {
		problems = append(problems, "passerelle du cluster illisible")
	} else {
		hostsPath, _ := o.resolveHostsFile(cfg)
		if msg := checkStartHosts(hostsPath, platformPrivateHosts(cfg, hostsPath), traefikIP, stdin, stdout); msg != "" {
			problems = append(problems, msg)
		}
	}
	// Forgejo HTTP 200 sur l'adresse vérifiée de cette plateforme.
	if traefikIP != "" {
		forgejoHost := o.envValue(cfg.PlatformDir, "FORGEJO_HOST", "forgejo.mca.local")
		address := traefikIP
		if strings.ContainsRune(address, ':') {
			address = "[" + address + "]"
		}
		cRes := o.captureCommand(15*time.Second, nil, nil, "curl", "-s", "-o", "/dev/null", "-m", "15", "-w", "%{http_code}",
			"--resolve", forgejoHost+":80:"+address, "http://"+forgejoHost+"/api/healthz")
		if code := strings.TrimSpace(cRes.Stdout); cRes.Err != nil || code != "200" {
			if code == "" {
				code = "?"
			}
			problems = append(problems, fmt.Sprintf("Forgejo ne répond pas (HTTP %s)", code))
		}
	}
	// Contrôleur paused state
	paused, ok := o.controllerHealthz(cfg.KubeContext)
	if !ok {
		problems = append(problems, "contrôleur injoignable")
	} else {
		if expectedState == "pause" && !paused {
			problems = append(problems, "contrôleur pas en pause")
		}
		if expectedState == "production" && paused {
			problems = append(problems, "contrôleur encore en pause")
		}
	}

	pods := o.kubectl(cfg.KubeContext, 10*time.Second, "get", "pods", "-A", "--no-headers")
	for _, line := range strings.Split(pods.Stdout, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 4 && fields[3] == "Terminating" {
			problems = append(problems, "pod(s) encore Terminating")
			break
		}
	}
	if !day0.ModelResponds(context.Background(), day0CommandRunner{o.commands}, o.envValue(cfg.PlatformDir, "OMLX_BASE_URL", "http://127.0.0.1:1/v1"), 10) {
		_, _ = fmt.Fprintln(stderr, "  ⚠ IA locale arrêtée : lancez oMLX ; les réparations attendront")
	}
	if len(problems) == 0 {
		_, _ = fmt.Fprintf(stdout, "  GO : la plateforme est démarrée (%s).\n", expectedState)
		return 0
	}
	_, _ = fmt.Fprintf(stdout, "  NO-GO : %s\n", strings.Join(problems, " ; "))
	return 1
}

func announcedDuration(seconds *int64, fallback string) string {
	if seconds == nil || *seconds < 0 {
		return fallback
	}
	return fmt.Sprintf("environ %d min (dernière fois : %d min %d s)", (*seconds+59)/60, *seconds/60, *seconds%60)
}

func (o operation) requirePlatformCluster(cfg *FolderConfig, stderr io.Writer) int {
	if !o.hasKubeContext(cfg.KubeContext) {
		_, _ = fmt.Fprintf(stderr, "contexte %s introuvable : la plateforme n'est pas installée (docs/manuals/administrator/quick-start.md).\n", cfg.KubeContext)
		return 1
	}
	if !o.apiResponds(cfg.KubeContext) {
		_, _ = fmt.Fprintln(stderr, "plateforme arrêtée : mca-platform platform start (état : mca-platform platform status).")
		return 1
	}
	if _, rc := o.ownerCheck(cfg, "read", stderr); rc != 0 {
		return rc
	}
	present := o.kubectl(cfg.KubeContext, 6*time.Second, "-n", "mca-system", "get", "secret", "mca-forgejo-token",
		"-o", "go-template={{if .data.token}}present{{end}}")
	if present.Err != nil || strings.TrimSpace(present.Stdout) != "present" {
		_, _ = fmt.Fprintln(stderr, "jeton du contrôleur introuvable (Secret mca-system/mca-forgejo-token) : relancez --finalize.")
		return 1
	}
	return 0
}

func (o operation) runPlatformEnsureStarted(drv drivers.Driver, cfg *FolderConfig, reason, flag string, stdin io.Reader, stdout, stderr io.Writer) int {
	if o.getenv("MCA_DEMARRAGE_EN_COURS") == "1" {
		return 0
	}
	if !o.hasKubeContext(cfg.KubeContext) {
		_, _ = fmt.Fprintln(stderr, "aucun cluster : installer d'abord (mca-platform setup).")
		return 1
	}
	fm := ReadStateFile(o.stateFilePath(cfg.PlatformDir))
	if o.dejaDemarree(cfg.KubeContext, fm) {
		return 0
	}
	if o.getenv("MCA_SANS_DEMARRAGE") == "1" {
		_, _ = fmt.Fprintf(stderr, "cluster injoignable : rien n'est démarré (« %s » abandonnée).\n", reason)
		return 1
	}
	duration := announcedDuration(jsonIntPtr(fm, "duree_demarrage_s"), "5 à 8 min")
	_, _ = fmt.Fprintf(stdout, "  cluster arrêté : je le démarre (durée : %s) — pour : %s\n", duration, reason)
	var startArgs []string
	if flag != "" {
		startArgs = append(startArgs, flag)
	}
	if o.runPlatformStart(drv, cfg, startArgs, stdin, stdout, stderr) != 0 {
		_, _ = fmt.Fprintf(stderr, "démarrage impossible : la commande « %s » n'a pas été lancée.\n", reason)
		return 1
	}
	return 0
}

func loadStringIntMap(cm map[string]string, fm map[string]any, key string) map[string]int {
	out := map[string]int{}
	if cm != nil && cm[key] != "" {
		if err := json.Unmarshal([]byte(cm[key]), &out); err == nil {
			return out
		}
	}
	if raw, ok := fm[key].(map[string]any); ok {
		for k, v := range raw {
			if n, ok := v.(float64); ok {
				out[k] = int(n)
			}
		}
	}
	return out
}

func loadStringBoolMap(cm map[string]string, fm map[string]any, key string) map[string]bool {
	out := map[string]bool{}
	if cm != nil && cm[key] != "" {
		if err := json.Unmarshal([]byte(cm[key]), &out); err == nil {
			return out
		}
	}
	if raw, ok := fm[key].(map[string]any); ok {
		for k, v := range raw {
			if b, ok := v.(bool); ok {
				out[k] = b
			}
		}
	}
	return out
}
