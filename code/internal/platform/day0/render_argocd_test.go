package day0

import (
	"testing"

	"go.yaml.in/yaml/v3"
)

// Dex et les notifications d'Argo CD ne servent pas à MCA : leurs deux pods ne doivent pas être déployés (MCA-411).
func TestRenderArgoCDValuesDisablesDexAndNotifications(t *testing.T) {
	t.Parallel()
	var values struct {
		Dex           struct{ Enabled *bool }
		Notifications struct{ Enabled *bool }
		Configs       struct {
			CM     map[string]string `yaml:"cm"`
			Params map[string]any    `yaml:"params"`
		}
	}
	if err := yaml.Unmarshal([]byte(RenderArgoCDValues()), &values); err != nil {
		t.Fatalf("valeurs Argo CD illisibles : %v", err)
	}
	if values.Dex.Enabled == nil || *values.Dex.Enabled {
		t.Fatal("dex.enabled doit valoir false")
	}
	if values.Notifications.Enabled == nil || *values.Notifications.Enabled {
		t.Fatal("notifications.enabled doit valoir false")
	}
	if values.Configs.CM["url"] != "http://argocd.mca.local" || values.Configs.Params["server.insecure"] != true {
		t.Fatalf("réglages Argo CD existants perdus : %+v", values.Configs)
	}
}
