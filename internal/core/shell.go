package core

import (
	"regexp"
	"strings"
)

// plainWord is a path the shell takes as it is.
var plainWord = regexp.MustCompile(`^[A-Za-z0-9_./+@%:,=-]+$`)

// ShellQuote quotes a path for sh, only when it needs it, so a plain path
// stays as it is, as a user would type it.
func ShellQuote(s string) string {
	if plainWord.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
