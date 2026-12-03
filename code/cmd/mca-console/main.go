package main

import (
	"os"

	"github.com/brainztorm/mca/code/internal/console"
)

func main() {
	os.Exit(console.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
