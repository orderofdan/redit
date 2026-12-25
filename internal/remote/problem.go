package remote

import (
	"errors"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"syscall"

	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// FileProblem chooses the line for a file that cannot be edited or written,
// before the session or at the write; after the edit, extra says the edited
// copy is kept.
func FileProblem(file string, err error, extra ...string) string {
	return fileProblemAs(file, filepath.Base(file), err, extra...)
}

// fileProblemAs is FileProblem, saying the file by name where the line only
// names it; a line about the state of the file at its path, missing, a
// folder, special, on a read-only file system or not writable, keeps the
// path, since under sudoedit and crontab that is the copy's state (RD-97).
func fileProblemAs(file, name string, err error, extra ...string) string {
	if errors.Is(err, syscall.ENOTDIR) {
		if part := notFolderIn(file); part != "" {
			return output.ParentNotFolder(file, part, extra...)
		}
	}
	switch {
	case errors.Is(err, fs.ErrPermission):
		return output.NoPermission(file, extra...)
	case errors.Is(err, fs.ErrNotExist):
		return output.Missing(file, extra...)
	case errors.Is(err, ErrFolder), errors.Is(err, syscall.EISDIR):
		return output.Folder(file, extra...)
	case errors.Is(err, ErrNotRegular):
		return output.NotRegular(file, extra...)
	case errors.Is(err, syscall.EROFS):
		return output.ReadOnly(file, extra...)
	case errors.Is(err, ErrBusy):
		return output.Busy(name, extra...)
	default:
		return output.Problem(name, err, extra...)
	}
}

// notFolderIn finds the part of a path, as typed, that is there but is no
// folder, the first one the system meets walking it from the top, or "" when
// there is none by now.
func notFolderIn(file string) string {
	return firstPart(file, func(part string) bool {
		//nolint:gosec // G703: a part of the path of the file the user asked redit to edit.
		info, err := os.Stat(part)
		return err == nil && !info.IsDir()
	})
}

// brokenLinkIn finds the part of a path, as typed, that is a link leading
// nowhere, or "" when there is none.
func brokenLinkIn(file string) string {
	return firstPart(file, func(part string) bool {
		if !isLink(part) {
			return false
		}
		//nolint:gosec // G703: a part of the path of the file the user asked redit to edit.
		_, err := os.Stat(part)
		return errors.Is(err, fs.ErrNotExist)
	})
}

// folderOf is a file's folder as typed, not cleaned as filepath.Dir cleans
// it: the system resolves a link before a .. after it, so broken/../x is in
// broken/.., not in the folder that holds broken.
func folderOf(file string) string {
	for i := len(file) - 1; i > 0; i-- {
		if os.IsPathSeparator(file[i]) {
			return file[:i]
		}
	}
	if file != "" && os.IsPathSeparator(file[0]) {
		return file[:1]
	}
	return "."
}

// linkTarget is where a link that leads nowhere leads in the end, as the
// system finds it: through any links after it, each relative target taken
// from its own link's real folder. It is "" when a link changed meanwhile and
// cannot be read, the links go round, or the target holds a character a
// terminal would act on, since whoever made the link chose it.
func linkTarget(link string) string {
	for range 40 {
		target, err := os.Readlink(link)
		if err != nil {
			return ""
		}
		if !filepath.IsAbs(target) {
			target = folderOf(link) + string(filepath.Separator) + target
		}
		target = resolved(target)
		if !isLink(target) {
			if proto.Printable(target) != target {
				return ""
			}
			return target
		}
		link = target
	}
	return ""
}

// resolved is a path with the longest part of it that exists taken through
// its links to its real place, and the rest, which does not exist and so
// holds no link, cleaned after it; a path of which no part exists is as it
// was.
func resolved(path string) string {
	for end := len(path); end > 0; end-- {
		if end < len(path) && !os.IsPathSeparator(path[end]) {
			continue
		}
		if actual, err := filepath.EvalSymlinks(path[:end]); err == nil {
			return filepath.Join(actual, path[end:])
		}
	}
	return path
}

// firstPart gives the first part of a path, as typed, for which is says
// true, walking from the top as the system does: each part a separator
// follows, so the last name only when the path ends in one.
func firstPart(file string, is func(string) bool) string {
	for i := 1; i < len(file); i++ {
		if os.IsPathSeparator(file[i]) && is(file[:i]) {
			return file[:i]
		}
	}
	return ""
}

// WriteProblem chooses the line for a file's error from WriteAll. The write
// comes after the edit, so every line says the edited copy is kept. A line
// that only names the file says it by name, as Saved and Waiting do, never
// by a caller's temporary copy; one that gives a command or a place to look,
// or says the state of the file at its path, keeps the path (RD-97).
func WriteProblem(file, name string, err error) string {
	var undone *UndoneError
	var failed *WriteError
	var copyErr *CopyError
	var folderGone *FolderGoneError
	var lockErr *LockError
	var leftEmpty *LeftEmptyError
	// A write's own failures come first: they can wrap a permission error
	// too, but only one at the open means redit never touched the file.
	switch {
	case errors.Is(err, ErrNotMade):
		return output.NotMade(file)
	case errors.As(err, &failed):
		return output.WriteFailed(file, failed.Kept, failed.Err)
	case errors.As(err, &folderGone):
		return output.MissingFolder(file, folderGone.Folder, output.CopyStays)
	case errors.Is(err, ErrLinkAppeared):
		return output.LinkAppeared(file, output.CopyStays)
	case errors.As(err, &lockErr):
		return output.LockFailed(file, lockErr.Err, output.CopyStays)
	case errors.Is(err, ErrLeadsElsewhere):
		return output.LeadsElsewhere(file, output.CopyStays)
	case errors.As(err, &undone) && undone.Created:
		return output.CreateUndone(name, undone.Err)
	case errors.As(err, &undone):
		return output.WriteUndone(name, undone.Err)
	case errors.As(err, &copyErr):
		return output.CopyFailed(name, copyErr.Folder, copyErr.Err)
	case errors.As(err, &leftEmpty):
		return output.CreateLeftEmpty(file, leftEmpty.Err)
	default:
		return fileProblemAs(file, name, err, output.CopyStays)
	}
}

// OpenProblem chooses the line for a session whose files were never opened:
// there is no edited copy.
func OpenProblem(names []string, err error) string {
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return output.OpenTimedOut(names)
	}
	switch {
	case proto.Reported(err, proto.CodeNotOpened):
		return output.NotOpened(names)
	case proto.Reported(err, proto.CodeOpeningFull):
		return output.HelperBusy(names)
	}
	return output.Problem(output.List(names), err)
}

// SessionProblem chooses the line for a session that ended in an error after
// the files were opened: nothing was written, and the edited copies are kept.
func SessionProblem(names []string, err error) string {
	var netErr net.Error
	switch {
	case errors.As(err, &netErr) && netErr.Timeout():
		return output.HelperStopped(names)
	case connectionLost(err):
		return output.ConnectionClosed(names)
	default:
		return output.Problem(output.List(names), err, output.CopiesStayFor(names))
	}
}

// connectionLost says whether the other end closed or reset the connection.
// On macOS a write to a socket whose other end went before it, as when
// sshd's forward finds no helper and closes, can fail with ENOTCONN rather
// than EPIPE, by how the two race (RD-66).
func connectionLost(err error) bool {
	return errors.Is(err, proto.ErrClosed) || errors.Is(err, net.ErrClosed) ||
		errors.Is(
			err,
			syscall.ECONNRESET,
		) || errors.Is(err, syscall.EPIPE) || errors.Is(err, syscall.ENOTCONN)
}

// ConnectProblem chooses the line for an error from Connect.
func ConnectProblem(err error) string {
	var key *KeyError
	switch {
	case errors.As(err, &key) && errors.Is(err, fs.ErrNotExist):
		return output.KeyMissing(key.File)
	case errors.As(err, &key) && errors.Is(err, errKeyNotPrivate):
		return output.KeyNotPrivate(key.File)
	case errors.As(err, &key) && errors.Is(err, errKeyNotYours):
		return output.KeyNotYours(key.File)
	case errors.As(err, &key):
		return output.KeyUnusable(key.File, key.Err)
	default:
		return output.Problem("", err)
	}
}
