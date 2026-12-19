//go:build !linux

package main

import "github.com/orderofdan/redit/internal/output"

// run says redit runs on Linux servers only; other systems build it so that
// every target compiles.
func run([]string) int {
	_ = output.Say(output.Errors(), output.NotLinux())
	return 1
}
