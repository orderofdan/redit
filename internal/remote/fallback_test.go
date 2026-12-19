package remote

import (
	"testing"

	"github.com/orderofdan/redit/internal/output"
)

// Each fallback error has its own line.
func TestFallbackProblem(t *testing.T) {
	t.Parallel()
	for err, want := range map[error]string{
		&fallbackError{program: "nano -R", err: errFallbackMissing}:         output.FallbackMissing("nano -R"),
		&fallbackError{program: "/usr/bin/editor", err: errFallbackIsRedit}: output.FallbackIsRedit("/usr/bin/editor"),
		errNoFallback:   output.NoFallback(),
		errFallbackLoop: output.FallbackLoop(),
	} {
		if got := fallbackProblem(err); got != want {
			t.Errorf("%v: got %q, want %q", err, got, want)
		}
	}
}

// Only a redit that the fallback editor started itself, or that a script it
// replaced itself with started, is a loop: the marker names that process or
// its parent. One started further down, such as by git from a shell inside
// vi, falls back as usual.
func TestStartedByFallback(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, marker string
		pid, ppid    int
		want         bool
	}{
		{"no marker", "", 100, 50, false},
		{"a script exec'd redit", "100", 100, 50, true},
		{"the editor started redit", "50", 100, 50, true},
		{"further down", "20", 100, 50, false},
		{"not a number", "1", 100, 50, false},
	}
	for _, tt := range tests {
		if got := startedByFallback(tt.marker, tt.pid, tt.ppid); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}
