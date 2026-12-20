package core

import "testing"

func TestParentOf(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, stat string
		want       int
		ok         bool
	}{
		{"bash", "1234 (bash) S 1200 1234 1234 34816 1300 4194560", 1200, true},
		{"spaces and parentheses", "77 (a (b) c) R 5 77 77 0", 5, true},
		{"init", "1 (systemd) S 0 1 1 0", 0, true},
		{"no command", "1234 bash S 1200", 0, false},
		{"cut short", "1234 (bash) S", 0, false},
		{"not a number", "1234 (bash) S x 1", 0, false},
		{"empty", "", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got, ok := ParentOf(tt.stat); got != tt.want || ok != tt.ok {
				t.Errorf("ParentOf(%q) = %d, %v; want %d, %v", tt.stat, got, ok, tt.want, tt.ok)
			}
		})
	}
}

// IsAncestor walks up the parents, and stops at the first process, at a
// parent it cannot read, and after maxAncestors steps.
func TestIsAncestor(t *testing.T) {
	t.Parallel()
	parents := map[int]int{10: 5, 5: 1, 20: 21, 21: 20}
	parent := func(pid int) (int, bool) {
		p, ok := parents[pid]
		return p, ok
	}
	tests := []struct {
		pid, from int
		want      bool
	}{
		{5, 10, true},
		{10, 10, true},
		{1, 10, false}, // the first process is no SSH connection's
		{7, 10, false},
		{7, 30, false}, // a parent it cannot read
		{7, 20, false}, // a loop ends
	}
	for _, tt := range tests {
		if got := IsAncestor(tt.pid, tt.from, parent); got != tt.want {
			t.Errorf("IsAncestor(%d, %d) = %v, want %v", tt.pid, tt.from, got, tt.want)
		}
	}
}
