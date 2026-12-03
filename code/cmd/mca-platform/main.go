// Commande mca-platform : administration de la plateforme MCA (mac-kiac & linux-k3s).
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/brainztorm/mca/code/internal/platform/day0"
	"github.com/brainztorm/mca/code/internal/platform/ops"
	"github.com/brainztorm/mca/code/internal/platform/projects"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	sub := os.Args[1]
	rest := os.Args[2:]
	switch sub {
	case "-h", "--help", "help":
		usage()
		os.Exit(0)
	case "setup":
		os.Exit(ops.RunSetup(rest, os.Stdin, os.Stdout, os.Stderr))
	case "offline-images":
		os.Exit(ops.RunOfflineImages(rest, os.Stdin, os.Stdout, os.Stderr))
	case "day0":
		os.Exit(ops.RunDay0(rest, os.Stdin, os.Stdout, os.Stderr))
	case "platform":
		os.Exit(ops.RunPlatform(rest, os.Stdin, os.Stdout, os.Stderr))
	case "hosts":
		os.Exit(ops.RunHosts(rest, os.Stdin, os.Stdout, os.Stderr))
	case "dump":
		os.Exit(ops.RunDump(rest, os.Stdin, os.Stdout, os.Stderr))
	case "restore":
		os.Exit(ops.RunRestore(rest, os.Stdin, os.Stdout, os.Stderr))
	case "reset":
		os.Exit(ops.RunReset(rest, os.Stdin, os.Stdout, os.Stderr))
	case "teardown":
		os.Exit(ops.RunTeardown(rest, os.Stdin, os.Stdout, os.Stderr))
	case "projects":
		os.Exit(projects.RunProjectsWithLoader(rest, os.Stdin, os.Stdout, os.Stderr, loadDay0ForgeCredentials))
	default:
		_, _ = fmt.Fprintf(os.Stderr, "mca-platform : sous-commande inconnue %q\n", sub)
		usage()
		os.Exit(2)
	}
}

func loadDay0ForgeCredentials(root string) (projects.ForgeCredentials, error) {
	env := make(map[string]string)
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	cfg, err := day0.LoadConfig(&day0.Options{
		Mode:     day0.ModeVerify,
		RootDir:  root,
		Platform: day0.PlatformMacOSKiac,
	}, env)
	if err != nil {
		return projects.ForgeCredentials{}, err
	}
	return projects.ForgeCredentials{
		AdminUser:          cfg.AdminUser,
		AdminPass:          cfg.AdminPass,
		ForgejoHost:        cfg.ForgejoHost,
		ProjectsConfigFile: cfg.ProjectsConfigFile,
	}, nil
}

func usage() {
	_, _ = fmt.Fprintln(os.Stderr, "usage : mca-platform <setup|offline-images|day0|platform|hosts|dump|restore|reset|teardown|projects> [arguments]")
}
