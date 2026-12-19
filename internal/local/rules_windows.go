package local

import (
	"os"
	"path/filepath"
)

// defaultEditor is the rule used when the settings name no editor: classic
// Notepad, the system's text editor on Windows. Asking the system for the
// user's chosen editor comes in M3.
const defaultEditor = "notepad"

// rules are the built-in editors on Windows, with the paths their installers
// use (docs/research/local-editors.md). Where Store Notepad is installed, the
// System32 path opens it instead of classic Notepad. Notepad++ gets its own
// window, with no session or tab bar.
func rules() []EditorRule {
	return []EditorRule{
		{
			Name: "notepad", Display: "Notepad",
			Program: filepath.Join(envOr("SystemRoot", `C:\Windows`), "System32", "notepad.exe"),
		},
		{
			Name:    "notepad++",
			Display: "Notepad++",
			Program: filepath.Join(
				envOr("ProgramFiles", `C:\Program Files`),
				"Notepad++",
				"notepad++.exe",
			),
			Args: []string{"-multiInst", "-nosession", "-notabbar"},
		},
	}
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
