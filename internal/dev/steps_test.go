package main

import (
	"slices"
	"strings"
	"testing"
)

// raceTestCommands are the commands the race test check runs on this system.
func raceTestCommands() []string {
	test := "go test -count=1 -race -coverprofile=.tools/cover.out -coverpkg=./internal/... ./..."
	if !raceNeedsCompiler {
		return []string{test}
	}
	return []string{"go env CC", "CGO_ENABLED=1 " + test}
}

func TestRaceTestsNeedACompiler(t *testing.T) {
	t.Parallel()
	if !raceNeedsCompiler {
		t.Skip("the race detector needs no C compiler on this system")
	}
	tests := []struct {
		name    string
		cc      string
		missing string
		want    string
	}{
		{"compiler missing", "gcc\n", "gcc", msgNoCompiler("gcc")},
		{"compiler with arguments", "zig cc\n", "zig", msgNoCompiler("zig")},
		{"no compiler named", "\n", "", msgNoCompiler("a C compiler")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := &fakeRunner{
				respond: func(command) ([]byte, error) { return []byte(tt.cc), nil },
				missing: map[string]bool{tt.missing: true},
			}
			e, _ := testEnv(r)
			err := runTests(true)(t.Context(), e)
			if err == nil || err.Error() != tt.want {
				t.Fatalf("error %v, want %q", err, tt.want)
			}
			if got := r.lines(); !slices.Equal(got, []string{"go env CC"}) {
				t.Errorf("ran %q; the tests must not run without a compiler", got)
			}
		})
	}
}

func TestRaceTestsFailWhenGoEnvFails(t *testing.T) {
	t.Parallel()
	if !raceNeedsCompiler {
		t.Skip("the race detector needs no C compiler on this system")
	}
	r := &fakeRunner{respond: failOn("env CC", "go: broken", goodRepo)}
	e, _ := testEnv(r)
	if err := runTests(true)(t.Context(), e); err == nil {
		t.Fatal("no error")
	}
	if len(r.calls) != 1 {
		t.Errorf("ran %q after go env failed", r.lines())
	}
}

func TestTestCommands(t *testing.T) {
	t.Parallel()
	tests := []struct {
		race bool
		want []string
	}{
		{
			false,
			[]string{
				"go test -count=1 -coverprofile=.tools/cover.out -coverpkg=./internal/... ./...",
			},
		},
		{true, raceTestCommands()},
	}
	for _, tt := range tests {
		r := &fakeRunner{respond: goodRepo}
		e, _ := testEnv(r)
		if err := runTests(tt.race)(t.Context(), e); err != nil {
			t.Fatal(err)
		}
		if got := r.lines(); !slices.Equal(got, tt.want) {
			t.Errorf("race %v ran %q, want %q", tt.race, got, tt.want)
		}
	}
}

// Each loop of commands stops at the first failure.
func TestLintAndBuildsStopAtFirstFailure(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		check func(e *env) error
		fail  string
	}{
		{"lint", func(e *env) error { return lintEachSystem(t.Context(), e) }, "GOOS=linux"},
		{"builds", func(e *env) error { return buildEachTarget(t.Context(), e) }, "GOOS=windows"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := &fakeRunner{}
			r.respond = func(c command) ([]byte, error) {
				if strings.Contains(strings.Join(c.env, " "), tt.fail) {
					return nil, &commandError{args: c.args, env: c.env, err: errBoom}
				}
				return nil, nil
			}
			e, _ := testEnv(r)
			err := tt.check(e)
			if err == nil || !strings.Contains(err.Error(), tt.fail) {
				t.Fatalf("error %v does not name %s", err, tt.fail)
			}
			if last := r.lines()[len(r.calls)-1]; !strings.Contains(last, tt.fail) {
				t.Errorf("went on after the failure, up to %q", last)
			}
		})
	}
}
