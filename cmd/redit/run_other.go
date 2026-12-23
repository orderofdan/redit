//go:build !linux && !darwin && !freebsd

package main

import "github.com/orderofdan/redit/internal/output"

// run says redit runs on Linux, macOS and FreeBSD servers only; other systems build it so that
// every target compiles.
func run([]string) int {
	_ = output.Say(output.Errors(), output.NotServerSystem())
	return 1
}
