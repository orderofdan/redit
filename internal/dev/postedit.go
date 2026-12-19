package main

import (
	"context"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// maxReportLines is how much of a tool's output a hook passes to Claude.
const maxReportLines = 40

// postEdit formats the Go file Claude just edited and lints its package, and
// shows Claude what lint still finds. Files outside the repo's own packages,
// such as the fixture modules in testdata, are left alone, as verify does.
func postEdit(ctx context.Context, e *env) error {
	in, err := readHookInput(e)
	if err != nil {
		return err
	}
	root, err := workingFolder()
	if err != nil {
		return err
	}
	rel, ok := repoGoFile(root, in.ToolInput.FilePath)
	if !ok || !fileExists(rel) { // a removed or moved file has nothing to format
		return nil
	}
	lint := toolPath(lintTool)
	if !fileExists(lint) {
		block(e, msgToolsMissing)
		return nil
	}
	if _, err := e.r.run(ctx, command{args: []string{lint, "fmt", rel}}); err != nil {
		blockWithOutput(e, msgFormatFailed(rel), err)
		return nil
	}
	if _, err := e.r.run(ctx, command{args: []string{lint, "run", pkgPattern(rel)}}); err != nil {
		blockWithOutput(e, msgLintFound(path.Dir(rel)), err)
	}
	return nil
}

// repoGoFile gives a Go file's slash path from the repo's root, when it is in
// one of the repo's own packages.
func repoGoFile(root, file string) (string, bool) {
	if !strings.HasSuffix(file, ".go") {
		return "", false
	}
	rel, err := filepath.Rel(root, file)
	if err != nil {
		return "", false
	}
	rel = filepath.ToSlash(rel)
	parts := strings.Split(rel, "/")
	if parts[0] == ".." || parts[0] == ".tools" || slices.Contains(parts, "testdata") {
		return "", false
	}
	return rel, true
}

func fileExists(name string) bool {
	_, err := os.Stat(name)
	return err == nil
}
