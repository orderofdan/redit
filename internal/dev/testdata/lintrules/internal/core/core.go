// Package core is a lint fixture: it imports os, which the purity rule forbids.
package core

import "os"

// PageSize asks the system for something, which core may not do.
func PageSize() int {
	return os.Getpagesize()
}
