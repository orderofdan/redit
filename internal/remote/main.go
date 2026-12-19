package remote

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/orderofdan/redit/internal/output"
)

// Main runs redit as the server's editor and returns its exit status. It asks
// on /dev/tty, not on standard input, which a caller such as git may have
// taken; status lines go to the terminal and problems to standard error.
func Main(args []string) int {
	errs := output.Errors()
	places, err := UserPlaces()
	if err != nil {
		_ = output.Say(errs, output.NoHome())
		return exitFailed
	}
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		_ = output.Say(errs, output.NoTerminal())
		return exitFailed
	}
	defer tty.Close()        //nolint:errcheck // the status is decided; the terminal stays for the caller.
	host, _ := os.Hostname() // only shown by the helper; an empty name is fine
	ed := Editor{
		Places: places, TTY: tty, Errors: errs, Stop: stopOnSignals(), Host: host,
		FindFallback: userFallback, Exec: execProgram,
	}
	return ed.Edit(context.Background(), args)
}

// stopOnSignals catches SIGHUP, from a dropped SSH connection, SIGTERM and
// SIGINT, so that each cancels instead of stopping redit, perhaps in the
// middle of a write. A SIGINT the caller ignored, as crontab does, stays
// ignored (docs/research/editor-callers.md).
func stopOnSignals() <-chan os.Signal {
	stop := make(chan os.Signal, 1)
	signals := []os.Signal{syscall.SIGHUP, syscall.SIGTERM}
	if !signal.Ignored(os.Interrupt) {
		signals = append(signals, os.Interrupt)
	}
	signal.Notify(stop, signals...)
	return stop
}
