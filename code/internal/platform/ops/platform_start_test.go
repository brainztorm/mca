package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func startFixture(t *testing.T, scenario string) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv("PATH", root)
	t.Setenv("HOME", root)
	t.Setenv("MCA_PLATFORM_DIR", root)
	t.Setenv("MCA_IN_DIAGNOSE", "1")
	t.Setenv("MCA_STATE_FILE", filepath.Join(root, "state.json"))
	hosts := filepath.Join(root, ".local", "hosts")
	if err := os.MkdirAll(filepath.Dir(hosts), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MCA_MAC_HOSTS_FILE", hosts)
	t.Setenv("CLUSTER_NAME", "fixture")
	t.Setenv("KUBE_CONTEXT", "fixture-context")
	t.Setenv("PLATEFORME_PAS_SECONDES", "0")
	t.Setenv("PLATEFORME_ATTENTE_PRETS_SECONDES", "11")
	t.Setenv("PLATEFORME_ATTENTE_ARGO_SECONDES", "0")
	t.Setenv("SCENARIO", scenario)
	t.Setenv("ENGINE", filepath.Join(root, "engine"))
	t.Setenv("CALLS", filepath.Join(root, "calls"))
	if err := os.WriteFile(os.Getenv("MCA_STATE_FILE"), []byte(`{"etat":"production","demarrage_inacheve":true,"duree_demarrage_s":80}`), 0600); err != nil {
		t.Fatal(err)
	}
	if scenario != "stale" {
		if err := os.WriteFile(hosts, []byte(RenderHostsContent("", "192.0.2.1", ManagedHosts)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	statusStub(t, root, "curl", "echo 200")
	statusStub(t, root, "container", `case "$*" in
"system status") [ "$SCENARIO" != engine ] || [ -f "$ENGINE" ];;
"system start") : > "$ENGINE";;
esac`)
	statusStub(t, root, "kiac", `case "$*" in
"get clusters") if [ "$SCENARIO" = engine ] && [ ! -f "$ENGINE" ]; then exit 1; fi; echo fixture;;
"resume cluster"*) [ "$SCENARIO" != network ] || exit 1;;
esac`)
	statusStub(t, root, "resume", "exit 0")
	if scenario != "network" && scenario != "nodes" {
		t.Setenv("MCA_REPRISE_SCRIPT", filepath.Join(root, "resume"))
	}
	statusStub(t, root, "kubectl", `echo "$*" >> "$CALLS"
case "$*" in
*"config get-contexts"*) echo fixture-context;;
*"get configmap mca-installation"*|*"/readyz") exit 0;;
*"get configmap mca-plateforme-etat"*) if [ "$SCENARIO" = production ]; then echo '{"data":{"etat":"production"}}'; else echo '{"data":{"replicas":"{\"forgejo/deploy/forgejo\":2}","selfheal":"{\"app\":true}"}}'; fi;;
*"get nodes --no-headers") echo "node Ready";;
*"get nodes") exit 0;;
*"get svc traefik -o"*) echo 192.0.2.1;;
*"/services/traefik") echo '{"status":{"loadBalancer":{"ingress":[{"ip":"192.0.2.1"}]}}}';;
*"wait --for=condition=Ready"*) [ "$SCENARIO" != nodes ] && [ "$SCENARIO" != warnings ];;
*"get secret mca-forgejo-token"*) echo present;;
*"get deploy forgejo") exit 0;;
*"scale deploy forgejo"*|*"rollout status deploy/forgejo"*|*"patch application app"*|*"patch cronjob renovate"*) [ "$SCENARIO" != warnings ];;
*"api/admin/platform-pause"*) [ "$SCENARIO" != warnings ] || exit 1; echo '{}';;
*"get configmap mca-recette-accelere") [ "$SCENARIO" = warnings ];;
*"patch configmap"*|*"apply -f"*) exit 0;;
*"/healthz"*) echo '{"paused":true}';;
*) exit 1;;
esac`)
	statusStub(t, root, "recette", "exit 1")
	t.Setenv("MCA_RECETTE_SCRIPT", filepath.Join(root, "recette"))
	return root
}

func TestPlatformStartRestoresExpectedState(t *testing.T) {
	for _, scenario := range []string{"engine", "network", "warnings", "stale", "production"} {
		t.Run(scenario, func(t *testing.T) {
			startFixture(t, scenario)
			var out bytes.Buffer
			rc := RunPlatform([]string{"--platform", "mac-kiac", "start"}, nil, &out, &out)
			raw, err := os.ReadFile(os.Getenv("CALLS"))
			if err != nil {
				t.Fatal(err)
			}
			calls := string(raw)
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
	root := startFixture(t, "stale")
	path := filepath.Join(root, "system-hosts")
	t.Setenv("MCA_MAC_HOSTS_FILE", path)
	const existing = "127.0.0.1 localhost\n"
	if err := os.WriteFile(path, []byte(existing), 0600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	rc := RunPlatform([]string{"--platform", "mac-kiac", "start"}, nil, &out, &out)
	data, err := os.ReadFile(path)
	if rc != 0 || err != nil || string(data) != existing || !strings.Contains(out.String(), "le démarrage sans terminal continue") {
		t.Errorf("hôtes système à la reprise sans terminal : rc=%d, fichier=%q, erreur=%v, sortie=%s", rc, data, err, &out)
	}
}

func TestResumeFailsWhenNodesAreNotReady(t *testing.T) {
	startFixture(t, "nodes")
	var out bytes.Buffer
	rc := RunHosts([]string{"--platform", "mac-kiac"}, nil, &out, &out)
	if rc == 0 || strings.Contains(out.String(), "=== Terminé.") {
		t.Errorf("reprise avec nœuds non prêts : %d %s", rc, &out)
	}
}

func TestPlatformMilestonesInStartupOrder(t *testing.T) {
	for _, enabled := range []string{"0", "1"} {
		t.Run(enabled, func(t *testing.T) {
			startFixture(t, "warnings")
			t.Setenv("MCA_JALONS", enabled)
			var out bytes.Buffer
			RunPlatform([]string{"--platform", "mac-kiac", "start"}, nil, &out, &out)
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
	for _, scenario := range []string{"unhealthy", "model-restart"} {
		t.Run(scenario, func(t *testing.T) {
			root := startFixture(t, "warnings")
			t.Setenv("SCENARIO", "nominal")
			original := filepath.Join(root, "kubectl.fixture")
			if err := os.Rename(filepath.Join(root, "kubectl"), original); err != nil {
				t.Fatal(err)
			}
			t.Setenv("KUBE_FIXTURE", original)
			t.Setenv("READY_CASE", scenario)
			statusStub(t, root, "kubectl", `case "$*" in
*"get applications --no-headers") case "$READY_CASE" in unhealthy) echo 'app OutOfSync Degraded';; offline-master) echo 'app Unknown Healthy';; esac;;
*"get application mca-root"*) echo '{"spec":{"source":{"repoURL":"http://forgejo.master.mca/ci-admin/infra-gitops.git"}}}';;
*"get pods -A --no-headers") [ "$READY_CASE" != unhealthy ] || echo 'ns pod 0/1 Terminating';;
*) exec "$KUBE_FIXTURE" "$@";;
esac`)
			t.Setenv("OMLX_BASE_URL", "http://model.local:1234/v1")
			t.Setenv("OMLX_BASE_PATH", root)
			t.Setenv("MCA_OMLX_CLI", filepath.Join(root, "omlx-cli"))
			t.Setenv("RESTARTED", filepath.Join(root, "restarted"))
			if err := os.WriteFile(filepath.Join(root, "settings.json"), []byte(`{"server":{"host":"0.0.0.0"}}`), 0600); err != nil {
				t.Fatal(err)
			}
			statusStub(t, root, "curl", `case "$*" in
*"127.0.0.1:1234/v1/models") [ "$READY_CASE" != model-restart ] || echo 401;;
*"model.local:1234/v1/models") [ ! -f "$RESTARTED" ] || echo 401;;
*"healthz") echo 200;;
esac`)
			statusStub(t, root, "omlx-cli", `[ "$1" = restart ] && : > "$RESTARTED"`)
			var out bytes.Buffer
			rc := RunPlatform([]string{"--platform", "mac-kiac", "start"}, nil, &out, &out)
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
	root := startFixture(t, "warnings")
	t.Setenv("MCA_IN_DIAGNOSE", "0")
	t.Setenv("MCA_DIAG_BUDGET_STOPPED_S", "1")
	t.Setenv("MCA_DIAG_BUDGET_RUNNING_S", "1")
	statusStub(t, root, "resume", `if [ -n "$MCA_REPRISE_RAPPORT" ]; then printf 'Cause : API de la VM indisponible\nSolution : vérifier la VM\n' > "$MCA_REPRISE_RAPPORT";fi
exit 1`)
	var out bytes.Buffer
	rc := RunPlatform([]string{"--platform", "mac-kiac", "start"}, nil, &out, &out)
	_, after, found := strings.Cut(out.String(), "Diagnostic de la plateforme fixture")
	if rc != 1 || !found || !strings.HasSuffix(after, "Cause : API de la VM indisponible\nSolution : vérifier la VM\n") {
		t.Fatalf("sortie après échec, rc=%d : %s", rc, &out)
	}
}

func TestResumeExplainsAndAppliesSystemHosts(t *testing.T) {
	root := startFixture(t, "network")
	path := filepath.Join(root, "system-hosts")
	t.Setenv("MCA_MAC_HOSTS_FILE", path)
	t.Setenv("MCA_MAC_HOSTS_TMPDIR", root)
	if err := os.WriteFile(path, []byte("127.0.0.1 localhost\n192.0.2.8 forgejo.mca.local\n"), 0600); err != nil {
		t.Fatal(err)
	}
	statusStub(t, root, "sudo", `if [ "$*" = "-n true" ]; then exit 0; fi
[ "$1" = -p ] && [ "$3" = /bin/sh ] && [ "$4" = -c ] && [ "$8" = "$MCA_MAC_HOSTS_FILE" ] || exit 2
case "$7" in "$MCA_MAC_HOSTS_TMPDIR"/mca-hosts.*) ;; *) exit 2;; esac
/bin/cp "$8" "$8.avant-mca" && /bin/cp "$7" "$8"`)
	var out bytes.Buffer
	if rc := RunHosts([]string{"--platform", "mac-kiac"}, nil, &out, &out); rc != 0 {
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
	startFixture(t, "stale")
	t.Setenv("FORGEJO_HOST", "forge.fixture")
	var out bytes.Buffer
	rc := RunHosts([]string{"--platform", "mac-kiac"}, nil, &out, &out)
	data, err := os.ReadFile(os.Getenv("MCA_MAC_HOSTS_FILE"))
	if rc != 0 || err != nil || !strings.Contains(string(data), "192.0.2.1 forge.fixture\n") || strings.Contains(string(data), "forgejo.mca.local") {
		t.Errorf("reprise du fichier privé absent : rc=%d, contenu=%q, erreur=%v", rc, data, err)
	}
}
