package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeRunner records the commands it is asked to run and answers through
// respond; a nil respond means every command succeeds with no output.
type fakeRunner struct {
	calls   []command
	respond func(c command) ([]byte, error)
	missing map[string]bool // programs lookPath does not find
}

func (f *fakeRunner) run(_ context.Context, c command) ([]byte, error) {
	f.calls = append(f.calls, c)
	if f.respond == nil {
		return nil, nil
	}
	return f.respond(c)
}

func (f *fakeRunner) lookPath(name string) (string, error) {
	if f.missing[name] {
		return "", errors.New("not found")
	}
	return "/usr/bin/" + name, nil
}

// lines are the recorded commands as one line each, environment first, with
// the pinned tools' absolute paths shortened to their names.
func (f *fakeRunner) lines() []string {
	toolsPrefix := filepath.Dir(toolPath(lintTool)) + string(filepath.Separator)
	lines := make([]string, 0, len(f.calls))
	for _, c := range f.calls {
		words := append(append([]string{}, c.env...), c.args...)
		for i, w := range words {
			if strings.HasPrefix(w, toolsPrefix) {
				words[i] = strings.TrimSuffix(filepath.Base(w), exeSuffix)
			}
		}
		lines = append(lines, strings.Join(words, " "))
	}
	return lines
}

// Module files as `go mod edit -json` prints them for a correct repo.
var goodModFiles = map[string]string{
	"go.mod": `{"Go":"1.27.0","Toolchain":"go1.27.5"}`,
	"tools/golangci-lint/go.mod": `{"Go":"1.27.0","Toolchain":"go1.27.5","Tool":[` +
		`{"Path":"github.com/golangci/golangci-lint/v2/cmd/golangci-lint"}]}`,
	"tools/go.mod": `{"Go":"1.27.0","Toolchain":"go1.27.5","Tool":[` +
		`{"Path":"golang.org/x/vuln/cmd/govulncheck"},{"Path":"golang.org/x/tools/cmd/deadcode"}]}`,
}

// goodRepo answers like a repo where every check passes.
func goodRepo(c command) ([]byte, error) {
	switch {
	case len(c.args) == 5 && strings.Join(c.args[:4], " ") == "go mod edit -json":
		return []byte(goodModFiles[c.args[4]]), nil
	case c.args[0] == toolPath(deadcodeTool):
		return []byte("null"), nil
	case strings.Join(c.args, " ") == "go env CC":
		return []byte("gcc\n"), nil
	}
	return nil, nil
}

// modFileAnswer wraps a responder so that `go mod edit -json name` prints answer.
func modFileAnswer(
	name, answer string,
	next func(command) ([]byte, error),
) func(command) ([]byte, error) {
	return func(c command) ([]byte, error) {
		if strings.HasSuffix(strings.Join(c.args, " "), "-json "+name) {
			return []byte(answer), nil
		}
		return next(c)
	}
}

// failOn wraps a responder so that commands containing text fail with output;
// with a nil responder, every other command succeeds with no output.
func failOn(text, output string, next func(command) ([]byte, error)) func(command) ([]byte, error) {
	return func(c command) ([]byte, error) {
		if strings.Contains(strings.Join(c.args, " "), text) {
			return []byte(
				output,
			), &commandError{
				args:   c.args,
				output: []byte(output),
				err:    errors.New("exit status 1"),
			}
		}
		if next == nil {
			return nil, nil
		}
		return next(c)
	}
}

// newWorkspace changes into a new temporary folder that looks like the repo to
// the dev program: the tool modules' files and an empty coverage profile.
func newWorkspace(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	writeFile(t, "tools/go.mod", "module tools\n")
	writeFile(t, "tools/go.sum", "")
	writeFile(t, "tools/golangci-lint/go.mod", "module lint\n")
	writeFile(t, "tools/golangci-lint/go.sum", "")
	writeFile(t, coverProfile, "mode: atomic\n")
}

func writeFile(t *testing.T, name, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o750); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G703: tests write only under their temporary folders.
	if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// testEnv is an env with a fake runner, a buffer for output and a clock that
// advances 54 seconds each time it is read.
func testEnv(r *fakeRunner) (*env, *bytes.Buffer) {
	var buf bytes.Buffer
	e := newEnv(strings.NewReader(""), &buf, &buf, r)
	clock := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	e.now = func() time.Time {
		clock = clock.Add(54 * time.Second)
		return clock
	}
	return e, &buf
}

// outputLines splits printed output into lines.
func outputLines(buf *bytes.Buffer) []string {
	return strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
}

// fakeGit answers the git commands the guard runs, for a repo whose changed,
// untracked and staged files are listed; other commands go to next, or succeed.
type fakeGit struct {
	changed, untracked, staged []string
	next                       func(command) ([]byte, error)
}

func (g *fakeGit) respond(c command) ([]byte, error) {
	line := strings.Join(c.args, " ")
	switch {
	case line == "git rev-parse HEAD":
		return []byte("abc123\n"), nil
	case strings.HasPrefix(line, "git diff --name-only -z "):
		return nulList(g.changed), nil
	case line == "git ls-files --others --exclude-standard -z":
		return nulList(g.untracked), nil
	case line == "git diff --cached --name-only --diff-filter=ACMR -z":
		return nulList(g.staged), nil
	case g.next != nil:
		return g.next(c)
	}
	return nil, nil
}

func nulList(names []string) []byte {
	var b []byte
	for _, n := range names {
		b = append(append(b, n...), 0)
	}
	return b
}

// runHook runs one guard hook with the given input and returns its status.
func runHook(t *testing.T, e *env, hook, input string) int {
	t.Helper()
	e.in = strings.NewReader(input)
	return run(t.Context(), []string{"guard", hook}, e)
}

// blockReason reads the reason from a hook's {"decision":"block"} answer; no
// output means the hook let Claude go on.
func blockReason(t *testing.T, output string) string {
	t.Helper()
	if output == "" {
		return ""
	}
	var answer struct{ Decision, Reason string }
	if err := json.Unmarshal([]byte(output), &answer); err != nil || answer.Decision != "block" {
		t.Fatalf("not a block decision (%v): %s", err, output)
	}
	return answer.Reason
}

// fuzzListing answers go list -m and go test -list as for this repo, where
// only internal/proto has fuzz tests.
func fuzzListing(c command) ([]byte, error) {
	switch strings.Join(c.args, " ") {
	case "go list -m":
		return []byte("github.com/orderofdan/redit\n"), nil
	case "go test -list ^Fuzz ./...":
		return []byte("?   \tgithub.com/orderofdan/redit/cmd/redit\t[no test files]\n" +
			"ok  \tgithub.com/orderofdan/redit/internal/dev\t1.0s\n" +
			"FuzzDecode\nFuzzHelperHandshake\n" +
			"ok  \tgithub.com/orderofdan/redit/internal/proto\t0.9s\n"), nil
	}
	return nil, nil
}

// fuzzCommands and fuzzOutput are what fuzzing a commit runs and prints when
// fuzzListing answers and every target passes.
var (
	fuzzCommands = []string{
		"go list -m",
		"go test -list ^Fuzz ./...",
		"go test -run ^$ -fuzz ^FuzzDecode$ -fuzztime 10s ./internal/proto",
		"go test -run ^$ -fuzz ^FuzzHelperHandshake$ -fuzztime 10s ./internal/proto",
	}
	fuzzOutput = []string{
		"Checking: FuzzDecode in internal/proto by fuzzing for 10 seconds.",
		"Checking: FuzzHelperHandshake in internal/proto by fuzzing for 10 seconds.",
		"OK: fuzzing of 2 targets.",
	}
)
