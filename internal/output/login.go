package output

import "strings"

// The lines of redit-local login on and off, and of redit-local run when it
// cannot open the window that login = "window" asks for.

// loginUndo is how to undo redit-local login on.
const loginUndo = "Run redit-local login off to undo this."

// How redit-local run shows itself at login with login = "window" on each
// system, for LoginOn.
const (
	LoginWindowWindows = "in a minimized window"
	LoginWindowMac     = "in a Terminal window, with Terminal in the background"
	LoginWindowLinux   = "in a terminal window"
)

// LoginOn says redit-local run now starts when the user logs in, in a
// window, the way this system has it, or without one, as the login setting
// in settingsFile says. A changed setting takes login on again on macOS and
// Linux, where login on writes it into what starts at login, so the line
// says so everywhere.
func LoginOn(window bool, settingsFile, way string) string {
	if window {
		return "Done: redit-local run starts when you log in, " + way + ". " + loginUndo
	}
	return `Done: redit-local run starts when you log in, without a window. For a window, set login to "window" in ` +
		settingsFile + " and run redit-local login on again. " + loginUndo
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

// LoginHintWindows is what to check on Windows when what starts at login
// cannot be changed, for LoginNotChanged.
const LoginHintWindows = "Check that you can change your own registry settings"

// LoginHintMac is what to check on macOS when what starts at login cannot
// be changed: ~/Library/LaunchAgents, and folder, which holds the script
// for Terminal.
func LoginHintMac(folder string) string {
	return "Check that you can write to ~/Library/LaunchAgents and to " + folder
}

// LoginNotChanged says what starts at login could not be changed, and what
// to check; on says whether it was login on or login off.
func LoginNotChanged(err error, on bool, hint string) string {
	command := "redit-local login off"
	if on {
		command = "redit-local login on"
	}
	return problem(
		"redit-local could not change what starts when you log in: "+cause(err),
		hint+", then run "+command+" again.",
	)
}

// LoginHintLinux is what to check on Linux when what starts at login
// cannot be changed: the autostart folder, or where it usually is when
// folder is "", as when it could not be found.
func LoginHintLinux(folder string) string {
	if folder == "" {
		folder = "~/.config/autostart"
	}
	return "Check that you can write to " + folder
}

// LoginNoTerminal says login = "window" found none of the terminals it
// runs redit-local run in, named.
func LoginNoTerminal(names []string) string {
	return problem(
		`redit-local login on found no terminal to start redit-local run in for login = "window": it looked `+
			"for "+List(
			names,
		)+", and none is installed",
		`Install one, or set login to "hidden", then run redit-local login on again.`,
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

// DoctorLogin says whether redit-local run starts at login.
func DoctorLogin(on bool) string {
	if on {
		return "OK: redit-local run starts when you log in."
	}
	return "OK: redit-local run does not start when you log in; redit-local login on sets that up."
}

// DoctorLoginStale says what starts redit-local run at login is not what
// login on would set up now.
func DoctorLoginStale() string {
	return problem(
		"what starts redit-local run when you log in is not what redit-local login on sets up now, for this "+
			"copy of redit-local and its settings",
		"Run redit-local login on again.",
	)
}

// Where each system keeps the switch that turns a start at login off, for
// DoctorLoginSwitchedOff.
const (
	LoginSwitchWindows = "Task Manager's Startup apps"
	LoginSwitchLinux   = "your desktop's startup applications"
)

// DoctorLoginSwitchedOff says the start at login is switched off where the
// system keeps that switch, which login on switches on again.
func DoctorLoginSwitchedOff(where string) string {
	return problem(
		"redit-local run is set to start when you log in, but "+where+" has it switched off",
		"Run redit-local login on to switch it on again, or redit-local login off to remove it.",
	)
}

// DoctorLoginSwitchedOffMac says the start at login is switched off in
// macOS's Login Items, which login on cannot change, and where it is
// (RD-45).
func DoctorLoginSwitchedOffMac() string {
	return problem(
		"redit-local run is set to start when you log in, but it is switched off in System Settings, General, "+
			"Login Items, under Allow in the Background",
		"Switch it on there, or run redit-local login off to remove it.",
	)
}

// DoctorLoginUnreadable says doctor could not read what starts at login; err
// names the file or key.
func DoctorLoginUnreadable(err error) string {
	return problem(
		"doctor could not read what starts redit-local run when you log in: "+strings.TrimSuffix(
			err.Error(),
			".",
		),
		"Check that you can read it, then run redit-local login on.",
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
