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
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/proto"
)

// ErrFolder is a name that leads to a folder.
var ErrFolder = errors.New("is a folder")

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
}

// ErrReplaced is a file put back from its kept original that is no longer
// the file the record names.
var ErrReplaced = errors.New("the file was replaced since")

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
// removes it again, and so does putting the files back. A file that is there by then appeared
// meanwhile: a link there is refused, and anything else is opened without
// following a link and is a conflict, even when empty, until the change is
// Agreed to write over what it holds (prepareChange).
func WriteAll(changes []Change, copies string, stop <-chan struct{}) error {
	opened, err := prepareAll(changes, copies)
	if err != nil {
		return err
	}
	defer closeAll(opened)
	for i, c := range changes {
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

// prepareAll opens every file and keeps a copy of each (prepare), or, when one
// fails or no longer holds its Original, discards what it made, closes what
// it opened, and says why: a BatchError or a ConflictError.
func prepareAll(changes []Change, copies string) ([]*pending, error) {
	opened := make([]*pending, 0, len(changes))
	conflict := &ConflictError{}
	for _, c := range changes {
		p, err := prepareChange(c, copies)
		if err != nil {
			abandon(opened)
			closeAll(opened)
			return nil, &BatchError{File: c.File, Err: err}
		}
		opened = append(opened, p)
		// What the file holds now is read through the file that is written.
		p.done = bytes.Equal(p.original, c.Content)
		if !p.done && (!bytes.Equal(p.original, c.Original) || p.appeared && !c.Agreed) {
			conflict.Files = append(conflict.Files, c.File)
			conflict.Holds = append(conflict.Holds, p.original)
		}
	}
	if len(conflict.Files) > 0 {
		abandon(opened)
		closeAll(opened)
		return nil, conflict
	}
	if err := writeRecords(opened, changes); err != nil {
		abandon(opened)
		closeAll(opened)
		return nil, err
	}
	return opened, nil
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
		return prepare(c.File, copies, 0)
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
	p, err = prepare(c.File, copies, noFollow)
	switch {
	case err != nil && isLink(c.File): // made a link between the two looks
		return nil, fmt.Errorf("%s: %w", c.File, ErrLinkAppeared)
	case err != nil:
		return nil, err
	}
	p.appeared = true
	return p, nil
}

// prepareExpected opens a file a kept original is put back into: not through
// a link, and only while it is the file the record names.
func prepareExpected(c Change, copies string) (*pending, error) {
	if isLink(c.File) {
		return nil, fmt.Errorf("%s: %w", c.File, ErrReplaced)
	}
	p, err := prepare(c.File, copies, noFollow)
	if err != nil {
		return nil, err
	}
	if !os.SameFile(p.info, c.Expect) {
		p.dropKept()
		_ = p.f.Close()
		return nil, fmt.Errorf("%s: %w", c.File, ErrReplaced)
	}
	return p, nil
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
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		_ = os.Remove(file) // just made, empty, and not yet known by anyone
		return nil, fmt.Errorf("create %s: %w", file, err)
	}
	return &pending{file: file, f: f, created: true, made: info, info: info}, nil
}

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
	info     os.FileInfo // the file opened, for its record
	record   *os.File    // the kept original's record, locked while WriteAll runs
}

// openFile is an open file that WriteAll writes and closes; tests replace it
// to fail.
type openFile interface {
	rewritable
	Close() error
}

// prepare opens a file for writing and keeps a copy of its content, changing
// nothing in it. A special file is refused before it is opened: opening some
// devices has effects of its own. The open file is checked again.
func prepare(file, copies string, flags int) (*pending, error) {
	if info, err := os.Stat(file); err == nil && !info.Mode().IsRegular() && !info.IsDir() {
		return nil, fmt.Errorf("%s %w", file, ErrNotRegular)
	}
	//nolint:gosec // G304: the file the user asked redit to edit.
	f, err := os.OpenFile(file, os.O_RDWR|syscall.O_NONBLOCK|flags, 0)
	if err != nil {
		return nil, fmt.Errorf("open %s for writing: %w", file, err)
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

// restoreTime gives the file its modification time back.
func (p *pending) restoreTime() error {
	// Its callers ignore the error, as settle explains.
	return os.Chtimes(p.file, time.Time{}, p.modified) //nolint:wrapcheck // see above.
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
		if p.created {
			if err := p.unmake(); err != nil {
				failed = append(failed, &WriteError{File: p.file, Err: err})
			}
			continue
		}
		if err := rewrite(p.f, p.original); err != nil {
			failed = append(failed, &WriteError{File: p.file, Kept: p.kept, Err: err})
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
// the file found; between the look and the removal no check is possible.
// One already gone is as good as removed.
func (p *pending) uncreate() error {
	now, err := os.Lstat(p.file)
	same := err == nil && os.SameFile(now, p.made)
	_ = p.f.Close()
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return err //nolint:wrapcheck // the caller names the file.
	case !same:
		return ErrNotMade
	}
	return os.Remove(p.file) //nolint:wrapcheck // as above.
}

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
