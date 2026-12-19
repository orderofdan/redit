//go:build !e2e

package remote

import "os/user"

// lookupUser finds a user in the user database. The end-to-end tests build
// redit with the e2e tag, which replaces it (lookup_e2e.go).
func lookupUser(uid string) (*user.User, error) {
	return user.LookupId(uid) //nolint:wrapcheck // homeOf only checks that it failed.
}
