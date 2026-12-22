// Package idle gives a connection deadlines that measure the time without
// progress rather than the whole exchange, so a large message on a slow link
// takes as long as it needs while a connection that moves nothing still ends
// the wait (RD-27).
package idle

import (
	"fmt"
	"net"
	"sync"
	"time"
)

// chunk is the most a write sends under one deadline, so a write fails only
// below chunk bytes per wait, such as about 2 KiB a second for a 30-second
// wait.
const chunk = 64 << 10

// A Conn is a net.Conn whose reads and writes may each go a set time without
// moving a byte. Its own SetDeadline methods would be undone by the next read
// or write; use Wait, WaitWrites, Within and Stop.
type Conn struct {
	net.Conn

	// writing keeps one Write's chunks together, so a frame written in one
	// call is never interleaved with another's.
	writing sync.Mutex

	mu          sync.Mutex
	read, write time.Duration // 0 waits for ever
	stopped     bool
}

// New wraps a connection, with no deadlines until Wait sets them.
func New(c net.Conn) *Conn {
	return &Conn{Conn: c}
}

// Wait lets each read go at most d without moving a byte, and each write's
// chunk at most d, from now, including a read already waiting in another
// goroutine; 0 lets them wait for ever. It also ends a Stop.
func (c *Conn) Wait(d time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.read, c.write, c.stopped = d, d, false
	if err := c.SetDeadline(after(d)); err != nil {
		return fmt.Errorf("set the deadline: %w", err)
	}
	return nil
}

// WaitWrites is Wait for writes only, so a read another goroutine runs keeps
// its own wait.
func (c *Conn) WaitWrites(d time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.write = d
	if c.stopped {
		return nil // the writes stay ended
	}
	if err := c.SetWriteDeadline(after(d)); err != nil {
		return fmt.Errorf("set the write deadline: %w", err)
	}
	return nil
}

// Within gives every read and write together until d from now, however
// bytes move, for an exchange of small messages a stranger could otherwise
// stretch a byte at a time, such as the handshake. It also ends a Stop.
func (c *Conn) Within(d time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.read, c.write, c.stopped = 0, 0, false
	if err := c.SetDeadline(time.Now().Add(d)); err != nil {
		return fmt.Errorf("set the deadline: %w", err)
	}
	return nil
}

// Stop ends every read and write at once, and those after it, until the next
// Wait or Within; a signal uses it to end a wait.
func (c *Conn) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.stopped = true
	_ = c.SetDeadline(time.Now()) // a closed connection has ended its waits already
}

// Read reads after giving the read its wait again.
func (c *Conn) Read(p []byte) (int, error) {
	if err := c.extend(false); err != nil {
		return 0, err
	}
	return c.Conn.Read(p) //nolint:wrapcheck // a reader must return io.EOF itself.
}

// Write writes p a chunk at a time, giving each chunk the write's wait.
func (c *Conn) Write(p []byte) (int, error) {
	c.writing.Lock()
	defer c.writing.Unlock()
	written := 0
	for len(p) > 0 {
		if err := c.extend(true); err != nil {
			return written, err
		}
		n, err := c.Conn.Write(p[:min(len(p), chunk)])
		written += n
		if err != nil {
			return written, err //nolint:wrapcheck // the connection's own error, as a writer gives it.
		}
		p = p[n:]
	}
	return written, nil
}

// extend sets a read's or a write's deadline its wait from now, unless the
// waits were stopped or have no limit.
func (c *Conn) extend(writes bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	wait, set := c.read, c.SetReadDeadline
	if writes {
		wait, set = c.write, c.SetWriteDeadline
	}
	if c.stopped || wait == 0 {
		return nil
	}
	return set(time.Now().Add(wait))
}

func after(d time.Duration) time.Time {
	if d == 0 {
		return time.Time{}
	}
	return time.Now().Add(d)
}
