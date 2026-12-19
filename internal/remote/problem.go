package remote

import (
	"errors"
	"io/fs"
	"syscall"

	"github.com/orderofdan/redit/internal/output"
)

// WriteProblem chooses the line for an error from WriteInPlace.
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
	case errors.Is(err, fs.ErrPermission):
		return output.NoPermission(file)
	case errors.Is(err, fs.ErrNotExist):
		return output.Missing(file)
	case errors.Is(err, ErrNotRegular):
		return output.NotRegular(file)
	case errors.Is(err, syscall.EISDIR):
		return output.Folder(file)
	default:
		return output.Problem(file, err)
	}
}
