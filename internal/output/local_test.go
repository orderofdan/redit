package output

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// windowsError is an error worded as Windows words its own: a sentence with
// a full stop, and %1 where the program goes.
type windowsError string

func (r windowsError) Error() string { return string(r) }

const errWin32 = windowsError("%1 is not a valid Win32 application.")

func TestLocal(t *testing.T) {
	t.Parallel()
	const file = `C:\Users\u\AppData\Roaming\redit\settings.toml`
	tests := []lineTest{
		{
			"unreadable",
			SettingsUnreadable(file, errors.New("access is denied")),
			"Problem: redit-local cannot read its " +
				`settings file ` + file + ` (access is denied). Check that you can open it, then start redit-local again.`,
		},
		{
			"not TOML",
			SettingsNotTOML(file, 3),
			"Problem: the settings file " + file + " is not valid TOML at line 3. " +
				"Fix that line; the settings are described at https://github.com/orderofdan/redit/blob/main/docs/SETTINGS.md",
		},
		{
			"unknown keys",
			SettingsUnknownKeys(
				file,
				[]string{"edtor", "extra"},
				[]string{"port", "editor", "editor_command", "several_files"},
			),
			"Problem: the settings file " + file +
				" has keys redit-local does not know: edtor and extra. Remove them or fix their spelling; the keys are port, " +
				"editor, editor_command and several_files, in lower case.",
		},
		{
			"wrong type",
			SettingsWrongType(file, "port", "text"),
			"Problem: the settings file " + file +
				" sets port to text. It must be a whole number from 1 to 65535.",
		},
		{
			"wrong command",
			SettingsWrongType(file, "editor_command", "text"),
			"Problem: the settings file " + file +
				" sets editor_command to text. It must be a list of text: the program, then its arguments.",
		},
		{
			"bad port",
			SettingsBadPort(file, "70000"),
			"Problem: the settings file " + file + " sets port to 70000, " +
				"which is not a port. Use a whole number from 1 to 65535; the default is 23348.",
		},
		{
			"several files as a number",
			SettingsWrongType(file, "several_files", "a whole number"),
			"Problem: the settings file " + file +
				` sets several_files to a whole number. It must be "tabs" or "windows", in quotes.`,
		},
		{
			"editor_waits as text",
			SettingsWrongType(file, "editor_waits", "text"),
			"Problem: the settings file " + file + " sets editor_waits to text. It must be true or false, without quotes.",
		},
		{
			"waits without a command",
			SettingsWaitsWithoutCommand(file),
			"Problem: the settings file " + file + " sets editor_waits without editor_command. Remove editor_waits; " +
				"it is for an editor given by editor_command, and the built-in editors know whether they wait.",
		},
		{
			"bad several files",
			SettingsBadWord(file, "several_files", "tab"),
			"Problem: the settings file " + file + ` sets several_files to "tab". Use "tabs", to open several ` +
				`files in one editor, or "windows", to open each in a window of its own.`,
		},
		{"both editors", SettingsBothEditors(file), "Problem: the settings file " + file +
			" sets both editor and editor_command. Keep one of them."},
		{
			"unknown rule",
			SettingsUnknownRule(file, "vi", []string{"notepad", "notepad++"}),
			"Problem: the settings file " +
				file + " names the editor rule vi, which redit-local does not have. The rules are notepad and notepad++; " +
				"run redit-local editor to choose an installed one, or set editor_command for another editor.",
		},
		{
			"no rules",
			SettingsUnknownRule(file, "", nil),
			"Problem: the settings file " + file + " names the editor rule " +
				"with no name, which redit-local does not have. There are no editor rules on this computer yet; " +
				"set editor_command to your editor's command instead.",
		},
		{"empty command", SettingsEmptyCommand(file), "Problem: the settings file " + file +
			" sets editor_command without a program. Put the program first in the list, then its arguments."},
		{
			"editor not found",
			EditorNotFound("Notepad++", `C:\Program Files\Notepad++\notepad++.exe`, file),
			"Problem: redit-local could not start Notepad++, because it cannot find " +
				`C:\Program Files\Notepad++\notepad++.exe. Install it there, choose another with redit-local editor, ` +
				"or set editor_command in " + file + ".",
		},
		{
			"not on PATH",
			EditorNotOnPath("gedit", file),
			"Problem: redit-local cannot find gedit on PATH. Install it, or give its full path in editor_command in " +
				file + ".",
		},
		{
			"editor not started",
			EditorNotStarted("gedit", "/usr/bin/gedit", file, &fs.PathError{
				Op: "fork/exec", Path: "/usr/bin/gedit",
				Err: errors.New("permission denied"),
			}),
			"Problem: redit-local could not start gedit from /usr/bin/gedit: permission denied. Check that program, " +
				"choose another with redit-local editor, or set editor_command in " + file + ".",
		},
		{
			"windows reason",
			EditorNotStarted(
				"ed",
				`C:\Tools\ed.exe`,
				file,
				errWin32,
			),
			`Problem: redit-local could not start ed from C:\Tools\ed.exe: C:\Tools\ed.exe is not a valid Win32 ` +
				"application. Check that program, choose another with redit-local editor, or set editor_command in " +
				file + ".",
		},
		{
			"not a program",
			EditorNotProgram(`C:\Tools\code.cmd`, file),
			`Problem: redit-local will not start C:\Tools\code.cmd as the editor, because only a program ending ` +
				"in .exe or .com can be given a file's name safely. Set editor_command in " + file +
				" to the editor's program ending in .exe.",
		},
		{
			"no editor",
			SettingsNoEditor("/home/u/.config/redit/settings.toml", false),
			"Problem: redit-local does not know which " +
				"editor to start. Set editor_command in /home/u/.config/redit/settings.toml to your editor's command, " +
				"for example: editor_command = ['gedit']. The settings are described at " +
				"https://github.com/orderofdan/redit/blob/main/docs/SETTINGS.md",
		},
		{
			"no editor, one to choose",
			SettingsNoEditor("/home/u/.config/redit/settings.toml", true),
			"Problem: redit-local does not know which editor to start. Choose one with redit-local editor, or set " +
				"editor_command in /home/u/.config/redit/settings.toml to your editor's command, for example: " +
				"editor_command = ['gedit']. The settings are described at " +
				"https://github.com/orderofdan/redit/blob/main/docs/SETTINGS.md",
		},
	}
	checkLines(t, tests)
}

// The log's lines, pinned, with errors wrapped as redit-local's are, so the
// file is said once.
func TestLogLines(t *testing.T) {
	t.Parallel()
	const file = "/s/redit-local.log"
	denied := fmt.Errorf(
		"make %s: %w",
		file,
		&fs.PathError{Op: "open", Path: file, Err: fs.ErrPermission},
	)
	checkLines(t, []lineTest{
		{
			"log line", LogLine("Saved a.conf.", time.Date(2026, 12, 21, 14, 5, 0, 0, time.UTC)),
			"Saved a.conf. At 14:05 on 21 December 2026.",
		},
		{
			"empty",
			LogEmpty(file),
			"Empty: redit-local run has written nothing to its log, /s/redit-local.log, yet.",
		},
		{
			"not written",
			LogNotWritten(file, denied),
			"Problem: redit-local run cannot write its log /s/redit-local.log: permission denied. " +
				"It goes on without the log; check that you can write to " + filepath.Dir(
				file,
			) + ".",
		},
		{
			"no place",
			LogNotWritten("", errors.New("$HOME is not defined")),
			"Problem: redit-local run cannot find where to keep its log: $HOME is not defined. " +
				"It goes on without the log; check that your user's folders are set, then start redit-local run again.",
		},
		{
			"started again",
			LogStartedAgain(file+".1", denied),
			"Problem: redit-local run could not move its old log lines to /s/redit-local.log.1: permission denied. " +
				"So the log started again here; check that you can replace /s/redit-local.log.1.",
		},
		{
			"unreadable", LogUnreadable("log", file, denied),
			"Problem: redit-local cannot read its log /s/redit-local.log: permission denied. " +
				"Check that you can read it, then run redit-local log again.",
		},
		{
			"no place to read", LogUnreadable("history", "", errors.New("$HOME is not defined")),
			"Problem: redit-local cannot find where its log is: $HOME is not defined. " +
				"Check that your user's folders are set, then run redit-local history again.",
		},
		{
			"a reason worded by Windows",
			LogStartedAgain(`C:\l.1`, &os.LinkError{
				Op:  "rename",
				Old: `C:\l`,
				New: `C:\l.1`,
				Err: windowsError(
					"The process cannot access the file because it is being used by another process.",
				),
			}),
			`Problem: redit-local run could not move its old log lines to C:\l.1: The process cannot access the file ` +
				`because it is being used by another process. So the log started again here; check that you can ` +
				`replace C:\l.1.`,
		},
		{
			"usage",
			TakesNothing("log"),
			"Problem: redit-local log takes nothing after it. Run redit-local log alone.",
		},
		{
			"history usage",
			TakesNothing("history"),
			"Problem: redit-local history takes nothing after it. Run redit-local history alone.",
		},
		{
			"no history",
			HistoryEmpty(file),
			"Empty: no session has ended in redit-local run's log, /s/redit-local.log, yet.",
		},
	})
}

// The notification lines, pinned.
func TestNotifyLines(t *testing.T) {
	t.Parallel()
	checkLines(t, []lineTest{
		{
			"failed",
			NotifyFailed(
				windowsError("Access is denied."),
				"check X, then start redit-local run again.",
			),
			"Problem: redit-local run cannot show notifications: Access is denied. Its lines still go to its window " +
				"and its log, which redit-local log says; check X, then start redit-local run again.",
		},
		{
			"Windows",
			NotifyFailed(windowsError("Element not found."), NotifyHintWindows),
			"Problem: redit-local run cannot show notifications: Element not found. Its lines still go to its " +
				"window and its log, which redit-local log says; check that Windows can show notifications and that " +
				"you can change your own registry settings, then start redit-local run again.",
		},
		{
			"macOS",
			NotifyFailed(errors.New("execution error"), NotifyHintMac),
			"Problem: redit-local run cannot show notifications: execution error. Its lines still go to its window " +
				"and its log, which redit-local log says; check in System Settings, Notifications, that Script " +
				"Editor or osascript may show notifications, then start redit-local run again.",
		},
		{
			"Linux",
			NotifyFailed(errors.New("couldn't determine address of session bus"), NotifyHintLinux),
			"Problem: redit-local run cannot show notifications: couldn't determine address of session bus. Its " +
				"lines still go to its window and its log, which redit-local log says; check that your desktop " +
				"shows notifications, then start redit-local run again.",
		},
		{
			"editor is a folder",
			EditorIsFolder(`C:\Tools\Editor`, "s.toml"),
			`Problem: C:\Tools\Editor is a folder, not a program. Set editor_command in s.toml to the editor's ` +
				"program, such as the one inside that folder.",
		},
		{
			"editor may not be run",
			EditorNotRunnable("/home/u/bin/my editor", "s.toml"),
			"Problem: /home/u/bin/my editor is a file you may not run as a program. Make it runnable with: chmod " +
				"+x '/home/u/bin/my editor', or set editor_command in s.toml to the editor's program.",
		},
		{
			"VS Code without cli.js",
			EditorNoVSCodeCLI(
				`C:\Users\u\AppData\Local\Programs\Microsoft VS Code\Code.exe`,
				"s.toml",
			),
			`Problem: Visual Studio Code at C:\Users\u\AppData\Local\Programs\Microsoft VS Code\Code.exe has no ` +
				`cli.js where its bin\code.cmd says. Update or reinstall Visual Studio Code, or choose another with ` +
				"redit-local editor, or set editor_command in s.toml.",
		},
		{
			"editor is an app",
			EditorIsApp("/Applications/TextEdit.app", "s.toml"),
			"Problem: /Applications/TextEdit.app is a macOS app, which redit-local cannot start directly. Set " +
				`editor_command in s.toml to ["open", "-a", "/Applications/TextEdit.app"], which opens the files in it.`,
		},
		{
			"an app with a quote",
			EditorIsApp("/Applications/Bob's Editor.app", "s.toml"),
			"Problem: /Applications/Bob's Editor.app is a macOS app, which redit-local cannot start directly. Set " +
				`editor_command in s.toml to ["open", "-a", "/Applications/Bob's Editor.app"], which opens the files ` +
				"in it.",
		},
		{
			"bad notifications",
			SettingsBadWord("s.toml", "notifications", "errors"),
			`Problem: the settings file s.toml sets notifications to "errors". Use "problems", to be told of problems ` +
				`only, "all", to hear every line of redit-local run, or "none".`,
		},
		{
			"bad stop",
			SettingsBadWord("s.toml", "stop", "later"),
			`Problem: the settings file s.toml sets stop to "later". Use "refuse", to stop only when no files are ` +
				`open, "wait", to stop once the open files are applied or cancelled, or "now", to stop at once ` +
				`and keep the edited copies.`,
		},
		{
			"bad login",
			SettingsBadWord("s.toml", "login", "minimized"),
			`Problem: the settings file s.toml sets login to "minimized". Use "hidden", to start redit-local run ` +
				`at login without a window, or "window", to start it in a window.`,
		},
	})
}
