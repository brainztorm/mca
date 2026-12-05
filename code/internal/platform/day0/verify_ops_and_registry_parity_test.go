package day0

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
)

type verifyOpsRegRunner struct {
	mu     sync.Mutex
	fn     func(name string, args []string, stdin string) (string, string, error)
	calls  []string
	stdins []string
}

func (r *verifyOpsRegRunner) Run(_ context.Context, name string, args ...string) (string, string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, name+" "+strings.Join(args, " "))
	return r.fn(name, args, "")
}

func (r *verifyOpsRegRunner) RunStdin(_ context.Context, stdin io.Reader, name string, args ...string) (string, string, error) {
	raw, _ := io.ReadAll(stdin)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, name+" "+strings.Join(args, " "))
	r.stdins = append(r.stdins, string(raw))
	return r.fn(name, args, string(raw))
}

func TestVerifyControllerOperationsParityH250H252(t *testing.T) {
	t.Run("H250_H251_reopen_failed_and_old_previews", func(t *testing.T) {
		cfg := &Config{KubeContext: "mca-cluster-context", KubeCacheDir: t.TempDir()}
		r := &verifyOpsRegRunner{
			fn: func(string, []string, string) (string, string, error) {
				out := "{\"status\":\"ok\",\"signature_key\":true,\"woodpecker_token\":true}\n" +
					`{"tasks":{"proj#2":{"relaunch_failed":true},"proj#1":{"relaunch_failed":true,"preview":{"state":"active","created":100}},"proj#3":{"preview":{"state":"active","created":950}},"proj#4":{"preview":{"state":"closed","created":10}}}}` + "\n" +
					"600\n60\n1000\n"
				return out, "", nil
			},
		}
		ops, err := queryControllerOperations(context.Background(), cfg, r)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		wantReopen := []string{"proj#1", "proj#2"}
		if !reflect.DeepEqual(ops.ReopenFailed, wantReopen) {
			t.Fatalf("H250: ReopenFailed=%v, want %v", ops.ReopenFailed, wantReopen)
		}
		wantOld := []string{"proj#1"}
		if !reflect.DeepEqual(ops.OldPreviews, wantOld) {
			t.Fatalf("H251: OldPreviews=%v, want %v", ops.OldPreviews, wantOld)
		}
	})

	t.Run("H252_multiline_json_accepted", func(t *testing.T) {
		cfg := &Config{KubeContext: "mca-cluster-context", KubeCacheDir: t.TempDir()}
		r := &verifyOpsRegRunner{
			fn: func(string, []string, string) (string, string, error) {
				out := "{\n  \"status\": \"ok\",\n  \"signature_key\": true,\n  \"woodpecker_token\": true\n}\n" +
					"{\n  \"tasks\": {\n    \"demo#7\": {\n      \"relaunch_failed\": true,\n      \"preview\": {\n        \"state\": \"active\",\n        \"created\": 10\n      }\n    }\n  }\n}\n" +
					"300\n45\n500\n"
				return out, "", nil
			},
		}
		ops, err := queryControllerOperations(context.Background(), cfg, r)
		if err != nil {
			t.Fatalf("H252: multi-line JSON should parse, got error: %v", err)
		}
		if ops.MaxAge != 300 || ops.Poll != 45 {
			t.Fatalf("H252: MaxAge=%d Poll=%d, want 300/45", ops.MaxAge, ops.Poll)
		}
		if !reflect.DeepEqual(ops.ReopenFailed, []string{"demo#7"}) || !reflect.DeepEqual(ops.OldPreviews, []string{"demo#7"}) {
			t.Fatalf("H252: ReopenFailed=%v OldPreviews=%v", ops.ReopenFailed, ops.OldPreviews)
		}
	})

	t.Run("H252_non_numeric_settings_rejected", func(t *testing.T) {
		cfg := &Config{KubeContext: "mca-cluster-context", KubeCacheDir: t.TempDir()}
		for _, tc := range []struct {
			name string
			tail string
		}{
			{name: "bad_max_age", tail: "pas-un-entier\n60\n1000\n"},
			{name: "partial_max_age", tail: "12abc\n60\n1000\n"},
			{name: "bad_poll", tail: "7200\npas-un-entier\n1000\n"},
			{name: "partial_poll", tail: "7200\n60x\n1000\n"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				r := &verifyOpsRegRunner{
					fn: func(string, []string, string) (string, string, error) {
						return "{\"status\":\"ok\"}\n{\"tasks\":{}}\n" + tc.tail, "", nil
					},
				}
				if ops, err := queryControllerOperations(context.Background(), cfg, r); err == nil {
					t.Fatalf("H252 (%s): expected error on non-numeric setting, got ops=%+v", tc.name, ops)
				}
			})
		}
	})
}

func TestVerifyRegistryPullParityH174H175(t *testing.T) {
	newCfg := func(t *testing.T) *Config {
		t.Helper()
		root := t.TempDir()
		if err := os.MkdirAll(filepath.Join(root, "config"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "config", "projects.yaml"), []byte("projects: []\n"), 0644); err != nil {
			t.Fatal(err)
		}
		cfg, err := LoadConfig(&Options{RootDir: root, Mode: ModeVerify}, map[string]string{
			"SKIP_LLM_PREFLIGHT": "1",
			"GOVERNANCE_MODE":    "off",
		})
		if err != nil {
			t.Fatalf("LoadConfig: %v", err)
		}
		cfg.Platform = PlatformMacOSKiac
		cfg.ImagesDir = t.TempDir()
		cfg.KubeCacheDir = t.TempDir()
		return cfg
	}

	const nodeName = "mca-node.alpha_0123456789abcdefghijklmnopqrstuvwxyz"
	tokB64 := base64.StdEncoding.EncodeToString([]byte("reg-tok"))

	baseHandler := func(name string, args []string) (string, string, error) {
		line := strings.Join(args, " ")
		switch {
		case name == "kubectl" && strings.Contains(line, "get-contexts"):
			return "mca-cluster-context\n", "", nil
		case name == "kubectl" && strings.Contains(line, "traefik") && strings.Contains(line, "loadBalancer"):
			return "192.0.2.50", "", nil
		case name == "kubectl" && strings.Contains(line, "traefik") && strings.Contains(line, "clusterIP"):
			return "10.43.0.10", "", nil
		case name == "kubectl" && strings.Contains(line, "get nodes"):
			return nodeName, "", nil
		case name == "kubectl" && strings.Contains(line, "get secret mca-registry-token"):
			return tokB64, "", nil
		case name == "kubectl" && strings.Contains(line, "get pod mca-pulltest-"):
			return `{"status":{"phase":"Succeeded"}}`, "", nil
		case name == "kubectl" && strings.Contains(line, "get pods"):
			return `{"items":[]}`, "", nil
		case name == "kubectl":
			return "", "", nil
		case name == "curl":
			return "[]\n200", "", nil
		case name == "container":
			return "", "", nil
		case name == "tar":
			return "", "", nil
		}
		return "", "", nil
	}

	t.Run("H174_mac_crane_missing", func(t *testing.T) {
		cfg := newCfg(t)
		r := &verifyOpsRegRunner{
			fn: func(name string, args []string, _ string) (string, string, error) {
				if name == "dscacheutil" {
					return "ip_address: 192.0.2.50\n", "", nil
				}
				if name == "crane" {
					return "", "not found", errors.New("crane absent")
				}
				return baseHandler(name, args)
			},
		}
		var out, errBuf bytes.Buffer
		rc := Verify(context.Background(), cfg, r, &out, &errBuf)
		combined := out.String() + errBuf.String()
		if rc == 0 || !strings.Contains(combined, "crane absent : test de registre impossible") {
			t.Fatalf("H174: expected crane absent failure, rc=%d out=%s", rc, combined)
		}
	})

	t.Run("H174_mac_push_refused_hint", func(t *testing.T) {
		cfg := newCfg(t)
		r := &verifyOpsRegRunner{
			fn: func(name string, args []string, _ string) (string, string, error) {
				line := strings.Join(args, " ")
				if name == "dscacheutil" {
					return "ip_address: 192.0.2.50\n", "", nil
				}
				if name == "crane" {
					return "0.20.0", "", nil
				}
				if name == "env" && strings.Contains(line, "crane --insecure push") {
					return "", "dial tcp 192.0.2.50:80: connect: no route to host", errors.New("exit 1")
				}
				return baseHandler(name, args)
			},
		}
		var out, errBuf bytes.Buffer
		rc := Verify(context.Background(), cfg, r, &out, &errBuf)
		combined := out.String() + errBuf.String()
		if rc == 0 || !strings.Contains(combined, "push vers le registre Forgejo refusé") || !strings.Contains(combined, "Réseau local") {
			t.Fatalf("H174: expected Mac push refused + hint, rc=%d out=%s", rc, combined)
		}
	})

	t.Run("H174_exemption_and_H175_hardened_pod_manifest", func(t *testing.T) {
		cfg := newCfg(t)
		r := &verifyOpsRegRunner{
			fn: func(name string, args []string, _ string) (string, string, error) {
				if name == "dscacheutil" {
					return "ip_address: 192.0.2.99\n", "", nil
				}
				return baseHandler(name, args)
			},
		}
		var out, errBuf bytes.Buffer
		_ = Verify(context.Background(), cfg, r, &out, &errBuf)
		combined := out.String() + errBuf.String()
		if !strings.Contains(combined, "Test registre depuis le Mac exempté") {
			t.Fatalf("H174: expected Mac exemption notice, got:\n%s", combined)
		}
		var podManifest string
		for _, s := range r.stdins {
			if strings.Contains(s, "mca-pulltest-") {
				podManifest = s
				break
			}
		}
		if podManifest == "" {
			t.Fatalf("H175: no mca-pulltest pod manifest applied")
		}
		wantName := "name: mca-pulltest-mca-node-alpha-0123456789abcde"
		for _, want := range []string{
			wantName,
			"namespace: mca-workers",
			"automountServiceAccountToken: false",
			"runAsNonRoot: true",
			"runAsUser: 10001",
			"RuntimeDefault",
			"allowPrivilegeEscalation: false",
			"drop: [ALL]",
		} {
			if !strings.Contains(podManifest, want) {
				t.Errorf("H175: pod manifest missing %q:\n%s", want, podManifest)
			}
		}
	})
}
