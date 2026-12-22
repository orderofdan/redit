package testutil

import (
	"bytes"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// Writes from several goroutines all arrive, and reading meanwhile is safe
// (the race detector checks it).
func TestBuffer(t *testing.T) {
	var b Buffer
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			_, _ = b.Write([]byte("ab"))
			_ = b.String()
		})
	}
	wg.Wait()
	if got := b.String(); got != strings.Repeat("ab", 10) {
		t.Errorf("the buffer holds %q", got)
	}
}

// Eventually says true once the condition holds, and false when it never does
// within the time.
func TestEventually(t *testing.T) {
	calls := 0
	if !Eventually(time.Second, func() bool { calls++; return calls == 3 }) || calls != 3 {
		t.Errorf("held after %d calls, want 3", calls)
	}
	start := time.Now()
	if Eventually(20*time.Millisecond, func() bool { return false }) {
		t.Error("a condition that never holds held")
	}
	if waited := time.Since(start); waited < 20*time.Millisecond {
		t.Errorf("gave up after %v, before the time was up", waited)
	}
}

// A Slow connection moves everything, a piece at a time, one wait before
// each piece.
func TestSlow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := net.Pipe()
		defer a.Close() //nolint:errcheck // a test pipe.
		defer b.Close() //nolint:errcheck // a test pipe.
		data := bytes.Repeat([]byte("ab"), SlowPiece+1)
		start := time.Now()
		go func() { _, _ = (Slow{Conn: a, Every: time.Second}).Write(data) }()
		got := make([]byte, len(data))
		if _, err := io.ReadFull(
			Slow{Conn: b, Every: time.Second},
			got,
		); err != nil ||
			!bytes.Equal(got, data) {
			t.Fatalf("read %v", err)
		}
		if took := time.Since(start); took < 3*time.Second {
			t.Errorf("three pieces took %v, want at least three waits", took)
		}
	})
}
