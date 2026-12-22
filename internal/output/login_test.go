package output

import (
	"errors"
	"testing"
)

func TestLoginLines(t *testing.T) {
	t.Parallel()
	denied := errors.New("access is denied")
	checkLines(t, []lineTest{
		{
			"on, hidden",
			LoginOn(false, `C:\Users\u\AppData\Roaming\redit\settings.toml`, LoginWindowWindows),
			`Done: redit-local run starts when you log in, without a window. For a window, set login to "window" ` +
				`in C:\Users\u\AppData\Roaming\redit\settings.toml and run redit-local login on again. Run ` +
				"redit-local login off to undo this.",
		},
		{
			"on, in a window",
			LoginOn(true, "settings.toml", LoginWindowWindows),
			"Done: redit-local run starts when you log in, in a minimized window. Run redit-local login off " +
				"to undo this.",
		},
		{"off", LoginOff(true), "Removed: redit-local run no longer starts when you log in."},
		{
			"already off",
			LoginOff(false),
			"OK: redit-local run was not set to start when you log in.",
		},
		{
			"too long",
			LoginTooLong(`C:\long\redit-local.exe`, 260),
			`Problem: redit-local login on cannot start C:\long\redit-local.exe when you log in, because ` +
				"Windows starts only commands of at most 260 characters at login. Move redit-local to a folder " +
				"with a shorter path, then run redit-local login on again.",
		},
		{
			"not changed by on",
			LoginNotChanged(denied, true, LoginHintWindows),
			"Problem: redit-local could not change what starts when you log in: access is denied. Check that " +
				"you can change your own registry settings, then run redit-local login on again.",
		},
		{
			"not changed by off",
			LoginNotChanged(denied, false, LoginHintWindows),
			"Problem: redit-local could not change what starts when you log in: access is denied. Check that " +
				"you can change your own registry settings, then run redit-local login off again.",
		},
		{
			"on in Terminal",
			LoginOn(true, "settings.toml", LoginWindowMac),
			"Done: redit-local run starts when you log in, in a Terminal window, with Terminal in the " +
				"background. Run redit-local login off to undo this.",
		},
		{
			"not written on a Mac",
			LoginNotChanged(
				denied,
				true,
				LoginHintMac("/Users/u/Library/Application Support/redit"),
			),
			"Problem: redit-local could not change what starts when you log in: access is denied. Check that " +
				"you can write to ~/Library/LaunchAgents and to /Users/u/Library/Application Support/redit, then " +
				"run redit-local login on again.",
		},
		{
			"on in a terminal",
			LoginOn(true, "settings.toml", LoginWindowLinux),
			"Done: redit-local run starts when you log in, in a terminal window. Run redit-local login off " +
				"to undo this.",
		},
		{
			"not written on Linux",
			LoginNotChanged(denied, false, LoginHintLinux("/home/u/.config/autostart")),
			"Problem: redit-local could not change what starts when you log in: access is denied. Check that " +
				"you can write to /home/u/.config/autostart, then run redit-local login off again.",
		},
		{
			"no autostart folder",
			LoginNotChanged(denied, true, LoginHintLinux("")),
			"Problem: redit-local could not change what starts when you log in: access is denied. Check that " +
				"you can write to ~/.config/autostart, then run redit-local login on again.",
		},
		{
			"no terminal",
			LoginNoTerminal([]string{"xdg-terminal-exec", "gnome-terminal", "konsole"}),
			`Problem: redit-local login on found no terminal to start redit-local run in for login = "window": ` +
				"it looked for xdg-terminal-exec, gnome-terminal and konsole, and none is installed. Install " +
				`one, or set login to "hidden", then run redit-local login on again.`,
		},
		{
			"old Windows",
			LoginOldWindows(),
			"Problem: redit-local login needs Windows 11 24H2 or later; this Windows would start redit-local " +
				"at login in an ordinary window that takes the focus. Start redit-local run yourself in a " +
				"terminal for now.",
		},
		{"doctor, on", DoctorLogin(true), "OK: redit-local run starts when you log in."},
		{
			"doctor, off",
			DoctorLogin(false),
			"OK: redit-local run does not start when you log in; redit-local login on sets that up.",
		},
		{
			"doctor, stale",
			DoctorLoginStale(),
			"Problem: what starts redit-local run when you log in is not what redit-local login on sets up now, " +
				"for this copy of redit-local and its settings. Run redit-local login on again.",
		},
		{
			"doctor, switched off",
			DoctorLoginSwitchedOff(LoginSwitchWindows),
			"Problem: redit-local run is set to start when you log in, but Task Manager's Startup apps has it " +
				"switched off. Run redit-local login on to switch it on again, or redit-local login off to remove it.",
		},
		{
			"doctor, switched off on Linux",
			DoctorLoginSwitchedOff(LoginSwitchLinux),
			"Problem: redit-local run is set to start when you log in, but your desktop's startup applications has " +
				"it switched off. Run redit-local login on to switch it on again, or redit-local login off to remove it.",
		},
		{
			"doctor, switched off on macOS",
			DoctorLoginSwitchedOffMac(),
			"Problem: redit-local run is set to start when you log in, but it is switched off in System Settings, " +
				"General, Login Items, under Allow in the Background. Switch it on there, or run redit-local login " +
				"off to remove it.",
		},
		{
			"doctor, unreadable",
			DoctorLoginUnreadable(
				errors.New("read /home/u/.config/autostart/redit-local.desktop: permission denied"),
			),
			"Problem: doctor could not read what starts redit-local run when you log in: read " +
				"/home/u/.config/autostart/redit-local.desktop: permission denied. Check that you can read it, then " +
				"run redit-local login on.",
		},
		{
			"usage",
			LoginUsage(),
			"Problem: redit-local login needs on or off. Run redit-local login on to start redit-local run " +
				"when you log in, or redit-local login off to stop that.",
		},
		{
			"window not opened",
			WindowNotOpened(denied),
			"Problem: redit-local run could not open its window: access is denied. It runs without one; " +
				"redit-local log says its lines, and redit-local stop stops it.",
		},
	})
}
