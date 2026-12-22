// Package proto is the protocol between redit on the server and redit-local on
// the owner's computer: length-prefixed JSON messages and the shared-key
// handshake that must succeed before any file content is exchanged. It works
// on any byte stream and touches nothing of the system. docs/PROTOCOL.md
// describes the protocol; decision 0006 says why redit has its own.
package proto

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// Size limits. A frame's body is the JSON of one message.
const (
	// MaxFileSize is the largest file redit edits (docs/DESIGN.md).
	MaxFileSize = 8 << 20
	// MaxFrame is the largest frame after the handshake. It holds several files
	// at the largest size, which base64 makes a third bigger in JSON.
	MaxFrame = 64 << 20
	// Before the handshake succeeds, frames are at most maxHandshakeFrame, so
	// that a stranger cannot make either side hold a large message.
	maxHandshakeFrame = 4 << 10
)

// headerSize is the length prefix: 4 bytes, big-endian.
const headerSize = 4

// FrameSizeError is a frame whose body is empty or larger than the limit. Its
// text names only the limit: the size may come from a stranger, and a number
// such as 4294967295 is long to listen to.
type FrameSizeError struct {
	Size, Limit int64
}

func (e *FrameSizeError) Error() string {
	if e.Size == 0 {
		return "a message is empty"
	}
	return "a message is larger than the limit of " + SizeText(e.Limit)
}

// SizeText says a size the way it reads best aloud: "64 MiB", "4 KiB" or
// "4097 bytes". The other packages use it too, so a size is always said the
// same way.
func SizeText[N int | int64](n N) string {
	switch {
	case n > 0 && n%(1<<20) == 0:
		return fmt.Sprintf("%d MiB", n>>20)
	case n > 0 && n%(1<<10) == 0:
		return fmt.Sprintf("%d KiB", n>>10)
	default:
		return fmt.Sprintf("%d bytes", n)
	}
}

// ErrClosed is the other side closing the connection, also in the middle of a
// message.
var ErrClosed = errors.New("the other side closed the connection")

// readError says why a message could not be received. The end of the stream
// is ErrClosed, so the cause reads plainly; the stream's own error stays
// wrapped behind it.
func readError(err error) error {
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return &closedError{err: err}
	}
	return fmt.Errorf("receive a message: %w", err)
}

type closedError struct{ err error }

func (*closedError) Error() string     { return ErrClosed.Error() }
func (e *closedError) Unwrap() []error { return []error{ErrClosed, e.err} }

// writeFrame writes one frame in a single write, so frames never interleave;
// a writer that splits a write, such as idle.Conn, must keep its chunks
// together.
func writeFrame(w io.Writer, body []byte, limit int) error {
	if len(body) == 0 || len(body) > limit {
		return &FrameSizeError{Size: int64(len(body)), Limit: int64(limit)}
	}
	size := uint32(len(body)) //nolint:gosec // G115: len(body) is at most limit, at most MaxFrame.
	frame := binary.BigEndian.AppendUint32(make([]byte, 0, headerSize+len(body)), size)
	if _, err := w.Write(append(frame, body...)); err != nil {
		return fmt.Errorf("send a message: %w", err)
	}
	return nil
}

// readFrame reads one frame's body. It checks the length against the limit
// before it reads or allocates the body.
func readFrame(r io.Reader, limit int) ([]byte, error) {
	var header [headerSize]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return nil, readError(err)
	}
	size := int64(binary.BigEndian.Uint32(header[:]))
	if size == 0 || size > int64(limit) {
		return nil, &FrameSizeError{Size: size, Limit: int64(limit)}
	}
	body := make([]byte, size)
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, readError(err)
	}
	return body, nil
}
