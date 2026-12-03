package day0

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestReinstallWaitsForGovernanceAndRunningController(t *testing.T) {
	for _, mode := range []string{"ready", "stale-pod", "never-ready"} {
		t.Run(mode, func(t *testing.T) {
			f := newVerifyFamilyFixture(t)
			if mode == "stale-pod" {
				f.drift = "pod"
			}
			readings, refreshes := 0, 0
			var order []string
			r := &fakeOpsRunner{fn: func(tool string, args ...string) (string, string, error) {
				call := strings.Join(args, " ")
				switch {
				case tool == "git" && slices.Contains(args, "status"):
					return familyOutput("")
				case tool == "git" && slices.Contains(args, "branch"):
					return familyOutput("origin/main")
				case tool == "container" && slices.Contains(args, "inspect"):
					return familyOutput("present")
				case tool == "curl" && slices.Contains(args, "DELETE"):
					return familyOutput("\n204")
				case tool == "curl" && strings.Contains(call, "/branches/main") && !slices.Contains(args, "-X"):
					readings++
					if mode == "never-ready" || readings < 7 {
						return "", "", errors.New("main unavailable")
					}
					return familyOutput(`{"commit":{"id":"1111111111111111111111111111111111111111"}}`)
				case tool == "kubectl" && strings.Contains(call, " annotate application mca-root"):
					refreshes++
				case tool == "kubectl" && strings.Contains(call, "rollout status deployment/mca-controller"):
					order = append(order, "rollout")
				case tool == "kubectl" && strings.Contains(call, "get pods") && strings.Contains(call, "app=mca-controller"):
					order = append(order, "pod")
				case tool == "kubectl" && strings.Contains(call, "jsonpath={.data.etat}"):
					order = append(order, "pause")
					return familyOutput("pause")
				}
				return f.run(tool, args...)
			}}
			var out bytes.Buffer
			env := map[string]string{"MCA_PLATFORM_DIR": f.cfg.RootDir, "HOME": f.cfg.RootDir, "CONFIRM_REINSTALL_INFRA": familyCluster, "MCA_DEMARRAGE_EN_COURS": "1", "KUBE_CONTEXT": familyContext, "PLATEFORME_PAS_SECONDES": "0", "INFRA_APPS": "mca-root", "GOVERNANCE_CHECK_TIMEOUT_S": "10"}
			rc := RunDay0Context(context.Background(), []string{"--reinstall-infra-repo"}, env, r, nil, &out, &out)
			switch mode {
			case "never-ready":
				if rc == 0 || readings != 90 || slices.Contains(order, "rollout") {
					t.Errorf("délai 900 s : rc=%d lectures=%d ordre=%v %s", rc, readings, order, &out)
				}
			case "stale-pod":
				if rc == 0 || !strings.Contains(out.String(), "pod du contrôleur") || slices.Contains(order, "pause") {
					t.Errorf("pod périmé accepté : %d %v %s", rc, order, &out)
				}
			case "ready":
				if rc != 0 || readings < 9 || refreshes < 2 || !strings.Contains(strings.Join(order, " "), "rollout pod pause") {
					t.Errorf("réception incomplète : rc=%d lectures=%d refresh=%d ordre=%v %s", rc, readings, refreshes, order, &out)
				}
			}
		})
	}
}
