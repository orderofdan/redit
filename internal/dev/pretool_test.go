package main

import (
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestDenyReason(t *testing.T) {
	t.Parallel()
	root := filepath.Join(t.TempDir(), "repo")
	inRepo := func(rel string) string { return filepath.Join(root, filepath.FromSlash(rel)) }
	tests := []struct {
		name, tool, command, file string
		want                      string
	}{
		{"edit a task", "Edit", "", inRepo("backlog/tasks/rd-1.md"), msgBacklogDenied},
		{"write a draft", "Write", "", inRepo("backlog/drafts/x.md"), msgBacklogDenied},
		{"edit backlog config", "Edit", "", inRepo("backlog/config.yml"), ""},
		{"edit code", "Edit", "", inRepo("internal/dev/run.go"), ""},
		{"edit tools/backlog", "Edit", "", inRepo("tools/backlog/package.json"), ""},
		{"notebook in backlog", "NotebookEdit", "", inRepo("backlog/x.ipynb"), msgBacklogDenied},
		{"no verify on commit", "Bash", `git commit --no-verify -m "x"`, "", msgHooksDenied},
		{"no verify on push", "PowerShell", "git push --no-verify origin main", "", msgHooksDenied},
		{"commit -n", "Bash", "git commit -n -m wip", "", msgHooksDenied},
		{"commit -an", "Bash", "git add . && git commit -anm wip", "", msgHooksDenied},
		{"commit -am", "Bash", `git commit -am "a -n b"`, "", ""},
		{"push -n is a dry run", "Bash", "git push -n", "", ""},
		{"set hooksPath", "Bash", "git config core.hooksPath /dev/null", "", msgHooksDenied},
		{"unset hooksPath", "Bash", "git config --unset core.hooksPath", "", msgHooksDenied},
		{
			"hooksPath for one command",
			"Bash",
			"git -c core.hooksPath=x commit -m y",
			"",
			msgHooksDenied,
		},
		{"read hooksPath", "Bash", "git config --get core.hooksPath", "", ""},
		{"read hooksPath without --get", "Bash", "git config core.hooksPath", "", ""},
		{
			"get as a message word",
			"Bash",
			"git -c core.hooksPath=x commit -m get",
			"",
			msgHooksDenied,
		},
		{"git by its full path", "Bash", "/usr/bin/git commit -n -m x", "", msgHooksDenied},
		{"commit -uno", "Bash", "git commit -uno -m x", "", ""},
		{
			"heredoc commit message",
			"Bash",
			"git commit -m \"$(cat <<'EOF'\nfeat: x\n\nsetup runs git config core.hooksPath .githooks; " +
				"rm of backlog/tasks is denied.\nEOF\n)\"",
			"",
			"",
		},
		{
			"notes with a semicolon",
			"Bash",
			`scripts/backlog task edit RD-1 --append-notes "Tested; rm of backlog/tasks files is denied"`,
			"",
			"",
		},
		{
			"heredoc into a task",
			"Bash",
			"cat > backlog/tasks/a.md <<'EOF'\nx\nEOF",
			"", msgBacklogDenied,
		},
		{
			"commit message names the option",
			"Bash",
			`git commit -m "core.hooksPath --no-verify"`,
			"",
			"",
		},
		{"redirect into a task", "Bash", "echo x > backlog/tasks/a.md", "", msgBacklogDenied},
		{"append to a task", "Bash", "echo x>>./backlog/tasks/a.md", "", msgBacklogDenied},
		{"sed in place", "Bash", "sed -i 's/a/b/' backlog/tasks/a.md", "", msgBacklogDenied},
		{"remove a task", "Bash", "rm backlog/tasks/a.md", "", msgBacklogDenied},
		{
			"python writes a task",
			"Bash",
			`python -c "open('backlog/tasks/a.md','w')"`,
			"",
			msgBacklogDenied,
		},
		{
			"PowerShell writes a task",
			"PowerShell",
			"Set-Content -Path backlog\\tasks\\a.md x",
			"",
			msgBacklogDenied,
		},
		{"restore a task", "Bash", "git restore backlog/tasks/a.md", "", msgBacklogDenied},
		{"read a task", "Bash", "cat backlog/tasks/a.md", "", ""},
		{"grep tasks to a file", "Bash", "grep -rn x backlog/ > out.txt 2>&1", "", ""},
		{"sed prints a task", "Bash", "sed -n 1,5p backlog/tasks/a.md", "", ""},
		{
			"backlog script",
			"Bash",
			`scripts/backlog task edit RD-1 --notes "rm > backlog/x"`,
			"",
			"",
		},
		{"write backlog config", "Bash", "echo x > backlog/config.yml", "", ""},
		{"other tool", "Read", "", inRepo("backlog/tasks/a.md"), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var in hookInput
			in.ToolName = tt.tool
			in.ToolInput.Command = tt.command
			in.ToolInput.FilePath = tt.file
			if tt.tool == "NotebookEdit" {
				in.ToolInput.FilePath, in.ToolInput.NotebookPath = "", tt.file
			}
			if got := denyReason(root, in); got != tt.want {
				t.Errorf(
					"denyReason(%s %q %q) = %q, want %q",
					tt.tool,
					tt.command,
					tt.file,
					got,
					tt.want,
				)
			}
		})
	}
}

// A denial is the JSON Claude Code reads, with exit status 0.
func TestPreToolPrintsDenial(t *testing.T) {
	t.Chdir(t.TempDir())
	e, buf := testEnv(&fakeRunner{})
	input := `{"tool_name":"Bash","tool_input":{"command":"git commit --no-verify"}}`
	if status := runHook(t, e, "pre-tool", input); status != 0 {
		t.Fatalf("status %d, output %s", status, buf)
	}
	var got struct {
		HookSpecificOutput map[string]string `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("output is not JSON: %v\n%s", err, buf)
	}
	want := map[string]string{
		"hookEventName":            "PreToolUse",
		"permissionDecision":       "deny",
		"permissionDecisionReason": msgHooksDenied,
	}
	for k, v := range want {
		if got.HookSpecificOutput[k] != v {
			t.Errorf("%s = %q, want %q", k, got.HookSpecificOutput[k], v)
		}
	}
}

func TestPreToolAllowsQuietly(t *testing.T) {
	t.Chdir(t.TempDir())
	e, buf := testEnv(&fakeRunner{})
	if status := runHook(
		t,
		e,
		"pre-tool",
		`{"tool_name":"Bash","tool_input":{"command":"ls"}}`,
	); status != 0 ||
		buf.Len() > 0 {
		t.Errorf("status %d, output %q", status, buf)
	}
}

// Input the guard cannot read fails the hook, and Claude Code then blocks the
// tool call because the hook sets onFailure to block.
func TestPreToolFailsOnBadInput(t *testing.T) {
	e, buf := testEnv(&fakeRunner{})
	if status := runHook(t, e, "pre-tool", "not json"); status != 1 {
		t.Errorf("status %d, want 1", status)
	}
	want := "Problem: the guard's pre-tool hook failed: cannot read the hook's input: " +
		"invalid character 'o' in literal null (expecting 'u')\n"
	if buf.String() != want {
		t.Errorf("output %q, want %q", buf, want)
	}
}
