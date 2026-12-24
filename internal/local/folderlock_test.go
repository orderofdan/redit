package local

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The sessions folder's locks are held by one process at a time, also two
// opens within one, and go when let go; lock files are no session (RD-93).
func TestLockSessions(t *testing.T) {
	t.Parallel()
	root := filepath.Join(t.TempDir(), "sessions")
	release, err := lockSessions(root, runLock, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = lockSessions(root, runLock, false); !errors.Is(err, errLockHeld) {
		t.Errorf("a second lock: %v, want errLockHeld", err)
	}
	release()
	again, err := lockSessions(root, runLock, false)
	if err != nil {
		t.Fatalf("after letting go: %v", err)
	}
	again()
	if folders, err := sessionFolders(root); err != nil || len(folders) != 0 {
		t.Errorf("session folders %v, %v; want none", folders, err)
	}
}

// The removal of old folders waits for the change lock, which redit-local
// sessions open holds while it notes a reopening, and keeps a folder opened
// again meanwhile rather than remove it from under the editor (RD-93).
func TestRemoveOldWaitsForReopen(
	t *testing.T,
) { //nolint:paralleltest // times the lock against real time.
	root := t.TempDir()
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	old := filepath.Join(root, "20261101-120000-aaaaaaaa")
	writeFiles(t, map[string]string{filepath.Join(old, "1", "hosts"): "copy\n"})
	release, err := lockSessions(root, changeLock, false)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- RemoveOld(root, now) }()
	// As reopen does while it holds the lock: note the reopening.
	text, err := json.Marshal(sessionAbout{Paths: []string{"/etc/hosts"}, Reopened: now})
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, map[string]string{filepath.Join(old, aboutFile): string(text)})
	release()
	if err = <-done; err != nil {
		t.Fatal(err)
	}
	if _, statErr := os.Stat(old); statErr != nil {
		t.Errorf("the folder opened again was removed: %v", statErr)
	}
	again, err := lockSessions(root, changeLock, false)
	if err != nil {
		t.Fatalf("RemoveOld kept the lock: %v", err)
	}
	again()
}
