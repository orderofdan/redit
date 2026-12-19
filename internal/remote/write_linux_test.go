package remote

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestWriteUndone makes a real write fail after the file was truncated: a
// child process, this test binary, runs with a file size limit smaller than
// the new content, so the write fails with "file too large". The write is
// undone: the original content and modification time come back, as sudoedit
// and visudo need, and the copy is removed.
func TestWriteUndone(t *testing.T) {
	if os.Getenv("REDIT_TEST_LIMITED_WRITE") == "1" {
		limitedWrite()
		return
	}
	file := writeTestFile(t, "old\n")
	modified := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(file, modified, modified); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G204: the test binary itself, as the child.
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestWriteUndone$")
	cmd.Env = append(os.Environ(), "REDIT_TEST_LIMITED_WRITE=1")
	cmd.Dir = filepath.Dir(file)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("child failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "undone: the write failed and the original was put back") {
		t.Fatalf("child said:\n%s", out)
	}
	if got := readTestFile(t, file); got != "old\n" {
		t.Errorf("file holds %q, want the original", got)
	}
	info, err := os.Stat(file)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(modified) {
		t.Errorf("modification time %v, want %v", info.ModTime(), modified)
	}
	if left, _ := os.ReadDir(filepath.Join(filepath.Dir(file), "copies")); len(left) > 0 {
		t.Errorf("the copy was left behind: %v", left)
	}
}

// limitedWrite is the child's part, in the parent's temporary folder: limit
// file sizes to 64 bytes, then write more than that over the file "hosts".
func limitedWrite() {
	signal.Ignore(syscall.SIGXFSZ) // return EFBIG instead of stopping the process
	limit := &syscall.Rlimit{Cur: 64, Max: 64}
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, limit); err != nil {
		_, _ = os.Stdout.WriteString("setrlimit: " + err.Error() + "\n")
		os.Exit(1)
	}
	err := WriteInPlace("hosts", []byte(strings.Repeat("new\n", 100)), "copies")
	if undone, ok := errors.AsType[*UndoneError](err); ok {
		_, _ = os.Stdout.WriteString("undone: " + undone.Error() + "\n")
		os.Exit(0)
	}
	_, _ = os.Stdout.WriteString("not undone: " + err.Error() + "\n")
	os.Exit(1)
}
