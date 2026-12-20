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

// writeInPlace writes one file with WriteAll, and gives the error about that
// file, as the session's line for it reads it.
func writeInPlace(file string, content []byte, copies string) error {
	err := WriteAll([]Change{{File: file, Content: content}}, copies, nil)
	if batch, ok := errors.AsType[*BatchError](err); ok {
		return batch.Err
	}
	return err
}
