//go:build !windows

package local

import "testing"

// redit-local run opens no window of its own here.
func TestNoWindowHere(t *testing.T) {
	t.Parallel()
	if window, err := openWindow(func() {}); window != nil || err != nil {
		t.Errorf("a window here: %v, %v", window, err)
	}
}
