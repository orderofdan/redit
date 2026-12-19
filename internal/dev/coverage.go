package main

import (
	"context"
	"errors"
	"os"
	"path"
	"strconv"
	"strings"
)

// modulePath is the root module's path, which coverage profiles use.
const modulePath = "github.com/orderofdan/redit"

// coverageMinimums are the packages, named from the module's root, that are held
// to a minimum statement coverage (.claude/rules/tests.md).
var coverageMinimums = []struct {
	pkg     string
	percent float64
}{
	{"internal/core", 90},
	{"internal/proto", 90},
}

// checkCoverage reads the profile the tests wrote and fails when a package with a
// minimum covers less. A package that does not exist yet is reported as skipped.
// The profile is always fresh: this check runs only after go test has passed and
// rewritten it.
func checkCoverage(_ context.Context, e *env) error {
	data, err := os.ReadFile(coverProfile)
	if err != nil {
		return errReading(coverProfile, err)
	}
	totals, err := packageCoverage(string(data))
	if err != nil {
		return err
	}
	var problems []string
	for _, m := range coverageMinimums {
		total, ok := totals[modulePath+"/"+m.pkg]
		if !ok {
			e.out.line(msgSkipped(msgNoCodeYet(m.pkg)))
			continue
		}
		if p := total.percent(); p < m.percent {
			problems = append(problems, msgCoverageLow(m.pkg, p, m.percent))
		}
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "\n"))
	}
	return nil
}

// statements counts a package's statements and how many of them ran.
type statements struct{ total, covered int }

func (s statements) percent() float64 {
	if s.total == 0 {
		return 100
	}
	return 100 * float64(s.covered) / float64(s.total)
}

// packageCoverage totals a coverage profile per package. With -coverpkg, the
// same block appears once per test binary, so blocks are merged first: a block
// counts as covered when any test binary ran it.
func packageCoverage(profile string) (map[string]statements, error) {
	type block struct {
		pkg     string
		stmts   int
		covered bool
	}
	blocks := map[string]block{}
	lines := strings.Split(strings.TrimSpace(profile), "\n")
	for _, line := range lines[1:] {
		pb, err := parseProfileLine(line)
		if err != nil {
			return nil, err
		}
		file, _, _ := strings.Cut(pb.pos, ":")
		seen := blocks[pb.pos]
		blocks[pb.pos] = block{
			pkg:     path.Dir(file),
			stmts:   pb.stmts,
			covered: seen.covered || pb.count > 0,
		}
	}
	totals := map[string]statements{}
	for _, b := range blocks {
		t := totals[b.pkg]
		t.total += b.stmts
		if b.covered {
			t.covered += b.stmts
		}
		totals[b.pkg] = t
	}
	return totals, nil
}

// profileBlock is one line of a coverage profile: a block of statements and how
// often it ran.
type profileBlock struct {
	pos   string
	stmts int
	count int
}

// parseProfileLine splits "file.go:1.2,3.4 5 6" into a profileBlock.
func parseProfileLine(line string) (profileBlock, error) {
	bad := errors.New(msgBadProfileLine(line))
	fields := strings.Fields(line)
	if len(fields) != 3 {
		return profileBlock{}, bad
	}
	stmts, err := strconv.Atoi(fields[1])
	if err != nil {
		return profileBlock{}, bad
	}
	count, err := strconv.Atoi(fields[2])
	if err != nil {
		return profileBlock{}, bad
	}
	return profileBlock{pos: fields[0], stmts: stmts, count: count}, nil
}
