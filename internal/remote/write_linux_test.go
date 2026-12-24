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
// the new content of the file "hosts", so its write fails with "file too
// large". The write is undone, and so is the write of the file "a" before it,
// which fit: the original content and modification time of each come back,
// as sudoedit and visudo need, and the copies are removed.
func TestWriteUndone(t *testing.T) {
	if os.Getenv("REDIT_TEST_LIMITED_WRITE") == "1" {
		limitedWrite()
		return
	}
	dir := t.TempDir()
	modified := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, name := range []string{"a", "hosts"} {
		writeDated(t, filepath.Join(dir, name), "old\n", modified)
	}
	//nolint:gosec // G204: the test binary itself, as the child.
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestWriteUndone$")
	cmd.Env = append(os.Environ(), "REDIT_TEST_LIMITED_WRITE=1")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("child failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "undone: the write failed and the original was put back") {
		t.Fatalf("child said:\n%s", out)
	}
	for _, name := range []string{"a", "hosts"} {
		file := filepath.Join(dir, name)
		if got := readTestFile(t, file); got != "old\n" {
			t.Errorf("%s holds %q, want the original", name, got)
		}
		info, err := os.Stat(file)
		if err != nil {
			t.Fatal(err)
		}
		if !info.ModTime().Equal(modified) {
			t.Errorf("%s: modification time %v, want %v", name, info.ModTime(), modified)
		}
	}
	if left, _ := os.ReadDir(filepath.Join(dir, "copies")); len(left) > 0 {
		t.Errorf("the copies were left behind: %v", left)
	}
}

// limitedWrite is the child's part, in the parent's temporary folder: limit
// file sizes to 1 KiB, room for the kept originals' records, then write the
// file "a" within that, and more than that over the file "hosts".
func limitedWrite() {
	signal.Ignore(syscall.SIGXFSZ) // return EFBIG instead of stopping the process
	limit := &syscall.Rlimit{Cur: 1024, Max: 1024}
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, limit); err != nil {
		_, _ = os.Stdout.WriteString("setrlimit: " + err.Error() + "\n")
		os.Exit(1)
	}
	err := WriteAll([]Change{
		{File: "a", Content: []byte("new\n"), Original: []byte("old\n")},
		{File: "hosts", Content: []byte(strings.Repeat("new\n", 400)), Original: []byte("old\n")},
	}, "copies", nil, nil)

	batch, ok := errors.AsType[*BatchError](err)
	if undone, isUndone := errors.AsType[*UndoneError](
		err,
	); ok && isUndone &&
		batch.File == "hosts" &&
		len(batch.NotPutBack) == 0 {
		_, _ = os.Stdout.WriteString("undone: " + undone.Error() + "\n")
		os.Exit(0)
	}
	_, _ = os.Stdout.WriteString("not undone: " + err.Error() + "\n")
	os.Exit(1)
}
