package proto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"strings"
)

// KeySize is the size of the key redit-local setup creates and copies to the
// server.
const KeySize = 32

// ErrKeyFormat is a key file that does not hold a key as setup writes it.
var ErrKeyFormat = fmt.Errorf("it does not hold %d hexadecimal digits", 2*KeySize)

// ParseKey reads a key as redit-local setup writes it on both sides: 64
// hexadecimal digits, with any spaces or line break around them.
func ParseKey(text []byte) ([]byte, error) {
	return parseHex(text, KeySize)
}

// ParseStopSecret reads the helper's stop secret as redit-local run writes it
// into its stop file: 64 hexadecimal digits, with any spaces or line break
// around them.
func ParseStopSecret(text []byte) ([]byte, error) {
	return parseHex(text, StopSecretSize)
}

// parseHex reads size bytes written as hexadecimal digits. Both sizes are 32,
// so ErrKeyFormat's count holds for each.
func parseHex(text []byte, size int) ([]byte, error) {
	b, err := hex.DecodeString(strings.TrimSpace(string(text)))
	if err != nil || len(b) != size {
		return nil, ErrKeyFormat
	}
	return b, nil
}

// ErrWrongKey is a handshake where the other side did not prove it holds this
// side's key: redit and redit-local hold different keys, or another program
// answered. Both sides report it: the side that finds it tells the other before
// it stops.
var ErrWrongKey = errors.New("redit and redit-local hold different keys")

// VersionError is a handshake with a side that speaks another protocol version.
type VersionError struct {
	Ours, Theirs int
}

func (e *VersionError) Error() string {
	return fmt.Sprintf("this side speaks protocol version %d and the other side version %d",
		e.Ours, e.Theirs)
}

// RemoteError is an error the other side reported with a code this side does
// not turn into an error of its own.
type RemoteError struct {
	Code Code
	Text string
}

func (e *RemoteError) Error() string {
	if e.Text == "" {
		return fmt.Sprintf("the other side reported %s", e.Code)
	}
	return fmt.Sprintf("the other side reported %s: %s", e.Code, e.Text)
}

// Reported says whether err is the other side reporting the code.
func Reported(err error, code Code) bool {
	remote, ok := errors.AsType[*RemoteError](err)
	return ok && remote.Code == code
}

// The labels that keep the two proofs apart, so neither side's proof can be
// sent back as the other's.
const (
	helperLabel = "redit/2 helper proof"
	reditLabel  = "redit/2 redit proof"
)

// A Conn is a connection after a successful handshake. Only a Conn sends and
// receives the session's messages, so no file content moves before both sides
// have proved they hold the key.
type Conn struct {
	rw io.ReadWriter
	// KeyID is the key the handshake passed with, as redit named it, or ""
	// for a redit from before per-server keys, which names none (RD-67).
	KeyID string
}

// KeyID names a key without telling it: the first 8 bytes of its SHA-256, as
// 16 lowercase hexadecimal digits, which redit sends in its hello, before
// either side has proved anything, so the helper knows which key to prove
// with; a key cannot be found from it (RD-67).
func KeyID(key []byte) string {
	sum := sha256.Sum256(key)
	return hex.EncodeToString(sum[:8])
}

// isKeyID says whether text could be a KeyID.
func isKeyID(text string) bool {
	b, err := hex.DecodeString(text)
	return err == nil && len(b) == 8 && strings.ToLower(text) == text
}

// OneKey is the key lookup for a side that holds one key: it finds key for
// its own KeyID and for none, as from a redit before per-server keys.
func OneKey(key []byte) func(id string) ([]byte, bool) {
	own := KeyID(key)
	return func(id string) ([]byte, bool) {
		return key, id == "" || id == own
	}
}

// Send sends one session message.
func (c *Conn) Send(m Message) error {
	if isHandshake(m.Type) {
		return fmt.Errorf("this side cannot send a %s message after the handshake", m.Type)
	}
	return send(c.rw, m, MaxFrame)
}

// Receive receives one session message, or the error the other side reported.
func (c *Conn) Receive() (Message, error) {
	return c.receiveUpTo(MaxFrame)
}

// ReceiveSmall is Receive for a message that carries no files, at most
// SmallFrame, so a peer cannot make this side hold a large one (RD-64).
func (c *Conn) ReceiveSmall() (Message, error) {
	return c.receiveUpTo(SmallFrame)
}

// ReceiveAdmitted is Receive that keeps a message larger than SmallFrame only
// when admit says so, once its length is known; it drops one it does not,
// and gives ErrNotAdmitted (RD-64).
func (c *Conn) ReceiveAdmitted(admit func() bool) (Message, error) {
	return c.receiveWith(MaxFrame, admit)
}

func (c *Conn) receiveUpTo(limit int) (Message, error) {
	return c.receiveWith(limit, nil)
}

func (c *Conn) receiveWith(limit int, admit func() bool) (Message, error) {
	body, err := readAdmitted(c.rw, limit, admit)
	var m Message
	if err == nil {
		m, err = decode(body)
	}
	if err != nil {
		return Message{}, err
	}
	if isHandshake(m.Type) {
		return Message{}, badMessage("a %s message after the handshake", m.Type)
	}
	if m.Type == TypeError {
		return Message{}, remoteError(m, true)
	}
	return m, nil
}

// HandshakeRedit runs redit's side of the handshake on the server: it proves
// the helper holds the key before it proves its own. The challenge comes from
// random, which is crypto/rand.Reader outside tests.
func HandshakeRedit(rw io.ReadWriter, key []byte, random io.Reader) (*Conn, error) {
	ours, err := newChallenge(key, random)
	if err != nil {
		return nil, err
	}
	hello := Message{Type: TypeHello, Version: Version, Challenge: ours, KeyID: KeyID(key)}
	err = send(rw, hello, maxHandshakeFrame)
	if err != nil {
		return nil, err
	}
	reply, err := receiveFirst(rw, TypeChallenge)
	if err != nil {
		return nil, err
	}
	if !hmac.Equal(reply.Proof, proof(key, helperLabel, ours, reply.Challenge)) {
		return nil, refuseKey(rw)
	}
	mine := Message{Type: TypeProof, Proof: proof(key, reditLabel, ours, reply.Challenge)}
	if err := send(rw, mine, maxHandshakeFrame); err != nil {
		return nil, err
	}
	if _, err := expect(rw, TypeReady); err != nil {
		return nil, err
	}
	return &Conn{rw: rw, KeyID: hello.KeyID}, nil
}

// HandshakeHelper runs the helper's side of the handshake on the owner's
// computer with one key, answering a hello from redit.
func HandshakeHelper(rw io.ReadWriter, key []byte, random io.Reader) (*Conn, error) {
	return HandshakeHelperKeys(rw, OneKey(key), random)
}

// HandshakeHelperKeys is HandshakeHelper with the key the hello names, which
// keys finds: a server's own key, or this computer's (RD-67). A key it does
// not find is a wrong key, said as such, as a key that does not prove is.
func HandshakeHelperKeys(
	rw io.ReadWriter,
	keys func(id string) ([]byte, bool),
	random io.Reader,
) (*Conn, error) {
	hello, err := receiveFirst(rw, TypeHello)
	if err != nil {
		return nil, err
	}
	key, found := keys(hello.KeyID)
	if !found {
		return nil, refuseKey(rw)
	}
	ours, err := newChallenge(key, random)
	if err != nil {
		return nil, err
	}
	reply := Message{
		Type:      TypeChallenge,
		Version:   Version,
		Challenge: ours,
		Proof:     proof(key, helperLabel, hello.Challenge, ours),
	}
	err = send(rw, reply, maxHandshakeFrame)
	if err != nil {
		return nil, err
	}
	theirs, err := expect(rw, TypeProof)
	if err != nil {
		return nil, err
	}
	if !hmac.Equal(theirs.Proof, proof(key, reditLabel, hello.Challenge, ours)) {
		return nil, refuseKey(rw)
	}
	if err := send(rw, Message{Type: TypeReady}, maxHandshakeFrame); err != nil {
		return nil, err
	}
	return &Conn{rw: rw, KeyID: hello.KeyID}, nil
}

// newChallenge checks the key and reads a fresh challenge.
func newChallenge(key []byte, random io.Reader) ([]byte, error) {
	if len(key) != KeySize {
		return nil, fmt.Errorf("the key has %d bytes instead of %d", len(key), KeySize)
	}
	challenge := make([]byte, ChallengeSize)
	if _, err := io.ReadFull(random, challenge); err != nil {
		return nil, fmt.Errorf("make a challenge: %w", err)
	}
	return challenge, nil
}

// proof is HMAC-SHA256 under the key over a role's label and both challenges,
// redit's first. The challenges have a fixed size, so the order is unambiguous.
func proof(key []byte, label string, reditChallenge, helperChallenge []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(label))
	mac.Write(reditChallenge)
	mac.Write(helperChallenge)
	return mac.Sum(nil)
}

// refuseKey tells the other side the key is wrong, so it reports the same
// error, and returns that error.
func refuseKey(w io.Writer) error {
	// The other side may already be gone; the error to report is the key.
	_ = send(w, Message{Type: TypeError, Code: CodeWrongKey}, maxHandshakeFrame)
	return ErrWrongKey
}

// receiveFirst reads the other side's first message. It reads the version
// before anything else, so that a side with another version, whose messages
// may have other fields, is told so and reported as a VersionError; and a
// version error from such a side is understood the same way.
func receiveFirst(rw io.ReadWriter, want Type) (Message, error) {
	body, err := readFrame(rw, maxHandshakeFrame)
	if err != nil {
		return Message{}, err
	}
	var head struct {
		Type    Type `json:"type"`
		Code    Code `json:"code"`
		Version int  `json:"version"`
	}
	if json.Unmarshal(body, &head) == nil && head.Version >= 1 && head.Version != Version {
		switch {
		case head.Type == want:
			_ = send(
				rw,
				Message{Type: TypeError, Code: CodeVersion, Version: Version},
				maxHandshakeFrame,
			)
			return Message{}, &VersionError{Ours: Version, Theirs: head.Version}
		case head.Type == TypeError && head.Code == CodeVersion:
			return Message{}, &VersionError{Ours: Version, Theirs: head.Version}
		}
	}
	m, err := decode(body)
	if err != nil {
		return Message{}, err
	}
	return accept(m, want)
}

// expect reads a handshake message of the given type.
func expect(r io.Reader, want Type) (Message, error) {
	m, err := receive(r, maxHandshakeFrame)
	if err != nil {
		return Message{}, err
	}
	return accept(m, want)
}

// accept takes a handshake message of the wanted type, and turns an error
// message into the error the other side reported. Before the handshake the
// other side is not proved, so its text is left out.
func accept(m Message, want Type) (Message, error) {
	switch m.Type {
	case want:
		return m, nil
	case TypeError:
		return Message{}, remoteError(m, false)
	default:
		return Message{}, badMessage("expected a %s message, not %s", want, m.Type)
	}
}

// remoteError turns an error message into this side's error, with the other
// side's text only when the other side is proved.
func remoteError(m Message, withText bool) error {
	switch m.Code {
	case CodeWrongKey:
		return ErrWrongKey
	case CodeVersion:
		if m.Version == Version {
			return badMessage("the version error names this side's own version")
		}
		return &VersionError{Ours: Version, Theirs: m.Version}
	default:
		remote := &RemoteError{Code: m.Code}
		if withText {
			remote.Text = m.Text
		}
		return remote
	}
}

func send(w io.Writer, m Message, limit int) error {
	body, err := encode(m)
	if err != nil {
		return err
	}
	err = writeFrame(w, body, limit)
	if size := (*FrameSizeError)(nil); errors.As(err, &size) {
		return fmt.Errorf("this side built a message that cannot be sent: %w", err)
	}
	return err
}

func receive(r io.Reader, limit int) (Message, error) {
	body, err := readFrame(r, limit)
	if err != nil {
		return Message{}, err
	}
	return decode(body)
}
