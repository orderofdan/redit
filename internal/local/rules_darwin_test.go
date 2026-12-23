package local

import (
	"slices"
	"testing"
)

// On macOS, VS Code's code command is found in its app, in Applications or
// the user's own (RD-51).
func TestVSCodePlacesMac(t *testing.T) {
	t.Setenv("HOME", "/Users/u")
	want := []string{
		"/Applications/Visual Studio Code.app/Contents/Resources/app/bin/code",
		"/Users/u/Applications/Visual Studio Code.app/Contents/Resources/app/bin/code",
	}
	if got := Rule("vscode").places; !slices.Equal(got, want) {
		t.Errorf("places %q, want %q", got, want)
	}
}
