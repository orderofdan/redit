package core

import (
	"strings"
	"testing"
)

// The drop-in sets StreamLocalBindUnlink for the one user, in a Match block.
func TestUnlinkDropInText(t *testing.T) {
	t.Parallel()
	want := "# Added by redit-local setup: replace a socket file an earlier connection left, for bob.\n" +
		"Match User bob\n    StreamLocalBindUnlink yes\n"
	if got := UnlinkDropInText("bob"); got != want {
		t.Errorf("%q, want %q", got, want)
	}
}

// The script's lines are read among sudo's and the terminal's own, with the
// carriage returns a terminal adds.
func TestUnlinkWord(t *testing.T) {
	t.Parallel()
	tests := []struct{ line, word, rest string }{
		{"redit-unlink: reloaded 0123abcd\r\n", UnlinkReloaded, "0123abcd"},
		{"redit-unlink: done", UnlinkDone, ""},
		{"[sudo] password for bob: ", "", ""},
		{"", "", ""},
	}
	for _, tt := range tests {
		if word, rest := UnlinkWord(tt.line); word != tt.word || rest != tt.rest {
			t.Errorf("%q: %q %q, want %q %q", tt.line, word, rest, tt.word, tt.rest)
		}
	}
}

// Every value in the script is quoted, and no placeholder is left.
func TestUnlinkScriptFilled(t *testing.T) {
	t.Parallel()
	script := UnlinkScript(UnlinkStep{
		User: "bob", Nonce: "ab12", OKFile: "/home/bob/.redit/unlink-ok", Wait: 30,
		DropIn: UnlinkDropIn, Sshd: "/usr/sbin/sshd", Systemd: "/run/systemd/system",
	})
	if strings.Contains(script, "@") {
		t.Errorf("a placeholder is left:\n%s", script)
	}
	for _, want := range []string{"u=bob;", "f=/etc/ssh/sshd_config.d/90-redit.conf;", "--on-active=90 ", "-lt 30 ]"} {
		if !strings.Contains(script, want) {
			t.Errorf("no %q in the script", want)
		}
	}
}
