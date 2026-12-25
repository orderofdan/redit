package remote

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// A keptWrite is an original kept for a write that did not finish, cut off
// by a crash, a kill or a power cut, or failed and not put back: the kept
// copy, its record, and the record's file, held open with its lock so no
// other run acts on it meanwhile (RD-39).
type keptWrite struct {
	kept   string
	record core.KeptRecord
	lock   *os.File
}

// keptWrites finds the kept originals whose records are not locked by a
// write in progress, are this server's, and still have their copy; a record
// whose copy is gone is removed. Only a copies folder of the user running
// redit that no one else may use is read, since a record names a file that
// root may write under sudo; and only records that are files of that user.
func keptWrites(copies string) []keptWrite {
	info, err := os.Lstat(copies)
	if err != nil || !info.IsDir() || !ownedByMe(info) || info.Mode().Perm()&0o077 != 0 {
		return nil
	}
	entries, err := os.ReadDir(copies)
	if err != nil {
		return nil
	}
	host, err := os.Hostname()
	if err != nil || host == "" {
		return nil
	}
	var found []keptWrite
	for _, entry := range entries {
		kept, ok := strings.CutSuffix(filepath.Join(copies, entry.Name()), keptRecord)
		if !ok {
			continue
		}
		if kw, ok := openKept(kept, host); ok {
			found = append(found, kw)
		}
	}
	return found
}

// openKept opens and locks a record, and reads it.
func openKept(kept, host string) (keptWrite, bool) {
	name := kept + keptRecord
	info, err := os.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || !ownedByMe(info) {
		return keptWrite{}, false
	}
	//nolint:gosec // G304: a record in redit's own folder, checked above.
	f, err := os.OpenFile(name, os.O_RDWR|noFollow, 0)
	if err != nil {
		return keptWrite{}, false
	}
	r, ok := lockedRecord(f, name)
	switch {
	case !ok, r.Host != host: // in progress, replaced, or not this one's
		_ = f.Close()
		return keptWrite{}, false
	case !r.New && !isRegular(kept): // its copy is gone, so there is nothing to offer; a made file's is empty
		_ = os.Remove(name)
		_ = f.Close()
		return keptWrite{}, false
	}
	return keptWrite{kept: kept, record: r, lock: f}, true
}

// lockedRecord locks an open record and reads it, only while its name still
// leads to it: a run that opened a record just before another renamed a new
// one over it, and locks it once the other lets the old one go, must not act
// on it (RD-44).
func lockedRecord(f *os.File, name string) (core.KeptRecord, bool) {
	if lockFile(f, false) != nil {
		return core.KeptRecord{}, false
	}
	held, err := f.Stat()
	if err != nil {
		return core.KeptRecord{}, false
	}
	now, err := os.Lstat(name)
	if err != nil || !os.SameFile(held, now) {
		return core.KeptRecord{}, false
	}
	text, err := io.ReadAll(io.LimitReader(f, 64<<10))
	if err != nil {
		return core.KeptRecord{}, false
	}
	return core.ParseKeptRecord(string(text))
}

// isRegular says whether a name is a regular file, not following a link.
func isRegular(file string) bool {
	info, err := os.Lstat(file) //nolint:gosec // G703: a copy in redit's own folder.
	return err == nil && info.Mode().IsRegular()
}

// forget removes a kept original and its record, and a new record a crash
// left while rewriting it, then lets the lock go.
func (kw keptWrite) forget() {
	_ = os.Remove(kw.kept + keptRecord)
	_ = os.Remove(kw.kept + keptRecord + newRecord)
	_ = os.Remove(kw.kept)
	syncFolder(filepath.Dir(kw.kept))
	_ = kw.lock.Close()
}

// The states of a kept original's file, which decide what a run offers.
type keptState int

const (
	keptHeld     keptState = iota // it holds its original, but another of its session's files holds the edit
	keptSettled                   // it holds its original: nothing to put back, and nothing lost
	keptCut                       // it holds something else: the write was cut off
	keptFinished                  // it holds the new content, as every file of its session's write does
	keptPartial                   // it holds the new content, but another file of the session's write does not
	keptGone                      // it is not there
	keptChanged                   // another file now, a link or something else, larger than redit reads, or changed since
	keptCopyOnly                  // a caller's copy, which putting back would not repair
	keptDamaged                   // the kept copy is not the original any more
)

// changedAfter is how long after the write began a file may have been
// written by the write itself; a file changed later was changed since, by
// someone, and putting the original back would undo that.
const changedAfter = time.Minute

// look is what a kept original's file is now: its state, and what it holds
// with its information while it is still the file. For a caller's copy,
// anything but its original is the copy's state, whose question names the
// real file.
func (kw keptWrite) look() (keptState, []byte, os.FileInfo) {
	state, now, info := kw.lookAtFile()
	switch {
	case kw.record.New: // never a caller's copy, which exists
		return madeState(state), now, info
	case kw.record.Shown != kw.record.File && state != keptSettled:
		return keptCopyOnly, nil, nil
	}
	return state, now, info
}

// madeState is the state of a file the write created (RD-61), whose original
// is no file: gone, it holds its original; empty, as made, the write never
// reached it, and R removes it; changed or replaced since, it is asked about
// with D and Enter only, as a file that existed is.
func madeState(state keptState) keptState {
	switch state {
	case keptGone:
		return keptSettled
	case keptSettled:
		return keptCut
	default:
		return state
	}
}

// lookAtFile reads the file a record names, without following a link and
// without waiting on a pipe, while it is still that file, changed only by the
// write, within changedAfter of its beginning.
func (kw keptWrite) lookAtFile() (keptState, []byte, os.FileInfo) {
	r := kw.record
	now, info, err := readUnfollowed(r.File)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return keptGone, nil, nil
	case err != nil:
		return keptChanged, nil, nil
	}
	dev, inode := fileID(info)
	if dev != r.Dev || inode != r.Inode ||
		info.ModTime().After(time.Unix(r.Written, 0).Add(changedAfter)) {
		return keptChanged, nil, nil
	}
	switch core.Sum(now) {
	case r.Original:
		return keptSettled, now, info // a created file's R removes it, while it is this
	case r.Content:
		return keptFinished, now, info // partial when another of its session's files is not
	default:
		return keptCut, now, info
	}
}

// readUnfollowed reads a regular file through its name, not following a
// link, and without waiting on a pipe; anything else is refused before it is
// opened, as opening some devices has effects of its own.
func readUnfollowed(file string) ([]byte, os.FileInfo, error) {
	if info, err := os.Lstat(file); err != nil {
		return nil, nil, fmt.Errorf("look at %s: %w", file, err)
	} else if !info.Mode().IsRegular() {
		return nil, nil, fmt.Errorf("%s %w", file, ErrNotRegular)
	}
	return readBounded(file, noFollow)
}

// keptLook is a kept original with what its file is now.
type keptLook struct {
	keptWrite
	state keptState
	now   []byte
	info  os.FileInfo
}

// lookAll looks at each kept original, and at each session's files together:
// a file that holds the new content of a session's write whose other files
// do not was written partway, and its original is offered, so all or none
// may hold the edit again; one whose file holds its original is settled only
// while no file of its session holds the edit, so that a later run still
// sees the session partway; a kept copy that is not the original is never
// written back.
func lookAll(found []keptWrite) []*keptLook {
	looks := make([]*keptLook, len(found))
	edited, unedited := map[string]bool{}, map[string]bool{}
	for i := range found {
		state, now, info := found[i].look()
		looks[i] = &keptLook{keptWrite: found[i], state: state, now: now, info: info}
		if state == keptFinished {
			edited[found[i].record.Batch] = true
		} else {
			unedited[found[i].record.Batch] = true
		}
	}
	for _, l := range looks {
		switch {
		case l.state == keptFinished && unedited[l.record.Batch]:
			l.state = keptPartial
		case l.state == keptSettled && edited[l.record.Batch]:
			l.state = keptHeld
		}
		if offersRestore(l.state) && !l.record.New && !keptIntact(l.kept, l.record.Original) {
			l.state = keptDamaged
		}
	}
	return looks
}

// offersRestore says whether R is offered in a state: where the file is
// still the one written, holding the cut write or the edit.
func offersRestore(state keptState) bool {
	return state == keptCut || state == keptPartial || state == keptFinished
}

// keptIntact says whether a kept copy still holds the original it was.
func keptIntact(kept, original string) bool {
	content, err := os.ReadFile(kept) //nolint:gosec // G304: a copy in redit's own folder.
	return err == nil && core.Sum(content) == original
}

// offerKept asks, before anything else, about each original kept for a write
// that did not finish (owner, 2026-12-22): R puts it back, D deletes it, and
// Enter leaves it for the next run. Only one whose file holds its original,
// so that nothing is lost, is removed without a word. One whose file is gone,
// was replaced or changed since, is a caller's copy, or whose kept copy is
// damaged, offers only D and Enter, since writing it back would make a file,
// write another one, undo a later change, or repair nothing. A signal leaves
// the rest.
func (ed Editor) offerKept(ctx context.Context) {
	folder, ok := lockCopies(ed.Places.Copies)
	if !ok {
		return // another run is looking at them, and asks about them itself
	}
	if folder != nil {
		defer folder.Close() //nolint:errcheck // a lock only.
	}
	var held []*keptLook
	defer func() {
		for _, l := range held { // until the end, so no run meanwhile sees the session's edit alone
			_ = l.lock.Close()
		}
	}()
	var asked []*keptLook
	for _, l := range lookAll(keptWrites(ed.Places.Copies)) {
		if l.state == keptSettled {
			l.forget()
			continue
		}
		if l.state == keptHeld {
			held = append(held, l)
			continue
		}
		asked = append(asked, l)
		if ctx.Err() != nil {
			_ = l.lock.Close()
			continue
		}
		ed.askKept(ctx, l)
	}
	held = settleHeld(held, asked)
}

// settleHeld forgets, without a word, the files that hold their original
// while another file of their session held the edit, once this run settled,
// by R or D, every other file of the session it asked about: nothing is
// lost, and no later run need see the session partway (RD-88). It gives the
// ones still held.
func settleHeld(held, asked []*keptLook) []*keptLook {
	open := map[string]bool{} // sessions with a file this run left to ask about
	for _, l := range asked {
		if _, err := os.Lstat(l.kept + keptRecord); err == nil {
			open[l.record.Batch] = true
		}
	}
	return slices.DeleteFunc(held, func(l *keptLook) bool {
		if open[l.record.Batch] {
			return false
		}
		l.forget()
		return true
	})
}

// lockCopies locks the copies folder while a run looks at its kept
// originals and asks about them, so two runs started together do not each
// see part of one session's records and word it differently (RD-65.1); a run
// that finds it locked offers nothing, as another run is asking. The lock is
// on a file of its own in the folder, core.CopiesLook, as NFS locks only a file
// opened for writing; a folder that is not the user's own, or a file system
// without locks, takes no lock and goes on, and keptWrites reads no such
// folder anyway.
func lockCopies(copies string) (*os.File, bool) {
	if info, err := os.Lstat(copies); err != nil || !info.IsDir() || !ownedByMe(info) {
		return nil, true
	}
	//nolint:gosec // G304: a file in redit's own copies folder, checked above.
	f, err := os.OpenFile(
		filepath.Join(copies, core.CopiesLook),
		os.O_RDWR|os.O_CREATE|noFollow,
		0o600,
	)
	if err != nil {
		return nil, true
	}
	switch err := lockFile(f, false); {
	case errors.Is(err, errLocked):
		_ = f.Close()
		return nil, false
	case err != nil: // no locks here, or a lock that failed: the run goes on without, as before RD-65.1
		_ = f.Close()
		return nil, true
	}
	return f, true
}

// askKept asks about one kept original and does what the user answers.
func (ed Editor) askKept(ctx context.Context, l *keptLook) {
	ed.say(keptQuestion(l))
	answer, err := AskRestore(ed.TTY, ctx.Done(), offersRestore(l.state))
	file := l.record.File
	switch {
	case err != nil:
		ed.problem(output.Problem("", err))
		_ = l.lock.Close()
	case l.record.New:
		ed.answerMade(l, answer)
	case answer == core.Apply:
		ed.restore(ctx, l)
	case answer == core.Delete:
		l.forget()
		ed.say(output.KeptDeleted(file))
	default:
		_ = l.lock.Close()
		ed.say(output.KeptLeft(file))
	}
}

// answerMade does what the user answered about a file a write created
// (RD-61): R removes it, D keeps it and forgets the record, and Enter leaves
// both.
func (ed Editor) answerMade(l *keptLook, answer core.Answer) {
	file := l.record.File
	switch answer {
	case core.Apply:
		ed.removeMade(l)
	case core.Delete:
		l.forget()
		ed.say(output.MadeForgotten(file))
	default:
		_ = l.lock.Close()
		ed.say(output.MadeLeft(file))
	}
}

// keptQuestion is the question about a kept original in its state.
func keptQuestion(l *keptLook) string {
	r := l.record
	if r.New {
		switch l.state {
		case keptChanged:
			return output.InterruptedMadeChanged(r.File)
		case keptPartial:
			return output.InterruptedMadePartial(r.File)
		case keptFinished:
			return output.InterruptedMadeFinished(r.File)
		default:
			return output.InterruptedMade(r.File)
		}
	}
	switch l.state {
	case keptGone:
		return output.InterruptedGone(r.File, l.kept)
	case keptChanged:
		return output.InterruptedChanged(r.File, l.kept)
	case keptCopyOnly:
		return output.InterruptedCopy(r.Shown, r.File, l.kept)
	case keptDamaged:
		return output.InterruptedDamaged(r.File, l.kept)
	case keptPartial:
		return output.InterruptedPartial(r.File, l.kept)
	case keptFinished:
		return output.InterruptedFinished(r.File, l.kept)
	default:
		return output.Interrupted(r.File, l.kept)
	}
}

// restore writes a kept original back over its file, as an edit is written,
// over what the file holds now, which the user chose to replace, and only
// while it is the file the record names; then the kept copy goes. The record
// first takes the time of this write, so a restore that is itself cut off is
// still offered next time. The copy of what the file held, which WriteAll
// keeps while it writes, gets no record.
func (ed Editor) restore(ctx context.Context, l *keptLook) {
	file, began := l.record.File, l.record.Written
	original, err := os.ReadFile(l.kept)
	switch {
	case err != nil:
	case core.Sum(original) != l.record.Original:
		err = errDamaged
	default:
		err = l.rewriteRecord(time.Now())
	}
	if err == nil {
		change := Change{File: file, Content: original, Original: l.now, Expect: l.info}
		err = WriteAll([]Change{change}, ed.Places.Copies, ctx.Done(), func(file string) {
			ed.say(waitingLine(file))
		})
		if _, unfinished := errors.AsType[*WriteError](err); err != nil && !unfinished {
			// Nothing was written, or it was undone with the file's old time:
			// the record keeps its own, so a change made meanwhile still counts.
			_ = l.rewriteRecord(time.Unix(began, 0))
		}
	}
	switch {
	case err == nil:
		l.forget()
		ed.say(output.Restored(file))
	case errors.Is(err, ErrStopped):
		_ = l.lock.Close()
		ed.say(output.KeptLeft(file))
	default:
		_ = l.lock.Close()
		ed.problem(restoreProblem(file, l.kept, err))
	}
}

// removeMade removes a file a write that did not finish created, putting it
// back as it was before, no file (RD-61), and forgets it.
func (ed Editor) removeMade(l *keptLook) {
	file := l.record.File
	err := removeIfSame(file, l.now, l.info)
	switch {
	case err == nil:
		l.forget()
		ed.say(output.Removed(file))
	case errors.Is(err, ErrReplaced):
		_ = l.lock.Close()
		ed.problem(output.RemoveChanged(file))
	case errors.Is(err, errLocked):
		_ = l.lock.Close()
		ed.problem(output.RemoveLocked(file))
	default:
		_ = l.lock.Close()
		ed.problem(output.RemoveFailed(file, err))
	}
}

// removeIfSame removes a file only while its name leads to the file the
// question looked at, not a link, holding what it held then, so nothing the
// user did not see is removed; one already gone is as good as removed. It
// looks, reads and removes through the file's folder opened once, so a
// folder on the path swapped for a link meanwhile cannot make it remove the
// same name elsewhere, and holds the file's lock while it does, leaving one
// another program holds a lock on, as errLocked (RD-75). Unix removes a file
// that is open, and FreeBSD only while the name leads to it (RD-107);
// Windows, where redit only builds and tests, closes it first.
func removeIfSame(file string, held []byte, seen os.FileInfo) error {
	r, name, err := openFolder(file)
	if err != nil {
		return goneIsRemoved(err)
	}
	defer r.Close() //nolint:errcheck // a folder only read and removed from.
	f, info, err := openRegularIn(r, name)
	if err != nil || f == nil { // f is nil for a file already gone
		return err
	}
	defer f.Close() //nolint:errcheck // nothing written; closing lets the lock go.
	if lockErr := lockTarget(f); lockErr != nil {
		return lockErr
	}
	now, _, err := readRegular(f)
	switch {
	case errors.Is(err, core.ErrTooLarge), errors.Is(err, ErrNotRegular):
		return ErrReplaced // not what the question saw
	case err != nil:
		return err
	}
	named, err := r.Lstat(name)
	if err != nil || !os.SameFile(info, seen) || !os.SameFile(named, info) ||
		!bytes.Equal(now, held) {
		return ErrReplaced
	}
	if beforeRemove != nil {
		beforeRemove(file)
	}
	return removeOnly(r, name, f, info, ErrReplaced)
}

// openRegularIn opens a regular file in a root, never a special file, which
// opening could affect; a nil file for one already gone. It opens for
// writing where it may, as NFS takes a lock only on a file opened so, and
// for reading otherwise. A root follows a link that stays in its folder, so
// a link swapped in after the look is opened through, and the caller's
// identity checks refuse it; an open that fails is a file gone only while
// the name is still missing, and a replaced one otherwise.
func openRegularIn(r *os.Root, name string) (*os.File, os.FileInfo, error) {
	if info, err := r.Lstat(name); err != nil {
		return nil, nil, goneIsRemoved(err)
	} else if !info.Mode().IsRegular() {
		return nil, nil, ErrReplaced
	}
	if beforeOpen != nil {
		beforeOpen(name)
	}
	f, err := r.OpenFile(name, os.O_RDWR|syscall.O_NONBLOCK, 0)
	if errors.Is(err, fs.ErrPermission) {
		f, err = r.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	}
	if err != nil {
		if _, lookErr := r.Lstat(name); errors.Is(lookErr, fs.ErrNotExist) {
			return nil, nil, nil
		}
		return nil, nil, ErrReplaced
	}
	info, err := f.Stat()
	switch {
	case err != nil:
		_ = f.Close()
		return nil, nil, fmt.Errorf("look at %s: %w", name, err)
	case !info.Mode().IsRegular():
		_ = f.Close()
		return nil, nil, ErrReplaced
	}
	return f, info, nil
}

// errDamaged is a kept copy that is not the original its record names.
var errDamaged = errors.New("the kept copy is not the original any more")

// rewriteRecord gives a record a new time for its write, atomically: a new
// record, locked and synced, under a name no run reads, is renamed over the
// old one, so a crash leaves one or the other whole, and the lock held moves
// to the new one, so no other run acts on it meanwhile (RD-44).
func (kw *keptWrite) rewriteRecord(written time.Time) error {
	r := kw.record
	r.Written = written.Unix()
	name := kw.kept + keptRecord
	next := name + newRecord
	_ = os.Remove(next) // left by a crash at this step, if any
	f, err := createRecord(next, r)
	if err == nil {
		if err = os.Rename(next, name); err != nil {
			_ = os.Remove(next)
			_ = f.Close()
		}
	}
	if err != nil {
		return fmt.Errorf("update the record: %w", err)
	}
	syncFolder(filepath.Dir(name))
	_ = kw.lock.Close()
	kw.lock, kw.record = f, r
	return nil
}

// restoreProblem says why a kept original was not put back: the file was
// replaced or changed while redit asked, or another failure.
func restoreProblem(file, kept string, err error) string {
	_, changed := errors.AsType[*ConflictError](err)
	switch {
	case changed || errors.Is(err, ErrReplaced):
		return output.RestoreChanged(file, kept)
	case errors.Is(err, ErrBusy):
		return output.RestoreBusy(file, kept)
	}
	return output.RestoreFailed(file, kept, err)
}
