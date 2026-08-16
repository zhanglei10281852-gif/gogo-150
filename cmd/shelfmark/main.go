// Command shelfmark reads Library of Congress call numbers, puts them in shelf
// order, prints spine labels and reads a shelf back to find what is misfiled.
package main

import (
	"os"

	"shelfmark/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
