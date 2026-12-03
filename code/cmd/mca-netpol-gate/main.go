// Commande mca-netpol-gate : garde réseau pré-worker vérifiant le blocage TCP vers l'API Kubernetes (C-069).
package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	defaultPort        = "443"
	defaultTimeoutSec  = 90.0
	defaultIntervalSec = 2.0
	defaultDialTimeout = 1500 * time.Millisecond
)

func parsePositiveSeconds(raw string, fallback float64, name string) (time.Duration, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Duration(fallback * float64(time.Second)), nil
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || v <= 0 {
		return 0, fmt.Errorf("%s invalide : %q", name, raw)
	}
	return time.Duration(v * float64(time.Second)), nil
}

func run(ctx context.Context, getenv func(string) string, stdout, stderr io.Writer) int {
	host := strings.TrimSpace(getenv("KUBERNETES_SERVICE_HOST"))
	if host == "" {
		_, _ = fmt.Fprintln(stderr, "netpol-gate : KUBERNETES_SERVICE_HOST manquant")
		return 1
	}
	port := strings.TrimSpace(getenv("KUBERNETES_SERVICE_PORT"))
	if port == "" {
		port = defaultPort
	}
	if p, err := strconv.Atoi(port); err != nil || p < 1 || p > 65535 {
		_, _ = fmt.Fprintf(stderr, "netpol-gate : KUBERNETES_SERVICE_PORT invalide : %q\n", port)
		return 1
	}

	timeout, err := parsePositiveSeconds(getenv("NETPOL_GATE_TIMEOUT_SECONDS"), defaultTimeoutSec, "NETPOL_GATE_TIMEOUT_SECONDS")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "netpol-gate : %v\n", err)
		return 1
	}
	interval, err := parsePositiveSeconds(getenv("NETPOL_GATE_INTERVAL_SECONDS"), defaultIntervalSec, "NETPOL_GATE_INTERVAL_SECONDS")
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "netpol-gate : %v\n", err)
		return 1
	}

	dialTimeout := defaultDialTimeout
	if rawDial := strings.TrimSpace(getenv("NETPOL_GATE_DIAL_TIMEOUT_SECONDS")); rawDial != "" {
		d, err := parsePositiveSeconds(rawDial, 1.5, "NETPOL_GATE_DIAL_TIMEOUT_SECONDS")
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "netpol-gate : %v\n", err)
			return 1
		}
		dialTimeout = d
	}

	addr := net.JoinHostPort(host, port)
	deadline := time.Now().Add(timeout)

	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			break
		}
		attemptTimeout := dialTimeout
		if remaining < attemptTimeout {
			attemptTimeout = remaining
		}
		dialer := net.Dialer{Timeout: attemptTimeout}
		conn, err := dialer.DialContext(ctx, "tcp", addr)
		if err != nil {
			if ctx.Err() != nil {
				_, _ = fmt.Fprintf(stderr, "netpol-gate : interrompu (%v)\n", ctx.Err())
				return 1
			}
			_, _ = fmt.Fprintf(stdout, "netpol-gate : isolation réseau active (%s injoignable : %v)\n", addr, err)
			return 0
		}
		_ = conn.Close()

		wait := interval
		remaining = time.Until(deadline)
		if remaining <= 0 {
			break
		}
		if remaining < wait {
			wait = remaining
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			_, _ = fmt.Fprintf(stderr, "netpol-gate : interrompu (%v)\n", ctx.Err())
			return 1
		case <-timer.C:
		}
	}

	_, _ = fmt.Fprintf(stderr, "isolation réseau inactive : API Kubernetes joignable (%s)\n", addr)
	return 1
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Getenv, os.Stdout, os.Stderr))
}
