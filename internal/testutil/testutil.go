// Package testutil holds the test helpers that more than one package needs
// (.claude/rules/tests.md). Only tests import it.
package testutil

import (
	"bytes"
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
