package day0

import (
	"errors"
	"strings"
	"testing"
)

func TestVerifyProbesWorkerRegistryAndRemovesItsImages(t *testing.T) {
	for _, scenario := range []string{"success", "node pull failed", "Mac push refused"} {
		t.Run(scenario, func(t *testing.T) {
			f := newVerifyFamilyFixture(t)
			f.runner.fn = func(name string, args ...string) (string, string, error) {
				line := strings.Join(args, " ")
				switch {
				case name == "dscacheutil":
					if scenario == "Mac push refused" {
						return familyOutput("ip_address: " + familyIP)
					}
					return familyOutput("ip_address: 192.0.2.240")
				case name == "tar" || name == "crane":
					return familyOutput("")
				case name == "env" && strings.Contains(line, "crane --insecure push"):
					return "", "no route to host", errors.New("push refused")
				case name == "curl" && strings.Contains(line, "q=mca-pulltest"):
					return familyOutput("[{\"name\":\"mca-pulltest\",\"version\":\"sha256:example\"},{\"name\":\"other\",\"version\":\"unrelated\"}]\n200")
				case name == "container" && strings.Contains(line, "images ls -q"):
					return familyOutput("forgejo.mca.local/ci-admin/mca-pulltest:old\nforgejo.mca.local/ci-admin/mca-pulltest@sha256:example\nforgejo.mca.local/ci-admin/keep:old")
				case name == "kubectl" && strings.Contains(line, "get pod mca-pulltest-") && scenario == "node pull failed":
					return familyOutput(`{"status":{"phase":"Failed","containerStatuses":[{"state":{"waiting":{"message":"registry unavailable"}}}]}}`)
				}
				return f.run(name, args...)
			}
			rc, out := f.verify()
			if scenario == "Mac push refused" {
				if rc != 1 || !strings.Contains(out, "push vers le registre Forgejo refusé") || !strings.Contains(out, "no route to host") || !strings.Contains(out, "Réseau local") {
					t.Error("cause et aide du push refusé absentes")
				}
				return
			}
			if !strings.Contains(out, "DNS de ce Mac ne vise pas cette plateforme") {
				t.Error("exemption du Mac absente")
			}
			var pod string
			for _, call := range f.runner.inputs {
				if strings.Contains(call.Stdin, "name: mca-pulltest-") {
					pod = call.Stdin
				}
			}
			for _, want := range []string{"namespace: mca-workers", "name: mca-pulltest-" + familyNode, "automountServiceAccountToken: false", "runAsNonRoot: true", "runAsUser: 10001", "RuntimeDefault", "allowPrivilegeEscalation: false", "drop: [ALL]"} {
				if !strings.Contains(pod, want) {
					t.Errorf("manifeste de sonde sans %s", want)
				}
			}
			for _, want := range []string{"DELETE", "/container/mca-pulltest/sha256:example", "images rm forgejo.mca.local/ci-admin/mca-pulltest:old", "images rm forgejo.mca.local/ci-admin/mca-pulltest@sha256:example"} {
				if !strings.Contains(strings.Join(f.runner.calls, "\n"), want) {
					t.Errorf("nettoyage absent : %s", want)
				}
			}
			for _, call := range f.runner.calls {
				if strings.Contains(call, "images rm") && strings.Contains(call, "keep:old") || strings.Contains(call, "DELETE") && strings.Contains(call, "unrelated") {
					t.Fatal("nettoyage non limité à la sonde")
				}
			}
			if scenario == "success" {
				if rc != 0 || !strings.Contains(out, "nœud "+familyNode+" : image téléchargée") {
					t.Error("réussite par nœud absente")
				}
			} else if rc != 1 || !strings.Contains(out, "nœud "+familyNode+" : pull ÉCHEC (registry unavailable)") {
				t.Error("cause du refus du nœud absente")
			}
		})
	}
}
