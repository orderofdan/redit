//go:build !windows

package local

import "os/exec"

// listedPrograms finds a rule's program by its name on PATH, as a shell
// would, on macOS and Linux, where no list of installed programs is read.
func listedPrograms(exe string) []string {
	if path, err := exec.LookPath(exe); err == nil {
		return []string{path}
	}
	return nil
}
