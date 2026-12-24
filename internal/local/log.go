package local

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// logLimit is the size past which the log starts again, its old lines kept in
// redit-local.log.1, so the two never hold much more than twice this.
const logLimit = 1 << 20

// logLines is how many of the latest lines redit-local log says.
const logLines = 20

// LogFile is the helper's log, beside its sessions folder.
func LogFile() (string, error) {
	sessions, err := SessionsRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(sessions), "redit-local.log"), nil
}

// helperLog adds the helper's lines to its log, each with the time it was
// said. It opens the file for each line and closes it again: lines are few,
// redit-local log can read it at any time, and on Windows, where an open file
// cannot be renamed, the log can be moved aside.
type helperLog struct {
	mu      sync.Mutex
	file    string
	limit   int64
	now     func() time.Time
	problem func(line string) // says a failure on the console, once
	failed  bool
}

// Write adds each line of p, as output.Say gives them. A failure is said
// once, through problem, and not given back: the console's lines go on, and a
// hidden helper's notifications say its problems.
func (l *helperLog) Write(p []byte) (int, error) {
	var text strings.Builder
	for _, line := range core.TextLines(string(p)) {
		text.WriteString(output.LogLine(line, l.now()) + "\n")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.add(text.String()); err != nil && !l.failed {
		l.failed = true
		l.problem(output.LogNotWritten(l.file, err))
	}
	return len(p), nil
}

// add writes text to the log, first moving a log past its limit aside to .1.
// When the move is refused, as Windows refuses while another program holds
// the log open, the lines go on in it and the next line tries again; past
// twice the limit, the log starts again in place, saying why, so it never
// grows without end.
func (l *helperLog) add(text string) error {
	info, err := os.Stat(l.file)
	if err == nil && info.Size() >= l.limit {
		moveErr := os.Rename(l.file, l.file+".1")
		if moveErr != nil && info.Size() >= 2*l.limit {
			if err := os.Truncate(l.file, 0); err != nil {
				return fmt.Errorf("start %s again: %w", l.file, err)
			}
			text = output.LogLine(
				output.LogStartedAgain(l.file+".1", moveErr),
				l.now(),
			) + "\n" + text
		}
	}
	return appendLog(l.file, []byte(text))
}

// appendLog adds text to the end of the log, making it, only its owner able
// to use it, when there is none.
func appendLog(file string, text []byte) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return fmt.Errorf("make the folder of %s: %w", file, err)
	}
	f, err := openLog(file)
	if err != nil {
		return err
	}
	_, err = f.Write(text)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("write %s: %w", file, err)
	}
	return nil
}

// tee writes to the console and to the log, which says its own failures, so
// a line reaches the console whatever happens to the log.
type tee struct {
	console, log io.Writer
}

func (t tee) Write(p []byte) (int, error) {
	_, _ = t.log.Write(p) // helperLog says its failure itself, once
	n, err := t.console.Write(p)
	if err != nil {
		return n, fmt.Errorf("write to the terminal: %w", err)
	}
	return n, nil
}

// logged gives out and errs that also write to the helper's log; when the
// log cannot be written, they are out and errs as they are, with the line
// that says so, for the helper to say once and go on without the log.
func logged(out, errs io.Writer) (loggedOut, loggedErrs io.Writer, problem string) {
	file, err := LogFile()
	if err == nil {
		err = appendLog(file, nil)
	}
	if err != nil {
		return out, errs, output.LogNotWritten(file, err)
	}
	log := &helperLog{file: file, limit: logLimit, now: time.Now, problem: func(line string) {
		_ = output.Say(errs, line) // as above
	}}
	return tee{out, log}, tee{errs, log}, ""
}

// historyLines is how many of the latest session ends redit-local history
// says.
const historyLines = 50

// RunLog is redit-local log: it says the latest lines of the helper's log.
func RunLog(_ context.Context, out, errs io.Writer) int {
	file, lines, ok := logLinesFor("log", errs)
	if !ok {
		return exitFailed
	}
	lines = lines[max(0, len(lines)-logLines):]
	if len(lines) == 0 {
		_ = output.Say(out, output.LogEmpty(file))
	}
	for _, line := range lines {
		_ = output.Say(out, line) // the terminal is gone if this fails
	}
	return exitOK
}

// RunHistory is redit-local history: it says how the latest sessions ended,
// newest first, each as the helper said it, with its time, from its log
// (RD-71).
func RunHistory(_ context.Context, out, errs io.Writer) int {
	file, lines, ok := logLinesFor("history", errs)
	if !ok {
		return exitFailed
	}
	var ends []string
	for i := len(lines) - 1; i >= 0 && len(ends) < historyLines; i-- {
		if output.IsSessionEnd(lines[i]) {
			ends = append(ends, lines[i])
		}
	}
	if len(ends) == 0 {
		_ = output.Say(out, output.HistoryEmpty(file))
	}
	for _, line := range ends {
		_ = output.Say(out, line) // the terminal is gone if this fails
	}
	return exitOK
}

// logLinesFor reads every line of the helper's log, older part first, for
// the command, saying the problem when it cannot.
func logLinesFor(command string, errs io.Writer) (file string, lines []string, ok bool) {
	file, err := LogFile()
	var older, newer []byte
	if err == nil {
		older, newer, err = readLog(file)
	}
	if err != nil {
		_ = output.Say(errs, output.LogUnreadable(command, file, err)) // nowhere else to report it
		return file, nil, false
	}
	return file, core.LogLines(string(older), string(newer)), true
}

// readLog reads the log's older and current parts; a part that is not there
// is empty. A running redit-local run moves the current part aside when it
// grows too large, and a move between the two reads would leave its lines out, so the
// reads are made again, a few times at most, when the current part read is
// not the one that was there before the older was read (RD-87).
func readLog(file string) (older, newer []byte, err error) {
	for range logReads {
		before := openedInfo(file)
		if older, _, err = readLogPart(file + ".1"); err != nil {
			return nil, nil, err
		}
		if betweenLogReads != nil {
			betweenLogReads()
		}
		var now os.FileInfo
		if newer, now, err = readLogPart(file); err != nil {
			return nil, nil, err
		}
		// A current part gone or another one since was moved aside; one
		// not there at first was being made, with its lines in the older.
		if before == nil || now != nil && os.SameFile(before, now) {
			break
		}
	}
	return older, newer, nil
}

// logReads is how many times readLog reads the log's parts at most, should
// redit-local run move one aside each time.
const logReads = 3

// betweenLogReads is called between readLog's reads of the older and the
// current part; only tests set it, to move the log aside as a run could.
var betweenLogReads func()

// openedInfo is the file at name as an open handle sees it, so that on
// Windows, where a FileInfo from os.Stat finds its file by name only when it
// is compared, it still names the file that was there; nil when none is.
func openedInfo(name string) os.FileInfo {
	f, err := os.Open(name) //nolint:gosec // G304: redit-local's own log, at its fixed place.
	if err != nil {
		return nil
	}
	defer f.Close() //nolint:errcheck // read only.
	info, err := f.Stat()
	if err != nil {
		return nil
	}
	return info
}

// readLogPart reads one part of the log and gives the file it read, or
// nothing for a part that is not there.
func readLogPart(name string) ([]byte, os.FileInfo, error) {
	f, err := os.Open(name) //nolint:gosec // G304: redit-local's own log, at its fixed place.
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", name, err)
	}
	defer f.Close() //nolint:errcheck // read only.
	info, err := f.Stat()
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", name, err)
	}
	text, err := io.ReadAll(f)
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", name, err)
	}
	return text, info, nil
}
