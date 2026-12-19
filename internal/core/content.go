// Package core holds every decision redit and redit-local make that does not
// need the system: whether an edit changed a file, how to repair what a
// Windows editor added, how to read the arguments a caller passes, and safe
// file names. It takes data and returns data, so all of it is tested directly
// (.claude/rules/go.md).
package core

import (
	"bytes"
	"errors"

	"github.com/orderofdan/redit/internal/proto"
)

// bom is the UTF-8 byte-order mark.
var bom = []byte{0xEF, 0xBB, 0xBF}

// ErrBinary is a file with a NUL byte, which is not text a text editor should
// change. Its text, like ErrTooLarge's, is said after the file's name.
var ErrBinary = errors.New("has a NUL byte, so it is not a text file")

// ErrTooLarge is a file larger than redit edits.
var ErrTooLarge = errors.New("is larger than " + proto.SizeText(proto.MaxFileSize))

// Editable says whether a file's content is something redit edits, and why
// not. Decide applies it to the edited copy as well, because an editor can save
// a file as UTF-16, full of NUL bytes.
func Editable(content []byte) error {
	if len(content) > proto.MaxFileSize {
		return ErrTooLarge
	}
	if bytes.IndexByte(content, 0) >= 0 {
		return ErrBinary
	}
	return nil
}

// Repairs are the changes Decide undid because the editor made them and the
// original did not have them.
type Repairs struct {
	LineEndings   bool // CRLF turned back into LF
	ByteOrderMark bool // an added byte-order mark removed
}

// A Decision is what an edit means for the file on the server.
type Decision struct {
	Changed bool    // the repaired content differs from the original
	Content []byte  // what to write when Changed
	Repairs Repairs // what was repaired; empty when nothing changed
}

// Decide compares the edited copy with the original. It first undoes what an
// editor on Windows may have added: a byte-order mark the original did not
// have, and CRLF line endings when the original had no carriage return. An
// edit that equals the original after that is unchanged, and must not be
// written: callers such as sudoedit and crontab count a rewrite of the same
// bytes as a change (decision 0004). An edited copy that is not editable text,
// such as one saved as UTF-16, is refused with the reason, and must not be
// written either.
func Decide(original, edited []byte) (Decision, error) {
	if err := Editable(edited); err != nil {
		return Decision{}, err
	}
	content, repairs := repair(original, edited)
	if bytes.Equal(content, original) {
		return Decision{}, nil
	}
	return Decision{Changed: true, Content: content, Repairs: repairs}, nil
}

func repair(original, edited []byte) ([]byte, Repairs) {
	var r Repairs
	if bytes.HasPrefix(edited, bom) && !bytes.HasPrefix(original, bom) {
		edited = edited[len(bom):]
		r.ByteOrderMark = true
	}
	if bytes.IndexByte(original, '\r') < 0 && bytes.Contains(edited, []byte("\r\n")) {
		edited = bytes.ReplaceAll(edited, []byte("\r\n"), []byte("\n"))
		r.LineEndings = true
	}
	return edited, r
}
