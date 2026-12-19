package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

var errBoom = errors.New("exit status 1")

func TestExecRunnerRunsPrograms(t *testing.T) {
	t.Parallel()
	out, err := execRunner{}.run(t.Context(), command{
		args: []string{"go", "env", "GOARCH"},
		env:  []string{"GOARCH=arm64"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(out)); got != "arm64" {
		t.Errorf("output %q, want arm64: the extra environment was not passed", got)
	}
}

// TestHelperProcess is not a real test: the runner tests start this test binary
// as a program that writes to stdout and stderr and exits as asked.
func TestHelperProcess(t *testing.T) {
	if os.Getenv("REDIT_DEV_HELPER") == "" {
		t.Skip("only runs as a program started by the runner tests")
	}
	_, outErr := fmt.Fprint(os.Stdout, "result")
	_, errErr := fmt.Fprint(os.Stderr, "warning")
	if outErr != nil || errErr != nil || os.Getenv("REDIT_DEV_HELPER") == "fail" {
		os.Exit(3)
	}
	os.Exit(0)
}

// helperCommand runs TestHelperProcess as a program.
func helperCommand(mode string) command {
	return command{
		args: []string{os.Args[0], "-test.run=^TestHelperProcess$"},
		env:  []string{"REDIT_DEV_HELPER=" + mode},
	}
}

// Output that is parsed must not contain warnings from stderr; a failure shows
// both.
func TestExecRunnerKeepsStderrApart(t *testing.T) {
	t.Parallel()
	out, err := execRunner{}.run(t.Context(), helperCommand("succeed"))
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != "result" {
		t.Errorf("output %q, want only stdout", out)
	}
	out, err = execRunner{}.run(t.Context(), helperCommand("fail"))
	if string(out) != "result" {
		t.Errorf("output %q, want only stdout", out)
	}
	if err == nil || !strings.HasSuffix(err.Error(), "exit status 3\nresultwarning") {
		t.Errorf("error %v does not show stdout and stderr", err)
	}
}

func TestExecRunnerReportsFailures(t *testing.T) {
	t.Parallel()
	_, err := execRunner{}.run(t.Context(), command{args: []string{"go", "no-such-command"}})
	if _, ok := errors.AsType[*commandError](err); !ok {
		t.Fatalf("error %v is not a commandError", err)
	}
	if _, ok := errors.AsType[*exec.ExitError](err); !ok {
		t.Errorf("error %v does not unwrap to the exit error", err)
	}
	if !strings.HasPrefix(err.Error(), "go no-such-command: exit status") ||
		!strings.Contains(err.Error(), "no-such-command") {
		t.Errorf("error %q does not name the command and its output", err)
	}
}

func TestExecRunnerLookPath(t *testing.T) {
	t.Parallel()
	if _, err := (execRunner{}).lookPath("go"); err != nil {
		t.Errorf("go not found: %v", err)
	}
	if _, err := (execRunner{}).lookPath("no-such-program-for-redit"); err == nil {
		t.Error("found a program that does not exist")
	}
}

func TestCommandErrorText(t *testing.T) {
	t.Parallel()
	tests := []struct {
		err  *commandError
		want string
	}{
		{
			&commandError{args: []string{"go", "build"}, env: []string{"GOOS=linux"}, err: errBoom},
			"GOOS=linux go build: exit status 1",
		},
		{
			&commandError{args: []string{"lint"}, output: []byte("  a.go:1: bad\n"), err: errBoom},
			"lint: exit status 1\na.go:1: bad",
		},
		{
			&commandError{args: []string{toolPath(lintTool), "fmt"}, err: errBoom},
			"golangci-lint fmt: exit status 1",
		},
	}
	for _, tt := range tests {
		if got := tt.err.Error(); got != tt.want {
			t.Errorf("got %q, want %q", got, tt.want)
		}
	}
}
