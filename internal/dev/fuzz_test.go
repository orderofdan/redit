package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestFuzzCommitRunsEveryTarget(t *testing.T) {
	r := &fakeRunner{respond: fuzzListing}
	e, buf := testEnv(r)
	if err := fuzzCommit(t.Context(), e, "/tmp/wt"); err != nil {
		t.Fatal(err)
	}
	if got := r.lines(); !slices.Equal(got, fuzzCommands) {
		t.Errorf("commands:\n%q\nwant:\n%q", got, fuzzCommands)
	}
	for _, c := range r.calls {
		if c.dir != "/tmp/wt" {
			t.Errorf("%q ran in %q, not the worktree", c.args, c.dir)
		}
	}
	if got := outputLines(buf); !slices.Equal(got, fuzzOutput) {
		t.Errorf("output:\n%q\nwant:\n%q", got, fuzzOutput)
	}
}

// fuzzFailure answers like a fuzz run of FuzzDecode that failed and wrote its
// input under the name go test prints, with the system's separator.
func fuzzFailure(name string) func(command) ([]byte, error) {
	failure := "--- FAIL: FuzzDecode\n    Failing input written to " + filepath.FromSlash(
		name,
	) + "\n"
	return failOn("-fuzz ^FuzzDecode$", failure, fuzzListing)
}

// A failing input is copied from the worktree into the working folder, under
// the package's testdata/fuzz, and the push is refused.
func TestFuzzFailureSavesTheInput(t *testing.T) {
	worktree := t.TempDir()
	t.Chdir(t.TempDir())
	writeFile(
		t,
		filepath.Join(worktree, filepath.FromSlash("internal/proto/testdata/fuzz/FuzzDecode/abc")),
		"go test fuzz v1\n",
	)
	r := &fakeRunner{respond: fuzzFailure("testdata/fuzz/FuzzDecode/abc")}
	e, buf := testEnv(r)
	if err := fuzzCommit(t.Context(), e, worktree); !errors.Is(err, errRefused) {
		t.Fatalf("error %v, want a refusal", err)
	}
	saved, err := os.ReadFile(filepath.FromSlash("internal/proto/testdata/fuzz/FuzzDecode/abc"))
	if err != nil || string(saved) != "go test fuzz v1\n" {
		t.Fatalf("the input was not saved: %v", err)
	}
	got := outputLines(buf)
	want := []string{
		"Checking: FuzzDecode in internal/proto by fuzzing for 10 seconds.",
		"Problem: fuzzing FuzzDecode in internal/proto failed.",
	}
	if len(got) < 3 || !slices.Equal(got[:2], want) {
		t.Fatalf("output:\n%q\nwant it to start:\n%q", got, want)
	}
	wantLast := "Saved: the failing input as internal/proto/testdata/fuzz/FuzzDecode/abc. " +
		"Commit it with the fix, so every test run tries it."
	if last := got[len(got)-1]; last != wantLast {
		t.Errorf("last line %q, want %q", last, wantLast)
	}
}

// When the input cannot be copied, the owner is told, rather than losing it
// with the worktree without a word.
func TestFuzzFailureInputMissing(t *testing.T) {
	t.Chdir(t.TempDir())
	r := &fakeRunner{respond: fuzzFailure("testdata/fuzz/FuzzDecode/abc")}
	e, buf := testEnv(r)
	if err := fuzzCommit(t.Context(), e, t.TempDir()); !errors.Is(err, errRefused) {
		t.Fatalf("error %v, want a refusal", err)
	}
	got := outputLines(buf)
	if last := got[len(got)-1]; !strings.HasPrefix(last, "Problem: cannot read ") {
		t.Errorf("last line %q, want it to say the input could not be read", last)
	}
}

// Output that names a file outside the package's testdata/fuzz copies nothing,
// even when the file exists, and says so.
func TestFuzzFailureOutsideTestdata(t *testing.T) {
	worktree := t.TempDir()
	t.Chdir(t.TempDir())
	for _, named := range []string{"../../go.mod", "testdata/../../x", "other/file"} {
		writeFile(t, filepath.Join(worktree, "internal", "proto", filepath.FromSlash(named)), "x")
		failure := &commandError{
			args:   []string{"go"},
			output: []byte("Failing input written to " + named),
		}
		saved, err := saveFailingInput(worktree, "internal/proto", failure)
		if err == nil || saved != "" {
			t.Errorf("%q was saved as %q, error %v", named, saved, err)
		}
	}
	if entries, _ := os.ReadDir("."); len(entries) > 0 {
		t.Errorf("files appeared in the working folder: %v", entries)
	}
}

func TestPkgDir(t *testing.T) {
	t.Parallel()
	prefix := "github.com/orderofdan/redit/"
	if got := pkgDir(
		"github.com/orderofdan/redit/internal/proto",
		prefix,
	); got != "internal/proto" {
		t.Errorf("got %q", got)
	}
	if got := pkgDir("github.com/orderofdan/redit", prefix); got != "." {
		t.Errorf("the module's own package is %q, want .", got)
	}
}
