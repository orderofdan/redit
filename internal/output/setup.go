package output

import (
	"strings"

	"github.com/orderofdan/redit/internal/core"
)

// The lines redit-local setup prints while it prepares a server.

// NoReditBuilt says this redit-local has no redit for Linux to install.
func NoReditBuilt() string {
	return problem(
		"this redit-local was built without redit for the servers, so setup cannot install it",
		"Build redit-local with go run ./internal/dev dist, then run setup again.",
	)
}

// MachineNotSupported says redit is not built for the server's processor.
func MachineNotSupported(host, machine string) string {
	return problem(
		host+" runs on "+machine+", and redit is built for x86_64 and arm64 processors only",
		"To ask for this processor, open an issue at "+issuesPage+".",
	)
}

// ReditNotRead says redit-local could not read the redit built into it.
func ReditNotRead(err error) string {
	return problem(
		"redit-local could not read the redit built into it: "+reason(err),
		"Build redit-local again with go run ./internal/dev dist, then run setup again.",
	)
}

// NoSSH says the ssh program is not installed or not on PATH.
func NoSSH() string {
	return problem(
		"setup needs the ssh program, and it was not found",
		"Install the OpenSSH client, check that ssh works in this terminal, then run setup again.",
	)
}

// SSHFailed says ssh could not make or keep the connection, with what ssh said.
func SSHFailed(host, said string) string {
	return problem(
		"ssh lost or could not make the connection to "+host+saying(said),
		"Check that ssh "+host+" works in this terminal, then run setup again.",
	)
}

// ServerProbeFailed says setup could not look at the server; nothing was
// changed there.
func ServerProbeFailed(host, said string) string {
	return problem(
		"setup could not look at "+host+saying(said),
		"Fix what it says, then run setup again.",
	)
}

// ServerScriptFailed says setup's changes failed on the server.
func ServerScriptFailed(host, said string) string {
	return problem(
		"setup's changes failed on "+host+saying(said),
		"Each file setup was changing there is as it was or fully written. Fix what it says, then run setup again.",
	)
}

// ServerFileUnreadable says the key or redit already on the server is there
// but cannot be read, or is not a file.
func ServerFileUnreadable(host, file string) string {
	return problem(
		"setup cannot read "+file+" on "+host+", or it is not a file",
		"Make it a file of your own, or remove it, then run setup again.",
	)
}

// SetupStopped says setup was stopped at a question, or while it waited
// for another setup of the same server, before it changed anything.
func SetupStopped(host string) string {
	return "Cancelled: setup for " + host + " stopped; nothing was changed on " + host + " or in your SSH config."
}

// lockHolders says what holds a server's setup lock: another setup for it,
// or redit-local servers remove (RD-100, RD-101).
func lockHolders(host string) string {
	return "a redit-local setup or servers remove for " + host + " is running"
}

// lockNotTaken is the next step when a lock file cannot be taken, before
// running the command again.
func lockNotTaken(command string) string {
	return "Check that the folder is yours and you can write to it, then run " + command + " again."
}

// SetupWaiting says setup waits for another setup for the same server, or
// a servers remove, to end (RD-100).
func SetupWaiting(host string) string {
	return "Waiting: " + lockHolders(
		host,
	) + "; this setup goes on when it ends, or press Ctrl+C to stop it."
}

// ConfigWaiting says setup waits for another setup to finish changing the
// SSH config (RD-102).
func ConfigWaiting(file string) string {
	return "Waiting: another redit-local setup is changing " + file + "; this setup looks at it again when " +
		"that one ends, or press Ctrl+C to stop it."
}

// SetupLockFailed says setup could not take the lock that keeps a second
// setup for the same server waiting (RD-100).
func SetupLockFailed(host, file string, err error) string {
	return problem("setup for "+host+" could not lock "+file+" ("+reason(err)+")",
		lockNotTaken("redit-local setup "+host))
}

// SetupStoppedBeforeConfig says setup was stopped after the server's changes
// and before the SSH config was changed, or with it put back.
func SetupStoppedBeforeConfig(host string) string {
	return "Cancelled: setup for " + host + " stopped after the changes on the server; your SSH config is as it was."
}

// SetupCancelled says setup was stopped while it worked on the server.
func SetupCancelled(host string) string {
	return "Cancelled: setup for " + host + " stopped. Each file it was changing there is as it was or fully " +
		"written."
}

// SetupFailed says setup failed for a reason with no line of its own.
func SetupFailed(host string, err error) string {
	return problem(
		"setup for "+host+" failed: "+reason(err),
		"Run setup again, and if it fails the same way, "+
			reportIssue,
	)
}

// ServerNotSupported says the server runs a system redit does not run on,
// as uname -s names it.
func ServerNotSupported(host, system string) string {
	return problem(host+" runs "+system+", and redit runs on Linux, macOS and FreeBSD servers only",
		"Use redit on one of those instead.")
}

// ServerMissingTools says the server lacks commands setup needs.
func ServerMissingTools(host string, tools []string) string {
	return problem(
		host+" lacks "+List(tools)+", which setup needs",
		"Install them there with the server's package manager, then run setup again.",
	)
}

// ServerChanged says a file on the server changed between setup looking and
// changing it, so setup left it.
func ServerChanged(host string) string {
	return problem(
		"a file on "+host+" that setup was about to change changed while setup was running, so setup changed "+
			"nothing there",
		"Run setup again, so it can look and ask again.",
	)
}

// ReditDirLink says ~/.redit on the server is a symbolic link.
func ReditDirLink(host string) string {
	return problem(
		"~/.redit on "+host+" is a link, and setup does not follow links there",
		"Make ~/.redit a plain folder of your own, then run setup again.",
	)
}

// ServerNotInstalled says the files on the server do not match what was sent.
func ServerNotInstalled(host string) string {
	return problem(
		"a file setup wrote on "+host+" did not match what setup sent",
		"Run setup again, and if it fails the same way, "+reportIssue,
	)
}

// ServerAnswerUnreadable says the server's answer could not be read.
func ServerAnswerUnreadable(host string) string {
	return problem(
		host+"'s answer to setup could not be read",
		"Check that ssh "+host+" 'uname -s; id -u; sha256sum /dev/null' works, then run setup again.",
	)
}

// saying adds what a program said, when it said anything, without its own
// full stop, which the line adds.
func saying(said string) string {
	if said == "" {
		return ""
	}
	return ": " + strings.TrimSuffix(said, ".")
}

// The changes setup lists, each followed by Ask.

// ChangeCreateKey says setup will make this computer's key.
func ChangeCreateKey(file string) string {
	return "Change: make this computer's key in " + file + ", readable only by you."
}

// ChangeMakeKeyPrivate says setup will make this computer's key private,
// keeping it, since other users can read it.
func ChangeMakeKeyPrivate(file string) string {
	return "Change: make this computer's key in " + file + " private to you, keeping the same key; other users can " +
		"read it now."
}

// ChangeReplaceLocalKey says the key file cannot be used and setup will make
// a new one there; servers have keys of their own (RD-67).
func ChangeReplaceLocalKey(file string) string {
	return "Change: the key in " + file + " cannot be used, so make a new one there. redit-local stop and doctor " +
		"use it; your servers have keys of their own."
}

// ChangeInstallRedit says setup will install or replace redit on the server.
func ChangeInstallRedit(host, machine string, replace bool) string {
	if replace {
		return "Change: replace redit on " + host + " with the one built into this redit-local, as ~/.local/bin/redit."
	}
	return "Change: install redit for " + machine + " on " + host + " as ~/.local/bin/redit."
}

// ChangeCopyKey says setup will give the server a key of its own, which
// this computer keeps a copy of to know the server by (RD-67).
func ChangeCopyKey(host, file string) string {
	return "Change: give " + host + " a key of its own as ~/" + file + ", readable only by you; this computer keeps " +
		"a copy, to know the server by."
}

// ChangeReplaceKey says setup will replace a key the server holds with one
// of its own: a key from before, this computer's or another computer's of
// the same name, no longer opens files on this computer (RD-67).
func ChangeReplaceKey(host, file string) string {
	return "Change: replace the key ~/" + file + " on " + host + " with a key of its own; the key there now, " +
		"from before, from another computer of this computer's name, or removed with redit-local servers " +
		"remove, does not open files on this computer."
}

// ChangePrivateDir says setup will make ~/.redit private on the server.
func ChangePrivateDir(host string) string {
	return "Change: make ~/.redit and its keys folder on " + host + " readable only by you; others can read them now."
}

// ChangeConfig says setup will add or replace its lines for host in the SSH
// config.
func ChangeConfig(file, host string, lines []string, replace, tagged bool) string {
	verb := "add these lines for " + host + " to "
	if replace {
		verb = "replace setup's lines for " + host + " in "
	}
	change := "Change: " + verb + file + ", between two comment lines that mark them as setup's: " +
		strings.Join(lines, ", then ")
	if tagged {
		// Screen readers leave the ! of !tagged unsaid, which reverses the line.
		change += "; plain ssh " + host + " uses these lines, and redit-local ssh skips them"
	}
	return change + "."
}

// ConfigNeedsNewerSSH says the SSH config holds setup's Match line for host,
// which an ssh on this computer is too old for, so ssh refuses the file.
func ConfigNeedsNewerSSH(file, host string) string {
	return problem(
		file+" holds setup's Match line for "+host+", which an ssh on this computer older than 9.4 cannot read, "+
			"so it refuses the whole file",
		"Update ssh to 9.4 or later, or remove setup's lines for "+host+" from "+file+
			" and run redit-local setup "+host+" again.",
	)
}

// ChangeStartup says setup will add or replace its lines that set VISUAL and
// EDITOR in a startup file on the server, a path relative to home.
func ChangeStartup(host, file string, lines []string, replace bool) string {
	verb := "add these lines to ~/" + file + " on " + host
	if replace {
		verb = "replace setup's lines in ~/" + file + " on " + host
	}
	return "Change: " + verb + ", between two comment lines that mark them as setup's, so git, crontab -e and " +
		"sudoedit there open files on your computer: " + strings.Join(
		lines,
		", then ",
	) + "."
}

// startupSkipped says setup does not offer to set VISUAL and EDITOR on host,
// why, and what to do instead.
func startupSkipped(host, why, next string) string {
	return "Skipped: setting VISUAL and EDITOR on " + host + ", because " + why + ". " + next
}

// byHand is the next step when setup cannot set VISUAL and EDITOR itself.
func byHand(redit string) string {
	return "To have git, crontab -e and sudoedit there use redit, set both to " + redit +
		" in your shell's startup file yourself."
}

// StartupUnknownShell says setup does not know the login shell on host, or
// could not see it.
func StartupUnknownShell(host, shell, redit string) string {
	if shell == "" {
		return startupSkipped(host, "setup could not see your login shell there", byHand(redit))
	}
	return startupSkipped(
		host,
		"your login shell there, "+shell+", is one whose startup files setup does not know",
		byHand(redit),
	)
}

// StartupUnplainPath says redit's path on host holds a character callers of
// EDITOR would split, so redit cannot be the editor there.
func StartupUnplainPath(host, redit string) string {
	return startupSkipped(
		host,
		"the path to redit there, "+redit+", holds a space or another character that "+
			"sudoedit and others split",
		"Run redit there by its path instead.",
	)
}

// RootCopyStale says the server's /usr/local/bin/redit is not the redit
// this redit-local installs, which setup does not change, since only root
// may; it gives the command that updates it on the server.
func RootCopyStale(host, installed string) string {
	return "Skipped: updating " + core.RootCopy + " on " + host + ", because only root may change it, and it is " +
		"not the redit this redit-local installs. Update it there with: " + updateCopy(
		installed,
		core.RootCopy,
		true,
	)
}

// RootCopyUnsafe says the server's /usr/local/bin/redit is a link, belongs
// to another user, or may be written by others than root (core's Copy
// kinds), so someone other than root could change what sudo visudo runs as
// root; it gives the command that puts a copy only root can change there,
// which install does by replacing a link rather than following it.
func RootCopyUnsafe(host, kind, installed string) string {
	var why string
	switch kind {
	case core.CopyLink:
		why = "It is a link, so whatever it leads to runs as root."
	case core.CopyNotRoot:
		why = "It belongs to a user other than root, who can change what runs as root."
	default: // core.CopyOpen
		why = "Users other than root may write to it, and so change what runs as root."
	}
	return "Skipped: replacing " + core.RootCopy + " on " + host + ", which only root may do. " + why +
		" Replace it there with: " + updateCopy(
		installed,
		core.RootCopy,
		true,
	)
}

// RootCopyFolderOpen says someone other than root may write dir, a folder
// on the way to /usr/local/bin/redit, so the copy could be swapped, and
// gives the commands that make the folder root's alone. Under /usr/local on
// Debian, /etc/staff-group-for-usr-local makes an upgrade give group staff
// the folder again, so the commands remove it first (RD-43).
func RootCopyFolderOpen(host, dir string) string {
	command := "sudo chown root " + core.ShellQuote(
		dir,
	) + " && sudo chmod go-w " + core.ShellQuote(
		dir,
	)
	debian := ""
	if strings.HasPrefix(dir, "/usr/local") {
		command = "sudo rm -f /etc/staff-group-for-usr-local && " + command
		debian = ", and the first command keeps a Debian upgrade from giving it back to group staff"
	}
	return "Skipped: securing " + dir + " on " + host + ", which only root may do. Someone other than root may " +
		"write it, so " + core.RootCopy + " could be swapped. If no one else needs to install programs there, " +
		"make it root's alone" + debian + ": " + command
}

// StartupNoRedit says redit will not be on host after setup, or not the one
// with the fallback this redit-local installs, so it cannot be the editor.
func StartupNoRedit(host string) string {
	return startupSkipped(host, "redit there is missing or not the one this redit-local installs",
		"Run setup again and agree to install redit there; then it can set VISUAL and EDITOR.")
}

// KeyDirOpen says setup did not give host its own key, as other
// users may change what is in ~/.redit or its keys folder there, and so
// replace the key or anything setup stages beside it (RD-65.4, RD-82).
func KeyDirOpen(host string) string {
	return "Skipped: giving " + host + " its key, because other users may change what is in ~/.redit or its " +
		"keys folder there. Run setup again and agree to make them readable only by you."
}

// StartupDirOpen says ~/.redit or its keys folder on host stays open to
// others, and setup stages the startup file in ~/.redit (RD-82).
func StartupDirOpen(host string) string {
	return startupSkipped(
		host,
		"~/.redit or its keys folder there, where setup prepares the file, stays open to other users",
		"Run setup again and agree to make them readable only by you; then it can set VISUAL and EDITOR.",
	)
}

// KeptKeyUnusable says a key this computer keeps for host, in file, cannot
// be used, as other users can read it, so host gets a new key, or uses its
// other kept key when it has one, and the file is the user's to delete
// (RD-83).
func KeptKeyUnusable(host, file string, other bool) string {
	instead := " gets a new key instead."
	if other {
		instead = " uses its other kept key."
	}
	return "Skipped: the key kept for " + host + " in " + file + ", because other users can read it; " + host +
		instead + " Delete " + file + "."
}

// StartupUnreadable says setup cannot read the startup file on host.
func StartupUnreadable(host, file, redit string) string {
	return startupSkipped(
		host,
		"setup cannot read ~/"+file+" there, or it is not a file",
		byHand(redit),
	)
}

// StartupUnwritable says the user cannot write the startup file on host.
func StartupUnwritable(host, file, redit string) string {
	return startupSkipped(host, "you cannot write ~/"+file+" there", byHand(redit))
}

// StartupTooLarge says the startup file on host is larger than setup takes.
func StartupTooLarge(host, file, limit, redit string) string {
	return startupSkipped(host, "~/"+file+" there is larger than "+limit, byHand(redit))
}

// StartupBrokenBlock says setup's lines in the startup file on host lack a
// marker or appear twice.
func StartupBrokenBlock(host, file string) string {
	return startupSkipped(host, "setup's comment lines in ~/"+file+" there "+brokenMarkers,
		"Remove setup's lines from it, then run setup again.")
}

// brokenMarkers says what is wrong with setup's comment lines in a file.
const brokenMarkers = "lack their end line, are out of order, or appear twice"

// StartupNotPlainText says the startup file on host is not plain text with
// Unix line endings, which a shell reads as setup writes it.
func StartupNotPlainText(host, file string) string {
	return startupSkipped(
		host,
		"~/"+file+" there is not saved as plain UTF-8 text with Unix line endings and no "+
			"byte order mark",
		"Save it that way, then run setup again.",
	)
}

// StartupNotRestored says writing the startup file on host failed, and so
// did putting its old text back, which is kept there in the file kept, or,
// when setup could not learn its path, "", in a file named old in a folder
// of setup's in ~/.redit.
func StartupNotRestored(host, file, kept string) string {
	where := "in " + kept
	if kept == "" {
		where = "in the file old, in a folder in ~/.redit whose name starts with startup"
	}
	return problem(
		"setup could not finish writing ~/"+file+" on "+host+", nor put its old text back, so it may be incomplete",
		"Its old text is kept there "+where+"; copy it over ~/"+file+", then delete that folder and run setup again.",
	)
}

// Ask asks whether to make the change just listed.
func Ask() string {
	return "Make this change? Type y and press Enter for yes; anything else is no."
}

// SetupUnchanged says the server and the SSH config need nothing.
func SetupUnchanged(host string) string {
	return "Unchanged: " + host + " is already set up for redit."
}

// SetupNothingAgreed says the user declined every change.
func SetupNothingAgreed(host string) string {
	return "Cancelled: nothing was changed on " + host + " or in your SSH config."
}

// SetupDone says setup made the changes, and how to use redit now.
func SetupDone(host string, tagged bool) string {
	done := "Done: " + host + " is set up for redit. Start redit-local run on this computer, connect with ssh " + host +
		", and edit a file there with ~/.local/bin/redit FILE."
	if tagged {
		done += " Connecting with redit-local ssh " + host + " instead " + ownSocket + "."
	}
	return done
}

// ownSocket says what redit-local ssh does, the same way everywhere.
const ownSocket = "gives each connection a socket of its own"

// SetupPartly says setup made only some of the changes, so redit may not work.
func SetupPartly(host string) string {
	return "Done: the changes you agreed to are made for " + host + ". redit may not work there until you make the " +
		"others; run setup again to be asked again."
}

// SetupUsage says setup needs one server's name.
func SetupUsage() string {
	return problem(
		"setup needs the name of one server",
		"Give the name you type after ssh, for example: "+
			"redit-local setup web1",
	)
}

// BadHost says the host cannot be written into an SSH config's Host line.
func BadHost(host string) string {
	return problem(
		quoteName(host)+" is not a single host name ssh can match",
		"Use the name you type after ssh, without user@, a port or a path, for example: redit-local setup web1",
	)
}

// SocketPathBadCharacter says the server's socket folder holds a character
// ssh refuses in a config.
func SocketPathBadCharacter(host, dir string) string {
	return problem(
		"the folder for redit's socket on "+host+", "+dir+", holds a character ssh does not accept in a config",
		"Ask for help at "+issuesPage+".",
	)
}

// SocketPathTooLong says the server's socket path is too long for a socket.
func SocketPathTooLong(host, dir string) string {
	return problem(
		"the path of redit's socket in "+dir+" on "+host+" is longer than a socket's path may be",
		"Ask for help at "+issuesPage+".",
	)
}

// ConfigBrokenBlock says setup's block for host in the config lacks its end,
// or appears twice.
func ConfigBrokenBlock(file, host string) string {
	return problem(
		"setup did not change "+file+", because its comment lines for "+host+" "+brokenMarkers,
		"Remove setup's lines for "+host+" from it, then run setup again.",
	)
}

// ConfigNotPlainText says the config is not plain UTF-8 text.
func ConfigNotPlainText(file string) string {
	return problem(
		"setup did not change "+file+", because it is not saved as plain UTF-8 text with Unix or Windows line "+
			"endings and no byte order mark",
		"Save it that way in your editor, then run setup again.",
	)
}

// ConfigChangedMeanwhile says the config changed while setup was asking or
// waiting, and whether setup changed the server before it (RD-102).
func ConfigChangedMeanwhile(file, host string, serverChanged bool) string {
	what := "setup did not change " + file
	if serverChanged {
		what = "setup changed " + host + " but not " + file
	}
	return problem(what+", because it changed while setup was running",
		"Run redit-local setup "+host+" again, so it can look and ask again.")
}

// ConfigChangedAfterSetup says another program changed the SSH config after
// setup wrote it, before setup's check of it ended, so setup left it as it
// is rather than put the earlier one back, or remove one it made, over that
// change; why is what made setup want to (RD-65.5).
func ConfigChangedAfterSetup(file, copyFile, why string) string {
	if copyFile == "" {
		return problem(
			"setup made "+file+", and another program changed it after that, so setup left it as it is, "+
				"though "+why,
			"Look at it, and at setup's lines in it, then run setup again.",
		)
	}
	return problem(
		"setup changed "+file+", and another program changed it after that, so setup left it as it is, "+
			"though "+why,
		"Your earlier config is in "+copyFile+"; look at "+file+" and setup's lines in it, then run "+
			"setup again.",
	)
}

// WhyStopped is why setup puts the config back after a stop.
const WhyStopped = "setup was stopped"

// WhyNotUsed is why setup puts the config back when ssh does not use its
// lines for host.
func WhyNotUsed(host string) string {
	return "ssh reads its settings for " + host + " without setup's lines"
}

// WhyNotRead is why setup puts the config back when ssh could not read it,
// with what ssh said.
func WhyNotRead(said string) string {
	return "ssh could not read it" + saying(said)
}

// ConfigNotWritten says the SSH config could not be read or written.
func ConfigNotWritten(file string, err error) string {
	return problem(
		"setup could not change "+file+": "+reason(err),
		"Check that you can open it, then run setup again.",
	)
}

// ConfigNotRestored says setup changed the config and could not put the old
// one back, and where the copy of the old one is.
func ConfigNotRestored(file, copyFile string, err error) string {
	return problem(
		"setup changed "+file+" and could not put the earlier one back: "+reason(err),
		"Your earlier config is in "+copyFile+"; copy it over "+file+".",
	)
}

// ConfigNewNotRemoved says setup made the SSH config and could not remove it
// again.
func ConfigNewNotRemoved(file string, err error) string {
	return problem("setup made "+file+" and could not remove it again: "+reason(err),
		"Delete it, then run setup again.")
}

// ConfigRestored says ssh could not read the changed config, so setup put the
// old one back.
func ConfigRestored(file, said string) string {
	return problem(
		"ssh could not read "+file+" after setup changed it"+saying(
			said,
		)+", so setup put the old one back",
		"Run setup again, and if it fails the same way, "+reportIssue,
	)
}

// ConfigBlockIgnored says setup's lines for host are in the SSH config, but
// ssh does not use them, so it forwards no socket there (RD-95).
func ConfigBlockIgnored(file, host string) string {
	return problem("ssh does not use setup's lines for "+host+" in "+file+", though they are there",
		checkConfig(file, host)+".")
}

// checkConfig is what to check when ssh does not use setup's lines.
func checkConfig(file, host string) string {
	return "Check that " + file + " is the config this ssh reads, and that no earlier line in it turns " +
		"forwarding off for " + host
}

// ConfigNotUsed says ssh reads its settings for the host without setup's
// lines, so setup put the old config back.
func ConfigNotUsed(file, host string) string {
	return problem(
		"ssh reads its settings for "+host+" without setup's lines in "+file+", so setup put the old one back",
		checkConfig(file, host)+", then run setup again.",
	)
}
