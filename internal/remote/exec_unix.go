//go:build unix

package remote

import (
	"io/fs"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"syscall"
)

// execProgram runs program with the arguments in place of redit, with
// redit's environment and fallbackMarker set to redit's process ID, which the
// program keeps; it returns only when it could not. It first gives back the
// signals redit caught, so a SIGHUP or SIGINT the caller ignored, as nohup
// ignores SIGHUP, stays ignored in the program.
func execProgram(program string, args []string) error {
	signal.Reset(syscall.SIGHUP, syscall.SIGTERM, os.Interrupt)
	env := slices.DeleteFunc(
		os.Environ(),
		func(v string) bool { return strings.HasPrefix(v, fallbackMarker+"=") },
	)
	env = append(env, fallbackMarker+"="+strconv.Itoa(os.Getpid()))
	//nolint:gosec // G204: the fallback editor the user's setting or PATH chose.
	err := syscall.Exec(program, append([]string{program}, args...), env)
	return &fs.PathError{Op: "exec", Path: program, Err: err}
}
