package main

import (
	"bytes"
	"context"
	"net"
	"strings"
	"testing"
	"time"
)

func envMap(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestNetpolGatePortClosedSucceedsImmediately(t *testing.T) {
	// Réserve un port libre puis le ferme immédiatement pour garantir un refus TCP.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	host, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatalf("split host port: %v", err)
	}
	_ = ln.Close()

	var stdout, stderr bytes.Buffer
	start := time.Now()
	rc := run(context.Background(), envMap(map[string]string{
		"KUBERNETES_SERVICE_HOST":      host,
		"KUBERNETES_SERVICE_PORT":      port,
		"NETPOL_GATE_TIMEOUT_SECONDS":  "5",
		"NETPOL_GATE_INTERVAL_SECONDS": "0.1",
	}), &stdout, &stderr)
	elapsed := time.Since(start)

	if rc != 0 {
		t.Fatalf("expected exit 0, got %d (stderr=%q)", rc, stderr.String())
	}
	if elapsed > 2*time.Second {
		t.Fatalf("expected immediate exit, took %v", elapsed)
	}
	if !strings.Contains(stdout.String(), "isolation réseau active") {
		t.Fatalf("expected diagnostic on stdout, got %q", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}

func TestNetpolGatePortReachableTimesOutWithExit1(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() { _ = ln.Close() }()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()

	host, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatalf("split host port: %v", err)
	}

	var stdout, stderr bytes.Buffer
	start := time.Now()
	rc := run(context.Background(), envMap(map[string]string{
		"KUBERNETES_SERVICE_HOST":      host,
		"KUBERNETES_SERVICE_PORT":      port,
		"NETPOL_GATE_TIMEOUT_SECONDS":  "0.25",
		"NETPOL_GATE_INTERVAL_SECONDS": "0.05",
	}), &stdout, &stderr)
	elapsed := time.Since(start)

	if rc != 1 {
		t.Fatalf("expected exit 1, got %d (stdout=%q stderr=%q)", rc, stdout.String(), stderr.String())
	}
	if elapsed < 200*time.Millisecond {
		t.Fatalf("expected wait until timeout, took %v", elapsed)
	}
	if !strings.Contains(stderr.String(), "isolation réseau inactive : API Kubernetes joignable") {
		t.Fatalf("expected clear diagnostic on stderr, got %q", stderr.String())
	}
}

func TestNetpolGateBecomesBlockedDuringWait(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()
	go func() {
		time.Sleep(120 * time.Millisecond)
		_ = ln.Close()
	}()

	host, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatalf("split host port: %v", err)
	}

	var stdout, stderr bytes.Buffer
	rc := run(context.Background(), envMap(map[string]string{
		"KUBERNETES_SERVICE_HOST":      host,
		"KUBERNETES_SERVICE_PORT":      port,
		"NETPOL_GATE_TIMEOUT_SECONDS":  "2",
		"NETPOL_GATE_INTERVAL_SECONDS": "0.04",
	}), &stdout, &stderr)

	if rc != 0 {
		t.Fatalf("expected exit 0 after port closed, got %d (stderr=%q)", rc, stderr.String())
	}
}

func TestNetpolGateMissingHost(t *testing.T) {
	var stdout, stderr bytes.Buffer
	rc := run(context.Background(), envMap(map[string]string{}), &stdout, &stderr)
	if rc != 1 {
		t.Fatalf("expected exit 1, got %d", rc)
	}
	if !strings.Contains(stderr.String(), "KUBERNETES_SERVICE_HOST") {
		t.Fatalf("expected host error on stderr, got %q", stderr.String())
	}
}
