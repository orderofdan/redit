//go:build !unix

package remote

import (
	"io/fs"
	"os"
)

// lockFile takes no lock outside Unix, where redit only builds and tests.
func lockFile(*os.File, bool) error {
	return nil
}

// fileID is nothing outside Unix, where redit only builds and tests.
func fileID(fs.FileInfo) (dev, inode uint64) {
	return 0, 0
}

// syncFolder does nothing outside Unix, where redit only builds and tests.
func syncFolder(string) {}
