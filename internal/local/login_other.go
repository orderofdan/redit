//go:build !windows && !darwin

package local

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// loginSwitchedOffLine says the start at login is switched off in the desktop's startup applications,
// which login on switches on again.
func loginSwitchedOffLine() string {
	return output.DoctorLoginSwitchedOff(output.LoginSwitchLinux)
}

// loginWindowWay is how redit-local run shows itself with login = "window":
// the autostart entry runs it in a terminal.
const loginWindowWay = output.LoginWindowLinux

// loginRoot is the config folder whose autostart folder login writes, as
// $XDG_CONFIG_HOME or ~/.config; tests replace it, so they never write the
// user's own.
var loginRoot = os.UserConfigDir

// A terminal is a terminal program login = "window" can run redit-local run
// in, by name, with the arguments that come before the command.
type terminal struct {
	name   string
	before []string
}

// terminals are the terminals login = "window" looks for, in order (owner,
// 2026-12-21): the freedesktop launcher of the user's chosen terminal,
// Debian's and Ubuntu's alternative, then the desktops' own, with GNOME's
// newer Ptyxis and Console (kgx) after GNOME Terminal. Each runs the rest of
// its arguments as the command; Ptyxis and Console read them after -- as
// they are (their sources, docs/research/login-and-notifications.md).
var terminals = []terminal{
	{"xdg-terminal-exec", nil},
	{"x-terminal-emulator", []string{"-e"}},
	{"gnome-terminal", []string{"--"}},
	{"ptyxis", []string{"--"}},
	{"kgx", []string{"--"}},
	{"konsole", []string{"-e"}},
	{"xfce4-terminal", []string{"-x"}},
	{"mate-terminal", []string{"-x"}},
}

// loginHere is empty: redit-local login works on Linux.
func loginHere() string {
	return ""
}

// autostartFile is redit-local's XDG autostart entry.
func autostartFile() (string, error) {
	dir, err := loginRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "autostart", "redit-local.desktop"), nil
}

// startAtLogin writes the autostart entry that starts program's redit-local
// run at the next login and each after it, replacing any earlier one: run
// itself when hidden, or in the first terminal found for window. It starts
// nothing now, which would start a second helper beside one already
// running. It returns the problem line when it cannot.
func startAtLogin(program string, window bool) string {
	args, ok := loginArgs(program, window)
	if !ok {
		return output.LoginNoTerminal(terminalNames())
	}
	file, err := autostartFile()
	if err == nil {
		err = replaceFile(file, []byte(core.AutostartEntry(args)))
	}
	if err != nil {
		return loginProblem(err, true, file)
	}
	return ""
}

// loginArgs are what the autostart entry runs: program's run, or for window
// that in the first terminal found, which must be there.
func loginArgs(program string, window bool) ([]string, bool) {
	args := []string{program, "run"}
	if !window {
		return args, true
	}
	term, ok := findTerminal()
	return append(term, args...), ok
}

// loginNow says what starts redit-local run at login: the autostart entry,
// read as the desktop reads it, must run program's run, for window through
// one of the terminals redit-local knows, as it takes the command, and
// without window directly; an entry the desktop's startup settings switched
// off says Hidden=true.
func loginNow(program string, window bool) (loginState, error) {
	file, err := autostartFile()
	if err != nil {
		return loginOff, err
	}
	text, err := os.ReadFile(file) //nolint:gosec // G304: redit-local's own autostart entry.
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return loginOff, nil
	case err != nil:
		return loginOff, fmt.Errorf("read %s: %w", file, err)
	}
	entry, ok := core.ParseDesktopEntry(string(text))
	switch {
	case !ok && strings.Contains(string(text), "\nHidden=true"):
		return loginSwitchedOff, nil
	case !ok || !runsProgram(entry.Exec, program, window):
		return loginStale, nil
	}
	return loginCurrent, nil
}

// runsProgram says whether args run program's run, through a terminal
// redit-local knows, by its full path and with its own way of taking the
// command, for window, and directly without.
func runsProgram(args []string, program string, window bool) bool {
	own := []string{program, "run"}
	if !window {
		return slices.Equal(args, own)
	}
	for _, t := range terminals {
		before := append([]string{""}, t.before...)
		if len(args) == len(before)+len(own) && filepath.Base(args[0]) == t.name &&
			slices.Equal(args[1:len(before)], t.before) && slices.Equal(args[len(before):], own) {
			return true
		}
	}
	return false
}

// findTerminal is the first of the terminals installed, by its full path,
// with the arguments that come before the command.
func findTerminal() ([]string, bool) {
	for _, t := range terminals {
		if path, err := exec.LookPath(t.name); err == nil {
			return append([]string{path}, t.before...), true
		}
	}
	return nil, false
}

// terminalNames are the names of the terminals looked for.
func terminalNames() []string {
	names := make([]string, len(terminals))
	for i, t := range terminals {
		names[i] = t.name
	}
	return names
}

// loginProblem is the line for an autostart entry that cannot be changed,
// naming its folder, which is not known when file is "".
func loginProblem(err error, on bool, file string) string {
	folder := ""
	if file != "" {
		folder = filepath.Dir(file)
	}
	return output.LoginNotChanged(err, on, output.LoginHintLinux(folder))
}

// stopAtLogin removes the autostart entry and says whether there was one;
// it returns the problem line when it cannot. A helper the entry started at
// this login goes on running. Where systemd's generator runs the entries, a
// change may take effect only once the user's systemd starts again
// (docs/DESIGN.md).
func stopAtLogin() (wasOn bool, problem string) {
	file, err := autostartFile()
	if err == nil {
		wasOn, err = removeIfThere(file)
	}
	if err != nil {
		return false, loginProblem(err, false, file)
	}
	return wasOn, ""
}
