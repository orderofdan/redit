package local

import (
	"fmt"
	"os"
	"path/filepath"
)

// SessionsRoot is where session folders live:
// ~/Library/Application Support/redit/sessions (docs/DESIGN.md).
func SessionsRoot() (string, error) {
	dir, err := os.UserConfigDir() // ~/Library/Application Support on macOS
	if err != nil {
		return "", fmt.Errorf("find the application support folder: %w", err)
	}
	return filepath.Join(dir, "redit", "sessions"), nil
}
