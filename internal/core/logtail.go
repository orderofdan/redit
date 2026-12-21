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

// LastLines are the last n lines of a log kept in two parts, the older part
// first, oldest first, so the latest line is said last.
func LastLines(older, newer string, n int) []string {
	lines := append(TextLines(older), TextLines(newer)...)
	return lines[max(0, len(lines)-n):]
}
