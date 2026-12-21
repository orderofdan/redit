//go:build !windows && !darwin

package local

import (
	"testing"

	"github.com/orderofdan/redit/internal/output"
)

// guardLogin has nothing to keep tests from: login changes nothing here
// yet.
func guardLogin() {}

// redit-local login says it does not work here yet, for on and off, before
// it reads any settings.
func TestLoginNotHere(t *testing.T) {
	t.Parallel()
	for _, arg := range []string{"on", "off"} {
		loginSays(t, arg, exitFailed, output.LoginNotHere())
	}
}
