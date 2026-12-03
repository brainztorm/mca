package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func shutdownFixture(t *testing.T, kubectl string) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv("PATH", root)
	t.Setenv("HOME", root)
	t.Setenv("MCA_PLATFORM_DIR", root)
	t.Setenv("CLUSTER_NAME", "fixture")
	t.Setenv("KUBE_CONTEXT", "fixture-context")
	t.Setenv("CONFIRM_PLATEFORME", "1")
	t.Setenv("MCA_STATE_FILE", filepath.Join(root, "state.json"))
	t.Setenv("CALLS", filepath.Join(root, "calls"))
	t.Setenv("PLATEFORME_ATTENTE_ARRET_SECONDES", "0")
	t.Setenv("PLATEFORME_ATTENTE_API_SECONDES", "0")
	statusStub(t, root, "kubectl", "echo \"$*\" >> \"$CALLS\"\n"+kubectl)
	return root
}

func TestShutdownWaitsForServiceAndPreservesState(t *testing.T) {
	t.Setenv("MCA_JALONS", "1")
	root := shutdownFixture(t, `case "$*" in
*"get configmap mca-installation"*|*"/readyz") exit 0;;
*"config get-contexts"*) echo fixture-context;;
*"get configmap mca-plateforme-etat"*) echo '{"data":{"etat":"pause"}}';;
*"get jobs -o json") echo '{"items":[{"metadata":{"name":"renovate-pending"}},{"metadata":{"name":"renovate-preflight"}}]}';;
*"get deploy forgejo -o jsonpath="*) echo 2;;
*"get deploy forgejo -o json") echo '{"spec":{"selector":{"matchLabels":{"app":"forgejo"}}}}';;
*"get deploy forgejo") exit 0;;
*"scale deploy forgejo"*) if /usr/bin/grep -q '"forgejo/deploy/forgejo":2' "$MCA_STATE_FILE"; then echo 'saved before scale' >> "$CALLS"; fi; exit 1;;
*"get pods -l app=forgejo"*) echo forgejo-pod;;
*"get application forgejo-app") exit 0;;
*"get application sonarqube-app") exit 0;;
*"patch application"*|*"patch cronjob"*) exit 1;;
*"patch configmap"*|*"delete job"*) exit 0;;
*"api/admin/platform-pause"*) echo '{}';;
*) exit 1;;
esac`)
	if err := os.WriteFile(os.Getenv("MCA_STATE_FILE"), []byte(`{"test_coupe":27}`), 0600); err != nil {
		t.Fatal(err)
	}
	statusStub(t, root, "container", "exit 0")
	var out, stderr bytes.Buffer
	if rc := RunPlatform([]string{"--platform", "mac-kiac", "stop"}, nil, &out, &stderr); rc != 0 {
		t.Fatalf("stop %d : %s", rc, &stderr)
	}
	raw, err := os.ReadFile(os.Getenv("CALLS"))
	if err != nil {
		t.Fatal(err)
	}
	calls := string(raw)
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
	if mark := jsonIntPtr(ReadStateFile(os.Getenv("MCA_STATE_FILE")), "test_coupe"); mark == nil || *mark != 27 {
		t.Errorf("marque locale : %v", mark)
	}
}

func TestShutdownReportsContextAndWaitsForAPI(t *testing.T) {
	for _, scenario := range []string{"missing", "stopped", "running"} {
		t.Run(scenario, func(t *testing.T) {
			root := shutdownFixture(t, `case "$*" in
*"get configmap mca-installation"*) exit 0;;
*"config get-contexts"*) [ "$SCENARIO" = missing ] || echo fixture-context;;
*) exit 1;;
esac`)
			t.Setenv("SCENARIO", scenario)
			statusStub(t, root, "container", `[ "$SCENARIO" != running ] || echo kiac-fixture-worker-0`)
			var out bytes.Buffer
			rc := RunPlatform([]string{"--platform", "mac-kiac", "stop"}, nil, &out, &out)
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
	for _, mode := range []string{"ok", "failed"} {
		t.Run(mode, func(t *testing.T) {
			root := shutdownFixture(t, `case "$*" in
*"config get-contexts"*) echo fixture-context;;
*"get configmap mca-installation"*|*"/readyz") exit 0;;
*"get configmap mca-plateforme-etat"*) echo '{"data":{"etat":"pause"}}';;
*"get nodes"*) echo kiac-fixture-worker-0;;
*"debug node/kiac-fixture-worker-0"*) [ "$TRIM_MODE" != failed ] || exit 1; echo '/host: 2 GiB trimmed';;
*"patch "*|*"get pods -o name"*) exit 0;;
*) exit 1;;
esac`)
			t.Setenv("TRIM_MODE", mode)
			t.Setenv("OFF", filepath.Join(root, "off"))
			statusStub(t, root, "kiac", `echo 'power off' >> "$CALLS"; : > "$OFF"`)
			statusStub(t, root, "container", "exit 0")
			statusStub(t, root, "pgrep", `[ -f "$OFF" ] || echo 76`)
			statusStub(t, root, "top", "echo 2G")
			statusStub(t, root, "df", `echo 'Filesystem 1024-blocks Used Available'
if [ -f "$OFF" ]; then echo '/dev/fake 0 0 3906250'; else echo '/dev/fake 0 0 1953125'; fi`)
			var out bytes.Buffer
			rc := RunPlatform([]string{"--platform", "mac-kiac", "stop"}, nil, &out, &out)
			if rc != 0 {
				t.Fatal(rc, out.String())
			}
			calls, err := os.ReadFile(os.Getenv("CALLS"))
			if err != nil {
				t.Fatal(err)
			}
			beforePower, _, off := strings.Cut(string(calls), "power off")
			if !off || !strings.Contains(beforePower, "debug node/kiac-fixture-worker-0") {
				t.Error("trim absent avant extinction")
			}
			m := ReadStateFile(os.Getenv("MCA_STATE_FILE"))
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
