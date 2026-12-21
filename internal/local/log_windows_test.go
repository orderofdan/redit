package local

import (
	"os"
	"strings"
	"testing"
)

// While another program holds the log open, as redit-local log does while it
// reads, Windows refuses to move it aside: the lines go on in it, and the
// move is made at the first line after the program lets go.
func TestLogHeldOpen(t *testing.T) {
	t.Parallel()
	var problems []string
	log := testLog(t, 100, &problems)
	writeLines(t, log, 0, 3) // past the limit
	reader, err := os.Open(log.file)
	if err != nil {
		t.Fatal(err)
	}
	last := writeLines(t, log, 3, 1)[0]
	if _, err := os.Stat(log.file + ".1"); err == nil {
		t.Error("the log was moved while held open")
	}
	if text, _ := readTestFile(log.file); !strings.HasSuffix(string(text), last+"\n") {
		t.Errorf("the line went missing: %q", text)
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	writeLines(t, log, 4, 1)
	if _, err := os.Stat(log.file + ".1"); err != nil || len(problems) > 0 {
		t.Errorf("the log was not moved after it was let go: %v; problems %q", err, problems)
	}
}
