// Commande mca-ci-step : client Go des étapes CI Woodpecker MCA (contrat E1 + netpol-probe B2).
package main

import (
	"os"

	"github.com/brainztorm/mca/code/internal/cistep"
)

func main() {
	runner := cistep.NewRunner(cistep.ConfigFromEnv())
	os.Exit(runner.Run(os.Args[1:]))
}
