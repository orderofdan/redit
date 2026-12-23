package core

import (
	"regexp"
	"strings"
)

// VSCodeCLIDefault is where VS Code kept cli.js, relative to its install
// folder, before its updates put it in a folder named for each release.
const VSCodeCLIDefault = `resources\app\out\cli.js`

// vscodeCLI finds the cli.js path in VS Code's bin\code.cmd, which runs
// "%~dp0..\Code.exe" "%~dp0..\FOLDER\resources\app\out\cli.js" %*.
var vscodeCLI = regexp.MustCompile(`"%~dp0\.\.\\([^"]*\\cli\.js)"`)

// VSCodeCLI gives the path of VS Code's cli.js relative to its install
// folder, as its bin\code.cmd names it, or false when the text names none or
// names one outside the folder (RD-49; docs/research/local-editors.md).
func VSCodeCLI(codeCmd string) (string, bool) {
	m := vscodeCLI.FindStringSubmatch(codeCmd)
	if len(m) < 2 || strings.Contains(m[1], "..") || strings.Contains(m[1], "%") {
		return "", false
	}
	return m[1], true
}
