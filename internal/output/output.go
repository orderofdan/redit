// Package output builds every line redit and redit-local print, and is the
// only package that prints. Each line starts with a status word (Ready,
// Opened, Saved, Unchanged, Cancelled, Kept, Change, Skipped, Choose, Done,
// Fallback, Removed, OK, Default, Empty, Stopping, Stopped, Not running,
// Problem), names the file first, says the same thing the same way each
// time, and is written to be heard with a screen reader: no tables, symbols
// or redrawn lines. A problem says what happened and what to do next. Tests
// pin every line. The one kind of line without a status word is a numbered
// choice under a Choose line, such as "2, Notepad++.".
package output

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode"
)

// issuesPage is where problems with redit are reported.
const issuesPage = "https://github.com/orderofdan/redit/issues"

// reportIssue ends a next step that asks for a report.
const reportIssue = "report it at " + issuesPage + "."

// Out is where status lines go: standard output.
func Out() io.Writer {
	return os.Stdout
}

// Errors is where problems go: standard error.
func Errors() io.Writer {
	return os.Stderr
}

// Say writes one line. Lines carry text from outside, such as file names and
// errors, which may hold line breaks or escape sequences; each control
// character becomes _, so a line stays one line and never redraws the screen.
func Say(w io.Writer, line string) error {
	return say(w, line, "\n")
}

// say writes line, with any control character in it made visible, and end.
func say(w io.Writer, line, end string) error {
	line = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '_'
		}
		return r
	}, line)
	if _, err := io.WriteString(w, line+end); err != nil {
		return fmt.Errorf("write to the terminal: %w", err)
	}
	return nil
}

// SayRaw says a line on a terminal another program, such as ssh -t, has
// made raw, where a line break needs a carriage return too.
func SayRaw(w io.Writer, line string) error {
	return say(w, line, "\r\n")
}

// numbered is the line of the choice at index i in a list under a Choose
// line, such as "2, Notepad++", the one kind of line without a status word:
// its number first, so a screen reader says each choice on its own. The
// caller ends it.
func numbered(i int, text string) string {
	return strconv.Itoa(i+1) + ", " + text
}
