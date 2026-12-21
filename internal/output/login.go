package output

// The lines of redit-local login on and off, and of redit-local run when it
// cannot open the window that login = "window" asks for.

// loginUndo is how to undo redit-local login on.
const loginUndo = "Run redit-local login off to undo this."

// LoginOn says redit-local run now starts when the user logs in, in a
// minimized window or without one, as the login setting in settingsFile
// says.
func LoginOn(window bool, settingsFile string) string {
	if window {
		return "Done: redit-local run starts when you log in, in a minimized window. " + loginUndo
	}
	return `Done: redit-local run starts when you log in, without a window. Set login to "window" in ` +
		settingsFile + " for a minimized window instead. " + loginUndo
}

// LoginOff says redit-local run no longer starts when the user logs in, or
// that it was not set to.
func LoginOff(wasOn bool) string {
	if wasOn {
		return "Removed: redit-local run no longer starts when you log in."
	}
	return "OK: redit-local run was not set to start when you log in."
}

// LoginTooLong says the command that starts redit-local run at login is
// longer than the system takes, because of where redit-local is.
func LoginTooLong(program string, limit int) string {
	atMost := "commands of at most " + itoa(limit) + " characters at login"
	return problem(
		"redit-local login on cannot start "+program+" when you log in, because Windows starts only "+atMost,
		"Move redit-local to a folder with a shorter path, then run redit-local login on again.",
	)
}

// LoginNotChanged says what starts at login could not be changed; on says
// whether it was login on or login off.
func LoginNotChanged(err error, on bool) string {
	command := "redit-local login off"
	if on {
		command = "redit-local login on"
	}
	return problem(
		"redit-local could not change what starts when you log in: "+cause(err),
		"Check that you can change your own registry settings, then run "+command+" again.",
	)
}

// LoginNotHere says redit-local login does not work on this system yet.
func LoginNotHere() string {
	return problem(
		"redit-local login does not work on this system yet",
		"Start redit-local run yourself for now.",
	)
}

// LoginOldWindows says redit-local login needs Windows 11 24H2 or later,
// which starts redit-local without a window of its own.
func LoginOldWindows() string {
	return problem(
		"redit-local login needs Windows 11 24H2 or later; this Windows would start redit-local at login "+
			"in an ordinary window that takes the focus",
		"Start redit-local run yourself in a terminal for now.",
	)
}

// LoginUsage says redit-local login needs on or off.
func LoginUsage() string {
	return problem(
		"redit-local login needs on or off",
		"Run redit-local login on to start redit-local run when you log in, or redit-local login off "+
			"to stop that.",
	)
}

// WindowNotOpened says redit-local run, started without a window as at login
// with login = "window", could not open one, and runs without it.
func WindowNotOpened(err error) string {
	return problem(
		"redit-local run could not open its window: "+cause(err),
		"It runs without one; redit-local log says its lines, and redit-local stop stops it.",
	)
}
