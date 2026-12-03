package day0

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestVerifyReportsMilestonesAndDeclaredProjectProtections(t *testing.T) {
	f := newVerifyFamilyFixture(t)
	f.cfg.JalonsEnabled, f.cfg.DemoEnabled, f.cfg.LocalContract = true, false, true
	writeVerifyFamilyFile(t, f.cfg.ProjectsConfigFile, []byte("projects:\n  - name: demo-app\n    repo: ci-admin/demo-app\n    language: node\n    port: 3000\n    namespace: demo-app-prod\n"))
	f.runner.fn = func(tool string, args ...string) (string, string, error) {
		call := strings.Join(args, " ")
		switch {
		case tool == "kubectl" && slices.Contains(args, "applicationset"):
			return "", "fixture: ApplicationSet introuvable", errors.New("not found")
		case tool == "curl" && strings.Contains(call, "/demo-app/branch_protections/main"):
			return familyOutput("{\"enable_push\":false,\"enable_status_check\":true,\"status_check_contexts\":[\"mca/validated\"],\"block_on_outdated_branch\":true}\n200")
		case tool == "curl" && strings.Contains(call, "/infra-gitops/branch_protections/main"):
			return familyOutput("{\"enable_push\":false,\"enable_merge_whitelist\":true,\"merge_whitelist_usernames\":[\"ci-admin\"],\"enable_status_check\":true,\"status_check_contexts\":[\"ci/woodpecker/pr/infra-check\"],\"required_approvals\":0,\"apply_to_admins\":true}\n200")
		}
		return f.run(tool, args...)
	}
	_, report := f.verify()
	at := -1
	for _, milestone := range []string{"verify-config", "verify-disques", "verify-registre", "verify-isolation", "verify-ia", "verify-internet", "fin"} {
		pos := strings.Index(report, "::jalon:: "+milestone+" ")
		if pos <= at {
			t.Errorf("H102 : jalon %s absent ou désordonné", milestone)
		}
		if pos >= 0 {
			at = pos
		}
	}
	if strings.Contains(report, "ApplicationSets previews/production") || !strings.Contains(report, "fixture: ApplicationSet introuvable") {
		t.Error("H103 : une ressource absente doit laisser le diagnostic kubectl sans statut")
	}
	for _, want := range []string{"poussée directe interdite, statut ci/woodpecker/pr/infra-check requis, fusion réservée à ci-admin, administrateurs compris", "protection de main de demo-app conforme (push direct interdit, statut mca/validated requis, branche à jour requise)"} {
		if !strings.Contains(report, want) {
			t.Errorf("H104-H106 : constat absent : %s", want)
		}
	}
}

func TestVerifyRequiresExplicitBranchProtectionValues(t *testing.T) {
	for _, tc := range []struct{ repo, body string }{
		{"infra-gitops", `{"enable_push":false,"enable_merge_whitelist":true,"merge_whitelist_usernames":["ci-admin"],"enable_status_check":true,"status_check_contexts":["ci/woodpecker/pr/infra-check"],"apply_to_admins":true}`},
		{"infra-gitops", `{"enable_merge_whitelist":true,"merge_whitelist_usernames":["ci-admin"],"enable_status_check":true,"status_check_contexts":["ci/woodpecker/pr/infra-check"],"required_approvals":0,"apply_to_admins":true}`},
		{"demo-app", `{"enable_push":null,"enable_status_check":true,"status_check_contexts":["mca/validated"],"block_on_outdated_branch":true}`},
	} {
		f := newVerifyFamilyFixture(t)
		s := &StatusSummary{}
		r := &fakeOpsRunner{fn: func(string, ...string) (string, string, error) { return familyOutput(tc.body + "\n200") }}
		if tc.repo == "infra-gitops" {
			verifyInfraBranchProtection(t.Context(), f.cfg, r, s)
		} else {
			verifyProjectBranchProtection(t.Context(), f.cfg, r, Project{Name: tc.repo, Repo: "ci-admin/" + tc.repo}, s)
		}
		if len(s.Failed) != 1 || len(s.Tested) != 0 {
			t.Errorf("%s accepté avec une condition absente : %s", tc.repo, tc.body)
		}
	}
}
