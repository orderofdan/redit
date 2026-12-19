//go:build !windows && !darwin

package local

import (
	"fmt"
	"os"
	"path/filepath"
)

// SessionsRoot is where session folders live: $XDG_STATE_HOME/redit/sessions,
// by default ~/.local/state/redit/sessions (docs/DESIGN.md).
func SessionsRoot() (string, error) {
	if state := os.Getenv("XDG_STATE_HOME"); filepath.IsAbs(state) {
		return filepath.Join(state, "redit", "sessions"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find the home folder: %w", err)
	}
	return filepath.Join(home, ".local", "state", "redit", "sessions"), nil
}
