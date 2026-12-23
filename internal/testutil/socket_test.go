//go:build unix

package testutil

import (
	"os"
	"strings"
	"testing"
)

// SocketDir makes a private folder under /tmp, short enough for a socket's
// path on macOS, and removes it when its test ends.
func TestSocketDir(t *testing.T) {
	var dir string
	t.Run("made", func(t *testing.T) {
		dir = SocketDir(t)
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() || info.Mode().Perm() != 0o700 ||
			!strings.HasPrefix(dir, "/tmp/redit-") || len(dir) > 40 {
			t.Errorf("SocketDir gave %q: %v, %v", dir, info, err)
		}
	})
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("%s is still there after its test: %v", dir, err)
	}
}
