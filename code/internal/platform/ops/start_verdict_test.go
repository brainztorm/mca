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
	t.Parallel()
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
			t.Parallel()
			f := newPlatformFixture(t, true)
			root := f.root
			f.tools["curl"] = commandOutput("200")
			f.tools["kubectl"] = func(call Command) error {
				args := strings.Join(call.Args, " ")
				switch {
				case strings.Contains(args, "get nodes --no-headers"):
					return commandOutput("test-node Ready")(call)
				case strings.Contains(args, "InternalIP"):
					return commandOutput("192.0.2.8")(call)
				case strings.Contains(args, "get svc traefik"), strings.Contains(args, "get service traefik"):
					return commandOutput(tc.gateway)(call)
				case strings.Contains(args, "/healthz"):
					return commandOutput(`{"paused":false}`)(call)
				}
				return nil
			}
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
			if rc := f.goNoGoCheck(drv, cfg, "production", nil, &out, &out); rc != 1 || !strings.Contains(out.String(), tc.want) {
				t.Fatalf("want NO-GO mentioning %q, got rc=%d and stdout=%s", tc.want, rc, out.String())
			}
		})
	}
}

func TestC119_StartWithStalePublicHostsUsesStdinTTY(t *testing.T) {
	t.Parallel()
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
