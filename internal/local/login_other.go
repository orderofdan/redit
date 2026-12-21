//go:build !windows

package local

import (
	"io"

	"github.com/orderofdan/redit/internal/output"
)

// loginHere says that redit-local login does not work on this system yet
// (RD-4.3.1.3, RD-4.3.1.4).
func loginHere() string {
	return output.LoginNotHere()
}

// startAtLogin would set redit-local run to start at login; loginHere stops
// login before it.
func startAtLogin(string) string {
	return output.LoginNotHere()
}

// stopAtLogin would stop redit-local run starting at login; loginHere stops
// login before it.
func stopAtLogin() (bool, string) {
	return false, output.LoginNotHere()
}

// openWindow opens no window here: a login service or a desktop's autostart
// starts redit-local run in a terminal itself when it should have one.
func openWindow(func()) (io.Writer, error) {
	return nil, nil //nolint:nilnil // no window, and nothing wrong
}
