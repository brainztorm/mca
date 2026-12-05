package ops

import (
	"context"
	"io"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/platform/day0"
)

func (o operation) startArgoStatus(folder *FolderConfig) int {
	count := 0
	o.waitPlatform(o.platformSeconds("PLATEFORME_ATTENTE_ARGO_SECONDES", 240), func() bool {
		res := o.kubectl(folder.KubeContext, 10*time.Second, "-n", "argocd", "get", "applications", "--no-headers")
		count = 0
		for _, line := range strings.Split(res.Stdout, "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 3 && (fields[1] != "Synced" || fields[2] != "Healthy") {
				count++
			}
		}
		return count == 0
	})
	return count
}

func (o operation) restartLocalModelIfNeeded(cfg *FolderConfig, stdout, stderr io.Writer) {
	model := &day0.Config{OMLXBaseURL: o.envValue(cfg.PlatformDir, "OMLX_BASE_URL", ""), Env: map[string]string{
		"HOME":                          o.getenv("HOME"),
		"OMLX_BASE_PATH":                o.envValue(cfg.PlatformDir, "OMLX_BASE_PATH", ""),
		"MCA_OMLX_CLI":                  o.envValue(cfg.PlatformDir, "MCA_OMLX_CLI", ""),
		"OMLX_RELANCE_ATTENTE_SECONDES": o.getenv("OMLX_RELANCE_ATTENTE_SECONDES"),
	}}
	day0.RestartLocalModelIfNeeded(context.Background(), model, day0CommandRunner{o.commands}, stdout, stderr)
}
