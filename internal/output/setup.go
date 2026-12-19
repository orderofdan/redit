package output

import "strings"

// The lines redit-local setup prints while it prepares a server.

// NoReditBuilt says this redit-local has no redit for Linux to install.
func NoReditBuilt() string {
	return problem(
		"this redit-local was built without redit for Linux, so setup cannot install it",
		"Build redit-local with go run ./internal/dev dist, then run setup again.",
	)
}

// MachineNotSupported says redit is not built for the server's processor.
func MachineNotSupported(host, machine string) string {
	return problem(
		host+" runs on "+machine+", and redit is built for x86_64 and aarch64 Linux only",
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
		"Every file setup changes there is either unchanged or fully replaced. Fix what it says, then run "+
			"setup again.",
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

// SetupCancelled says setup was stopped.
func SetupCancelled(host string) string {
	return "Cancelled: setup for " + host + " stopped. Each file it was changing there is either unchanged or " +
		"fully replaced."
}

// SetupFailed says setup failed for a reason with no line of its own.
func SetupFailed(host string, err error) string {
	return problem(
		"setup for "+host+" failed: "+reason(err),
		"Run setup again, and if it fails the same way, "+
			reportIssue,
	)
}

// ServerNotLinux says the server is not Linux.
func ServerNotLinux(host string) string {
	return problem(host+" is not a Linux server, and redit runs on Linux servers only",
		"Install redit on a Linux server instead.")
}

// ServerMissingTools says the server lacks commands setup needs.
func ServerMissingTools(host string, tools []string) string {
	return problem(
		host+" lacks "+list(tools)+", which setup needs",
		"Install them there, usually with the coreutils package, then run setup again.",
	)
}

// ServerChanged says a file on the server changed between setup looking and
// changing it, so setup left it.
func ServerChanged(host string) string {
	return problem(
		"the key or redit on "+host+" changed while setup was running, so setup did not replace it",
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
		"the key or redit on "+host+" did not match what setup sent",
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
