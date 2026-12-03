package day0

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestProductionHealthDistinguishesUnpromotedAndUnreadable(t *testing.T) {
	project := Project{Name: "service", GitOps: ProjectGitOps{ProductionNamespace: "service-prod", Workload: "service"}}
	for _, mode := range []string{"absent", "unreadable", "unpromoted", "ready"} {
		t.Run(mode, func(t *testing.T) {
			r := &fakeOpsRunner{fn: func(_ string, args ...string) (string, string, error) {
				line := strings.Join(args, " ")
				switch {
				case strings.Contains(line, "get ns") && mode == "absent":
					return "", "", errors.New("absent")
				case strings.Contains(line, "get deploy") && mode == "unreadable":
					return "", "", errors.New("deployment introuvable")
				case strings.Contains(line, ".image}") && mode == "unpromoted":
					return familyOutput("service:unpromoted")
				case strings.Contains(line, ".image}"):
					return familyOutput("service@sha256:abcd")
				}
				return familyOutput("1")
			}}
			var warnings bytes.Buffer
			var summary StatusSummary
			verifyProductionHealth(t.Context(), &Config{}, r, []Project{project}, &summary, &warnings)
			switch mode {
			case "absent":
				if !strings.Contains(warnings.String(), "aucune promotion encore effectuée ?") || summary.ExitCode() != 0 {
					t.Errorf("namespace absent : %s", &warnings)
				}
			case "unreadable":
				if summary.ExitCode() != 1 || !strings.Contains(strings.Join(summary.Failed, " "), "pod non prêt ou image non épinglée") {
					t.Error("Deployment illisible accepté")
				}
			case "unpromoted":
				if summary.ExitCode() != 0 || !strings.Contains(warnings.String(), "image service:unpromoted, 0 réplique") || !strings.Contains(warnings.String(), "normal avant la première PR validée") {
					t.Errorf("avertissement incomplet : %s", &warnings)
				}
			case "ready":
				if len(summary.Tested) != 1 || summary.ExitCode() != 0 {
					t.Error("production saine non reconnue")
				}
			}
		})
	}
}
