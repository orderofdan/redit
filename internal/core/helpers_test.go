package core

import "testing"

// A stringCase is one input to a function from text to text, and what it must
// give.
type stringCase struct{ name, in, want string }

// checkStrings runs each case through fn as a named, parallel subtest.
func checkStrings(t *testing.T, fnName string, fn func(string) string, tests []stringCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := fn(tt.in); got != tt.want {
				t.Errorf("%s(%q) = %q, want %q", fnName, tt.in, got, tt.want)
			}
		})
	}
}
