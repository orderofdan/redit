package main

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// There is no YAML parser in the repo, so these tests pin the lines of the CI
// workflow and of Dependabot's configuration.

func readGitHubFile(t *testing.T, parts ...string) string {
	t.Helper()
	data, err := os.ReadFile(repoFile(t, append([]string{".github"}, parts...)...))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func readWorkflow(t *testing.T) string {
	t.Helper()
	return readGitHubFile(t, "workflows", "verify.yml")
}

// wantLines checks that text, the file named, holds each line.
func wantLines(t *testing.T, name, text string, lines []string) {
	t.Helper()
	for _, line := range lines {
		if !strings.Contains(text, line) {
			t.Errorf("%s has no line %q", name, line)
		}
	}
}

// The CI workflow runs verify on the three systems redit supports.
func TestWorkflowRunsVerifyOnEverySystem(t *testing.T) {
	wantLines(t, "the workflow", readWorkflow(t), []string{
		"os: [ubuntu-latest, windows-latest, macos-latest]",
		"runs-on: ${{ matrix.os }}",
		"go-version-file: go.mod",
		"- run: go run ./internal/dev verify",
	})
}

// On Linux and macOS, the end-to-end tests must find sshd rather than skip
// (RD-57).
func TestWorkflowRunsEndToEnd(t *testing.T) {
	line := "REDIT_TEST_SSHD: ${{ runner.os != 'Windows' && '/usr/sbin/sshd' || '' }}"
	if !strings.Contains(readWorkflow(t), line) {
		t.Errorf("the workflow has no line %q", line)
	}
}

// Pushes and pull requests that only touch docs, Markdown or the backlog do
// not start the workflow, unless the Markdown is in internal/ or cmd/: the
// workflow's paths are ciPaths, which the pre-push hook and the stop hook use
// as isCode. Each pattern has one of the shapes isCode understands.
func TestWorkflowSkipsDocsAndBacklog(t *testing.T) {
	var paths strings.Builder
	paths.WriteString("    paths:\n")
	for _, pattern := range ciPaths {
		paths.WriteString("      - \"" + pattern + "\"\n")
		if !isCodeShape(strings.TrimPrefix(pattern, "!")) {
			t.Errorf("isCode cannot match the pattern %q as GitHub does", pattern)
		}
	}
	workflow := readWorkflow(t)
	if got := strings.Count(workflow, paths.String()); got != 2 {
		t.Errorf("want ciPaths as paths for push and pull_request, found it %d times", got)
	}
	if strings.Contains(workflow, "paths-ignore:") {
		t.Error("the workflow has paths-ignore, which GitHub refuses alongside paths")
	}
}

// isCodeShape says whether a glob is one of the three shapes isCode matches as
// GitHub does: "**", "**" and an ending with no slash, or a folder and "/**".
func isCodeShape(glob string) bool {
	if glob == "**" {
		return true
	}
	if end, ok := strings.CutPrefix(glob, "**"); ok {
		return !strings.ContainsAny(end, "*?[!/")
	}
	dir, ok := strings.CutSuffix(glob, "/**")
	return ok && dir != "" && !strings.ContainsAny(dir, "*?[!")
}

// isCode follows GitHub's filters: the last matching pattern decides.
func TestIsCode(t *testing.T) {
	tests := []struct {
		name string
		code bool
	}{
		{"README.md", false},
		{".claude/rules/go.md", false},
		{"docs/DESIGN.md", false},
		{"docs/research/a.txt", false},
		{"backlog/tasks/rd-1.md", false},
		{"backlog/config.yml", false},
		{"internal/local/dist/README.md", true},
		{"cmd/redit/notes.md", true},
		{"internal/dev/stop.go", true},
		{"go.mod", true},
		{".github/workflows/verify.yml", true},
		{".github/dependabot.yml", true},
		{"scripts/backlog", true},
		{"internal.md", false},
		{"docs.txt", true},
	}
	for _, tt := range tests {
		if got := isCode(tt.name); got != tt.code {
			t.Errorf("isCode(%q) = %v, want %v", tt.name, got, tt.code)
		}
	}
}

// pinnedAction is a uses: line with a full commit and the version in a comment.
var pinnedAction = regexp.MustCompile(`^\s*(- )?uses: [\w.-]+/[\w.-]+@[0-9a-f]{40} # v\d+(\.\d+)*$`)

// Every action is pinned to a commit, so a moved tag cannot change what runs
// (docs/research/github-actions.md).
func TestWorkflowPinsActionsToCommits(t *testing.T) {
	for _, name := range []string{"verify.yml", "release.yml"} {
		uses := 0
		for line := range strings.Lines(readGitHubFile(t, "workflows", name)) {
			line = strings.TrimRight(line, "\r\n")
			_, value, found := strings.Cut(line, "uses: ")
			if !found || strings.HasPrefix(value, "./") {
				continue // none, or a workflow of this repo
			}
			uses++
			if !pinnedAction.MatchString(line) {
				t.Errorf("%s: not pinned to a commit with its version: %q", name, line)
			}
		}
		if uses == 0 {
			t.Errorf("%s uses no actions; the test reads the wrong file", name)
		}
	}
}

// A release tag runs verify, then builds every release target, checks the
// build says the tag's version, and publishes exactly the programs
// releaseTargets names with SHA256SUMS and the changelog's notes (RD-5.2),
// and the install scripts (RD-5.7).
func TestReleaseWorkflow(t *testing.T) {
	release := readGitHubFile(t, "workflows", "release.yml")
	lines := []string{
		"    tags: [\"v[0-9]+.[0-9]+.[0-9]+\"]\n",
		"    uses: ./.github/workflows/verify.yml\n",
		"    needs: verify\n",
		"      contents: write\n",
		"          fetch-depth: 0\n",
		"      - run: go run ./internal/dev dist all\n",
		"          want=\"" + output.Version("redit-local", core.Build{
			Release: "${GITHUB_REF_NAME#v}", Commit: "${GITHUB_SHA::12}",
		}) + "\"\n",
		"      - run: go run ./internal/dev notes \"$GITHUB_REF_NAME\" > \"$RUNNER_TEMP/notes.md\"\n",
		"            dist/" + sumsFile + " \\\n",
	}
	for _, script := range []string{"install.sh", "install.ps1"} {
		lines = append(lines, "            install/"+script+" \\\n")
		if _, err := os.Stat("../../install/" + script); err != nil {
			t.Error(err)
		}
	}
	for _, target := range releaseTargets {
		lines = append(lines, "            dist/"+target.program())
	}
	wantLines(t, "release.yml", release, lines)
	if got := strings.Count(release, "            dist/"); got != len(releaseTargets)+1 {
		t.Errorf(
			"release.yml publishes %d files, want the %d programs and %s",
			got,
			len(releaseTargets),
			sumsFile,
		)
	}
	if !strings.Contains(readWorkflow(t), "\n  workflow_call:\n") {
		t.Error("verify.yml cannot be called by the release workflow")
	}
}

// Dependabot keeps the actions the workflow pins to commits current, with
// one pull request a week for all of them (RD-25), proposing a release only
// once it is a week old (RD-32).
func TestDependabotUpdatesActions(t *testing.T) {
	wantLines(t, "dependabot.yml", readGitHubFile(t, "dependabot.yml"), []string{
		"version: 2\n",
		"  - package-ecosystem: github-actions\n",
		"    directory: /\n",
		"      interval: weekly\n",
		"    groups:\n      actions:\n        patterns: [\"*\"]\n",
		"    cooldown:\n      default-days: 7\n",
	})
}

// redit's tests run on FreeBSD in a virtual machine, with the Go that go.mod
// names and redit's packages, the ones verify builds for FreeBSD (RD-52.3),
// as a user other than root, so the permission tests run (RD-55).
func TestWorkflowRunsFreeBSD(t *testing.T) {
	gomod, err := os.ReadFile(repoFile(t, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	toolchain := regexp.MustCompile(`(?m)^toolchain go(\S+)$`).FindSubmatch(gomod)
	if toolchain == nil {
		t.Fatal("go.mod names no toolchain")
	}
	wantLines(t, "the workflow", readWorkflow(t), []string{
		"      - uses: vmactions/freebsd-vm@",
		"https://go.dev/dl/go" + string(toolchain[1]) + ".freebsd-amd64.tar.gz",
		"pw useradd -n tester",
		// One block, so the tests can only run inside tester's shell.
		"            chmod -R a+rX .\n" +
			"            su tester -c 'sh -es' <<'EOF'\n" +
			"            test \"$(id -u)\" != 0\n" +
			"            export PATH=/usr/local/go/bin:$PATH GOTOOLCHAIN=local\n" +
			"            go test -count=1 " + strings.Join(serverPackages, " ") + "\n" +
			"            EOF\n",
	})
}
