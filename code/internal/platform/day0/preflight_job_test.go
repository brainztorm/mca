package day0

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/brainztorm/mca/code/internal/yamlcompat"
	batchv1 "k8s.io/api/batch/v1"
)

func TestPreflightUsesLiveCronJobTemplate(t *testing.T) {
	cfg := newTestDay0Config(t, setupFixtureRepo(t))
	cron := `{"spec":{"jobTemplate":{"spec":{"backoffLimit":0,"template":{"spec":{"restartPolicy":"Never","volumes":[{"name":"config","configMap":{"name":"renovate-config"}},{"name":"cache","persistentVolumeClaim":{"claimName":"private-cache"}}],"containers":[{"name":"renovate","image":"live-image","resources":{"limits":{"memory":"5Gi"}},"env":[{"name":"OSV_DB_ROOT","value":"/persist/osv"},{"name":"RENOVATE_TOKEN","valueFrom":{"secretKeyRef":{"name":"renovate-forgejo-token","key":"token"}}}]}]}}}}}}`
	r := newFakeInstallRunner()
	var job batchv1.Job
	activated := false
	r.onKubectl = func(args []string, input string) (string, string, error) {
		cmd := strings.Join(args, " ")
		if strings.Contains(cmd, "get cronjob renovate") {
			return cron, "", nil
		}
		if strings.Contains(cmd, "apply -f -") {
			if strings.Contains(input, `"name":"renovate-config"`) {
				activated = true
			}
			if strings.Contains(input, "renovate-preflight") {
				raw, err := yamlcompat.ToJSONBytes([]byte(input))
				if err != nil {
					t.Fatal(err)
				}
				if err = json.Unmarshal(raw, &job); err != nil {
					t.Fatal(err)
				}
				return "", "", errors.New("échec simulé")
			}
		}
		return "", "", nil
	}
	rc := RunRenovatePreflight(context.Background(), cfg, r, io.Discard, io.Discard)
	if rc == 0 || activated || len(job.Spec.Template.Spec.Containers) != 1 {
		t.Fatalf("rc %d, config activée %t, job %v", rc, activated, job.Spec)
	}
	pod := job.Spec.Template.Spec
	c := pod.Containers[0]
	if c.Image != "live-image" || c.Resources.Limits.Memory().String() != "5Gi" || len(c.Env) != 3 || c.Env[0].Value != "/persist/osv" || c.Env[1].ValueFrom.SecretKeyRef.Name != "renovate-forgejo-token" || c.Env[2].Name != "RENOVATE_DRY_RUN" || c.Env[2].Value != "full" {
		t.Fatalf("conteneur rendu : %+v", c)
	}
	if len(pod.Volumes) != 2 || pod.Volumes[0].ConfigMap.Name != "renovate-config-candidate" || pod.Volumes[1].PersistentVolumeClaim.ClaimName != "private-cache" {
		t.Fatalf("volumes : %+v", pod.Volumes)
	}
}

func TestPreflightSchedulingAndMemory(t *testing.T) {
	for _, tc := range []struct {
		name, limit, peak, detail string
		pending, polls, rc        int
	}{
		{"custom-limit", "1024", "1200Mi", "1024 Mi", 0, 2, 1},
		{"fractional-gi", "1024", "1.25Gi", "1280 Mi", 0, 2, 1},
		{"default-limit", "", "1200Mi", "3584 Mi", 0, 2, 0},
		{"default-at-limit", "", "3584Mi", "3584 Mi", 0, 2, 1},
		{"transient", "", "", "non mesuré", 10, 11, 0},
		{"persistent", "", "", "Insufficient memory", 20, 12, 1},
		{"event-only", "", "", "volume affinity conflict", 20, 12, 1},
		{"terminal-sample", "", "5000Mi", "non mesuré", 0, 2, 0},
		{"invalid-pod", "", "", "pod log sentinel", 0, 2, 1},
		{"read-error", "", "", "illisible", 0, 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := newTestDay0Config(t, setupFixtureRepo(t))
			cfg.Env["RENOVATE_PREFLIGHT_MAX_MI"] = tc.limit
			r := newFakeInstallRunner()
			polls := 0
			const previous = "{\"active\":true}"
			active := previous
			job, candidate := false, false
			r.onKubectl = func(args []string, input string) (string, string, error) {
				cmd := strings.Join(args, " ")
				switch {
				case strings.Contains(cmd, "get cronjob renovate"):
					return `{"spec":{"jobTemplate":{"spec":{"template":{"spec":{"containers":[{"name":"renovate"}]}}}}}}`, "", nil
				case strings.Contains(cmd, "delete job renovate-preflight"):
					job = false
				case strings.Contains(cmd, "delete configmap renovate-config-candidate"):
					candidate = false
				case strings.Contains(cmd, "apply -f -"):
					var obj struct {
						Metadata struct{ Name string }
						Data     map[string]string
					}
					if err := json.Unmarshal([]byte(input), &obj); err != nil {
						t.Fatal(err)
					}
					switch obj.Metadata.Name {
					case "renovate-config":
						active = obj.Data["config.json"]
					case "renovate-config-candidate":
						candidate = true
					case "renovate-preflight":
						job = true
					}
				case strings.Contains(cmd, "get job renovate-preflight"):
					polls++
					if tc.name == "read-error" && polls == 1 {
						return "", "", errors.New("interrupted read")
					}
					if polls <= tc.pending || polls == 1 {
						return `{"metadata":{"uid":"j"}}`, "", nil
					}
					return `{"metadata":{"uid":"j"},"status":{"succeeded":1,"conditions":[{"type":"Complete","status":"True"}]}}`, "", nil
				case strings.Contains(cmd, "get pods -l job-name"):
					if tc.name == "invalid-pod" {
						return `{"items":[]}`, "", nil
					}
					if tc.name == "event-only" {
						return `{"items":[{"metadata":{"ownerReferences":[{"uid":"j","controller":true}]},"status":{"phase":"Pending"}}]}`, "", nil
					}
					if polls <= tc.pending {
						return `{"items":[{"metadata":{"ownerReferences":[{"uid":"j","controller":true}]},"status":{"phase":"Pending","conditions":[{"type":"PodScheduled","status":"False","reason":"Unschedulable","message":"Insufficient memory"}]}}]}`, "", nil
					}
					return `{"items":[{"spec":{"nodeName":"worker-A"},"metadata":{"ownerReferences":[{"uid":"j","controller":true}]},"status":{"phase":"Succeeded","containerStatuses":[{"state":{"terminated":{"exitCode":0}}}]}}]}`, "", nil
				case strings.Contains(cmd, "get events"):
					return "volume affinity conflict", "", nil
				case strings.Contains(cmd, "logs job/"):
					return "pod log sentinel", "", nil
				case strings.Contains(cmd, "top pod"):
					if tc.name == "terminal-sample" && polls == 1 {
						return "", "", errors.New("no sample")
					}
					if tc.peak == "" {
						return "", "", errors.New("metrics unavailable")
					}
					return "pod 100m " + tc.peak, "", nil
				}
				return "", "", nil
			}
			var out strings.Builder
			rc := RunRenovatePreflight(context.Background(), cfg, r, &out, &out)
			if rc != tc.rc || polls != tc.polls || !strings.Contains(out.String(), tc.detail) {
				t.Errorf("verdict attendu %d après %d observations avec diagnostic %q ; obtenu %d après %d : %s", tc.rc, tc.polls, tc.detail, rc, polls, &out)
			}
			if (active == previous) != (tc.rc != 0) || job || candidate {
				t.Errorf("configuration active ou nettoyage incorrects : active=%s job=%t candidate=%t", active, job, candidate)
			}
			node := "worker-A"
			if tc.pending >= 12 || tc.name == "invalid-pod" || tc.name == "read-error" {
				node = "?"
			}
			if !strings.Contains(out.String(), " s sur "+node) || (rc == 0 && !strings.Contains(out.String(), "ressources du CronJob")) || (rc != 0 && !strings.Contains(out.String(), "configuration actuelle conservée")) {
				t.Errorf("durée, nœud ou diagnostic du verdict manquant : %s", &out)
			}
		})
	}
}
