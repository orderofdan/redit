package output

import (
	"errors"
	"testing"

	"github.com/orderofdan/redit/internal/core"
)

func TestSetup(t *testing.T) {
	t.Parallel()
	const issues = "https://github.com/orderofdan/redit/issues."
	tests := []lineTest{
		{
			"no redit built",
			NoReditBuilt(),
			"Problem: this redit-local was built without redit for the servers, so setup cannot install it. Build " +
				"redit-local with go run ./internal/dev dist, then run setup again.",
		},
		{
			"machine not supported",
			MachineNotSupported("web1", "armv7l"),
			"Problem: web1 runs on armv7l, and redit is built for x86_64 and arm64 processors only. To ask for " +
				"this processor, open an issue at " + issues,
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
			"a system redit does not run on",
			ServerNotSupported("web1", "OpenBSD"),
			"Problem: web1 runs OpenBSD, and Redit runs on Linux, macOS and FreeBSD servers only. Use Redit on " +
				"one of those instead.",
		},
		{
			"missing tools",
			ServerMissingTools("web1", []string{"sha256sum", "base64"}),
			"Problem: web1 lacks " +
				"sha256sum and base64, which setup needs. Install them there with the server's package manager, then " +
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
			"Problem: a file setup wrote on web1 did not match what setup " +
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
				"web1: sh: base64: not found. Each file setup was changing there is as it was or fully written. Fix " +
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
			"Problem: a file on web1 that setup was about to change changed while setup was running, so setup " +
				"changed nothing there. Run setup again, so it can look and ask again.",
		},
		{
			"startup, new lines",
			ChangeStartup(
				"web1",
				".profile",
				[]string{
					"export VISUAL=/home/u/.local/bin/redit",
					"export EDITOR=/home/u/.local/bin/redit",
				},
				false,
			),
			"Change: add these lines to ~/.profile on web1, between two comment lines that mark them as setup's, so git, " +
				"crontab -e and sudoedit there open files on your computer: export VISUAL=/home/u/.local/bin/redit, then " +
				"export EDITOR=/home/u/.local/bin/redit.",
		},
		{
			"startup, replaced",
			ChangeStartup(
				"web1",
				".zshenv",
				[]string{"export VISUAL=/r", "export EDITOR=/r"},
				true,
			),
			"Change: replace setup's lines in ~/.zshenv on web1, between two comment lines that mark them as setup's, " +
				"so git, crontab -e and sudoedit there open files on your computer: export VISUAL=/r, then export EDITOR=/r.",
		},
		{
			"startup, unknown shell",
			StartupUnknownShell("web1", "/bin/tcsh", "/home/u/.local/bin/redit"),
			"Skipped: setting VISUAL and EDITOR on web1, because your login shell there, /bin/tcsh, is one whose " +
				"startup files setup does not know. To have git, crontab -e and sudoedit there use redit, set both to " +
				"/home/u/.local/bin/redit in your shell's startup file yourself.",
		},
		{
			"startup, no shell",
			StartupUnknownShell("web1", "", "/r"),
			"Skipped: setting VISUAL and EDITOR on web1, because setup could not see your login shell there. To have " +
				"git, crontab -e and sudoedit there use redit, set both to /r in your shell's startup file yourself.",
		},
		{
			"startup, path with a space",
			StartupUnplainPath("web1", "/home/a b/.local/bin/redit"),
			"Skipped: setting VISUAL and EDITOR on web1, because the path to redit there, /home/a b/.local/bin/redit, " +
				"holds a space or another character that sudoedit and others split. Run redit there by its path instead.",
		},
		{
			"root's copy a link",
			RootCopyUnsafe("web1", core.CopyLink, "/home/bob/.local/bin/redit"),
			"Skipped: replacing /usr/local/bin/redit on web1, which only root may do. It is a link, so whatever it leads to runs as root. " +
				"Replace it there with: sudo install -m 755 /home/bob/.local/bin/redit /usr/local/bin/redit",
		},
		{
			"root's copy not root's",
			RootCopyUnsafe("web1", core.CopyNotRoot, "/home/bob/.local/bin/redit"),
			"Skipped: replacing /usr/local/bin/redit on web1, which only root may do. It belongs to a user other than root, who can change what runs as root. " +
				"Replace it there with: sudo install -m 755 /home/bob/.local/bin/redit /usr/local/bin/redit",
		},
		{
			"root's copy open",
			RootCopyUnsafe("web1", core.CopyOpen, "/home/bob/.local/bin/redit"),
			"Skipped: replacing /usr/local/bin/redit on web1, which only root may do. Users other than root may write to it, and so change what runs as root. " +
				"Replace it there with: sudo install -m 755 /home/bob/.local/bin/redit /usr/local/bin/redit",
		},
		{
			"root's copy in an open folder",
			RootCopyFolderOpen("web1", "/usr/local"),
			"Skipped: securing /usr/local on web1, which only root may do. Someone other than root may write it, so " +
				"/usr/local/bin/redit could be swapped. If no one else needs to install programs there, make it root's " +
				"alone, and the first command keeps a Debian upgrade from giving it back to group staff: sudo rm -f " +
				"/etc/staff-group-for-usr-local && sudo chown root /usr/local && sudo chmod go-w /usr/local",
		},
		{
			"root's copy under an open /usr",
			RootCopyFolderOpen("web1", "/usr"),
			"Skipped: securing /usr on web1, which only root may do. Someone other than root may write it, so " +
				"/usr/local/bin/redit could be swapped. If no one else needs to install programs there, make it root's " +
				"alone: sudo chown root /usr && sudo chmod go-w /usr",
		},
		{
			"root's copy stale",
			RootCopyStale("web1", "/home/bob/.local/bin/redit"),
			"Skipped: updating /usr/local/bin/redit on web1, because only root may change it, and it is not the " +
				"redit this redit-local installs. Update it there with: " +
				"sudo install -m 755 /home/bob/.local/bin/redit /usr/local/bin/redit",
		},
		{
			"startup, no redit",
			StartupNoRedit("web1"),
			"Skipped: setting VISUAL and EDITOR on web1, because redit there is missing or not the one this " +
				"redit-local installs. Run setup again and agree to install redit there; then it can set VISUAL and EDITOR.",
		},
		{
			"key, ~/.redit open",
			KeyDirOpen("web1"),
			"Skipped: giving web1 its key, because other users may change what is in ~/.redit or its keys folder " +
				"there. Run setup again and agree to make them readable only by you.",
		},
		{
			"startup, ~/.redit open",
			StartupDirOpen("web1"),
			"Skipped: setting VISUAL and EDITOR on web1, because ~/.redit or its keys folder there, where setup " +
				"prepares the file, stays open to other users. Run setup again and agree to make them readable only " +
				"by you; then it can set VISUAL and EDITOR.",
		},
		{
			"config block ignored",
			ConfigBlockIgnored("/home/u/.ssh/config", "web1"),
			"Problem: ssh does not use setup's lines for web1 in /home/u/.ssh/config, though they are there. " +
				"Check that /home/u/.ssh/config is the config this ssh reads, and that no earlier line in it turns " +
				"forwarding off for web1.",
		},
		{
			"kept key unusable",
			KeptKeyUnusable(
				"web1",
				"/home/u/.local/state/redit/servers/0123456789abcdef.key",
				false,
			),
			"Skipped: the key kept for web1 in /home/u/.local/state/redit/servers/0123456789abcdef.key, because " +
				"other users can read it; web1 gets a new key instead. Delete " +
				"/home/u/.local/state/redit/servers/0123456789abcdef.key.",
		},
		{
			"kept key unusable, another kept",
			KeptKeyUnusable("web1", "/s/0123456789abcdef.key", true),
			"Skipped: the key kept for web1 in /s/0123456789abcdef.key, because other users can read it; web1 uses " +
				"its other kept key. Delete /s/0123456789abcdef.key.",
		},
		{
			"startup unreadable",
			StartupUnreadable("web1", ".profile", "/r"),
			"Skipped: setting VISUAL and EDITOR on web1, because setup cannot read ~/.profile there, or it is not a " +
				"file. To have git, crontab -e and sudoedit there use redit, set both to /r in your shell's startup file " +
				"yourself.",
		},
		{
			"startup unwritable",
			StartupUnwritable("web1", ".profile", "/r"),
			"Skipped: setting VISUAL and EDITOR on web1, because you cannot write ~/.profile there. To have git, " +
				"crontab -e and sudoedit there use redit, set both to /r in your shell's startup file yourself.",
		},
		{
			"startup too large",
			StartupTooLarge("web1", ".profile", "256 KiB", "/r"),
			"Skipped: setting VISUAL and EDITOR on web1, because ~/.profile there is larger than 256 KiB. To have " +
				"git, crontab -e and sudoedit there use redit, set both to /r in your shell's startup file yourself.",
		},
		{
			"startup broken block",
			StartupBrokenBlock("web1", ".profile"),
			"Skipped: setting VISUAL and EDITOR on web1, because setup's comment lines in ~/.profile there lack " +
				"their end line, are out of order, or appear twice. Remove setup's lines from it, then run setup again.",
		},
		{
			"startup not plain text",
			StartupNotPlainText("web1", ".profile"),
			"Skipped: setting VISUAL and EDITOR on web1, because ~/.profile there is not saved as plain UTF-8 text " +
				"with Unix line endings and no byte order mark. Save it that way, then run setup again.",
		},
		{
			"startup not restored",
			StartupNotRestored("web1", ".profile", "/home/u/.redit/startup.Ab12Cd/old"),
			"Problem: setup could not finish writing ~/.profile on web1, nor put its old text back, so it may be " +
				"incomplete. Its old text is kept there in /home/u/.redit/startup.Ab12Cd/old; copy it over ~/.profile, " +
				"then delete that folder and run setup again.",
		},
		{
			"startup not restored, the copy's path unknown",
			StartupNotRestored("web1", ".profile", ""),
			"Problem: setup could not finish writing ~/.profile on web1, nor put its old text back, so it may be " +
				"incomplete. Its old text is kept there in the file old, in a folder in ~/.redit whose name starts with " +
				"startup; copy it over ~/.profile, then delete that folder and run setup again.",
		},
		{
			"cancelled",
			SetupCancelled("web1"),
			"Cancelled: setup for web1 stopped. Each file it was changing there " +
				"is as it was or fully written.",
		},
		{
			"failed",
			SetupFailed("web1", errors.New("is not a computer name setup gives")),
			"Problem: setup for web1 " +
				"failed: is not a computer name setup gives. Run setup again, and if it fails the same way, report it at " +
				issues,
		},
		{
			"create key",
			ChangeCreateKey(`C:\Users\u\AppData\Local\redit\key`),
			`Change: make this computer's key ` +
				`in C:\Users\u\AppData\Local\redit\key, readable only by you.`,
		},
		{
			"make the key private",
			ChangeMakeKeyPrivate("/k"),
			"Change: make this computer's key in /k private to you, keeping the same key; other users can read it now.",
		},
		{
			"replace local key",
			ChangeReplaceLocalKey("/k"),
			"Change: the key in /k cannot be used, so make a new one there. redit-local stop and doctor use it; " +
				"your servers have keys of their own.",
		},
		{
			"install redit",
			ChangeInstallRedit("web1", "x86_64", false),
			"Change: install redit for x86_64 on web1 as " +
				"~/.local/bin/redit.",
		},
		{
			"replace redit",
			ChangeInstallRedit("web1", "x86_64", true),
			"Change: replace redit on web1 with the one " +
				"built into this redit-local, as ~/.local/bin/redit.",
		},
		{
			"waiting",
			SetupWaiting("web1"),
			"Waiting: a redit-local setup or servers remove for web1 is running; this setup goes on when it " +
				"ends, or press Ctrl+C to stop it.",
		},
		{
			"config waiting",
			ConfigWaiting("/home/bob/.ssh/config"),
			"Waiting: another redit-local setup is changing /home/bob/.ssh/config; this setup looks at it again " +
				"when that one ends, or press Ctrl+C to stop it.",
		},
		{
			"lock failed",
			SetupLockFailed("web1", `C:\r\servers\.setup-ab.lock`, errors.New("access is denied")),
			`Problem: setup for web1 could not lock C:\r\servers\.setup-ab.lock (access is denied). Check that ` +
				"the folder is yours and you can write to it, then run redit-local setup web1 again.",
		},
		{"replace key", ChangeReplaceKey("web1", ".redit/keys/pc.key"), "Change: replace the key " +
			"~/.redit/keys/pc.key on web1 with a key of its own; the key there now, from before, from another " +
			"computer of this computer's name, or removed with redit-local servers remove, does not open files " +
			"on this computer."},
		{
			"private dir",
			ChangePrivateDir("web1"),
			"Change: make ~/.redit and its keys folder on web1 readable only " +
				"by you; others can read them now.",
		},
		{
			"add config",
			ChangeConfig(
				"/c",
				"web1",
				[]string{"Host web1", "RemoteForward /x 127.0.0.1:1"},
				false, false,
			),
			"Change: add " +
				"these lines for web1 to /c, between two comment lines that mark them as setup's: Host web1, then " +
				"RemoteForward /x 127.0.0.1:1.",
		},
		{
			"replace config",
			ChangeConfig(
				"/c",
				"web1",
				[]string{"Host web1", "RemoteForward /x 127.0.0.1:1"},
				true,
				false,
			),
			"Change: " +
				"replace setup's lines for web1 in /c, between two comment lines that mark them as setup's: Host web1, " +
				"then RemoteForward /x 127.0.0.1:1.",
		},
		{
			"config with a tag",
			ChangeConfig(
				"/c",
				"web1",
				[]string{
					"Match originalhost web1 !tagged redit-local-ssh",
					"RemoteForward /x 127.0.0.1:1",
				},
				false,
				true,
			),
			"Change: add these lines for web1 to /c, between two comment lines that mark them as setup's: " +
				"Match originalhost web1 !tagged redit-local-ssh, then RemoteForward /x 127.0.0.1:1; plain ssh web1 " +
				"uses these lines, and redit-local ssh skips them.",
		},
		{
			"newer ssh needed",
			ConfigNeedsNewerSSH("/home/u/.ssh/config", "web1"),
			"Problem: /home/u/.ssh/config holds setup's Match line for web1, which an ssh on this computer older " +
				"than 9.4 cannot read, so it refuses the whole file. Update ssh to 9.4 or later, or remove setup's " +
				"lines for web1 from /home/u/.ssh/config and run redit-local setup web1 again.",
		},

		{"ask", Ask(), "Make this change? Type y and press Enter for yes; anything else is no."},
		{"unchanged", SetupUnchanged("web1"), "Unchanged: web1 is already set up for Redit."},
		{
			"nothing agreed",
			SetupNothingAgreed("web1"),
			"Cancelled: nothing was changed on web1 or in your SSH config.",
		},
		{
			"done",
			SetupDone("web1", false),
			"Done: web1 is set up for Redit. Start redit-local run on this computer, connect " +
				"with ssh web1, and edit a file there with ~/.local/bin/redit FILE.",
		},
		{
			"done with the Match form",
			SetupDone("web1", true),
			"Done: web1 is set up for Redit. Start redit-local run on this computer, connect with ssh web1, " +
				"and edit a file there with ~/.local/bin/redit FILE. Connecting with redit-local ssh web1 instead " +
				"gives each connection a socket of its own.",
		},
		{
			"partly",
			SetupPartly("web1"),
			"Done: the changes you agreed to are made for web1. Redit may not work there " +
				"until you make the others; run setup again to be asked again.",
		},
		{
			"usage",
			SetupUsage(),
			"Problem: setup needs the name of one server. Give the name you type after ssh, for " +
				"example: redit-local setup web1",
		},
		{
			"bad host",
			BadHost("bob@web1"),
			"Problem: bob@web1 is not a single host name ssh can match. Use the name " +
				"you type after ssh, without user@, a port or a path, for example: redit-local setup web1",
		},
		{
			"socket character",
			SocketPathBadCharacter("web1", "/home/o'neil/.redit"),
			"Problem: the folder for " +
				"redit's socket on web1, /home/o'neil/.redit, holds a character ssh does not accept in a config. Ask " +
				"for help at " + issues,
		},
		{
			"socket too long",
			SocketPathTooLong("web1", "/h/.redit"),
			"Problem: the path of redit's socket in " +
				"/h/.redit on web1 is longer than a socket's path may be. Ask for help at " + issues,
		},
		{
			"broken block",
			ConfigBrokenBlock("/c", "web1"),
			"Problem: setup did not change /c, because its comment lines for web1 lack their end line, are out of " +
				"order, or appear twice. Remove setup's lines for web1 from it, then run setup again.",
		},
		{
			"not plain text",
			ConfigNotPlainText("/c"),
			"Problem: setup did not change /c, because it is not saved as " +
				"plain UTF-8 text with Unix or Windows line endings and no byte order mark. Save it that way in your " +
				"editor, then run setup again.",
		},
		{
			"changed meanwhile",
			ConfigChangedMeanwhile("/c", "web1", false),
			"Problem: setup did not change /c, because it changed while setup was running. Run redit-local " +
				"setup web1 again, so it can look and ask again.",
		},
		{
			"config changed after the server",
			ConfigChangedMeanwhile("/c", "web1", true),
			"Problem: setup changed web1 but not /c, because it changed while setup was running. Run " +
				"redit-local setup web1 again, so it can look and ask again.",
		},
		{
			"not written",
			ConfigNotWritten("/c", errors.New("access is denied")),
			"Problem: setup could not change " +
				"/c: access is denied. Check that you can open it, then run setup again.",
		},
		{
			"changed after setup wrote it",
			ConfigChangedAfterSetup("/c", "/k/copy", WhyNotUsed("web1")),
			"Problem: setup changed /c, and another program changed it after that, so setup left it as it is, though " +
				"ssh reads its settings for web1 without setup's lines. Your earlier config is in /k/copy; look at /c " +
				"and setup's lines in it, then run setup again.",
		},
		{
			"changed after setup made it",
			ConfigChangedAfterSetup("/c", "", WhyNotRead("line 3: Bad configuration option")),
			"Problem: setup made /c, and another program changed it after that, so setup left it as it is, though " +
				"ssh could not read it: line 3: Bad configuration option. Look at it, and at setup's lines in it, then " +
				"run setup again.",
		},
		{
			"changed after setup was stopped",
			ConfigChangedAfterSetup("/c", "", WhyStopped),
			"Problem: setup made /c, and another program changed it after that, so setup left it as it is, though " +
				"setup was stopped. Look at it, and at setup's lines in it, then run setup again.",
		},
		{
			"not restored",
			ConfigNotRestored("/c", "/k/copy", errors.New("disk full")),
			"Problem: setup changed /c " +
				"and could not put the earlier one back: disk full. Your earlier config is in /k/copy; copy it over /c.",
		},
		{
			"restored",
			ConfigRestored("/c", "line 5: Bad configuration option: x"),
			"Problem: ssh could not read /c " +
				"after setup changed it: line 5: Bad configuration option: x, so setup put the old one back. Run setup " +
				"again, and if it fails the same way, report it at " + issues,
		},
		{
			"not used",
			ConfigNotUsed("/c", "web1"),
			"Problem: ssh reads its settings for web1 without setup's lines " +
				"in /c, so setup put the old one back. Check that /c is the config this ssh reads, and that no earlier " +
				"line in it turns forwarding off for web1, then run setup again.",
		},
		{
			"copy key",
			ChangeCopyKey("web1", ".redit/keys/pc.key"),
			"Change: give web1 a key of its own as ~/.redit/keys/pc.key, readable only by you; this computer keeps a " +
				"copy, to know the server by.",
		},
		{
			"stopped at a question",
			SetupStopped("web1"),
			"Cancelled: setup for web1 stopped; nothing was changed on web1 or in your SSH config.",
		},
		{
			"stopped before the config",
			SetupStoppedBeforeConfig("web1"),
			"Cancelled: setup for web1 stopped after the " +
				"changes on the server; your SSH config is as it was.",
		},
		{
			"new config not removed",
			ConfigNewNotRemoved("/c", errors.New("access is denied")),
			"Problem: setup made " +
				"/c and could not remove it again: access is denied. Delete it, then run setup again.",
		},
	}
	checkLines(t, tests)
}
