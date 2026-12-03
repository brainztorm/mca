// Commande mca-llm-preflight : portage Go de `llm_preflight.py` (MCA-389, lot 4). Mêmes variables OMLX_*, mêmes lignes, mêmes codes
// de sortie (0 ; 3 modèle indisponible ; 1 autre échec).
package main

import (
	"os"

	"github.com/brainztorm/mca/code/internal/llmpreflight"
)

func main() {
	exe, _ := os.Executable()
	llmpreflight.LoadEnvDefaults(exe)
	os.Exit(llmpreflight.FromEnv(os.Stdout).Run())
}
