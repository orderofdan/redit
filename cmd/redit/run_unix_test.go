//go:build linux || darwin || freebsd

package main

import (
	"runtime/debug"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// wantVersion is what redit --version gives on a server system: its build,
// read from this same binary, which the test runs as redit. The tests of
// internal/output pin the line's wording.
func wantVersion() (status int, out, errs string) {
	info, _ := debug.ReadBuildInfo() // nil for a build without it, as in the child
	return 0, output.Version("redit", core.BuildOf(info)) + "\n", ""
}
