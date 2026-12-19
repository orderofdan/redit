package remote

import (
	"errors"
	"io/fs"
	"net"
	"path/filepath"
	"syscall"

	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// FileProblem chooses the line for a file that cannot be edited or written,
// before the session or at the write; after the edit, extra says the edited
// copy is kept.
func FileProblem(file string, err error, extra ...string) string {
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
	default:
		return output.Problem(filepath.Base(file), err, extra...)
	}
}

// WriteProblem chooses the line for an error from WriteInPlace. The write
// comes after the edit, so every line says the edited copy is kept.
func WriteProblem(file string, err error) string {
	var undone *UndoneError
	var failed *WriteError
	var copyErr *CopyError
	// A write's own failures come first: they can wrap a permission error
	// too, but only one at the open means redit never touched the file.
	switch {
	case errors.As(err, &failed):
		return output.WriteFailed(file, failed.Kept, failed.Err)
	case errors.As(err, &undone):
		return output.WriteUndone(file, undone.Err)
	case errors.As(err, &copyErr):
		return output.CopyFailed(file, copyErr.Folder, copyErr.Err)
	default:
		return FileProblem(file, err, output.CopyStays)
	}
}

// OpenProblem chooses the line for a session whose file was never opened:
// there is no edited copy.
func OpenProblem(name string, err error) string {
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return output.OpenTimedOut(name)
	}
	if proto.Reported(err, proto.CodeNotOpened) {
		return output.NotOpened(name)
	}
	return output.Problem(name, err)
}

// SessionProblem chooses the line for a session that ended in an error after
// the file was opened: nothing was written, and the edited copy is kept.
func SessionProblem(name string, err error) string {
	var netErr net.Error
	switch {
	case errors.As(err, &netErr) && netErr.Timeout():
		return output.HelperStopped(name)
	case connectionLost(err):
		return output.ConnectionClosed(name)
	default:
		return output.Problem(name, err, output.CopyStays)
	}
}

// connectionLost says whether the other end closed or reset the connection.
func connectionLost(err error) bool {
	return errors.Is(err, proto.ErrClosed) || errors.Is(err, net.ErrClosed) ||
		errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.EPIPE)
}

// ConnectProblem chooses the line for an error from Connect.
func ConnectProblem(err error) string {
	var key *KeyError
	switch {
	case errors.Is(err, ErrNoHelper):
		return output.HelperUnreachable()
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
