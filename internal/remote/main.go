package remote

import (
	"context"
	"io"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// Main runs redit as the server's editor and returns its exit status. It asks
// on /dev/tty, not on standard input, which a caller such as git may have
// taken; status lines go to the terminal and problems to standard error.
func Main(args []string) int {
	if status, asked := sayVersion(args, output.Out()); asked {
		return status
	}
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
		AskForOne:  asks(os.Getenv(chooseSetting), errs, output.UnknownChooseSetting),
		CreateAsks: asks(os.Getenv(createSetting), errs, output.UnknownCreateSetting),
		ParentArgs: parentArgs(),
		Program:    program(),
	}
	return ed.Edit(context.Background(), args)
}

// sayVersion says which build redit is when its one argument is --version,
// and nothing otherwise: redit is run as an editor, so any other argument
// is a file, and a file named --version opens as ./--version (RD-5.6).
func sayVersion(args []string, out io.Writer) (status int, asked bool) {
	if len(args) != 1 || args[0] != "--version" {
		return 0, false
	}
	info, _ := debug.ReadBuildInfo() // nil when there is none, a development build
	if output.Say(out, output.Version("redit", core.BuildOf(info))) != nil {
		return exitFailed, true
	}
	return exitOK, true
}

// chooseSetting names the variable that, set to "ask", makes redit ask which
// computer even when only one answers and it cannot tell that it is the one
// the user is at (owner, 2026-12-20).
const chooseSetting = "REDIT_CHOOSE_COMPUTER"

// createSetting names the variable that, set to "ask", makes redit ask
// before it opens a file that does not exist (owner, 2026-12-22).
const createSetting = "REDIT_CREATE"

// asks reads one of redit's asking variables: "ask", in any case, asks;
// unset or empty does not; another value is said with unknown's line, and
// does not.
func asks(value string, errs io.Writer, unknown func(string) string) bool {
	switch {
	case strings.EqualFold(value, "ask"):
		return true
	case value != "":
		_ = output.Say(errs, unknown(value)) // the session goes on
	}
	return false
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

// program is the path of the redit running, or "" when the system cannot say.
func program() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return exe
}
