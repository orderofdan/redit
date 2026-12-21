package core

import (
	"slices"
	"testing"
)

// The last lines come from the current part, and from the older part when the
// current one has too few; Windows line ends and empty lines do not count.
func TestLastLines(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, older, newer string
		n                  int
		want               []string
	}{
		{"nothing", "", "", 3, nil},
		{"the current part only", "o1\n", "a\nb\nc\nd\n", 3, []string{"b", "c", "d"}},
		{"both parts", "o1\no2\n", "a\r\n\nb", 3, []string{"o2", "a", "b"}},
		{"fewer than asked", "o1\n", "a\n", 5, []string{"o1", "a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := LastLines(tt.older, tt.newer, tt.n); !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
