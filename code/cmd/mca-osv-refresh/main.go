// Commande mca-osv-refresh : portage Go de `osv_db_refresh.py` (MCA-389, lot 3). Sans argument : met la base à jour, prépare la copie
// de travail et s'arrête ; avec une commande : la lance à la place de ce processus (Renovate).
package main

import (
	"os"

	"github.com/brainztorm/mca/code/internal/osvrefresh"
)

func main() { os.Exit(osvrefresh.Main(append([]string{os.Args[0]}, os.Args[1:]...))) }
