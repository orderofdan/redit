//go:build !linux && !darwin && !freebsd

package main

import "github.com/orderofdan/redit/internal/output"

// wantVersion is what redit gives on a system that is not a server, whatever
// the arguments.
func wantVersion() (status int, out, errs string) {
	return 1, "", output.NotServerSystem() + "\n"
}
