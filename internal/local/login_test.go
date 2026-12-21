package local

import (
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/orderofdan/redit/internal/output"
)

// noWindow stands for the window in tests, which never open one.
func noWindow(func()) (io.Writer, error) {
	return nil, errors.New("tests open no window")
}

// redit-local run says its lines in a window of its own only when it has
// no console and login is "window", and says why when it cannot open one.
func TestShownIn(t *testing.T) {
	window := new(strings.Builder)
	out, errs := new(strings.Builder), new(strings.Builder)
	tests := []struct {
		name        string
		login       string
		terminal    bool
		window      func(func()) (io.Writer, error)
		wantWindow  bool
		wantProblem string
	}{
		{"hidden", loginHidden, false, nil, false, ""},
		{"in a terminal", loginWindow, true, nil, false, ""},
		{
			"a window",
			loginWindow,
			false,
			func(func()) (io.Writer, error) { return window, nil },
			true,
			"",
		},
		{"no window on this system", loginWindow, false, openWindowNowhere, false, ""},
		{
			"no window",
			loginWindow,
			false,
			noWindow,
			false,
			output.WindowNotOpened(errors.New("tests open no window")),
		},
	}
	t.Cleanup(func() { windowHere, inTerminal = noWindow, func() bool { return true } })
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			windowHere, inTerminal = tt.window, func() bool { return tt.terminal }
			gotOut, gotErrs, problem := shownIn(Settings{Login: tt.login}, func() {}, out, errs)
			if tt.wantWindow != (gotOut == window && gotErrs == window) ||
				!tt.wantWindow && (gotOut != out || gotErrs != errs) {
				t.Errorf("lines go to %p and %p", gotOut, gotErrs)
			}
			if problem != tt.wantProblem {
				t.Errorf("problem %q, want %q", problem, tt.wantProblem)
			}
		})
	}
}

// openWindowNowhere is a system where redit-local run opens no window of
// its own.
func openWindowNowhere(func()) (io.Writer, error) {
	return nil, nil //nolint:nilnil // as openWindow says there is none
}

// redit-local run started without a console with login = "window" says its
// lines in its window, its Ready line as in a terminal, since it then has
// one, and stops when the window asks, as for Ctrl+C there.
func TestRunInWindow(t *testing.T) {
	placesIn(t)
	port := freePort(t)
	writeSetup(t, port)
	addSetting(t, "login = 'window'\n")
	window := make(lines, 10)
	inTerminal = func() bool { return false }
	ctrlC := make(chan func(), 1)
	windowHere = func(stop func()) (io.Writer, error) {
		inTerminal = func() bool { return true }
		ctrlC <- stop
		return window, nil
	}
	t.Cleanup(func() { windowHere, inTerminal = noWindow, func() bool { return true } })
	status := make(chan int, 1)
	go func() { status <- Run(t.Context(), io.Discard, io.Discard) }()
	says(t, window, output.HelperReady(port, true))
	(<-ctrlC)()
	select {
	case got := <-status:
		if got != exitOK {
			t.Errorf("redit-local run gave %d", got)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("redit-local run did not stop")
	}
}

// redit-local run that cannot open the window login = "window" asks for says
// so, as a problem notification too, and runs without it.
func TestRunWindowNotOpened(t *testing.T) {
	placesIn(t)
	port := freePort(t)
	writeSetup(t, port)
	addSetting(t, "login = 'window'\n")
	seen := &notices{}
	notifyHere, inTerminal = seen.notify, func() bool { return false }
	t.Cleanup(func() { notifyHere, inTerminal = noNotify, func() bool { return true } })
	out, errs := make(lines, 10), make(lines, 10)
	status := make(chan int, 1)
	go func() { status <- Run(t.Context(), out, errs) }()
	problem := output.WindowNotOpened(errors.New("tests open no window"))
	says(t, errs, problem)
	says(t, out, output.HelperReady(port, false))
	stopRun(t, status)
	if !slices.Contains(seen.all(), notification{problem, true}) {
		t.Errorf("notifications %v, want the problem", seen.all())
	}
}
