package local

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// The exit statuses: 0 when the helper stopped as asked, 1 for every problem.
const (
	exitOK     = 0
	exitFailed = 1
)

// Main runs redit-local with its arguments and returns its exit status: run,
// the helper, setup HOST, or editor, which chooses the editor; doctor comes
// later.
func Main(args []string, in io.Reader, out, errs io.Writer) int {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
		syscall.SIGHUP,
	)
	defer stop()
	switch {
	case len(args) == 1 && args[0] == "run":
		return Run(ctx, out, errs)
	case len(args) == 1 && args[0] == "editor":
		return RunEditor(ctx, in, out, errs)
	case len(args) == 2 && args[0] == "setup":
		return RunSetup(ctx, args[1], in, out, errs)
	case len(args) > 0 && args[0] == "setup":
		_ = output.Say(errs, output.SetupUsage()) // nowhere else to report it
		return exitFailed
	default:
		_ = output.Say(errs, output.LocalUsage(args)) // nowhere else to report it
		return exitFailed
	}
}

// RunSetup is redit-local setup HOST: it prepares the server with this
// computer's settings, key and SSH config, asking on in.
func RunSetup(ctx context.Context, host string, in io.Reader, out, errs io.Writer) int {
	s := &Setup{
		Host: host, Server: SSH{Host: host, Errors: errs}, Resolve: ResolveWithSSH,
		Answers: bufio.NewReader(in), Out: out, Errors: errs,
	}
	settingsFile, err := SettingsFile()
	if err == nil {
		var settings Settings
		// setup needs only the port, and may ask for the editor; run says
		// what is wrong with one that is set.
		settings, err = loadForChoice(settingsFile)
		s.Port = settings.Port
		if err == nil {
			s.editor = editorQuestion(settingsFile, settings, InstalledEditors())
		}
	}
	if err == nil {
		s.KeyFile, err = KeyFile()
	}
	var home string
	if err == nil {
		home, err = os.UserHomeDir()
		s.ConfigFile = filepath.Join(home, ".ssh", "config")
	}
	if err != nil {
		_ = output.Say(errs, startProblem(err, settingsFile))
		return exitFailed
	}
	hostname, _ := os.Hostname() // an empty name gives the name "computer"
	s.Name = core.ComputerName(hostname)
	return s.Run(ctx)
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
