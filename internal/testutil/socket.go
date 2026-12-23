//go:build unix

package testutil

import (
	"os"
	"testing"
)

// SocketDir is a new folder for sockets, readable only by the user and
// removed when the test ends. It is under /tmp rather than t.TempDir's
// folder, since macOS allows a socket's path only 103 bytes, and its $TMPDIR
// with a test's name makes more (RD-54, RD-57).
func SocketDir(t *testing.T) string {
	t.Helper()
	//nolint:usetesting // t.TempDir's paths are too long for macOS's sockets.
	dir, err := os.MkdirTemp("/tmp", "redit-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}
