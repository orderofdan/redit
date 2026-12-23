package local

import (
	"slices"
	"testing"
)

// On Linux, VS Code's code command is where its packages and its snap put it
// (RD-51).
func TestVSCodePlacesLinux(t *testing.T) {
	t.Parallel()
	want := []string{"/usr/bin/code", "/snap/bin/code", "/usr/share/code/bin/code"}
	if got := Rule("vscode").places; !slices.Equal(got, want) {
		t.Errorf("places %q, want %q", got, want)
	}
}
