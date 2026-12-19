// Package proto is a lint fixture: it imports os, which the purity rule forbids.
package proto

import "os"

// PageSize asks the system for something, which proto may not do.
func PageSize() int {
	return os.Getpagesize()
}
