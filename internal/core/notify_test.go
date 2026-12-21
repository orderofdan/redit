package core

import (
	"encoding/xml"
	"slices"
	"testing"
)

// The toast's text is escaped, so a file name cannot add to the XML.
func TestToastXML(t *testing.T) {
	t.Parallel()
	got := ToastXML("redit-local", `Problem: <a&b>.conf "x".`)
	want := `<toast duration="long"><visual><binding template="ToastGeneric"><text>redit-local</text>` +
		`<text>Problem: &lt;a&amp;b&gt;.conf &#34;x&#34;.</text></binding></visual></toast>`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	var parsed struct {
		Texts []string `xml:"visual>binding>text"`
	}
	if err := xml.Unmarshal([]byte(got), &parsed); err != nil ||
		!slices.Equal(parsed.Texts, []string{"redit-local", `Problem: <a&b>.conf "x".`}) {
		t.Errorf("read back %q, %v", parsed.Texts, err)
	}
}

// The text is an argument, after the script, never part of it.
func TestOsascriptArgs(t *testing.T) {
	t.Parallel()
	text := `Saved: a"; do shell script "x.`
	got := OsascriptArgs("redit-local", text)
	if len(got) != 8 || got[6] != "redit-local" || got[7] != text ||
		slices.Contains(got[:6], text) {
		t.Errorf("got %q", got)
	}
}

// Markup in a file name is shown as it is.
func TestEscapeMarkup(t *testing.T) {
	t.Parallel()
	if got := EscapeMarkup(`Saved <b>&a.conf "x".`); got != `Saved &lt;b&gt;&amp;a.conf "x".` {
		t.Errorf("got %q", got)
	}
}
