package local

import "testing"

// newSession makes a session in a temporary folder and closes it when the
// test ends, so an open folder never blocks the folder's cleanup on Windows.
func newSession(t *testing.T, paths ...string) *Session {
	t.Helper()
	s, err := NewSession(t.TempDir(), paths, sessionTime)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}
