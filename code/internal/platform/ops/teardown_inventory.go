package ops

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/platform/drivers"
)

type macClusterInventory interface {
	drivers.Driver
	AllNodes() ([]string, error)
}

func (o operation) reportTeardownCluster(cfg *FolderConfig, drv drivers.Driver, stdout io.Writer) int {
	mac, ok := drv.(macClusterInventory)
	if !ok {
		if exists, err := drv.ClusterExists(); err == nil && exists {
			_, _ = fmt.Fprintf(stdout, "  - le cluster '%s' (%s) et toutes ses données\n", cfg.ClusterName, drv.Name())
			return 1
		}
		return 0
	}

	count := 0
	if o.teardownMacClusterPresent(cfg.ClusterName, mac, stdout) {
		count++
	}
	list := o.capture(context.Background(), 10*time.Second, nil, nil, "kubectl", "config", "get-contexts", "-o", "name")
	if list.Err == nil {
		var matches []string
		for _, name := range strings.Fields(list.Stdout) {
			if name == cfg.KubeContext || name == "kiac-"+cfg.ClusterName {
				matches = append(matches, name)
			}
		}
		if len(matches) > 0 {
			_, _ = fmt.Fprintln(stdout, "  - contextes kubectl :", strings.Join(matches, ", "))
			count++
		}
	}
	return count
}

func (o operation) teardownMacClusterPresent(clusterName string, mac macClusterInventory, stdout io.Writer) bool {
	_, containerErr := o.lookPath("container")
	if containerErr == nil && o.capture(context.Background(), 10*time.Second, nil, nil, "container", "system", "status").Err != nil {
		_, _ = fmt.Fprintf(stdout, "  - le cluster '%s' s'il existe : le moteur container est arrêté, la désinstallation le démarrera pour le chercher\n", clusterName)
		return true
	}
	if _, err := o.lookPath("kiac"); err != nil {
		if containerErr != nil {
			_, _ = fmt.Fprintln(stdout, "  (container absent : aucune machine virtuelle à enlever)")
		} else if nodes, err := mac.AllNodes(); err == nil && len(nodes) > 0 {
			_, _ = fmt.Fprintf(stdout, "  - les machines virtuelles du cluster '%s' (kiac est absent, container les enlève) : %s\n", clusterName, strings.Join(nodes, ", "))
			return true
		}
		return false
	}
	exists, err := mac.ClusterExists()
	if err != nil {
		_, _ = fmt.Fprintf(stdout, "  - le cluster '%s' s'il existe : kiac ne répond pas, la désinstallation s'arrêtera sans rien supprimer\n", clusterName)
		return true
	}
	if exists {
		_, _ = fmt.Fprintf(stdout, "  - le cluster '%s' (kiac) et toutes ses données\n", clusterName)
	}
	return exists
}
