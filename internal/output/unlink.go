package output

import (
	"strconv"
	"strings"

	"github.com/orderofdan/redit/internal/core"
)

// The lines on letting sshd replace a socket file an earlier connection left,
// which setup offers as root through sudo (RD-4.6).

// unlinkLetting is the change, for Skipped lines.
func unlinkLetting(host string) string {
	return "letting sshd on " + host + " replace a socket file an earlier connection left"
}

// unlinkLines are the drop-in's lines as said: each in turn.
func unlinkLines(user string) string {
	lines := core.UnlinkLines(user)
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	return strings.Join(lines, ", then ")
}

// UnlinkQuestion offers the change, with its lines, saying how it is made
// and that sudo may ask for the password on the server.
func UnlinkQuestion(host, user string) string {
	return "Change: let sshd on " + host + " replace a socket file an earlier connection left, so a plain ssh " +
		"connection always gets its forward to redit-local, for " + user + " only, by adding these lines to " +
		core.UnlinkDropIn(
			user,
		) + " as root through sudo: " + unlinkLines(
		user,
	) + ". sudo may ask for your password on " +
		host + "; setup checks the change with sshd, reloads sshd, and takes it out again unless a new login " +
		"then works, which it can check only where you log in without being asked anything, as with a key in " +
		"your SSH agent."
}

// UnlinkByHand gives the commands that make the change as root, for where
// setup cannot.
func UnlinkByHand(host, user string) string {
	return unlinkByHandIn(host, user, core.UnlinkDropIn(user), "reload sshd")
}

// unlinkByHandIn is how to make the change by hand: the lines into file, then
// sshd's check, and what then makes sshd take it.
func unlinkByHandIn(host, user, file, takeIt string) string {
	return "To make it by hand, as root on " + host + ", put these lines in " + file + ": " + unlinkLines(
		user,
	) +
		"; then run sshd -t, and if it says nothing, " + takeIt + "."
}

// UnlinkNoSudo says setup cannot make the change: the server has no sudo.
func UnlinkNoSudo(host, user string) string {
	return "Skipped: " + unlinkLetting(
		host,
	) + ", which needs root, since " + host + " has no sudo. " +
		UnlinkByHand(
			host,
			user,
		)
}

// UnlinkNotLinux says setup makes the change only on Linux, where systemd
// runs sshd and can undo it by itself, and how to make it by hand on the
// server's system, as uname -s names it: on macOS in the user's drop-in,
// which its sshd reads and starts for each connection; on FreeBSD, whose
// sshd reads no drop-ins, at the end of its main file (RD-52).
func UnlinkNotLinux(host, user, system string) string {
	byHand := unlinkByHandIn(host, user, core.UnlinkDropIn(user), "the next connection uses it")
	if system == "FreeBSD" {
		byHand = unlinkByHandIn(
			host,
			user,
			"/etc/ssh/sshd_config, at its end",
			"run service sshd reload",
		)
	}
	return "Skipped: " + unlinkLetting(host) + ", which setup does only on Linux servers. " + byHand
}

// UnlinkUserNotOK says setup will not write the user's name, as the server
// gives it, into sshd's configuration.
func UnlinkUserNotOK(host string) string {
	return "Skipped: " + unlinkLetting(
		host,
	) + ", since your user name there is not one setup writes into " +
		"sshd's configuration. Connect with redit-local ssh " + host + ", which needs no change."
}

// UnlinkChecking says setup is proving that a new login works.
func UnlinkChecking(host string, wait int) string {
	return "Checking: a new login to " + host + ", for up to " + strconv.Itoa(wait) + " seconds."
}

// UnlinkResult says how the change went, from the last word the root script
// said.
func UnlinkResult(host, user, word string, wait int) string {
	switch word {
	case core.UnlinkAlready:
		return "Unchanged: sshd on " + host + " already replaces a socket file an earlier connection left."
	case core.UnlinkDone:
		return "Done: sshd on " + host + " now replaces a socket file an earlier connection left, for " + user +
			", through " + core.UnlinkDropIn(
			user,
		) + "."
	case core.UnlinkOverridden:
		return unlinkOverridden(host, user)
	case core.UnlinkNoDir:
		return unlinkNoDir(host, user)
	case core.UnlinkNoSystemd:
		return "Skipped: " + unlinkLetting(
			host,
		) + ", since setup makes that change only where systemd runs sshd " +
			"and it finds sshd and runuser, so that it can undo it by itself if logins stop working. " +
			UnlinkByHand(
				host,
				user,
			)
	case core.UnlinkInvalid:
		return problem(
			"sshd -t on "+host+" refused its configuration with the change, so setup took it out again",
			"Run sudo sshd -t there to see what it refuses.",
		)
	case core.UnlinkUndone:
		return problem(
			"no new login to "+host+" worked within "+strconv.Itoa(wait)+" seconds after sshd was "+
				"reloaded, so setup took the change out again and reloaded sshd",
			"The check's new login asks nothing, so where you log in with a password or a key's passphrase it "+
				"cannot work, and redit-local ssh "+host+" is the way; otherwise check that you can still log in, "+
				"then run setup again.",
		)
	}
	return problem("setup could not finish the change on "+host+", and took it out again",
		"Run setup again. "+UnlinkByHand(host, user))
}

// unlinkOverridden says sshd did not take the change, as a file was in the
// drop-in's place or another setting decided it.
func unlinkOverridden(host, user string) string {
	return problem(
		"sshd on "+host+" did not take the change: a file is already at "+core.UnlinkDropIn(user)+
			", or another setting decides it, so setup kept nothing",
		"Ask the server's administrator, or connect with redit-local ssh "+host+", which needs no change.",
	)
}

// unlinkNoDir says sshd does not read the drop-in folder, and how to make
// the change in the main file instead.
func unlinkNoDir(host, user string) string {
	return "Skipped: " + unlinkLetting(
		host,
	) + ", since sshd there does not read /etc/ssh/sshd_config.d. " +
		unlinkByHandIn(
			host,
			user,
			"/etc/ssh/sshd_config, at its end",
			"reload sshd",
		)
}

// UnlinkLost says the connection ended before the change finished: the
// script's trap or its timer takes out whatever it did.
func UnlinkLost(host string) string {
	return problem(
		"the connection to "+host+" ended before the change finished",
		"Whatever it did there is taken out again by itself, at once or within a few minutes; redit-local "+
			"doctor "+host+" says whether it is there, and setup again retries it.",
	)
}

// UnlinkNotRun says sudo did not run the change.
func UnlinkNotRun(host string) string {
	return problem(
		"sudo on "+host+" did not run the change, so nothing changed",
		"If you may use sudo there, run setup again and type your password when sudo asks; otherwise connect "+
			"with redit-local ssh "+host+", which needs no change.",
	)
}

// DoctorUnlink says what the probe saw of setup's change for user on the
// server: it is there, in the user's own drop-in, the one setup used for
// everyone before, or sshd's main file; it is not; or a user cannot see.
// Off Linux, setup gives the lines rather than offering the change.
func DoctorUnlink(host, user, seen string, onLinux bool) string {
	setup := "redit-local setup " + host + " offers it"
	if !onLinux {
		setup = "redit-local setup " + host + " says how to add it"
	}
	switch seen {
	case core.UnlinkYes:
		return "OK: setup's change that lets sshd on " + host + " replace a socket file an earlier connection " +
			"left is there for " + user + "."
	case core.UnlinkNo:
		return "Default: setup's change that lets sshd on " + host + " replace a socket file an earlier " +
			"connection left is not there for " + user + ", so a plain ssh connection can lose its forward; " +
			setup + ", and redit-local ssh " + host + " avoids the problem."
	}
	if onLinux {
		setup = "redit-local setup " + host + " offers to check and change it"
	}
	return "Default: whether sshd on " + host + " replaces a socket file an earlier connection left cannot be " +
		"seen without root there; " + setup + "."
}
