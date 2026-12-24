// Package testutil holds the test helpers that more than one package needs
// (.claude/rules/tests.md). Only tests import it.
package testutil

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/orderofdan/redit/internal/proto"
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

// A Slow connection moves at most SlowPiece bytes at a time, after waiting
// Every before each read and write, as a slow link would; under
// testing/synctest the waits take no real time. A frame's header and body
// are two reads, so the other side's one write of a small frame waits two of
// Every: keep twice Every within the deadline under test.
type Slow struct {
	net.Conn
	Every time.Duration
}

// SlowPiece is the most a Slow connection moves at once.
const SlowPiece = 64 << 10

func (s Slow) Read(p []byte) (int, error) {
	time.Sleep(s.Every)
	piece := p[:min(len(p), SlowPiece)]
	return s.Conn.Read(piece) //nolint:wrapcheck // a reader must return io.EOF itself.
}

func (s Slow) Write(p []byte) (int, error) {
	written := 0
	for len(p) > 0 {
		time.Sleep(s.Every)
		n, err := s.Conn.Write(p[:min(len(p), SlowPiece)])
		written += n
		if err != nil {
			return written, err //nolint:wrapcheck // the connection's own error, as a writer gives it.
		}
		p = p[n:]
	}
	return written, nil
}

// Handshaken runs the handshake with a zero key over two ends of a
// connection, the helper's side in another goroutine, and gives redit's
// connection and the helper's.
func Handshaken(t *testing.T, redit, helper io.ReadWriter) (reditConn, helperConn *proto.Conn) {
	t.Helper()
	key := make([]byte, proto.KeySize)
	helperSide := make(chan *proto.Conn, 1)
	go func() {
		conn, _ := proto.HandshakeHelper(helper, func(string) []byte { return key }, rand.Reader)
		helperSide <- conn
	}()
	reditConn, err := proto.HandshakeRedit(redit, key, rand.Reader)
	if err != nil {
		if c, ok := redit.(io.Closer); ok {
			_ = c.Close() // so the helper's side ends too
		}
		t.Fatal(err)
	}
	if helperConn = <-helperSide; helperConn == nil {
		t.Fatal("the helper's side of the handshake failed")
	}
	return reditConn, helperConn
}

// BigFiles is one 4 MiB file, which takes many pieces of a Slow connection.
func BigFiles() []proto.File {
	return []proto.File{{Path: "/etc/big", Content: bytes.Repeat([]byte("a\n"), 2<<20)}}
}

// RepoDoc is a document at the repo's root, read from a package two folders
// below it, as every package in internal is, with every run of spaces and
// line breaks made one space, so a phrase is found wherever its lines break.
func RepoDoc(t *testing.T, name string) string {
	t.Helper()
	text, err := os.ReadFile("../../" + name) //nolint:gosec // G304: the repo's own document.
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(strings.Fields(string(text)), " ")
}
