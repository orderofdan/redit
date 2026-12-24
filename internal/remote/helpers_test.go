package remote

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// writeTestFile makes a file with content in a new temporary folder.
func writeTestFile(t *testing.T, content string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "hosts")
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

// readTestFile reads a file a test made, as a string.
func readTestFile(t *testing.T, file string) string {
	t.Helper()
	data, err := os.ReadFile(file) //nolint:gosec // G304: a file the test made.
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// writeInPlace writes one file with WriteAll, expecting what it holds now, and
// gives the error about that file, as the session's line for it reads it.
func writeInPlace(file string, content []byte, copies string) error {
	var original []byte
	if info, err := os.Stat(file); err == nil && info.Mode().IsRegular() { // never wait on a pipe
		original, _ = os.ReadFile(file) //nolint:gosec // G304: a file the test made.
	}
	err := WriteAll([]Change{{File: file, Content: content, Original: original}}, copies, nil, nil)
	if batch, ok := errors.AsType[*BatchError](err); ok {
		return batch.Err
	}
	return err
}
