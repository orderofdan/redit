// Command dev runs redit's own checks, as go run ./internal/dev verify, and the
// guard behind Claude Code's and git's hooks. The steps and their reasons are in
// docs/research/go-toolchain.md, docs/research/claude-code-setup.md and decision 0007.
package main

import (
	"context"
	"os"
	"os/signal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	status := run(ctx, os.Args[1:], newEnv(os.Stdin, os.Stdout, os.Stderr, execRunner{}))
	stop()
	os.Exit(status)
}
