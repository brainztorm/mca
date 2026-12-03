package day0

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDay0StartsStoppedPlatformBeforeTrim(t *testing.T) {
	for _, mode := range []string{"stopped", "disabled", "start-failed", "running"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			state := filepath.Join(root, "state.json")
			content := `{"arretee":true,"duree_demarrage_s":120}`
			if mode == "running" {
				content = `{}`
			}
			if err := os.WriteFile(state, []byte(content), 0600); err != nil {
				t.Fatal(err)
			}
			env := map[string]string{"MCA_PLATFORM_DIR": root, "HOME": root, "KUBE_CONTEXT": "fixture-context", "MCA_STATE_FILE": state}
			if mode == "disabled" {
				env["MCA_SANS_DEMARRAGE"] = "1"
			}
			var order []string
			r := &fakeOpsRunner{fn: func(tool string, args ...string) (string, string, error) {
				call := strings.Join(args, " ")
				switch {
				case slices.Contains(args, "start"):
					order = append(order, "start")
					if mode == "start-failed" {
						return "", "fixture", errors.New("refused")
					}
				case strings.Contains(call, "get-contexts"):
					return "fixture-context", "", nil
				case strings.Contains(call, "get nodes --no-headers"):
					return "node Ready control-plane 1d v1", "", nil
				case strings.Contains(call, "get nodes"):
					return "node", "", nil
				case strings.Contains(call, "debug node/"):
					order = append(order, "trim")
					return "/host: 2 bytes trimmed", "", nil
				}
				return "", "", nil
			}}
			var out bytes.Buffer
			rc := RunDay0Context(context.Background(), []string{"--trim-nodes"}, env, r, nil, &out, &out)
			var want []string
			wantRC := 0
			switch mode {
			case "running":
				want = []string{"trim"}
			case "stopped":
				want = []string{"start", "trim"}
			case "start-failed":
				want = []string{"start"}
				wantRC = 1
			case "disabled":
				wantRC = 1
			}
			if !slices.Equal(order, want) || rc != wantRC {
				t.Errorf("séquence %v code %d, attendus %v et %d", order, rc, want, wantRC)
			}
			if mode == "stopped" && (!strings.Contains(out.String(), "cluster arrêté") || !strings.Contains(out.String(), "2 min") || !strings.Contains(out.String(), "--trim-nodes")) {
				t.Error("annonce du démarrage absente")
			}
		})
	}
}
