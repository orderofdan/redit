package local

import "os"

// vscodeInApp is where VS Code's app keeps its code command.
const vscodeInApp = "/Applications/Visual Studio Code.app/Contents/Resources/app/bin/code"

// rules are the built-in editors on macOS: VS Code, through the code command
// in its app, in Applications or the user's own (RD-51).
func rules() []EditorRule {
	places := []string{vscodeInApp}
	if home, err := os.UserHomeDir(); err == nil {
		places = append(places, home+vscodeInApp)
	}
	return []EditorRule{vscodeRule("code", places)}
}
