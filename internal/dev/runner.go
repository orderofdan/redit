package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// A command is one program the dev program runs.
type command struct {
	args []string // the program, then its arguments
	env  []string // extra environment variables, added to the dev program's own
	dir  string   // the folder it runs in, when not the repo's root
}

// runner runs programs. Tests replace it with a fake.
type runner interface {
	// run returns what the program wrote to stdout. What it wrote to stderr is
	// kept out, so a warning cannot spoil output that is parsed, and is shown
	// in the error when the program fails.
	run(ctx context.Context, c command) ([]byte, error)
	lookPath(name string) (string, error)
}

// execRunner runs real programs.
type execRunner struct{}

// waitAfterCancel is how long a cancelled program, and any program it started
// that still holds its output, may take to finish before the run gives up.
const waitAfterCancel = 5 * time.Second

func (execRunner) run(ctx context.Context, c command) ([]byte, error) {
	//nolint:gosec // G204: running the configured tools is this program's purpose.
	cmd := exec.CommandContext(ctx, c.args[0], c.args[1:]...)
	cmd.Env = append(os.Environ(), c.env...)
	cmd.Dir = c.dir
	cmd.WaitDelay = waitAfterCancel
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		output := slices.Concat(stdout.Bytes(), stderr.Bytes())
		return stdout.Bytes(), &commandError{args: c.args, env: c.env, output: output, err: err}
	}
	return stdout.Bytes(), nil
}

func (execRunner) lookPath(name string) (string, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return "", fmt.Errorf("look for %s: %w", name, err)
	}
	return path, nil
}

// commandError is a program that failed, with what it printed.
type commandError struct {
	args   []string
	env    []string
	output []byte
	err    error
}

// Error names the program by its file name only: a full path such as
// C:\src\redit\.tools\bin\golangci-lint.exe is long to listen to.
func (e *commandError) Error() string {
	program := strings.TrimSuffix(filepath.Base(e.args[0]), exeSuffix)
	words := append(append(append([]string{}, e.env...), program), e.args[1:]...)
	text := strings.Join(words, " ") + ": " + e.err.Error()
	if out := strings.TrimSpace(string(e.output)); out != "" {
		text += "\n" + out
	}
	return text
}

func (e *commandError) Unwrap() error {
	return e.err
}

// runAll runs commands in order and stops at the first that fails.
func runAll(ctx context.Context, r runner, cmds []command) error {
	for _, c := range cmds {
		if _, err := r.run(ctx, c); err != nil {
			return err
		}
	}
	return nil
}
