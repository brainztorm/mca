package diagnostichelper

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"

)

// ServiceStatusPair associe le statut et la raison courante d'un service Kubernetes.
type ServiceStatusPair struct {
	Status Status
	Reason string
}

// Diagnostic collecte les observations horodatées et produit le rapport unique.
type Diagnostic struct {
	Env              map[string]string
	Root             string
	Name             string
	Context          string
	Budget           *Budget
	Report           *Report
	Now              float64
	KubeNow          float64
	StartEpoch       *float64
	PodLimit         float64
	ArgoLimit        float64
	Cache            map[string]CmdResult
	State            PlatformState
	Receipt          *InstallationReceipt
	Others           []*InstallationReceipt
	Engine           bool
	API              bool
	Nodes            []string
	Running          []string
	Clusters         []string
	HasClusters      bool
	NodeObjects      []K8sNode
	Pods             []K8sPod
	Services         []K8sWorkload
	Apps             []ArgoApp
	ServiceStates    map[string]ServiceStatusPair
	Gateway          string
	LiveState        LiveConfigData
	ControllerHealth ControllerHealth
	FollowedURL      *string
	Parcours         *string

	// Hooks optionnels pour les tests unitaires.
	RunFn          func(layer, ident string, argv []string, timeout float64, stdin *string, cache bool, env []string) CmdResult
	BridgeFn       func(layer, ident, probe string, args []string, timeout float64) CmdResult
	KubeFn         func(layer, ident string, args ...string) CmdResult
	HTTPFn         func(layer, ident, rawURL, host, method string, data *string, credential string, timeout float64) (*int, json.RawMessage)
	FollowedRepoFn func() *string
	SkipLayers     map[string]bool
}

// NewDiagnostic initialise un diagnostic à partir d'un environnement.
func NewDiagnostic(env map[string]string) *Diagnostic {
	envCopy := make(map[string]string, len(env))
	for k, v := range env {
		envCopy[k] = v
	}
	root := envCopy["MCA_DIAG_ROOT"]
	name, ok := envCopy["CLUSTER_NAME"]
	if !ok {
		name = "mca-cluster"
	}
	ctx := envCopy["CTX"]
	if ctx == "" {
		if kc, ok := envCopy["KUBE_CONTEXT"]; ok {
			ctx = kc
		} else {
			ctx = name + "-context"
		}
	}
	stoppedBudget := ParseNumber(envCopy["MCA_DIAG_BUDGET_STOPPED_S"], 60)
	if stoppedBudget > 60 {
		stoppedBudget = 60
	}
	now := float64(time.Now().UnixNano()) / 1e9
	var startEpoch *float64
	if raw, ok := envCopy["MCA_DIAG_START_EPOCH"]; ok {
		if v, ok := EpochString(raw); ok {
			startEpoch = &v
		}
	}
	report := &Report{
		Plateforme: name,
		Machine:    "inconnue",
		Dossier:    root,
		Date:       Stamp(),
		Parcours:   nil,
		Verdict:    "",
		Complet:    false,
		DureeS:     0,
		Causes:     []string{},
		Constats:   []Constat{},
		NonReleves: []NonReleve{},
	}
	return &Diagnostic{
		Env:           envCopy,
		Root:          root,
		Name:          name,
		Context:       ctx,
		Budget:        NewBudget(stoppedBudget),
		Report:        report,
		Now:           now,
		KubeNow:       now,
		StartEpoch:    startEpoch,
		PodLimit:      ParseNumber(envCopy["PLATEFORME_ATTENTE_PRETS_SECONDES"], 600),
		ArgoLimit:     ParseNumber(envCopy["PLATEFORME_ATTENTE_ARGO_SECONDES"], 240),
		Cache:         map[string]CmdResult{},
		ServiceStates: map[string]ServiceStatusPair{},
	}
}

func (d *Diagnostic) envGet(key, def string) string {
	if v, ok := d.Env[key]; ok {
		return v
	}
	return def
}

// Command construit une solution de type commande sur la machine courante.
func (d *Diagnostic) Command(command string) Solution {
	return Solution{
		Type:  SolutionCommand,
		Texte: fmt.Sprintf("Sur %s, dans %s : %s", d.Report.Machine, shlexQuote(d.Root), command),
	}
}

// Gesture construit une solution de type geste.
func (d *Diagnostic) Gesture(text string) Solution {
	return Solution{
		Type:  SolutionGesture,
		Texte: text,
	}
}

// Add ajoute un constat au rapport en validant l'identifiant dans le catalogue fermé.
func (d *Diagnostic) Add(layer, ident string, status Status, text string, proof any, solutions ...Solution) {
	if !IDs[ident] {
		panic("diagnostichelper: unknown id " + ident)
	}
	if !status.Valid() {
		panic("diagnostichelper: unknown status " + string(status))
	}
	if status == StatusFail && len(solutions) == 0 {
		solutions = []Solution{d.Gesture(ESCALATE)}
	}
	sols := make([]Solution, len(solutions))
	copy(sols, solutions)
	d.Report.Constats = append(d.Report.Constats, Constat{
		Couche:    layer,
		ID:        ident,
		Statut:    status,
		Texte:     text,
		Preuve:    proof,
		Solutions: sols,
		ObserveA:  Stamp(),
	})
}

// Missing enregistre un contrôle non relevé (dédoublonné).
func (d *Diagnostic) Missing(layer, ident, reason string) {
	if !IDs[ident] {
		panic("diagnostichelper: unknown id " + ident)
	}
	val := NonReleve{Couche: layer, ID: ident, Raison: reason}
	for _, e := range d.Report.NonReleves {
		if e == val {
			return
		}
	}
	d.Report.NonReleves = append(d.Report.NonReleves, val)
}

// RunCmd exécute une commande sous Budget avec mise en cache optionnelle.
func (d *Diagnostic) RunCmd(layer, ident string, argv []string, timeout float64, stdin *string, cache bool, env []string) CmdResult {
	if d.RunFn != nil {
		return d.RunFn(layer, ident, argv, timeout, stdin, cache, env)
	}
	key := strings.Join(argv, "\x00")
	if cache {
		if res, ok := d.Cache[key]; ok {
			return res
		}
	}
	res := d.Budget.Run(argv, timeout, stdin, env)
	if res.Incomplet {
		d.Missing(layer, ident, res.Err)
	}
	if cache {
		d.Cache[key] = res
	}
	return res
}

// Kube exécute kubectl avec le contexte de la plateforme (interdit sans VM active, MCA-351).
func (d *Diagnostic) Kube(layer, ident string, args ...string) CmdResult {
	if d.KubeFn != nil {
		return d.KubeFn(layer, ident, args...)
	}
	if len(d.Running) == 0 {
		panic("MCA-351 : aucune commande Kubernetes sans VM")
	}
	argv := append([]string{"kubectl", "--context", d.Context, "--cache-dir", d.envGet("MCA_KUBE_CACHE_DIR", diagnosticKubeCacheDir), "--request-timeout=6s"}, args...)
	return d.RunCmd(layer, ident, argv, 6, nil, true, nil)
}

func isJSONObject(raw []byte) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) > 0 && trimmed[0] == '{'
}

// parseJSONObject vérifie le code 0 et décode la sortie JSON en objet typé.
func (d *Diagnostic) parseJSONObject(res CmdResult, layer, ident string, dst any) (json.RawMessage, bool) {
	if res.Code != 0 {
		d.Missing(layer, ident, fmt.Sprintf("commande en échec, code %d", res.Code))
		return nil, false
	}
	trimmed := bytes.TrimSpace([]byte(res.Out))
	if !json.Valid(trimmed) {
		var tmp any
		err := json.Unmarshal(trimmed, &tmp)
		msg := "JSON invalide"
		if err != nil {
			msg = err.Error()
		}
		d.Missing(layer, ident, msg)
		return nil, false
	}
	if !isJSONObject(trimmed) {
		d.Missing(layer, ident, "schéma inattendu")
		return nil, false
	}
	if dst != nil {
		if err := json.Unmarshal(trimmed, dst); err != nil {
			d.Missing(layer, ident, err.Error())
			return nil, false
		}
	}
	return append(json.RawMessage(nil), trimmed...), true
}

// readJSONObject lit un fichier JSON objet dans dst et retourne le JSON brut.
func (d *Diagnostic) readJSONObject(path, layer, ident string, optional bool, dst any) (json.RawMessage, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			if !optional {
				d.Missing(layer, ident, "fichier absent : "+path)
			}
			return nil, false
		}
		d.Missing(layer, ident, "lecture impossible : "+err.Error())
		return nil, false
	}
	trimmed := bytes.TrimSpace(raw)
	if !json.Valid(trimmed) {
		var tmp any
		jErr := json.Unmarshal(trimmed, &tmp)
		msg := "JSON invalide"
		if jErr != nil {
			msg = jErr.Error()
		}
		d.Missing(layer, ident, "lecture impossible : "+msg)
		return nil, false
	}
	if !isJSONObject(trimmed) {
		d.Missing(layer, ident, "lecture impossible : objet JSON attendu")
		return nil, false
	}
	if dst != nil {
		if err := json.Unmarshal(trimmed, dst); err != nil {
			d.Missing(layer, ident, "lecture impossible : "+err.Error())
			return nil, false
		}
	}
	return append(json.RawMessage(nil), trimmed...), true
}

// HTTP effectue une requête HTTP bornée via curl (avec --resolve et -K - si credential).
func (d *Diagnostic) HTTP(layer, ident, rawURL, host, method string, data *string, credential string, timeout float64) (*int, json.RawMessage) {
	if d.HTTPFn != nil {
		return d.HTTPFn(layer, ident, rawURL, host, method, data, credential, timeout)
	}
	if method == "" {
		method = "GET"
	}
	argv := []string{"curl", "-sS", "--noproxy", "*", "--connect-timeout", "2", "-m", strconv.FormatFloat(timeout, 'f', -1, 64),
		"-w", "\n%{http_code}", "-X", method}
	if host != "" {
		argv = append(argv, "--resolve", host+":80:"+d.Gateway)
	}
	if data != nil {
		argv = append(argv, "-H", "Content-Type: application/json", "--data-binary", *data)
	}
	var config *string
	if credential != "" {
		raw, err := os.ReadFile(credential)
		if err != nil {
			z := 0
			return &z, nil
		}
		key := strings.TrimSpace(string(raw))
		if key == "" || strings.ContainsAny(key, "\r\n\"\\") {
			z := 0
			return &z, nil
		}
		cfg := "header = \"Authorization: Bearer " + key + "\"\n"
		config = &cfg
		argv = append(argv, "-K", "-")
	}
	argv = append(argv, rawURL)
	res := d.RunCmd(layer, ident, argv, timeout+0.2, config, false, nil)
	if res.Incomplet && strings.Contains(res.Err, "budget global") {
		return nil, nil
	}
	idx := strings.LastIndexByte(res.Out, '\n')
	if idx < 0 {
		z := 0
		return &z, nil
	}
	body := bytes.TrimSpace([]byte(res.Out[:idx]))
	codeStr := res.Out[idx+1:]
	code, err := strconv.Atoi(strings.TrimSpace(codeStr))
	if err != nil {
		z := 0
		return &z, nil
	}
	if len(body) == 0 || !json.Valid(body) {
		return &code, nil
	}
	return &code, append(json.RawMessage(nil), body...)
}

func jsonTruthy(raw json.RawMessage) bool {
	t := bytes.TrimSpace(raw)
	if len(t) == 0 {
		return false
	}
	if bytes.Equal(t, []byte("null")) || bytes.Equal(t, []byte("false")) ||
		bytes.Equal(t, []byte(`""`)) || bytes.Equal(t, []byte("0")) ||
		bytes.Equal(t, []byte("0.0")) || bytes.Equal(t, []byte("[]")) ||
		bytes.Equal(t, []byte("{}")) {
		return false
	}
	var f float64
	if err := json.Unmarshal(t, &f); err == nil {
		return f != 0
	}
	return true
}

func orderedObjectKeys(raw []byte) []string {
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return nil
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return nil
	}
	var keys []string
	for dec.More() {
		kTok, err := dec.Token()
		if err != nil {
			break
		}
		if k, ok := kTok.(string); ok {
			keys = append(keys, k)
		}
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			break
		}
	}
	return keys
}

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func nonNilReceipts(s []*InstallationReceipt) []*InstallationReceipt {
	if s == nil {
		return []*InstallationReceipt{}
	}
	return s
}

func nonNilIngress(s []K8sServiceIngress) []K8sServiceIngress {
	if s == nil {
		return []K8sServiceIngress{}
	}
	return s
}

// MachineLayer observe le Mac, l'état mémorisé, les reçus, l'espace libre et le redémarrage.
func (d *Diagnostic) MachineLayer() {
	if d.SkipLayers["machine_layer"] {
		return
	}
	machine := d.RunCmd("Mac", "etat", []string{"scutil", "--get", "LocalHostName"}, 6, nil, true, nil)
	if machine.Code == 0 && strings.TrimSpace(machine.Out) != "" {
		d.Report.Machine = strings.TrimSpace(machine.Out)
	}
	statePath := d.envGet("MCA_STATE_FILE", filepath.Join(d.Root, ".local", "state", "mca-state.json"))
	var st PlatformState
	if _, ok := d.readJSONObject(statePath, "état", "etat", true, &st); ok {
		d.State = st
	} else {
		d.State = PlatformState{}
	}

	receiptPath := d.Env["MCA_DIAG_RECEIPT"]
	var receipt *InstallationReceipt
	if receiptPath != "" {
		var r InstallationReceipt
		if raw, ok := d.readJSONObject(receiptPath, "dossier", "autre-dossier", true, &r); ok {
			r.Raw = raw
			receipt = &r
		}
	}
	if receipt != nil && (receipt.Directory != d.Root || receipt.Platform != d.Name || receipt.Context != d.Context) {
		dirText := receipt.Directory
		if dirText == "" {
			dirText = "None"
		}
		d.Add("dossier", "autre-dossier", StatusPending, "Ce dossier lit une autre installation.",
			receipt, d.Gesture(fmt.Sprintf("Lancer les commandes depuis le dossier %s sur %s.",
				dirText, d.Report.Machine)))
	}
	d.Receipt = receipt

	var candidates []string
	globbed, _ := filepath.Glob(filepath.Join(filepath.Dir(d.Root), "mca*", ".local", "state", "platform-installation.json"))
	sort.Strings(globbed)
	candidates = append(candidates, globbed...)
	d.Others = nil
	seenCand := map[string]bool{}
	resolvedRoot := resolvePath(d.Root)
	for _, cand := range candidates {
		if seenCand[cand] {
			continue
		}
		seenCand[cand] = true
		candRoot := filepath.Dir(filepath.Dir(filepath.Dir(cand)))
		if resolvePath(candRoot) == resolvedRoot {
			continue
		}
		var other InstallationReceipt
		if raw, ok := d.readJSONObject(cand, "dossier", "autre-plateforme-sur-ce-mac", true, &other); ok {
			other.Raw = raw
			d.Others = append(d.Others, &other)
		}
	}

	free := d.probe("Mac", "place-disque", "libre", nil, 10)
	gb, err := strconv.ParseFloat(strings.TrimSpace(free.Out), 64)
	if err != nil || math.IsNaN(gb) {
		d.Missing("Mac", "place-disque", "espace libre illisible")
	} else {
		if gb < ParseNumber(d.Env["MAC_FREE_WARN_GB"], 50) {
			d.Add("Mac", "place-disque", StatusPending, "Place libre faible sur le Mac.",
				FreeDiskProof{GoLibres: JSONFloat(gb)},
				d.Gesture("Libérer de la place sur ce Mac ; si les machines tournent : "+TRIM))
		}
	}

	boot := d.RunCmd("Mac", "mac-redemarre", []string{"sysctl", "-n", "kern.boottime"}, 6, nil, true, nil)
	if m := bootSecRe.FindStringSubmatch(boot.Out); m != nil {
		bootSec, _ := strconv.ParseInt(m[1], 10, 64)
		prevRaw := d.State.Quand
		if !jsonTruthy(prevRaw) {
			prevRaw = d.State.Depuis
		}
		if prev, ok := EpochRaw(prevRaw); ok && prev != 0 && float64(bootSec) > prev {
			d.Add("Mac", "mac-redemarre", StatusInfo, "Le Mac a redémarré depuis le dernier état mémorisé.",
				BootProof{DemarrageMac: bootSec, EtatMemorise: JSONFloat(prev)})
		}
	}
	if d.State.DemarrageInacheve {
		d.Add("machines", "demarrage-inacheve", StatusFail, "Le dernier démarrage est resté inachevé.",
			UnfinishedStartProof{DemarrageInacheve: true}, d.Command(START))
	}
}

// EngineLayer observe le moteur container, les machines et l'inventaire kiac.
func (d *Diagnostic) EngineLayer() {
	if d.SkipLayers["engine_layer"] {
		return
	}
	engine := d.RunCmd("moteur", "moteur-arrete", []string{"container", "system", "status"}, 6, nil, true, nil)
	stopped := d.State.Arretee != nil && *d.State.Arretee
	d.Engine = engine.Code == 0
	if !d.Engine {
		st := StatusFail
		if stopped {
			st = StatusInfo
		}
		d.Add("moteur", "moteur-arrete", st, "Le moteur container est arrêté.",
			CmdOutputProof{Code: engine.Code, Sortie: engine.Out + engine.Err},
			d.Command(START), d.Command("kiac doctor --fix && "+START))
	}
	allNodes := d.RunCmd("machines", "machines-arretees", []string{"container", "list", "-a", "-q"}, 6, nil, true, nil)
	var runningRes *CmdResult
	if d.Engine {
		r := d.RunCmd("machines", "machines-arretees", []string{"container", "list", "-q"}, 6, nil, true, nil)
		runningRes = &r
	}
	pat := regexp.MustCompile(`^kiac-` + regexp.QuoteMeta(d.Name) + `-(control-plane|worker-[0-9]+)$`)
	d.Nodes = nil
	if allNodes.Code == 0 {
		for _, n := range splitLines(allNodes.Out) {
			if pat.MatchString(n) {
				d.Nodes = append(d.Nodes, n)
			}
		}
	}
	d.Running = nil
	if runningRes != nil && runningRes.Code == 0 {
		for _, n := range splitLines(runningRes.Out) {
			if pat.MatchString(n) {
				d.Running = append(d.Running, n)
			}
		}
	}
	d.Clusters = nil
	d.HasClusters = false
	if d.Engine {
		inv := d.RunCmd("kiac", "kiac-muet", []string{"kiac", "get", "clusters"}, 20, nil, true, nil)
		if inv.Code != 0 {
			d.Add("kiac", "kiac-muet", StatusFail, "kiac ne fournit pas son inventaire.",
				CmdOutputProof{Code: inv.Code, Sortie: inv.Err},
				d.Command("kiac doctor --fix && "+START))
		} else {
			d.HasClusters = true
			d.Clusters = []string{}
			for _, line := range splitLines(inv.Out) {
				fields := strings.FieldsFunc(line, unicode.IsSpace)
				if len(fields) > 0 {
					d.Clusters = append(d.Clusters, fields[0])
				}
			}
		}
	}
	if !d.Engine || !d.HasClusters {
		doctor := d.RunCmd("kiac", "kiac-muet", []string{"kiac", "doctor"}, 15, nil, true, nil)
		d.Add("kiac", "kiac-muet", StatusInfo, "Contrôles locaux de kiac, sans réparation.",
			CmdOutputProof{Code: doctor.Code, Sortie: doctor.Out + doctor.Err})
	}

	inClusters := func(target string) bool {
		for _, c := range d.Clusters {
			if c == target {
				return true
			}
		}
		return false
	}

	if d.Receipt == nil && len(d.Others) > 0 {
		dirText := d.Others[0].Directory
		if dirText == "" {
			dirText = "None"
		}
		d.Add("dossier", "autre-plateforme-sur-ce-mac", StatusFail, "Une autre plateforme MCA existe sur ce Mac.",
			nonNilReceipts(d.Others), d.Gesture("Lancer "+START+" depuis le dossier "+dirText+" sur "+d.Report.Machine+"."))
	} else if d.Receipt == nil && d.HasClusters && !inClusters(d.Name) {
		hasOtherMCA := false
		for _, c := range d.Clusters {
			if strings.HasPrefix(c, "mca-") {
				hasOtherMCA = true
				break
			}
		}
		if hasOtherMCA {
			d.Add("dossier", "autre-plateforme-sur-ce-mac", StatusFail, "Une autre plateforme MCA est connue de kiac.",
				nonNilStrings(d.Clusters),
				d.Gesture("Utiliser le dossier de cette plateforme sur ce Mac ; installer séparément seulement si voulu."))
		} else {
			d.Add("dossier", "aucune-plateforme", StatusFail, "Aucune installation dans ce dossier ni voisine détectée.",
				NoPlatformProof{Recu: "absent", Inventaire: nonNilStrings(d.Clusters)},
				d.Command("mca-platform setup"))
		}
	} else if d.Receipt == nil && !d.Engine {
		d.Missing("dossier", "aucune-plateforme", "absence de reçu ; inventaire et contexte non relus moteur arrêté, absence non prouvée")
	}

	if d.Receipt != nil && d.HasClusters && !inClusters(d.Name) && len(d.Nodes) == 0 && allNodes.Code == 0 {
		sols := []Solution{d.Gesture("Après accord pour nettoyer ou réinstaller ce dossier : mca-platform teardown puis mca-platform setup.")}
		var folders []string
		for _, o := range d.Others {
			if o.Directory != "" {
				folders = append(folders, o.Directory)
			}
		}
		if len(folders) > 0 {
			sols = append([]Solution{d.Gesture("Utiliser la plateforme présente sur ce Mac depuis son dossier : " + strings.Join(folders, ", ") + ".")}, sols...)
		}
		d.Add("kiac", "cluster-disparu", StatusFail, "Un reçu local existe, mais kiac ne connaît plus le cluster et aucune de ses machines n’existe.",
			ClusterDisappearedProof{
				Recu:              d.Receipt,
				Kiac:              nonNilStrings(d.Clusters),
				AutresPlateformes: nonNilReceipts(d.Others),
				Dossiers:          nonNilStrings(folders),
			},
			sols...)
	} else if len(d.Running) == 0 {
		ident := "machines-arretees"
		st := StatusFail
		if stopped {
			ident = "arretee-par-arreter"
			st = StatusInfo
		}
		d.Add("machines", ident, st, "Aucune machine de cette plateforme en marche.",
			MachinesStoppedProof{Machines: nonNilStrings(d.Nodes), Arretee: stopped}, d.Command(START))
	} else if !sameStringSet(d.Running, d.Nodes) {
		d.Add("machines", "machines-partielles", StatusFail, "Une partie seulement des machines tourne.",
			MachinesPartialProof{Existantes: nonNilStrings(d.Nodes), EnMarche: nonNilStrings(d.Running)}, d.Command(START))
	}

	if d.HasClusters && inClusters(d.Name) && len(d.Nodes) == 0 && allNodes.Code == 0 {
		d.Add("machines", "machines-absentes", StatusFail, "kiac connaît le cluster, mais ses machines ont disparu.",
			MachinesMissingProof{Cluster: d.Name},
			d.Gesture("Après accord pour recréer cette plateforme, lancer mca-platform setup dans son dossier."))
	}
}

func sameStringSet(a, b []string) bool {
	ma := map[string]bool{}
	mb := map[string]bool{}
	for _, x := range a {
		ma[x] = true
	}
	for _, x := range b {
		mb[x] = true
	}
	if len(ma) != len(mb) {
		return false
	}
	for k := range ma {
		if !mb[k] {
			return false
		}
	}
	return true
}

// APILayer sonde le contexte kube, /readyz, l'horloge control-plane, les objets Kubernetes et les disques fantômes.
func (d *Diagnostic) APILayer() {
	if d.SkipLayers["api_layer"] {
		return
	}
	if len(d.Running) == 0 {
		pairs := [][2]string{
			{"Kubernetes", "api-injoignable"}, {"Kubernetes", "pods-en-echec"},
			{"passerelle", "passerelle-sans-adresse"}, {"services", "service-pas-pret"},
			{"services", "forgejo-injoignable"}, {"services", "woodpecker-injoignable"},
			{"services", "sonarqube-injoignable"}, {"services", "argocd-injoignable"},
			{"services", "argo-pas-synchronise"}, {"Kubernetes", "noeud-pas-pret"},
			{"contrôleur", "controleur-pas-pret"}, {"voisines", "plateformes-du-mac"},
		}
		for _, p := range pairs {
			d.Missing(p[0], p[1], "machines arrêtées : aucune commande Kubernetes (MCA-351)")
		}
		return
	}

	runBudget := ParseNumber(d.Env["MCA_DIAG_BUDGET_RUNNING_S"], 120)
	if runBudget > 120 {
		runBudget = 120
	}
	d.Budget.Deadline = d.Budget.Started.Add(time.Duration(runBudget * float64(time.Second)))

	contexts := d.Kube("kiac", "contexte-absent", "config", "get-contexts", "-o", "name")
	ctxLines := splitLines(contexts.Out)
	hasCtx := false
	for _, l := range ctxLines {
		if l == d.Context {
			hasCtx = true
			break
		}
	}
	if contexts.Code == 0 && !hasCtx {
		d.Add("kiac", "contexte-absent", StatusFail, "Le contexte de cette plateforme manque.",
			ContextMissingProof{Contexte: d.Context}, d.Command(START))
	}
	inClusters := false
	for _, c := range d.Clusters {
		if c == d.Name {
			inClusters = true
			break
		}
	}
	if d.HasClusters && !inClusters && hasCtx {
		d.Add("kiac", "cluster-disparu", StatusFail, "Le contexte existe, mais kiac ne connaît plus le cluster.",
			ClusterContextDisappearedProof{Contexte: d.Context, Kiac: nonNilStrings(d.Clusters)},
			d.Gesture("Après accord pour recréer cette plateforme : mca-platform setup dans son dossier."))
	}

	readyz := d.Kube("Kubernetes", "api-injoignable", "get", "--raw", "/readyz")
	d.API = readyz.Code == 0
	if !d.API {
		view := d.Kube("Kubernetes", "api-injoignable", "config", "view", "--minify", "-o", "jsonpath={.clusters[0].cluster.server}")
		server := strings.TrimSpace(view.Out)
		code := 0
		if apiServerRe.MatchString(server) {
			cRes := d.RunCmd("Kubernetes", "api-injoignable", []string{"curl", "-sk", "--noproxy", "*", "-m", "5", "-o", "/dev/null", "-w", "%{http_code}", server + "/healthz"}, 6, nil, true, nil)
			if n, err := strconv.Atoi(cRes.Out); err == nil && cRes.Out != "" {
				code = n
			}
		}
		blocked := strings.Contains(strings.ToLower(readyz.Out+readyz.Err), "no route to host") && (code == 200 || code == 401)
		if blocked {
			d.Add("Kubernetes", "api-bloquee-par-macos", StatusFail, "macOS bloque cet accès Kubernetes.",
				APIUnreachableProof{Kubectl: readyz.Err, HealthzHTTP: code, Serveur: server},
				d.Gesture("Réglages Système → Confidentialité et sécurité → Réseau local : autoriser le terminal, le quitter par Cmd+Q et le rouvrir."))
		} else {
			d.Add("Kubernetes", "api-injoignable", StatusFail, "L’API Kubernetes ne répond pas.",
				APIUnreachableProof{Kubectl: readyz.Err, HealthzHTTP: code, Serveur: server},
				d.Command(START))
		}
		for _, p := range [][2]string{
			{"Kubernetes", "pods-en-echec"}, {"services", "service-pas-pret"},
			{"contrôleur", "images-decalees"}, {"gouvernance", "gouvernance"},
		} {
			d.Missing(p[0], p[1], "API injoignable")
		}
		return
	}

	owner := d.probe("dossier", "autre-dossier", "owner", nil, 10)
	if strings.TrimSpace(owner.Err) != "" {
		d.Add("dossier", "autre-dossier", StatusPending, "Le contrôle de propriété signale un autre dossier.",
			strings.TrimSpace(owner.Err),
			d.Gesture("Lancer les commandes depuis le dossier d’installation nommé dans cette preuve."))
	}

	cp := ""
	for _, n := range d.Running {
		if strings.HasSuffix(n, "-control-plane") {
			cp = n
			break
		}
	}
	if cp != "" {
		clock := d.RunCmd("Mac", "horloge-decalee", []string{"container", "exec", cp, "date", "+%s"}, 6, nil, true, nil)
		if v, ok := EpochString(strings.TrimSpace(clock.Out)); clock.Code == 0 && ok {
			d.KubeNow = v
			d.Clock("control-plane", d.KubeNow)
		} else {
			d.Missing("Mac", "horloge-decalee", "horloge control-plane illisible ; âge Kubernetes référencé au Mac")
		}
	}

	d.NodeObjects = fetchK8sList[K8sNode](d, "Kubernetes", "noeud-pas-pret", "get", "nodes", "-o", "json")
	d.Pods = fetchK8sList[K8sPod](d, "Kubernetes", "pods-en-echec", "get", "pods", "-A", "-o", "json")
	d.Services = fetchK8sList[K8sWorkload](d, "services", "service-pas-pret", "get", "deployments,statefulsets", "-A", "-o", "json")
	d.Apps = fetchK8sList[ArgoApp](d, "services", "argo-pas-synchronise", "-n", "argocd", "get", "applications", "-o", "json")

	for _, node := range d.NodeObjects {
		var bad []K8sCondition
		hasDisk := false
		for _, c := range node.Status.Conditions {
			if (c.Type == "Ready" && c.Status != "True") ||
				((c.Type == "DiskPressure" || c.Type == "MemoryPressure" || c.Type == "PIDPressure" || c.Type == "NetworkUnavailable") && c.Status == "True") {
				bad = append(bad, c)
				if c.Type == "DiskPressure" {
					hasDisk = true
				}
			}
		}
		if len(bad) > 0 {
			cmd := RESTART
			if hasDisk {
				cmd = TRIM
			}
			d.Add("Kubernetes", "noeud-pas-pret", StatusFail, "Un nœud n’est pas prêt ou manque de ressources.",
				NodeNotReadyProof{Noeud: node.Metadata.Name, Conditions: bad},
				d.Command(cmd))
		}
	}

	phantom := d.probe("Kubernetes", "disque-fantome", "fantome", d.Running, 10)
	if phantom.Code != 0 {
		d.Missing("Kubernetes", "disque-fantome", "allocation ou usage d’au moins un disque illisible")
	}
	warnGB := ParseNumber(d.Env["PHANTOM_WARN_GB"], 50)
	for _, line := range splitLines(phantom.Out) {
		node, val, sep := strings.Cut(line, "\t")
		if sep && ParseNumber(val, 0) > warnGB {
			d.Add("Kubernetes", "disque-fantome", StatusPending, "Le disque alloué au Mac dépasse l’espace utilisé dans la VM.",
				PhantomDiskProof{Noeud: node, GoFantomes: JSONFloat(ParseNumber(val, 0))}, d.Command(TRIM))
		}
	}
}

func fetchK8sList[T any](d *Diagnostic, layer, ident string, args ...string) []T {
	var envelope struct {
		Items json.RawMessage `json:"items"`
	}
	if _, ok := d.parseJSONObject(d.Kube(layer, ident, args...), layer, ident, &envelope); !ok {
		d.Missing(layer, ident, "liste items absente ou illisible")
		return nil
	}
	trimmed := bytes.TrimSpace(envelope.Items)
	if len(trimmed) == 0 || trimmed[0] != '[' {
		d.Missing(layer, ident, "liste items absente ou illisible")
		return nil
	}
	var rawItems []json.RawMessage
	if err := json.Unmarshal(trimmed, &rawItems); err != nil {
		d.Missing(layer, ident, "liste items absente ou illisible")
		return nil
	}
	out := make([]T, 0, len(rawItems))
	for _, raw := range rawItems {
		if !isJSONObject(raw) {
			d.Missing(layer, ident, "liste items absente ou illisible")
			return nil
		}
		var item T
		if err := json.Unmarshal(raw, &item); err != nil {
			d.Missing(layer, ident, "liste items absente ou illisible")
			return nil
		}
		out = append(out, item)
	}
	return out
}

// Clock vérifie l'écart d'horloge avec une source distante ou le control-plane.
func (d *Diagnostic) Clock(source string, remote float64) {
	now := float64(time.Now().UnixNano()) / 1e9
	skew := remote - now
	if math.Abs(skew) > ParseNumber(d.Env["DIAG_CLOCK_SKEW_WARN_S"], 60) {
		ref := "sans effet sur les dates Kubernetes"
		sol := d.Gesture("Sur les deux Mac, resynchroniser la date et l’heure automatiques dans Réglages Système.")
		if source == "control-plane" {
			ref = "control-plane"
			sol = d.Command(RESTART)
		}
		d.Add("Mac", "horloge-decalee", StatusPending, "Les horloges diffèrent après veille ou redémarrage.",
			ClockSkewProof{Source: source, EcartS: JSONFloat(math.Round(skew*100) / 100), Reference52: ref}, sol)
	}
}

func (d *Diagnostic) podsFor(service K8sWorkload) []K8sPod {
	labels := service.Spec.Selector.MatchLabels
	if len(labels) == 0 {
		return nil
	}
	ns := service.Metadata.Namespace
	var out []K8sPod
	for _, p := range d.Pods {
		if p.Metadata.Namespace != ns {
			continue
		}
		match := true
		for k, v := range labels {
			if pv, ok := p.Metadata.Labels[k]; !ok || pv != v {
				match = false
				break
			}
		}
		if match {
			out = append(out, p)
		}
	}
	return out
}

func (d *Diagnostic) timeState(pods []K8sPod) (Status, string) {
	return Temporal(pods, d.KubeNow, d.PodLimit, d.StartEpoch)
}

func (d *Diagnostic) podSolutions(pods []K8sPod, status Status) []Solution {
	if status != StatusFail {
		return []Solution{d.Gesture("Laisser le démarrage en cours se terminer.")}
	}
	serializedBytes, _ := json.Marshal(pods)
	serialized := string(serializedBytes)
	if (strings.Contains(serialized, "ErrImageNeverPull") || strings.Contains(serialized, "ImagePullBackOff") || strings.Contains(serialized, "ErrImagePull")) &&
		strings.Contains(serialized, "docker.io/local/") {
		return []Solution{d.Command(SYNC)}
	}
	if strings.Contains(serialized, "Insufficient") || strings.Contains(serialized, "OOMKilled") {
		return []Solution{d.Gesture("Libérer de la mémoire ou des ressources sur les nœuds nommés ; faire corriger leurs limites par un agent avec ce relevé.")}
	}
	return []Solution{d.Gesture(ESCALATE)}
}

// ServicesLayer observe ConfigMaps, pods, Deployments/StatefulSets, passerelle Traefik, endpoints HTTP et Argo CD.
func (d *Diagnostic) ServicesLayer() {
	if d.SkipLayers["services_layer"] || !d.API {
		return
	}
	liveData := map[string]string{}
	resCM := d.Kube("services", "services-laisses-arretes", "-n", "mca-system", "get", "configmap", "mca-plateforme-etat", "--ignore-not-found", "-o", "json")
	if strings.TrimSpace(resCM.Out) != "" {
		var cm struct {
			Data map[string]string `json:"data"`
		}
		if _, ok := d.parseJSONObject(resCM, "services", "services-laisses-arretes", &cm); ok && cm.Data != nil {
			liveData = cm.Data
		}
	}
	liveState := parseLiveConfigData(liveData)
	d.LiveState = liveState
	if liveState.Replicas != "" || liveState.ArreteePar != "" {
		var repPtr, arrPtr *string
		if liveState.HasReplicas {
			v := liveState.Replicas
			repPtr = &v
		}
		if liveState.HasArreteePar {
			v := liveState.ArreteePar
			arrPtr = &v
		}
		d.Add("services", "services-laisses-arretes", StatusFail, "Des services sont encore mémorisés comme arrêtés.",
			ServicesStoppedProof{Replicas: repPtr, ArreteePar: arrPtr},
			d.Command(START))
	}

	for _, pod := range d.Pods {
		if pod.Status.Phase == "Succeeded" {
			continue
		}
		isJob := false
		for _, o := range pod.Metadata.OwnerReferences {
			if o.Kind == "Job" {
				isJob = true
				break
			}
		}
		if isJob {
			continue
		}
		ns := pod.Metadata.Namespace
		name := pod.Metadata.Name
		if pod.Metadata.DeletionTimestamp != "" {
			d.Add("Kubernetes", "pods-bloques", StatusPending, "Un pod est en terminaison.",
				PodBlockedProof{Namespace: ns, Pod: name},
				d.Command(fmt.Sprintf("kubectl --context %s -n %s delete pod %s --grace-period=0 --force",
					shlexQuote(d.Context), shlexQuote(ns), shlexQuote(name))))
		} else if !podReady(pod) {
			st, reason := d.timeState([]K8sPod{pod})
			ident := "pods-en-demarrage"
			if st == StatusFail && strings.Contains(reason, "erreur courante") {
				ident = "pods-en-echec"
			}
			d.Add("Kubernetes", ident, st, reason,
				PodUnreadyProof{Namespace: ns, Pod: name, Raison: reason},
				d.podSolutions([]K8sPod{pod}, st)...)
		}
	}

	platformNS := map[string]bool{
		"mca-system": true, "mca-ci": true, "forgejo": true, "woodpecker": true,
		"sonarqube": true, "argocd": true, "kiac-gateway": true, "kube-system": true,
	}

	for _, svc := range d.Services {
		name := svc.Metadata.Name
		ns := svc.Metadata.Namespace
		pods := d.podsFor(svc)
		wanted := 1
		if svc.Spec.Replicas != nil {
			wanted = *svc.Spec.Replicas
			if wanted < 0 {
				wanted = 0
			}
		}
		ready := svc.Status.ReadyReplicas
		if ready < 0 {
			ready = 0
		}
		containers := svc.Spec.Template.Spec.Containers
		if wanted == 0 && svc.Kind == "Deployment" && !platformNS[ns] && len(containers) > 0 {
			allUnpromoted := true
			for _, c := range containers {
				if !strings.HasSuffix(c.Image, ":unpromoted") {
					allUnpromoted = false
					break
				}
			}
			if allUnpromoted {
				continue
			}
		}
		controller := name == "mca-controller" && ns == "mca-system"
		allPodsReady := true
		for _, p := range pods {
			if !podReady(p) {
				allPodsReady = false
				break
			}
		}
		if wanted > 0 && ready >= wanted && allPodsReady {
			d.ServiceStates[name] = ServiceStatusPair{Status: StatusOK, Reason: "service prêt"}
			continue
		}
		var severity Status
		var reason string
		var sols []Solution
		if wanted == 0 {
			severity, reason = StatusFail, "service mis à zéro réplica sans arrêt expliqué"
			sols = []Solution{d.Command(START)}
		} else {
			severity, reason = d.timeState(pods)
			sols = d.podSolutions(pods, severity)
		}
		d.ServiceStates[name] = ServiceStatusPair{Status: severity, Reason: reason}
		layer := "services"
		ident := "service-pas-pret"
		if controller {
			layer = "contrôleur"
			ident = "controleur-pas-pret"
		}
		d.Add(layer, ident, severity, name+" : "+reason,
			ServiceUnreadyProof{Namespace: ns, Service: name, Requis: wanted, Prets: ready, Raison: reason},
			sols...)
	}

	gwRes := d.Kube("passerelle", "passerelle-sans-adresse", "-n", "kiac-gateway", "get", "service", "traefik", "-o", "json")
	var gwVal K8sService
	_, gwOK := d.parseJSONObject(gwRes, "passerelle", "passerelle-sans-adresse", &gwVal)
	ingress := gwVal.Status.LoadBalancer.Ingress
	d.Gateway = ""
	for _, item := range ingress {
		if item.IP != "" {
			d.Gateway = item.IP
			break
		}
	}
	if d.Gateway == "" {
		if gwOK {
			d.Add("passerelle", "passerelle-sans-adresse", StatusFail, "Traefik n’a pas d’adresse.",
				GatewayProof{Ingress: nonNilIngress(ingress)}, d.Command(RESTART))
		}
		for _, ep := range []string{"forgejo", "woodpecker", "sonarqube", "argocd"} {
			d.Missing("services", ep+"-injoignable", "passerelle sans adresse")
		}
	} else {
		d.HostsLayer()
		endpoints := [][3]string{
			{"forgejo", "/api/healthz", "forgejo"},
			{"woodpecker", "/healthz", "woodpecker-server"},
			{"sonarqube", "/api/system/status", "sonarqube-sonarqube"},
			{"argocd", "/healthz", "argocd-server"},
		}
		for _, ep := range endpoints {
			endpoint, path, svcName := ep[0], ep[1], ep[2]
			host := d.envGet(strings.ToUpper(endpoint)+"_HOST", endpoint+".mca.local")
			codePtr, body := d.HTTP("services", endpoint+"-injoignable", "http://"+host+path, host, "GET", nil, "", 3)
			codeInt := -1
			if codePtr != nil {
				codeInt = *codePtr
			}
			okCode := codeInt == 200 || (endpoint == "woodpecker" && codeInt == 204)
			sonarBad := false
			if endpoint == "sonarqube" {
				var sonarPayload struct {
					Status string `json:"status"`
				}
				sonarBad = !isJSONObject(body) || json.Unmarshal(body, &sonarPayload) != nil || sonarPayload.Status != "UP"
			}
			if !okCode || sonarBad {
				st, hasSt := d.ServiceStates[svcName]
				severity, reason := StatusFail, "service prêt mais accès web indisponible"
				if hasSt && st.Status != StatusOK {
					severity, reason = st.Status, st.Reason
				}
				var sol Solution
				if severity == StatusFail {
					sol = d.Command(RESTART)
				} else {
					sol = d.Gesture("Laisser le démarrage en cours se terminer.")
				}
				d.Add("services", endpoint+"-injoignable", severity, endpoint+" : "+reason,
					EndpointProof{URL: "http://" + host + path, Adresse: d.Gateway, HTTP: codePtr, Raison: reason},
					sol)
			}
		}
	}

	for _, app := range d.Apps {
		statusRaw := app.Status
		if !isJSONObject(statusRaw) {
			statusRaw = json.RawMessage("{}")
		}
		var status ArgoStatus
		_ = json.Unmarshal(statusRaw, &status)
		if status.Sync.Status == "Synced" && status.Health.Status == "Healthy" {
			continue
		}
		hasErr := false
		for _, c := range status.Conditions {
			if strings.HasSuffix(c.Type, "Error") {
				hasErr = true
				break
			}
		}
		if status.Health.Status == "Degraded" || status.OperationState.Phase == "Error" || status.OperationState.Phase == "Failed" {
			hasErr = true
		}
		var origins []float64
		for _, c := range status.Conditions {
			if v, ok := EpochRaw(c.LastTransitionTime); ok {
				origins = append(origins, v)
			}
		}
		if d.StartEpoch != nil {
			origins = append(origins, *d.StartEpoch)
		}
		var elapsedPtr *JSONFloat
		var elapsedF float64
		hasElapsed := false
		if len(origins) > 0 {
			mx := origins[0]
			for _, o := range origins[1:] {
				if o > mx {
					mx = o
				}
			}
			elapsedF = d.KubeNow - mx
			if elapsedF < 0 {
				elapsedF = 0
			}
			jf := JSONFloat(elapsedF)
			elapsedPtr = &jf
			hasElapsed = true
		}
		var severity Status
		var reason string
		if hasErr {
			severity, reason = StatusFail, "erreur courante Argo CD"
		} else if hasElapsed && elapsedF >= d.ArgoLimit {
			severity, reason = StatusFail, "démarrage trop long, convergence Argo CD indisponible"
		} else {
			severity, reason = StatusPending, "convergence en cours"
			if !hasElapsed {
				reason += " ; durée inconnue"
			}
		}
		name := app.Metadata.Name
		sol := d.Gesture("Laisser Argo CD terminer sa convergence.")
		if severity == StatusFail {
			sol = d.Command(fmt.Sprintf("kubectl --context %s -n argocd annotate application %s argocd.argoproj.io/refresh=hard --overwrite",
				shlexQuote(d.Context), shlexQuote(name)))
		}
		d.Add("services", "argo-pas-synchronise", severity, name+" : "+reason,
			ArgoProof{Application: name, Etat: statusRaw, DureeS: elapsedPtr, DelaiS: JSONFloat(d.ArgoLimit)}, sol)
	}
}

// HostsLayer vérifie que les noms locaux visent la passerelle courante.
func (d *Diagnostic) HostsLayer() {
	systemHosts := d.envGet("MCA_DIAG_SYSTEM_HOSTS_FILE", "/etc/hosts")
	hostsPath := d.envGet("MCA_MAC_HOSTS_FILE", systemHosts)
	raw, err := os.ReadFile(hostsPath)
	if err != nil {
		d.Missing("passerelle", "noms-du-mac-en-retard", "fichier de noms illisible")
		return
	}
	var entries [][]string
	for _, line := range splitLines(string(raw)) {
		before, _, _ := strings.Cut(line, "#")
		entries = append(entries, strings.FieldsFunc(before, unicode.IsSpace))
	}
	var wrong []string
	for _, name := range []string{"forgejo", "woodpecker", "sonarqube", "argocd"} {
		h := d.envGet(strings.ToUpper(name)+"_HOST", name+".mca.local")
		found := false
		for _, e := range entries {
			if len(e) > 1 && e[0] == d.Gateway {
				for _, alias := range e[1:] {
					if alias == h {
						found = true
						break
					}
				}
			}
			if found {
				break
			}
		}
		if !found {
			wrong = append(wrong, h)
		}
	}
	if len(wrong) > 0 {
		private := hostsPath != systemHosts
		ident := "noms-du-mac-en-retard"
		st := StatusPending
		if private {
			ident = "noms-prives-en-retard"
			st = StatusFail
		}
		d.Add("passerelle", ident, st, "Les noms ne visent pas la passerelle courante.",
			HostsProof{Fichier: hostsPath, Adresse: d.Gateway, Noms: wrong},
			d.Command("mca-platform day0 --update-hosts"))
	}
}

// ImagesLayer compare les digests des images entre cache, nœuds, pods, manifests et dépôt suivi.
func (d *Diagnostic) ImagesLayer() {
	if d.SkipLayers["images_layer"] {
		return
	}
	for _, pod := range d.Pods {
		if pod.Metadata.Labels["app"] != "mca-controller" || podReady(pod) {
			continue
		}
		pullErr := false
		for _, c := range pod.Status.ContainerStatuses {
			if c.State.Waiting != nil {
				r := c.State.Waiting.Reason
				if r == "ErrImageNeverPull" || r == "ImagePullBackOff" || r == "ErrImagePull" {
					pullErr = true
					break
				}
			}
		}
		if !pullErr {
			continue
		}
		for _, c := range pod.Spec.Containers {
			ref := c.Image
			for _, node := range d.Running {
				res := d.nodeImage(node, ref)
				if res.Code == 0 && !sha256Re.MatchString(res.Out) {
					d.Add("contrôleur", "controleur-image-absente", StatusFail, "L’image du contrôleur manque sur un nœud.",
						ControllerImageProof{Noeud: node, Reference: ref, Sortie: res.Out}, d.Command(SYNC))
				}
			}
		}
	}

	if !d.API {
		d.Missing("contrôleur", "images-decalees", "API non disponible ; dépôt, nœuds et pod non comparables")
	}
	res := d.probe("contrôleur", "images-decalees", "images", nil, 20)
	if res.Code != 0 {
		d.Missing("contrôleur", "images-decalees", "références/cache illisibles ; fonction fatale isolée, rapport conservé")
		return
	}
	var rows []ImageRow
	for _, line := range splitLines(res.Out) {
		trimmed := bytes.TrimSpace([]byte(line))
		if !isJSONObject(trimmed) {
			d.Missing("contrôleur", "images-decalees", "métadonnées du cache illisibles")
			continue
		}
		var probe struct {
			Ref *string `json:"ref"`
		}
		var row ImageRow
		if err := json.Unmarshal(trimmed, &probe); err != nil || probe.Ref == nil || json.Unmarshal(trimmed, &row) != nil {
			d.Missing("contrôleur", "images-decalees", "métadonnées du cache illisibles")
			continue
		}
		row.HasRef = true
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		d.Missing("contrôleur", "images-decalees", "aucune référence dans versions.lock")
	}
	emptyURL := ""
	d.FollowedURL = &emptyURL
	var followed *string
	if d.API {
		followed = d.followedRepository()
	}

	for _, row := range rows {
		ref := row.Ref
		digest := row.Digest
		configDigest := row.ConfigDigest
		var diffs []string
		if jsonTruthy(row.SourceCode) || jsonTruthy(row.ArchiveCode) {
			diffs = append(diffs, "sources ou étiquette du cache divergentes")
		}
		if jsonTruthy(row.DigestCode) || digest == "" {
			d.Missing("contrôleur", "images-decalees", "digest ARM64 du cache illisible : "+ref)
			continue
		}
		if row.Manifeste != digest {
			diffs = append(diffs, "images.txt différent de l’archive ARM64")
		}
		if d.API {
			for _, node := range d.Running {
				check := d.nodeImage(node, ref)
				descriptors := sha256Re.FindAllString(check.Out, -1)
				if check.Code != 0 || len(descriptors) == 0 {
					if check.Code == 0 {
						diffs = append(diffs, "image absente du nœud "+node)
					} else {
						d.Missing("contrôleur", "images-decalees", "image du nœud absente ou illisible : "+node+" "+ref)
					}
					continue
				}
				found := d.nodeDigest(node, descriptors[0])
				if found != "" && found != digest {
					diffs = append(diffs, fmt.Sprintf("digest du nœud %s différent : %s", node, found))
				}
			}
		}
		refRepo, _, _ := strings.Cut(ref, ":")
		for _, svc := range d.Services {
			for _, c := range svc.Spec.Template.Spec.Containers {
				img := c.Image
				imgRepo, _, _ := strings.Cut(img, ":")
				if imgRepo == refRepo && img != ref {
					diffs = append(diffs, "Deployment/StatefulSet attend "+img)
				}
			}
		}
		for _, pod := range d.Pods {
			for _, c := range pod.Status.ContainerStatuses {
				if c.Image != ref {
					continue
				}
				imageID := c.ImageID
				if imageID == "" {
					podName := pod.Metadata.Name
					if podName == "" {
						podName = "?"
					}
					d.Missing("contrôleur", "images-decalees", "imageID absent du pod "+podName)
				} else {
					cfgMatch := sha256FullRe.MatchString(configDigest) && (imageID == configDigest || strings.HasSuffix(imageID, "://"+configDigest))
					if !strings.Contains(imageID, digest) && !cfgMatch {
						cfgLabel := configDigest
						if cfgLabel == "" {
							cfgLabel = "inconnu"
						}
						diffs = append(diffs, fmt.Sprintf("imageID du pod (%s) différent du manifeste (%s) et de la config (%s) du cache",
							imageID, digest, cfgLabel))
					}
				}
			}
		}
		if followed != nil && row.Role == "controller" && !strings.Contains(*followed, ref) {
			diffs = append(diffs, "référence différente dans le dépôt effectivement suivi")
		}
		if len(diffs) > 0 {
			d.Add("contrôleur", "images-decalees", StatusPending,
				"Les images diffèrent entre code, cache, dépôt ou nœuds.",
				ImageDiffProof{
					Reference:         ref,
					DigestCache:       digest,
					DigestConfigCache: configDigest,
					DepotSuivi:        d.FollowedURL,
					Ecarts:            diffs,
				},
				d.Command(SYNC))
		}
	}

	var controllers []K8sPod
	for _, p := range d.Pods {
		if p.Metadata.Labels["app"] == "mca-controller" && podReady(p) {
			controllers = append(controllers, p)
		}
	}
	if len(controllers) > 0 {
		health, okHealth := d.controllerRead(controllers[0], "/healthz", false)
		if okHealth {
			d.ControllerHealth = health
		} else {
			d.ControllerHealth = ControllerHealth{}
		}
		if okHealth && health.Paused {
			d.Add("contrôleur", "controleur-en-pause", StatusInfo, "Le contrôleur est en Pause (R10).",
				ControllerPausedProof{Paused: true}, d.Command("mca-platform platform production"))
		}
	}
}

func (d *Diagnostic) nodeImage(node, ref string) CmdResult {
	return d.RunCmd("contrôleur", "images-decalees",
		[]string{"container", "exec", node, "ctr", "-a", "/run/k3s/containerd/containerd.sock", "-n", "k8s.io", "images", "ls", "name==" + ref},
		6, nil, true, nil)
}

func (d *Diagnostic) nodeDigest(node, descriptor string) string {
	content := d.RunCmd("contrôleur", "images-decalees",
		[]string{"container", "exec", node, "ctr", "-a", "/run/k3s/containerd/containerd.sock", "-n", "k8s.io", "content", "get", descriptor},
		6, nil, true, nil)
	var manifest struct {
		Config *struct {
			Digest string `json:"digest"`
		} `json:"config"`
		Manifests []struct {
			Digest   string `json:"digest"`
			Platform struct {
				OS           string `json:"os"`
				Architecture string `json:"architecture"`
			} `json:"platform"`
		} `json:"manifests"`
	}
	raw, ok := d.parseJSONObject(content, "contrôleur", "images-decalees", &manifest)
	if !ok {
		return ""
	}
	hasManifests := false
	for _, k := range orderedObjectKeys(raw) {
		if k == "manifests" {
			hasManifests = true
			break
		}
	}
	if !hasManifests {
		if manifest.Config != nil && sha256FullRe.MatchString(manifest.Config.Digest) {
			cfgRes := d.RunCmd("contrôleur", "images-decalees",
				[]string{"container", "exec", node, "ctr", "-a", "/run/k3s/containerd/containerd.sock", "-n", "k8s.io", "content", "get", manifest.Config.Digest},
				6, nil, true, nil)
			var cfg struct {
				OS           string `json:"os"`
				Architecture string `json:"architecture"`
			}
			if _, okCfg := d.parseJSONObject(cfgRes, "contrôleur", "images-decalees", &cfg); okCfg {
				osVal := cfg.OS
				if osVal == "" {
					osVal = "linux"
				}
				if cfg.Architecture == "arm64" && osVal == "linux" {
					return descriptor
				}
			}
		}
	} else {
		var matches []string
		for _, m := range manifest.Manifests {
			osVal := m.Platform.OS
			if osVal == "" {
				osVal = "linux"
			}
			if m.Platform.Architecture == "arm64" && osVal == "linux" {
				matches = append(matches, m.Digest)
			}
		}
		if len(matches) == 1 {
			return matches[0]
		}
	}
	d.Missing("contrôleur", "images-decalees", "manifeste ARM64 du nœud absent ou ambigu")
	return ""
}

func (d *Diagnostic) followedRepository() *string {
	if d.FollowedRepoFn != nil {
		return d.FollowedRepoFn()
	}
	var rootApp *ArgoApp
	for i := range d.Apps {
		if d.Apps[i].Metadata.Name == "mca-root" {
			rootApp = &d.Apps[i]
			break
		}
	}
	var repoURL *string
	if rootApp != nil {
		for _, p := range rootApp.Spec.Source.Helm.Parameters {
			if p.Name == "services.repoURL" && strings.TrimSpace(p.Value) != "" {
				v := p.Value
				repoURL = &v
				break
			}
		}
		if repoURL == nil && strings.TrimSpace(rootApp.Spec.Source.RepoURL) != "" {
			v := rootApp.Spec.Source.RepoURL
			repoURL = &v
		}
	}
	d.FollowedURL = repoURL
	if repoURL == nil || *repoURL == "" {
		d.Missing("contrôleur", "images-decalees", "dépôt suivi non déterminé depuis mca-root")
		return nil
	}
	res := d.probe("contrôleur", "images-decalees", "depot", nil, 10)
	if res.Code != 0 || strings.TrimSpace(res.Out) == "" {
		d.Missing("contrôleur", "images-decalees", "contenu du dépôt suivi illisible : "+*repoURL)
		return nil
	}
	out := res.Out
	return &out
}

func (d *Diagnostic) controllerRead(pod K8sPod, path string, authenticated bool) (ControllerHealth, bool) {
	args := []string{"-n", pod.Metadata.Namespace, "exec", pod.Metadata.Name, "-c", "controller", "--"}
	wget := "wget -q -T 5 -O - "
	if authenticated {
		wget += `--header "Authorization: Bearer $MCA_API_TOKEN" `
	}
	res := d.Kube("contrôleur", "controleur-en-pause", append(args, "sh", "-c", wget+"http://127.0.0.1:8000"+path)...)
	var payload struct {
		Paused json.RawMessage `json:"paused"`
	}
	if _, ok := d.parseJSONObject(res, "contrôleur", "controleur-en-pause", &payload); !ok {
		return ControllerHealth{}, false
	}
	return ControllerHealth{Paused: jsonTruthy(payload.Paused)}, true
}

// LocalAILayer vérifie la disponibilité d'oMLX, sa clé et le modèle attendu.
func (d *Diagnostic) LocalAILayer() {
	if d.SkipLayers["local_ai_layer"] {
		return
	}
	base := strings.TrimRight(d.envGet("OMLX_BASE_URL", ""), "/")
	if base == "" {
		d.Missing("IA locale", "omlx-arrete", "OMLX_BASE_URL non configurée")
		return
	}
	codePtr, _ := d.HTTP("IA locale", "omlx-arrete", base+"/models", "", "GET", nil, "", 5)
	if codePtr == nil {
		return
	}
	code := *codePtr
	if code != 200 && code != 401 {
		parts, _ := url.Parse(base)
		port := "80"
		if parts != nil && parts.Port() != "" {
			port = parts.Port()
		}
		scheme := "http"
		path := ""
		if parts != nil {
			if parts.Scheme != "" {
				scheme = parts.Scheme
			}
			path = parts.Path
		}
		localURL := fmt.Sprintf("%s://127.0.0.1:%s%s/models", scheme, port, path)
		loopPtr, _ := d.HTTP("IA locale", "omlx-arrete", localURL, "", "GET", nil, "", 5)
		loopCode := -1
		if loopPtr != nil {
			loopCode = *loopPtr
		}
		if loopCode == 200 || loopCode == 401 {
			d.Add("IA locale", "omlx-ecoute-locale", StatusPending, "oMLX ne répond que sur la boucle locale.",
				OmlxProof{AdresseVM: base, HTTPVM: code, HTTPLocal: loopPtr},
				d.Gesture("Adapter l’écoute oMLX au réseau des VM par mca-platform setup ; si elle est déjà compatible : omlx-cli restart."))
		} else {
			d.Add("IA locale", "omlx-arrete", StatusPending, "oMLX ne répond pas ; la plateforme fonctionne sans IA.",
				OmlxProof{AdresseVM: base, HTTPVM: code, HTTPLocal: loopPtr},
				d.Gesture("Lancer l’application oMLX sur "+d.Report.Machine+"."))
		}
	} else {
		credential := d.envGet("OMLX_API_KEY_FILE", "")
		authCode := 0
		var body json.RawMessage
		if credential != "" {
			if info, err := os.Stat(credential); err == nil && info.Mode().IsRegular() && info.Size() > 0 {
				var p *int
				p, body = d.HTTP("IA locale", "omlx-modele-ou-cle", base+"/models", "", "GET", nil, credential, 5)
				if p != nil {
					authCode = *p
				}
			}
		}
		modelFull := d.envGet("OMLX_CODE_MODEL", "")
		modelParts := strings.Split(modelFull, "/")
		model := modelParts[len(modelParts)-1]
		modelPresent := false
		if isJSONObject(body) {
			var models struct {
				Data []struct {
					ID string `json:"id"`
				} `json:"data"`
			}
			if json.Unmarshal(body, &models) == nil {
				for _, m := range models.Data {
					if m.ID == model {
						modelPresent = true
						break
					}
				}
			}
		}
		if authCode != 200 || !modelPresent {
			d.Add("IA locale", "omlx-modele-ou-cle", StatusPending, "La clé ou le modèle oMLX n’est pas disponible.",
				OmlxModelProof{HTTP: authCode, ModeleAttendu: model, ModelePresent: modelPresent},
				d.Gesture("Dans un terminal, lancer mca-platform setup pour la clé ; charger le modèle "+model+" dans oMLX avant MCS."))
		}
	}
}

// DemonstrationLayer vérifie le navigateur, le jeton Woodpecker et le réseau cluster.
func (d *Diagnostic) DemonstrationLayer() {
	if d.SkipLayers["demonstration_layer"] {
		return
	}
	appsDir := d.envGet("MCA_DIAG_APPLICATIONS_DIR", "/Applications")
	hasBrowser := false
	for _, b := range Browsers {
		binPath := filepath.Join(appsDir, b[0], "Contents", "MacOS", b[1])
		if syscall.Access(binPath, 0x1) == nil {
			hasBrowser = true
			break
		}
	}
	if !hasBrowser {
		d.Add("démonstrations", "navigateur-absent", StatusPending, "Aucun navigateur compatible pour les interfaces web locales.",
			BrowserMissingProof{Recherche: []string{"Chromium", "Brave", "Google Chrome", "Vivaldi", "Microsoft Edge", "Opera"}},
			d.Gesture("Installer Chromium, Brave ou Google Chrome pour ouvrir les interfaces web locales."))
	}

	tokenPath := d.envGet("WOODPECKER_TOKEN_FILE", filepath.Join(d.Root, ".local", "secrets", "woodpecker-token.txt"))
	info, err := os.Stat(tokenPath)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		d.Add("démonstrations", "jeton-woodpecker-absent", StatusPending, "Le jeton Woodpecker n’est pas enregistré.",
			TokenMissingProof{Present: false}, d.Command("mca-platform setup"))
	} else if d.Gateway == "" {
		d.Missing("démonstrations", "jeton-woodpecker-inutilisable", "passerelle indisponible ; présence du jeton seulement vérifiée")
	} else {
		d.WoodpeckerLayer(tokenPath)
	}
	d.ClusterNetworkLayer()
}

func formatOptInt(p *int) string {
	if p == nil {
		return "None"
	}
	return strconv.Itoa(*p)
}

// woodpeckerAgentRestartCommand redémarre le seul agent Woodpecker de la plateforme, celui de l'espace mca-ci.
func woodpeckerAgentRestartCommand(kubeContext string) string {
	return fmt.Sprintf("kubectl --context %s -n mca-ci rollout restart sts/woodpecker-mca-agent", shlexQuote(kubeContext))
}

// WoodpeckerLayer vérifie le jeton, les agents et l'activation des dépôts Woodpecker.
func (d *Diagnostic) WoodpeckerLayer(tokenPath string) {
	if d.SkipLayers["woodpecker_layer"] {
		return
	}
	host := d.envGet("WOODPECKER_HOST", "woodpecker.mca.local")
	base := "http://" + host
	user := d.envGet("ADMIN_USER", "ci-admin")
	codePtr, body := d.HTTP("démonstrations", "jeton-woodpecker-inutilisable", base+"/api/user", host, "GET", nil, tokenPath, 5)
	codeInt := -1
	if codePtr != nil {
		codeInt = *codePtr
	}
	var userPayload struct {
		Login string `json:"login"`
	}
	isDict := isJSONObject(body) && json.Unmarshal(body, &userPayload) == nil
	if codeInt == 401 || codeInt == 403 || (codeInt == 200 && isDict && userPayload.Login != user) {
		d.Add("démonstrations", "jeton-woodpecker-inutilisable", StatusPending, "Woodpecker refuse le jeton ou son identité.",
			TokenInvalidProof{HTTP: codePtr, IdentiteAttendue: user, IdentiteConforme: false},
			d.Command("mca-platform setup"))
		return
	}
	if codeInt != 200 || !isDict || userPayload.Login == "" {
		d.Missing("démonstrations", "jeton-woodpecker-inutilisable",
			fmt.Sprintf("accès non vérifié : HTTP %s ou JSON illisible ; jeton conservé", formatOptInt(codePtr)))
		return
	}
	d.Add("démonstrations", "jeton-woodpecker-inutilisable", StatusOK, "Accès Woodpecker validé pour l’identité attendue.",
		TokenOKProof{HTTP: 200, IdentiteAttendue: user})

	aCodePtr, agentsBody := d.HTTP("démonstrations", "woodpecker-sans-agent", base+"/api/agents", host, "GET", nil, tokenPath, 5)
	aCodeInt := -1
	if aCodePtr != nil {
		aCodeInt = *aCodePtr
	}
	var agentsList []json.RawMessage
	isList := len(bytes.TrimSpace(agentsBody)) > 0 && bytes.TrimSpace(agentsBody)[0] == '[' && json.Unmarshal(agentsBody, &agentsList) == nil
	if aCodeInt != 200 || !isList {
		d.Missing("démonstrations", "woodpecker-sans-agent", fmt.Sprintf("liste des agents non vérifiée, HTTP %s", formatOptInt(aCodePtr)))
	} else if len(agentsList) == 0 {
		d.Add("démonstrations", "woodpecker-sans-agent", StatusPending, "Aucun agent Woodpecker enregistré.",
			AgentsZeroProof{Agents: 0},
			d.Command(woodpeckerAgentRestartCommand(d.Context)))
	}

	repos := []string{"infra-gitops"}
	forgejo := d.envGet("FORGEJO_HOST", "forgejo.mca.local")
	dCodePtr, _ := d.HTTP("démonstrations", "woodpecker-depot-inactif", "http://"+forgejo+"/api/v1/repos/"+user+"/demo-app", forgejo, "GET", nil, "", 5)
	dCodeInt := -1
	if dCodePtr != nil {
		dCodeInt = *dCodePtr
	}
	if dCodeInt == 200 {
		repos = append(repos, "demo-app")
	} else if dCodeInt != 404 {
		d.Missing("démonstrations", "woodpecker-depot-inactif", "présence de demo-app non vérifiée dans Forgejo")
	}
	for _, repo := range repos {
		rCodePtr, rBody := d.HTTP("démonstrations", "woodpecker-depot-inactif", base+"/api/repos/lookup/"+user+"/"+repo, host, "GET", nil, tokenPath, 5)
		rCodeInt := -1
		if rCodePtr != nil {
			rCodeInt = *rCodePtr
		}
		var repoPayload struct {
			Active *bool `json:"active"`
		}
		rIsDict := isJSONObject(rBody) && json.Unmarshal(rBody, &repoPayload) == nil
		isActive := repoPayload.Active != nil && *repoPayload.Active
		if rCodeInt == 404 || (rCodeInt == 200 && rIsDict && !isActive) {
			flag := "--reconcile-projects"
			if repo == "infra-gitops" {
				flag = "--finalize"
			}
			d.Add("démonstrations", "woodpecker-depot-inactif", StatusPending, "Un dépôt n’est pas actif dans Woodpecker.",
				WoodpeckerRepoProof{Depot: repo, HTTP: rCodePtr, Actif: false},
				d.Command("mca-platform day0 "+flag))
		} else if rCodeInt != 200 || !rIsDict {
			d.Missing("démonstrations", "woodpecker-depot-inactif",
				fmt.Sprintf("activité de %s non vérifiée, HTTP %s", repo, formatOptInt(rCodePtr)))
		}
	}
}

// ClusterNetworkLayer vérifie npm, OSV et oMLX depuis les conteneurs existants du cluster.
func (d *Diagnostic) ClusterNetworkLayer() {
	if d.SkipLayers["cluster_network_layer"] {
		return
	}
	var ready []K8sPod
	for _, p := range d.Pods {
		if podReady(p) && p.Metadata.Namespace == "mca-system" && p.Metadata.Labels["app"] == "mca-controller" {
			ready = append(ready, p)
		}
	}
	if !d.API || len(ready) == 0 {
		for _, pair := range [][2]string{
			{"démonstrations", "reseau-mcs-npm"},
			{"démonstrations", "reseau-mcs-osv"},
			{"IA locale", "omlx-depuis-cluster"},
		} {
			d.Missing(pair[0], pair[1], "aucun contrôleur Ready existant ; aucun pod créé")
		}
		return
	}
	controller := ready[0]
	osvURL := strings.TrimRight(d.envGet("OSV_API_URL", "https://api.osv.dev"), "/") + "/v1/query"
	omlxURL := strings.TrimRight(d.envGet("OMLX_BASE_URL", ""), "/") + "/models"
	var osvData osvQueryPayload
	osvData.Package.Name = "marked"
	osvData.Package.Ecosystem = "npm"
	osvData.Version = "3.0.8"
	d.networkProbe(controller, "controller", "reseau-mcs-npm", "https://registry.npmjs.org/marked/3.0.8", "GET", nil)
	d.networkProbe(controller, "controller", "reseau-mcs-osv", osvURL, "POST", &osvData)
	d.networkProbe(controller, "controller", "omlx-depuis-cluster", omlxURL, "GET", nil)

	var workers []K8sPod
	for _, p := range d.Pods {
		if !podReady(p) || p.Metadata.Namespace != "mca-workers" {
			continue
		}
		for _, c := range p.Spec.Containers {
			if c.Name == "repair" {
				workers = append(workers, p)
				break
			}
		}
	}
	if len(workers) > 0 {
		d.networkProbe(workers[0], "repair", "omlx-depuis-cluster", omlxURL, "GET", nil)
	} else {
		d.Add("IA locale", "omlx-depuis-cluster", StatusInfo,
			"Aucun worker de réparation en cours ; seul le chemin depuis le contrôleur a été vérifié.",
			NoRepairWorkerProof{WorkerReparationActif: false})
	}
}

func (d *Diagnostic) networkProbe(pod K8sPod, container, ident, targetURL, method string, data *osvQueryPayload) {
	layer := "démonstrations"
	command := `u=$1; printf '%s\n' "$u"; wget -S -T 5 -O - "$u"`
	if ident == "reseau-mcs-osv" {
		command = `u=$1; if [ -n "$OSV_API_URL" ]; then u=${OSV_API_URL%/}/v1/query; fi; printf '%s\n' "$u"; wget -S -T 5 -O - --header 'Content-Type: application/json' --post-data "$2" "$u"`
	}
	if ident == "omlx-depuis-cluster" {
		layer = "IA locale"
		command = `u=$1; if [ -n "$OMLX_BASE_URL" ]; then u=${OMLX_BASE_URL%/}/models; fi; printf '%s\n' "$u"; key=$OMLX_API_KEY; if [ -z "$key" ]; then IFS= read -r key < "${OMLX_API_KEY_FILE:-/run/omlx/api_key}" || [ -n "$key" ] || exit 1; fi; wget -S -T 5 -O - --header "Authorization: Bearer $key" "$u"`
	}
	body, _ := json.Marshal(data)
	res := d.Kube(layer, ident, "-n", pod.Metadata.Namespace, "exec", pod.Metadata.Name, "-c", container, "--", "sh", "-c", command, "sh", targetURL, string(body))
	if res.Incomplet {
		return
	}
	urlSeen, raw, ok := strings.Cut(res.Out, "\n")
	if !ok {
		d.Missing(layer, ident, "sonde HTTP indisponible dans le conteneur")
		return
	}
	val := networkProbeResult{URL: urlSeen}
	for _, line := range strings.Split(res.Err, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && strings.HasPrefix(fields[0], "HTTP/") {
			val.HTTP, _ = strconv.Atoi(fields[1])
		}
	}
	if res.Code == 0 {
		var doc struct {
			Name    string
			Version string
			Vulns   json.RawMessage
			Data    []struct{ ID string }
		}
		if isJSONObject([]byte(raw)) && json.Unmarshal([]byte(raw), &doc) == nil {
			if val.HTTP == 0 {
				val.HTTP = 200
			}
			switch ident {
			case "reseau-mcs-npm":
				val.Valide = doc.Name == "marked" && doc.Version == "3.0.8"
			case "reseau-mcs-osv":
				val.Valide = len(doc.Vulns) == 0 || bytes.HasPrefix(bytes.TrimSpace(doc.Vulns), []byte("["))
			case "omlx-depuis-cluster":
				model := filepath.Base(d.envGet("OMLX_CODE_MODEL", ""))
				for _, m := range doc.Data {
					if m.ID == model {
						val.Valide = true
						break
					}
				}
			}
		}
	} else if val.HTTP == 0 {
		val.Erreur = "connexion indisponible"
	}
	outURL := targetURL
	if val.URL != "" {
		outURL = val.URL
	}
	proof := NetworkProbeProof{
		Namespace: pod.Metadata.Namespace,
		Pod:       pod.Metadata.Name,
		Conteneur: container,
		URL:       outURL,
		Methode:   method,
		HTTP:      val.HTTP,
		Valide:    val.Valide,
		Erreur:    val.Erreur,
	}
	if val.Valide {
		d.Add(layer, ident, StatusOK, "Accès depuis un conteneur existant : vérifié", proof)
	} else {
		d.Add(layer, ident, StatusPending, "Accès depuis un conteneur existant : indisponible", proof,
			d.Gesture("Rétablir l’accès à la destination nommée sur ce Mac ; après veille : "+START+". Si seul le chemin du conteneur échoue, transmettre ce relevé à un agent."))
	}
}

func rawStringOrFallback(hasPrimary bool, primary string, secondary json.RawMessage) json.RawMessage {
	if hasPrimary {
		b, _ := marshalJSONCompactBytes(primary)
		return b
	}
	if len(bytes.TrimSpace(secondary)) > 0 {
		return secondary
	}
	return json.RawMessage("null")
}

// Finish finalise le rapport avec l'état, les causes, le verdict et la durée.
func (d *Diagnostic) Finish(parcours *string) *Report {
	if parcours != nil {
		p := *parcours
		d.Report.Parcours = &p
	} else {
		d.Report.Parcours = nil
	}

	etat := d.LiveState.Etat
	if etat == "" {
		if d.State.Etat != nil {
			etat = *d.State.Etat
		} else {
			etat = "inconnu"
		}
	}
	d.Add("état", "etat", StatusInfo, "État de la plateforme, sans modification.",
		PlatformStateProof{
			Etat:   etat,
			Depuis: rawStringOrFallback(d.LiveState.HasDepuis, d.LiveState.Depuis, d.State.Depuis),
		})

	initialRC := d.Env["MCA_DIAG_INITIAL_RC"]
	if initialRC != "" {
		hasFail := false
		for _, c := range d.Report.Constats {
			if c.Statut == StatusFail {
				hasFail = true
				break
			}
		}
		if !hasFail {
			var step *string
			if s, ok := d.Env["MCA_DIAG_INITIAL_STEP"]; ok {
				step = &s
			}
			d.Add("état", "non-reconnu", StatusFail,
				"La commande a échoué sans panne actuelle reconnue ; le contexte initial est conservé.",
				UnknownErrorProof{CodeInitial: initialRC, Etape: step, Limite: "une panne peut avoir disparu depuis cet échec"})
		}
	}

	causes := []string{}
	seenCause := map[string]bool{}
	hasPending := false
	for _, c := range d.Report.Constats {
		switch c.Statut {
		case StatusFail:
			if !seenCause[c.ID] {
				seenCause[c.ID] = true
				causes = append(causes, c.ID)
			}
		case StatusPending:
			hasPending = true
		case StatusOK, StatusInfo:
		}
	}
	d.Report.Causes = causes
	complet := len(d.Report.NonReleves) == 0
	d.Report.Complet = complet

	verdict := VerdictOK
	switch {
	case len(causes) > 0:
		verdict = VerdictFail
	case !complet:
		verdict = VerdictIncomplete
	case hasPending:
		verdict = VerdictWarn
	}
	d.Report.Verdict = verdict
	d.Report.DureeS = JSONFloat(math.Round(time.Since(d.Budget.Started).Seconds()*1000) / 1000)
	return d.Report
}

// Collect exécute toutes les couches dans l'ordre et renvoie le rapport finalisé.
func (d *Diagnostic) Collect(parcours *string) *Report {
	d.Parcours = parcours
	d.MachineLayer()
	d.EngineLayer()
	d.APILayer()
	d.ServicesLayer()
	d.ImagesLayer()
	d.LocalAILayer()
	d.DemonstrationLayer()
	return d.Finish(parcours)
}
