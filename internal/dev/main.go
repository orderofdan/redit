// Command dev runs redit's own checks, as go run ./internal/dev verify. The
// steps and their reasons are in docs/research/go-toolchain.md and decision 0007.
package main

import (
	"context"
	"os"
	"os/signal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	status := run(ctx, os.Args[1:], newEnv(os.Stdout, execRunner{}))
	stop()
	os.Exit(status)
}
