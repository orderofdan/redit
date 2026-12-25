//go:build !linux && !darwin && !freebsd

package remote

import (
	"os"
	"time"
)

// setModified sets the modification time by the file's name, on systems
// redit does not run on; this version lets the package build and test
// elsewhere.
func setModified(f timedFile, t time.Time) error {
	return os.Chtimes(f.Name(), time.Time{}, t) //nolint:wrapcheck // the caller ignores it.
}
