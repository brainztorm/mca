package diagnostichelper

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

)

func waitingPod(since *float64, reason string) K8sPod {
	cond := K8sCondition{Type: "Ready", Status: "False"}
	if since != nil {
		b, _ := json.Marshal(*since)
		cond.LastTransitionTime = b
	}
	return K8sPod{
		Status: K8sPodStatus{
			Phase:      "Pending",
			Conditions: []K8sCondition{cond},
			ContainerStatuses: []K8sContainerStatus{
				{State: K8sContainerState{Waiting: &K8sContainerStateDetail{Reason: reason}}},
			},
		},
	}
}

func TestTemporalContracts(t *testing.T) {
	now, ok := Epoch("2026-11-14T12:00:00Z")
	if !ok {
		t.Fatal("epoch parse failed")
	}
	for _, limit := range []float64{600, 17, 240, 7} {
		cases := []struct {
			age      float64
			severity Status
		}{
			{20, func() Status {
				if 20 < limit {
					return StatusPending
				}
				return StatusFail
			}()},
			{limit - 1, StatusPending},
			{limit, StatusFail},
		}
		for _, tc := range cases {
			ts := now - tc.age
			st, txt := Temporal([]K8sPod{waitingPod(&ts, "ContainerCreating")}, now, limit, nil)
			if st != tc.severity {
				t.Fatalf("limit=%v age=%v: got %s want %s (%s)", limit, tc.age, st, tc.severity, txt)
			}
			wantSub := "démarrage en cours"
			if st == StatusFail {
				wantSub = "démarrage trop long"
			}
			if !strings.Contains(txt, wantSub) {
				t.Fatalf("expected %q in %q", wantSub, txt)
			}
		}
	}
	if _, txt := Temporal([]K8sPod{waitingPod(nil, "ContainerCreating")}, now, 1, nil); !strings.Contains(txt, "durée inconnue") {
		t.Fatalf("expected durée inconnue, got %q", txt)
	}
	ts3 := now - 3
	if st, _ := Temporal([]K8sPod{waitingPod(&ts3, "ContainerCreating")}, now, 600, nil); st != StatusPending {
		t.Fatalf("got %s want pending", st)
	}
	if st, _ := Temporal([]K8sPod{waitingPod(&now, "CrashLoopBackOff")}, now, 600, nil); st != StatusFail {
		t.Fatalf("got %s want fail", st)
	}
	start := now - 5
	if st, _ := Temporal([]K8sPod{waitingPod(nil, "ContainerCreating")}, now, 5, &start); st != StatusFail {
		t.Fatalf("got %s want fail with start override", st)
	}

	// Old OOM is not current
	pod := waitingPod(nil, "ContainerCreating")
	pod.Status.Conditions[0].Status = "True"
	pod.Status.ContainerStatuses = []K8sContainerStatus{
		{
			State:     K8sContainerState{Running: &struct{}{}},
			LastState: K8sContainerState{Terminated: &K8sContainerStateDetail{Reason: "OOMKilled"}},
		},
	}
	if st, _ := Temporal([]K8sPod{pod}, 1000, 600, nil); st == StatusFail {
		t.Fatalf("old OOM must not trigger fail")
	}

	// Clock reference avoids false expiry
	ts20 := now - 20
	p2 := waitingPod(&ts20, "ContainerCreating")
	if st, _ := Temporal([]K8sPod{p2}, now, 600, nil); st != StatusPending {
		t.Fatalf("got %s want pending", st)
	}
	if st, _ := Temporal([]K8sPod{p2}, now+3600, 600, nil); st != StatusFail {
		t.Fatalf("got %s want fail", st)
	}
}

func TestBudgetGroupCleanupAndDeadline(t *testing.T) {
	t.Setenv("GORACE", "atexit_sleep_ms=0")
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	child := func(args ...string) []string {
		return append([]string{executable, "-test.run=^TestBudgetChild$", "--"}, args...)
	}
	res := NewBudget(2).Run(child("fail"), 1.0, nil, nil)
	if res.Code != 2 || res.Out != "preuve\n" || res.Incomplet {
		t.Fatalf("unexpected res: %+v", res)
	}

	heartbeat := filepath.Join(t.TempDir(), "heartbeat")
	res = NewBudget(5).Run(child("parent", heartbeat), 4, nil, nil)
	if res.Code != 0 {
		t.Fatalf("parent failed: %+v", res)
	}
	assertHeartbeatStopped(t, heartbeat)

	heartbeat = filepath.Join(t.TempDir(), "heartbeat")
	budget := NewBudget(0.8)
	res = budget.Run(child("stalled", heartbeat), 5, nil, nil)
	if res.Code != 124 || !res.Incomplet {
		t.Fatalf("expected timeout 124, got %+v", res)
	}
	if elapsed := time.Since(budget.Started); elapsed >= 1800*time.Millisecond {
		t.Fatalf("took too long: %v", elapsed)
	}
	assertHeartbeatStopped(t, heartbeat)
	skipped := budget.Run(child("fail"), 5, nil, nil)
	if skipped.Code != 124 || !strings.Contains(skipped.Err, "budget global") {
		t.Fatalf("expected budget exhausted, got %+v", skipped)
	}

	// Post-exit EPERM tolerated, active EPERM returned
	b := NewBudget(5)
	b.activePID = 999999
	b.killpgFn = func(int, syscall.Signal) error { return syscall.EPERM }
	if err := b.Kill(true); err != nil {
		t.Fatalf("post-exit EPERM must be tolerated, got %v", err)
	}
	b.killAttempted = false
	if err := b.Kill(false); err == nil {
		t.Fatalf("active EPERM must not be hidden")
	}
}

func assertHeartbeatStopped(t *testing.T, path string) {
	t.Helper()
	before, err := os.Stat(path)
	if err != nil || before.Size() == 0 {
		t.Fatalf("heartbeat not written: %v", err)
	}
	time.Sleep(150 * time.Millisecond)
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if after.Size() != before.Size() {
		t.Fatalf("descendant kept writing: %d -> %d", before.Size(), after.Size())
	}
}

func TestBudgetChild(t *testing.T) {
	separator := slices.Index(os.Args, "--")
	if separator == -1 {
		return
	}
	args := os.Args[separator+1:]
	switch args[0] {
	case "fail":
		_, _ = fmt.Fprintln(os.Stdout, "preuve")
		os.Exit(2)
	case "write":
		file, err := os.OpenFile(args[1], os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = file.Close() }()
		for {
			if _, err := file.WriteString("x"); err != nil {
				t.Fatal(err)
			}
			time.Sleep(20 * time.Millisecond)
		}
	case "parent", "stalled":
		cmd := exec.Command(os.Args[0], "-test.run=^TestBudgetChild$", "--", "write", args[1])
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		// Le parent sort ou attend sans arrêter son descendant, qui reste dans le groupe testé.
		deadline := time.Now().Add(3 * time.Second)
		for {
			if info, err := os.Stat(args[1]); err == nil && info.Size() != 0 {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("le descendant n'a pas écrit de témoin")
			}
			time.Sleep(20 * time.Millisecond)
		}
		if args[0] == "stalled" {
			time.Sleep(20 * time.Second)
		}
	default:
		t.Fatal("mode de sous-processus inconnu")
	}
}

func TestImageDigestsAndConfigMatch(t *testing.T) {
	manifest := "sha256:" + strings.Repeat("a", 64)
	cfg := "sha256:" + strings.Repeat("b", 64)
	ref := "docker.io/local/mca-controller:fixture"
	cases := []struct {
		imageID   string
		cachedCfg string
		accepted  bool
	}{
		{cfg, cfg, true},
		{"containerd://" + cfg, cfg, true},
		{ref + "@" + manifest, cfg, true},
		{"sha256:" + strings.Repeat("e", 64), cfg, false},
		{"prefix-" + cfg, cfg, false},
		{"sha256:bad", "sha256:bad", false},
	}
	for _, tc := range cases {
		root := t.TempDir()
		d := NewDiagnostic(map[string]string{"MCA_DIAG_ROOT": root})
		d.API = true
		d.Pods = []K8sPod{
			{
				Status: K8sPodStatus{
					ContainerStatuses: []K8sContainerStatus{
						{Image: ref, ImageID: tc.imageID},
					},
				},
			},
		}
		row := ImageRow{
			Ref:          ref,
			Digest:       manifest,
			ConfigDigest: tc.cachedCfg,
			Manifeste:    manifest,
		}
		d.BridgeFn = func(_, _, _ string, _ []string, _ float64) CmdResult {
			return CmdResult{Code: 0, Out: marshalJSONSpaced(row)}
		}
		d.FollowedRepoFn = func() *string { return nil }
		d.ImagesLayer()
		var findings []Constat
		for _, c := range d.Report.Constats {
			if c.ID == "images-decalees" {
				findings = append(findings, c)
			}
		}
		if (len(findings) == 0) != tc.accepted {
			t.Fatalf("imageID=%q: findings=%d want accepted=%v", tc.imageID, len(findings), tc.accepted)
		}
		if !tc.accepted {
			proof, ok := findings[0].Preuve.(ImageDiffProof)
			if !ok || proof.DigestConfigCache != tc.cachedCfg {
				t.Fatalf("unexpected digest_config_cache: %#v", findings[0].Preuve)
			}
		}
	}
}

func TestEngineInventoryClusterDisparu(t *testing.T) {
	for _, stopped := range []bool{false, true} {
		for _, others := range [][]*InstallationReceipt{nil, {{Platform: "peer", Directory: "/fixture/other"}}} {
			root := t.TempDir()
			d := NewDiagnostic(map[string]string{"MCA_DIAG_ROOT": root})
			d.Receipt = &InstallationReceipt{Directory: root, State: "installing"}
			d.Others = others
			st := stopped
			d.State = PlatformState{Arretee: &st}
			d.RunFn = func(_, _ string, argv []string, _ float64, _ *string, _ bool, _ []string) CmdResult {
				if argv[0] == "kiac" {
					return CmdResult{Code: 0, Out: "peer\n"}
				}
				return CmdResult{Code: 0}
			}
			d.EngineLayer()
			var found *Constat
			for i := range d.Report.Constats {
				c := &d.Report.Constats[i]
				if c.ID == "cluster-disparu" {
					found = c
				}
				if c.ID == "machines-arretees" || c.ID == "arretee-par-arreter" {
					t.Fatalf("unexpected %s when cluster-disparu", c.ID)
				}
			}
			if found == nil || found.Statut != StatusFail {
				t.Fatalf("expected fail cluster-disparu")
			}
		}
	}
}

func TestNetworkVerdictAndReserves(t *testing.T) {
	root := t.TempDir()
	d := NewDiagnostic(map[string]string{"MCA_DIAG_ROOT": root})
	for _, id := range []string{"omlx-modele-ou-cle", "omlx-modele-ou-cle", "noms-du-mac-en-retard"} {
		d.Add("IA locale", id, StatusPending, "Réserve", EmptyProof{})
	}
	d.Missing("contrôleur", "images-decalees", "archive absente")
	rep := d.Finish(nil)
	lines := splitLines(Render(rep))
	if lines[len(lines)-2] != "Réserves : omlx-modele-ou-cle, noms-du-mac-en-retard" || lines[len(lines)-1] != "Verdict : INCOMPLET" {
		t.Fatalf("unexpected tail lines: %v", lines[len(lines)-2:])
	}
	rep.NonReleves = []NonReleve{}
	rep = d.Finish(nil)
	if rep.Verdict != VerdictWarn || strings.Contains(Render(rep), "Réserves :") {
		t.Fatalf("unexpected verdict/render: %s", rep.Verdict)
	}
}

func TestLiveStateProof(t *testing.T) {
	d := NewDiagnostic(map[string]string{"MCA_DIAG_ROOT": "/tmp/diag-fixture", "MCA_DIAG_RECEIPT": "/tmp/diag-fixture/receipt"})
	st := "pause"
	d.State = PlatformState{Etat: &st, Depuis: json.RawMessage(`"10"`)}
	d.LiveState = LiveConfigData{
		HasEtat:   true,
		Etat:      "production",
		HasDepuis: true,
		Depuis:    "20",
	}
	r := d.Finish(nil)
	last := r.Constats[len(r.Constats)-1]
	proof, ok := last.Preuve.(PlatformStateProof)
	if !ok || proof.Etat != "production" || string(proof.Depuis) != `"20"` {
		t.Fatalf("unexpected live proof: %s", marshalJSONSpaced(last.Preuve))
	}
}
func TestCatalogueMatchesDocumentationAndRenderTail(t *testing.T) {
	docPath := filepath.Join("..", "..", "..", "..", "docs", "manuals", "administrator", "diagnostics.md")
	raw, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatal(err)
	}
	{
		re := regexp.MustCompile("(?m)^\\|[^|]+\\| `([^`]+)` \\|")
		matches := re.FindAllStringSubmatch(string(raw), -1)
		documented := map[string]bool{}
		for _, m := range matches {
			documented[m[1]] = true
		}
		for id := range IDs {
			if !documented[id] {
				t.Fatalf("ID %q missing from documentation", id)
			}
		}
		for id := range documented {
			if !IDs[id] {
				t.Fatalf("ID %q documented in diagnostics.md but absent from IDs", id)
			}
		}
	}

	type serviceIdxProof struct {
		Service int `json:"service"`
	}
	var constats []Constat
	for i := 0; i < 25; i++ {
		constats = append(constats, Constat{
			Couche:    "services",
			ID:        "service-pas-pret",
			Statut:    StatusFail,
			Texte:     fmt.Sprintf("Panne\nsur service %d", i),
			Preuve:    serviceIdxProof{Service: i},
			Solutions: []Solution{{Type: SolutionGesture, Texte: fmt.Sprintf("Faire corriger\nla cause %d", i)}},
			ObserveA:  Stamp(),
		})
	}
	rep := &Report{
		Plateforme: "fixture",
		Machine:    "MacFactice",
		Dossier:    "/tmp/fixture",
		Date:       Stamp(),
		Parcours:   nil,
		Causes:     []string{"service-pas-pret"},
		Constats:   constats,
		NonReleves: []NonReleve{},
		Verdict:    VerdictFail,
	}
	lines := splitLines(Render(rep))
	if !strings.HasPrefix(lines[len(lines)-2], "Cause : ") || !strings.HasPrefix(lines[len(lines)-1], "Solution : ") {
		t.Fatalf("unexpected tail lines: %v", lines[len(lines)-2:])
	}
	for i := 0; i < 25; i++ {
		if !strings.Contains(lines[len(lines)-2], fmt.Sprintf("sur service %d", i)) {
			t.Fatalf("missing service %d in Cause line", i)
		}
		if !strings.Contains(lines[len(lines)-1], fmt.Sprintf("la cause %d", i)) {
			t.Fatalf("missing cause %d in Solution line", i)
		}
	}
}

func TestDiagnosticCLI(t *testing.T) {
	root := t.TempDir()
	fakeBin := filepath.Join(root, "fakebin")
	_ = os.MkdirAll(fakeBin, 0o755)
	_ = os.MkdirAll(filepath.Join(root, ".local", "state"), 0o755)

	writeExec := func(p, body string) {
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeExec(filepath.Join(fakeBin, "scutil"), "echo MacFactice\n")
	writeExec(filepath.Join(fakeBin, "sysctl"), "echo '{ sec = 100, usec = 0 }'\n")
	writeExec(filepath.Join(fakeBin, "container"), `
case "$*" in
  "system status") echo "apiserver is not running"; exit 1 ;;
  *) exit 1 ;;
esac
`)
	writeExec(filepath.Join(fakeBin, "kiac"), "echo 'kiac doctor ok'\n")
	writeExec(filepath.Join(fakeBin, "curl"), "printf '{}\n000'\n")

	_ = os.WriteFile(filepath.Join(root, ".local", "state", "mca-state.json"),
		[]byte(`{"etat":"arretee","arretee":true,"depuis":1000}`), 0o644)

	baseEnv := map[string]string{
		"PATH":                       fakeBin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"MCA_DIAG_ROOT":              root,
		"MCA_DIAG_RECEIPT":           filepath.Join(root, "missing-receipt.json"),
		"MCA_STATE_FILE":             filepath.Join(root, ".local", "state", "mca-state.json"),
		"MCA_DIAG_APPLICATIONS_DIR":  filepath.Join(root, "apps"),
		"WOODPECKER_TOKEN_FILE":      filepath.Join(root, "no-token"),
		"CLUSTER_NAME":               "mca-cluster",
		"KUBE_CONTEXT":               "mca-cluster-context",
		"OMLX_BASE_URL":              "http://192.0.2.1:8000/v1",
	}

	for key, value := range baseEnv {
		t.Setenv(key, value)
	}
	run := func(args ...string) (int, string, string) {
		var out, errOut bytes.Buffer
		code := Run(args, &out, &errOut)
		return code, out.String(), errOut.String()
	}
	if code, out, errOut := run("--run", "2", "/bin/sh", "-c", "echo hi; echo err >&2; exit 3"); code != 3 || out != "hi\n" || errOut != "err\n" {
		t.Fatalf("--run : (%d, %q, %q)", code, out, errOut)
	}
	if code, out, errOut := run("--unknown"); code != 2 || out != "" || errOut != "" {
		t.Fatalf("option inconnue : (%d, %q, %q)", code, out, errOut)
	}
	if code, out, errOut := run("--peer"); code != 2 || out != "" || errOut != "" {
		t.Fatalf("--peer supprimé doit retourner 2 : (%d, %q, %q)", code, out, errOut)
	}
	code, out, errOut := run("--json")
	var report Report
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatal(err)
	}
	if code != 0 || errOut != "" || report.Plateforme != "mca-cluster" || report.Machine != "MacFactice" ||
		report.Dossier != root || report.Parcours != nil || report.Verdict != VerdictIncomplete || report.Complet || len(report.Causes) != 0 {
		t.Fatalf("diagnostic JSON : (%d, %q, %q)", code, out, errOut)
	}
	constats := make(map[string]Constat, len(report.Constats))
	for _, constat := range report.Constats {
		constats[constat.ID] = constat
	}
	moteur := constats["moteur-arrete"]
	preuve, _ := moteur.Preuve.(map[string]any)
	wantSolutions := []Solution{
		{Type: SolutionCommand, Texte: "Sur MacFactice, dans " + root + " : mca-platform platform start"},
		{Type: SolutionCommand, Texte: "Sur MacFactice, dans " + root + " : kiac doctor --fix && mca-platform platform start"},
	}
	if moteur.Couche != "moteur" || moteur.Statut != StatusInfo || moteur.Texte != "Le moteur container est arrêté." ||
		len(preuve) != 2 || preuve["code"] != float64(1) || preuve["sortie"] != "apiserver is not running\n" ||
		!slices.Equal(moteur.Solutions, wantSolutions) {
		t.Fatalf("constat du moteur : %+v", moteur)
	}
	etat := constats["etat"]
	preuveEtat, _ := etat.Preuve.(map[string]any)
	if etat.Couche != "état" || etat.Statut != StatusInfo || preuveEtat["etat"] != "arretee" || preuveEtat["depuis"] != float64(1000) {
		t.Fatalf("constat de l’état : %+v", etat)
	}
	apiNonRelevee := NonReleve{
		Couche: "Kubernetes", ID: "api-injoignable", Raison: "machines arrêtées : aucune commande Kubernetes (MCA-351)",
	}
	if !slices.Contains(report.NonReleves, apiNonRelevee) {
		t.Fatalf("absence du constat Kubernetes attendu : %+v", report.NonReleves)
	}
	if code, out, errOut := run(); code != 0 || errOut != "" || !strings.Contains(out, "mca-cluster") {
		t.Fatalf("diagnostic texte : (%d, %q, %q)", code, out, errOut)
	}
}


func TestFollowedRepositoryFromMCARoot(t *testing.T) {
	t.Run("services_repoURL_helm_parameter", func(t *testing.T) {
		rawApp := `{
			"metadata": {"name": "mca-root", "namespace": "argocd"},
			"spec": {
				"source": {
					"repoURL": "http://fallback.mca.local/ci-admin/infra-gitops.git",
					"helm": {
						"parameters": [
							{"name": "services.repoURL", "value": "http://forgejo.mca.local/ci-admin/infra-gitops.git"}
						]
					}
				}
			}
		}`
		var app ArgoApp
		if err := json.Unmarshal([]byte(rawApp), &app); err != nil {
			t.Fatal(err)
		}
		d := NewDiagnostic(map[string]string{"MCA_DIAG_ROOT": t.TempDir()})
		d.Apps = []ArgoApp{app}
		d.BridgeFn = func(_, _, probe string, _ []string, _ float64) CmdResult {
			if probe != "depot" {
				t.Fatalf("unexpected probe: %s", probe)
			}
			return CmdResult{Code: 0, Out: "images:\n  controller: docker.io/local/mca-controller:src-abc\n"}
		}
		got := d.followedRepository()
		if got == nil || !strings.Contains(*got, "mca-controller:src-abc") {
			t.Fatalf("unexpected followed content: %v", got)
		}
		if d.FollowedURL == nil || *d.FollowedURL != "http://forgejo.mca.local/ci-admin/infra-gitops.git" {
			t.Fatalf("unexpected FollowedURL: %v", d.FollowedURL)
		}
		if len(d.Report.NonReleves) != 0 {
			t.Fatalf("unexpected missing entries: %+v", d.Report.NonReleves)
		}
	})

	t.Run("fallback_spec_source_repoURL", func(t *testing.T) {
		rawApp := `{
			"metadata": {"name": "mca-root", "namespace": "argocd"},
			"spec": {
				"source": {
					"repoURL": "http://forgejo-http.forgejo.svc.cluster.local:3000/ci-admin/infra-gitops.git",
					"helm": {"parameters": []}
				}
			}
		}`
		var app ArgoApp
		if err := json.Unmarshal([]byte(rawApp), &app); err != nil {
			t.Fatal(err)
		}
		d := NewDiagnostic(map[string]string{"MCA_DIAG_ROOT": t.TempDir()})
		d.Apps = []ArgoApp{app}
		d.BridgeFn = func(_, _, probe string, _ []string, _ float64) CmdResult {
			if probe != "depot" {
				t.Fatalf("unexpected probe: %s", probe)
			}
			return CmdResult{Code: 0, Out: "images:\n  controller: docker.io/local/mca-controller:src-def\n"}
		}
		got := d.followedRepository()
		if got == nil || !strings.Contains(*got, "mca-controller:src-def") {
			t.Fatalf("unexpected followed content: %v", got)
		}
		if d.FollowedURL == nil || *d.FollowedURL != "http://forgejo-http.forgejo.svc.cluster.local:3000/ci-admin/infra-gitops.git" {
			t.Fatalf("unexpected FollowedURL: %v", d.FollowedURL)
		}
		if len(d.Report.NonReleves) != 0 {
			t.Fatalf("unexpected missing entries: %+v", d.Report.NonReleves)
		}
	})
}
