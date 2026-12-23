package core

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

// The drop-in sets StreamLocalBindUnlink for the one user, in a Match block
// that Match all closes.
func TestUnlinkDropInText(t *testing.T) {
	t.Parallel()
	want := "# Added by redit-local setup: replace a socket file an earlier connection left, for dan.\n" +
		"Match User dan\n    StreamLocalBindUnlink yes\nMatch all\n"
	if got := UnlinkDropInText("dan"); got != want {
		t.Errorf("%q, want %q", got, want)
	}
}

// Only a plain user name goes into a root configuration file: none that sshd
// reads as a pattern or a list.
func TestUnlinkUserOK(t *testing.T) {
	t.Parallel()
	for user, ok := range map[string]bool{
		"dan": true, "d.an-1_x": true, "_svc": true, "": false, "*": false, "dan,root": false, "!root": false,
		"da?n": false, "dan root": false, "1dan": false, strings.Repeat("a", 33): false,
	} {
		if UnlinkUserOK(user) != ok {
			t.Errorf("%q: %v, want %v", user, !ok, ok)
		}
	}
}

// A line may be the script's while it is a start of the mark, or the mark
// and more.
func TestUnlinkMarked(t *testing.T) {
	t.Parallel()
	for start, marked := range map[string]bool{
		"": true, "r": true, "redit-un": true, "redit-unlink: ": true, "redit-unlink: done": true,
		"red ": false, "[sudo]": false, "x": false,
	} {
		if UnlinkMarked([]byte(start)) != marked {
			t.Errorf("%q: %v, want %v", start, !marked, marked)
		}
	}
}

// The script's lines are read among sudo's and the terminal's own, with the
// carriage returns a terminal adds.
func TestUnlinkWord(t *testing.T) {
	t.Parallel()
	tests := []struct{ line, word, rest string }{
		{"redit-unlink: reloaded 0123abcd\r\n", UnlinkReloaded, "0123abcd"},
		{"redit-unlink: done", UnlinkDone, ""},
		{"[sudo] password for dan: ", "", ""},
		{"", "", ""},
	}
	for _, tt := range tests {
		if word, rest := UnlinkWord(tt.line); word != tt.word || rest != tt.rest {
			t.Errorf("%q: %q %q, want %q %q", tt.line, word, rest, tt.word, tt.rest)
		}
	}
}

// Every value in the script is quoted and no placeholder is left; a user
// name or nonce it could not use is refused.
func TestUnlinkScriptFilled(t *testing.T) {
	t.Parallel()
	script, err := UnlinkScript(
		UnlinkStepFor("dan", "0123456789abcdef", "/home/dan/.redit/unlink-ok", 30),
	)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(script, "@") {
		t.Errorf("a placeholder is left:\n%s", script)
	}
	for _, want := range []string{"u=dan;", "f=/etc/ssh/sshd_config.d/90-redit-dan.conf;", "--on-active=150 ", "-lt 30 ]"} {
		if !strings.Contains(script, want) {
			t.Errorf("no %q in the script", want)
		}
	}
	for _, step := range []UnlinkStep{
		UnlinkStepFor("*", "0123456789abcdef", "/ok", 30), UnlinkStepFor("dan", "x; rm -rf /", "/ok", 30),
	} {
		if _, err := UnlinkScript(step); !errors.Is(err, ErrUnlinkStep) {
			t.Errorf("%q %q: %v", step.User, step.Nonce, err)
		}
	}
}

// The command carries the script as one word of base64, with no line break
// a csh login shell would refuse.
func TestUnlinkCommand(t *testing.T) {
	t.Parallel()
	command := UnlinkCommand("echo 'a'\necho b\n")
	encoded, ok := strings.CutPrefix(command, `sudo sh -c 'eval "$(echo `)
	encoded, ok2 := strings.CutSuffix(encoded, ` | base64 -d)"'`)
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if !ok || !ok2 || err != nil || string(decoded) != "echo 'a'\necho b\n" ||
		strings.Contains(command, "\n") {
		t.Errorf("%q", command)
	}
}
