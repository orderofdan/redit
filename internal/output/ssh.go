package output

// The lines of redit-local ssh HOST.

// SSHUsage says redit-local ssh needs a server.
func SSHUsage() string {
	return problem(
		"redit-local ssh needs a server",
		"Run redit-local ssh HOST, with any ssh options before HOST and a command after it, as for ssh.",
	)
}

// SSHOwnTag says the user gave -P, which redit-local ssh sets itself.
func SSHOwnTag() string {
	return problem(
		"redit-local ssh sets ssh's -P itself, to skip setup's usual forward",
		"Leave -P out.",
	)
}

// SSHTooOld says an ssh on this computer does not know tags, which
// redit-local ssh needs, as setup does before it writes its Match line.
func SSHTooOld() string {
	return problem(
		"redit-local ssh needs OpenSSH 9.4 or later for every ssh on this computer, as setup does, and one is "+
			"older or did not say its version",
		"Update ssh, or connect with ssh HOST as before.",
	)
}

// SSHNotConnecting says the user gave an option that makes ssh do something
// other than connect.
func SSHNotConnecting() string {
	return problem(
		"redit-local ssh only connects, and -G, -O, -Q and -V make ssh do something else",
		"Run ssh itself for those.",
	)
}

// SSHNotSetUp says the SSH config has no forward of setup's for host.
func SSHNotSetUp(host string) string {
	return problem(
		"your SSH config has no lines of redit-local setup for "+host+", so redit-local ssh does not know "+
			"where redit's socket goes there",
		"Run redit-local setup "+host+" first.",
	)
}

// SSHOldLines says setup's lines for host are of the Host form, which
// redit-local ssh cannot skip.
func SSHOldLines(host string) string {
	return problem(
		"setup's lines for "+host+" in your SSH config are of the older kind, which redit-local ssh cannot skip",
		"Run redit-local setup "+host+" again to update them.",
	)
}

// SSHNotStarted says ssh could not be started.
func SSHNotStarted(err error) string {
	return problem(
		"redit-local could not start ssh: "+cause(err),
		"Check that ssh runs in this terminal.",
	)
}
