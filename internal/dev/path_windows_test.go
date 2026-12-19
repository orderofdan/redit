package main

import "testing"

func TestNativePath(t *testing.T) {
	t.Parallel()
	tests := []struct{ name, path, want string }{
		{"Git Bash path", "/c/src/redit/backlog/x.md", "c:/src/redit/backlog/x.md"},
		{"drive alone", "/c", "c:/"},
		{"not a drive", "/usr/bin", "/usr/bin"},
		{"relative", "backlog/x.md", "backlog/x.md"},
		{"Windows path", `C:\src\redit`, `C:\src\redit`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := nativePath(tt.path); got != tt.want {
				t.Errorf("nativePath(%q) = %q, want %q", tt.path, got, tt.want)
			}
		})
	}
}
