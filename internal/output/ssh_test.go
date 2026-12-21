package output

import (
	"errors"
	"testing"
)

func TestSSHLines(t *testing.T) {
	t.Parallel()
	checkLines(t, []lineTest{
		{
			"usage",
			SSHUsage(),
			"Problem: redit-local ssh needs a server. Run redit-local ssh HOST, with any ssh options before HOST " +
				"and a command after it, as for ssh.",
		},
		{
			"own tag",
			SSHOwnTag(),
			"Problem: redit-local ssh sets ssh's -P itself, to skip setup's usual forward. Leave -P out.",
		},
		{
			"too old",
			SSHTooOld(),
			"Problem: redit-local ssh needs OpenSSH 9.4 or later for every ssh on this computer, as setup does, " +
				"and one is older or did not say its version. Update ssh, or connect with ssh HOST as before.",
		},
		{
			"not connecting",
			SSHNotConnecting(),
			"Problem: redit-local ssh only connects, and -G, -O, -Q and -V make ssh do something else. Run ssh " +
				"itself for those.",
		},
		{
			"not set up",
			SSHNotSetUp("web1"),
			"Problem: your SSH config has no lines of redit-local setup for web1, so redit-local ssh does not " +
				"know where redit's socket goes there. Run redit-local setup web1 first.",
		},
		{
			"old lines",
			SSHOldLines("web1"),
			"Problem: setup's lines for web1 in your SSH config are of the older kind, which redit-local ssh " +
				"cannot skip. Run redit-local setup web1 again to update them.",
		},
		{
			"not started",
			SSHNotStarted(errors.New("executable file not found in $PATH")),
			"Problem: redit-local could not start ssh: executable file not found in $PATH. Check that ssh runs " +
				"in this terminal.",
		},
	})
}
