package local

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/orderofdan/redit/internal/output"
)

// testTime is when the test log's lines are said.
var testTime = time.Date(2026, 12, 21, 14, 5, 0, 0, time.UTC)

// testLog is a log in a temporary folder with the limit given, whose lines
// are said at testTime, and whose problems are kept in said.
func testLog(t *testing.T, limit int64, said *[]string) *helperLog {
	t.Helper()
	return &helperLog{
		file:    filepath.Join(t.TempDir(), "redit-local.log"),
		limit:   limit,
		now:     func() time.Time { return testTime },
		problem: func(line string) { *said = append(*said, line) },
	}
}

// writeLines writes n lines to the log, numbered from first, and gives them
// as the log keeps them.
func writeLines(t *testing.T, log io.Writer, first, n int) []string {
	t.Helper()
	var kept []string
	for i := first; i < first+n; i++ {
		line := "Saved: file" + strconv.Itoa(i) + "."
		kept = append(kept, output.LogLine(line, testTime))
		if _, err := log.Write([]byte(line + "\n")); err != nil {
			t.Fatal(err)
		}
	}
	return kept
}

// With no log, redit-local log says it is empty; then it says the latest
// lines, from the log's old part too, oldest first.
func TestRunLog(t *testing.T) {
	placesIn(t)
	file, _ := LogFile()
	var out, errs strings.Builder
	if RunLog(t.Context(), &out, &errs) != exitOK || out.String() != output.LogEmpty(file)+"\n" {
		t.Errorf("no log: said %q, %q", out.String(), errs.String())
	}
	var problems []string
	log := testLog(t, 200, &problems)
	log.file = file
	kept := writeLines(t, log, 0, 30)
	out.Reset()
	if RunLog(t.Context(), &out, &errs) != exitOK {
		t.Errorf("said %q", errs.String())
	}
	got := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if _, err := os.Stat(
		file + ".1",
	); err != nil || len(got) < 5 ||
		!slices.Equal(got, kept[len(kept)-len(got):]) {
		t.Errorf("said %q, want the last of %q (%v)", got, kept, err)
	}
}

// redit-local history says the latest session ends in the log, from its old
// part too, newest first, each as the helper said it, with its time, and no
// other line; with none, that none has ended (RD-71).
func TestRunHistory(t *testing.T) {
	placesIn(t)
	file, _ := LogFile()
	var out, errs strings.Builder
	if RunHistory(t.Context(), &out, &errs) != exitOK ||
		out.String() != output.HistoryEmpty(file)+"\n" {
		t.Errorf("no log: said %q, %q", out.String(), errs.String())
	}
	var problems []string
	log := testLog(t, 4600, &problems)
	log.file = file
	var ends []string
	for i := range historyLines + 5 {
		names := []string{"file" + strconv.Itoa(i)}
		end := output.HelperFinished(names, "web1", i%2 == 0)
		if i%3 == 0 {
			end = output.HelperKept(names, []string{"/s/" + names[0]}, output.KeptCancelled)
		}
		for _, line := range []string{output.HelperOpened(names, "web1", "Notepad"), end} {
			if _, err := log.Write([]byte(line + "\n")); err != nil {
				t.Fatal(err)
			}
		}
		ends = append(ends, output.LogLine(end, testTime))
	}
	// The ends said come from both parts of the log.
	older, _ := os.ReadFile(file + ".1") //nolint:gosec // G304: the test's log.
	if !strings.Contains(string(older), ends[len(ends)-historyLines]) {
		t.Fatalf(
			"the log's old part does not hold the earliest end said; the test's limit needs changing",
		)
	}
	slices.Reverse(ends)
	out.Reset()
	if RunHistory(t.Context(), &out, &errs) != exitOK {
		t.Errorf("said %q", errs.String())
	}
	if got := strings.Split(
		strings.TrimSuffix(out.String(), "\n"),
		"\n",
	); !slices.Equal(
		got,
		ends[:historyLines],
	) {
		t.Errorf("said %q\nwant %q", got, ends[:historyLines])
	}
}

// Through many moves aside, the log and its old part stay near their limit,
// the earliest lines go, and no other file is made.
func TestLogStaysSmall(t *testing.T) {
	t.Parallel()
	var problems []string
	log := testLog(t, 200, &problems)
	kept := writeLines(t, log, 0, 60) // more than ten moves aside
	older, newer, err := readLog(log.file)
	lineSize := int64(len(kept[0]) + 1)
	if size := int64(len(older) + len(newer)); err != nil || size > 2*(log.limit+lineSize) {
		t.Errorf("the log holds %d bytes, for a limit of %d (%v)", size, log.limit, err)
	}
	if strings.Contains(string(older)+string(newer), kept[0]+"\n") ||
		!strings.HasSuffix(string(newer), kept[59]+"\n") {
		t.Errorf("the log kept the first line or lost the last: %q", newer)
	}
	if files, _ := os.ReadDir(filepath.Dir(log.file)); len(files) != 2 || len(problems) > 0 {
		t.Errorf("files %v, problems %q", files, problems)
	}
}

// When the old part cannot be replaced, the log goes on past its limit, then
// starts again in place at twice its limit, saying why, so it never grows
// without end.
func TestLogCannotMove(t *testing.T) {
	t.Parallel()
	var problems []string
	log := testLog(t, 200, &problems)
	if err := os.Mkdir(log.file+".1", 0o700); err != nil { // a folder no file can replace
		t.Fatal(err)
	}
	kept := writeLines(t, log, 0, 40)
	text, _ := readTestFile(log.file)
	if int64(len(text)) > 2*log.limit+3*int64(len(kept[0])+1)+200 || len(problems) > 0 {
		t.Errorf("the log holds %d bytes; problems %q", len(text), problems)
	}
	if !strings.Contains(
		string(text),
		"Problem: redit-local run could not move its old log lines to "+log.file+".1",
	) {
		t.Errorf("the log does not say why it started again: %q", text)
	}
}

// A log that cannot be written is said once, and the console still hears
// every line; a console that is gone does not stop the log.
func TestTee(t *testing.T) {
	t.Parallel()
	var problems []string
	log := testLog(t, logLimit, &problems)
	gone := writerFunc(func([]byte) (int, error) { return 0, errors.New("no console") })
	if _, err := (tee{gone, log}).Write([]byte("Ready.\n")); err == nil {
		t.Error("a console that is gone gave no error")
	}
	if text, _ := readTestFile(log.file); string(text) != output.LogLine("Ready.", testTime)+"\n" {
		t.Errorf("the log holds %q", text)
	}
	log.file = filepath.Join(log.file, "not-a-folder", "redit-local.log")
	var console strings.Builder
	for range 2 {
		if _, err := (tee{&console, log}).Write([]byte("Ready.\n")); err != nil {
			t.Error(err)
		}
	}
	if console.String() != "Ready.\nReady.\n" || len(problems) != 1 ||
		!strings.HasPrefix(
			problems[0],
			"Problem: redit-local run cannot write its log "+log.file+": ",
		) {
		t.Errorf("the console heard %q; problems %q", console.String(), problems)
	}
}

// Two processes that make the log at the same moment both write to it.
func TestAppendLogTogether(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "redit-local.log")
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for range 8 {
		wg.Go(func() { errs <- appendLog(file, []byte("line\n")) })
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Error(err)
		}
	}
	if text, _ := readTestFile(file); strings.Count(string(text), "line\n") != 8 {
		t.Errorf("the log holds %q", text)
	}
}

// A log moved aside between readLog's two reads, as redit-local run does when
// it grows too large, is read again, so no line is left out, also when the
// new current part is not made yet; a log moved aside at every read is read
// a few times at most (RD-87).
func TestReadLogMovedAside(t *testing.T) { //nolint:paralleltest // sets betweenLogReads.
	for _, tt := range []struct {
		name         string
		makeNew      bool
		always       bool
		older, newer string
	}{
		{"made again", true, false, "b\n", "c\n"},
		{"not made yet", false, false, "b\n", ""},
		{"moved at every read", true, true, "", ""},
	} {
		file := filepath.Join(t.TempDir(), "redit-local.log")
		writeFiles(t, map[string]string{file + ".1": "a\n", file: "b\n"})
		moves := 0
		betweenLogReads = func() {
			if moves > 0 && !tt.always {
				return
			}
			moves++
			if err := os.Rename(file, file+".1"); err != nil {
				t.Error(err)
			}
			if tt.makeNew {
				writeFiles(t, map[string]string{file: "c" + strconv.Itoa(moves) + "\n"})
			}
		}
		older, newer, err := readLog(file)
		betweenLogReads = nil
		switch {
		case err != nil:
			t.Errorf("%s: %v", tt.name, err)
		case tt.always:
			if moves != logReads {
				t.Errorf("%s: read %d times, want %d", tt.name, moves, logReads)
			}
		case string(older) != tt.older || string(newer) != strings.ReplaceAll(tt.newer, "c", "c1"):
			t.Errorf(
				"%s: read %q and %q, want %q and %q",
				tt.name,
				older,
				newer,
				tt.older,
				tt.newer,
			)
		}
	}
}
