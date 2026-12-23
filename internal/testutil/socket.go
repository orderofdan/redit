//go:build unix

package testutil

import (
	"os"
	"testing"
)

// SocketDir is a new folder for sockets, readable only by the user and
// removed when the test ends, or the test fails. It is under /tmp rather than t.TempDir's
// folder, since macOS allows a socket's path only 103 bytes, and its $TMPDIR
// with a test's name makes more (RD-54, RD-57).
func SocketDir(t *testing.T) string {
	t.Helper()
	//nolint:usetesting // t.TempDir's paths are too long for macOS's sockets.
	dir, err := os.MkdirTemp("/tmp", "redit-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		// As t.TempDir does, a folder that cannot be removed fails the test.
		if err := os.RemoveAll(dir); err != nil {
			t.Errorf("cannot remove %s: %v", dir, err)
		}
	})
	return dir
}
