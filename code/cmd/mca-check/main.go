// Commande mca-check : contrôle qualité natif 100 % Go de MCA et contrôle de documentation du contrôleur.
package main

import (
	"os"

	"github.com/brainztorm/mca/code/internal/check"
)

func main() {
	os.Exit(check.Run(os.Args[1:], os.Stdout, os.Stderr))
}
