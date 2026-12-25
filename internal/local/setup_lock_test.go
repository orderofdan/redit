package local

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// A setup for a server waits while another setup for it, in any letter
// case, holds its lock, saying so once, and goes on once that one lets go;
// a setup for another server does not wait (RD-100).
func TestSetupWaitsForAnother(t *testing.T) {
	keyFile := filepath.Join(t.TempDir(), "redit", "key")
	first := holdSetupLock(t, keyFile, "WEB1")
	stopped, cancel := context.WithCancel(t.Context())
	cancel() // a wait would end at once, so the check fails rather than hangs
	other := &Setup{Host: "web2", KeyFile: keyFile, Out: new(strings.Builder)}
	if release, ok := other.lockServer(stopped); !ok {
		t.Fatal("web2 waited for web1")
	} else {
		release()
	}
	synctest.Test(t, func(t *testing.T) {
		var out strings.Builder
		s := &Setup{Host: "web1", KeyFile: keyFile, Out: &out}
		got := make(chan func(), 1)
		go func() {
			release, _ := s.lockServer(t.Context())
			got <- release
		}()
		time.Sleep(3 * setupLockWait)
		synctest.Wait()
		select {
		case <-got:
			t.Fatal("went on while the other setup held the lock")
		default:
		}
		first()
		release := <-got
		if release == nil {
			t.Fatal("no lock once the other setup let go")
		}
		release()
		if out.String() != output.SetupWaiting("web1")+"\n" {
			t.Errorf("said %q", out.String())
		}
	})
}

// The lock is held from before setup looks for the server's kept key: a
// setup that waited takes the key the other one kept, rather than make a
// second (RD-100).
func TestSetupWaitsBeforeTheKey(t *testing.T) {
	s := newSetup(t, "", &scripted{})
	if _, err := CreateKey(s.KeyFile); err != nil {
		t.Fatal(err)
	}
	first := holdSetupLock(t, s.KeyFile, "web1")
	folder := serverKeysFolder(s.KeyFile)
	kept := make([]byte, proto.KeySize)
	kept[0] = 5
	synctest.Test(t, func(t *testing.T) {
		got := make(chan []byte, 1)
		go func() {
			text, release, ok := s.prepareHere(t.Context())
			if ok {
				release()
			}
			got <- text
		}()
		time.Sleep(2 * setupLockWait)
		synctest.Wait()
		// The other setup keeps its key, then ends.
		if err := writeServerKey(folder, "WEB1", kept); err != nil {
			t.Error(err)
		}
		first()
		if text := <-got; string(text) != proto.KeyText(kept) || s.serverKeyNew {
			t.Errorf("gave %q, new %v; want the key the other setup kept", text, s.serverKeyNew)
		}
	})
	if keys, err := keptKeys(folder); err != nil || len(keys) != 1 {
		t.Errorf("%d keys kept, %v; want 1", len(keys), err)
	}
}

// Ctrl+C while setup waits stops it with nothing changed (RD-100).
func TestSetupStopsWhileWaiting(t *testing.T) {
	keyFile := filepath.Join(t.TempDir(), "redit", "key")
	holdSetupLock(t, keyFile, "web1")
	synctest.Test(t, func(t *testing.T) {
		var out strings.Builder
		s := &Setup{Host: "web1", KeyFile: keyFile, Out: &out}
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan bool, 1)
		go func() {
			_, ok := s.lockServer(ctx)
			done <- ok
		}()
		time.Sleep(2 * setupLockWait)
		cancel()
		if <-done {
			t.Error("took the lock after a stop")
		}
		want := output.SetupWaiting("web1") + "\n" + output.SetupStopped("web1") + "\n"
		if out.String() != want {
			t.Errorf("said %q, want %q", out.String(), want)
		}
	})
}

// doctor HOST, which runs setup as a check, takes no lock and makes no
// folder for it (RD-100).
func TestSetupCheckTakesNoLock(t *testing.T) {
	t.Parallel()
	keyFile := filepath.Join(t.TempDir(), "redit", "key")
	s := &Setup{Host: "web1", KeyFile: keyFile, Out: new(strings.Builder), Check: true}
	release, ok := s.lockServer(t.Context())
	if !ok {
		t.Fatal("the check did not go on")
	}
	release()
	if _, err := os.Stat(serverKeysFolder(keyFile)); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the check made the folder: %v", err)
	}
}

// setup stopped while it waits for another setup of the same server asks
// nothing of the server and changes nothing (RD-100).
func TestSetupRunWaitsBeforeTheServer(t *testing.T) {
	t.Parallel()
	s := newSetup(t, "y\ny\n", &scripted{})
	s.keyText(t)
	holdSetupLock(t, s.KeyFile, "Web1")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if status := s.Run(ctx); status != exitFailed || len(s.server.scripts) != 0 {
		t.Errorf("status %d, %d scripts sent", status, len(s.server.scripts))
	}
	if !strings.HasSuffix(
		s.out.String(),
		output.SetupWaiting("web1")+"\n"+output.SetupStopped("web1")+"\n",
	) {
		t.Errorf("said %q", s.out.String())
	}
}

// A lock file setup cannot open is said, naming it (RD-100).
func TestSetupLockFails(t *testing.T) {
	t.Parallel()
	keyFile := filepath.Join(t.TempDir(), "redit", "key")
	file := setupLockFile(serverKeysFolder(keyFile), "web1")
	if err := os.MkdirAll(file, 0o700); err != nil { // a folder where the lock file goes
		t.Fatal(err)
	}
	var errs strings.Builder
	s := &Setup{Host: "web1", KeyFile: keyFile, Out: new(strings.Builder), Errors: &errs}
	if _, ok := s.lockServer(t.Context()); ok {
		t.Fatal("went on without the lock")
	}
	if want := "Problem: setup for web1 could not lock " + file + " ("; !strings.HasPrefix(
		errs.String(),
		want,
	) {
		t.Errorf("said %q, want it to start %q", errs.String(), want)
	}
}
