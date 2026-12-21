package local

import (
	"context"
	"io"
	"os"

	"github.com/orderofdan/redit/internal/output"
)

// RunLogin is redit-local login on or off: it sets redit-local run to start
// when the user logs in, as the login setting says, or stops that.
func RunLogin(_ context.Context, on bool, out, errs io.Writer) int {
	if problem := loginHere(); problem != "" {
		return sayProblem(errs, problem)
	}
	if !on {
		wasOn, problem := stopAtLogin()
		if problem != "" {
			return sayProblem(errs, problem)
		}
		return sayDone(out, output.LoginOff(wasOn))
	}
	// The settings are read as run reads them: run stops at any problem in
	// them, at every login, where nobody hears it at once.
	file, err := SettingsFile()
	var s Settings
	if err == nil {
		s, err = LoadSettings(file)
	}
	if err != nil {
		return sayProblem(errs, startProblem(err, file))
	}
	program, err := os.Executable()
	if err != nil {
		return sayProblem(errs, output.NoPlace(err))
	}
	window := s.Login == loginWindow
	if problem := startAtLogin(program, window); problem != "" {
		return sayProblem(errs, problem)
	}
	return sayDone(out, output.LoginOn(window, file, loginWindowWay))
}

// shownIn is where redit-local run says its lines before its log: a window
// of its own when it was started without one, as at login, and the settings
// say login = "window"; otherwise out and errs. Ctrl+C in the window, or
// closing it, calls stop. The problem line says why the window could not be
// opened.
func shownIn(
	s Settings,
	stop func(),
	out, errs io.Writer,
) (shownOut, shownErrs io.Writer, problem string) {
	if s.Login != loginWindow || inTerminal() {
		return out, errs, ""
	}
	window, err := windowHere(stop)
	switch {
	case err != nil:
		return out, errs, output.WindowNotOpened(err)
	case window == nil:
		return out, errs, ""
	}
	return window, window, ""
}

// windowHere opens redit-local run's own window; tests replace it, so they
// never open one.
var windowHere = openWindow
