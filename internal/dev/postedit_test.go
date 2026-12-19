package main

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"testing"
)

// editInput is the PostToolUse input for an edit of a file in the current folder.
func editInput(t *testing.T, name string) string {
	t.Helper()
	abs, err := filepath.Abs(name)
	if err != nil {
		t.Fatal(err)
	}
	quoted, err := json.Marshal(abs)
	if err != nil {
		t.Fatal(err)
	}
	return `{"tool_name":"Edit","tool_input":{"file_path":` + string(quoted) + `}}`
}

func TestPostEdit(t *testing.T) {
	tests := []struct {
		name      string
		file      string
		noTools   bool
		failOn    string
		wantCalls []string
		want      string
	}{
		{
			name: "clean file",
			file: "internal/dev/run.go",
			wantCalls: []string{
				"golangci-lint fmt internal/dev/run.go",
				"golangci-lint run ./internal/dev",
			},
		},
		{
			name: "lint findings",
			file: "internal/dev/run.go",
			wantCalls: []string{
				"golangci-lint fmt internal/dev/run.go",
				"golangci-lint run ./internal/dev",
			},
			failOn: " run ",
			want: "Problem: lint found issues in internal/dev after this edit. Fix them before going on.\n" +
				"golangci-lint run ./internal/dev: exit status 1\nrun.go:1:1: bad (revive)",
		},
		{
			name:      "format fails",
			file:      "main.go",
			wantCalls: []string{"golangci-lint fmt main.go"},
			failOn:    " fmt ",
			want: "Problem: main.go could not be formatted.\n" +
				"golangci-lint fmt main.go: exit status 1\nrun.go:1:1: bad (revive)",
		},
		{name: "not Go", file: "README.md"},
		{name: "fixture module", file: "internal/dev/testdata/lintrules/a.go"},
		{name: "tools not built", file: "a.go", noTools: true, want: msgToolsMissing},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			writeFile(t, tt.file, "package a\n")
			if !tt.noTools {
				writeFile(t, toolPath(lintTool), "")
			}
			r := &fakeRunner{}
			if tt.failOn != "" {
				r.respond = failOn(tt.failOn, "run.go:1:1: bad (revive)", goodRepo)
			}
			e, buf := testEnv(r)
			if status := runHook(t, e, "post-edit", editInput(t, tt.file)); status != 0 {
				t.Fatalf("status %d, output %s", status, buf)
			}
			if got := r.lines(); !slices.Equal(got, tt.wantCalls) {
				t.Errorf("commands:\n%q\nwant:\n%q", got, tt.wantCalls)
			}
			if got := blockReason(t, buf.String()); got != tt.want {
				t.Errorf("reason:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

// A file the edit removed is not formatted.
func TestPostEditOfRemovedFile(t *testing.T) {
	t.Chdir(t.TempDir())
	r := &fakeRunner{}
	e, buf := testEnv(r)
	if status := runHook(
		t,
		e,
		"post-edit",
		editInput(t, "gone.go"),
	); status != 0 ||
		buf.Len() > 0 ||
		len(r.calls) > 0 {
		t.Errorf("status %d, output %q, commands %q", status, buf, r.lines())
	}
}
