package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brainztorm/mca/code/internal/platform/drivers"
	"github.com/creack/pty"
)

func TestC119_StartVerdictRequiresReadinessAndHostsProof(t *testing.T) {
	for _, tc := range []struct {
		name, gateway, hosts, want string
		missingHosts               bool
		linuxK3s                   bool
	}{
		{name: "gateway absent", want: "passerelle"},
		{name: "only a Linux node IP is available", want: "passerelle", linuxK3s: true},
		{name: "private hosts unreadable", gateway: "192.0.2.1", want: "/etc/hosts en retard", missingHosts: true},
		{name: "private hosts out of date", gateway: "192.0.2.1", hosts: "192.0.2.2 forgejo.mca.local\n", want: "/etc/hosts en retard"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			stubBin := filepath.Join(root, "bin")
			if err := os.Mkdir(stubBin, 0o700); err != nil {
				t.Fatal(err)
			}
			commands := map[string]string{
				"curl": "printf '200\\n'",
				"kubectl": `case "$*" in
  *'get nodes --no-headers'*) printf 'test-node Ready\n' ;;
  *'InternalIP'*) printf '192.0.2.8' ;;
  *'get svc traefik'*|*'get service traefik'*) printf '%s' "$MCA_TEST_GATEWAY" ;;
  *'/healthz'*) printf '{"paused":false}' ;;
esac`,
			}
			for bin, cmd := range commands {
				if err := os.WriteFile(filepath.Join(stubBin, bin), []byte("#!/bin/sh\n"+cmd+"\n"), 0o700); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("PATH", stubBin)
			t.Setenv("MCA_TEST_GATEWAY", tc.gateway)
			if err := os.Mkdir(filepath.Join(root, ".local"), 0o700); err != nil {
				t.Fatal(err)
			}
			hostsPath := filepath.Join(root, ".local", "hosts")
			if !tc.missingHosts {
				if err := os.WriteFile(hostsPath, []byte(tc.hosts), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cfg := &FolderConfig{PlatformDir: root, KubeContext: "fake-context", HostsFile: hostsPath}
			var drv drivers.Driver = drivers.NewMacKiacDriver(drivers.Options{KubeContext: cfg.KubeContext})
			if tc.linuxK3s {
				drv = drivers.NewLinuxK3sDriver(drivers.Options{KubeContext: cfg.KubeContext})
			}
			var out bytes.Buffer
			if rc := goNoGoCheck(drv, cfg, "production", nil, &out, &out); rc != 1 || !strings.Contains(out.String(), tc.want) {
				t.Fatalf("want NO-GO mentioning %q, got rc=%d and stdout=%s", tc.want, rc, out.String())
			}
		})
	}
}

func TestC119_StartWithStalePublicHostsUsesStdinTTY(t *testing.T) {
	hosts := filepath.Join(t.TempDir(), "hosts")
	if err := os.WriteFile(hosts, []byte("192.0.2.2 forgejo.mca.local\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ptmx, tty, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ptmx.Close() }()
	defer func() { _ = tty.Close() }()
	var out bytes.Buffer
	if msg := checkStartHosts(hosts, false, "192.0.2.1", tty, &out); !strings.Contains(msg, "/etc/hosts en retard") || out.Len() != 0 {
		t.Fatalf("stale public hosts must block with a TTY: message=%q, stdout=%q", msg, out.String())
	}
	if msg := checkStartHosts(hosts, false, "192.0.2.1", strings.NewReader(""), &out); msg != "" || !strings.Contains(out.String(), "le démarrage sans terminal continue") {
		t.Fatalf("stale public hosts must warn without a TTY: message=%q, stdout=%q", msg, out.String())
	}
}
