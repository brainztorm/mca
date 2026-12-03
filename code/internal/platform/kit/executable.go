// Package kit repère la commande plateforme de la distribution Go en cours.
package kit

import (
	"os"
	"path/filepath"
)

func PlatformExecutable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if filepath.Base(exe) == "mca-platform" {
		return exe, nil
	}
	return filepath.Join(filepath.Dir(exe), "mca-platform"), nil
}
