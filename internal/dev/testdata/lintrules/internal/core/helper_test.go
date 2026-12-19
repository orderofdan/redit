package core

import (
	"fmt"
	"os"
	"testing"
)

// TestHelperProcess is the fake-editor pattern: the test binary acts as the
// editor when the variable is set. Lint must accept it.
func TestHelperProcess(t *testing.T) {
	if os.Getenv("REDIT_FAKE_EDITOR") == "" {
		t.Skip("only runs as the fake editor")
	}
	if _, err := fmt.Fprintln(os.Stdout, "edited"); err != nil {
		os.Exit(1)
	}
	os.Exit(0)
}
