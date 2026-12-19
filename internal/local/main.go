package local

import (
	"context"
	"errors"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/orderofdan/redit/internal/output"
)

// The exit statuses: 0 when the helper stopped as asked, 1 for every problem.
const (
	exitOK     = 0
	exitFailed = 1
)

// Main runs redit-local with its arguments and returns its exit status. In M1
// its one command is run, the helper; setup and doctor come later.
func Main(args []string, out, errs io.Writer) int {
	if len(args) != 1 || args[0] != "run" {
		_ = output.Say(errs, output.LocalUsage(args)) // nowhere else to report it
		return exitFailed
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return Run(ctx, out, errs)
}

// Run is redit-local run: it reads the settings and the key, removes old
// session folders, and serves redit until ctx ends.
func Run(ctx context.Context, out, errs io.Writer) int {
	h, err := newHelper(out, errs)
	if err != nil {
		_ = output.Say(errs, startProblem(err, h.SettingsFile))
		return exitFailed
	}
	ln, err := Listen(ctx, h.Settings.Port)
	if err != nil {
		_ = output.Say(errs, startProblem(err, h.SettingsFile))
		return exitFailed
	}
	// Holding the port makes this the only redit-local run, so no session is
	// open yet and none of the old folders can be in use.
	if oldErr := RemoveOld(h.Sessions, time.Now()); oldErr != nil {
		_ = output.Say(errs, output.OldNotRemoved(h.Sessions, oldErr))
	}
	_ = output.Say(out, output.HelperReady(h.Settings.Port))
	if h.Serve(ctx, ln) != nil { // Serve said why
		return exitFailed
	}
	return exitOK
}

// newHelper finds the helper's places and reads its settings and key.
func newHelper(out, errs io.Writer) (*Helper, error) {
	h := &Helper{Out: out, Errors: errs}
	var err error
	if h.SettingsFile, err = SettingsFile(); err != nil {
		return h, err
	}
	if h.Settings, err = LoadSettings(h.SettingsFile); err != nil {
		return h, err
	}
	if h.Sessions, err = SessionsRoot(); err != nil {
		return h, err
	}
	keyFile, err := KeyFile()
	if err != nil {
		return h, err
	}
	h.Key, err = ReadKey(keyFile)
	return h, err
}

// startProblem is the line for a problem that stops the helper from starting.
func startProblem(err error, settingsFile string) string {
	if settingsErr, ok := errors.AsType[*SettingsError](err); ok {
		return settingsErr.Problem()
	}
	if keyErr, ok := errors.AsType[*KeyError](err); ok {
		return keyErr.Problem()
	}
	if listenErr, ok := errors.AsType[*ListenError](err); ok {
		return listenErr.Problem(settingsFile)
	}
	return output.NoPlace(err)
}
