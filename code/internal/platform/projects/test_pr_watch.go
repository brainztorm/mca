package projects

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/brainztorm/mca/code/internal/store"
)

type testPRProgress struct {
	State     string `json:"state"`
	HeadSHA   string `json:"head_sha,omitempty"`
	Pipeline  int64  `json:"pipeline,omitempty"`
	Digest    string `json:"digest,omitempty"`
	CoveredBy int64  `json:"covered_by,omitempty"`
}

type testPRExitStatus int

func (s testPRExitStatus) Error() string { return fmt.Sprintf("test-pr: exit %d", s) }

func (p testPRProgress) terminal() bool {
	switch p.State {
	case "promoted", "superseded", "rolled-back", "escalated", "closed", "timeout":
		return true
	default:
		return false
	}
}

func observeTestPR(task *store.Task, head string, closed, merged bool) testPRProgress {
	p := testPRProgress{State: "pending", HeadSHA: head}
	if closed && !merged {
		p.State = "closed"
		return p
	}
	if merged {
		p.State = "merged"
	}
	if task == nil || task.HeadSHA != nil && *task.HeadSHA != head {
		return p
	}
	if task.Pipeline != nil {
		p.Pipeline = *task.Pipeline
	}
	if !merged {
		p.State = string(task.State)
		return p
	}
	if task.State == store.TaskStateEscalated {
		p.State = "escalated"
	}
	if task.Promotion == nil {
		return p
	}
	switch task.Promotion.State {
	case store.PromotionStateCovered:
		p.State = "superseded"
		if task.Promotion.By != nil {
			p.CoveredBy = *task.Promotion.By
		}
	case store.PromotionStateDone:
		if task.State == store.TaskStatePromoted && task.Promotion.Digest != "" {
			p.State, p.Digest = "promoted", task.Promotion.Digest
		}
	case store.PromotionStateRolledBack:
		p.State = "rolled-back"
	case store.PromotionStateNone, store.PromotionStateCommitting, store.PromotionStateWaiting, store.PromotionStateRollingBack:
		// The production outcome is still pending.
	}
	return p
}

func (d *Deps) watchTestPR(result TestPRResult, creds ForgeCredentials, timeout time.Duration, asJSON bool, stdout io.Writer) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	write := func(progress testPRProgress) error {
		if asJSON {
			return json.NewEncoder(stdout).Encode(struct {
				TestPRResult
				testPRProgress
			}{result, progress})
		}
		label := progress.State
		if progress.State == "merged" {
			label = "fusionnée, promotion en cours"
		}
		_, err := fmt.Fprintf(stdout, "#%d %s — %s (SHA %s, pipeline %d)", result.PR, result.URL, label, progress.HeadSHA, progress.Pipeline)
		if err != nil {
			return err
		}
		if progress.Digest != "" {
			_, err = fmt.Fprintf(stdout, " — %s", progress.Digest)
		}
		if progress.CoveredBy != 0 && err == nil {
			_, err = fmt.Fprintf(stdout, " — PR #%d", progress.CoveredBy)
		}
		if err == nil {
			_, err = fmt.Fprintln(stdout)
		}
		return err
	}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	var last testPRProgress
	for {
		status, raw, err := d.forgejoBasicJSONContext(ctx, creds.ForgejoBaseURL, creds.AdminUser, creds.AdminPass,
			http.MethodGet, fmt.Sprintf("/api/v1/repos/%s/pulls/%d", result.Repo, result.PR), nil)
		var pr struct {
			State  string
			Merged bool
			Head   struct{ SHA string }
		}
		if err == nil && status == http.StatusOK && json.Unmarshal(raw, &pr) == nil {
			var state struct {
				Tasks map[string]*store.Task `json:"tasks"`
			}
			if pr.State != "closed" || pr.Merged {
				controller, err := d.controllerStateContext(ctx)
				if err == nil && json.Unmarshal(controller, &state) != nil {
					state.Tasks = nil
				}
			}
			progress := observeTestPR(state.Tasks[store.TaskKey(result.Repo, int64(result.PR))], pr.Head.SHA, pr.State == "closed", pr.Merged)
			if progress != last {
				if err := write(progress); err != nil {
					return err
				}
				last = progress
			}
			if progress.terminal() {
				switch progress.State {
				case "promoted", "superseded":
					return nil
				default:
					return testPRExitStatus(1)
				}
			}
		}
		select {
		case <-ctx.Done():
			last.State = "timeout"
			if err := write(last); err != nil {
				return err
			}
			return testPRExitStatus(124)
		case <-ticker.C:
		}
	}
}
