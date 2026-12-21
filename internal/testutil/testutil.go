// Package testutil holds the test helpers that more than one package needs
// (.claude/rules/tests.md). Only tests import it.
package testutil

import (
	"bytes"
	"encoding/binary"
	"io"
	"sync"
	"time"
)

// Buffer is a buffer that one goroutine or process writes while a test reads
// it.
type Buffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *Buffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p) //nolint:wrapcheck // a bytes.Buffer only fails by panicking.
}

func (b *Buffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// Eventually checks cond every few milliseconds until it holds or the time is
// up, and says whether it held. It is for waiting on another process, or on a
// buffer nothing signals, where testing/synctest cannot fake the clock.
func Eventually(within time.Duration, cond func() bool) bool {
	deadline := time.Now().Add(within)
	for !cond() {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(5 * time.Millisecond)
	}
	return true
}

// AnswerOtherVersion plays a helper of protocol version 3 to redit's hello:
// it reads one frame and answers with an error that names version 3, as a
// helper of another version does.
func AnswerOtherVersion(c io.ReadWriter) {
	var size [4]byte
	if _, err := io.ReadFull(c, size[:]); err != nil {
		return
	}
	if _, err := io.CopyN(io.Discard, c, int64(binary.BigEndian.Uint32(size[:]))); err != nil {
		return
	}
	const body = `{"type":"error","code":"version","version":3}`
	_, _ = c.Write(binary.BigEndian.AppendUint32(nil, uint32(len(body))))
	_, _ = c.Write([]byte(body))
}
