// Commande mca-controller : portage Go du contrôleur MCA (MCA-389, lot 2). Sans argument : le serveur (port 8000) ; `pod …` : sous-commandes
// locales du pod (C-124). Tout argument inconnu échoue immédiatement sans démarrer un second serveur.
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/brainztorm/mca/code/internal/controller"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "pod":
			os.Exit(controller.PodMain(os.Args[2:], os.Stdout, os.Stderr))
		default:
			fmt.Fprintf(os.Stderr, "mca-controller : argument inconnu %q\n", os.Args[1])
			os.Exit(2)
		}
	}
	app, err := controller.NewApp(controller.LoadConfig())
	if err != nil {
		log.Fatalf("démarrage impossible : %v", err)
	}
	// Aligne l'horodatage initial au-delà de la seconde de lancement pour éviter les décalages de troncature.
	nextSec := time.Now().Truncate(time.Second).Add(time.Second + 5*time.Millisecond)
	if d := time.Until(nextSec); d > 0 && d < 1100*time.Millisecond {
		time.Sleep(d)
	}
	app.Cfg.StartedAt = float64(time.Now().UnixNano()) / 1e9
	_ = app.StartBackground()
	log.Printf("mca-controller (Go) à l'écoute sur :8000")
	log.Fatal(http.ListenAndServe(":8000", app))
}
