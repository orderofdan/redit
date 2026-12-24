//go:build linux || darwin || freebsd

package remote

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/orderofdan/redit/internal/core"

	"github.com/orderofdan/redit/internal/output"
)

// A run after a write that was cut off asks about its kept original first:
// R puts it back and removes it, D removes it, Enter leaves both; then the
// run goes on with its own files. Where the file is gone, only D and Enter
// are offered (that R then does nothing is in core's TestRestoreAnswerOf).
func TestEditOffersKept(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ name, keys, want, holds string }{
		{"r", "r", "", "old\n"},
		{"d", "d", "", "ne"},
		{"Enter", "\r", "", "ne"},
		{"gone", "\r", "gone", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e := newEditTest(t, nil)
			cut := writeTestFile(t, "")
			kept := keptFor(t, e.ed.Places.Copies, cut, "", "ne")
			question := output.Interrupted(cut, kept)
			if tt.want == "gone" {
				if err := os.Remove(cut); err != nil {
					t.Fatal(err)
				}
				question = output.InterruptedGone(cut, kept)
			}
			e.start(e.file)
			e.waitForScreen(t, question)
			e.answer(t, tt.keys)
			last := map[string]string{
				"r": output.Restored(cut), "d": output.KeptDeleted(cut), "\r": output.KeptLeft(cut),
			}[tt.keys]
			e.waitForScreen(t, last)
			e.finish(t)
			if tt.want == "gone" {
				if _, err := os.Stat(cut); err == nil {
					t.Error("a file that was gone was made")
				}
			} else if got := readTestFile(t, cut); got != tt.holds {
				t.Errorf("the file holds %q, want %q", got, tt.holds)
			}
			stays := tt.keys == "\r" || tt.want == "gone"
			_, keptErr := os.Stat(kept)
			_, recordErr := os.Stat(kept + keptRecord)
			if (keptErr == nil) != stays || (recordErr == nil) != stays {
				t.Errorf("kept %v, record %v; want both there: %v", keptErr, recordErr, stays)
			}
			if left := leftInCopies(e.ed.Places.Copies); !stays && len(left) > 0 {
				t.Errorf("left in the copies folder: %v", left)
			}
		})
	}
}

// Each kept original is asked about in turn, before the question about a new
// file; a signal at one ends the run, leaving it and the rest for later.
func TestEditOffersKeptInTurn(t *testing.T) {
	t.Parallel()
	e := newEditTest(t, nil)
	e.ed.CreateAsks = true
	first, second := writeTestFile(t, ""), writeTestFile(t, "")
	keptFirst := keptFor(t, e.ed.Places.Copies, first, "", "ne")
	keptSecond := keptFor(t, e.ed.Places.Copies, second, "", "ne")
	fresh := newTestFile(t)
	e.start(fresh)
	// The folder is read in name order, which the random part of each name decides.
	order := []struct{ file, kept string }{{first, keptFirst}, {second, keptSecond}}
	if filepath.Base(keptSecond) < filepath.Base(keptFirst) {
		order[0], order[1] = order[1], order[0]
	}
	e.waitForScreen(t, output.Interrupted(order[0].file, order[0].kept))
	e.answer(t, "\r")
	e.waitForScreen(t, output.KeptLeft(order[0].file))
	e.waitForScreen(t, output.Interrupted(order[1].file, order[1].kept))
	waitForRaw(t, e.slave)
	e.stop <- syscall.SIGHUP
	if status := e.finish(t); status != 1 {
		t.Errorf("status %d, want 1", status)
	}
	e.waitForScreen(t, output.CancelledWithNew(nil, []string{"new.conf"}))
	if strings.Contains(e.screen.String(), output.CreateAsk([]string{"new.conf"})) {
		t.Error("the create question came after a signal")
	}
	for _, kept := range []string{keptFirst, keptSecond} {
		if _, err := os.Stat(kept + keptRecord); err != nil {
			t.Errorf("%s was not left for later: %v", kept, err)
		}
	}
}

// What a run says of a kept original follows its file: a caller's copy and
// a file changed long after the write offer only D and Enter, and a file that
// holds its original is settled without a word.
func TestEditOffersKeptByState(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"a caller's copy", "changed since", "settled"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEditTest(t, nil)
			file := writeTestFile(t, "")
			shown, holds := "", "ne"
			switch name {
			case "a caller's copy":
				shown = "/etc/hosts"
			case "settled":
				holds = "old\n"
			}
			kept := keptFor(t, e.ed.Places.Copies, file, shown, holds)
			if name == "changed since" {
				later := time.Now().Add(2 * changedAfter)
				if err := os.Chtimes(file, later, later); err != nil {
					t.Fatal(err)
				}
			}
			e.start(e.file)
			switch name {
			case "a caller's copy":
				e.waitForScreen(t, output.InterruptedCopy("/etc/hosts", file, kept))
				e.answer(t, "\r")
			case "changed since":
				e.waitForScreen(t, output.InterruptedChanged(file, kept))
				e.answer(t, "\r")
			}
			e.finish(t)
			if name == "settled" {
				if strings.Contains(e.screen.String(), "Kept:") {
					t.Errorf("a settled write was asked about: %q", e.screen.String())
				}
				if left := leftInCopies(e.ed.Places.Copies); len(left) > 0 {
					t.Errorf("left in the copies folder: %v", left)
				}
			}
			if got := readTestFile(t, file); got != holds {
				t.Errorf("the file holds %q, want %q", got, holds)
			}
		})
	}
}

// R on a file of a session whose other file was not written puts its
// original back, so neither holds the edit; the other is not asked about.
func TestEditRestoresPartial(t *testing.T) {
	t.Parallel()
	e := newEditTest(t, nil)
	files := []string{writeTestFile(t, ""), writeTestFile(t, "")}
	kept := keptBatch(t, e.ed.Places.Copies, files, []string{"new\n", "old\n"})
	e.start(e.file)
	e.waitForScreen(t, output.InterruptedPartial(files[0], kept[0]))
	e.answer(t, "r")
	e.waitForScreen(t, output.Restored(files[0]))
	e.finish(t)
	if got := readTestFile(t, files[0]); got != "old\n" {
		t.Errorf("the edited file holds %q, want its original", got)
	}
	if strings.Contains(e.screen.String(), files[1]) {
		t.Errorf("the file not written was asked about: %q", e.screen.String())
	}
}

// Once R or D has settled the file of a session that held the edit, the
// session's file that still holds its original is settled in the same run,
// without a word; while one is left for later, it stays (RD-88).
func TestEditSettlesHeld(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ name, key string }{{"r", "r"}, {"d", "d"}, {"Enter", "\r"}} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e := newEditTest(t, nil)
			files := []string{writeTestFile(t, ""), writeTestFile(t, "")}
			kept := keptBatch(t, e.ed.Places.Copies, files, []string{"new\n", "old\n"})
			e.start(e.file)
			e.waitForScreen(t, output.InterruptedPartial(files[0], kept[0]))
			e.answer(t, tt.key)
			e.finish(t)
			left := leftInCopies(e.ed.Places.Copies)
			if tt.key == "\r" {
				for _, k := range kept {
					for _, name := range []string{k, k + keptRecord} {
						if _, err := os.Stat(name); err != nil {
							t.Errorf("left for later, yet %s is gone: %v", name, err)
						}
					}
				}
			} else if len(left) != 0 {
				t.Errorf("left in the copies folder: %q", left)
			}
			if got := readTestFile(t, files[1]); got != "old\n" {
				t.Errorf("the untouched file holds %q", got)
			}
		})
	}
}

// R on a file another program holds a lock on says that it waits, then puts
// the original back once the lock is gone (RD-80).
func TestEditRestoreWaitsForALock(t *testing.T) {
	t.Parallel()
	e := newEditTest(t, nil)
	files := []string{writeTestFile(t, ""), writeTestFile(t, "")}
	kept := keptBatch(t, e.ed.Places.Copies, files, []string{"new\n", "old\n"})
	e.start(e.file)
	e.waitForScreen(t, output.InterruptedPartial(files[0], kept[0]))
	other := holdLock(t, files[0])
	e.answer(t, "r")
	e.waitForScreen(t, waitingLine(files[0]))
	_ = other.Close()
	e.waitForScreen(t, output.Restored(files[0]))
	e.finish(t)
	if got := readTestFile(t, files[0]); got != "old\n" {
		t.Errorf("the file holds %q, want its original", got)
	}
}

// A write made through a link and cut off is asked about by the file the
// link leads to, and R puts the original back into that file, leaving the
// link as it is, also once it leads to another file, which R leaves alone
// (RD-60).
func TestEditRestoresThroughALink(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name  string
		moved bool
	}{{"as it was", false}, {"pointed elsewhere", true}} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e := newEditTest(t, nil)
			target, link := linkedTestFile(t)
			kept := keptFor(t, e.ed.Places.Copies, link, "", "ne")
			leadsTo := target
			if tt.moved {
				leadsTo = linkInPlace(t, link)
			}
			e.start(e.file)
			e.waitForScreen(t, output.Interrupted(target, kept))
			e.answer(t, "r")
			e.waitForScreen(t, output.Restored(target))
			e.finish(t)
			if got := readTestFile(t, target); got != "old\n" {
				t.Errorf("the file holds %q, want its original", got)
			}
			if now, err := os.Readlink(link); err != nil || now != leadsTo {
				t.Errorf("the link leads to %q (%v), want %q", now, err, leadsTo)
			}
			if tt.moved && readTestFile(t, leadsTo) != "ne" {
				t.Error("the file the link leads to now was written")
			}
		},
		)
	}
}

// A session cut off after it created a file and before it wrote the other
// asks about the created file, whose R removes it, while the other file,
// which holds its original, is not settled before it (RD-61), but with it
// once R or D settles it (RD-88); D keeps the
// created file and forgets it, and Enter leaves both for the next run. A
// created file still empty, as a crash before its write leaves it, is cut,
// and R removes it too.
func TestEditRemovesMade(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct{ name, holds, keys, last string }{
		{"r", "new\n", "r", "removed"},
		{"d", "new\n", "d", "forgotten"},
		{"Enter", "new\n", "\r", "left"},
		{"r on an empty one", "", "r", "removed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e := newEditTest(t, nil)
			made, other := newTestFile(t), writeTestFile(t, "")
			kept := keptBatch(
				t,
				e.ed.Places.Copies,
				[]string{made, other},
				[]string{tt.holds, "old\n"},
			)
			e.start(e.file)
			question := output.InterruptedMadePartial(made)
			if tt.holds == "" {
				question = output.InterruptedMade(made)
			}
			e.waitForScreen(t, question)
			e.answer(t, tt.keys)
			e.waitForScreen(t, map[string]string{
				"removed": output.Removed(made), "forgotten": output.MadeForgotten(made), "left": output.MadeLeft(made),
			}[tt.last])
			e.finish(t)
			_, err := os.Lstat(made)
			if (err == nil) != (tt.last != "removed") {
				t.Errorf("the created file is there: %v", err == nil)
			}
			_, recordErr := os.Stat(kept[0] + keptRecord)
			if (recordErr == nil) != (tt.last == "left") {
				t.Errorf("its record is there: %v", recordErr == nil)
			}
			// The other file holds its original: it stays while the created
			// file is left holding the edit, and is settled in the same run
			// once R or D settled the created one (RD-88).
			if _, err := os.Stat(kept[1] + keptRecord); (err == nil) != (tt.last == "left") {
				t.Errorf(
					"the other file's record is there: %v, want it only while the created file is left",
					err == nil,
				)
			}
		})
	}
}

// R on a created file another program holds a lock on removes nothing and
// says so, and the next run asks about it again (RD-75).
func TestEditRemoveLocked(t *testing.T) {
	t.Parallel()
	e := newEditTest(t, nil)
	made := newTestFile(t)
	kept := keptBatch(t, e.ed.Places.Copies, []string{made}, []string{"ne"})
	backdate(t, made, kept[0])
	e.start(e.file)
	e.waitForScreen(t, output.InterruptedMade(made))
	holdLock(t, made)
	e.answer(t, "r")
	e.waitForProblem(t, output.RemoveLocked(made))
	e.finish(t)
	if got := readTestFile(t, made); got != "ne" {
		t.Errorf("the file holds %q", got)
	}
	if _, err := os.Stat(kept[0] + keptRecord); err != nil {
		t.Errorf("the record is gone: %v", err)
	}
}

// R on a created file changed while the question waited removes nothing and
// says so, and the next run asks about it with D and Enter only (RD-61).
func TestEditRemoveRefused(t *testing.T) {
	t.Parallel()
	e := newEditTest(t, nil)
	made := newTestFile(t)
	kept := keptBatch(t, e.ed.Places.Copies, []string{made}, []string{"ne"})
	backdate(t, made, kept[0])
	e.start(e.file)
	e.waitForScreen(t, output.InterruptedMade(made))
	writeOver(t, made, "someone's fix\n")
	e.answer(t, "r")
	e.waitForProblem(t, output.RemoveChanged(made))
	e.finish(t)
	if got := readTestFile(t, made); got != "someone's fix\n" {
		t.Errorf("the file holds %q", got)
	}
	looks := lookAll(keptWrites(e.ed.Places.Copies))
	if len(looks) != 1 || looks[0].state != keptChanged {
		t.Errorf("the next run sees %v, want the file changed since", looks)
	}
	for _, l := range looks {
		_ = l.lock.Close()
	}
}

// While another run looks at the kept originals, holding the copies folder's
// lock, a run asks about none of them and settles none, not even one a run
// would settle without a word, leaving them all to that run, so two runs
// never each see part of one session (RD-65.1).
func TestEditKeptOneRunAtATime(t *testing.T) {
	t.Parallel()
	e := newEditTest(t, nil)
	partial := keptBatch(
		t,
		e.ed.Places.Copies,
		[]string{writeTestFile(t, ""), writeTestFile(t, "")},
		[]string{"new\n", "old\n"},
	)
	settled := keptBatch(t, e.ed.Places.Copies, []string{writeTestFile(t, "")}, []string{"old\n"})
	other, ok := lockCopies(e.ed.Places.Copies) // the other run
	if !ok || other == nil {
		t.Fatal("the other run took no lock")
	}
	defer other.Close() //nolint:errcheck // a lock only.
	e.start(e.file)
	if status := e.finish(t); status != 1 || e.errs.String() != noHelper+"\n" {
		t.Errorf(
			"status %d, said %q; want the fallback reached, with nothing asked first",
			status,
			e.errs.String(),
		)
	}
	for _, k := range append(partial, settled...) {
		if _, err := os.Stat(k + keptRecord); err != nil {
			t.Errorf("a record was settled while another run looked: %v", err)
		}
	}
}

// leftInCopies is what the copies folder holds but the lock a run that looks
// at the kept originals keeps there for good.
func leftInCopies(copies string) []string {
	entries, _ := os.ReadDir(copies)
	var left []string
	for _, entry := range entries {
		if entry.Name() != core.CopiesLook {
			left = append(left, entry.Name())
		}
	}
	return left
}

// backdate makes a kept original's write and its file an hour old.
func backdate(t *testing.T, file, kept string) {
	t.Helper()
	r, ok := core.ParseKeptRecord(readTestFile(t, kept+keptRecord))
	if !ok {
		t.Fatal("not a record")
	}
	old := time.Now().Add(-time.Hour)
	r.Written = old.Unix()
	if err := os.WriteFile(kept+keptRecord, []byte(r.Format()), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(file, old, old); err != nil {
		t.Fatal(err)
	}
}

// R refused because the file changed while the question waited writes
// nothing and leaves the record's time as it was, so the next run sees the
// change and offers only D and Enter; R on a kept copy damaged while the
// question waited writes nothing either.
func TestEditRestoreRefused(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"file changed", "copy damaged"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			e := newEditTest(t, nil)
			file := writeTestFile(t, "")
			kept := keptFor(t, e.ed.Places.Copies, file, "", "ne")
			backdate(t, file, kept)
			e.start(e.file)
			e.waitForScreen(t, output.Interrupted(file, kept))
			want, holds := output.RestoreChanged(file, kept), "someone's fix\n"
			if name == "file changed" {
				writeOver(t, file, holds)
			} else {
				writeOver(t, kept, "not the original")
				want, holds = output.RestoreFailed(file, kept, errDamaged), "ne"
			}
			e.answer(t, "r")
			e.waitForProblem(t, want)
			e.finish(t)
			if got := readTestFile(t, file); got != holds {
				t.Errorf("the file holds %q, want %q", got, holds)
			}
			if name == "file changed" {
				looks := lookAll(keptWrites(e.ed.Places.Copies))
				if len(looks) != 1 || looks[0].state != keptChanged {
					t.Errorf("the next run sees %v, want the file changed since", looks)
				}
				for _, l := range looks {
					_ = l.lock.Close()
				}
			}
		})
	}
}
