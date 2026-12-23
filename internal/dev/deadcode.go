package main

import (
	"context"
	"encoding/json/v2"
	"errors"
	"go/build"
	"path/filepath"
	"slices"
	"strings"
)

// deadPackage is one package in deadcode's -json output. The deadcode tool leaves
// out generated functions unless asked, so they need no handling here.
type deadPackage struct {
	Path  string
	Funcs []struct {
		Name     string
		Position struct {
			File string
			Line int
		}
	}
}

// deadFunc is a function deadcode found unreachable, with the systems on which
// it did.
type deadFunc struct {
	file    string // a slash path from the repo's root
	line    int
	name    string
	systems []string
}

// checkDeadCode runs deadcode once per system. A function is dead code when every
// system that compiles its file reports it: a function in x.go used only on
// Windows is reported on Linux but is not dead, and a function in x_linux.go is
// only ever seen on Linux. The deadcode tool exits 0 even when it finds
// something, so its output decides.
func checkDeadCode(ctx context.Context, e *env) error {
	found := map[string]*deadFunc{}
	for _, goos := range allSystems() {
		if err := collectDeadcode(ctx, e.r, goos, found); err != nil {
			return err
		}
	}
	var lines []string
	for _, f := range found {
		dead, err := deadWhereBuilt(f)
		if err != nil {
			return err
		}
		if dead {
			lines = append(lines, msgDeadFunc(f.file, f.line, f.name))
		}
	}
	if len(lines) == 0 {
		return nil
	}
	slices.Sort(lines)
	return errors.New(strings.Join(lines, "\n"))
}

// collectDeadcode runs deadcode for one system and adds what it reports to found.
func collectDeadcode(ctx context.Context, r runner, goos string, found map[string]*deadFunc) error {
	programs := []string{"./cmd/...", "./internal/dev"}
	if !slices.Contains(lintSystems, goos) {
		programs = []string{"./cmd/redit"} // a server system, which runs redit alone
	}
	out, err := r.run(ctx, command{
		args: append([]string{toolPath(deadcodeTool), "-json"}, programs...),
		env:  []string{"GOOS=" + goos},
	})
	if err != nil {
		return err
	}
	var pkgs []deadPackage
	if err := json.Unmarshal(out, &pkgs); err != nil {
		return errReading("the deadcode output", err)
	}
	for _, p := range pkgs {
		for _, fn := range p.Funcs {
			key := p.Path + "." + fn.Name
			if found[key] == nil {
				file := filepath.ToSlash(fn.Position.File)
				found[key] = &deadFunc{file: file, line: fn.Position.Line, name: fn.Name}
			}
			found[key].systems = append(found[key].systems, goos)
		}
	}
	return nil
}

// deadWhereBuilt says whether every system whose build includes the function's
// file reported it; a server system counts only for redit's packages, the
// only ones it analyses.
func deadWhereBuilt(f *deadFunc) (bool, error) {
	dir, name := filepath.Split(filepath.FromSlash(f.file))
	for _, goos := range allSystems() {
		if slices.Contains(f.systems, goos) {
			continue
		}
		if !slices.Contains(lintSystems, goos) && !inServerPackages(f.file) {
			continue // a server system analyses redit's packages only, so it has no say
		}
		bctx := build.Default
		bctx.GOOS = goos
		included, err := bctx.MatchFile(dir, name)
		if err != nil {
			return false, errReading(f.file, err)
		}
		if included {
			return false, nil
		}
	}
	return true, nil
}
