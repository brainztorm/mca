package ops

import (
	"os"
	"path/filepath"
	"testing"

	"go.yaml.in/yaml/v3"
)

// L'agent générique de l'espace woodpecker n'est plus déployé (MCA-411) : seul woodpecker-mca-agent s'arrête et redémarre.
func TestGenericWoodpeckerAgentIsDisabledEverywhere(t *testing.T) {
	t.Parallel()
	dedicated := false
	for _, svc := range servicesStopOrder {
		if svc.Namespace == "woodpecker" && svc.Name == "woodpecker-agent" {
			t.Fatal("servicesStopOrder pilote encore l'agent générique woodpecker/woodpecker-agent")
		}
		if svc == (serviceSpec{"mca-ci", "sts", "woodpecker-mca-agent"}) {
			dedicated = true
		}
	}
	if !dedicated {
		t.Fatal("servicesStopOrder doit garder mca-ci/woodpecker-mca-agent")
	}

	helmValues := filepath.Join("..", "..", "..", "gitops", "infra-gitops", "woodpecker", "helm-values")
	enabled := func(name string) (server, agent bool) {
		raw, err := os.ReadFile(filepath.Join(helmValues, name))
		if err != nil {
			t.Fatal(err)
		}
		var values struct {
			Server struct{ Enabled bool }
			Agent  struct{ Enabled bool }
		}
		if err := yaml.Unmarshal(raw, &values); err != nil {
			t.Fatalf("%s illisible : %v", name, err)
		}
		return values.Server.Enabled, values.Agent.Enabled
	}
	if server, agent := enabled("woodpecker-values.yaml"); !server || agent {
		t.Fatalf("woodpecker-values.yaml : serveur=%v (attendu true), agent générique=%v (attendu false)", server, agent)
	}
	if server, agent := enabled("woodpecker-mca-agent-values.yaml"); server || !agent {
		t.Fatalf("woodpecker-mca-agent-values.yaml : serveur=%v (attendu false), agent MCA=%v (attendu true)", server, agent)
	}
	if _, err := os.Stat(filepath.Join(helmValues, "..", "resources", "cache-for-building-pvc.yaml")); err != nil {
		t.Fatalf("cache-for-building-pvc.yaml doit rester en place jusqu'au lot L7 de MCA-411 : %v", err)
	}
}
