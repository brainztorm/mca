// Commande mca-worker-ui : worker d'inspection visuelle/fonctionnelle UI pilotant openhands-agent-server + MCP Playwright (C-067).
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/brainztorm/mca/code/internal/worker"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := worker.UIConfigFromEnv()
	if err != nil {
		worker.LogErr(os.Stderr, err.Error())
		os.Exit(1)
	}
	os.Exit(worker.RunUI(ctx, cfg))
}
