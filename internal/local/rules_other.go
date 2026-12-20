//go:build !windows

package local

// defaultEditor is empty outside Windows until M3 finds the system's text
// editor on macOS and Linux; until then the settings must name a command.
const defaultEditor = ""

// rules are the built-in editors; macOS and Linux get theirs in M3.
func rules() []EditorRule {
	return nil
}

// listedPrograms lists no programs: macOS and Linux get their editors' rules
// in M3.
func listedPrograms(string) []string {
	return nil
}
