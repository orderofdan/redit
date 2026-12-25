//go:build linux || darwin || freebsd

package remote

import (
	"os"
	"testing"
)

// keptOpen keeps a test's file open until the test ends, to put under a
// fakeFile, since FreeBSD removes a created file through its descriptor
// (RD-107).
func keptOpen(t *testing.T, f *os.File) *os.File {
	t.Helper()
	t.Cleanup(func() { _ = f.Close() })
	return f
}
