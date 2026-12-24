package proto

import (
	"bytes"
	"errors"
	"io"
	"sync"
	"testing"
)

// testKey and otherKey are two different keys of the right size.
var (
	testKey  = bytes.Repeat([]byte{7}, KeySize)
	otherKey = bytes.Repeat([]byte{8}, KeySize)
)

// zeros is a source of randomness that always gives zeros, so challenges are
// predictable in tests.
type zeros struct{}

func (zeros) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}

// zeroChallenge is the challenge zeros gives, and zeroHello redit's hello with
// it.
var (
	zeroChallenge = make([]byte, ChallengeSize)
	zeroHello     = Message{Type: TypeHello, Version: Version, Challenge: zeroChallenge}
)

// end is one end of an in-memory connection.
type end struct {
	io.Reader
	io.Writer
}

// handshakes is what each side's handshake returned.
type handshakes struct {
	redit, helper       *Conn
	reditErr, helperErr error
}

// connect runs redit's and the helper's handshakes against each other over an
// in-memory connection. The connection is closed when the test ends.
func connect(t *testing.T, reditKey, helperKey []byte) handshakes {
	t.Helper()
	toHelper, fromRedit := io.Pipe()
	toRedit, fromHelper := io.Pipe()
	t.Cleanup(func() {
		for _, c := range []io.Closer{toHelper, fromRedit, toRedit, fromHelper} {
			_ = c.Close()
		}
	})
	var h handshakes
	var wg sync.WaitGroup
	wg.Go(
		func() { h.redit, h.reditErr = HandshakeRedit(end{toRedit, fromRedit}, reditKey, zeros{}) },
	)
	wg.Go(func() {
		h.helper, h.helperErr = HandshakeHelper(
			end{toHelper, fromHelper},
			oneKey(helperKey),
			zeros{},
		)
	})
	wg.Wait()
	return h
}

// script is a connection whose other side is played by the test: it reads the
// frames the test prepared and keeps what is written.
type script struct {
	in  *bytes.Reader
	out bytes.Buffer
}

func newScript(t *testing.T, messages ...Message) *script {
	t.Helper()
	return &script{in: bytes.NewReader(frames(t, messages...))}
}

// frames encodes messages as the frames a side would send.
func frames(tb testing.TB, messages ...Message) []byte {
	tb.Helper()
	bodies := make([][]byte, len(messages))
	for i := range messages {
		bodies[i] = mustEncode(tb, messages[i])
	}
	return rawFrames(tb, bodies...)
}

// rawScript is a script of frames with any bodies, also ones encode refuses.
func rawScript(t *testing.T, bodies ...[]byte) *script {
	t.Helper()
	return &script{in: bytes.NewReader(rawFrames(t, bodies...))}
}

func rawFrames(tb testing.TB, bodies ...[]byte) []byte {
	tb.Helper()
	var out bytes.Buffer
	for _, body := range bodies {
		if err := writeFrame(&out, body, MaxFrame); err != nil {
			tb.Fatal(err)
		}
	}
	return out.Bytes()
}

func (s *script) Read(p []byte) (int, error)  { return s.in.Read(p) }
func (s *script) Write(p []byte) (int, error) { return s.out.Write(p) }

// sent decodes the messages written to the script.
func (s *script) sent(t *testing.T) []Message {
	t.Helper()
	var got []Message
	for s.out.Len() > 0 {
		m, err := receive(&s.out, MaxFrame)
		if err != nil {
			t.Fatalf("a message written to the script is not valid: %v", err)
		}
		got = append(got, m)
	}
	return got
}

func mustEncode(tb testing.TB, m Message) []byte {
	tb.Helper()
	body, err := encode(m)
	if err != nil {
		tb.Fatal(err)
	}
	return body
}

// failing is a reader and writer whose every call fails.
type failing struct{}

var errBroken = errors.New("broken pipe")

func (failing) Read([]byte) (int, error)  { return 0, errBroken }
func (failing) Write([]byte) (int, error) { return 0, errBroken }

// oneKey is the key lookup of a helper that keeps one key.
func oneKey(key []byte) func(string) []byte {
	return func(string) []byte { return key }
}
