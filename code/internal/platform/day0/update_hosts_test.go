package day0

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/creack/pty"
)

func TestDay0HostsRespectsContextAndPrivileges(t *testing.T) {
	for _, mode := range []string{"missing-context", "missing-gateway", "no-terminal", "interactive-no-write", "incomplete-start"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			local := filepath.Join(root, ".local")
			if err := os.Mkdir(local, 0700); err != nil {
				t.Fatal(err)
			}
			hosts := filepath.Join(local, "hosts")
			if mode == "no-terminal" || mode == "interactive-no-write" {
				hosts = filepath.Join(root, "system hosts")
			}
			old := "127.0.0.1 localhost\n10.0.0.2 forgejo.mca.local\n"
			if err := os.WriteFile(hosts, []byte(old), 0600); err != nil {
				t.Fatal(err)
			}
			state := filepath.Join(root, "state.json")
			if err := os.WriteFile(state, []byte(`{"demarrage_inacheve":true}`), 0600); err != nil {
				t.Fatal(err)
			}
			log := filepath.Join(root, "sudo.log")
			t.Setenv("MCA_TEST_SUDO_LOG", log)
			if err := os.WriteFile(filepath.Join(root, "sudo"), []byte("#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$MCA_TEST_SUDO_LOG\"\n[ \"$1\" = -p ]\n"), 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", root)
			env := map[string]string{"MCA_PLATFORM_DIR": root, "CLUSTER_NAME": "fixture", "HOME": root, "MCA_MAC_HOSTS_FILE": hosts, "MCA_STATE_FILE": state}
			r := &fakeOpsRunner{fn: func(_ string, args ...string) (string, string, error) {
				call := strings.Join(args, " ")
				switch {
				case strings.Contains(call, "get-contexts") && mode != "missing-context":
					return "mca-cluster-context", "", nil
				case strings.Contains(call, ".status.loadBalancer") && mode != "missing-gateway":
					return "192.0.2.8", "", nil
				case strings.Contains(call, ".spec.clusterIP"):
					return "10.0.0.17", "", nil
				}
				return "", "", nil
			}}
			var out bytes.Buffer
			var tty *os.File
			if mode == "interactive-no-write" {
				master, terminal, err := pty.Open()
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = master.Close(); _ = terminal.Close() }()
				tty = terminal
			}
			rc := RunDay0Context(context.Background(), []string{"--update-hosts"}, env, r, tty, &out, &out)
			data, err := os.ReadFile(hosts)
			if err != nil {
				t.Fatal(err)
			}
			var wantRC int
			var messages []string
			switch mode {
			case "missing-context":
				messages = []string{"pas de cluster MCA", "aucune ligne MCA"}
				if string(data) != "127.0.0.1 localhost\n" {
					t.Errorf("H67 contenu %q", data)
				}
			case "missing-gateway":
				wantRC = 1
				messages = []string{"passerelle du cluster illisible", "non modifié"}
			case "no-terminal":
				wantRC = 3
				messages = []string{"pas de terminal", "10.0.0.2", "Pourquoi", "ligne retirée", "ligne ajoutée", "copie de sauvegarde", "sudo /bin/sh"}
			case "interactive-no-write":
				wantRC = 1
				messages = []string{"ne mène toujours pas au cluster"}
				calls, _ := os.ReadFile(log)
				if !strings.HasPrefix(string(calls), "-p ") || !strings.Contains(string(calls), "Mot de passe administrateur du Mac") {
					t.Errorf("H65 appel sudo : %s", calls)
				}
			case "incomplete-start":
				messages = []string{"démarrage inachevé", "start pour le finir"}
				if !strings.Contains(string(data), "192.0.2.8 forgejo.mca.local") {
					t.Errorf("hosts : %s", data)
				}
			}
			if wantRC != 0 && string(data) != old {
				t.Errorf("fichier modifié : %s", data)
			}
			if rc != wantRC {
				t.Errorf("code %d, attendu %d", rc, wantRC)
			}
			for _, want := range messages {
				if !strings.Contains(out.String(), want) {
					t.Errorf("manque %q dans %s", want, &out)
				}
			}
		})
	}
}
