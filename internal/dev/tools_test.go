package main

import (
	"os"
	"path/filepath"
	"testing"
)

// buildsTools answers every command by creating the pinned tools' files, as go
// build would.
func buildsTools(t *testing.T) func(command) ([]byte, error) {
	t.Helper()
	return func(command) ([]byte, error) {
		for _, tool := range pinnedTools {
			writeFile(t, filepath.Join(toolsDir, tool.name+exeSuffix), "")
		}
		return nil, nil
	}
}

func TestEnsureToolsBuildsOnceUntilModulesChange(t *testing.T) {
	newWorkspace(t)
	r := &fakeRunner{respond: buildsTools(t)}
	e, _ := testEnv(r)
	if err := ensureTools(t.Context(), e); err != nil {
		t.Fatal(err)
	}
	if len(r.calls) != 2 {
		t.Fatalf("first run made %d builds, want 2: %q", len(r.calls), r.lines())
	}
	if err := ensureTools(t.Context(), e); err != nil {
		t.Fatal(err)
	}
	if len(r.calls) != 2 {
		t.Errorf("rebuilt with nothing changed: %q", r.lines())
	}
	writeFile(t, "tools/go.sum", "golang.org/x/tools v0.55.0 h1:new\n")
	if err := ensureTools(t.Context(), e); err != nil {
		t.Fatal(err)
	}
	if len(r.calls) != 4 {
		t.Errorf("did not rebuild after go.sum changed: %q", r.lines())
	}
}

func TestEnsureToolsRebuildsAMissingTool(t *testing.T) {
	newWorkspace(t)
	r := &fakeRunner{respond: buildsTools(t)}
	e, _ := testEnv(r)
	if err := ensureTools(t.Context(), e); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(toolsDir, vulnTool+exeSuffix)); err != nil {
		t.Fatal(err)
	}
	if err := ensureTools(t.Context(), e); err != nil {
		t.Fatal(err)
	}
	if len(r.calls) != 4 {
		t.Errorf("did not rebuild the missing tool: %q", r.lines())
	}
}

func TestEnsureToolsFailures(t *testing.T) {
	t.Run("build fails", func(t *testing.T) {
		newWorkspace(t)
		r := &fakeRunner{respond: failOn("golangci-lint", "compile error", goodRepo)}
		e, _ := testEnv(r)
		if err := ensureTools(t.Context(), e); err == nil {
			t.Fatal("no error")
		}
		if _, err := os.Stat(filepath.Join(toolsDir, "tools.stamp")); err == nil {
			t.Error("wrote the stamp although the build failed")
		}
	})
	t.Run("module file missing", func(t *testing.T) {
		newWorkspace(t)
		if err := os.Remove("tools/go.sum"); err != nil {
			t.Fatal(err)
		}
		e, _ := testEnv(&fakeRunner{})
		if err := ensureTools(t.Context(), e); err == nil {
			t.Fatal("no error")
		}
	})
}
