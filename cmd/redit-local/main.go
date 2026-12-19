// Command redit-local runs on the owner's computer: it opens files from redit
// in the owner's editor and prepares servers for redit. See docs/DESIGN.md.
package main

import (
	"os"

	"github.com/orderofdan/redit/internal/local"
	"github.com/orderofdan/redit/internal/output"
)

func main() {
	os.Exit(local.Main(os.Args[1:], os.Stdin, output.Out(), output.Errors()))
}
