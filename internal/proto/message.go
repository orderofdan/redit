package proto

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Version is the protocol version this build speaks. Both sides must speak the
// same one. Version 2 added the closed message (RD-4.1).
const Version = 2

// Type names a message.
type Type string

// The handshake's messages, in order, and the error either side may send.
const (
	TypeHello     Type = "hello"     // redit: version and challenge
	TypeChallenge Type = "challenge" // helper: version, challenge and proof
	TypeProof     Type = "proof"     // redit: proof
	TypeReady     Type = "ready"     // helper: the handshake succeeded
	TypeError     Type = "error"     // either side: code and text
)

// The session's messages, which only a Conn sends and receives.
const (
	TypeOpen    Type = "open"    // redit: the files to edit
	TypeOpened  Type = "opened"  // helper: the editor that opened them
	TypeFetch   Type = "fetch"   // redit: asks for the files' current content
	TypeContent Type = "content" // helper: the files' current content
	TypeDone    Type = "done"    // redit: how the session ended
	TypeClosed  Type = "closed"  // helper: the editor that waits has closed
)

// The messages that stop the helper, which redit-local stop sends and
// receives in place of a session. A server's redit has no part in them, and
// cannot send a stop the helper takes: that needs the secret the helper keeps
// on its own computer.
const (
	TypeStop     Type = "stop"     // redit-local stop: the helper's stop secret
	TypeBusy     Type = "busy"     // helper: files are open, so it does not stop
	TypeStopping Type = "stopping" // helper: it stops, with the files open now
)

// StopSecretSize is the size of the secret a stop must carry.
const StopSecretSize = 32

// Outcome is how a session ended, so the helper knows whether to keep the
// edited copy.
type Outcome string

// The outcomes a done message reports.
const (
	OutcomeSaved     Outcome = "saved"
	OutcomeUnchanged Outcome = "unchanged"
	OutcomeCancelled Outcome = "cancelled"
	OutcomeFailed    Outcome = "failed"
)

// Code names an error a side reports to the other: a short word of lower-case
// letters and hyphens, so it is safe to print even before the handshake.
type Code string

// The error codes. The handshake uses wrong-key and version; during a
// session the helper reports not-opened when it could not make its copies or
// start the editor, or when it is stopping and opens no new files, and
// not-read when it could not read an edited copy.
const (
	CodeWrongKey  Code = "wrong-key"
	CodeVersion   Code = "version"
	CodeNotOpened Code = "not-opened"
	CodeNotRead   Code = "not-read"
	// CodeWrongSecret is a stop without the helper's stop secret.
	CodeWrongSecret Code = "wrong-secret"
	// CodeOpeningFull is a session the helper did not open because it was
	// reading as many other sessions' files as it reads at once (RD-64).
	CodeOpeningFull Code = "opening-full"
)

// ChallengeSize is the size of each side's random challenge, and proofSize the
// size of an HMAC-SHA256 proof.
const (
	ChallengeSize = 32
	proofSize     = 32
)

// MaxTotalSize is the most file content one message holds: five files of the
// largest size, which base64 keeps within MaxFrame.
const MaxTotalSize = 5 * MaxFileSize

// MaxFiles is the most files one message may carry, and so one redit
// command may open (owner, 2026-12-21): with one window per file, more is
// too many to move through with a screen reader, and it bounds the folders
// a helper makes for one session.
const MaxFiles = 20

// MaxPathSize is the longest path a file in a message may have: Linux's
// PATH_MAX, the longest path one system call takes. A path can still be
// longer, through a deep working folder, so redit sends DisplayPath.
const MaxPathSize = 4096

// A Message is one message of any type; each type uses only some fields.
type Message struct {
	Type      Type    `json:"type"`
	Version   int     `json:"version,omitzero"`
	Challenge []byte  `json:"challenge,omitzero"`
	Proof     []byte  `json:"proof,omitzero"` // challenge and proof; stop: the stop secret
	Host      string  `json:"host,omitzero"`  // open: the server's name, as the user knows it
	Line      int     `json:"line,omitzero"`  // open: the line to start on, from +NUMBER
	Files     []File  `json:"files,omitzero"` // open and content; busy and stopping: names only
	Editor    string  `json:"editor,omitzero"`
	Waits     bool    `json:"waits,omitzero"` // opened: the editor reports when it closes; stopping: the helper waits for open files
	Outcome   Outcome `json:"outcome,omitzero"`
	Code      Code    `json:"code,omitzero"`
	Text      string  `json:"text,omitzero"`
	KeyID     string  `json:"key,omitzero"` // hello: which key redit holds (KeyID), so the helper knows which to prove
}

// A File is one file's path on the server and its content. The helper treats
// the path as a name to show, never as a path on its own computer.
type File struct {
	Path    string `json:"path"`
	Content []byte `json:"content"`
}

// ErrBadMessage is a message from the other side that is not valid JSON, has
// unknown fields, or lacks what its type needs.
var ErrBadMessage = errors.New("a message from the other side could not be read")

// badMessageError is ErrBadMessage with a reason in redit's own words. The
// reason never repeats text the other side chose, which may come from a
// stranger before the handshake; a library error stays wrapped, out of the
// text.
type badMessageError struct {
	reason string
	err    error
}

func (e *badMessageError) Error() string   { return ErrBadMessage.Error() + ": " + e.reason }
func (e *badMessageError) Unwrap() []error { return []error{ErrBadMessage, e.err} }

func badMessage(format string, args ...any) error {
	return &badMessageError{reason: fmt.Sprintf(format, args...)}
}

// encode checks a message this side built and turns it into a frame's body.
func encode(m Message) ([]byte, error) {
	if err := check(m); err != nil {
		return nil, fmt.Errorf("this side built a message that cannot be sent: %w", err)
	}
	body, err := json.Marshal(m)
	if err != nil {
		return nil, fmt.Errorf("this side could not encode a message: %w", err)
	}
	return body, nil
}

// decode reads a frame's body strictly: unknown fields, duplicate fields and
// invalid UTF-8 are errors, and the message must have what its type needs.
func decode(body []byte) (Message, error) {
	var m Message
	if err := json.Unmarshal(body, &m, json.RejectUnknownMembers(true)); err != nil {
		return Message{}, &badMessageError{
			reason: "it is not JSON of the form redit uses, or has a field redit does not know",
			err:    err,
		}
	}
	if err := check(m); err != nil {
		return Message{}, &badMessageError{reason: err.Error(), err: err}
	}
	return m, nil
}

// codes are the forms a code may take.
var codes = regexp.MustCompile(`^[a-z][a-z-]{0,31}$`)

// types are the message types this version knows.
var types = []Type{
	TypeHello, TypeChallenge, TypeProof, TypeReady, TypeError,
	TypeOpen, TypeOpened, TypeFetch, TypeContent, TypeDone, TypeClosed,
	TypeStop, TypeBusy, TypeStopping,
}

// check says whether a message has what its type needs, has no fields of other
// types, and holds no control characters in the text either side may print.
// The type is checked first, so the reasons below may name it.
func check(m Message) error {
	if !slices.Contains(types, m.Type) {
		return errors.New("its type is unknown")
	}
	if err := checkText(m); err != nil {
		return err
	}
	if !reflect.DeepEqual(m, ownFields(m)) {
		return fmt.Errorf("the %s message has fields of another type", m.Type)
	}
	return checkType(m)
}

func checkType(m Message) error {
	switch m.Type {
	case TypeHello:
		return checkHandshake(m, false)
	case TypeChallenge:
		return checkHandshake(m, true)
	case TypeProof:
		return need(len(m.Proof) == proofSize, m.Type, sized(proofSize, "proof"))
	case TypeError:
		if m.Code == CodeVersion && m.Version < 1 {
			return errors.New("the version error names no version")
		}
		return need(m.Code != "", m.Type, "a code")
	case TypeOpen, TypeContent:
		return checkFiles(m)
	case TypeOpened:
		return need(m.Editor != "", m.Type, "the editor's name")
	case TypeDone:
		outcomes := []Outcome{OutcomeSaved, OutcomeUnchanged, OutcomeCancelled, OutcomeFailed}
		return need(slices.Contains(outcomes, m.Outcome), m.Type, "a known outcome")
	case TypeStop:
		return need(len(m.Proof) == StopSecretSize, m.Type, sized(StopSecretSize, "secret"))
	case TypeBusy, TypeStopping:
		return checkNames(m)
	default: // ready, fetch and closed have no fields
		return nil
	}
}

// ownFields keeps only the fields a message's type has (docs/PROTOCOL.md).
func ownFields(m Message) Message {
	own := Message{Type: m.Type}
	switch m.Type {
	case TypeHello:
		own.Version, own.Challenge, own.KeyID = m.Version, m.Challenge, m.KeyID
	case TypeChallenge:
		own.Version, own.Challenge, own.Proof = m.Version, m.Challenge, m.Proof
	case TypeProof:
		own.Proof = m.Proof
	case TypeError:
		own.Code, own.Text, own.Version = m.Code, m.Text, m.Version
	case TypeOpen:
		own.Host, own.Line, own.Files = m.Host, m.Line, m.Files
	case TypeOpened:
		own.Editor, own.Waits = m.Editor, m.Waits
	case TypeContent:
		own.Files = m.Files
	case TypeDone:
		own.Outcome = m.Outcome
	case TypeStop:
		own.Proof = m.Proof
	case TypeBusy:
		own.Files = m.Files
	case TypeStopping:
		own.Files, own.Waits = m.Files, m.Waits
	default: // ready, fetch and closed have no fields
	}
	return own
}

// checkText refuses characters that do not print, such as escape sequences,
// line breaks and direction overrides, in the fields a side may print, and
// codes that are not short words.
func checkText(m Message) error {
	if m.Code != "" && !codes.MatchString(string(m.Code)) {
		return fmt.Errorf("the %s message has a code that is not a short word", m.Type)
	}
	texts := []string{m.Host, m.Editor, m.Text}
	for _, f := range m.Files {
		texts = append(texts, f.Path)
	}
	for _, text := range texts {
		if strings.ContainsFunc(text, unprintable) {
			return fmt.Errorf("the %s message has characters that do not print in its text", m.Type)
		}
	}
	return nil
}

func unprintable(r rune) bool {
	return !unicode.IsPrint(r)
}

// Printable replaces every character that does not print with _, so text
// from outside, such as a path or a host name, may go in a message.
func Printable(text string) string {
	return strings.Map(func(r rune) rune {
		if unprintable(r) {
			return '_'
		}
		return r
	}, text)
}

// DisplayPath is a path as a message may carry it, for the other side to
// show: printable, and at most MaxPathSize bytes. A longer path keeps its
// end, where the file's name is, cut at the start of a character.
func DisplayPath(path string) string {
	path = Printable(path)
	if len(path) <= MaxPathSize {
		return path
	}
	cut := len(path) - MaxPathSize
	for !utf8.RuneStart(path[cut]) {
		cut++
	}
	return path[cut:]
}

func checkHandshake(m Message, proof bool) error {
	if m.Version < 1 {
		return fmt.Errorf("the %s message has no version", m.Type)
	}
	if err := need(
		len(m.Challenge) == ChallengeSize,
		m.Type,
		sized(ChallengeSize, "challenge"),
	); err != nil {
		return err
	}
	if proof {
		return need(len(m.Proof) == proofSize, m.Type, sized(proofSize, "proof"))
	}
	return need(
		m.KeyID == "" || isKeyID(m.KeyID),
		m.Type,
		"a key id of 16 hexadecimal digits, if any",
	)
}

func sized(size int, what string) string {
	return fmt.Sprintf("a %d-byte %s", size, what)
}

func checkFiles(m Message) error {
	if len(m.Files) == 0 {
		return fmt.Errorf("the %s message has no files", m.Type)
	}
	if len(m.Files) > MaxFiles {
		return fmt.Errorf("the %s message has more than %d files", m.Type, MaxFiles)
	}
	if m.Line < 0 {
		return fmt.Errorf("the %s message has a negative line", m.Type)
	}
	total := 0
	for _, f := range m.Files {
		if err := checkPath(m.Type, f.Path); err != nil {
			return err
		}
		if len(f.Content) > MaxFileSize {
			return fmt.Errorf("%s is larger than %s", f.Path, SizeText(MaxFileSize))
		}
		total += len(f.Content)
	}
	if total > MaxTotalSize {
		return fmt.Errorf("the files together are larger than %s", SizeText(MaxTotalSize))
	}
	return nil
}

// checkNames checks the open files a busy or stopping message names: a busy
// message names at least one, and neither carries content.
func checkNames(m Message) error {
	if m.Type == TypeBusy && len(m.Files) == 0 {
		return fmt.Errorf("the %s message has no files", m.Type)
	}
	for _, f := range m.Files {
		if err := checkPath(m.Type, f.Path); err != nil {
			return err
		}
		if len(f.Content) > 0 {
			return fmt.Errorf("the %s message has a file with content", m.Type)
		}
	}
	return nil
}

func checkPath(t Type, path string) error {
	if path == "" {
		return fmt.Errorf("the %s message has a file without a path", t)
	}
	// The size, not the path: a path this long is no name to read out. In
	// bytes, not SizeText's KiB, as PATH_MAX is given.
	if len(path) > MaxPathSize {
		return fmt.Errorf("the %s message has %s; a path is at most %d bytes",
			t, sized(len(path), "path"), MaxPathSize)
	}
	return nil
}

func need(ok bool, t Type, what string) error {
	if !ok {
		return fmt.Errorf("the %s message lacks %s", t, what)
	}
	return nil
}

// isHandshake says whether a type belongs to the handshake, which a Conn
// refuses once the handshake is over.
func isHandshake(t Type) bool {
	return t == TypeHello || t == TypeChallenge || t == TypeProof || t == TypeReady
}
