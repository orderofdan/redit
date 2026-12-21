//go:build !windows

package local

import (
	"strings"
	"testing"

	"github.com/orderofdan/redit/internal/output"
)

// noRunKey has nothing to keep tests from: only Windows has a Run key.
func noRunKey() {}

// redit-local login says it does not work here yet, for on and off, and run
// opens no window of its own.
func TestLoginNotHere(t *testing.T) {
	t.Parallel()
	for _, arg := range []string{"on", "off"} {
		errs := new(strings.Builder)
		if status := Main(
			[]string{"login", arg},
			strings.NewReader(""),
			errs,
			errs,
		); status != exitFailed {
			t.Errorf("login %s gave %d", arg, status)
		}
		if got := errs.String(); got != output.LoginNotHere()+"\n" {
			t.Errorf("login %s said %q", arg, got)
		}
	}
	if window, err := openWindow(func() {}); window != nil || err != nil {
		t.Errorf("a window here: %v, %v", window, err)
	}
}
