package core

import (
	"slices"
	"testing"
)

// The lines come from the older part first, then the current part; Windows
// line ends and empty lines do not count.
func TestLogLines(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, older, newer string
		want               []string
	}{
		{"nothing", "", "", nil},
		{"the current part only", "", "a\nb\n", []string{"a", "b"}},
		{"both parts", "o1\no2\n", "a\r\n\nb", []string{"o1", "o2", "a", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := LogLines(tt.older, tt.newer); !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
