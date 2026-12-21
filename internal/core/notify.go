package core

import (
	"encoding/xml"
	"strings"
)

// NotifyTitle is the title of redit-local's notifications.
const NotifyTitle = "redit-local"

// ToastXML is a Windows toast notification with the title and the text,
// both escaped, kept on screen for the long duration so a screen reader has
// time to say it.
func ToastXML(title, text string) string {
	var b strings.Builder
	b.WriteString(`<toast duration="long"><visual><binding template="ToastGeneric"><text>`)
	_ = xml.EscapeText(&b, []byte(title)) // a strings.Builder never fails
	b.WriteString(`</text><text>`)
	_ = xml.EscapeText(&b, []byte(text))
	b.WriteString(`</text></binding></visual></toast>`)
	return b.String()
}

// OsascriptArgs are osascript's arguments for a macOS notification. The title
// and the text go in as arguments to the script's run handler, never into the
// script itself, so no file name can change what it does.
func OsascriptArgs(title, text string) []string {
	return []string{
		"-e", "on run argv",
		"-e", "display notification (item 2 of argv) with title (item 1 of argv)",
		"-e", "end run",
		title, text,
	}
}

// EscapeMarkup escapes the three characters a Linux notification service
// that reads markup in the body would take as markup.
func EscapeMarkup(text string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(text)
}
