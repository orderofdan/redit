package output

import (
	"strings"
	"testing"

	"github.com/orderofdan/redit/internal/core"
)

// The lines on letting sshd replace a socket file an earlier connection left.
func TestUnlinkLines(t *testing.T) {
	t.Parallel()
	lines := "Match User dan, then StreamLocalBindUnlink yes, then Match all"
	file := "/etc/ssh/sshd_config.d/90-redit-dan.conf"
	byHand := "To make it by hand, as root on web1, put these lines in " + file + ": " + lines +
		"; then run sshd -t, and if it says nothing, reload sshd."
	letting := "Skipped: letting sshd on web1 replace a socket file an earlier connection left"
	result := func(word string) string { return UnlinkResult("web1", "dan", word, 60) }
	checkLines(t, []lineTest{
		{
			"question",
			UnlinkQuestion("web1", "dan"),
			"Change: let sshd on web1 replace a socket file an earlier " +
				"connection left, so a plain ssh connection always gets its forward to redit-local, for dan only, by " +
				"adding these lines to " + file + " as root through sudo: " + lines + ". sudo may ask for your " +
				"password on web1; setup checks the change with sshd, reloads sshd, and takes it out again unless a " +
				"new login then works, which it can check only where you log in without being asked anything, as with " +
				"a key in your SSH agent.",
		},
		{
			"no sudo",
			UnlinkNoSudo("web1", "dan"),
			letting + ", which needs root, since web1 has no sudo. " + byHand,
		},
		{
			"user name",
			UnlinkUserNotOK("web1"),
			letting + ", since your user name there is not one setup writes " +
				"into sshd's configuration. Connect with redit-local ssh web1, which needs no change.",
		},
		{
			"checking",
			UnlinkChecking("web1", 60),
			"Checking: a new login to web1, for up to 60 seconds.",
		},
		{
			"macOS",
			UnlinkNotLinux("web1", "dan", "Darwin"),
			letting + ", which setup does only on Linux servers. To make it by hand, as root on web1, put these lines " +
				"in " + file + ": " + lines + "; then run sshd -t, and if it says nothing, the next connection uses it.",
		},
		{
			"FreeBSD",
			UnlinkNotLinux("web1", "dan", "FreeBSD"),
			letting + ", which setup does only on Linux servers. To make it by hand, as root on web1, put these lines " +
				"in /etc/ssh/sshd_config, at its end: " + lines + "; then run sshd -t, and if it says nothing, run " +
				"service sshd reload.",
		},
		{
			"doctor, not there, not Linux",
			DoctorUnlink("web1", "dan", core.UnlinkNo, false),
			"Default: setup's change that lets sshd on web1 replace a socket file an earlier connection left is not " +
				"there for dan, so a plain ssh connection can lose its forward; redit-local setup web1 says how to add " +
				"it, and redit-local ssh web1 avoids the problem.",
		},
		{
			"already", result(core.UnlinkAlready),
			"Unchanged: sshd on web1 already replaces a socket file an earlier connection left.",
		},
		{
			"done",
			result(core.UnlinkDone),
			"Done: sshd on web1 now replaces a socket file an earlier connection " +
				"left, for dan, through " + file + ".",
		},
		{
			"overridden",
			result(core.UnlinkOverridden),
			"Problem: sshd on web1 did not take the change: a file is " +
				"already at " + file + ", or another setting decides it, so setup kept nothing. Ask the server's " +
				"administrator, or connect with redit-local ssh web1, which needs no change.",
		},
		{"no folder", result(core.UnlinkNoDir), letting + ", since sshd there does not read " +
			"/etc/ssh/sshd_config.d. To make it by hand, as root on web1, put these lines in /etc/ssh/sshd_config, " +
			"at its end: " + lines + "; then run sshd -t, and if it says nothing, reload sshd."},
		{
			"no systemd",
			result(core.UnlinkNoSystemd),
			letting + ", since setup makes that change only where " +
				"systemd runs sshd and it finds sshd and runuser, so that it can undo it by itself if logins stop " +
				"working. " + byHand,
		},
		{
			"invalid",
			result(core.UnlinkInvalid),
			"Problem: sshd -t on web1 refused its configuration with the " +
				"change, so setup took it out again. Run sudo sshd -t there to see what it refuses.",
		},
		{
			"undone",
			result(core.UnlinkUndone),
			"Problem: no new login to web1 worked within 60 seconds after sshd " +
				"was reloaded, so setup took the change out again and reloaded sshd. The check's new login asks " +
				"nothing, so where you log in with a password or a key's passphrase it cannot work, and redit-local " +
				"ssh web1 is the way; otherwise check that you can still log in, then run setup again.",
		},
		{
			"failed",
			result(core.UnlinkFailed),
			"Problem: setup could not finish the change on web1, and took it " +
				"out again. Run setup again. " + byHand,
		},
		{
			"lost",
			UnlinkLost("web1"),
			"Problem: the connection to web1 ended before the change finished. " +
				"Whatever it did there is taken out again by itself, at once or within a few minutes; redit-local " +
				"doctor web1 says whether it is there, and setup again retries it.",
		},
		{
			"not run",
			UnlinkNotRun("web1"),
			"Problem: sudo on web1 did not run the change, so nothing changed. If " +
				"you may use sudo there, run setup again and type your password when sudo asks; otherwise connect " +
				"with redit-local ssh web1, which needs no change.",
		},
		{
			"doctor, there",
			DoctorUnlink("web1", "dan", core.UnlinkYes, true),
			"OK: setup's change that lets sshd on web1 replace a socket file an earlier connection left is there for dan.",
		},
		{
			"doctor, not there",
			DoctorUnlink("web1", "dan", core.UnlinkNo, true),
			"Default: setup's change that lets sshd on web1 replace a socket file an earlier connection left is not " +
				"there for dan, so a plain ssh connection can lose its forward; redit-local setup web1 offers it, and " +
				"redit-local ssh web1 avoids the problem.",
		},
		{
			"doctor, unseen",
			DoctorUnlink("web1", "dan", core.UnlinkUnknown, true),
			"Default: whether sshd on web1 replaces a " +
				"socket file an earlier connection left cannot be seen without root there; redit-local setup web1 " +
				"offers to check and change it.",
		},
	})
}

// A line for a raw terminal ends with a carriage return and a line break, and
// shows any control character in it.
func TestSayRaw(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	if err := SayRaw(
		&out,
		"Checking: a\x1bb.",
	); err != nil ||
		out.String() != "Checking: a_b.\r\n" {
		t.Errorf("%q, %v", out.String(), err)
	}
}
