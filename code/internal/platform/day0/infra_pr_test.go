package day0

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

func TestInfraPRWaitsForExactHeadCheckBeforeMerge(t *testing.T) {
	const head = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	cfg := &Config{AdminUser: "ci-admin", ForgejoHost: "forgejo.example.test", InfraCheckContext: "ci/woodpecker/pr/infra-check",
		Env: map[string]string{"PLATEFORME_PAS_SECONDES": "0"}}
	polls := 0
	merged := false
	r := &fakeOpsRunner{fn: func(tool string, args ...string) (string, string, error) {
		call := strings.Join(args, " ")
		switch {
		case tool == "curl" && strings.Contains(call, "/repos/ci-admin/infra-gitops/pulls/4/merge"):
			if polls != 2 || !strings.Contains(call, `"head_commit_id":"`+head+`"`) {
				t.Fatalf("merge before the expected status: %s (%d polls)", call, polls)
			}
			merged = true
			return "\n204", "", nil
		case tool == "curl" && strings.Contains(call, "/repos/ci-admin/infra-gitops/commits/"+head+"/statuses"):
			polls++
			state := "pending"
			if polls == 2 {
				state = "success"
			}
			return fmt.Sprintf(`[{"context":"other","status":"success"},{"context":%q,"status":%q}]`, cfg.InfraCheckContext, state) + "\n200", "", nil
		}
		return "", "", nil
	}}
	if err := mergeCheckedInfraPR(context.Background(), cfg, r, 4, head); err != nil || !merged {
		t.Fatalf("merged=%t, err=%v", merged, err)
	}
}

func TestReloadRoleEditsOnlyItsPublishedImage(t *testing.T) {
	const source = "# Keep this comment\nimages:\n  controller: old\n  ciTools: unchanged\nsettings:\n  userSetting: keep\n"
	want := strings.Replace(source, "controller: old", "controller: new", 1)
	got, err := updatePublishedImage([]byte(source), "controller", "new")
	if err != nil || string(got) != want {
		t.Fatalf("updated values: %q, err=%v", got, err)
	}
	for _, role := range []string{"controller", "ci-tools", "repair-node", "ui-runner", "renovate", "restore"} {
		if _, err := ParseArgs([]string{"--reload", role}); err != nil {
			t.Errorf("%s refused: %v", role, err)
		}
	}
	if _, err := ParseArgs([]string{"--reload", "quality-tools"}); err == nil {
		t.Fatal("quality-tools is not a reload role")
	}
}

func TestRevertInfraPROpensAnotherCheckedBranch(t *testing.T) {
	const original = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	const revert = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	cfg := &Config{AdminUser: "ci-admin", ForgejoHost: "forgejo.example.test", TraefikLBIP: "192.0.2.1"}
	var steps []string
	runner := &fakeOpsRunner{fn: func(tool string, args ...string) (string, string, error) {
		call := strings.Join(args, " ")
		switch {
		case tool == "git" && strings.Contains(call, "revert --no-edit "+original):
			steps = append(steps, "revert")
		case tool == "git" && strings.Contains(call, "rev-parse HEAD"):
			return revert, "", nil
		case tool == "git" && strings.Contains(call, "push origin HEAD:refs/heads/"):
			steps = append(steps, "push")
		case tool == "curl" && strings.Contains(call, "/pulls/8/merge"):
			steps = append(steps, "merge")
			return "\n204", "", nil
		case tool == "curl" && strings.Contains(call, "/infra-gitops/pulls"):
			steps = append(steps, "open")
			return `{"number":8,"head":{"sha":"` + revert + `"}}` + "\n201", "", nil
		case tool == "curl" && strings.Contains(call, "/commits/"+revert+"/statuses"):
			steps = append(steps, "check")
			return `[{"context":"ci/woodpecker/pr/infra-check","status":"success"}]` + "\n200", "", nil
		}
		return "", "", nil
	}}
	pr, err := RevertInfraPR(context.Background(), cfg, runner, original)
	if err != nil || pr != 8 || strings.Join(steps, ",") != "revert,push,open,check,merge" {
		t.Fatalf("PR=%d, steps=%v, err=%v", pr, steps, err)
	}
}
