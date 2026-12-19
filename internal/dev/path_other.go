//go:build !windows

package main

// nativePath returns the path unchanged: only Windows has Git Bash paths.
func nativePath(path string) string {
	return path
}
