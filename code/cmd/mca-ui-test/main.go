// Commande mca-ui-test : portage Go de `mca-ui-test` (MCA-389, lot 4). Contrat lu dans la variable MCA_UI_TEST (JSON).
package main

import (
	"fmt"
	"os"

	"github.com/brainztorm/mca/code/internal/uitest"
)

func main() {
	cfg, err := uitest.FromEnv()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(uitest.Run(cfg))
}
