package core

import "testing"

// cli.js is found in the code.cmd of a VS Code with a folder for each
// release and of one without, and nothing is taken from any other text.
func TestVSCodeCLI(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, text, want string
		ok               bool
	}{
		{
			"a folder for the release",
			"@echo off\r\nsetlocal\r\nset VSCODE_DEV=\r\nset ELECTRON_RUN_AS_NODE=1\r\n" +
				`"%~dp0..\Code.exe" "%~dp0..\1a2b3c4d5e\resources\app\out\cli.js" %*` + "\r\n",
			`1a2b3c4d5e\resources\app\out\cli.js`,
			true,
		},
		{
			"no such folder",
			`"%~dp0..\Code.exe" "%~dp0..\resources\app\out\cli.js" %*`,
			VSCodeCLIDefault,
			true,
		},
		{"outside the folder", `"%~dp0..\Code.exe" "%~dp0..\..\evil\cli.js" %*`, "", false},
		{"a variable", `"%~dp0..\Code.exe" "%~dp0..\%X%\cli.js" %*`, "", false},
		{"none", "@echo off\r\n", "", false},
	}
	for _, tt := range tests {
		if got, ok := VSCodeCLI(tt.text); got != tt.want || ok != tt.ok {
			t.Errorf("%s: %q %v, want %q %v", tt.name, got, ok, tt.want, tt.ok)
		}
	}
}
