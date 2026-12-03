// Commande mca-worker-repair : worker autonome de réparation CI pilotant openhands-agent-server (C-066).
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

	cfg, err := worker.RepairConfigFromEnv()
	if err != nil {
		worker.LogErr(os.Stderr, err.Error())
		os.Exit(1)
	}
	os.Exit(worker.RunRepair(ctx, cfg))
}
