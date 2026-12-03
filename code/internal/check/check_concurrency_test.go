package check

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func TestCheckHonorsMachineLock(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "check.lock")
	t.Setenv(LockEnvVar, path)
	t.Setenv(LockWaitEnvVar, "0")
	lock, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Close() }()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	called := false
	opts := CheckAllOptions{Root: root, CustomUnits: []CheckUnit{{Name: "unit", Run: func(string) (string, error) { called = true; return "", nil }}}}
	var output bytes.Buffer
	if rc := RunCheckAll(opts, &output, &output); rc != 1 || called || !strings.Contains(output.String(), "verrou") {
		t.Errorf("un second contrôle a pu exécuter son unité sous le verrou : rc=%d called=%v out=%q", rc, called, output.String())
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_UN); err != nil {
		t.Fatal(err)
	}
	if rc := RunCheckAll(opts, io.Discard, io.Discard); rc != 0 || !called {
		t.Fatal("contrôle non repris après libération")
	}
}

func TestCheckLockHonorsSignalContextCancellation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "check.lock")
	t.Setenv(LockEnvVar, path)
	t.Setenv(LockWaitEnvVar, "30")

	holder, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = holder.Close() }()
	if err := syscall.Flock(int(holder.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()

	var stderr bytes.Buffer
	start := time.Now()
	lock, err := AcquireCheckLock(ctx, &stderr)
	elapsed := time.Since(start)
	if lock != nil {
		_ = lock.Close()
		t.Fatal("verrou obtenu alors qu'il était déjà détenu")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("attendu context.DeadlineExceeded, obtenu : %v", err)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("annulation du verrou trop lente : %v", elapsed)
	}
	if !strings.Contains(stderr.String(), "mca-check") {
		t.Fatalf("message d'attente mca-check attendu, obtenu : %q", stderr.String())
	}
}

func TestCheckReadsProcessLimit(t *testing.T) {
	t.Setenv(LockEnvVar, filepath.Join(t.TempDir(), "check.lock"))
	t.Setenv("MCA_CHECK_PROCESSES", "1")
	var running, peak atomic.Int32
	run := func(string) (string, error) {
		n := running.Add(1)
		defer running.Add(-1)
		if n > 1 {
			peak.Store(n)
		}
		time.Sleep(100 * time.Millisecond)
		return "", nil
	}
	units := []CheckUnit{{Name: "one", Run: run}, {Name: "two", Run: run}}
	if rc := RunCheckAll(CheckAllOptions{Root: t.TempDir(), CustomUnits: units}, io.Discard, io.Discard); rc != 0 {
		t.Fatal(rc)
	}
	if peak.Load() > 1 {
		t.Errorf("MCA_CHECK_PROCESSES=1 a admis %d processus", peak.Load())
	}
}
