package day0

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

func platformStateDate(value string) string {
	seconds, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return "?"
	}
	return time.Unix(seconds, 0).Format("02/01 15:04")
}

func reportPlatformState(ctx context.Context, cfg *Config, r Runner, ops *ControllerOperations, summary *StatusSummary, stderr io.Writer) bool {
	pose := ""
	if ops.PlatformPause != nil {
		pose = strings.Trim(string(ops.PlatformPause.Pose), `"`)
	}
	paused := pose != "" && pose != "null" && pose != "false"
	if paused {
		date := platformStateDate(pose)
		_, _ = fmt.Fprintf(stderr, "  ⚠ PLATEFORME EN PAUSE depuis %s : aucune mise à jour de sécurité n'est appliquée (mca-platform platform production)\n", date)
		summary.AddPending("plateforme en pause depuis " + date + " : aucune mise à jour de sécurité n'est appliquée")
	} else if currentPlatformMode(ctx, cfg, r) == platformPaused {
		summary.AddPending("Pause du contrôleur non posée (jeton Woodpecker absent ? --finalize ; sinon mca-platform platform pause)")
	}
	return paused
}
