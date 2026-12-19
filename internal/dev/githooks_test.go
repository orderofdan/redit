package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

func TestSetup(t *testing.T) {
	newWorkspace(t)
	r := &fakeRunner{}
	e, buf := testEnv(r)
	if status := run(t.Context(), []string{"setup"}, e); status != 0 {
		t.Fatalf("status %d, output %s", status, buf)
	}
	if got := r.lines()[0]; got != "git config core.hooksPath .githooks" {
		t.Errorf("first command %q", got)
	}
	want := []string{
		"OK: git hooks enabled; core.hooksPath is .githooks.",
		"Building: the pinned tools, which takes a minute or two the first time.",
		"OK: pinned tools.",
	}
	if got := outputLines(buf); !slices.Equal(got, want) {
		t.Errorf("output:\n%q\nwant:\n%q", got, want)
	}
}

func TestSetupStopsWhenGitFails(t *testing.T) {
	newWorkspace(t)
	r := &fakeRunner{respond: failOn("core.hooksPath", "not a git repository", nil)}
	e, buf := testEnv(r)
	if status := run(t.Context(), []string{"setup"}, e); status != 1 {
		t.Errorf("status %d", status)
	}
	want := "Problem: enabling the git hooks failed.\n" +
		"git config core.hooksPath .githooks: exit status 1\nnot a git repository\n"
	if buf.String() != want || len(r.calls) != 1 {
		t.Errorf("output %q, commands %q", buf, r.lines())
	}
}

func TestPreCommit(t *testing.T) {
	tests := []struct {
		name      string
		staged    []string
		failOn    string
		wantCalls []string
		want      []string
	}{
		{
			name: "Go files",
			staged: []string{
				"internal/dev/run.go",
				"internal/dev/guard.go",
				"main.go",
				"README.md",
			},
			wantCalls: []string{
				"golangci-lint fmt --diff internal/dev/run.go internal/dev/guard.go main.go",
				"golangci-lint run ./internal/dev .",
			},
		},
		{
			name:   "no Go files",
			staged: []string{"README.md", "internal/dev/testdata/lintrules/a.go"},
		},
		{
			name:   "a secrets file",
			staged: []string{"a.go", "config/.env", ".env.example", "keys/server.PEM"},
			want: []string{
				"Problem: the commit stages files that may hold secrets: config/.env, " +
					"keys/server.PEM. Unstage them with git restore --staged, and add them to .gitignore.",
			},
		},
		{
			name:      "lint fails",
			staged:    []string{"a.go"},
			failOn:    " run ",
			wantCalls: []string{"golangci-lint fmt --diff a.go", "golangci-lint run ."},
			want: []string{
				"Problem: lint of their packages failed.",
				"golangci-lint run .: exit status 1",
				"a.go:1:1: bad (revive)",
			},
		},
		{
			name:      "formatting fails",
			staged:    []string{"a.go"},
			failOn:    " fmt ",
			wantCalls: []string{"golangci-lint fmt --diff a.go"},
			want: []string{
				"Problem: formatting of the staged Go files failed.",
				"golangci-lint fmt --diff a.go: exit status 1",
				"a.go:1:1: bad (revive)",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newWorkspace(t)
			writeFile(t, toolsDir+"/tools.stamp", mustStamp(t))
			for _, tool := range pinnedTools {
				writeFile(t, toolPath(tool.name), "")
			}
			respond := (&fakeGit{staged: tt.staged}).respond
			if tt.failOn != "" {
				respond = failOn(tt.failOn, "a.go:1:1: bad (revive)", respond)
			}
			r := &fakeRunner{respond: respond}
			e, buf := testEnv(r)
			wantStatus := 0
			if tt.want != nil {
				wantStatus = 1
			}
			if status := runHook(t, e, "pre-commit", ""); status != wantStatus {
				t.Errorf("status %d, want %d; output %s", status, wantStatus, buf)
			}
			if got := r.lines()[1:]; !slices.Equal(got, tt.wantCalls) {
				t.Errorf("commands after git diff:\n%q\nwant:\n%q", got, tt.wantCalls)
			}
			if got := outputLines(buf); tt.want != nil && !slices.Equal(got, tt.want) {
				t.Errorf("output:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func mustStamp(t *testing.T) string {
	t.Helper()
	stamp, err := toolsStamp()
	if err != nil {
		t.Fatal(err)
	}
	return stamp
}

func TestPrePush(t *testing.T) {
	newWorkspace(t)
	r := &fakeRunner{respond: func(c command) ([]byte, error) {
		if strings.Join(c.args, " ") == "go run ./internal/dev verify" {
			return []byte("OK: verify passed, 10 checks in 3 minutes.\n"), nil
		}
		return fuzzListing(c)
	}}
	e, buf := testEnv(r)
	zero := strings.Repeat("0", 40)
	commit := strings.Repeat("ab", 20)
	input := "refs/heads/main " + commit + " refs/heads/main " + zero + "\n" +
		"refs/heads/copy " + commit + " refs/heads/copy " + zero + "\n" +
		"(delete) " + zero + " refs/heads/old " + commit + "\n"
	if status := runHook(t, e, "pre-push", input); status != 0 {
		t.Fatalf("status %d, output %s", status, buf)
	}
	if len(r.calls) != 7 {
		t.Fatalf("commands %q", r.lines())
	}
	dir := r.calls[1].dir
	want := []string{
		"git worktree add --quiet --detach " + dir + " " + commit,
		"go run ./internal/dev verify",
	}
	want = append(append(want, fuzzCommands...), "git worktree remove --force "+dir)
	if got := r.lines(); !slices.Equal(got, want) || dir == "" {
		t.Errorf("commands:\n%q\nwant:\n%q", got, want)
	}
	wantOutput := []string{
		"Checking: commit abababa with verify in a temporary worktree, which takes a few minutes.",
		"OK: verify passed, 10 checks in 3 minutes.",
	}
	wantOutput = append(wantOutput, fuzzOutput...)
	if got := outputLines(buf); !slices.Equal(got, wantOutput) {
		t.Errorf("output:\n%q\nwant:\n%q", got, wantOutput)
	}
	if _, err := os.Stat(dir); err == nil {
		t.Errorf("the temporary folder %s was left behind", dir)
	}
}

func TestPrePushRefusesWhenVerifyFails(t *testing.T) {
	newWorkspace(t)
	r := &fakeRunner{respond: failOn("verify", "Problem: verify stopped at formatting.", nil)}
	e, buf := testEnv(r)
	commit := strings.Repeat("cd", 20)
	if status := runHook(
		t,
		e,
		"pre-push",
		"refs/heads/main "+commit+" refs/heads/main "+commit+"\n",
	); status != 1 {
		t.Errorf("status %d, output %s", status, buf)
	}
	if got := r.lines(); len(got) != 3 || !strings.HasPrefix(got[2], "git worktree remove") {
		t.Errorf("the worktree was not removed: %q", got)
	}
	if !strings.Contains(buf.String(), "Problem: verify of commit cdcdcdc failed.\n") {
		t.Errorf("output %s", buf)
	}
}

// The hook scripts keep LF endings and are executable in git's index, so they
// run on Linux and macOS clones (docs/research/go-toolchain.md, Git hooks).
func TestHookScriptsAreExecutableWithLF(t *testing.T) {
	scripts := []string{
		".claude/hooks/guard", ".githooks/pre-commit", ".githooks/pre-push", "scripts/wsl-test",
	}
	for _, name := range scripts {
		data, err := os.ReadFile(repoFile(t, name))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(data), "\r") {
			t.Errorf("%s has CRLF line endings", name)
		}
	}
	//nolint:gosec // G204: git with fixed arguments.
	cmd := exec.CommandContext(
		t.Context(),
		"git",
		append([]string{"ls-files", "--stage", "--"}, scripts...)...)
	cmd.Dir = repoFile(t)
	out, err := cmd.Output()
	if err != nil {
		t.Skipf("git cannot list the repo's files: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) != len(scripts) {
		t.Fatalf("git does not track every hook script:\n%s", out)
	}
	for _, line := range lines {
		if !strings.HasPrefix(line, "100755 ") {
			t.Errorf("not executable in git's index: %s", line)
		}
	}
}

// Every hook in .claude/settings.json runs a guard hook that exists, through
// the wrapper, and PreToolUse fails closed.
func TestClaudeSettingsRunTheGuard(t *testing.T) {
	data, err := os.ReadFile(repoFile(t, ".claude", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	type hook struct {
		Command   string `json:"command"`
		OnFailure string `json:"onFailure"`
	}
	var settings struct {
		Hooks map[string][]struct {
			Matcher string `json:"matcher"`
			Hooks   []hook `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"SessionStart": "session-start", "PreToolUse": "pre-tool",
		"PostToolUse": "post-edit", "Stop": "stop",
	}
	for event, name := range want {
		groups := settings.Hooks[event]
		if len(groups) != 1 || len(groups[0].Hooks) != 1 {
			t.Errorf("%s: want one hook, got %+v", event, groups)
			continue
		}
		h := groups[0].Hooks[0]
		wantCommand := `sh "$CLAUDE_PROJECT_DIR/.claude/hooks/guard" ` + name
		if _, ok := hooks[name]; !ok || h.Command != wantCommand {
			t.Errorf("%s runs %q, want %q", event, h.Command, wantCommand)
		}
		if event == "PreToolUse" && h.OnFailure != "block" {
			t.Errorf("PreToolUse onFailure is %q, want block", h.OnFailure)
		}
	}
}
