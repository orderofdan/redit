//go:build !windows

package local

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
)

// openWindow opens no window here: what starts redit-local run at login
// starts it in a terminal itself when login = "window".
func openWindow(func()) (io.Writer, error) {
	return nil, nil //nolint:nilnil // no window, and nothing wrong
}

// removeIfThere removes file, when it is there, and says whether it was.
func removeIfThere(file string) (bool, error) {
	err := os.Remove(file)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("remove %s: %w", file, err)
	}
	return true, nil
}
