package main

import "regexp"

// msysDrive matches the start of a Git Bash path such as /c/src/redit.
var msysDrive = regexp.MustCompile(`^/([a-zA-Z])(/|$)`)

// nativePath turns a Git Bash path, as Claude writes in Bash commands on
// Windows, into a Windows path: /c/src/redit becomes c:/src/redit.
func nativePath(path string) string {
	return msysDrive.ReplaceAllString(path, "${1}:/")
}
