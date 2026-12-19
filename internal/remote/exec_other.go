//go:build !unix

package remote

import (
	"errors"
	"io/fs"
)

// execProgram cannot replace redit with another program here; redit runs on
// Linux.
func execProgram(program string, _ []string) error {
	return &fs.PathError{Op: "exec", Path: program, Err: errors.ErrUnsupported}
}
