//go:build !unix

package remote

import (
	"io/fs"
	"os"
)

// ownedByMe says whether the user running redit owns a file. Windows, where
// this version builds for tests, has no Unix owners, so every file counts.
func ownedByMe(fs.FileInfo) bool {
	return true
}

// ownedBy says whether the user with that ID owns a file; on Windows every
// file counts, as for ownedByMe.
func ownedBy(fs.FileInfo, int) bool {
	return true
}

// plainReplacement says whether a file put in place of the one redit read
// is as an editor's save leaves it; Windows, where redit only builds and
// tests, has no Unix owners, so every file counts.
func plainReplacement(fs.FileInfo, fs.FileInfo) bool {
	return true
}

// oneName says whether a file has a single name; on Windows, where redit
// only builds and tests, every file counts.
func oneName(fs.FileInfo) bool {
	return true
}

// openKey opens a key file; Windows, where this version only builds for
// tests, has no pipes or links in the way the Unix version guards against.
func openKey(file string) (*os.File, error) {
	return os.Open(file) //nolint:gosec,wrapcheck // G304: as on Unix; readKey wraps it.
}

// noFollow is nothing on Windows, where redit only builds and tests; the
// link check before the open still refuses one.
const noFollow = 0

// private says whether only its owner can read a file. Windows keeps that in
// access lists, not modes, so every file counts here, where redit only builds
// and tests.
func private(fs.FileInfo) bool {
	return true
}
