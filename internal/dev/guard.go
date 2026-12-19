package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"strings"
)

// The guard runs behind Claude Code's hooks (.claude/settings.json, through
// .claude/hooks/guard) and git's hooks (.githooks). The Claude Code hooks answer
// with JSON on stdout and exit 0; git hooks refuse by exiting 1. Any other
// failure exits 1 with the reason on stderr, which Claude Code's PreToolUse
// hook treats as a block, because it sets onFailure to block.

// errRefused is returned by a hook that has already said why it refuses.
var errRefused = errors.New("refused")

var hooks = map[string]func(context.Context, *env) error{
	"pre-tool":      preTool,
	"post-edit":     postEdit,
	"session-start": sessionStart,
	"stop":          stop,
	"pre-commit":    preCommit,
	"pre-push":      prePush,
}

// guard runs one hook and says whether it let the action go ahead.
func guard(ctx context.Context, name string, e *env) bool {
	hook, ok := hooks[name]
	if !ok {
		e.out.line(msgUnknownHook)
		return false
	}
	err := hook(ctx, e)
	if err != nil && !errors.Is(err, errRefused) {
		e.errOut.line(msgHookFailed(name, err))
	}
	return err == nil
}

// hookInput is the part of Claude Code's hook input the guard uses.
type hookInput struct {
	SessionID string `json:"session_id"`
	ToolName  string `json:"tool_name"`
	ToolInput struct {
		Command      string `json:"command"`
		FilePath     string `json:"file_path"`
		NotebookPath string `json:"notebook_path"`
	} `json:"tool_input"`
	StopHookActive bool `json:"stop_hook_active"`
}

func readHookInput(e *env) (hookInput, error) {
	var in hookInput
	if err := json.NewDecoder(e.in).Decode(&in); err != nil {
		return in, fmt.Errorf("cannot read the hook's input: %w", err)
	}
	return in, nil
}

// deny tells Claude Code to refuse a tool call, with the reason shown to Claude.
func deny(e *env, reason string) {
	type decision struct {
		HookEventName            string `json:"hookEventName"`
		PermissionDecision       string `json:"permissionDecision"`
		PermissionDecisionReason string `json:"permissionDecisionReason"`
	}
	writeJSON(e, struct {
		HookSpecificOutput decision `json:"hookSpecificOutput"`
	}{decision{"PreToolUse", "deny", reason}})
}

// block tells Claude Code to show Claude the reason and keep it working: after
// an edit, to fix what lint found; at Stop, to finish what the guard asks.
func block(e *env, reason string) {
	writeJSON(e, struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
	}{"block", reason})
}

// blockWithOutput blocks with a message and the start of what the failed
// program printed.
func blockWithOutput(e *env, msg string, err error) {
	block(e, msg+"\n"+firstLines(err.Error(), maxReportLines))
}

// workingFolder is the repo's root: the hooks' scripts change to it first.
func workingFolder() (string, error) {
	root, err := os.Getwd()
	if err != nil {
		return "", errReading("the working folder", err)
	}
	return root, nil
}

// pkgPattern is the package pattern for a Go file's folder, from the repo's root.
func pkgPattern(file string) string {
	dir := path.Dir(file)
	if dir == "." {
		return "."
	}
	return "./" + dir
}

func writeJSON(e *env, v any) {
	data, _ := json.Marshal(v) // structs of strings and bools always marshal
	e.out.line(string(data))
}

// firstLines keeps the first n lines of a tool's output, so a long report does
// not flood Claude's context, and says how many lines were left out.
func firstLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\r\n"), "\n")
	if len(lines) <= n {
		return strings.Join(lines, "\n")
	}
	return strings.Join(lines[:n], "\n") + "\n" + msgMoreLines(len(lines)-n)
}
