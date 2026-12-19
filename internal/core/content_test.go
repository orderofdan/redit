package core

import (
	"bytes"
	"errors"
	"testing"

	"github.com/orderofdan/redit/internal/proto"
)

func TestDecide(t *testing.T) {
	t.Parallel()
	bomText := "\xEF\xBB\xBF"
	tests := []struct {
		name, original, edited string
		changed                bool
		content                string
		repairs                Repairs
	}{
		{name: "identical", original: "a\nb\n", edited: "a\nb\n"},
		{name: "only CRLF added", original: "a\nb\n", edited: "a\r\nb\r\n"},
		{name: "only a BOM added", original: "a\n", edited: bomText + "a\n"},
		{name: "BOM and CRLF added", original: "a\nb\n", edited: bomText + "a\r\nb\r\n"},
		{
			name: "changed with CRLF", original: "a\n", edited: "a\r\nb\r\n",
			changed: true, content: "a\nb\n", repairs: Repairs{LineEndings: true},
		},
		{
			name: "changed with a BOM", original: "a\n", edited: bomText + "b\n",
			changed: true, content: "b\n", repairs: Repairs{ByteOrderMark: true},
		},
		{
			name: "original had CRLF", original: "a\r\n", edited: "a\r\nb\r\n",
			changed: true, content: "a\r\nb\r\n",
		},
		{
			name: "original had a lone CR", original: "a\rb\n", edited: "a\r\nc\r\n",
			changed: true, content: "a\r\nc\r\n",
		},
		{
			name: "original had a BOM", original: bomText + "a\n", edited: bomText + "b\n",
			changed: true, content: bomText + "b\n",
		},
		{
			name: "BOM removed by the user", original: bomText + "a\n", edited: "a\n",
			changed: true, content: "a\n",
		},
		{
			name: "final newline removed", original: "a\n", edited: "a",
			changed: true, content: "a",
		},
		{name: "empty and empty", original: "", edited: ""},
		{name: "emptied", original: "a\n", edited: "", changed: true, content: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := Decide([]byte(tt.original), []byte(tt.edited))
			if err != nil {
				t.Fatal(err)
			}
			if got.Changed != tt.changed || string(got.Content) != tt.content ||
				got.Repairs != tt.repairs {
				t.Errorf("Decide = %+v (%q), want changed %v, %q, %+v",
					got, got.Content, tt.changed, tt.content, tt.repairs)
			}
		})
	}
}

// An edited copy saved as UTF-16, or grown past the limit, is refused, so it is
// never written to the server.
func TestDecideRefusesWhatIsNotText(t *testing.T) {
	t.Parallel()
	utf16 := []byte{0xFF, 0xFE, 'a', 0, '\n', 0}
	if _, err := Decide([]byte("a\n"), utf16); !errors.Is(err, ErrBinary) {
		t.Errorf("UTF-16: error %v, want ErrBinary", err)
	}
	huge := bytes.Repeat([]byte("a"), proto.MaxFileSize+1)
	if _, err := Decide([]byte("a\n"), huge); !errors.Is(err, ErrTooLarge) {
		t.Errorf("too large: error %v, want ErrTooLarge", err)
	}
}

func TestEditable(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		content []byte
		want    error
		text    string
	}{
		{"text", []byte("a\n"), nil, ""},
		{"empty", nil, nil, ""},
		{
			"largest",
			make([]byte, proto.MaxFileSize),
			ErrBinary,
			"it has a NUL byte, so it is not a text file",
		},
		{"largest text", bytes.Repeat([]byte("a"), proto.MaxFileSize), nil, ""},
		{
			"too large",
			bytes.Repeat([]byte("a"), proto.MaxFileSize+1),
			ErrTooLarge,
			"it is larger than 8 MiB",
		},
		{"NUL byte", []byte("a\x00b"), ErrBinary, "it has a NUL byte, so it is not a text file"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := Editable(tt.content)
			if !errors.Is(err, tt.want) {
				t.Fatalf("Editable = %v, want %v", err, tt.want)
			}
			if err != nil && err.Error() != tt.text {
				t.Errorf("reason %q, want %q", err, tt.text)
			}
		})
	}
}

// FuzzDecide checks the repair's promises on any input: an unchanged decision
// writes nothing, a change differs from the original, and the repair only ever
// removes bytes from the edited copy, never adds them.
func FuzzDecide(f *testing.F) {
	f.Add([]byte("a\n"), []byte("a\r\n"))
	f.Add([]byte("a\r\n"), []byte("\xEF\xBB\xBFb\r\n"))
	f.Add([]byte(""), []byte("\xEF\xBB\xBF"))
	f.Add([]byte("x\ry"), []byte("x\r\ny\n"))
	f.Fuzz(func(t *testing.T, original, edited []byte) {
		d, err := Decide(original, edited)
		if err != nil {
			if Editable(edited) == nil {
				t.Fatalf("an editable copy was refused: %v", err)
			}
			return
		}
		if !d.Changed {
			if d.Content != nil || d.Repairs != (Repairs{}) {
				t.Fatalf("an unchanged decision carries %q and %+v", d.Content, d.Repairs)
			}
			return
		}
		if bytes.Equal(d.Content, original) {
			t.Fatal("a change equals the original")
		}
		if len(d.Content) > len(edited) {
			t.Fatal("the repair added to the edited copy")
		}
		if d.Repairs.LineEndings && bytes.IndexByte(original, '\r') >= 0 {
			t.Fatal("line endings were repaired although the original had a carriage return")
		}
		if d.Repairs.ByteOrderMark && bytes.HasPrefix(original, bom) {
			t.Fatal("a byte-order mark was removed although the original had one")
		}
	})
}
