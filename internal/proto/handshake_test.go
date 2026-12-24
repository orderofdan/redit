package proto

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"slices"
	"strings"
	"sync"
	"testing"
)

// With the same key, both sides get a Conn, and the session's messages pass
// both ways, also ones larger than a handshake frame.
func TestHandshakeAndSession(t *testing.T) {
	t.Parallel()
	h := connect(t, testKey, testKey)
	if h.reditErr != nil || h.helperErr != nil {
		t.Fatalf("handshake failed: redit %v, helper %v", h.reditErr, h.helperErr)
	}
	open := Message{
		Type: TypeOpen,
		Host: "web1",
		Line: 12,
		Files: []File{
			{Path: "/etc/hosts", Content: bytes.Repeat([]byte("x"), 2*maxHandshakeFrame)},
		},
	}
	sent := make(chan error, 1)
	go func() { sent <- h.redit.Send(open) }()
	got, err := h.helper.Receive()
	if err != nil {
		t.Fatal(err)
	}
	if got.Type != TypeOpen || got.Host != "web1" || got.Line != 12 ||
		!bytes.Equal(got.Files[0].Content, open.Files[0].Content) {
		t.Errorf("helper received %+v, want %+v", got, open)
	}
	if err := <-sent; err != nil {
		t.Fatalf("redit could not send: %v", err)
	}
	go func() { sent <- h.helper.Send(Message{Type: TypeError, Code: "editor-failed", Text: "no editor"}) }()
	want := "the other side reported editor-failed: no editor"
	if _, err := h.redit.Receive(); err == nil || err.Error() != want {
		t.Errorf("redit received error %v, want %q", err, want)
	}
	if err := <-sent; err != nil {
		t.Errorf("the helper could not send: %v", err)
	}
}

// A wrong key fails on both sides with the same plain error.
func TestWrongKeyFailsOnBothSides(t *testing.T) {
	t.Parallel()
	h := connect(t, testKey, otherKey)
	if !errors.Is(h.reditErr, ErrWrongKey) || !errors.Is(h.helperErr, ErrWrongKey) {
		t.Fatalf("redit %v, helper %v; want ErrWrongKey on both", h.reditErr, h.helperErr)
	}
	if h.redit != nil || h.helper != nil {
		t.Error("a side got a connection despite the wrong key")
	}
	if want := "redit and redit-local hold different keys"; ErrWrongKey.Error() != want {
		t.Errorf("ErrWrongKey says %q, want %q", ErrWrongKey, want)
	}
}

// helperReply is what a helper holding key sends after redit's zero challenge,
// itself using a zero challenge.
func helperReply(key []byte) Message {
	return Message{
		Type: TypeChallenge, Version: Version, Challenge: zeroChallenge,
		Proof: proof(key, helperLabel, reditChallenge(testKey), zeroChallenge),
	}
}

// reditChallenge is the challenge redit with key sends with zeros as its
// randomness: its key's KeyID, then zeros (RD-67).
func reditChallenge(key []byte) []byte {
	challenge := make([]byte, ChallengeSize)
	id, _ := hex.DecodeString(KeyID(key))
	copy(challenge, id)
	return challenge
}

// redit proves nothing and sends nothing but its hello to a helper with the
// wrong key, and tells it the key is wrong.
func TestReditSendsNothingToAWrongHelper(t *testing.T) {
	t.Parallel()
	s := newScript(t, helperReply(otherKey))
	if _, err := HandshakeRedit(s, testKey, zeros{}); !errors.Is(err, ErrWrongKey) {
		t.Fatalf("error %v, want ErrWrongKey", err)
	}
	got := s.sent(t)
	if len(got) != 2 || got[0].Type != TypeHello || got[1].Type != TypeError ||
		got[1].Code != CodeWrongKey {
		t.Errorf("redit sent %+v; want hello, then the wrong-key error", got)
	}
}

// The helper accepts only redit's proof under its own key: not a proof under
// another key, and not its own proof sent back.
func TestHelperChecksReditsProof(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		proof []byte
	}{
		{"another key", proof(otherKey, reditLabel, zeroChallenge, zeroChallenge)},
		{"its own proof sent back", proof(testKey, helperLabel, zeroChallenge, zeroChallenge)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newScript(t, zeroHello, Message{Type: TypeProof, Proof: tt.proof})
			c, err := HandshakeHelper(s, oneKey(testKey), zeros{})
			if !errors.Is(err, ErrWrongKey) || c != nil {
				t.Fatalf("error %v, want ErrWrongKey and no connection", err)
			}
			got := s.sent(t)
			if len(got) != 2 || got[0].Type != TypeChallenge || got[1].Code != CodeWrongKey {
				t.Errorf("helper sent %+v; want its challenge, then the wrong-key error", got)
			}
		})
	}
	s := newScript(t, zeroHello, Message{
		Type: TypeProof, Proof: proof(testKey, reditLabel, zeroChallenge, zeroChallenge),
	})
	if _, err := HandshakeHelper(s, oneKey(testKey), zeros{}); err != nil {
		t.Errorf("the right proof was refused: %v", err)
	}
}

// Neither side accepts the session's messages before the handshake, so no file
// content moves before both sides have proved they hold the key.
func TestNoContentBeforeTheHandshake(t *testing.T) {
	t.Parallel()
	open := Message{Type: TypeOpen, Files: []File{{Path: "a", Content: []byte("x")}}}
	content := Message{Type: TypeContent, Files: []File{{Path: "a", Content: []byte("x")}}}
	tests := []struct {
		name   string
		helper bool // run the helper's side, else redit's
		script []Message
	}{
		{"helper gets open instead of hello", true, []Message{open}},
		{"redit gets content instead of a challenge", false, []Message{content}},
		{"redit gets ready instead of a challenge", false, []Message{{Type: TypeReady}}},
		{"helper gets open instead of a proof", true, []Message{zeroHello, open}},
		{"redit gets content instead of ready", false, []Message{helperReply(testKey), content}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if _, err := handshake(
				newScript(t, tt.script...),
				tt.helper,
			); !errors.Is(
				err,
				ErrBadMessage,
			) {
				t.Errorf("error %v, want ErrBadMessage", err)
			}
		})
	}
}

func handshake(s *script, helper bool) (*Conn, error) {
	if helper {
		return HandshakeHelper(s, oneKey(testKey), zeros{})
	}
	return HandshakeRedit(s, testKey, zeros{})
}

// Before the handshake, a stranger cannot make either side print text of its
// choosing: control characters are refused, and an error's text is left out.
func TestStrangersCannotChooseText(t *testing.T) {
	t.Parallel()
	for _, helper := range []bool{true, false} {
		escape := rawScript(
			t,
			[]byte(`{"type":"error","code":"busy","text":"\u001b[2J\nformat c:"}`),
		)
		if _, err := handshake(escape, helper); !errors.Is(err, ErrBadMessage) {
			t.Errorf("helper %v: error %v for control characters, want ErrBadMessage", helper, err)
		}
		for _, body := range []string{
			`{"type":"\u001b[2J","code":"busy"}`,
			`{"type":"ready","Run evil.exe to fix this":1}`,
			`{"type":"Run evil.exe to fix this"}`,
		} {
			_, err := handshake(rawScript(t, []byte(body)), helper)
			if !errors.Is(err, ErrBadMessage) || strings.Contains(err.Error(), "evil") ||
				strings.ContainsFunc(err.Error(), unprintable) {
				t.Errorf("helper %v: error %q repeats the stranger's text", helper, err)
			}
		}
		plain := newScript(t, Message{Type: TypeError, Code: "busy", Text: "run evil.exe"})
		_, err := handshake(plain, helper)
		if want := "the other side reported busy"; err == nil || err.Error() != want {
			t.Errorf("helper %v: error %v, want %q", helper, err, want)
		}
	}
}

// A file too large for a handshake frame is refused unread before the
// handshake, so a stranger cannot make a side hold it.
func TestHandshakeFramesAreSmall(t *testing.T) {
	t.Parallel()
	_, err := HandshakeHelper(
		rawScript(t, bytes.Repeat([]byte("x"), maxHandshakeFrame+1)),
		oneKey(testKey),
		zeros{},
	)
	var size *FrameSizeError
	if !errors.As(err, &size) || size.Limit != maxHandshakeFrame {
		t.Errorf("error %v, want a FrameSizeError at the handshake limit", err)
	}
}

// A side with another version is told so, even when its messages have fields
// this version does not know, and both report the two versions.
func TestOtherVersionIsRefused(t *testing.T) {
	t.Parallel()
	s := rawScript(t, []byte(`{"type":"hello","version":3,"challenge":"","future":true}`))
	_, err := HandshakeHelper(s, oneKey(testKey), zeros{})
	var version *VersionError
	if !errors.As(err, &version) || version.Ours != Version || version.Theirs != 3 {
		t.Fatalf("helper error %v, want a VersionError %d and 3", err, Version)
	}
	if want := "this side speaks protocol version 2 and the other side version 3"; err.Error() != want {
		t.Errorf("error says %q, want %q", err, want)
	}
	sent := s.sent(t)
	if len(sent) != 1 || sent[0].Code != CodeVersion || sent[0].Version != Version {
		t.Fatalf("helper sent %+v, want the version error", sent)
	}
	for _, reply := range []*script{
		newScript(t, Message{Type: TypeError, Code: CodeVersion, Version: 3}),
		rawScript(t, []byte(`{"type":"error","code":"version","version":3,"future":true}`)),
	} {
		_, err := HandshakeRedit(reply, testKey, zeros{})
		if !errors.As(err, &version) || version.Theirs != 3 ||
			err.Error() != "this side speaks protocol version 2 and the other side version 3" {
			t.Errorf("redit error %v, want a VersionError naming version 3", err)
		}
	}
	own := newScript(t, Message{Type: TypeError, Code: CodeVersion, Version: Version})
	if _, err := HandshakeRedit(own, testKey, zeros{}); !errors.Is(err, ErrBadMessage) {
		t.Errorf("a version error naming this side's version: %v, want ErrBadMessage", err)
	}
}

// A hello without a version is a bad message, not another version.
func TestHelloWithoutVersion(t *testing.T) {
	t.Parallel()
	s := rawScript(t, []byte(`{"type":"hello","challenge":"AAAA"}`))
	if _, err := HandshakeHelper(s, oneKey(testKey), zeros{}); !errors.Is(err, ErrBadMessage) {
		t.Errorf("error %v, want ErrBadMessage", err)
	}
	if sent := s.sent(t); len(sent) > 0 {
		t.Errorf("helper sent %+v to a bad hello", sent)
	}
}

func TestHandshakeFailures(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		run  func() error
		want string
	}{
		{"short key", func() error {
			_, err := HandshakeRedit(newScript(t), testKey[:5], zeros{})
			return err
		}, "the key has 5 bytes instead of 32"},
		{"no randomness", func() error {
			hello := Message{
				Type:      TypeHello,
				Version:   Version,
				Challenge: make([]byte, ChallengeSize),
			}
			_, err := HandshakeHelper(newScript(t, hello), oneKey(testKey), failing{})
			return err
		}, "make a challenge: broken pipe"},
		{"connection broken", func() error {
			_, err := HandshakeRedit(failing{}, testKey, zeros{})
			return err
		}, "send a message: broken pipe"},
		{"connection closed", func() error {
			_, err := HandshakeHelper(newScript(t), oneKey(testKey), zeros{})
			return err
		}, "the other side closed the connection"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if err := tt.run(); err == nil || err.Error() != tt.want {
				t.Errorf("error %v, want %q", err, tt.want)
			}
		})
	}
}

// After the handshake, a Conn neither sends nor accepts handshake messages,
// and says which side is at fault.
func TestConnRefusesHandshakeMessages(t *testing.T) {
	t.Parallel()
	c := &Conn{rw: newScript(t, Message{Type: TypeReady})}
	err := c.Send(Message{Type: TypeProof, Proof: make([]byte, proofSize)})
	if want := "this side cannot send a proof message after the handshake"; err == nil ||
		err.Error() != want {
		t.Errorf("Send error %v, want %q", err, want)
	}
	if _, err := c.Receive(); !errors.Is(err, ErrBadMessage) {
		t.Errorf("Receive error %v, want ErrBadMessage", err)
	}
	if _, err := c.Receive(); !errors.Is(err, ErrClosed) {
		t.Errorf("Receive on a closed connection: %v, want ErrClosed", err)
	}
}

// The two proofs differ, so neither side's proof can be sent back as the
// other's.
func TestProofsDifferByRole(t *testing.T) {
	t.Parallel()
	a, b := bytes.Repeat([]byte{1}, ChallengeSize), bytes.Repeat([]byte{2}, ChallengeSize)
	proofs := [][]byte{
		proof(testKey, helperLabel, a, b), proof(testKey, reditLabel, a, b),
		proof(testKey, helperLabel, b, a), proof(otherKey, helperLabel, a, b),
	}
	for i := range proofs {
		if slices.ContainsFunc(
			proofs[i+1:],
			func(p []byte) bool { return bytes.Equal(p, proofs[i]) },
		) {
			t.Errorf("proof %d repeats", i)
		}
	}
}

// ParseKey and ParseStopSecret read the same form, 32 bytes as 64
// hexadecimal digits.
func TestParseKey(t *testing.T) {
	t.Parallel()
	key := strings.Repeat("ab", KeySize)
	tests := []struct {
		name, text string
		ok         bool
	}{
		{"as setup writes it", key + "\n", true},
		{"with spaces", "  " + key + "\r\n", true},
		{"too short", key[2:], false},
		{"too long", key + "00", false},
		{"not hexadecimal", strings.Repeat("zz", KeySize), false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			for name, parse := range map[string]func([]byte) ([]byte, error){
				"ParseKey": ParseKey, "ParseStopSecret": ParseStopSecret,
			} {
				got, err := parse([]byte(tt.text))
				if tt.ok && (err != nil || len(got) != KeySize || got[0] != 0xab) {
					t.Errorf("%s: got %x, %v", name, got, err)
				}
				if !tt.ok && !errors.Is(err, ErrKeyFormat) {
					t.Errorf("%s: error %v, want ErrKeyFormat", name, err)
				}
			}
		})
	}
}

func TestReported(t *testing.T) {
	t.Parallel()
	err := fmt.Errorf("fetch: %w", &RemoteError{Code: CodeNotRead})
	if !Reported(err, CodeNotRead) || Reported(err, CodeNotOpened) ||
		Reported(errors.New("other"), CodeNotRead) {
		t.Error("Reported does not tell the codes apart")
	}
}

// ReceiveSmall takes a message up to SmallFrame and refuses a larger one,
// such as a message with files, which only Receive takes (RD-64).
func TestReceiveSmall(t *testing.T) {
	t.Parallel()
	h := connect(t, testKey, testKey)
	if h.reditErr != nil || h.helperErr != nil {
		t.Fatal(h.reditErr, h.helperErr)
	}
	done := Message{Type: TypeDone, Outcome: OutcomeSaved}
	go func() { _ = h.redit.Send(done) }()
	if got, err := h.helper.ReceiveSmall(); err != nil || got.Type != TypeDone {
		t.Errorf("a small message: %+v, %v", got, err)
	}
	large := Message{
		Type:  TypeOpen,
		Files: []File{{Path: "/etc/hosts", Content: make([]byte, SmallFrame)}},
	}
	go func() { _ = h.redit.Send(large) }()
	if _, err := h.helper.ReceiveSmall(); !errors.As(err, new(*FrameSizeError)) {
		t.Errorf("a message with a file: %v, want a FrameSizeError", err)
	}
}

// ReceiveAdmitted keeps a large message only when admit says so; one it does
// not is read and dropped, so the next message still arrives, and a small
// one never asks (RD-64).
func TestReceiveAdmitted(t *testing.T) {
	t.Parallel()
	h := connect(t, testKey, testKey)
	if h.reditErr != nil || h.helperErr != nil {
		t.Fatal(h.reditErr, h.helperErr)
	}
	large := Message{
		Type:  TypeOpen,
		Files: []File{{Path: "/etc/hosts", Content: make([]byte, SmallFrame)}},
	}
	small := Message{Type: TypeStop, Proof: make([]byte, StopSecretSize)}
	sent := make(chan error, 3)
	go func() {
		for _, m := range []Message{large, small, large} {
			sent <- h.redit.Send(m)
		}
	}()
	asked := 0
	refuse := func() bool { asked++; return false }
	if _, err := h.helper.ReceiveAdmitted(refuse); !errors.Is(err, ErrNotAdmitted) {
		t.Errorf("a large message refused: %v, want ErrNotAdmitted", err)
	}
	if got, err := h.helper.ReceiveAdmitted(refuse); err != nil || got.Type != TypeStop {
		t.Errorf("the small message after it: %+v, %v", got, err)
	}
	if asked != 1 {
		t.Errorf("admit was asked %d times, want once, for the large message only", asked)
	}
	if got, err := h.helper.ReceiveAdmitted(
		func() bool { return true },
	); err != nil ||
		got.Type != TypeOpen {
		t.Errorf("a large message let in: %+v, %v", got, err)
	}
	for range 3 {
		if err := <-sent; err != nil {
			t.Errorf("send: %v", err)
		}
	}
}

// shakeKeys runs redit's handshake with reditKey against the helper's with
// keys, over an in-memory connection, and gives each side's error.
func shakeKeys(
	t *testing.T,
	reditKey []byte,
	keys func(id string) []byte,
) (reditErr, helperErr error) {
	t.Helper()
	reditEnd, helperEnd := net.Pipe()
	t.Cleanup(func() { _ = reditEnd.Close(); _ = helperEnd.Close() })
	var wg sync.WaitGroup
	wg.Go(func() { _, reditErr = HandshakeRedit(reditEnd, reditKey, rand.Reader) })
	wg.Go(func() { _, helperErr = HandshakeHelper(helperEnd, keys, rand.Reader) })
	wg.Wait()
	return reditErr, helperErr
}

// The helper proves with the key that the KeyID at the start of redit's
// challenge names: a server's own; for any other, this computer's, as a
// redit from before per-server keys sends a challenge random throughout; and
// a key that then does not prove is a wrong key on both sides (RD-67).
func TestHandshakeHelperKeys(t *testing.T) {
	t.Parallel()
	third := bytes.Repeat([]byte{3}, KeySize)
	keys := func(id string) []byte {
		if id == KeyID(otherKey) {
			return otherKey
		}
		return testKey
	}
	for _, tt := range []struct {
		name string
		key  []byte
		ok   bool
	}{
		{"a server's own key", otherKey, true},
		{"this computer's key", testKey, true},
		{"a key the helper does not hold", third, false},
	} {
		reditErr, helperErr := shakeKeys(t, tt.key, keys)
		if (reditErr == nil) != tt.ok || (helperErr == nil) != tt.ok {
			t.Errorf("%s: redit %v, helper %v", tt.name, reditErr, helperErr)
		}
		if !tt.ok && (!errors.Is(reditErr, ErrWrongKey) || !errors.Is(helperErr, ErrWrongKey)) {
			t.Errorf(
				"%s: redit %v, helper %v; want a wrong key on both",
				tt.name,
				reditErr,
				helperErr,
			)
		}
	}
}

// KeyID is 16 hexadecimal digits that differ between keys, and redit's
// challenge starts with its key's, the rest random.
func TestKeyID(t *testing.T) {
	t.Parallel()
	id := KeyID(testKey)
	if b, err := hex.DecodeString(id); err != nil || len(b) != keyIDSize || id == KeyID(otherKey) {
		t.Errorf("KeyID %q", id)
	}
	s := newScript(t)
	_, _ = HandshakeRedit(s, testKey, rand.Reader) // the script answers nothing
	sent := s.sent(t)
	if len(sent) != 1 || hex.EncodeToString(sent[0].Challenge[:keyIDSize]) != id ||
		bytes.Equal(sent[0].Challenge[keyIDSize:], make([]byte, ChallengeSize-keyIDSize)) {
		t.Errorf("redit's hello %+v; want its key's id, then random bytes", sent)
	}
}

// A key's text, as its file holds it, reads back as the key.
func TestKeyText(t *testing.T) {
	t.Parallel()
	if key, err := ParseKey([]byte(KeyText(testKey))); err != nil || !bytes.Equal(key, testKey) {
		t.Errorf("read back %x, %v", key, err)
	}
}
