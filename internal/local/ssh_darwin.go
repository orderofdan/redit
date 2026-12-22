package local

import (
	"os"
	"os/exec"
)

// tieToUs leaves ssh as it is: macOS cannot end a child with its parent, so
// a killed redit-local leaves ssh running in the terminal, where the session
// simply goes on.
func tieToUs(*exec.Cmd) func(*os.Process) {
	return func(*os.Process) {}
}
