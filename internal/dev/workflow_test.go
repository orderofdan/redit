package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// There is no YAML parser in the repo, so these tests pin the CI workflow's
// lines.

func readWorkflow(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(repoFile(t, ".github", "workflows", "verify.yml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// The CI workflow runs verify on the three systems redit supports.
func TestWorkflowRunsVerifyOnEverySystem(t *testing.T) {
	workflow := readWorkflow(t)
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
}

// On Linux, the end-to-end tests must find sshd rather than skip.
func TestWorkflowRunsEndToEndOnLinux(t *testing.T) {
	line := "REDIT_TEST_SSHD: ${{ runner.os == 'Linux' && '/usr/sbin/sshd' || '' }}"
	if !strings.Contains(readWorkflow(t), line) {
		t.Errorf("the workflow has no line %q", line)
	}
}

// Pushes and pull requests that only touch docs, Markdown or the backlog do
// not start the workflow: the same files the stop hook counts as not code.
func TestWorkflowSkipsDocsAndBacklog(t *testing.T) {
	ignored := "    paths-ignore:\n" +
		"      - \"**.md\"\n" +
		"      - \"docs/**\"\n" +
		"      - \"backlog/**\"\n"
	if got := strings.Count(readWorkflow(t), ignored); got != 2 {
		t.Errorf("want the same paths-ignore for push and pull_request, found it %d times", got)
	}
	for _, name := range []string{"README.md", "docs/DESIGN.md", "backlog/tasks/rd-1.md"} {
		if isCode(name) {
			t.Errorf("the stop hook counts %s as code, but the workflow ignores it", name)
		}
	}
}

// pinnedAction is a uses: line with a full commit and the version in a comment.
var pinnedAction = regexp.MustCompile(`^\s*- uses: [\w.-]+/[\w.-]+@[0-9a-f]{40} # v\d+(\.\d+)*$`)

// Every action is pinned to a commit, so a moved tag cannot change what runs
// (docs/research/github-actions.md).
func TestWorkflowPinsActionsToCommits(t *testing.T) {
	uses := 0
	for line := range strings.Lines(readWorkflow(t)) {
		line = strings.TrimRight(line, "\r\n")
		if !strings.Contains(line, "uses:") {
			continue
		}
		uses++
		if !pinnedAction.MatchString(line) {
			t.Errorf("not pinned to a commit with its version: %q", line)
		}
	}
	if uses == 0 {
		t.Error("the workflow uses no actions; the test reads the wrong file")
	}
}
