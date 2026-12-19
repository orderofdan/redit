package main

import (
	"os"
	"strings"
	"testing"
)

// The repo is licensed GPL-3.0-only (docs/DESIGN.md, License). LICENSE holds
// the GPL-3.0 text, checked by its title, version line and end marker, and the
// README, the design and the changelog name the license.
func TestLicenseIsGPL3Only(t *testing.T) {
	tests := []struct{ file, want string }{
		{"LICENSE", "GNU GENERAL PUBLIC LICENSE"},
		{"LICENSE", "Version 3, 29 June 2007"},
		{"LICENSE", "END OF TERMS AND CONDITIONS"},
		{"README.md", "GPL-3.0-only"},
		{"docs/DESIGN.md", "GPL-3.0-only"},
		{"CHANGELOG.md", "GPL-3.0-only"},
	}
	for _, tt := range tests {
		data, err := os.ReadFile(repoFile(t, tt.file))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), tt.want) {
			t.Errorf("%s does not contain %q", tt.file, tt.want)
		}
	}
}
