package local

// rules are the built-in editors on Linux: VS Code, through the code command
// its packages and its snap install (RD-51).
func rules() []EditorRule {
	return []EditorRule{
		vscodeRule("code", []string{"/usr/bin/code", "/snap/bin/code", "/usr/share/code/bin/code"}),
	}
}
