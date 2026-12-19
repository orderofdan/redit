// Package remote is redit's side on the server: it writes files, asks on the
// terminal, and talks to redit-local through the forwarded socket. Decisions
// that need no system live in internal/core; this package does the I/O.
package remote

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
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
// modification time are back, so the file is as it was.
type UndoneError struct {
	Err error
}

func (e *UndoneError) Error() string {
	return "the write failed and the original was put back: " + e.Err.Error()
}

func (e *UndoneError) Unwrap() error {
	return e.Err
}

// WriteError is a write that failed and could not be undone, so the file may
// be incomplete. Kept is the private copy of the original.
type WriteError struct {
	Kept string
	Err  error
}

func (e *WriteError) Error() string {
	return fmt.Sprintf("write failed partway, the original is kept in %s: %v", e.Kept, e.Err)
}

func (e *WriteError) Unwrap() error {
	return e.Err
}

// WriteInPlace replaces a file's content and keeps the file itself: its inode,
// mode and owner, because sudoedit, visudo and vipw refuse or misbehave when
// the file is replaced by a new one (decision 0004). It opens the file before
// anything changes, so a permission problem leaves it untouched and is
// returned as an error that matches fs.ErrPermission, and it refuses a file
// that is not a regular one. It reads the content it is about to replace
// through the same open file and keeps a private copy of it in the copies
// folder. Then it truncates, writes and syncs.
//
// A failure after that is undone through the same file: the original content
// goes back and so does the modification time, because sudoedit, visudo and
// crontab ignore redit's exit status and install a file whose size or time
// changed. That is an UndoneError. Only when the undoing fails too is it a
// WriteError, naming the kept copy.
func WriteInPlace(file string, content []byte, copies string) error {
	// A special file is refused before it is opened: opening some devices has
	// effects of its own. The open file is checked again below.
	if info, err := os.Stat(file); err == nil && !info.Mode().IsRegular() && !info.IsDir() {
		return fmt.Errorf("%s %w", file, ErrNotRegular)
	}
	//nolint:gosec // G304: the file the user asked redit to edit.
	f, err := os.OpenFile(file, os.O_RDWR|syscall.O_NONBLOCK, 0)
	if err != nil {
		return fmt.Errorf("open %s for writing: %w", file, err)
	}
	original, modified, err := readRegular(f)
	if err != nil {
		_ = f.Close() // nothing was written; the reading error is the one to report
		return err
	}
	kept, err := keepCopy(copies, filepath.Base(file), original)
	if err != nil {
		_ = f.Close()
		return err
	}
	err = replace(f, original, content)
	// The data is synced or the error is decided; a failed close cannot lose
	// what Sync wrote, so its error adds nothing.
	_ = f.Close()
	return settle(err, kept, func() error { return os.Chtimes(file, time.Time{}, modified) })
}

// settle finishes a write that replace tried: a finished or undone write
// deletes the kept copy, and an undone one gets its modification time back;
// a write that could not be undone keeps the copy and names it.
func settle(err error, kept string, restoreTime func() error) error {
	var undone *UndoneError
	switch {
	case err == nil:
		// A copy that cannot be deleted is private to the user and harmless.
		_ = os.Remove(kept)
		return nil
	case errors.As(err, &undone):
		_ = os.Remove(kept)
		// Setting a time needs the file's owner. Without it the time stays
		// new, and a caller that compares times installs the original
		// content, which is harmless, so the error changes nothing.
		_ = restoreTime()
		return undone
	default:
		return &WriteError{Kept: kept, Err: err}
	}
}

// readRegular reads a regular file's content, up to the size redit edits, and
// its modification time.
func readRegular(f *os.File) ([]byte, time.Time, error) {
	info, err := f.Stat()
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("read %s: %w", f.Name(), err)
	}
	if !info.Mode().IsRegular() {
		return nil, time.Time{}, fmt.Errorf("%s %w", f.Name(), ErrNotRegular)
	}
	original, err := io.ReadAll(io.LimitReader(f, proto.MaxFileSize+1))
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("read %s: %w", f.Name(), err)
	}
	if len(original) > proto.MaxFileSize {
		return nil, time.Time{}, core.ErrTooLarge
	}
	return original, info.ModTime(), nil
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
func keepCopy(copies, name string, original []byte) (string, error) {
	if err := privateFolder(copies); err != nil {
		return "", &CopyError{Folder: copies, Err: err}
	}
	f, err := os.CreateTemp(copies, name+".*")
	if err != nil {
		return "", &CopyError{Folder: copies, Err: err}
	}
	_, err = f.Write(original)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		// The original is untouched, so the half-made copy is useless.
		_ = os.Remove(f.Name())
		return "", &CopyError{Folder: copies, Err: err}
	}
	return f.Name(), nil
}
