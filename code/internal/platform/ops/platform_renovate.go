package ops

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

func (o operation) resumeProductionRenovate(cfg *FolderConfig, stdout, stderr io.Writer) {
	kube := func(args ...string) cmdRes {
		return o.kubectl(cfg.KubeContext, 15*time.Second, append([]string{"-n", "mca-system"}, args...)...)
	}
	fault := kube("get", "configmap", pannesCMName, "-o", "jsonpath={.data.renovate}", "--ignore-not-found")
	if strings.TrimSpace(fault.Stdout) != "" {
		_, _ = fmt.Fprintln(stdout, "  ✔ Renovate laissé suspendu : la panne simulée « renovate » est active (mca-platform reset fault renovate off)")
	} else {
		if state := o.readPlatformStateName(cfg.KubeContext); state != "production" {
			_, _ = fmt.Fprintln(stdout, "  ✔ Renovate laissé suspendu : plateforme en pause (mca-platform platform production)")
		} else if kube("patch", "cronjob", "renovate", "-p", `{"spec":{"suspend":false}}`).Err == nil {
			_, _ = fmt.Fprintln(stdout, "  ✔ Renovate réactivé")
		} else {
			_, _ = fmt.Fprintf(stderr, "  ⚠ Renovate n'a pas pu être réactivé : kubectl --context %s -n mca-system patch cronjob renovate -p '{\"spec\":{\"suspend\":false}}'\n", cfg.KubeContext)
		}
	}
	if strings.TrimSpace(kube("get", "cronjob", "renovate", "-o", "jsonpath={.spec.suspend}").Stdout) == "true" {
		return
	}
	if jobs := o.activeRenovateJobs(cfg.KubeContext); len(jobs) > 0 {
		_, _ = fmt.Fprintf(stdout, "  ✔ un passage de Renovate est déjà en cours (%s) : il tient lieu de premier passage\n", strings.Join(jobs, " "))
		return
	}
	name := fmt.Sprintf("renovate-production-%d", time.Now().Unix())
	if kube("create", "job", "--from=cronjob/renovate", name).Err != nil {
		_, _ = fmt.Fprintf(stderr, "  ⚠ passage de Renovate non lancé (%s)\n", name)
	}
	_, _ = fmt.Fprintf(stdout, "  ✔ un passage de Renovate est lancé tout de suite (%s) ; ensuite, un passage tous les %s min\n", name, o.envValue(cfg.PlatformDir, "RENOVATE_INTERVAL_MINUTES", "15"))
}

func (o operation) reportOldVulnerabilityDB(ctxName string, stdout io.Writer) {
	raw, err := o.controllerStateRaw(ctxName)
	var state struct {
		Renovate struct {
			DB struct {
				Published float64
				Installed float64
			} `json:"osv_db"`
		}
	}
	if err != nil || json.Unmarshal([]byte(raw), &state) != nil {
		return
	}
	since := state.Renovate.DB.Published
	if since == 0 {
		since = state.Renovate.DB.Installed
	}
	if age := int64((float64(time.Now().Unix()) - since) / 3600); since != 0 && age > 12 {
		_, _ = fmt.Fprintf(stdout, "  La base de failles de Renovate a %d h : elle est renouvelée au premier passage (si github.com répond).\n", age)
	}
}
