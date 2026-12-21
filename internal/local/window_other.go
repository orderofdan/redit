//go:build !windows

package local

import "io"

// openWindow opens no window here: what starts redit-local run at login
// starts it in a terminal itself when login = "window".
func openWindow(func()) (io.Writer, error) {
	return nil, nil //nolint:nilnil // no window, and nothing wrong
}
