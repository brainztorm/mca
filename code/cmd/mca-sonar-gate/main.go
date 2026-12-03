// Commande mca-sonar-gate : portage Go du script `apply_gate.py` du Job PostSync SonarQube (MCA-389, lot 3).
package main

import (
	"os"

	"github.com/brainztorm/mca/code/internal/sonargate"
)

func main() { os.Exit(sonargate.Main()) }
