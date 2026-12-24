package proto

import (
	"bytes"
	"errors"
	"io"
	"runtime"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// validMessages has one valid message of each type; the fuzz targets use them
// as seeds too.
func validMessages() []Message {
	challenge := make([]byte, ChallengeSize)
	p := make([]byte, proofSize)
	files := []File{{Path: "/etc/hosts", Content: []byte("127.0.0.1 localhost\n")}}
	return []Message{
		{Type: TypeHello, Version: Version, Challenge: challenge},
		{Type: TypeHello, Version: Version, Challenge: challenge, KeyID: "0123456789abcdef"},
		{Type: TypeChallenge, Version: Version, Challenge: challenge, Proof: p},
		{Type: TypeProof, Proof: p},
		{Type: TypeReady},
		{Type: TypeError, Code: "busy", Text: "no"},
		{Type: TypeOpen, Host: "web1", Line: 3, Files: files},
		{Type: TypeOpened, Editor: "Notepad++", Waits: true},
		{Type: TypeFetch},
		{Type: TypeContent, Files: files},
		{Type: TypeDone, Outcome: OutcomeSaved},
		{Type: TypeClosed},
		{Type: TypeStop, Proof: make([]byte, StopSecretSize)},
		{Type: TypeBusy, Files: []File{{Path: "hosts from web1"}}},
		{Type: TypeStopping, Files: []File{{Path: "hosts from web1"}}, Waits: true},
	}
}

func TestValidMessagesRoundTrip(t *testing.T) {
	t.Parallel()
	for _, m := range validMessages() {
		body := mustEncode(t, m)
		got, err := decode(body)
		if err != nil {
			t.Errorf("%s: %v", m.Type, err)
			continue
		}
		if again := mustEncode(t, got); !bytes.Equal(again, body) {
			t.Errorf("%s changed in a round trip:\n%s\n%s", m.Type, body, again)
		}
	}
}

// An open with MaxFiles files passes; one more is refused in
// TestBadMessagesAreRefused.
func TestMostFiles(t *testing.T) {
	t.Parallel()
	m := Message{Type: TypeOpen, Host: "web1", Files: make([]File, MaxFiles)}
	for i := range m.Files {
		m.Files[i] = File{Path: "/etc/a"}
	}
	if _, err := decode(mustEncode(t, m)); err != nil {
		t.Errorf("%d files were refused: %v", MaxFiles, err)
	}
}

// A path as long as Linux's PATH_MAX passes; one byte more is refused in
// TestBadMessagesAreRefused.
func TestLongestPath(t *testing.T) {
	t.Parallel()
	path := "/" + strings.Repeat("a", MaxPathSize-1)
	m := Message{Type: TypeOpen, Host: "web1", Files: []File{{Path: path}}}
	if _, err := decode(mustEncode(t, m)); err != nil {
		t.Errorf("a %d-byte path was refused: %v", len(path), err)
	}
}

// Printable keeps what prints and replaces control characters with _; bytes
// that are not UTF-8 become U+FFFD, which prints.
func TestPrintable(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"/etc/hosts":      "/etc/hosts",
		"a\nb\x1b[2J":     "a_b_[2J",
		"caf\xe9":         "caf\ufffd",
		"\u202eevil":      "_evil",
		"/srv/ünïcode/日本": "/srv/ünïcode/日本",
	} {
		if got := Printable(in); got != want {
			t.Errorf("Printable(%q) = %q, want %q", in, got, want)
		}
	}
}

// DisplayPath keeps a path that fits, and of a longer one, such as a deep
// working folder or one whose invalid bytes grew to three each, keeps the
// last MaxPathSize bytes, starting at a character, so the name survives and
// the message passes its checks.
func TestDisplayPath(t *testing.T) {
	t.Parallel()
	deep := strings.Repeat("/folder", 1000) + "/nginx.conf"
	tests := []struct {
		name, path string
	}{
		{"short", "/etc/hosts"},
		{"exactly the limit", "/" + strings.Repeat("a", MaxPathSize-1)},
		{"a deep folder", deep},
		{"invalid bytes", "/" + strings.Repeat("\xff", 1400) + "/nginx.conf"},
		{"a cut inside a character", "/" + strings.Repeat("日", 2000) + "/nginx.conf"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := DisplayPath(tt.path)
			printable := Printable(tt.path)
			if len(got) > MaxPathSize || !utf8.ValidString(got) ||
				!strings.HasSuffix(printable, got) {
				t.Fatalf("DisplayPath gave %d bytes, valid UTF-8 %v, an end of the path %v",
					len(got), utf8.ValidString(got), strings.HasSuffix(printable, got))
			}
			if len(printable) <= MaxPathSize && got != printable {
				t.Errorf("a path that fits was changed to %q", got)
			}
			if len(printable) > MaxPathSize && len(got) < MaxPathSize-utf8.UTFMax {
				t.Errorf("kept only %d bytes of a long path", len(got))
			}
			m := Message{Type: TypeOpen, Host: "web1", Files: []File{{Path: got}}}
			if _, err := decode(mustEncode(t, m)); err != nil {
				t.Errorf("the message was refused: %v", err)
			}
		})
	}
}

// Malformed JSON, unknown fields and messages that lack what their type needs
// are refused with ErrBadMessage, never a panic.
func TestBadMessagesAreRefused(t *testing.T) {
	t.Parallel()
	big := strings.Repeat("A", (MaxFileSize/3+1)*4) // base64 of more than MaxFileSize bytes
	// want is the part of the reason that is redit's own; it is empty where the
	// reason comes from the JSON library, whose wording varies on purpose.
	tests := []struct{ name, body, want string }{
		{"not JSON", `hello`, ""},
		{"not an object", `[1]`, ""},
		{"unknown field", `{"type":"ready","extra":1}`, ""},
		{"duplicate field", `{"type":"ready","type":"fetch"}`, ""},
		{"invalid UTF-8", "{\"type\":\"error\",\"code\":\"\xff\"}", ""},
		{"unknown type", `{"type":"save"}`, "its type is unknown"},
		{"no type", `{}`, "its type is unknown"},
		{"hello without version", `{"type":"hello"}`, "the hello message has no version"},
		{
			"a key id that is not one",
			`{"type":"hello","version":1,"challenge":"` + strings.Repeat(
				"A",
				43,
			) + `=","key":"ABCDEF0123456789"}`,
			"a key id of 16 hexadecimal digits",
		},
		{
			"a key id on another type",
			`{"type":"ready","key":"0123456789abcdef"}`,
			"fields of another type",
		},
		{
			"short challenge",
			`{"type":"hello","version":1,"challenge":"AAAA"}`,
			"lacks a 32-byte challenge",
		},
		{"challenge without proof", `{"type":"challenge","version":1,"challenge":"` +
			strings.Repeat("A", 43) + `="}`, "the challenge message lacks a 32-byte proof"},
		{"proof too short", `{"type":"proof","proof":"AAAA"}`, "lacks a 32-byte proof"},
		{"error without code", `{"type":"error"}`, "the error message lacks a code"},
		{"open without files", `{"type":"open"}`, "the open message has no files"},
		{
			"open with too many files",
			`{"type":"open","files":[` + strings.Repeat(`{"path":"a","content":""},`, MaxFiles) +
				`{"path":"a","content":""}]}`,
			"the open message has more than 20 files",
		},
		{
			"negative line",
			`{"type":"open","line":-1,"files":[{"path":"a","content":""}]}`,
			"negative line",
		},
		{
			"file without path",
			`{"type":"content","files":[{"path":"","content":""}]}`,
			"a file without a path",
		},
		{
			"path too long",
			`{"type":"open","files":[{"path":"/` + strings.Repeat(
				"a",
				MaxPathSize,
			) + `","content":""}]}`,
			"the open message has a 4097-byte path; a path is at most 4096 bytes",
		},
		{
			"file too large",
			`{"type":"open","files":[{"path":"a","content":"` + big + `"}]}`,
			"a is larger than",
		},
		{
			"content not base64",
			`{"type":"open","files":[{"path":"a","content":"!"}]}`,
			"",
		},
		{"opened without editor", `{"type":"opened"}`, "lacks the editor's name"},
		{
			"escape in text",
			`{"type":"error","code":"busy","text":"\u001b[2J"}`,
			"characters that do not print",
		},
		{
			"line break in a path",
			`{"type":"open","files":[{"path":"a\nb","content":""}]}`,
			"characters that do not print",
		},
		{
			"C1 control in editor",
			`{"type":"opened","editor":"a\u009bb"}`,
			"characters that do not print",
		},
		{
			"direction override in host",
			`{"type":"open","host":"a\u202eb","files":[{"path":"a","content":""}]}`,
			"characters that do not print",
		},
		{
			"line separator in text",
			`{"type":"error","code":"busy","text":"a\u2028b"}`,
			"characters that do not print",
		},
		{"hello with files", `{"type":"hello","version":1,"challenge":"` + strings.Repeat("A", 43) +
			`=","files":[{"path":"a","content":"eA=="}]}`, "the hello message has fields of another type"},
		{
			"ready with text",
			`{"type":"ready","text":"hi"}`,
			"the ready message has fields of another type",
		},
		{
			"closed with an editor",
			`{"type":"closed","editor":"Notepad++"}`,
			"the closed message has fields of another type",
		},
		{
			"code not a word",
			`{"type":"error","code":"Wrong Key!"}`,
			"a code that is not a short word",
		},
		{"version error without version", `{"type":"error","code":"version"}`, "names no version"},
		{"unknown outcome", `{"type":"done","outcome":"maybe"}`, "lacks a known outcome"},
		{"stop without secret", `{"type":"stop"}`, "the stop message lacks a 32-byte secret"},
		{
			"stop with a short secret",
			`{"type":"stop","proof":"AAAA"}`,
			"the stop message lacks a 32-byte secret",
		},
		{"busy without files", `{"type":"busy"}`, "the busy message has no files"},
		{
			"busy with content",
			`{"type":"busy","files":[{"path":"a","content":"eA=="}]}`,
			"the busy message has a file with content",
		},
		{
			"stopping with a file without a path",
			`{"type":"stopping","files":[{"path":"","content":""}]}`,
			"the stopping message has a file without a path",
		},
		{
			"stopping with an editor",
			`{"type":"stopping","editor":"Notepad"}`,
			"the stopping message has fields of another type",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := decode([]byte(tt.body))
			if err == nil {
				t.Fatal("decode accepted it")
			}
			if !errors.Is(err, ErrBadMessage) || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %v, want ErrBadMessage mentioning %q", err, tt.want)
			}
			if !strings.HasPrefix(
				err.Error(),
				"a message from the other side could not be read: ",
			) {
				t.Errorf("error %q does not start with the plain reason", err)
			}
		})
	}
}

// encode refuses what decode would refuse, so a side never sends a message the
// other must reject, and says the fault is this side's.
func TestEncodeChecksTheMessage(t *testing.T) {
	t.Parallel()
	big := make([]byte, MaxFileSize)
	tests := []struct {
		name string
		m    Message
		want string
	}{
		{"no files", Message{Type: TypeOpen}, "the open message has no files"},
		{
			"file too large",
			Message{Type: TypeOpen, Files: []File{{Path: "a", Content: append(big, 0)}}},
			"a is larger than 8 MiB",
		},
		{
			"files too large together",
			Message{Type: TypeOpen, Files: slices.Repeat([]File{{Path: "a", Content: big}}, 6)},
			"the files together are larger than 40 MiB",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := encode(tt.m)
			want := "this side built a message that cannot be sent: " + tt.want
			if err == nil || err.Error() != want || errors.Is(err, ErrBadMessage) {
				t.Errorf("error %v, want %q", err, want)
			}
		})
	}
	five := Message{Type: TypeContent, Files: slices.Repeat([]File{{Path: "a", Content: big}}, 5)}
	if err := check(five); err != nil {
		t.Errorf("five files of the largest size were refused: %v", err)
	}
}

func TestFrames(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		input []byte
		want  string
	}{
		{"empty frame", []byte{0, 0, 0, 0}, "a message is empty"},
		{
			"too large",
			[]byte{0, 0, 16, 1},
			"a message is larger than the limit of 4 KiB",
		},
		{"short header", []byte{0, 0}, "the other side closed the connection"},
		{"short body", []byte{0, 0, 0, 5, 'a'}, "the other side closed the connection"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := readFrame(bytes.NewReader(tt.input), maxHandshakeFrame)
			if err == nil || err.Error() != tt.want {
				t.Errorf("error %v, want %q", err, tt.want)
			}
		})
	}
	var out bytes.Buffer
	if err := writeFrame(&out, []byte("{}"), 1); err == nil {
		t.Error("writeFrame wrote a frame over the limit")
	}
	if err := writeFrame(&out, nil, 1); err == nil || out.Len() > 0 {
		t.Errorf("writeFrame of nothing: error %v, wrote %d bytes", err, out.Len())
	}
}

func TestSizeText(t *testing.T) {
	t.Parallel()
	for n, want := range map[int64]string{MaxFrame: "64 MiB", 4096: "4 KiB", 4097: "4097 bytes", 0: "0 bytes"} {
		if got := SizeText(n); got != want {
			t.Errorf("SizeText(%d) = %q, want %q", n, got, want)
		}
	}
}

// A large length followed by little holds little: the body grows as it
// arrives (RD-64). Not parallel, so the memory counted is this read's: the
// parallel tests run after the others.
func TestFrameGrowsAsItArrives(
	t *testing.T,
) { //nolint:paralleltest // counts the process's memory, as above.
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	_, err := readFrame(
		io.MultiReader(bytes.NewReader([]byte{4, 0, 0, 0}), strings.NewReader("{}")),
		MaxFrame,
	)
	runtime.ReadMemStats(&after)
	if !errors.Is(err, ErrClosed) {
		t.Errorf("a frame cut short: %v, want ErrClosed", err)
	}
	if grew := after.TotalAlloc - before.TotalAlloc; grew > 1<<20 {
		t.Errorf("a frame that said 64 MiB and sent 2 bytes took %d bytes", grew)
	}
}

// SizeAbout says a size rounded as it is heard, never "1024 KiB".
func TestSizeAbout(t *testing.T) {
	t.Parallel()
	for n, want := range map[int64]string{
		0: "0 bytes", 1023: "1023 bytes", 1024: "about 1 KiB", 1536: "about 2 KiB",
		1<<20 - 1: "about 1 MiB", 5<<20 + 300<<10: "about 5 MiB",
	} {
		if got := SizeAbout(n); got != want {
			t.Errorf("SizeAbout(%d) = %q, want %q", n, got, want)
		}
	}
}
