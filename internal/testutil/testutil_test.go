package testutil

import (
	"strings"
	"sync"
	"testing"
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
