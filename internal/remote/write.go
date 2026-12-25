// Package remote is redit's side on the server: it writes files, asks on the
// terminal, and talks to redit-local through the forwarded socket. Decisions
// that need no system live in internal/core; this package does the I/O.
package remote

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// ErrFolder is a name that leads to a folder.
var ErrFolder = errors.New("is a folder")

// ErrChangedMeanwhile is a file written earlier in a session's write that no
// longer holds what redit wrote when a later file failed, so another program,
// which redit's lock does not stop, changed it meanwhile, and redit does not
// put its original back over that change, or remove it, for one it created
// (RD-62).
var ErrChangedMeanwhile = errors.New("another program changed it after redit wrote it")

// ErrBusy is a file another program held a lock on, such as another redit
// writing it, for longer than redit waits.
var ErrBusy = errors.New("is locked by another program")

// errLocked is a file another program holds a lock on now.
var errLocked = errors.New("is locked by another program now")

// errNoLocks is a file system that takes no locks, where redit goes on
// without one, as other programs there do (RD-77).
var errNoLocks = errors.New("the file system takes no locks")

// LockError is a lock that failed for another reason than a lock another
// program holds or a file system without locks, so nothing was written
// (RD-77).
type LockError struct {
	Err error
}

func (e *LockError) Error() string {
	return "could not lock it: " + e.Err.Error()
}

func (e *LockError) Unwrap() error {
	return e.Err
}

// lockWait is how long a write waits for other programs' locks on its files,
// such as another redit's write, which takes milliseconds.
const lockWait = 5 * time.Second

// lockTarget locks a file redit is about to check and write, until it is
// closed, so two redits writing one file at once cannot both find what they
// expect and the second write over the first without a question (RD-62).
// It does not wait: a lock another holds is errLocked, and prepareAll lets
// go of every file and tries again, so two sessions that each hold a file
// the other needs do not wait on each other. The lock is flock's, which
// creates no file and changes nothing in the file, so visudo and crontab,
// which lock no copy they give an editor, are unaffected; a file system
// without locks is written as before, and a lock that fails for another
// reason is a LockError, which writes nothing (RD-77).
func lockTarget(f *os.File) error {
	switch err := lockFile(f, false); {
	case err == nil, errors.Is(err, errNoLocks):
		return nil
	case errors.Is(err, errLocked):
		return err
	default:
		return &LockError{Err: err}
	}
}

// ErrNotRegular is a name that leads to a device, a pipe or another special
// file, which redit does not write.
var ErrNotRegular = errors.New("is not a regular file")

// UndoneError is a write that failed and was undone: the original content and
// modification time are back, so the file is as it was, or, for a file the
// write Created, the file is gone again.
type UndoneError struct {
	Err     error
	Created bool
}

func (e *UndoneError) Error() string {
	return "the write failed and the original was put back: " + e.Err.Error()
}

func (e *UndoneError) Unwrap() error {
	return e.Err
}

// WriteError is a write that failed and could not be undone, or a file
// WriteAll wrote and could not put back, so the file may be incomplete. Kept
// is the private copy of the original, or "" for a file the write created and
// could not remove.
type WriteError struct {
	File string
	Kept string
	Err  error
}

func (e *WriteError) Error() string {
	if e.Kept == "" {
		return fmt.Sprintf(
			"the write of a file redit created failed, and it could not be removed: %v",
			e.Err,
		)
	}
	return fmt.Sprintf("write failed partway, the original is kept in %s: %v", e.Kept, e.Err)
}

func (e *WriteError) Unwrap() error {
	return e.Err
}

// A Change is the new content for one file, with the content WriteAll expects
// it to hold: what redit sent, or what it held when the user agreed to write
// over it.
type Change struct {
	File     string
	Content  []byte
	Original []byte
	// New is a file that did not exist when redit opened it: WriteAll creates
	// it, and one that exists by then is a conflict, whatever it holds, until
	// Agreed says the user agreed to write over Original, what it held when
	// asked (owner, 2026-12-22). It is never opened through a link.
	New    bool
	Agreed bool
	// Shown is the real file behind a caller's copy, for the kept original's
	// record; "" for a file the user named itself.
	Shown string
	// Expect is set for a kept original written back (RD-39): the file must
	// still be this one, opened without following a link, and the copy of
	// what it holds now gets no record, since that is not an original.
	Expect os.FileInfo
	// Read is the file redit read and sent, for a file that existed, and
	// Resolved the path its name led to then, links followed (RD-74). A
	// name that leads to another path now is ErrLeadsElsewhere; another file at
	// that path, as an editor that saves a new file and renames it over the
	// old one leaves, is a conflict whatever it holds, until the user agrees
	// to write it and Read becomes that file. After the user agrees to write
	// over a New file that appeared, Read is that file too.
	Read     os.FileInfo
	Resolved string
	// Folder is the folder of Resolved when redit read the file, so a
	// replacement in a folder swapped for another meanwhile is not taken
	// for an editor's save (RD-91).
	Folder os.FileInfo
}

// ErrReplaced is a file put back from its kept original that is no longer
// the file the record names.
var ErrReplaced = errors.New("the file was replaced since")

// ErrLeadsElsewhere is a file whose name leads to another file than the one
// redit read, other than one an editor's save leaves at the same path:
// through another path, as a link changed since, or a file with another
// owner or more than one name, as a hard link to a file elsewhere (RD-74).
var ErrLeadsElsewhere = errors.New("the name leads to another file than redit read")

// ErrLinkAppeared is a link that appeared at a New file's name after redit
// opened it, which redit does not write through.
var ErrLinkAppeared = errors.New("a link appeared at the name")

// FolderGoneError is a New file whose folder no longer exists.
type FolderGoneError struct {
	Folder string
	Err    error
}

func (e *FolderGoneError) Error() string {
	return "the folder " + e.Folder + " is gone: " + e.Err.Error()
}

func (e *FolderGoneError) Unwrap() error {
	return e.Err
}

// ConflictError is files that no longer hold their Change's Original, so
// WriteAll wrote nothing: redit asks the user before it writes over another
// change (.claude/rules/safety.md). Holds is what each file held, so a write
// over it can expect exactly that, and a change made after the question is
// found too.
type ConflictError struct {
	Files []string
	Holds [][]byte
	// Infos are the files the question is about, which a write over them
	// must still find (RD-74); Replaced says one is another file than redit
	// read.
	Infos    []os.FileInfo
	Replaced bool
}

// Agree applies the user's O to the changes: each file the question named is
// written over what it held then, and only that file, so another put there
// since is asked about again (RD-74).
func (e *ConflictError) Agree(changes []Change) {
	for i := range changes {
		if at := slices.Index(e.Files, changes[i].File); at >= 0 {
			changes[i].Original, changes[i].Agreed, changes[i].Read = e.Holds[at], true, e.Infos[at]
		}
	}
}

func (e *ConflictError) Error() string {
	return "changed on the server since redit sent them: " + strings.Join(e.Files, ", ")
}

// ErrStopped is a signal that came before every file was written.
var ErrStopped = errors.New("stopped by a signal")

// BatchError is a write of files that did not finish, so no file holds its
// new content, unless NotPutBack names it. File is the file that failed: Err
// is an error from opening, reading or copying it, which left every file
// untouched, or an UndoneError or WriteError from writing it. When Err is
// ErrStopped, File is the file that was next. NotPutBack are the files
// written before, whose originals could not be put back.
type BatchError struct {
	File       string
	Err        error
	NotPutBack []*WriteError
}

func (e *BatchError) Error() string {
	return e.File + ": " + e.Err.Error()
}

func (e *BatchError) Unwrap() error {
	return e.Err
}

// WriteAll replaces the files' content, all of them or none (owner,
// 2026-12-20): systemctl edit and sudo-rs's sudoedit discard every file when
// redit exits 1, so a file written before another failed would be said to be
// saved and then thrown away, while the original sudoedit would install it.
//
// Each file is written in place and kept itself: its inode, mode and owner,
// because sudoedit, visudo and vipw refuse or misbehave when the file is
// replaced by a new one (decision 0004). First every file is opened, before
// anything changes, so a permission problem leaves them all untouched and is
// returned as an error that matches fs.ErrPermission; a file that is not a
// regular one is refused; and the content about to be replaced is read
// through the same open file and kept in a private copy in the copies
// folder. A file that no longer holds its Original makes it a ConflictError
// naming every such file, and nothing is written; a file that already holds
// its new content, as when someone made the same change, is no conflict and
// is not written again, since callers count rewritten bytes as a change. Then
// each other file in turn is truncated, written and synced, unless a value on
// stop came first.
//
// A failure after a truncation is undone through the same file: the original
// content goes back, and so does the modification time, because sudoedit,
// visudo and crontab ignore redit's exit status and install a file whose size
// or time changed. That is an UndoneError, or a WriteError naming the kept
// copy when undoing fails too. The files written before it, or before a
// signal, are put back the same way, and any that cannot be are in the
// BatchError's NotPutBack.
//
// A New file is created when every file is opened, only if nothing is there
// by then (O_EXCL, which also refuses a link), with the mode the umask leaves
// of 0666, as editors give a new file, with an empty copy and a record that
// says it was made, so a run after a crash knows it (RD-61). Every failure
// removes it again, and so does putting the files back, except one another
// program locks, or redit cannot look at, the moment it is made, which is
// left empty (create). A file that is there by then appeared
// meanwhile: a link there is refused, and anything else is opened without
// following a link and is a conflict, even when empty, until the change is
// Agreed to write over what it holds (prepareChange).
//
// The function waiting, when not nil, is told once the first file another
// program holds a lock on, so the user hears why nothing happens yet (RD-80).
func WriteAll(
	changes []Change,
	copies string,
	stop <-chan struct{},
	waiting func(file string),
) error {
	opened, err := prepareAll(changes, copies, stop, waiting)
	if err != nil {
		return err
	}
	defer closeAll(opened)
	for i := range changes {
		c := &changes[i]
		if opened[i].done {
			continue
		}
		err := ErrStopped
		select {
		case <-stop:
		default:
			err = replace(opened[i].f, opened[i].original, c.Content)
		}
		if err == nil {
			opened[i].wrote = c.Content
			continue
		}
		notPutBack := putBack(opened[:i])
		if errors.Is(err, ErrStopped) {
			abandon(opened[i:])
		} else {
			err = settle(err, opened[i])
			abandon(opened[i+1:])
		}
		return &BatchError{File: c.File, Err: err, NotPutBack: notPutBack}
	}
	discard(opened)
	return nil
}

// prepareAll opens every file and keeps a copy of each (prepareOnce). While
// another program holds a lock on one, it lets go of them all and tries
// again, for up to lockWait, then gives ErrBusy, or ErrStopped when a value
// on stop comes first (RD-62). It tells waiting, if any, the first file it
// waits for (RD-80).
func prepareAll(
	changes []Change,
	copies string,
	stop <-chan struct{},
	waiting func(file string),
) ([]*pending, error) {
	deadline := time.Now().Add(lockWait)
	for {
		opened, err := prepareOnce(changes, copies)
		batch, ok := errors.AsType[*BatchError](err)
		switch {
		case !ok || !errors.Is(batch.Err, errLocked):
			return opened, err
		case time.Now().After(deadline):
			return nil, &BatchError{File: batch.File, Err: lastingLock(batch.Err)}
		case waiting != nil && !stopped(stop):
			waiting(batch.File)
			waiting = nil // said once
		}
		select {
		case <-stop:
			return nil, &BatchError{File: batch.File, Err: ErrStopped}
		//nolint:gosec // G404: only a pause, apart from another redit's, so two that retry do not meet again.
		case <-time.After(lockWait/100 + rand.N(lockWait/100)):
		}
	}
}

// stopped says whether a value on stop has come, so a write being stopped
// says nothing of waiting.
func stopped(stop <-chan struct{}) bool {
	select {
	case <-stop:
		return true
	default:
		return false
	}
}

// waitingLine says that redit waits for another program's lock on file, for
// up to lockWait (RD-80).
func waitingLine(file string) string {
	return output.Waiting(file, int(lockWait/time.Second))
}

// lastingLock is how a lock that lasted past lockWait is said: ErrBusy for
// one another program holds, and a LockError with its reason for one that
// only may be held, such as EACCES, which a security module's refusal gives
// too, so a lasting refusal is not said as another program's lock (RD-77).
func lastingLock(err error) error {
	if errno, ok := errors.AsType[syscall.Errno](err); ok {
		return &LockError{Err: errno}
	}
	return ErrBusy
}

// prepareOnce opens every file and keeps a copy of each (prepare), or, when
// one fails or no longer holds its Original, discards what it made, closes
// what it opened, and says why: a BatchError or a ConflictError.
func prepareOnce(changes []Change, copies string) ([]*pending, error) {
	opened := make([]*pending, len(changes))
	made := make([]*pending, 0, len(changes)) // in the order opened, to undo
	for _, i := range newLast(changes) {
		p, err := prepareChange(changes[i], copies)
		if err != nil {
			abandon(made)
			closeAll(made)
			return nil, &BatchError{File: changes[i].File, Err: err}
		}
		opened[i], made = p, append(made, p)
	}
	conflict := &ConflictError{}
	for i := range changes {
		c := &changes[i]
		p := opened[i]
		// What the file holds now is read through the file that is written.
		p.done = bytes.Equal(p.original, c.Content)
		if !p.done &&
			(!bytes.Equal(p.original, c.Original) || p.appeared && !c.Agreed || p.replaced) {
			conflict.Files = append(conflict.Files, c.File)
			conflict.Holds = append(conflict.Holds, p.original)
			conflict.Infos = append(conflict.Infos, p.info)
			conflict.Replaced = conflict.Replaced || p.replaced
		}
	}
	if len(conflict.Files) > 0 {
		abandon(made)
		closeAll(made)
		return nil, conflict
	}
	if err := writeRecords(opened, changes); err != nil {
		abandon(made)
		closeAll(made)
		return nil, err
	}
	return opened, nil
}

// newLast is the order prepareOnce opens changes in: the files that exist
// first, then the New ones, so a file locked by another program, which makes
// prepareAll try again, is found before any file is created, and waiting
// creates and removes none (RD-62).
func newLast(changes []Change) []int {
	order := make([]int, 0, len(changes))
	for _, created := range []bool{false, true} {
		for i := range changes {
			c := &changes[i]
			if c.New == created {
				order = append(order, i)
			}
		}
	}
	return order
}

// prepareChange opens a change's file for writing: prepare for a file that
// exists, and create for a New one that is still not there. A New one that is
// there by now appeared meanwhile: a link is refused, and anything else is
// opened without following a link and marked, so it is a conflict.
func prepareChange(c Change, copies string) (*pending, error) {
	if c.Expect != nil {
		return prepareExpected(c, copies)
	}
	if !c.New {
		return prepareRead(c, copies)
	}
	p, err := create(c.File)
	if err == nil {
		// An empty copy, so its record has one as every record does (RD-61).
		if p.kept, err = keepCopy(copies, c.File, nil); err != nil {
			_ = p.uncreate() // just made, empty
			return nil, err
		}
		return p, nil
	}
	if !errors.Is(err, fs.ErrExist) {
		return nil, err
	}
	if isLink(c.File) {
		return nil, fmt.Errorf("%s: %w", c.File, ErrLinkAppeared)
	}
	p, err = prepare(c.File, copies, noFollow, func(info os.FileInfo) error {
		if !oneName(
			info,
		) { // a hard link to a file elsewhere, never asked about (RD-74), nor copied (RD-91)
			return fmt.Errorf("%s: %w", c.File, ErrLeadsElsewhere)
		}
		return nil
	})
	switch {
	case err != nil && isLink(c.File): // made a link between the two looks
		return nil, fmt.Errorf("%s: %w", c.File, ErrLinkAppeared)
	case err != nil:
		return nil, err
	}
	p.appeared = true
	p.replaced = c.Read != nil &&
		!os.SameFile(p.info, c.Read) // not the file the user agreed to write over
	return p, nil
}

// prepareRead opens a file that existed when redit read it (RD-74). A name
// that leads to another path now, such as a link changed to point
// elsewhere, is ErrLeadsElsewhere before anything there is opened; a name
// that leads nowhere is the error that says why. Another file than the one
// read is asked about only when it is the regular file at the path read,
// looked at once it is open, so a link swapped in for the open and out
// again is found, with one name and the read file's owner, as an editor's
// save leaves; it is marked replaced, a conflict whatever it holds.
func prepareRead(c Change, copies string) (*pending, error) {
	if c.Resolved != "" {
		now, err := filepath.EvalSymlinks(c.File)
		if err != nil {
			return nil, fmt.Errorf("open %s for writing: %w", c.File, err)
		}
		if now != c.Resolved {
			return nil, fmt.Errorf("%s: %w", c.File, ErrLeadsElsewhere)
		}
	}
	if beforeOpen != nil {
		beforeOpen(c.File)
	}
	replaced := false
	p, err := prepare(c.File, copies, 0, func(info os.FileInfo) error {
		if c.Read == nil || os.SameFile(info, c.Read) {
			return nil
		}
		if !plainReplacementAt(c, info) {
			return fmt.Errorf("%s: %w", c.File, ErrLeadsElsewhere)
		}
		replaced = true
		return nil
	})
	if err != nil {
		return nil, err
	}
	p.replaced = replaced
	return p, nil
}

// plainReplacementAt says whether a file opened in place of the one redit
// read is one an editor's save leaves: the regular file at the path read,
// in the folder that was there then, so one swapped above it is found too,
// with one name and the read file's owner (RD-74, RD-91).
func plainReplacementAt(c Change, opened os.FileInfo) bool {
	at, err := os.Lstat(c.Resolved)
	if err != nil || !at.Mode().IsRegular() || !os.SameFile(at, opened) ||
		!plainReplacement(opened, c.Read) {
		return false
	}
	folder, err := os.Stat(filepath.Dir(c.Resolved))
	return c.Folder == nil || err == nil && os.SameFile(folder, c.Folder)
}

// beforeOpen is called between a look at a name and its open, in
// prepareRead and openRegularIn; only tests set it, to change the name as
// another program could then.
var beforeOpen func(file string)

// prepareExpected opens a file a kept original is put back into: not through
// a link, and only while it is the file the record names.
func prepareExpected(c Change, copies string) (*pending, error) {
	if isLink(c.File) {
		return nil, fmt.Errorf("%s: %w", c.File, ErrReplaced)
	}
	return prepare(c.File, copies, noFollow, func(info os.FileInfo) error {
		if !os.SameFile(info, c.Expect) {
			return fmt.Errorf("%s: %w", c.File, ErrReplaced)
		}
		return nil
	})
}

// isLink says whether a name is a link now.
func isLink(file string) bool {
	info, err := os.Lstat(file) //nolint:gosec // G703: the file the user asked redit to create.
	return err == nil && info.Mode()&fs.ModeSymlink != 0
}

// create makes a new, empty file to write, only if nothing is at its name,
// and notes which file it made, so uncreate removes only that one.
func create(file string) (*pending, error) {
	//nolint:gosec // G304, G302: the file the user asked redit to create, with the umask's mode.
	f, err := os.OpenFile(file, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o666)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, &FolderGoneError{Folder: folderOf(file), Err: err}
	}
	if err != nil {
		return nil, fmt.Errorf("create %s: %w", file, err)
	}
	info, err := lookAtMade(f)
	if err != nil {
		// Without its identity, uncreate cannot tell it from a file another
		// program put at the name since, so it stays, empty, and the session
		// ends with a line that says so; a later run opens it as a file that
		// exists (RD-105).
		_ = f.Close()
		return nil, fmt.Errorf("create %s: %w", file, &LeftEmptyError{Err: err})
	}
	if afterCreate != nil {
		afterCreate(file)
	}
	switch lockErr := lockTarget(f); {
	case errors.Is(lockErr, errLocked):
		// Another program opened it the moment redit made it, so it is
		// known, and removing it could cut the name from under a write of
		// that program's: it stays, empty, and the next try finds it there,
		// as a file that appeared, and asks.
		_ = f.Close()
		return nil, fmt.Errorf("create %s: %w", file, fs.ErrExist)
	case lockErr != nil: // just made, empty, and removed only while it is the file made (RD-75)
		_ = (&pending{file: file, f: f, made: info}).uncreate()
		return nil, fmt.Errorf("create %s: %w", file, lockErr)
	}
	return &pending{file: file, f: f, created: true, made: info, info: info}, nil
}

// afterCreate is called between create's making a file and locking it; only
// tests set it, to lock the file as another program could at that moment.
var afterCreate func(file string)

// lookAtMade looks at the file create made; only tests replace it, to fail.
var lookAtMade = (*os.File).Stat

// closeAll closes the files. The data is synced or the error is decided; a
// failed close cannot lose what Sync wrote, so its error adds nothing.
func closeAll(opened []*pending) {
	for _, p := range opened {
		_ = p.f.Close()
		if p.record != nil {
			// Unlocked, a record left behind is a write that did not finish.
			_ = p.record.Close()
		}
	}
}

// pending is a file opened for writing: its original content and
// modification time, the private copy of that content, whether it already
// holds its new content, so it is not written, and whether WriteAll created
// it, so its copy is empty and it is removed rather than put back, with the
// file it made, or whether a New file appeared at the name meanwhile.
type pending struct {
	file     string
	f        openFile
	original []byte
	modified time.Time
	kept     string
	done     bool
	created  bool
	made     os.FileInfo
	appeared bool
	replaced bool        // another file than the one redit read, or than the user agreed to write over
	info     os.FileInfo // the file opened, for its record
	wrote    []byte      // what WriteAll wrote, which putBack expects to find
	record   *os.File    // the kept original's record, locked while WriteAll runs
}

// openFile is an open file that WriteAll writes and closes; tests replace it
// to fail.
type openFile interface {
	rewritable
	io.ReaderAt
	timedFile
	Close() error
}

// A timedFile is an open file whose times setModified sets: its descriptor,
// and its name where the system can only set them by name.
type timedFile interface {
	Fd() uintptr
	Name() string
}

// prepare opens a file for writing and keeps a copy of its content, changing
// nothing in it. A special file is refused before it is opened: opening some
// devices has effects of its own. The open file is checked again. The
// function accept, when not nil, is asked about the file opened before
// anything else is done with it, so one that is not the file wanted is not locked, read or copied,
// as under sudo a file only root may read would be (RD-91).
func prepare(file, copies string, flags int, accept func(os.FileInfo) error) (*pending, error) {
	if info, err := os.Stat(file); err == nil && !info.Mode().IsRegular() && !info.IsDir() {
		return nil, fmt.Errorf("%s %w", file, ErrNotRegular)
	}
	//nolint:gosec // G304: the file the user asked redit to edit.
	f, err := os.OpenFile(file, os.O_RDWR|syscall.O_NONBLOCK|flags, 0)
	if err != nil {
		return nil, fmt.Errorf("open %s for writing: %w", file, err)
	}
	if err = acceptOpened(f, accept); err != nil {
		_ = f.Close()
		return nil, err
	}
	if err = lockTarget(f); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("%s %w", file, err)
	}
	original, info, err := readRegular(f)
	if err != nil {
		_ = f.Close() // nothing was written; the reading error is the one to report
		return nil, err
	}
	kept, err := keepCopy(copies, file, original)
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	return &pending{
		file:     file,
		f:        f,
		original: original,
		modified: info.ModTime(),
		info:     info,
		kept:     kept,
	}, nil
}

// acceptOpened asks accept, if any, about the file f opened.
func acceptOpened(f *os.File, accept func(os.FileInfo) error) error {
	if accept == nil {
		return nil
	}
	info, err := f.Stat()
	if err != nil {
		return fmt.Errorf("look at %s: %w", f.Name(), err)
	}
	return accept(info)
}

// restoreTime gives the file its modification time back, through the file
// it holds open, never by its name, which may lead elsewhere by now (RD-103).
func (p *pending) restoreTime() error {
	// Its callers ignore the error, as settle explains.
	return setModified(p.f, p.modified)
}

// unchangedSince says whether a file redit wrote still holds what it wrote,
// read through the open file: nil, ErrChangedMeanwhile, or the error reading
// it.
func (p *pending) unchangedSince() error {
	now, err := io.ReadAll(io.NewSectionReader(p.f, 0, int64(len(p.wrote))+1))
	switch {
	case err != nil:
		return fmt.Errorf("read %s: %w", p.file, err)
	case !bytes.Equal(now, p.wrote):
		return ErrChangedMeanwhile
	}
	return nil
}

// putBack writes the originals back over files already written, with their
// modification times, and gives the ones it could not put back, whose kept
// copies stay.
func putBack(written []*pending) []*WriteError {
	var failed []*WriteError
	for _, p := range written {
		if p.done { // never written, so only its copy goes
			discard([]*pending{p})
			continue
		}
		kept := p.kept
		if p.created {
			kept = "" // its copy is empty: a created file is removed, never copied back
		}
		if err := p.unchangedSince(); err != nil { // its copy and record stay
			failed = append(failed, &WriteError{File: p.file, Kept: kept, Err: err})
			continue
		}
		if p.created {
			if err := p.unmake(); err != nil {
				failed = append(failed, &WriteError{File: p.file, Err: err})
			}
			continue
		}
		if err := rewrite(p.f, p.original); err != nil {
			failed = append(failed, &WriteError{File: p.file, Kept: kept, Err: err})
			continue
		}
		p.dropKept()
		_ = p.restoreTime() // as in settle
	}
	return failed
}

// uncreate removes a file WriteAll created, closing it first, as some systems
// remove no open file; closeAll closing it again changes nothing. A name that
// no longer leads to the file it made, as when another program moved a file
// there, is left alone: redit removes only what it made.
//
// It compares while the file is still open, so its inode cannot be reused by
// the file found, and looks and removes through its folder opened once, so a
// folder on the path swapped for a link meanwhile cannot make it remove the
// same name elsewhere (RD-75). One already gone is as good as removed. The
// look after a failed removal comes once the file is closed, so a regular
// file that took its inode by then gets the removal's own error, which keeps
// its record, rather than ErrNotMade.
func (p *pending) uncreate() error {
	r, name, err := openFolder(p.file)
	if err != nil {
		_ = p.f.Close()
		return goneIsRemoved(err)
	}
	defer r.Close() //nolint:errcheck // a folder only read and removed from.
	now, err := r.Lstat(name)
	same := err == nil && os.SameFile(now, p.made)
	_ = p.f.Close()
	switch {
	case err != nil:
		return goneIsRemoved(err)
	case !same:
		return ErrNotMade
	}
	if beforeRemove != nil {
		beforeRemove(p.file)
	}
	return removeOnly(r, name, p.made, ErrNotMade)
}

// removeOnly removes the file made, or seen, from the folder r holds, by its
// name, never a folder put there (RD-106). When the removal fails and the
// name leads to something else by then, that is other, which says another file
// is at the name; when it leads nowhere, the file is as good as removed. A
// folder is never the file, even with its inode, which a file closed before
// its removal, as uncreate's, gives up.
func removeOnly(r *os.Root, name string, made os.FileInfo, other error) error {
	err := removeFile(r, name)
	if err == nil {
		return nil
	}
	now, lookErr := r.Lstat(name)
	switch {
	case errors.Is(lookErr, fs.ErrNotExist):
		return nil
	case lookErr == nil && (!now.Mode().IsRegular() || !os.SameFile(now, made)):
		return other
	}
	return err
}

// openFolder opens a file's folder as a root, and gives the file's name in
// it, so a look and a removal through it happen in the one folder (RD-75).
func openFolder(file string) (*os.Root, string, error) {
	r, err := os.OpenRoot(filepath.Dir(file))
	if err != nil {
		return nil, "", err //nolint:wrapcheck // the caller names the file.
	}
	return r, filepath.Base(file), nil
}

// goneIsRemoved is nil for a file, or its folder, that is gone, which is as
// good as removed, and err otherwise.
func goneIsRemoved(err error) error {
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// beforeRemove is called between a removal's last look and the removal; only
// tests set it, to swap a folder on the path as another user could then.
var beforeRemove func(file string)

// unmake removes a file WriteAll created, then its empty copy and record. When
// removing fails, the record stays, so the next run asks about the file
// (RD-61), unless another file is at its name by then, which the user is told
// about at once and which the record does not concern, or no record was
// written yet.
func (p *pending) unmake() error {
	err := p.uncreate()
	if err == nil || errors.Is(err, ErrNotMade) || p.record == nil {
		p.dropKept()
	}
	return err
}

// LeftEmptyError is a file redit made and could not look at, which it left
// there, empty, since it could not tell it from a file another program put
// at the name meanwhile (RD-105).
type LeftEmptyError struct {
	Err error
}

func (e *LeftEmptyError) Error() string {
	return "made and left empty: " + e.Err.Error()
}

func (e *LeftEmptyError) Unwrap() error { return e.Err }

// ErrNotMade is a created file's name that leads to another file by now,
// which redit leaves alone.
var ErrNotMade = errors.New("another file is at the name now")

// discard deletes the kept copies of files that are as they were.
func discard(untouched []*pending) {
	for _, p := range untouched {
		if p.kept != "" {
			p.dropKept()
		}
	}
}

// abandon is discard for files a failure leaves unwritten, and also removes
// the empty ones WriteAll created for them, each before its copy and record,
// so a crash between leaves the record of a file still there. One that
// cannot be removed keeps its record, so the next run asks about it (RD-61).
func abandon(untouched []*pending) {
	for _, p := range untouched {
		if p.created {
			_ = p.unmake() // nothing was written to it; one left behind is empty
			continue
		}
		discard([]*pending{p})
	}
}

// settle finishes a write that replace tried and that failed: an undone write
// deletes the kept copy and gets its modification time back; a write that
// could not be undone keeps the copy and names it.
func settle(err error, p *pending) error {
	var undone *UndoneError
	switch {
	case p.created:
		cause := err
		if errors.As(err, &undone) {
			cause = undone.Err
		}
		if removeErr := p.unmake(); removeErr != nil {
			return &WriteError{
				File: p.file,
				Err:  fmt.Errorf("%w, and removing it failed too: %w", cause, removeErr),
			}
		}
		return &UndoneError{Err: cause, Created: true}
	case errors.As(err, &undone):
		p.dropKept()
		// Setting a time needs the file's owner. Without it the time stays
		// new, and a caller that compares times installs the original
		// content, which is harmless, so the error changes nothing.
		_ = p.restoreTime()
		return undone
	default:
		return &WriteError{File: p.file, Kept: p.kept, Err: err}
	}
}

// readBounded reads a file through one open file, opened read-only with
// flags and without waiting on a pipe, and readRegular, so a name swapped
// since any check before, for a larger file, a device or a pipe, can neither
// fill memory nor make redit wait (RD-65.3).
func readBounded(file string, flags int) ([]byte, os.FileInfo, error) {
	//nolint:gosec // G304: a file the user asked redit to edit, or one a record names.
	f, err := os.OpenFile(file, os.O_RDONLY|syscall.O_NONBLOCK|flags, 0)
	if err != nil {
		return nil, nil, err //nolint:wrapcheck // FileProblem reads it as it is.
	}
	defer f.Close() //nolint:errcheck // read only.
	return readRegular(f)
}

// readRegular reads a regular file's content, up to the size redit edits, and
// its modification time.
func readRegular(f *os.File) ([]byte, os.FileInfo, error) {
	info, err := f.Stat()
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", f.Name(), err)
	}
	if !info.Mode().IsRegular() {
		return nil, nil, fmt.Errorf("%s %w", f.Name(), ErrNotRegular)
	}
	original, err := io.ReadAll(io.LimitReader(f, proto.MaxFileSize+1))
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", f.Name(), err)
	}
	if len(original) > proto.MaxFileSize {
		return nil, nil, core.ErrTooLarge
	}
	return original, info, nil
}

// rewritable is the part of an open file that replace uses; tests replace it
// to fail partway.
type rewritable interface {
	Truncate(size int64) error
	WriteAt(b []byte, off int64) (int, error)
	Sync() error
}

// replace truncates the file and writes the content. A failed truncation
// leaves the file as it was. A failure after it puts the original back; that
// is an UndoneError, or, when putting it back fails too, an error naming both.
func replace(f rewritable, original, content []byte) error {
	if err := f.Truncate(0); err != nil {
		return &UndoneError{Err: fmt.Errorf("truncate: %w", err)}
	}
	err := rewrite(f, content)
	if err == nil {
		return nil
	}
	if undoErr := rewrite(f, original); undoErr != nil {
		return fmt.Errorf("%w, and putting the original back failed too: %w", err, undoErr)
	}
	return &UndoneError{Err: err}
}

// rewrite writes content over a file already truncated or partly written, and
// syncs it.
func rewrite(f rewritable, content []byte) error {
	err := f.Truncate(0)
	if err == nil {
		_, err = f.WriteAt(content, 0)
	}
	if err == nil {
		err = f.Sync()
	}
	if err != nil {
		return fmt.Errorf("write: %w", err)
	}
	return nil
}

// privateFolder makes redit's folder for copies, or checks the one there: it
// must be a real folder, not a link, owned by the user running redit
// (ownedByMe), and it is made readable only by that user.
func privateFolder(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("make the folder: %w", err)
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return fmt.Errorf("check the folder: %w", err)
	}
	if !info.IsDir() || !ownedByMe(info) {
		return errors.New("it is not a folder of the user running redit")
	}
	if info.Mode().Perm() != 0o700 {
		//nolint:gosec // G302: a folder needs its execute bit to be used.
		if err := os.Chmod(dir, 0o700); err != nil {
			return fmt.Errorf("make it readable only by its owner: %w", err)
		}
	}
	return nil
}

// CopyError is a copy of the original that could not be kept, so the file was
// not touched.
type CopyError struct {
	Folder string
	Err    error
}

func (e *CopyError) Error() string {
	return "could not keep a copy of the original in " + e.Folder + ": " + e.Err.Error()
}

func (e *CopyError) Unwrap() error {
	return e.Err
}

// keepCopy writes the original into a new file in the copies folder, both
// readable only by the user, and syncs it before the original is touched.
func keepCopy(copies, file string, original []byte) (string, error) {
	if err := privateFolder(copies); err != nil {
		return "", &CopyError{Folder: copies, Err: err}
	}
	f, err := os.CreateTemp(copies, filepath.Base(file)+".*")
	if err != nil {
		return "", &CopyError{Folder: copies, Err: err}
	}
	if err := writeSynced(f, original); err != nil {
		// The original is untouched, so the half-made copy is useless.
		_ = os.Remove(f.Name())
		return "", &CopyError{Folder: copies, Err: err}
	}
	return f.Name(), nil
}

// writeSynced writes content to a new file, syncs and closes it.
func writeSynced(f *os.File, content []byte) error {
	_, err := f.Write(content)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}
