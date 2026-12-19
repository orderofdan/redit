package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// issueLine matches golangci-lint's text output: "path.go:1:2: message (linter)".
var issueLine = regexp.MustCompile(`^(\S+\.go):\d+:\d+: .* \((\w+)\)$`)

// TestLintRules lints the fixture module in testdata/lintrules with the repo's
// own .golangci.yml, to show the owner's rules are enforced: core and proto may
// not touch the system, only the output package prints, and the fake-editor
// pattern in a test passes.
func TestLintRules(t *testing.T) {
	if testing.Short() {
		t.Skip("lints a fixture module, which takes several seconds")
	}
	lint := repoFile(t, toolsDir, lintTool+exeSuffix)
	if _, err := os.Stat(lint); err != nil {
		t.Skip("golangci-lint is not built yet; go run ./internal/dev verify builds it")
	}
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("testdata", "lintrules"))); err != nil {
		t.Fatal(err)
	}
	config := repoFile(t, ".golangci.yml")
	//nolint:gosec // G204: runs the repo's own pinned linter.
	cmd := exec.CommandContext(t.Context(), lint, "run", "--config", config, "./...")
	cmd.Dir = dir
	out, _ := cmd.CombinedOutput() // it exits 1 because it finds issues
	want := []string{
		"internal/core/core.go depguard",
		"internal/proto/proto.go depguard",
		"internal/remote/remote.go forbidigo",
	}
	if got := lintIssues(string(out)); !slices.Equal(got, want) {
		t.Errorf("issues:\n%q\nwant:\n%q\nfull output:\n%s", got, want, out)
	}
}

// repoFile is the absolute path of a file in the repo, from this package's folder.
func repoFile(t *testing.T, parts ...string) string {
	t.Helper()
	path, err := filepath.Abs(filepath.Join(append([]string{"..", ".."}, parts...)...))
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// lintIssues lists "file linter" for each issue, with slash paths, sorted.
func lintIssues(output string) []string {
	var issues []string
	for line := range strings.Lines(output) {
		if m := issueLine.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			issues = append(issues, filepath.ToSlash(m[1])+" "+m[2])
		}
	}
	slices.Sort(issues)
	return issues
}
