package output

import (
	"errors"
	"testing"
)

func TestSetup(t *testing.T) {
	t.Parallel()
	const issues = "https://github.com/orderofdan/redit/issues."
	tests := []lineTest{
		{
			"no redit built",
			NoReditBuilt(),
			"Problem: this redit-local was built without redit for Linux, so setup " +
				"cannot install it. Build redit-local with go run ./internal/dev dist, then run setup again.",
		},
		{
			"machine not supported",
			MachineNotSupported("web1", "armv7l"),
			"Problem: web1 runs on armv7l, and redit " +
				"is built for x86_64 and aarch64 Linux only. To ask for this processor, open an issue at " + issues,
		},
		{
			"redit not read",
			ReditNotRead(errors.New("bad file")),
			"Problem: redit-local could not read the redit " +
				"built into it: bad file. Build redit-local again with go run ./internal/dev dist, then run setup again.",
		},
		{
			"no ssh",
			NoSSH(),
			"Problem: setup needs the ssh program, and it was not found. Install the OpenSSH client, " +
				"check that ssh works in this terminal, then run setup again.",
		},
		{
			"ssh failed",
			SSHFailed("web1", "Permission denied (publickey)."),
			"Problem: ssh lost or could not make " +
				"the connection to web1: Permission denied (publickey). Check that ssh web1 works in this terminal, " +
				"then run setup again.",
		},
		{
			"ssh failed silently",
			SSHFailed("web1", ""),
			"Problem: ssh lost or could not make the connection to web1. " +
				"Check that ssh web1 works in this terminal, then run setup again.",
		},
		{
			"not Linux",
			ServerNotLinux("web1"),
			"Problem: web1 is not a Linux server, and redit runs on Linux servers " +
				"only. Install redit on a Linux server instead.",
		},
		{
			"missing tools",
			ServerMissingTools("web1", []string{"sha256sum", "base64"}),
			"Problem: web1 lacks " +
				"sha256sum and base64, which setup needs. Install them there, usually with the coreutils package, then " +
				"run setup again.",
		},
		{
			"redit folder a link",
			ReditDirLink("web1"),
			"Problem: ~/.redit on web1 is a link, and setup does not " +
				"follow links there. Make ~/.redit a plain folder of your own, then run setup again.",
		},
		{
			"not installed",
			ServerNotInstalled("web1"),
			"Problem: the key or redit on web1 did not match what setup " +
				"sent. Run setup again, and if it fails the same way, report it at " + issues,
		},
		{
			"answer unreadable",
			ServerAnswerUnreadable("web1"),
			"Problem: web1's answer to setup could not be read. " +
				"Check that ssh web1 'uname -s; id -u; sha256sum /dev/null' works, then run setup again.",
		},
		{
			"probe failed",
			ServerProbeFailed("web1", "sh: 1: stat: not found."),
			"Problem: setup could not look at " +
				"web1: sh: 1: stat: not found. Fix what it says, then run setup again.",
		},
		{
			"script failed",
			ServerScriptFailed("web1", "sh: base64: not found"),
			"Problem: setup's changes failed on " +
				"web1: sh: base64: not found. Every file setup changes there is either unchanged or fully replaced. Fix " +
				"what it says, then run setup again.",
		},
		{
			"file unreadable",
			ServerFileUnreadable("web1", "~/.local/bin/redit"),
			"Problem: setup cannot read " +
				"~/.local/bin/redit on web1, or it is not a file. Make it a file of your own, or remove it, then run setup " +
				"again.",
		},
		{
			"changed",
			ServerChanged("web1"),
			"Problem: the key or redit on web1 changed while setup was running, so " +
				"setup did not replace it. Run setup again, so it can look and ask again.",
		},
		{
			"cancelled",
			SetupCancelled("web1"),
			"Cancelled: setup for web1 stopped. Each file it was changing there " +
				"is either unchanged or fully replaced.",
		},
		{
			"failed",
			SetupFailed("web1", errors.New("is not a computer name setup gives")),
			"Problem: setup for web1 " +
				"failed: is not a computer name setup gives. Run setup again, and if it fails the same way, report it at " +
				issues,
		},
	}
	checkLines(t, tests)
}
