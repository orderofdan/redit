//go:build !windows && !darwin

package local

import (
	"os"
	"os/exec"
	"path/filepath"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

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
	args := []string{program, "run"}
	if window {
		term, ok := findTerminal()
		if !ok {
			return output.LoginNoTerminal(terminalNames())
		}
		args = append(term, args...)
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
