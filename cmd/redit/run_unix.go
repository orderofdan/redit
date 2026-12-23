//go:build linux || darwin || freebsd

package main

import "github.com/orderofdan/redit/internal/remote"

func run(args []string) int {
	return remote.Main(args)
}
