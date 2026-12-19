package main

import (
	"slices"
	"strings"
	"testing"
)

const stopInput = `{"session_id":"s1","stop_hook_active":false}`

func TestStop(t *testing.T) {
	tests := []struct {
		name      string
		atStart   []string // files changed when the session started
		changed   []string // files that differ from the start commit at stop
		failOn    string
		input     string
		wantCalls []string
		want      string // the reason Claude is kept working, if any
	}{
		{
			name:    "code without a task",
			changed: []string{"internal/dev/run.go"},
			want:    msgTaskNotUpdated,
		},
		{
			name:      "code and task",
			changed:   []string{"backlog/tasks/rd-1.md", "internal/dev/run.go"},
			wantCalls: []string{"go build ./...", "go vet ./..."},
		},
		{
			name:      "vet fails",
			changed:   []string{"backlog/tasks/rd-1.md", "go.mod"},
			failOn:    "go vet",
			wantCalls: []string{"go build ./...", "go vet ./..."},
			want:      "Problem: go vet failed.\ngo vet ./...: exit status 1\nrun.go:1: bad",
		},
		{
			name:      "build fails",
			changed:   []string{"backlog/tasks/rd-1.md", "internal/dev/run.go"},
			failOn:    "go build",
			wantCalls: []string{"go build ./..."},
			want:      "Problem: go build failed.\ngo build ./...: exit status 1\nrun.go:1: bad",
		},
		{
			name:    "only docs and the backlog config",
			changed: []string{"docs/DESIGN.md", "README.md", "backlog/config.yml"},
		},
		{
			name:    "settings without a task",
			changed: []string{".claude/settings.json"},
			want:    msgTaskNotUpdated,
		},
		{
			name:    "changes from before the session",
			atStart: []string{"internal/dev/run.go"},
			changed: []string{"internal/dev/run.go"},
		},
		{
			name:    "a change put back during the session",
			atStart: []string{"internal/dev/run.go"},
			want:    msgTaskNotUpdated,
		},
		{
			name:    "already continuing",
			changed: []string{"internal/dev/run.go"},
			input:   `{"session_id":"s1","stop_hook_active":true}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			git := &fakeGit{changed: tt.atStart}
			if tt.failOn != "" {
				git.next = failOn(tt.failOn, "run.go:1: bad", nil)
			}
			for _, name := range append(tt.atStart, tt.changed...) {
				writeFile(t, name, "start")
			}
			r := &fakeRunner{respond: git.respond}
			e, buf := testEnv(r)
			runHook(t, e, "session-start", sessionInput)
			git.changed = tt.changed
			for _, name := range tt.changed {
				if !slices.Contains(tt.atStart, name) { // files from before stay as they were
					writeFile(t, name, "changed")
				}
			}
			buf.Reset()
			r.calls = nil
			input := tt.input
			if input == "" {
				input = stopInput
			}
			if status := runHook(t, e, "stop", input); status != 0 {
				t.Fatalf("status %d, output %s", status, buf)
			}
			isGit := func(line string) bool { return strings.HasPrefix(line, "git ") }
			if got := slices.DeleteFunc(r.lines(), isGit); !slices.Equal(got, tt.wantCalls) {
				t.Errorf("commands besides git:\n%q\nwant:\n%q", got, tt.wantCalls)
			}
			if got := blockReason(t, buf.String()); got != tt.want {
				t.Errorf("reason:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

// Without a baseline, as when the hooks were added mid-session, every
// uncommitted change counts.
func TestStopWithoutBaseline(t *testing.T) {
	t.Chdir(t.TempDir())
	writeFile(t, "a.go", "package a\n")
	r := &fakeRunner{respond: (&fakeGit{untracked: []string{"a.go"}}).respond}
	e, buf := testEnv(r)
	runHook(t, e, "stop", stopInput)
	if got := blockReason(t, buf.String()); got != msgTaskNotUpdated {
		t.Errorf("reason %q", got)
	}
	if got := r.lines()[0]; got != "git diff --name-only -z HEAD --" {
		t.Errorf("first command %q", got)
	}
}

func TestStopFailsWhenGitFails(t *testing.T) {
	t.Chdir(t.TempDir())
	e, buf := testEnv(&fakeRunner{respond: failOn("diff", "bad", nil)})
	if status := runHook(t, e, "stop", stopInput); status != 1 {
		t.Errorf("status %d, output %s", status, buf)
	}
}

func TestFirstLines(t *testing.T) {
	t.Parallel()
	if got := firstLines("a\nb\n", 2); got != "a\nb" {
		t.Errorf("got %q", got)
	}
	if got := firstLines("a\nb\nc\nd", 2); got != "a\nb\nAnd 2 more lines." {
		t.Errorf("got %q", got)
	}
}
