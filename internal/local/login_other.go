//go:build !windows && !darwin

package local

import "github.com/orderofdan/redit/internal/output"

// loginWindowWay is never said here: loginHere stops login first.
const loginWindowWay = ""

// loginHere says that redit-local login does not work on this system yet
// (RD-4.3.1.4).
func loginHere() string {
	return output.LoginNotHere()
}

// startAtLogin would set redit-local run to start at login; loginHere stops
// login before it.
func startAtLogin(string, bool) string {
	return output.LoginNotHere()
}

// stopAtLogin would stop redit-local run starting at login; loginHere stops
// login before it.
func stopAtLogin() (bool, string) {
	return false, output.LoginNotHere()
}
