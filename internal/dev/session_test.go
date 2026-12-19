package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const sessionInput = `{"session_id":"s1"}`

// backlogAndStatus answers the session start's listing commands.
func backlogAndStatus(c command) ([]byte, error) {
	switch line := strings.Join(c.args, " "); {
	case strings.Contains(line, "In Progress"):
		return []byte("In Progress:\n  RD-1.3 - Guard (ac: 0/7)\n"), nil
	case strings.Contains(line, "--ready"):
		return []byte("No tasks found.\n"), nil
	case line == "git status --short":
		return []byte(" M internal/dev/run.go\n?? new.go\n"), nil
	}
	return nil, nil
}

func TestSessionStartShowsTheWork(t *testing.T) {
	t.Chdir(t.TempDir())
	r := &fakeRunner{respond: (&fakeGit{next: backlogAndStatus}).respond}
	e, buf := testEnv(r)
	if status := runHook(t, e, "session-start", sessionInput); status != 0 {
		t.Fatalf("status %d, output %s", status, buf)
	}
	want := []string{
		"Work in Backlog.md, changed only with scripts/backlog and --plain.",
		"In progress:",
		"  RD-1.3 - Guard (ac: 0/7)",
		"Ready to start:",
		"  none.",
		"Uncommitted changes:",
		"  M internal/dev/run.go",
		"  ?? new.go",
	}
	if got := outputLines(buf); !slices.Equal(got, want) {
		t.Errorf("output:\n%q\nwant:\n%q", got, want)
	}
	wantCalls := []string{
		"git rev-parse HEAD",
		"git diff --name-only -z abc123 --",
		"git ls-files --others --exclude-standard -z",
		"sh scripts/backlog task list -s In Progress --plain",
		"sh scripts/backlog task list -s To Do --ready --plain",
		"git status --short",
	}
	if got := r.lines(); !slices.Equal(got, wantCalls) {
		t.Errorf("commands:\n%q\nwant:\n%q", got, wantCalls)
	}
}

func TestSessionStartSaysWhatFailed(t *testing.T) {
	t.Chdir(t.TempDir())
	r := &fakeRunner{respond: failOn("rev-parse", "not a git repository", backlogAndStatus)}
	e, buf := testEnv(r)
	if status := runHook(t, e, "session-start", sessionInput); status != 0 {
		t.Fatalf("status %d, output %s", status, buf)
	}
	want := "Problem: the session's starting point was not saved, so the stop hook counts " +
		"every uncommitted change: git rev-parse HEAD: exit status 1\nnot a git repository"
	if !strings.HasPrefix(buf.String(), want+"\n") {
		t.Errorf("output starts:\n%s\nwant:\n%s", buf, want)
	}
}

// A resumed session keeps its first baseline, and baselines older than two
// weeks are removed.
func TestSessionStartKeepsTheFirstBaseline(t *testing.T) {
	t.Chdir(t.TempDir())
	old := filepath.Join(sessionsDir, "old.json")
	writeFile(t, old, "{}")
	// Fifteen days before testEnv's clock; the test never reads the real time.
	longAgo := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	if err := os.Chtimes(old, longAgo, longAgo); err != nil {
		t.Fatal(err)
	}
	git := &fakeGit{changed: []string{"a.go"}, next: backlogAndStatus}
	writeFile(t, "a.go", "package a\n")
	atStart := fileHash("a.go")
	e, _ := testEnv(&fakeRunner{respond: git.respond})
	runHook(t, e, "session-start", sessionInput)
	writeFile(t, "a.go", "package a // changed\n")
	runHook(t, e, "session-start", sessionInput)
	if _, err := os.Stat(old); err == nil {
		t.Error("the old baseline was kept")
	}
	b, err := loadBaseline("s1")
	if err != nil {
		t.Fatal(err)
	}
	if b.Head != "abc123" || b.Files["a.go"] != atStart {
		t.Errorf("baseline %+v was replaced on resume", b)
	}
}
