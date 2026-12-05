package projects

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/brainztorm/mca/code/internal/store"
)

func TestWatchPRFollowsRepairThenRollback(t *testing.T) {
	old, repaired := "initial", "repaired"
	first, retry := int64(7), int64(8)
	task := &store.Task{HeadSHA: &old, Pipeline: &first, State: store.TaskStateEscalated}
	if event := observeTestPR(task, repaired, false, false); event.State == "escalated" {
		t.Fatalf("previous SHA caused terminal escalation: %+v", event)
	}
	task.HeadSHA, task.Pipeline, task.State = &repaired, &retry, store.TaskStateMerged
	event := observeTestPR(task, repaired, true, true)
	if event.State != "merged" || event.Pipeline != retry || event.HeadSHA != repaired || event.terminal() {
		t.Fatalf("merge event: %+v", event)
	}
	task.Promotion = &store.Promotion{State: store.PromotionStateRolledBack}
	if event := observeTestPR(task, repaired, true, true); event.State != "rolled-back" || !event.terminal() {
		t.Fatalf("rollback event: %+v", event)
	}
}

func TestWatchPRDistinguishesCoveredFromExactPromotion(t *testing.T) {
	first := &store.Task{State: store.TaskStateMerged}
	second := &store.Task{State: store.TaskStatePromoted, Promotion: &store.Promotion{
		State: store.PromotionStateDone, Digest: "sha256:second",
	}}
	if event := observeTestPR(first, "", true, true); event.terminal() {
		t.Fatalf("first PR is still awaiting promotion: %+v", event)
	}
	if event := observeTestPR(second, "", true, true); event.State != "promoted" || event.Digest != "sha256:second" {
		t.Fatalf("exact promotion: %+v", event)
	}
	newer := int64(2)
	first.State = store.TaskStatePromoted
	first.Promotion = &store.Promotion{State: store.PromotionStateCovered, By: &newer}
	if event := observeTestPR(first, "", true, true); event.State != "superseded" || event.Digest != "" || event.CoveredBy != newer {
		t.Fatalf("covered promotion: %+v", event)
	}
}

type watchRoundTripFunc func(*http.Request) (*http.Response, error)

func (fn watchRoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func TestWatchPRReportsMergeAndRollbackInBothFormats(t *testing.T) {
	for _, jsonOutput := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			poll := 0
			const repo = "ci-admin/demo-app"
			result := TestPRResult{PR: 1, Repo: repo, URL: "http://forge.example.test/" + repo + "/pulls/1"}
			d := Deps{
				Config: Config{ControllerBaseURL: "http://controller.example.test"},
				HTTPClient: &http.Client{Transport: watchRoundTripFunc(func(req *http.Request) (*http.Response, error) {
					var raw string
					switch req.URL.Path {
					case "/api/v1/repos/" + repo + "/pulls/1":
						poll++
						if poll == 1 {
							raw = `{"state":"open","head":{"sha":"initial"}}`
						} else {
							raw = `{"state":"closed","merged":true,"head":{"sha":"repaired"}}`
						}
					case "/api/state":
						switch poll {
						case 1:
							raw = `{"tasks":{"ci-admin/demo-app#1":{"state":"fixing","head_sha":"initial","pipeline":1}}}`
						case 2:
							raw = `{"tasks":{"ci-admin/demo-app#1":{"state":"merged","head_sha":"repaired","pipeline":2}}}`
						default:
							raw = `{"tasks":{"ci-admin/demo-app#1":{"state":"rolled-back","head_sha":"repaired","pipeline":2,"promotion":{"state":"rolled-back"}}}}`
						}
					default:
						t.Fatalf("unexpected request: %s", req.URL.Path)
					}
					return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(raw))}, nil
				})},
			}
			var output bytes.Buffer
			if err := d.watchTestPR(result, ForgeCredentials{ForgejoBaseURL: "http://forge.example.test"}, time.Minute, jsonOutput, &output); !errors.Is(err, testPRExitStatus(1)) {
				t.Fatalf("exit: %v, output: %s", err, &output)
			}
			if !jsonOutput {
				if !strings.Contains(output.String(), "fusionnée, promotion en cours (SHA repaired, pipeline 2)") || !strings.Contains(output.String(), "rolled-back") {
					t.Fatalf("text report: %s", &output)
				}
				return
			}
			decoder := json.NewDecoder(&output)
			for index, want := range []string{"fixing", "merged", "rolled-back"} {
				var event testPRProgress
				if err := decoder.Decode(&event); err != nil || event.State != want || event.Pipeline != int64(min(index+1, 2)) {
					t.Fatalf("event=%+v err=%v, expected %s", event, err, want)
				}
			}
		})
	}
}
