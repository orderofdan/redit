//go:build unix

package local

import (
	"fmt"
	"os"
)

// makePrivateDir makes a new folder only its owner can use. It fails when the
// folder exists, so a session never shares a folder.
func makePrivateDir(dir string) error {
	if err := os.Mkdir(dir, 0o700); err != nil {
		return fmt.Errorf("make %s: %w", dir, err)
	}
	// The umask may have taken bits away, never added; this makes it exact.
	//nolint:gosec // G302: a folder needs its execute bit to be used.
	if err := os.Chmod(dir, 0o700); err != nil {
		return fmt.Errorf("make %s private: %w", dir, err)
	}
	return nil
}
