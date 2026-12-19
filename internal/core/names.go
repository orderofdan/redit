package core

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// reservedNames are the device names Windows refuses as a file's base name,
// whatever the extension (learn.microsoft.com, Naming Files, Paths, and
// Namespaces). COM and LPT also take the superscript digits 1, 2 and 3.
var reservedNames = func() []string {
	names := []string{"CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$"}
	for _, digit := range []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "¹", "²", "³"} {
		names = append(names, "COM"+digit, "LPT"+digit)
	}
	return names
}()

// SafeName turns the name of a file on the server into a name Windows accepts
// in the helper's sessions folder, changing as little as it can so the editor's
// title and the screen reader still say the real name. Characters Windows
// refuses, which are <>:"/\|?* and the control characters below space, become
// _, and so do bytes that are not UTF-8. A trailing dot or space, which Windows would drop, becomes _. A reserved
// device name, which Windows checks before the first dot, gets a _ after it:
// CON becomes CON_, and nul.tar.gz becomes nul_.tar.gz.
func SafeName(name string) string {
	var safe []rune
	for name != "" {
		r, size := utf8.DecodeRuneInString(name)
		if r == utf8.RuneError && size == 1 || r < 0x20 || strings.ContainsRune(`<>:"/\|?*`, r) {
			r = '_' // bytes that are not UTF-8, such as a Latin-1 name, too
		}
		safe = append(safe, r)
		name = name[size:]
	}
	for i := len(safe) - 1; i >= 0 && (safe[i] == '.' || safe[i] == ' '); i-- {
		safe[i] = '_'
	}
	name = string(safe)
	if name == "" {
		return "_"
	}
	base, rest, dotted := strings.Cut(name, ".")
	device := strings.TrimRight(base, " ") // "CON .txt" is the device too
	if !slices.ContainsFunc(
		reservedNames,
		func(r string) bool { return strings.EqualFold(device, r) },
	) {
		return name
	}
	if dotted {
		return base + "_." + rest
	}
	return base + "_"
}

// computerNames are the names redit-local setup gives computers: lower-case
// letters, digits and hyphens (decision 0008).
var computerNames = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// SocketName reads a computer's name from a forwarded socket's file name,
// redit-NAME.sock, and says whether the name is one setup could have given.
// The name also names the computer's key, so nothing else may pass.
func SocketName(file string) (string, bool) {
	name, ok := strings.CutPrefix(file, "redit-")
	if !ok {
		return "", false
	}
	name, ok = strings.CutSuffix(name, ".sock")
	return name, ok && computerNames.MatchString(name)
}
