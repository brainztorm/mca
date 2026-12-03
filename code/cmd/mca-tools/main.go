// Commande mca-tools : regroupe les outils Go de contrôle, diagnostic et formatage d'état de MCA.
package main

import (
	"fmt"
	"os"

	"github.com/brainztorm/mca/code/internal/tools/checkprojectrules"
	"github.com/brainztorm/mca/code/internal/tools/diagnostichelper"
	"github.com/brainztorm/mca/code/internal/tools/etatformat"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage : mca-tools <outil> [arguments]  (outils : check-project-rules, diagnostic-helper, etat-format)")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "check-project-rules":
		os.Exit(checkprojectrules.Run(os.Args[2:], os.Stdout, os.Stderr))
	case "diagnostic-helper":
		os.Exit(diagnostichelper.Main(os.Args[2:], os.Stdout, os.Stderr))
	case "etat-format":
		os.Exit(etatformat.Main(os.Args[2:], os.Stdout, os.Stderr))
	default:
		fmt.Fprintf(os.Stderr, "mca-tools : outil inconnu %q\n", os.Args[1])
		os.Exit(2)
	}
}
