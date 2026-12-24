package core

import "strings"

// TextLines are the lines of a text without their line ends, empty ones left
// out, as the helper's log keeps them.
func TextLines(text string) []string {
	var lines []string
	for line := range strings.Lines(text) {
		if line = strings.TrimRight(line, "\r\n"); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// LogLines are the lines of a log kept in two parts, the older part first,
// oldest first, so the latest line is the last.
func LogLines(older, newer string) []string {
	return append(TextLines(older), TextLines(newer)...)
}
