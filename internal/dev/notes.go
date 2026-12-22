package main

import (
	"os"
	"strings"
)

// changelogFile is the changelog the release notes come from.
const changelogFile = "CHANGELOG.md"

// runNotes prints the notes of the release tag names, such as v0.1.0, from
// changelog: the body of its section for that version, for the release
// workflow, which sends what it prints to the release (RD-5.2). Problems go
// to the error output, so they reach the workflow's log, not the notes.
func runNotes(args []string, e *env, changelog string) bool {
	if len(args) != 1 {
		e.errOut.line(msgUsage)
		return false
	}
	text, err := os.ReadFile(changelog) //nolint:gosec // G304: the repo's changelog.
	if err != nil {
		e.errOut.line(msgFailed("reading " + changelog))
		e.errOut.line(err.Error())
		return false
	}
	notes, ok := releaseNotes(string(text), args[0])
	if !ok {
		e.errOut.line(msgNoNotes(args[0]))
		return false
	}
	e.out.line(notes)
	return true
}

// versionHeading is the changelog's heading for the version a tag names,
// without the date after it.
func versionHeading(tag string) string {
	return "## [" + strings.TrimPrefix(tag, "v") + "]"
}

// releaseNotes is the body of the section for tag in a changelog in the Keep
// a Changelog form, from its heading to the next section, without blank
// lines around it; false when there is none or it is empty.
func releaseNotes(changelog, tag string) (string, bool) {
	heading := versionHeading(tag)
	var body []string
	in := false
	for line := range strings.Lines(changelog) {
		line = strings.TrimRight(line, "\r\n")
		switch {
		case line == heading || strings.HasPrefix(line, heading+" "):
			in = true
		case in && strings.HasPrefix(line, "## "):
			in = false
		case in:
			body = append(body, line)
		}
	}
	notes := strings.TrimSpace(strings.Join(body, "\n"))
	return notes, notes != ""
}
