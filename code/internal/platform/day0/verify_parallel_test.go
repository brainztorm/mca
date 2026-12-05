package day0

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

type verifyBarrierRunner struct {
	started chan string
}

func (r verifyBarrierRunner) Run(ctx context.Context, name string, args ...string) (string, string, error) {
	command := strings.Join(args, " ")
	var probe string
	switch {
	case strings.Contains(command, "get service traefik"):
		probe = "registry"
	case strings.Contains(command, "delete job mca-netpol-test"):
		probe = "isolation"
	case strings.Contains(command, "delete job mca-llm-preflight"):
		probe = "llm"
	}
	if probe != "" {
		select {
		case r.started <- probe:
			<-ctx.Done()
		case <-ctx.Done():
		}
	}
	return "", "", errors.New("simulated probe failure")
}

func (r verifyBarrierRunner) RunStdin(ctx context.Context, _ io.Reader, name string, args ...string) (string, string, error) {
	return r.Run(ctx, name, args...)
}

func TestVerifyProbesStartConcurrentlyAndReportInOrder(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	runner := verifyBarrierRunner{started: make(chan string)}
	cfg := &Config{JalonsEnabled: true}
	var stdout, stderr bytes.Buffer
	summary := &StatusSummary{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		verifyKubernetesProbes(ctx, cfg, runner, summary, &stdout, &stderr)
	}()
	// Keep the first probe blocked until all three have reached Kubernetes.
	started := make(map[string]bool)
	for len(started) < 3 {
		select {
		case probe := <-runner.started:
			started[probe] = true
		case <-ctx.Done():
			<-done
			t.Fatalf("probes started: %v", started)
		}
	}
	cancel()
	<-done
	if summary.ExitCode() != 1 || len(summary.Failed) != 3 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	output := stdout.String()
	last := -1
	for _, milestone := range []string{"verify-registre", "verify-isolation", "verify-ia"} {
		prefix := "::jalon:: " + milestone + " ["
		pos := strings.Index(output, prefix)
		if pos <= last {
			t.Fatalf("missing or misplaced milestone %s in %q", milestone, output)
		}
		start := pos + len(prefix)
		end := strings.IndexByte(output[start:], ']')
		if end < 0 {
			t.Fatalf("missing timestamp in %q", output[start:])
		}
		if _, err := time.Parse(time.RFC3339Nano, output[start:start+end]); err != nil {
			t.Fatal(err)
		}
		last = pos
	}
}
