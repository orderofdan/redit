//go:build !linux && !darwin && !freebsd

package remote

import (
	"os"
	"testing"
)

// keptOpen closes a test's file at once and gives none to put under a
// fakeFile, since Windows removes no open file.
func keptOpen(_ *testing.T, f *os.File) *os.File {
	_ = f.Close() // read only
	return nil
}
