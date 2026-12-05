package ops

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/brainztorm/mca/code/internal/platform/drivers"
)

type shutdownTestDriver struct {
	platformTestDriver
	nodes []string
	stop  func()
}

func (d shutdownTestDriver) RunningNodes() ([]string, error) { return d.nodes, nil }
func (d shutdownTestDriver) Stop() error {
	if d.stop != nil {
		d.stop()
	}
	return nil
}

func shutdownFixture(t *testing.T, d shutdownTestDriver, kubectl func(Command) error) (*operationFixture, *strings.Builder) {
	t.Helper()
	f := newPlatformFixture(t, true)
	f.env["CONFIRM_PLATEFORME"] = "1"
	f.env["PLATEFORME_ATTENTE_ARRET_SECONDES"] = "0"
	f.env["PLATEFORME_ATTENTE_API_SECONDES"] = "0"
	f.driver = func(string, *FolderConfig) (drivers.Driver, error) {
		return d, nil
	}
	var calls strings.Builder
	f.tools["kubectl"] = func(call Command) error {
		calls.WriteString(strings.Join(call.Args, " ") + "\n")
		return kubectl(call)
	}
	return f, &calls
}

func TestShutdownWaitsForServiceAndPreservesState(t *testing.T) {
	t.Parallel()
	var f *operationFixture
	var log *strings.Builder
	f, log = shutdownFixture(t, shutdownTestDriver{}, func(call Command) error {
		args := strings.Join(call.Args, " ")
		switch {
		case strings.Contains(args, "get configmap mca-installation"), strings.HasSuffix(args, "/readyz"):
			return nil
		case strings.Contains(args, "config get-contexts"):
			return commandOutput("fixture-context")(call)
		case strings.Contains(args, "get configmap mca-plateforme-etat"):
			return commandOutput(`{"data":{"etat":"pause"}}`)(call)
		case strings.HasSuffix(args, "get jobs -o json"):
			return commandOutput(`{"items":[{"metadata":{"name":"renovate-pending"}},{"metadata":{"name":"renovate-preflight"}}]}`)(call)
		case strings.Contains(args, "get deploy forgejo -o jsonpath="):
			return commandOutput("2")(call)
		case strings.HasSuffix(args, "get deploy forgejo -o json"):
			return commandOutput(`{"spec":{"selector":{"matchLabels":{"app":"forgejo"}}}}`)(call)
		case strings.HasSuffix(args, "get deploy forgejo"), strings.HasSuffix(args, "get application forgejo-app"), strings.HasSuffix(args, "get application sonarqube-app"):
			return nil
		case strings.Contains(args, "scale deploy forgejo"):
			state, _ := os.ReadFile(f.env["MCA_STATE_FILE"])
			if strings.Contains(string(state), `"forgejo/deploy/forgejo":2`) {
				log.WriteString("saved before scale\n")
			}
			return commandFailure(1)
		case strings.Contains(args, "get pods -l app=forgejo"):
			return commandOutput("forgejo-pod")(call)
		case strings.Contains(args, "patch configmap"), strings.Contains(args, "delete job"):
			return nil
		case strings.Contains(args, "api/admin/platform-pause"):
			return commandOutput("{}")(call)
		}
		return commandFailure(1)
	})
	f.env["MCA_JALONS"] = "1"
	if err := os.WriteFile(f.env["MCA_STATE_FILE"], []byte(`{"test_coupe":27}`), 0600); err != nil {
		t.Fatal(err)
	}
	var out, stderr bytes.Buffer
	if rc := f.platform([]string{"--platform", "mac-kiac", "stop"}, nil, &out, &stderr); rc != 0 {
		t.Fatalf("stop %d : %s", rc, &stderr)
	}
	calls := log.String()
	before, after, found := strings.Cut(out.String(), "::jalon:: renovate-arret ")
	if !found || !strings.Contains(before, "::jalon:: arret-travail ") || !strings.Contains(after, "::jalon:: arret-services ") {
		t.Error("jalon d'arrêt du passage de Renovate absent ou déplacé")
	}
	for _, want := range []string{"saved before scale", "delete job renovate-pending renovate-preflight --ignore-not-found --cascade=foreground --wait=true", "get pods -l job-name=renovate-preflight", `"test_coupe":null`} {
		if !strings.Contains(calls, want) {
			t.Errorf("action absente : %s", want)
		}
	}
	if !strings.Contains(out.String(), "relancé par Argo CD pendant l'arrêt : remis à 0") || strings.Count(calls, "scale deploy forgejo --replicas=0") != 2 {
		t.Error("service relancé non remis à zéro")
	}
	for _, want := range []string{"CronJob Renovate non suspendu", "réparation automatique de sonarqube-app non suspendue", "absent : ignoré", "forgejo/deploy/forgejo non arrêté", "pods tournent encore après 0 s", "À noter : forgejo encore actif"} {
		if !strings.Contains(out.String()+stderr.String(), want) {
			t.Errorf("avertissement absent : %s", want)
		}
	}
	if mark := jsonIntPtr(ReadStateFile(f.env["MCA_STATE_FILE"]), "test_coupe"); mark == nil || *mark != 27 {
		t.Errorf("marque locale : %v", mark)
	}
}

func TestShutdownReportsContextAndWaitsForAPI(t *testing.T) {
	t.Parallel()
	for _, scenario := range []string{"missing", "stopped", "running"} {
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()
			d := shutdownTestDriver{}
			if scenario == "running" {
				d.nodes = []string{"kiac-fixture-worker-0"}
			}
			f, _ := shutdownFixture(t, d, func(call Command) error {
				args := strings.Join(call.Args, " ")
				switch {
				case strings.Contains(args, "get configmap mca-installation"):
					return nil
				case strings.Contains(args, "config get-contexts"):
					if scenario != "missing" {
						return commandOutput("fixture-context")(call)
					}
					return nil
				}
				return commandFailure(1)
			})
			var out bytes.Buffer
			rc := f.platform([]string{"--platform", "mac-kiac", "stop"}, nil, &out, &out)
			want := "plateforme non installée : contexte fixture-context introuvable"
			if scenario == "stopped" {
				want = "plateforme déjà arrêtée (d'après le fichier du Mac)"
			}
			if scenario == "running" {
				want = "j'attends qu'il réponde pour un arrêt propre (au plus 0 s)"
			}
			if (rc == 0) != (scenario == "stopped") || !strings.Contains(out.String(), want) {
				t.Errorf("rc=%d : %s", rc, &out)
			}
		})
	}
}

func TestShutdownMeasuresAndTrimsBeforePowerOff(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"ok", "failed"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			off := false
			var log *strings.Builder
			d := shutdownTestDriver{stop: func() {
				log.WriteString("power off\n")
				off = true
			}}
			f, log := shutdownFixture(t, d, func(call Command) error {
				args := strings.Join(call.Args, " ")
				switch {
				case strings.Contains(args, "config get-contexts"):
					return commandOutput("fixture-context")(call)
				case strings.Contains(args, "get configmap mca-installation"), strings.HasSuffix(args, "/readyz"):
					return nil
				case strings.Contains(args, "get configmap mca-plateforme-etat"):
					return commandOutput(`{"data":{"etat":"pause"}}`)(call)
				case strings.Contains(args, "get nodes"):
					return commandOutput("kiac-fixture-worker-0")(call)
				case strings.Contains(args, "debug node/kiac-fixture-worker-0"):
					if mode == "failed" {
						return commandFailure(1)
					}
					return commandOutput("/host: 2 GiB trimmed")(call)
				case strings.Contains(args, "patch "), strings.Contains(args, "get pods -o name"):
					return nil
				}
				return commandFailure(1)
			})
			f.tools["pgrep"] = func(call Command) error {
				if !off {
					return commandOutput("76")(call)
				}
				return nil
			}
			f.tools["top"] = commandOutput("2G")
			f.tools["df"] = func(call Command) error {
				capacity := "1953125"
				if off {
					capacity = "3906250"
				}
				return commandOutput("Filesystem 1024-blocks Used Available\n/dev/fake 0 0 " + capacity)(call)
			}
			var out bytes.Buffer
			rc := f.platform([]string{"--platform", "mac-kiac", "stop"}, nil, &out, &out)
			if rc != 0 {
				t.Fatal(rc, out.String())
			}
			beforePower, _, found := strings.Cut(log.String(), "power off")
			if !found || !strings.Contains(beforePower, "debug node/kiac-fixture-worker-0") {
				t.Error("trim absent avant extinction")
			}
			m := ReadStateFile(f.env["MCA_STATE_FILE"])
			for _, key := range []string{"memoire_rendue_go", "place_rendue_go"} {
				if v := jsonIntPtr(m, key); v == nil || *v != 2 {
					t.Errorf("%s : %v", key, v)
				}
			}
			if _, exists := m["place_non_rendue"]; !exists || jsonBool(m, "place_non_rendue") != (mode == "failed") || strings.Contains(out.String(), "Place non rendue :") != (mode == "failed") {
				t.Error("bilan de trim incohérent")
			}
			if !strings.Contains(out.String(), "mémoire rendue au Mac ≈ 2 Go, place libre sur le Mac 2 Go → 4 Go") {
				t.Errorf("mesures : %s", &out)
			}
		})
	}
}

func TestStopAndResetTrimsOnceAndPropagatesResetFailure(t *testing.T) {
	off := false
	driver := shutdownTestDriver{stop: func() { off = true }}
	f, calls := shutdownFixture(t, driver, func(call Command) error {
		args := strings.Join(call.Args, " ")
		switch {
		case strings.Contains(args, "config get-contexts"):
			return commandOutput("fixture-context")(call)
		case strings.HasSuffix(args, "/readyz"), strings.Contains(args, "patch "), strings.Contains(args, "get configmap mca-installation"):
			return nil
		case strings.Contains(args, "get configmap mca-plateforme-etat"):
			return commandOutput(`{"data":{"etat":"pause"}}`)(call)
		case strings.Contains(args, "get nodes"):
			return commandOutput("fixture-node fixture-node")(call)
		case strings.Contains(args, "debug node/fixture-node"):
			return commandOutput("/host: 2 GiB trimmed")(call)
		}
		return commandFailure(1)
	})
	reset := "reset-fixture"
	f.env["MCA_RECETTE_SCRIPT"] = reset
	f.tools[reset] = func(call Command) error {
		if !slices.Contains(call.ExtraEnv, "MCA_SANS_TRIM=1") {
			t.Fatal("le reset imbriqué doit laisser fstrim à l’arrêt")
		}
		return commandFailure(1)
	}
	var output bytes.Buffer
	rc := f.platform([]string{"--platform", "mac-kiac", "stop-and-reset"}, nil, &output, &output)
	if rc != 1 || !off || strings.Count(calls.String(), "fstrim -v /host") != 1 {
		t.Fatalf("exit=%d, arrêt=%t, appels=%s, sortie=%s", rc, off, calls, &output)
	}
}
