package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The probe's part on what a copy is, run in sh against files of each kind:
// none, a link (also one that leads nowhere), the test user's own file, a
// file root owns alone, and one root owns that others may write.
func TestCopyKindScript(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	mine := filepath.Join(dir, "mine")
	if err := os.WriteFile(mine, []byte("redit"), 0o600); err != nil {
		t.Fatal(err)
	}
	for link, target := range map[string]string{"link": mine, "dangling": filepath.Join(dir, "gone")} {
		if err := os.Symlink(target, filepath.Join(dir, link)); err != nil {
			t.Fatal(err)
		}
	}
	tests := map[string]string{
		filepath.Join(dir, "none"):     CopyNone,
		filepath.Join(dir, "link"):     CopyLink,
		filepath.Join(dir, "dangling"): CopyLink,
		mine:                           CopyNotRoot,
		"/etc/passwd":                  CopyRoot, // root's, 0644, never a link (/usr/bin/env is one on some systems)
		"/dev/null":                    CopyOpen, // root's, 0666
	}
	if os.Getuid() == 0 {
		delete(tests, mine) // root owns it then
	}
	for path, want := range tests {
		//nolint:gosec // G204: the probe's own script, for the test's own files.
		out, err := exec.CommandContext(t.Context(), "sh", "-c", copyKindScript(path)).Output()
		if got := strings.TrimSpace(string(out)); err != nil || got != "rootcopykind="+want {
			t.Errorf("%s: %q, %v; want %s", path, got, err, want)
		}
	}
}
