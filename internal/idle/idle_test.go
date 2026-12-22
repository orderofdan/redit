package idle

import (
	"bytes"
	"errors"
	"io"
	"net"
	"os"
	"testing"
	"testing/synctest"
	"time"
)

const wait = 30 * time.Second

func pipe(t *testing.T) (*Conn, net.Conn) {
	t.Helper()
	ours, theirs := net.Pipe()
	t.Cleanup(func() {
		_ = ours.Close()
		_ = theirs.Close()
	})
	return New(ours), theirs
}

// A read that keeps getting bytes, each within the wait, goes on far past
// it; one that gets none for the wait ends with the deadline.
func TestReadsWaitForProgress(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, other := pipe(t)
		if err := c.Wait(wait); err != nil {
			t.Fatal(err)
		}
		const parts = 10
		go func() {
			for range parts {
				time.Sleep(wait * 2 / 3)
				_, _ = other.Write([]byte("x"))
			}
		}()
		start := time.Now()
		got := make([]byte, parts)
		if _, err := io.ReadFull(c, got); err != nil {
			t.Fatalf(
				"a read that moved every %v ended after %v: %v",
				wait*2/3,
				time.Since(start),
				err,
			)
		}
		start = time.Now()
		if _, err := c.Read(
			got,
		); !errors.Is(err, os.ErrDeadlineExceeded) ||
			time.Since(start) != wait {
			t.Errorf(
				"a read with nothing coming ended after %v with %v, want the deadline after %v",
				time.Since(start),
				err,
				wait,
			)
		}
	})
}

// A large write to a slow reader goes on while each chunk moves within the
// wait, and all of it arrives; a write nobody reads ends with the deadline.
func TestWritesWaitForProgress(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, other := pipe(t)
		if err := c.WaitWrites(wait); err != nil {
			t.Fatal(err)
		}
		data := bytes.Repeat([]byte("abcd"), 5*chunk/4)
		got := make(chan []byte)
		go func() {
			var b bytes.Buffer
			buf := make([]byte, chunk)
			for b.Len() < len(data) {
				time.Sleep(wait / 2)
				n, _ := io.ReadFull(other, buf[:min(chunk, len(data)-b.Len())])
				b.Write(buf[:n])
			}
			got <- b.Bytes()
		}()
		start := time.Now()
		if n, err := c.Write(data); err != nil || n != len(data) || time.Since(start) <= wait {
			t.Fatalf(
				"wrote %d of %d in %v: %v; want all, after more than %v",
				n,
				len(data),
				time.Since(start),
				err,
				wait,
			)
		}
		if !bytes.Equal(<-got, data) {
			t.Error("the bytes that arrived differ")
		}
		start = time.Now()
		if _, err := c.Write(
			[]byte("x"),
		); !errors.Is(err, os.ErrDeadlineExceeded) ||
			time.Since(start) != wait {
			t.Errorf("a write nobody read ended after %v with %v", time.Since(start), err)
		}
	})
}

// Stop ends a waiting read at once, and the next read too, even with bytes
// coming; Wait ends the stop. Wait(0) waits for ever.
func TestStop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, other := pipe(t)
		if err := c.Wait(wait); err != nil {
			t.Fatal(err)
		}
		ended := make(chan error)
		go func() {
			_, err := c.Read(make([]byte, 1))
			ended <- err
		}()
		synctest.Wait()
		c.Stop()
		if err := <-ended; !errors.Is(err, os.ErrDeadlineExceeded) {
			t.Errorf("a stopped read ended with %v", err)
		}
		if _, err := c.Read(make([]byte, 1)); !errors.Is(err, os.ErrDeadlineExceeded) {
			t.Errorf("a read after the stop: %v", err)
		}
		if err := c.WaitWrites(wait); err != nil {
			t.Fatal(err)
		}
		if _, err := c.Write([]byte("x")); !errors.Is(err, os.ErrDeadlineExceeded) {
			t.Errorf("a write after the stop, with only WaitWrites since: %v", err)
		}
		if err := c.Wait(0); err != nil {
			t.Fatal(err)
		}
		go func() {
			time.Sleep(10 * wait)
			_, _ = other.Write([]byte("y"))
		}()
		if _, err := c.Read(make([]byte, 1)); err != nil {
			t.Errorf("a read with no limit: %v", err)
		}
	})
}

// Within ends the exchange at its deadline however bytes keep coming, so a
// stranger cannot stretch a handshake a byte at a time; it also ends a Stop.
func TestWithin(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, other := pipe(t)
		c.Stop()
		if err := c.Within(wait); err != nil {
			t.Fatal(err)
		}
		trickled := make(chan struct{})
		go func() {
			defer close(trickled)
			for {
				time.Sleep(wait * 2 / 3)
				if _, err := other.Write([]byte("x")); err != nil {
					return
				}
			}
		}()
		start := time.Now()
		got := make([]byte, 1)
		if _, err := c.Read(got); err != nil {
			t.Fatalf("Within kept the Stop: %v", err)
		}
		_, err := io.ReadAll(c)
		if !errors.Is(err, os.ErrDeadlineExceeded) || time.Since(start) != wait {
			t.Errorf(
				"a trickle ended after %v with %v, want the deadline at %v",
				time.Since(start),
				err,
				wait,
			)
		}
		_ = c.Close()
		<-trickled
	})
}

// WaitWrites leaves the deadline of a read that waits alone, as the helper's
// session reads redit's messages while it sends.
func TestWaitWritesLeavesReads(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, _ := pipe(t)
		if err := c.Wait(wait); err != nil {
			t.Fatal(err)
		}
		ended := make(chan error)
		go func() {
			_, err := c.Read(make([]byte, 1))
			ended <- err
		}()
		synctest.Wait()
		start := time.Now()
		if err := c.WaitWrites(10 * wait); err != nil {
			t.Fatal(err)
		}
		if err := <-ended; !errors.Is(err, os.ErrDeadlineExceeded) || time.Since(start) != wait {
			t.Errorf(
				"the read ended after %v with %v, want its own deadline at %v",
				time.Since(start),
				err,
				wait,
			)
		}
	})
}

// Two writes at once, each of several chunks, arrive one whole after the
// other, so frames written in one call never interleave.
func TestWritesKeepTogether(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c, other := pipe(t)
		a, b := bytes.Repeat([]byte("a"), 3*chunk), bytes.Repeat([]byte("b"), 3*chunk)
		for _, data := range [][]byte{a, b} {
			go func() { _, _ = c.Write(data) }()
		}
		got := make([]byte, len(a)+len(b))
		if _, err := io.ReadFull(other, got); err != nil {
			t.Fatal(err)
		}
		if first := got[:len(a)]; !bytes.Equal(first, a) && !bytes.Equal(first, b) {
			t.Error("the two writes interleaved")
		}
	})
}
