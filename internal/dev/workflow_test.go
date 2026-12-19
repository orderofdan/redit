package main

import (
	"os"
	"strings"
	"testing"
)

// The CI workflow runs verify on the three systems redit supports, and skips
// commits that only touch docs, Markdown or the backlog: the same files the
// stop hook counts as not code (isCode). There is no YAML parser in the repo,
// so the test pins the workflow's lines.
func TestWorkflowRunsVerifyOnEverySystem(t *testing.T) {
	data, err := os.ReadFile(repoFile(t, ".github", "workflows", "verify.yml"))
	if err != nil {
		t.Fatal(err)
	}
	workflow := string(data)
	for _, line := range []string{
		"os: [ubuntu-latest, windows-latest, macos-latest]",
		"runs-on: ${{ matrix.os }}",
		"go-version-file: go.mod",
		"- run: go run ./internal/dev verify",
	} {
		if !strings.Contains(workflow, line) {
			t.Errorf("the workflow has no line %q", line)
		}
	}
	ignored := "    paths-ignore:\n" +
		"      - \"**.md\"\n" +
		"      - \"docs/**\"\n" +
		"      - \"backlog/**\"\n"
	if got := strings.Count(workflow, ignored); got != 2 {
		t.Errorf("want the same paths-ignore for push and pull_request, found it %d times", got)
	}
	for _, name := range []string{"README.md", "docs/DESIGN.md", "backlog/tasks/rd-1.md"} {
		if isCode(name) {
			t.Errorf("the stop hook counts %s as code, but the workflow ignores it", name)
		}
	}
}
