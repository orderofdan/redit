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

	"github.com/orderofdan/redit/internal/core"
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
		stillWaiting(t, got)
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
	blockLockFile(t, file)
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

// holdConfigLock takes the SSH config's lock beside s's key, as another
// setup changing the config does (holdLock).
func holdConfigLock(t *testing.T, s aSetup) (release func()) {
	t.Helper()
	return holdLock(t, configLockFile(s))
}

// configLockFile is the SSH config's lock file beside s's key.
func configLockFile(s aSetup) string {
	return filepath.Join(filepath.Dir(s.KeyFile), configLock)
}

// A setup that would change the SSH config waits, saying so, while another
// setup changes it. When that one changed the config, the waiting one
// writes nothing, so the other's lines stay; when it left the config as it
// was, the waiting one goes on and writes its lines (RD-102).
func TestSetupWaitsForTheConfig(t *testing.T) {
	for _, changed := range []bool{true, false} {
		s := configCase(t, "Host a\n")
		other := holdConfigLock(t, s)
		synctest.Test(t, func(t *testing.T) {
			done := make(chan int, 1)
			go func() { done <- s.Run(t.Context()) }()
			stillWaiting(t, done)
			if changed {
				s.config(t, "Host a\nHost other\n") // the other setup's lines
			}
			other()
			want := exitOK
			if changed {
				want = exitFailed
			}
			if status := <-done; status != want {
				t.Errorf("changed %v: status %d", changed, status)
			}
		})
		if !strings.Contains(s.out.String(), output.ConfigWaiting(s.ConfigFile)+"\n") {
			t.Errorf("changed %v: did not say it waits: %q", changed, s.out.String())
		}
		got, _ := readTestFile(s.ConfigFile)
		switch {
		case changed && (string(got) != "Host a\nHost other\n" ||
			s.err.String() != output.ConfigChangedMeanwhile(s.ConfigFile, "web1", false)+"\n"):
			t.Errorf("changed: the config holds %q, errors %q", got, s.err.String())
		case !changed && !strings.Contains(string(got), forward):
			t.Errorf("unchanged: the config holds %q, errors %q", got, s.err.String())
		}
	}
}

// The SSH config's lock is held while ssh -G checks the config and while
// setup puts it back, and let go once setup ends (RD-102).
func TestSetupHoldsTheConfigLock(t *testing.T) {
	t.Parallel()
	for _, used := range []bool{true, false} {
		s := configCase(t, "Host a\n")
		resolve := s.Resolve
		held := 0
		s.Resolve = func(ctx context.Context, host string) (string, error) {
			if _, err := lockAt(configLockFile(s), false); errors.Is(err, errLockHeld) {
				held++
			}
			if !used { // ssh ignores the lines, so setup puts the config back
				return "\nuser bob\n", nil
			}
			return resolve(ctx, host)
		}
		s.putConfig = func(file string, content []byte, existed bool) error {
			if _, err := lockAt(configLockFile(s), false); errors.Is(err, errLockHeld) {
				held++
			}
			return putConfig(file, content, existed)
		}
		s.Run(t.Context())
		if want := 2; !used && held < want || used && held != want {
			t.Errorf("used %v: the lock was held at %d of the steps", used, held)
		}
		release, err := lockAt(configLockFile(s), false)
		if err != nil {
			t.Fatalf("used %v: after setup: %v", used, err)
		}
		release()
	}
}

// Ctrl+C while setup waits for the SSH config stops it with the config as
// it was, saying whether the server was changed (RD-102).
func TestSetupStopsWaitingForTheConfig(t *testing.T) {
	for _, install := range []bool{false, true} {
		s := configCase(t, "Host a\n")
		if install { // redit is not on the server yet, so setup installs it first
			s = newSetup(t, "y\ny\n", &scripted{})
			key := s.keyText(t)
			s.server.answers = []string{
				probeAnswer(core.Sum(key), "", core.DirPrivate),
				probeAnswer(core.Sum(key), core.Sum(testProgram), core.DirPrivate), // installed
			}
			s.config(t, "Host a\n")
		}
		holdConfigLock(t, s)
		synctest.Test(t, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			done := make(chan int, 1)
			go func() { done <- s.Run(ctx) }()
			stillWaiting(t, done)
			cancel()
			if status := <-done; status != exitFailed {
				t.Errorf("install %v: status %d", install, status)
			}
		})
		stopped := output.SetupStopped("web1")
		if install {
			stopped = output.SetupStoppedBeforeConfig("web1")
		}
		if want := output.ConfigWaiting(
			s.ConfigFile,
		) + "\n" + stopped + "\n"; !strings.HasSuffix(
			s.out.String(),
			want,
		) {
			t.Errorf("install %v: said %q, want it to end %q", install, s.out.String(), want)
		}
		if got, _ := readTestFile(s.ConfigFile); string(got) != "Host a\n" {
			t.Errorf("install %v: the config holds %q", install, got)
		}
	}
}

// An SSH config lock setup cannot take is said, naming it, and the config
// stays as it was (RD-102).
func TestSetupConfigLockFails(t *testing.T) {
	t.Parallel()
	s := configCase(t, "Host a\n")
	blockLockFile(t, configLockFile(s))
	if status := s.Run(t.Context()); status != exitFailed {
		t.Errorf("status %d", status)
	}
	if want := "Problem: setup for web1 could not lock " + configLockFile(
		s,
	) + " ("; !strings.HasPrefix(
		s.err.String(),
		want,
	) {
		t.Errorf("said %q, want it to start %q", s.err.String(), want)
	}
	if got, _ := readTestFile(s.ConfigFile); string(got) != "Host a\n" {
		t.Errorf("the config holds %q", got)
	}
}
