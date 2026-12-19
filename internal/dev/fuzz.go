package main

import (
	"context"
	"errors"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// fuzzDuration is how long the pre-push hook fuzzes each target
// (docs/research/go-toolchain.md, step 9).
const fuzzDuration = 10 * time.Second

// fuzzTarget is one fuzz test and its package's folder, as a slash path from
// the repo's root.
type fuzzTarget struct {
	name, dir string
}

// failingInput matches the line go test prints after a fuzz failure, with the
// input's file relative to the package's folder.
var failingInput = regexp.MustCompile(`Failing input written to (\S+)`)

// fuzzCommit fuzzes each target of the commit checked out in dir. A failing
// input is copied into the same place in the working folder, so it can be
// committed with the fix and run as a seed in every test run.
func fuzzCommit(ctx context.Context, e *env, dir string) error {
	targets, err := fuzzTargets(ctx, e, dir)
	if err != nil {
		return err
	}
	for _, target := range targets {
		e.out.line(msgFuzzing(target.name, target.dir))
		args := []string{"go", "test", "-run", "^$", "-fuzz", "^" + target.name + "$"}
		args = append(args, "-fuzztime", fuzzDuration.String(), "./"+target.dir)
		_, err := e.r.run(ctx, command{args: args, dir: dir})
		if err == nil {
			continue
		}
		refused := refuse(e, "fuzzing "+target.name+" in "+target.dir, err)
		switch saved, saveErr := saveFailingInput(dir, target.dir, err); {
		case saveErr != nil:
			e.out.line(msgProblem(saveErr))
		case saved != "":
			e.out.line(msgFuzzInputSaved(saved))
		}
		return refused
	}
	e.out.line(msgPassed("fuzzing of " + plural(len(targets), "target")))
	return nil
}

// fuzzTargets lists the fuzz tests in dir's packages. For each package, the
// output of go test -list holds the matching tests, then a line naming the
// package.
func fuzzTargets(ctx context.Context, e *env, dir string) ([]fuzzTarget, error) {
	module, err := e.r.run(ctx, command{args: []string{"go", "list", "-m"}, dir: dir})
	if err != nil {
		return nil, err
	}
	out, err := e.r.run(
		ctx,
		command{args: []string{"go", "test", "-list", "^Fuzz", "./..."}, dir: dir},
	)
	if err != nil {
		return nil, err
	}
	prefix := strings.TrimSpace(string(module)) + "/"
	var targets []fuzzTarget
	var names []string
	for line := range strings.Lines(string(out)) {
		fields := strings.Fields(line)
		switch {
		case len(fields) == 1 && strings.HasPrefix(fields[0], "Fuzz"):
			names = append(names, fields[0])
		case len(fields) >= 2 && fields[0] == "ok":
			for _, name := range names {
				targets = append(targets, fuzzTarget{name: name, dir: pkgDir(fields[1], prefix)})
			}
			names = nil
		}
	}
	return targets, nil
}

// pkgDir turns a package's import path into its folder from the repo's root;
// the module's own package is the root, ".".
func pkgDir(importPath, modulePrefix string) string {
	if importPath+"/" == modulePrefix {
		return "."
	}
	return strings.TrimPrefix(importPath, modulePrefix)
}

// saveFailingInput copies the input a fuzz failure wrote in the worktree to the
// same place in the working folder, and returns its slash path from the root.
// It returns "" when go test named no file. It fails, rather than copy, when
// the file named is not under the package's testdata/fuzz.
func saveFailingInput(worktree, pkgDir string, fuzzErr error) (string, error) {
	var failed *commandError
	if !errors.As(fuzzErr, &failed) {
		return "", nil
	}
	m := failingInput.FindSubmatch(failed.output)
	if m == nil {
		return "", nil
	}
	rel := path.Join(pkgDir, filepath.ToSlash(string(m[1])))
	if !strings.HasPrefix(rel, path.Join(pkgDir, "testdata", "fuzz")+"/") ||
		!filepath.IsLocal(rel) {
		return "", errors.New(msgFuzzInputElsewhere(rel))
	}
	local := filepath.FromSlash(rel)
	source := filepath.Join(worktree, local)
	data, err := os.ReadFile(source) //nolint:gosec // G304: checked above.
	if err != nil {
		return "", errReading(source, err)
	}
	if err := os.MkdirAll(filepath.Dir(local), 0o750); err != nil {
		return "", errWriting(filepath.Dir(local), err)
	}
	if err := os.WriteFile(local, data, 0o600); err != nil { //nolint:gosec // G703: checked above.
		return "", errWriting(local, err)
	}
	return rel, nil
}
