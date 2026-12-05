package ops

import (
	"bytes"
	"fmt"
	"io"

	"github.com/brainztorm/mca/code/internal/platform/drivers"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type platformStartFixture struct {
	*operationFixture
	scenario string
	calls    strings.Builder
}

func startFixture(t *testing.T, scenario string) *platformStartFixture {
	t.Helper()
	f := &platformStartFixture{operationFixture: newPlatformFixture(t, true), scenario: scenario}
	root := f.root
	hosts := filepath.Join(root, ".local", "hosts")
	if err := os.MkdirAll(filepath.Dir(hosts), 0700); err != nil {
		t.Fatal(err)
	}
	f.env["MCA_MAC_HOSTS_FILE"] = hosts
	f.env["PLATEFORME_PAS_SECONDES"] = "0"
	f.env["PLATEFORME_ATTENTE_PRETS_SECONDES"] = "11"
	f.env["PLATEFORME_ATTENTE_ARGO_SECONDES"] = "0"
	writeOfflineTestFile(t, f.env["MCA_STATE_FILE"], `{"etat":"production","demarrage_inacheve":true,"duree_demarrage_s":80}`)
	if scenario != "stale" {
		writeOfflineTestFile(t, hosts, RenderHostsContent("", "192.0.2.1", ManagedHosts))
	}
	f.tools["curl"] = commandOutput("200")
	engineStarted := false
	f.tools["container"] = func(call Command) error {
		switch strings.Join(call.Args, " ") {
		case "system status":
			if f.scenario == "engine" && !engineStarted {
				return commandFailure(1)
			}
		case "system start":
			engineStarted = true
		}
		return nil
	}
	f.driver = func(string, *FolderConfig) (drivers.Driver, error) {
		return startTestDriver{engineReady: func() bool {
			return f.scenario != "engine" || engineStarted
		}}, nil
	}
	f.tools["kiac"] = func(call Command) error {
		args := strings.Join(call.Args, " ")
		if args == "get clusters" {
			if f.scenario == "engine" && !engineStarted {
				return commandFailure(1)
			}
			return commandOutput("fixture")(call)
		}
		if strings.HasPrefix(args, "resume cluster") && f.scenario == "network" {
			return commandFailure(1)
		}
		return nil
	}
	if scenario != "network" && scenario != "nodes" {
		f.env["MCA_REPRISE_SCRIPT"] = filepath.Join(root, "resume")
		f.tools[f.env["MCA_REPRISE_SCRIPT"]] = commandOutput("")
	}
	f.tools["kubectl"] = f.kubectl
	f.env["MCA_RECETTE_SCRIPT"] = filepath.Join(root, "recette")
	f.tools[f.env["MCA_RECETTE_SCRIPT"]] = func(Command) error { return commandFailure(1) }
	return f
}

type startTestDriver struct {
	platformTestDriver
	engineReady func() bool
}

func (d startTestDriver) ClusterExists() (bool, error) {
	if !d.engineReady() {
		return false, commandFailure(1)
	}
	return true, nil
}

func (f *platformStartFixture) kubectl(call Command) error {
	args := strings.Join(call.Args, " ")
	f.calls.WriteString(args + "\n")
	switch {
	case strings.Contains(args, "config get-contexts"):
		return commandOutput("fixture-context")(call)
	case strings.Contains(args, "get configmap mca-installation"), strings.HasSuffix(args, "/readyz"):
		return nil
	case strings.Contains(args, "get configmap mca-plateforme-etat"):
		if f.scenario == "production" {
			return commandOutput(`{"data":{"etat":"production"}}`)(call)
		}
		return commandOutput(`{"data":{"replicas":"{\"forgejo/deploy/forgejo\":2}","selfheal":"{\"app\":true}"}}`)(call)
	case strings.HasSuffix(args, "get nodes --no-headers"):
		return commandOutput("node Ready")(call)
	case strings.HasSuffix(args, "get nodes"), strings.HasSuffix(args, "get deploy forgejo"):
		return nil
	case strings.Contains(args, "get svc traefik -o"):
		return commandOutput("192.0.2.1")(call)
	case strings.HasSuffix(args, "/services/traefik"):
		return commandOutput(`{"status":{"loadBalancer":{"ingress":[{"ip":"192.0.2.1"}]}}}`)(call)
	case strings.Contains(args, "wait --for=condition=Ready"):
		if f.scenario != "nodes" && f.scenario != "warnings" {
			return nil
		}
	case strings.Contains(args, "get secret mca-forgejo-token"):
		return commandOutput("present")(call)
	case strings.Contains(args, "scale deploy forgejo"), strings.Contains(args, "rollout status deploy/forgejo"), strings.Contains(args, "patch application app"), strings.Contains(args, "patch cronjob renovate"):
		if f.scenario != "warnings" {
			return nil
		}
	case strings.Contains(args, "api/admin/platform-pause"):
		if f.scenario != "warnings" {
			return commandOutput("{}")(call)
		}
	case strings.HasSuffix(args, "get configmap mca-recette-accelere"):
		if f.scenario == "warnings" {
			return nil
		}
	case strings.Contains(args, "patch configmap"), strings.Contains(args, "apply -f"):
		return nil
	case strings.Contains(args, "/healthz"):
		return commandOutput(`{"paused":true}`)(call)
	}
	return commandFailure(1)
}

func TestPlatformStartRestoresExpectedState(t *testing.T) {
	t.Parallel()
	for _, scenario := range []string{"engine", "network", "warnings", "stale", "production"} {
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()
			f := startFixture(t, scenario)
			var out bytes.Buffer
			rc := f.platform([]string{"--platform", "mac-kiac", "start"}, nil, &out, &out)
			calls := f.calls.String()
			switch scenario {
			case "stale":
				if rc != 1 || !strings.Contains(out.String(), "hôtes privés de la plateforme en retard") || strings.Contains(calls, "scale deploy forgejo") {
					t.Errorf("hôtes privés : %d %s", rc, &out)
				}
			case "production":
				if !strings.Contains(out.String(), "un passage de Renovate est lancé tout de suite") {
					t.Errorf("reprise Production : %s", &out)
				}
			default:
				if rc != 0 || !strings.Contains(out.String(), "GO : la plateforme est démarrée (pause)") {
					t.Errorf("arrivée : %d %s", rc, &out)
				}
				if !strings.Contains(out.String(), "Démarrage : environ 2 min (dernière fois : 1 min 20 s)") {
					t.Error("durée annoncée absente")
				}
				if !strings.Contains(calls, "get nodes\n") || !strings.Contains(calls, "wait --for=condition=Ready nodes --all --timeout=300s") {
					t.Error("attentes API ou nœuds absentes")
				}
				if scenario == "network" && !strings.Contains(out.String(), "API Kubernetes joignable depuis le Mac") {
					t.Errorf("reprise réseau : %s", &out)
				}
				if scenario == "warnings" {
					for _, w := range []string{"tous les nœuds ne sont pas encore prêts", "forgejo/deploy/forgejo non remis en route", "forgejo pas prêt après 11 s", "réparation automatique de app non rétablie", "CronJob Renovate non suspendu", "Pause du contrôleur non posée", "À noter : forgejo pas prêt"} {
						if !strings.Contains(out.String(), w) {
							t.Errorf("avertissement manquant : %s", w)
						}
					}
				}
			}
		})
	}
}

func TestStartupContinuesWithStaleSystemHostsWithoutTerminal(t *testing.T) {
	t.Parallel()
	f := startFixture(t, "stale")
	root := f.root
	path := filepath.Join(root, "system-hosts")
	f.env["MCA_MAC_HOSTS_FILE"] = path
	const existing = "127.0.0.1 localhost\n"
	if err := os.WriteFile(path, []byte(existing), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	rc := f.platform([]string{"--platform", "mac-kiac", "start"}, nil, &out, &out)
	data, err := os.ReadFile(path)
	if rc != 0 || err != nil || string(data) != existing || !strings.Contains(out.String(), "le démarrage sans terminal continue") {
		t.Errorf("hôtes système à la reprise sans terminal : rc=%d, fichier=%q, erreur=%v, sortie=%s", rc, data, err, &out)
	}
}

func TestResumeFailsWhenNodesAreNotReady(t *testing.T) {
	t.Parallel()
	f := startFixture(t, "nodes")
	var out bytes.Buffer
	rc := f.hosts([]string{"--platform", "mac-kiac"}, nil, &out, &out)
	if rc == 0 || strings.Contains(out.String(), "=== Terminé.") {
		t.Errorf("reprise avec nœuds non prêts : %d %s", rc, &out)
	}
}

func TestPlatformMilestonesInStartupOrder(t *testing.T) {
	t.Parallel()
	for _, enabled := range []string{"0", "1"} {
		t.Run(enabled, func(t *testing.T) {
			t.Parallel()
			f := startFixture(t, "warnings")
			f.env["MCA_JALONS"] = enabled
			var out bytes.Buffer
			f.platform([]string{"--platform", "mac-kiac", "start"}, nil, &out, &out)
			var ids []string
			for _, line := range strings.Split(out.String(), "\n") {
				if id, found := strings.CutPrefix(line, "::jalon:: "); found {
					name, detail, ok := strings.Cut(id, " ")
					if !ok || detail == "" {
						t.Fatal(line)
					}
					ids = append(ids, name)
				}
			}
			want := ""
			if enabled == "1" {
				want = "demarrage-existe demarrage-vm demarrage-services demarrage-etat demarrage-controle"
			}
			if strings.Join(ids, " ") != want {
				t.Errorf("jalons : %v", ids)
			}
		})
	}
}

func TestStartupChecksArgoPodsAndLocalModel(t *testing.T) {
	t.Parallel()
	for _, scenario := range []string{"unhealthy", "model-restart"} {
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()
			f := startFixture(t, "warnings")
			root := f.root
			f.scenario = "nominal"
			f.tools["kubectl"] = func(call Command) error {
				args := strings.Join(call.Args, " ")
				switch {
				case strings.HasSuffix(args, "get applications --no-headers"):
					if scenario == "unhealthy" {
						return commandOutput("app OutOfSync Degraded")(call)
					}
					if scenario == "offline-master" {
						return commandOutput("app Unknown Healthy")(call)
					}
					return nil
				case strings.Contains(args, "get application mca-root"):
					return commandOutput(`{"spec":{"source":{"repoURL":"http://forgejo.master.mca/ci-admin/infra-gitops.git"}}}`)(call)
				case strings.HasSuffix(args, "get pods -A --no-headers"):
					if scenario == "unhealthy" {
						return commandOutput("ns pod 0/1 Terminating")(call)
					}
					return nil
				}
				return f.kubectl(call)
			}
			f.env["OMLX_BASE_URL"] = "http://model.local:1234/v1"
			f.env["OMLX_BASE_PATH"] = root
			f.env["MCA_OMLX_CLI"] = filepath.Join(root, "omlx-cli")
			if err := os.WriteFile(f.env["MCA_OMLX_CLI"], []byte("fixture"), 0700); err != nil {
				t.Fatal(err)
			}
			writeOfflineTestFile(t, filepath.Join(root, "settings.json"), `{"server":{"host":"0.0.0.0"}}`)
			restarted := false
			f.tools["curl"] = func(call Command) error {
				args := strings.Join(call.Args, " ")
				switch {
				case strings.HasSuffix(args, "127.0.0.1:1234/v1/models"):
					if scenario == "model-restart" {
						return commandOutput("401")(call)
					}
				case strings.HasSuffix(args, "model.local:1234/v1/models"):
					if restarted {
						return commandOutput("401")(call)
					}
				case strings.HasSuffix(args, "healthz"):
					return commandOutput("200")(call)
				}
				return nil
			}
			f.tools[f.env["MCA_OMLX_CLI"]] = func(call Command) error {
				if strings.Join(call.Args, " ") != "restart" {
					return commandFailure(1)
				}
				restarted = true
				return nil
			}
			var out bytes.Buffer
			rc := f.platform([]string{"--platform", "mac-kiac", "start"}, nil, &out, &out)
			switch scenario {
			case "unhealthy":
				for _, want := range []string{"1 application(s) Argo CD pas encore Synced/Healthy", "pod(s) encore Terminating", "IA locale arrêtée : lancez oMLX"} {
					if !strings.Contains(out.String(), want) {
						t.Errorf("absent : %s", want)
					}
				}
				if rc != 1 {
					t.Errorf("NO-GO attendu, rc=%d", rc)
				}
			case "offline-master":
				if rc != 0 || !strings.Contains(out.String(), "attendent leur source") {
					t.Errorf("source du master : %d %s", rc, &out)
				}
			case "model-restart":
				if rc != 0 || !strings.Contains(out.String(), "oMLX relancé : il répond sur") {
					t.Errorf("relance : %d %s", rc, &out)
				}
			}
		})
	}
}

func TestStartFailurePrintsDiagnosisThenResumeReport(t *testing.T) {
	t.Parallel()
	f := startFixture(t, "warnings")
	f.env["MCA_IN_DIAGNOSE"] = "0"
	f.reportStartFailure = func(_, cluster, _, step string, _ int64, rc int, stdout, _ io.Writer) int {
		if step != "reprise des machines virtuelles" || rc != 1 {
			t.Errorf("diagnostic : étape %q, code %d", step, rc)
		}
		_, _ = fmt.Fprintln(stdout, "Diagnostic de la plateforme "+cluster)
		return 1
	}
	f.tools[f.env["MCA_REPRISE_SCRIPT"]] = func(call Command) error {
		for _, v := range call.ExtraEnv {
			if report, ok := strings.CutPrefix(v, "MCA_REPRISE_RAPPORT="); ok {
				writeOfflineTestFile(t, report, "Cause : API de la VM indisponible\nSolution : vérifier la VM\n")
			}
		}
		return commandFailure(1)
	}
	var out bytes.Buffer
	rc := f.platform([]string{"--platform", "mac-kiac", "start"}, nil, &out, &out)
	_, after, found := strings.Cut(out.String(), "Diagnostic de la plateforme fixture")
	if rc != 1 || !found || !strings.HasSuffix(after, "Cause : API de la VM indisponible\nSolution : vérifier la VM\n") {
		t.Fatalf("sortie après échec, rc=%d : %s", rc, &out)
	}
}

// The hostsfile package uses the process PATH for its privileged command.
func TestMain(m *testing.M) {
	if os.Getenv("MCA_TEST_OSV_PROBE") == "1" {
		os.Exit(fakeOSVProbeTool(filepath.Base(os.Args[0]), os.Args[1:], os.Getenv("MCA_TEST_OSV_ACCEPT")))
	}
	if root := os.Getenv("MCA_TEST_HOSTS_ROOT"); root != "" && filepath.Base(os.Args[0]) == "sudo" {
		os.Exit(fakeHostsSudo(root, os.Args[1:]))
	}
	if root := os.Getenv("MCA_TEST_DRIVER_ROOT"); root != "" {
		switch tool := filepath.Base(os.Args[0]); tool {
		case "container", "kiac":
			os.Exit(fakeMacDriverCommand(root, tool, os.Args[1:]))
		}
	}
	os.Exit(m.Run())
}

func runMacDriverTest(t *testing.T, run, mode string, tools ...string) {
	t.Helper()
	root := t.TempDir()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools {
		if err := os.Symlink(self, filepath.Join(root, tool)); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(self, "-test.run="+run)
	cmd.Env = append(os.Environ(), "PATH="+root, "MCA_TEST_DRIVER_ROOT="+root, "MCA_TEST_DRIVER_MODE="+mode)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("pilote macOS (%s) : %v\n%s", mode, err, out)
	}
}

func fakeMacDriverCommand(root, tool string, args []string) int {
	switch os.Getenv("MCA_TEST_DRIVER_MODE") {
	case "forced-stop":
		attempt := filepath.Join(root, "attempt")
		if tool == "kiac" {
			if err := os.WriteFile(attempt, []byte(strings.Join(args, " ")), 0600); err != nil {
				return 2
			}
			return 1
		}
		if !pathExists(attempt) {
			fmt.Println("kiac-fixture-worker-0")
		}
	case "teardown-inventory":
		if tool != "container" || !slices.Equal(args, []string{"list", "-a", "-q"}) {
			return 2
		}
		fmt.Println("kiac-test-control-plane\nkiac-test-worker-12\nkiac-test-backup")
	default:
		return 2
	}
	return 0
}

func fakeHostsSudo(root string, args []string) int {
	if slices.Equal(args, []string{"-n", "true"}) {
		return 0
	}
	path := filepath.Join(root, "system-hosts")
	if len(args) != 8 || args[0] != "-p" || args[2] != "/bin/sh" || args[3] != "-c" ||
		args[7] != path || filepath.Dir(args[6]) != root || !strings.HasPrefix(filepath.Base(args[6]), "mca-hosts.") {
		return 2
	}
	if err := copySingleFileMode(path, path+".avant-mca", 0600); err != nil {
		return 1
	}
	if err := copySingleFileMode(args[6], path, 0600); err != nil {
		return 1
	}
	return 0
}

func TestResumeExplainsAndAppliesSystemHosts(t *testing.T) {
	root := os.Getenv("MCA_TEST_HOSTS_ROOT")
	if root == "" {
		t.Parallel()
		root = t.TempDir()
		self, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(self, filepath.Join(root, "sudo")); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(self, "-test.run=^TestResumeExplainsAndAppliesSystemHosts$")
		cmd.Env = append(os.Environ(), "PATH="+root, "MCA_TEST_HOSTS_ROOT="+root, "MCA_MAC_HOSTS_TMPDIR="+root)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("reprise des hôtes système : %v\n%s", err, out)
		}
		return
	}
	f := startFixture(t, "network")
	path := filepath.Join(root, "system-hosts")
	f.env["MCA_MAC_HOSTS_FILE"] = path
	if err := os.WriteFile(path, []byte("127.0.0.1 localhost\n192.0.2.8 forgejo.mca.local\n"), 0600); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if rc := f.hosts([]string{"--platform", "mac-kiac"}, nil, &out, &out); rc != 0 {
		t.Fatal(rc, out.String())
	}
	for _, want := range []string{"Pourquoi :", "Aujourd'hui : forgejo.mca.local → 192.0.2.8", "ligne retirée : 192.0.2.8 forgejo.mca.local", "ligne ajoutée : 192.0.2.1 forgejo.mca.local", "sudo /bin/sh", "copie de sauvegarde"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("information absente : %s", want)
		}
	}
	if _, err := os.Stat(path + ".avant-mca"); err != nil {
		t.Errorf("sauvegarde absente : %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil || !HostsMatchIP(string(raw), "192.0.2.1", ManagedHosts) {
		t.Errorf("noms après mise à jour : %s / %v", raw, err)
	}
}

func TestResumeCreatesMissingPrivateHostsWithConfiguredNames(t *testing.T) {
	t.Parallel()
	f := startFixture(t, "stale")
	f.env["FORGEJO_HOST"] = "forge.fixture"
	var out bytes.Buffer
	rc := f.hosts([]string{"--platform", "mac-kiac"}, nil, &out, &out)
	data, err := os.ReadFile(f.env["MCA_MAC_HOSTS_FILE"])
	if rc != 0 || err != nil || !strings.Contains(string(data), "192.0.2.1 forge.fixture\n") || strings.Contains(string(data), "forgejo.mca.local") {
		t.Errorf("reprise du fichier privé absent : rc=%d, contenu=%q, erreur=%v", rc, data, err)
	}
}
