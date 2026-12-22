//go:build !windows && !darwin

package local

import (
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// anEditor is a settings line naming an editor, which a system without a
// desktop, such as WSL or CI, does not have on its own; login on refuses
// settings without one, as run does.
const anEditor = "editor_command = ['true']\n"

// fakeTerminals puts programs with the names given in a folder of their own
// and makes it the only one on PATH, and gives the folder.
func fakeTerminals(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range names {
		//nolint:gosec // G306: a fake program must be runnable.
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	return dir
}

// redit-local login on writes an autostart entry that runs redit-local run,
// or for login = "window" runs it in the first terminal found, and login
// off removes it, saying when there was none.
func TestLoginOnLinux(t *testing.T) {
	placesIn(t)
	loginInTemp(t)
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	file, err := autostartFile()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(
		os.Getenv("XDG_CONFIG_HOME"),
		"autostart",
		"redit-local.desktop",
	); file != want {
		t.Errorf("the autostart entry is %s, want %s", file, want)
	}
	settings := settingsFileIn(t)
	writeFiles(t, map[string]string{settings: anEditor})
	loginSays(t, "off", exitOK, output.LoginOff(false))
	loginSays(t, "on", exitOK, output.LoginOn(false, settings, output.LoginWindowLinux))
	checkLoginFile(t, file, core.AutostartEntry([]string{program, "run"}))
	writeFiles(t, map[string]string{settings: anEditor + "login = 'window'\n"})
	terms := fakeTerminals(t, "konsole", "gnome-terminal")
	loginSays(t, "on", exitOK, output.LoginOn(true, settings, output.LoginWindowLinux))
	checkLoginFile(
		t,
		file,
		core.AutostartEntry([]string{filepath.Join(terms, "gnome-terminal"), "--", program, "run"}),
	)
	loginSays(t, "off", exitOK, output.LoginOff(true))
	if there(file) {
		t.Error("the autostart entry stayed after login off")
	}
	loginSays(t, "off", exitOK, output.LoginOff(false))
}

// login = "window" uses the first terminal of the list that is installed,
// with its own way of taking the command, as each one's documentation or
// source says,
// and says when none is.
func TestFindTerminal(t *testing.T) {
	for i, want := range [][]string{
		{"xdg-terminal-exec"},
		{"x-terminal-emulator", "-e"},
		{"gnome-terminal", "--"},
		{"ptyxis", "--"},
		{"kgx", "--"},
		{"konsole", "-e"},
		{"xfce4-terminal", "-x"},
		{"mate-terminal", "-x"},
	} {
		dir := fakeTerminals(t, terminalNames()[i:]...)
		want[0] = filepath.Join(dir, want[0])
		if got, ok := findTerminal(); !ok || !slices.Equal(got, want) {
			t.Errorf("found %q, %v; want %q", got, ok, want)
		}
	}
	placesIn(t)
	loginInTemp(t)
	fakeTerminals(t)
	writeFiles(t, map[string]string{settingsFileIn(t): anEditor + "login = 'window'\n"})
	loginSays(t, "on", exitFailed, output.LoginNoTerminal(terminalNames()))
	if file, _ := autostartFile(); there(file) {
		t.Error("login on wrote an entry without a terminal")
	}
}

// An autostart folder that cannot be written is said, with its cause and
// the folder to check, for login on and off.
func TestLoginNotChangedLinux(t *testing.T) {
	placesIn(t)
	loginInTemp(t)
	file, err := autostartFile()
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(
		t,
		map[string]string{filepath.Dir(file): "a file in the way", settingsFileIn(t): anEditor},
	)
	hint := output.LoginHintLinux(filepath.Dir(file))
	loginSays(t, "on", exitFailed, output.LoginNotChanged(syscall.ENOTDIR, true, hint))
	loginSays(t, "off", exitFailed, output.LoginNotChanged(syscall.ENOTDIR, false, hint))
	guardLogin()
	loginSays(
		t,
		"off",
		exitFailed,
		output.LoginNotChanged(errNoLoginRoot, false, output.LoginHintLinux("")),
	)
}

// What starts redit-local run at login is off, what login on wrote, stale
// once the login setting or the program changed, still good when other
// terminals come or go, and switched off by the desktop.
func TestLoginNowLinux(t *testing.T) {
	placesIn(t)
	loginInTemp(t)
	fakeTerminals(t, "konsole")
	loginNowIs(t, "/opt/redit-local", true, loginOff)
	if problem := startAtLogin("/opt/redit-local", true); problem != "" {
		t.Fatal(problem)
	}
	loginNowIs(t, "/opt/redit-local", true, loginCurrent)
	loginNowIs(t, "/opt/redit-local", false, loginStale)
	loginNowIs(t, "/usr/bin/redit-local", true, loginStale)
	// A terminal earlier in the list installed since keeps the entry good.
	fakeTerminals(t, "gnome-terminal", "konsole")
	loginNowIs(t, "/opt/redit-local", true, loginCurrent)
	fakeTerminals(t)
	loginNowIs(t, "/opt/redit-local", true, loginCurrent)
	// The desktop's startup settings switch an entry off with Hidden=true.
	file, err := autostartFile()
	if err != nil {
		t.Fatal(err)
	}
	text, err := os.ReadFile(file) //nolint:gosec // G304: the test's own file.
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, map[string]string{file: string(text) + "Hidden=true\n"})
	loginNowIs(t, "/opt/redit-local", true, loginSwitchedOff)
}
