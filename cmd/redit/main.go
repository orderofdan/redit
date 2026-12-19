// Command redit runs on the server and acts as the editor: it sends files to
// redit-local on the owner's computer and writes back the changes the owner
// applies. See docs/DESIGN.md.
package main

import "os"

func main() {
	os.Exit(run(os.Args[1:]))
}
