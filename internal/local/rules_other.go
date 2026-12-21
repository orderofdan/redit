//go:build !windows

package local

// rules are the built-in editors; macOS and Linux get theirs in M3.
func rules() []EditorRule {
	return nil
}

// listedPrograms lists no programs: macOS and Linux get their editors' rules
// in M3.
func listedPrograms(string) []string {
	return nil
}
