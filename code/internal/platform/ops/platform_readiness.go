package ops

import (
	"context"
	"io"
	"os"
	"strings"
	"time"

	"github.com/brainztorm/mca/code/internal/platform/day0"
)

func startArgoStatus(folder *FolderConfig) int {
	count := 0
	waitPlatform(platformSeconds("PLATEFORME_ATTENTE_ARGO_SECONDES", 240), func() bool {
		res := kubectlExec(folder.KubeContext, 10*time.Second, "-n", "argocd", "get", "applications", "--no-headers")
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

func restartLocalModelIfNeeded(cfg *FolderConfig, stdout, stderr io.Writer) {
	model := &day0.Config{OMLXBaseURL: EnvValue(cfg.PlatformDir, "OMLX_BASE_URL", ""), Env: map[string]string{
		"HOME":                          os.Getenv("HOME"),
		"OMLX_BASE_PATH":                EnvValue(cfg.PlatformDir, "OMLX_BASE_PATH", ""),
		"MCA_OMLX_CLI":                  EnvValue(cfg.PlatformDir, "MCA_OMLX_CLI", ""),
		"OMLX_RELANCE_ATTENTE_SECONDES": os.Getenv("OMLX_RELANCE_ATTENTE_SECONDES"),
	}}
	day0.RestartLocalModelIfNeeded(context.Background(), model, &day0.ExecRunner{}, stdout, stderr)
}
