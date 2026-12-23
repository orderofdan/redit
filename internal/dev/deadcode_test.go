package main

import (
	"encoding/json/v2"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// deadJSON is deadcode's -json output for functions, each given as
// "name file:line" with a slash path; paths come out in the system's own form,
// as deadcode prints them.
func deadJSON(t *testing.T, funcs ...string) string {
	t.Helper()
	type position struct {
		File string
		Line int
	}
	type fn struct {
		Name     string
		Position position
	}
	var list []fn
	for _, f := range funcs {
		name, file, _ := strings.Cut(f, " ")
		list = append(list, fn{name, position{filepath.FromSlash(file), 3}})
	}
	out, err := json.Marshal([]struct {
		Path  string
		Funcs []fn
	}{{"example.com/p", list}})
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestCheckDeadCodeReportsWhatIsDeadWhereverItIsBuilt(t *testing.T) {
	newWorkspace(t)
	writeFile(t, "internal/dev/x.go", "package main\n")
	writeFile(t, "internal/dev/x_linux.go", "package main\n")
	perSystem := map[string]string{
		// unused is dead everywhere; windowsOnly is used on Windows; linuxDead
		// lives in x_linux.go, so only the Linux run can see it.
		"GOOS=windows": deadJSON(t, "unused internal/dev/x.go"),
		"GOOS=linux": deadJSON(t, "unused internal/dev/x.go", "windowsOnly internal/dev/x.go",
			"linuxDead internal/dev/x_linux.go"),
		"GOOS=darwin": deadJSON(t, "unused internal/dev/x.go", "windowsOnly internal/dev/x.go"),
		// FreeBSD's run sees only redit's packages, so it reports nothing in
		// internal/dev, and that must not save unused there.
		"GOOS=freebsd": deadJSON(t),
	}
	r := &fakeRunner{
		respond: func(c command) ([]byte, error) { return []byte(perSystem[c.env[0]]), nil },
	}
	e, _ := testEnv(r)
	err := checkDeadCode(t.Context(), e)
	want := []string{
		"internal/dev/x.go:3: unused is never used.",
		"internal/dev/x_linux.go:3: linuxDead is never used.",
	}
	if err == nil || !slices.Equal(strings.Split(err.Error(), "\n"), want) {
		t.Errorf("error %v\nwant %q", err, want)
	}
}

func TestCheckDeadCodePassesWhenNothingIsDead(t *testing.T) {
	t.Parallel()
	r := &fakeRunner{respond: goodRepo}
	e, _ := testEnv(r)
	if err := checkDeadCode(t.Context(), e); err != nil {
		t.Error(err)
	}
	if len(r.calls) != len(allSystems()) {
		t.Errorf("ran deadcode %d times, want once per system", len(r.calls))
	}
}

func TestCheckDeadCodeFailures(t *testing.T) {
	t.Run("deadcode fails", func(t *testing.T) {
		e, _ := testEnv(&fakeRunner{respond: failOn("deadcode", "load error", goodRepo)})
		if err := checkDeadCode(t.Context(), e); err == nil {
			t.Error("no error")
		}
	})
	t.Run("bad output", func(t *testing.T) {
		e, _ := testEnv(
			&fakeRunner{respond: func(command) ([]byte, error) { return []byte("[{"), nil }},
		)
		err := checkDeadCode(t.Context(), e)
		if err == nil || !strings.HasPrefix(err.Error(), "cannot read the deadcode output: ") {
			t.Errorf("error %v", err)
		}
	})
	t.Run("file gone", func(t *testing.T) {
		newWorkspace(t)
		out := deadJSON(t, "gone internal/dev/gone.go")
		e, _ := testEnv(&fakeRunner{respond: func(c command) ([]byte, error) {
			if c.env[0] == "GOOS=linux" {
				return []byte(out), nil
			}
			return []byte("null"), nil
		}})
		err := checkDeadCode(t.Context(), e)
		if err == nil || !strings.HasPrefix(err.Error(), "cannot read internal/dev/gone.go: ") {
			t.Errorf("error %v", err)
		}
	})
}
