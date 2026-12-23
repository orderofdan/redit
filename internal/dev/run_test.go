package main

import (
	"context"
	"slices"
	"strings"
	"testing"
)

func TestRunRefusesUnknownCommands(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{
		nil,
		{"check"},
		{"verify", "--slow"},
		{"verify", "extra"},
		{"setup", "extra"},
		{"guard"},
		{"guard", "stop", "extra"},
	} {
		r := &fakeRunner{}
		e, buf := testEnv(r)
		if status := run(t.Context(), args, e); status != 1 {
			t.Errorf("run(%q) = %d, want 1", args, status)
		}
		if got := buf.String(); got != msgUsage+"\n" {
			t.Errorf("run(%q) printed %q", args, got)
		}
		if len(r.calls) > 0 {
			t.Errorf("run(%q) ran %q", args, r.lines())
		}
	}
}

func TestGuardRefusesUnknownHooks(t *testing.T) {
	t.Parallel()
	e, buf := testEnv(&fakeRunner{})
	if status := run(t.Context(), []string{"guard", "post-commit"}, e); status != 1 {
		t.Errorf("status %d, want 1", status)
	}
	if got := buf.String(); got != msgUnknownHook+"\n" {
		t.Errorf("printed %q", got)
	}
}

// The full verify runs every step of docs/research/go-toolchain.md in order.
func TestVerifyRunsEveryCheckInOrder(t *testing.T) {
	newWorkspace(t)
	r := &fakeRunner{respond: goodRepo}
	e, buf := testEnv(r)
	if status := run(t.Context(), []string{"verify"}, e); status != 0 {
		t.Fatalf("status %d, output:\n%s", status, buf)
	}
	want := []string{
		"go build -modfile=tools/golangci-lint/go.mod -o .tools/bin/ " +
			"github.com/golangci/golangci-lint/v2/cmd/golangci-lint",
		"go build -modfile=tools/go.mod -o .tools/bin/ " +
			"golang.org/x/tools/cmd/deadcode golang.org/x/vuln/cmd/govulncheck",
		"go mod tidy -diff",
		"go -C tools/golangci-lint mod tidy -diff",
		"go -C tools mod tidy -diff",
		"go mod verify",
		"go mod edit -json go.mod",
		"go mod edit -json tools/golangci-lint/go.mod",
		"go mod edit -json tools/go.mod",
		"golangci-lint config verify",
		"golangci-lint fmt --diff ./...",
		"GOOS=windows golangci-lint run ./...",
		"GOOS=linux golangci-lint run --build-tags e2e ./...",
		"GOOS=darwin golangci-lint run ./...",
		"GOOS=freebsd golangci-lint run ./cmd/redit/... ./internal/remote/... ./internal/core/... ./internal/proto/... ./internal/output/... ./internal/idle/...",
		"CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build ./...",
		"CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build ./...",
		"CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build ./...",
		"CGO_ENABLED=0 GOOS=windows GOARCH=arm64 go build ./...",
		"CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build ./...",
		"CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build ./...",
		"CGO_ENABLED=0 GOOS=freebsd GOARCH=amd64 go build ./cmd/redit/... ./internal/remote/... ./internal/core/... ./internal/proto/... ./internal/output/... ./internal/idle/...",
		"CGO_ENABLED=0 GOOS=freebsd GOARCH=arm64 go build ./cmd/redit/... ./internal/remote/... ./internal/core/... ./internal/proto/... ./internal/output/... ./internal/idle/...",
	}
	want = append(want, raceTestCommands()...)
	want = append(want,
		"GOOS=windows deadcode -json ./cmd/... ./internal/dev",
		"GOOS=linux deadcode -json ./cmd/... ./internal/dev",
		"GOOS=darwin deadcode -json ./cmd/... ./internal/dev",
		"GOOS=freebsd deadcode -json ./cmd/redit",
		"govulncheck ./...",
	)
	if got := r.lines(); !slices.Equal(got, want) {
		t.Errorf("commands:\n%q\nwant:\n%q", got, want)
	}
	wantOutput := []string{
		"Building: the pinned tools, which takes a minute or two the first time.",
		"OK: pinned tools.",
		"OK: module files.",
		"OK: lint configuration.",
		"OK: formatting.",
		"OK: lint for windows, linux, darwin, freebsd.",
		"OK: builds for linux/amd64, linux/arm64, windows/amd64, windows/arm64, darwin/amd64, darwin/arm64, " +
			"freebsd/amd64, freebsd/arm64.",
		"OK: tests with the race detector.",
		"Skipped: the coverage minimum for internal/core, which has no code yet.",
		"Skipped: the coverage minimum for internal/proto, which has no code yet.",
		"OK: coverage.",
		"OK: dead code.",
		"OK: vulnerabilities.",
		"OK: verify passed, 10 checks in 54 seconds.",
	}
	if got := outputLines(buf); !slices.Equal(got, wantOutput) {
		t.Errorf("output:\n%q\nwant:\n%q", got, wantOutput)
	}
}

// --fast leaves out the race detector, dead code and vulnerabilities.
func TestVerifyFastSkipsSlowChecks(t *testing.T) {
	newWorkspace(t)
	r := &fakeRunner{respond: goodRepo}
	e, buf := testEnv(r)
	if status := run(t.Context(), []string{"verify", "--fast"}, e); status != 0 {
		t.Fatalf("status %d, output:\n%s", status, buf)
	}
	for _, line := range r.lines() {
		for _, slow := range []string{"-race", "go env CC", "deadcode -json", "govulncheck ./..."} {
			if strings.Contains(line, slow) {
				t.Errorf("--fast ran %q", line)
			}
		}
	}
	got := outputLines(buf)
	want := "OK: verify passed, 8 checks in 54 seconds, without the race detector, " +
		"dead code and vulnerability checks."
	if got[len(got)-1] != want {
		t.Errorf("last line %q, want %q", got[len(got)-1], want)
	}
}

// A failing check stops verify, shows what failed, and ends with the verdict.
func TestVerifyStopsAtFirstFailure(t *testing.T) {
	newWorkspace(t)
	r := &fakeRunner{respond: failOn("fmt --diff", "diff internal/dev/x.go", goodRepo)}
	e, buf := testEnv(r)
	if status := run(t.Context(), []string{"verify"}, e); status != 1 {
		t.Fatalf("status %d, want 1", status)
	}
	got := outputLines(buf)
	want := []string{
		"Building: the pinned tools, which takes a minute or two the first time.",
		"OK: pinned tools.",
		"OK: module files.",
		"OK: lint configuration.",
		"Problem: formatting failed.",
	}
	if !slices.Equal(got[:5], want) {
		t.Errorf("output starts:\n%q\nwant:\n%q", got[:5], want)
	}
	if last := got[len(got)-1]; last != "Problem: verify stopped at formatting." {
		t.Errorf("last line %q", last)
	}
	if !strings.Contains(buf.String(), "diff internal/dev/x.go") {
		t.Errorf("output does not show the tool's output:\n%s", buf)
	}
	for _, line := range r.lines() {
		if strings.Contains(line, "run ./...") {
			t.Errorf("ran %q after the failure", line)
		}
	}
}

// Ctrl+C ends verify with a Cancelled verdict, not a failure.
func TestVerifyCancelled(t *testing.T) {
	newWorkspace(t)
	ctx, cancel := context.WithCancel(t.Context())
	r := &fakeRunner{respond: func(c command) ([]byte, error) {
		if strings.Contains(strings.Join(c.args, " "), "config verify") {
			cancel()
			return nil, &commandError{args: c.args, err: context.Canceled}
		}
		return goodRepo(c)
	}}
	e, buf := testEnv(r)
	if status := run(ctx, []string{"verify"}, e); status != 1 {
		t.Fatalf("status %d, want 1", status)
	}
	got := outputLines(buf)
	if last := got[len(got)-1]; last != "Cancelled: verify stopped at lint configuration." {
		t.Errorf("last line %q", last)
	}
	if strings.Contains(buf.String(), "Problem:") {
		t.Errorf("a cancel is reported as a problem:\n%s", buf)
	}
}

// failingWriter fails every write, like a closed stdout.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errBoom }

func TestRunFailsWhenOutputCannotBeWritten(t *testing.T) {
	newWorkspace(t)
	e := newEnv(
		strings.NewReader(""),
		failingWriter{},
		failingWriter{},
		&fakeRunner{respond: goodRepo},
	)
	if status := run(t.Context(), []string{"verify", "--fast"}, e); status != 1 {
		t.Errorf("status %d, want 1", status)
	}
}
