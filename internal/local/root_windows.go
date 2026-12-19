package local

import (
	"fmt"
	"os"
	"path/filepath"
)

// SessionsRoot is where session folders live: %LOCALAPPDATA%\redit\sessions,
// which is per user, stays on this computer and is not swept by temp cleaners (docs/DESIGN.md).
func SessionsRoot() (string, error) {
	dir, err := os.UserCacheDir() // %LOCALAPPDATA% on Windows
	if err != nil {
		return "", fmt.Errorf("find the local application data folder: %w", err)
	}
	return filepath.Join(dir, "redit", "sessions"), nil
}
