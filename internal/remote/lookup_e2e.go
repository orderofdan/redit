//go:build e2e

package remote

import (
	"errors"
	"os/user"
)

// lookupUser, in the end-to-end tests' build only, finds no user, so redit
// takes HOME as it does for a user from LDAP. The tests' sshd sets HOME to a
// temporary folder, which keeps redit out of the real home folder (RD-2.6).
func lookupUser(string) (*user.User, error) {
	return nil, errors.New("the e2e build reads no user database")
}
