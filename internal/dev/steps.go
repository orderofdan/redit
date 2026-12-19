package main

import (
	"context"
	"errors"
	"strings"
)

// The systems and release targets verify checks, from docs/DESIGN.md.
var (
	lintSystems  = []string{"windows", "linux", "darwin"}
	buildTargets = []string{
		"linux/amd64", "linux/arm64", "windows/amd64",
		"windows/arm64", "darwin/amd64", "darwin/arm64",
	}
)

// coverProfile is where the tests write coverage for the coverage check.
const coverProfile = ".tools/cover.out"

// runTool returns a check that runs one pinned tool with the given arguments.
func runTool(name string, args ...string) func(context.Context, *env) error {
	return func(ctx context.Context, e *env) error {
		_, err := e.r.run(ctx, command{args: append([]string{toolPath(name)}, args...)})
		return err
	}
}

// lintEachSystem lints once per system. GOOS is set on the built linter only:
// set on `go tool`, it would build a linter for the other system. Linux is
// linted with the e2e build tag, so the file only the end-to-end tests' redit
// builds is linted too; the file it replaces is still linted for the others.
func lintEachSystem(ctx context.Context, e *env) error {
	cmds := make([]command, 0, len(lintSystems))
	for _, goos := range lintSystems {
		args := []string{toolPath(lintTool), "run"}
		if goos == "linux" {
			args = append(args, "--build-tags", "e2e")
		}
		cmds = append(cmds, command{args: append(args, "./..."), env: []string{"GOOS=" + goos}})
	}
	return runAll(ctx, e.r, cmds)
}

// buildEachTarget compiles every package for every release target. With several
// packages, go build writes nothing; it only checks that everything compiles.
func buildEachTarget(ctx context.Context, e *env) error {
	cmds := make([]command, 0, len(buildTargets))
	for _, target := range buildTargets {
		goos, goarch, _ := strings.Cut(target, "/")
		cmds = append(cmds, command{
			args: []string{"go", "build", "./..."},
			env:  []string{"CGO_ENABLED=0", "GOOS=" + goos, "GOARCH=" + goarch},
		})
	}
	return runAll(ctx, e.r, cmds)
}

// runTests returns the test check, with or without the race detector. One go
// test run gives both the race check and the coverage profile. Where the race
// detector needs a C compiler and none is found, Go turns cgo off and -race fails
// without saying why, so the compiler is checked first.
func runTests(race bool) func(context.Context, *env) error {
	return func(ctx context.Context, e *env) error {
		args := []string{"go", "test", "-count=1"}
		var vars []string
		if race {
			args = append(args, "-race")
		}
		if race && raceNeedsCompiler {
			if err := checkCompiler(ctx, e); err != nil {
				return err
			}
			vars = []string{"CGO_ENABLED=1"}
		}
		args = append(args, "-coverprofile="+coverProfile, "-coverpkg=./internal/...", "./...")
		_, err := e.r.run(ctx, command{args: args, env: vars})
		return err
	}
}

// checkCompiler looks for the program go env CC names. CC may carry arguments,
// such as "zig cc", so only its first word is the program.
func checkCompiler(ctx context.Context, e *env) error {
	out, err := e.r.run(ctx, command{args: []string{"go", "env", "CC"}})
	if err != nil {
		return err
	}
	words := strings.Fields(string(out))
	if len(words) == 0 {
		return errors.New(msgNoCompiler("a C compiler"))
	}
	if _, err := e.r.lookPath(words[0]); err != nil {
		return errors.New(msgNoCompiler(words[0]))
	}
	return nil
}
