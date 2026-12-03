package day0

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestC112_RegistryPullRequiresGatewayAndToken(t *testing.T) {
	for _, platform := range []PlatformProfile{PlatformMacOSKiac, PlatformLinuxK3s} {
		for _, missing := range []string{"ClusterIP", "token"} {
			t.Run(string(platform)+" missing "+missing, func(t *testing.T) {
				cfg := &Config{Platform: platform, TraefikLBIP: "192.0.2.1", Env: map[string]string{"PLATEFORME_PAS_SECONDES": "0"}}
				r := newFakeInstallRunner()
				r.onKubectl = func(args []string, _ string) (string, string, error) {
					switch joined := strings.Join(args, " "); {
					case strings.Contains(joined, ".spec.clusterIP") && missing != "ClusterIP":
						return "10.96.0.1", "", nil
					case strings.Contains(joined, "get secret mca-registry-token") && missing != "token":
						return "ZmFrZS10b2tlbg==", "", nil
					case strings.Contains(joined, "get nodes"):
						return "test-node-1 test-node-2", "", nil
					case strings.Contains(joined, "get pod mca-pulltest-"):
						return `{"status":{"phase":"Succeeded"}}`, "", nil
					default:
						return "", "", nil
					}
				}
				okCount, _, err := testRegistryPull(context.Background(), cfg, r, io.Discard, io.Discard)
				if err == nil || okCount != 0 || !strings.Contains(err.Error(), missing) {
					t.Errorf("reported %d successful pulls with no %s, err=%v", okCount, missing, err)
				}
				for _, call := range r.calls {
					if strings.Contains(call.Stdin, "name: mca-pulltest-") {
						t.Fatal("created a registry test pod without enough information to test the Forgejo registry")
					}
				}
			})
		}
	}
}

func TestC112_RegistryPullAlwaysUsesImagePushedToForgejo(t *testing.T) {
	for _, platform := range []PlatformProfile{PlatformMacOSKiac, PlatformLinuxK3s} {
		t.Run(string(platform), func(t *testing.T) {
			cfg := &Config{Platform: platform, ForgejoHost: "forgejo.test", AdminUser: "test-admin", TraefikLBIP: "192.0.2.1"}
			r := newFakeInstallRunner()
			r.onKubectl = func(args []string, _ string) (string, string, error) {
				switch joined := strings.Join(args, " "); {
				case strings.Contains(joined, ".spec.clusterIP"):
					return "10.96.0.1", "", nil
				case strings.Contains(joined, "get secret mca-registry-token"):
					return "ZmFrZS10b2tlbg==", "", nil
				case strings.Contains(joined, "get nodes"):
					return "test-node-1 test-node-2", "", nil
				case strings.Contains(joined, "get pod mca-pulltest-"):
					return `{"status":{"phase":"Succeeded"}}`, "", nil
				default:
					return "", "", nil
				}
			}
			okCount, total, err := testRegistryPull(context.Background(), cfg, r, io.Discard, io.Discard)
			if err != nil || okCount != 2 || total != 2 {
				t.Fatalf("want two pulls from Forgejo, got ok=%d/%d err=%v", okCount, total, err)
			}
			wantPush := "container"
			if platform == PlatformLinuxK3s {
				wantPush = "k3s"
			}
			pushes, pods := 0, 0
			for _, call := range r.calls {
				if call.Name == wantPush && strings.Contains(strings.Join(call.Args, " "), "images push") {
					pushes++
				}
				if strings.Contains(call.Stdin, "name: mca-pulltest-") {
					pods++
					if pushes != 1 || !strings.Contains(call.Stdin, "image: forgejo.test/test-admin/mca-pulltest:") ||
						!strings.Contains(call.Stdin, "imagePullPolicy: Always") {
						t.Fatalf("pod verification did not use the image pushed to Forgejo: %s", call.Stdin)
					}
				}
			}
			if pushes != 1 || pods != 2 {
				t.Fatalf("got pushes=%d via %s, pods=%d; want one push and one pod per node", pushes, wantPush, pods)
			}
		})
	}
}

func TestC112_NodeRegistryRequiresReadyDaemonsAndValidPodResults(t *testing.T) {
	for _, tc := range []struct {
		name, command, output string
		fails                 bool
	}{
		{name: "registry rollout fails", command: "rollout status daemonset/mca-node-registry", fails: true},
		{name: "pod list unreadable", command: "get pods -l app=mca-node-registry", fails: true},
		{name: "pod list empty", command: "get pods -l app=mca-node-registry", output: "\n"},
		{name: "pod result invalid", command: "logs pod/registry-test", output: "MCA_RESULT=not-unchanged"},
		{name: "hosts rollout fails", command: "rollout status daemonset/mca-node-hosts", fails: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &Config{Platform: PlatformMacOSKiac, TraefikLBIP: "192.0.2.1", Env: map[string]string{"PLATEFORME_PAS_SECONDES": "0"}}
			r := newFakeInstallRunner()
			r.onKubectl = func(args []string, _ string) (string, string, error) {
				cmd := strings.Join(args, " ")
				switch {
				case strings.Contains(cmd, tc.command):
					if tc.fails {
						return "", "fake failure", errors.New("fake failure")
					}
					return tc.output, "", nil
				case strings.Contains(cmd, "get pods -l app=mca-node-registry"):
					return "pod/registry-test", "", nil
				case strings.Contains(cmd, "logs pod/registry-test"):
					return "MCA_RESULT=unchanged", "", nil
				default:
					return "", "", nil
				}
			}
			var out bytes.Buffer
			if _, err := setupNodeRegistry(context.Background(), cfg, r, "10.96.0.1", &out); err == nil || strings.Contains(out.String(), "Configuration du registre sur les nœuds appliquée") {
				t.Fatalf("expected installation failure, got err=%v, stdout=%s", err, out.String())
			}
		})
	}
}

func TestC112_GatewayRequiresTraefikRolloutAndClusterIP(t *testing.T) {
	for _, missing := range []string{"rollout", "ClusterIP"} {
		t.Run(missing, func(t *testing.T) {
			cfg := &Config{Platform: PlatformMacOSKiac, TraefikLBIP: "192.0.2.1"}
			r := newFakeInstallRunner()
			r.onKubectl = func(args []string, _ string) (string, string, error) {
				switch joined := strings.Join(args, " "); {
				case strings.Contains(joined, "rollout status deployment/traefik") && missing == "rollout":
					return "", "fake rollout failed", fmt.Errorf("not ready")
				case strings.Contains(joined, ".spec.clusterIP") && missing != "ClusterIP":
					return "10.96.0.1", "", nil
				default:
					return "", "", nil
				}
			}
			if _, _, err := setupGatewayDNS(context.Background(), cfg, r, io.Discard); err == nil {
				t.Fatalf("gateway reported ready without %s", missing)
			}
		})
	}
}
