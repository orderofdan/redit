//go:build !unix

package remote

import "io/fs"

// ownedByMe says whether the user running redit owns a file. Windows, where
// this version builds for tests, has no Unix owners, so every file counts.
func ownedByMe(fs.FileInfo) bool {
	return true
}
