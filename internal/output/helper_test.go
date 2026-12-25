package output

import (
	"errors"
	"io/fs"
	"slices"
	"testing"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/proto"
)

func TestHelper(t *testing.T) {
	windowsCrash := uint32(0xC0000005) // an access violation
	t.Parallel()
	const (
		dir      = `C:\Users\u\AppData\Local\redit\sessions\20261219-153000-1a2b3c4d`
		settings = `C:\Users\u\AppData\Roaming\redit\settings.toml`
		key      = `C:\Users\u\AppData\Local\redit\key`
	)
	hosts := []string{"hosts"}
	denied := errors.New("access is denied")
	tests := []lineTest{
		{
			"ready",
			HelperReady(23348, true),
			"Ready: redit-local is waiting for redit on port 23348. Leave it running while " +
				"you edit, and press Ctrl+C or run redit-local stop to stop it.",
		},
		{
			"ready without a window",
			HelperReady(23348, false),
			"Ready: redit-local is waiting for redit on port 23348, without a window. Run redit-local stop " +
				"to stop it.",
		},
		{
			"opened",
			HelperOpened(hosts, "web1", "Notepad++"),
			"Opened hosts from web1 in Notepad++.",
		},
		{"opened without a host", HelperOpened(hosts, "", "Notepad"), "Opened hosts in Notepad."},
		{
			"editor failed",
			HelperEditorFailed(hosts, "web1", "Notepad++", 1),
			"Problem: Notepad++ ended with exit status 1, so redit-local did not apply hosts from web1. Press Enter " +
				"in the SSH terminal to apply what you saved, or C to cancel.",
		},
		{
			"editor failed, the largest status",
			HelperEditorFailed(hosts, "", "Notepad++", 255),
			"Problem: Notepad++ ended with exit status 255, so redit-local did not apply hosts. Press Enter " +
				"in the SSH terminal to apply what you saved, or C to cancel.",
		},
		{
			"editor failed, status 0",
			HelperEditorFailed(hosts, "", "Notepad++", 0),
			"Problem: Notepad++ ended unexpectedly, so redit-local did not apply hosts. Press Enter " +
				"in the SSH terminal to apply what you saved, or C to cancel.",
		},
		{
			"editor failed, status 256",
			HelperEditorFailed(hosts, "", "Notepad++", 256),
			"Problem: Notepad++ ended unexpectedly, so redit-local did not apply hosts. Press Enter " +
				"in the SSH terminal to apply what you saved, or C to cancel.",
		},
		{
			"editor failed, status -1",
			HelperEditorFailed(hosts, "", "Notepad++", -1),
			"Problem: Notepad++ ended unexpectedly, so redit-local did not apply hosts. Press Enter " +
				"in the SSH terminal to apply what you saved, or C to cancel.",
		},
		{
			"editor failed, a Windows crash",
			HelperEditorFailed(
				hosts,
				"",
				"Notepad++",
				int(windowsCrash),
			), // as ExitCode gives it on 64 bits
			"Problem: Notepad++ ended unexpectedly, so redit-local did not apply hosts. Press Enter " +
				"in the SSH terminal to apply what you saved, or C to cancel.",
		},
		{
			"runs elsewhere",
			HelperRunsElsewhere(23348, 23400),
			"Problem: redit-local run is already running, on port 23348, which it started with before the port " +
				"setting became 23400. Stop it with redit-local stop, then start redit-local run again.",
		},
		{
			"accept failing",
			AcceptFailing(errors.New("too many open files")),
			"Problem: redit-local cannot take a connection for now: too many open files. It tries again; if this " +
				"goes on, close other programs or restart redit-local run.",
		},
		{"saved", HelperFinished(hosts, "web1", true), "Saved hosts on web1."},
		{"unchanged", HelperFinished(hosts, "web1", false), "Unchanged: hosts on web1."},
		{
			"not removed",
			HelperNotRemoved(hosts, dir, denied),
			"Problem: redit-local could not remove the copy of " +
				"hosts in " + dir + ": access is denied. Close it in your editor; redit-local removes it after 14 days.",
		},
		{
			"not opened",
			HelperNotOpened(hosts, `C:\s`, denied),
			`Problem: redit-local could not make its copy of ` +
				`hosts in C:\s: access is denied. Check that you can write to that folder, then run redit again.`,
		},
		{
			"wrong key",
			HelperWrongKey(),
			"Problem: a program connected to redit-local without a key it keeps, " +
				"and was refused. If it was redit on one of your servers, run redit-local setup for that server again.",
		},
		{
			"no server key",
			HelperNoServerKey(hosts, "web1"),
			"Problem: a server that says it is web1 asked to open hosts with this computer's own key, which servers " +
				"no longer hold, so redit-local opened nothing. Run redit-local setup for that server again; it gives " +
				"the server a key of its own.",
		},
		{
			"no server key, no host",
			HelperNoServerKey(hosts, ""),
			"Problem: a server asked to open hosts with this computer's own key, which servers no longer hold, so " +
				"redit-local opened nothing. Run redit-local setup for that server again; it gives the server a key of " +
				"its own.",
		},
		{
			"server key shared",
			ServerKeyUnusable(`C:\r\servers\0123456789abcdef.key`, true, errors.New("shared")),
			`Problem: redit-local cannot use the server key C:\r\servers\0123456789abcdef.key: other users can ` +
				`read it. Delete it, then run redit-local setup for that server again, which gives it a new key.`,
		},
		{
			"server key broken",
			ServerKeyUnusable(
				`C:\r\servers\0123456789abcdef.key`,
				false,
				errors.New("it is not a file"),
			),
			`Problem: redit-local cannot use the server key C:\r\servers\0123456789abcdef.key: it is not a file. ` +
				`Delete it, then run redit-local setup for that server again, which gives it a new key.`,
		},
		{
			"older redit",
			HelperVersion(&proto.VersionError{Ours: 2, Theirs: 1}),
			"Problem: redit on a server speaks " +
				"protocol version 1 and redit-local version 2. Update redit on that server.",
		},
		{
			"older helper",
			HelperVersion(&proto.VersionError{Ours: 1, Theirs: 2}),
			"Problem: redit on a server speaks " +
				"protocol version 2 and redit-local version 1. Update redit-local on this computer.",
		},
		{
			"port in use",
			PortInUse(23348, settings),
			"Problem: another program is using port 23348, perhaps another " +
				"redit-local run. Stop that program, or set port in " + settings + " to another port and run " +
				"redit-local setup again for each server.",
		},
		{
			"port reserved",
			PortReserved(23348, settings),
			"Problem: Windows reserves port 23348, usually for Hyper-V " +
				"or WSL, so redit-local cannot use it. Run netsh interface ipv4 show excludedportrange protocol=tcp to " +
				"see the reserved ranges, then set port in " + settings + " to a port outside them and run redit-local " +
				"setup again for each server.",
		},
		{
			"listen failed",
			ListenFailed(23348, errors.New("no buffer space")),
			"Problem: redit-local could not listen " +
				"on port 23348: no buffer space. Start redit-local run again, and if it fails the same way, report it at https://github.com/orderofdan/redit/issues.",
		},
		{
			"no key",
			LocalKeyMissing(key),
			"Problem: redit-local has no key at " + key + ". Run redit-local setup for " +
				"a server first; it makes the key.",
		},
		{
			"bad key",
			LocalKeyNotValid(key, proto.ErrKeyFormat),
			"Problem: redit-local cannot use its key at " + key +
				": it does not hold 64 hexadecimal digits. Run redit-local setup for one of your servers; it makes a new key.",
		},
		{
			"old not removed",
			OldNotRemoved(`C:\s`, denied),
			`Problem: redit-local could not remove some old copies ` +
				`in C:\s: access is denied. Close them in your editor; redit-local tries again within an hour while it runs, ` +
				`and when it next starts.`,
		},
		{
			"no place",
			NoPlace(errors.New("$HOME is not defined")),
			"Problem: redit-local cannot find the folders for " +
				"its settings and copies: $HOME is not defined. Check that your user has a home folder, then try again.",
		},
		{
			"sessions lock failed",
			SessionsLockFailed(`C:\s\.run.lock`, `C:\s`, errors.New("access is denied")),
			`Problem: redit-local could not lock C:\s\.run.lock (access is denied). Check that you can change ` +
				`C:\s, then start redit-local run again.`,
		},
		{
			"folder taken",
			HelperFolderTaken(`C:\s`),
			`Problem: another redit-local run already serves C:\s. Stop it with redit-local stop, then start ` +
				"redit-local run again.",
		},
		{
			"kept after cancel",
			HelperKept(hosts, []string{dir + `\1\hosts`}, KeptCancelled),
			"Kept: hosts at " + dir +
				`\1\hosts, because the edit was cancelled. It is removed after 14 days; redit-local sessions lists it.`,
		},
		{
			"kept after failure",
			HelperKept(hosts, []string{dir + `\1\hosts`}, KeptFailed),
			"Kept: hosts at " + dir +
				`\1\hosts, because the edit failed. It is removed after 14 days; redit-local sessions lists it.`,
		},
		{
			"kept after a lost connection",
			HelperKept(hosts, []string{dir + `\1\hosts`}, KeptConnectionEnded),
			"Kept: hosts at " + dir + `\1\hosts, because the connection to redit ended. It is removed after 14 days; redit-local sessions lists it.`,
		},
		{
			"kept after a stop",
			HelperKept(hosts, []string{dir + `\1\hosts`}, KeptStopped),
			"Kept: hosts at " + dir +
				`\1\hosts, because redit-local was stopped. It is removed after 14 days; redit-local sessions lists it.`,
		},
		{
			"kept when not every window opened",
			HelperKept([]string{"a", "b"}, []string{dir + `\1\a`, dir + `\2\b`}, KeptNotAllOpened),
			"Kept: a at " + dir + `\1\a and b at ` + dir + `\2\b, because not every window opened, so Redit ` +
				"writes nothing from them. They are removed after 14 days; redit-local sessions lists them.",
		},
		{
			"too much together",
			HelperTooMuch([]string{"a", "b"}),
			"Problem: your edited copies of a and b are larger than 40 MiB together. Make them smaller in your " +
				"editor, then press Enter in the SSH terminal again.",
		},
		{
			"two kept",
			HelperKept([]string{"a", "b"}, []string{dir + `\1\a`, dir + `\2\b`}, KeptCancelled),
			"Kept: a at " + dir + `\1\a and b at ` + dir + `\2\b, because the edit was cancelled. They are removed ` +
				"after 14 days; redit-local sessions lists them.",
		},
		{
			"not read",
			HelperNotRead("hosts", dir+`\1\hosts`, denied),
			"Problem: redit-local could not read your " +
				"edited copy of hosts at " + dir + `\1\hosts: access is denied. Check that your editor saved it, then ` +
				"press Enter in the SSH terminal again.",
		},
		{
			"too large to read",
			HelperNotRead("hosts", dir+`\1\hosts`, core.ErrTooLarge),
			"Problem: your edited " +
				"copy of hosts at " + dir + `\1\hosts is larger than 8 MiB. Make it smaller in your editor, then press ` +
				"Enter in the SSH terminal again.",
		},
		{
			"privileged port",
			PortPrivileged(80, settings),
			"Problem: port 80 needs administrator rights on this " +
				"computer, so redit-local cannot use it. Set port in " + settings + " to a port from 1024 up, then run " +
				"redit-local setup again for each server.",
		},
		{
			"accept failed",
			AcceptFailed(errors.New("too many open files")),
			"Problem: redit-local stopped taking " +
				"connections: too many open files. Start redit-local run again, and if it fails the same way, report it at https://github.com/orderofdan/redit/issues.",
		},
		{
			"system editor",
			HelperSystemEditor("Notepad", `C:\s.toml`, "", true),
			"Default: redit-local opens files in Notepad, as no editor is chosen. " +
				`Choose another with redit-local editor, or set editor_command in C:\s.toml.`,
		},
		{
			"system editor with a note, no rules",
			HelperSystemEditor("the default text editor", "/s.toml", "Mind TextEdit.", false),
			"Default: redit-local opens files in the default text editor, as no editor is chosen. " +
				"Set editor_command in /s.toml to use another. Mind TextEdit.",
		},
		{
			"local key not private",
			LocalKeyNotPrivate(`C:\Users\u\AppData\Local\redit\key`),
			`Problem: this computer's key C:\Users\u\AppData\Local\redit\key is not private to you: other users ` +
				"can read it. Run redit-local setup for one of your servers, which offers to make it private, keeping " +
				"the key.",
		},
		{
			"no command",
			LocalUsage(nil),
			"Problem: redit-local needs a command. Run redit-local setup HOST, which prepares a server for Redit, " +
				"redit-local editor, which chooses your editor, redit-local run, which waits for redit and opens files " +
				"in your editor, redit-local doctor, which checks that everything is in place, redit-local " +
				"sessions, which lists the copies kept from sessions, redit-local servers, which lists the servers " +
				"this computer keeps keys for, redit-local history, which says how the " +
				"latest sessions ended, redit-local log, " +
				"which says the latest lines of redit-local run, redit-local stop, which stops redit-local run, " +
				"redit-local login on, which starts redit-local run when you log in, redit-local ssh HOST, which " +
				"connects as ssh does and gives each connection a socket of its own, or redit-local version, which " +
				"says which build this is.",
		},
		{
			"unknown command",
			LocalUsage([]string{"check"}),
			"Problem: redit-local does not know the command check. Run redit-local setup HOST, which prepares a " +
				"server for Redit, redit-local editor, which chooses your editor, redit-local run, which waits for " +
				"redit and opens files in your editor, redit-local doctor, which checks that everything is in place, " +
				"redit-local sessions, which lists the copies kept from sessions, redit-local servers, which lists " +
				"the servers this computer keeps keys for, redit-local history, which says how " +
				"the latest sessions ended, redit-local log, which says the latest lines of redit-local run, redit-local stop, which stops " +
				"redit-local run, redit-local login on, which starts redit-local run when you log in, redit-local " +
				"ssh HOST, which connects as ssh does and gives each connection a socket of its own, or redit-local " +
				"version, which says which build this is.",
		},
	}
	checkLines(t, tests)
}

// The list of editors: a Choose line, which names the user's own command or
// a choice not installed, then each editor on its own line with its number,
// marked when it is chosen or used by default.
func TestChooseEditor(t *testing.T) {
	t.Parallel()
	both := []string{"Notepad", "Notepad++"}
	head := "Choose: the editor redit-local opens files in."
	tests := []struct {
		name string
		got  []string
		want []string
	}{
		{
			"none chosen",
			ChooseEditor(both, EditorNow{}),
			[]string{head, "1, Notepad.", "2, Notepad++."},
		},
		{
			"one chosen", ChooseEditor(both, EditorNow{Chosen: "Notepad++"}),
			[]string{head, "1, Notepad.", "2, Notepad++, chosen now."},
		},
		{
			"the default", ChooseEditor(both, EditorNow{Default: "Notepad"}),
			[]string{head, "1, Notepad, used now by default.", "2, Notepad++."},
		},
		{
			"the system's default, not listed",
			ChooseEditor([]string{"Visual Studio Code"}, EditorNow{System: "TextEdit"}),
			[]string{
				"Choose: the editor redit-local opens files in; the system's default, TextEdit, is used now.",
				"1, Visual Studio Code.",
			},
		},
		{
			"own command",
			ChooseEditor(both[:1], EditorNow{Own: "MyEditor"}),
			[]string{
				"Choose: the editor redit-local opens files in; your own command, MyEditor, is chosen now.",
				"1, Notepad.",
			},
		},
		{
			"a choice not installed",
			ChooseEditor(both[:1], EditorNow{Missing: "Notepad++"}),
			[]string{
				"Choose: the editor redit-local opens files in; your choice, Notepad++, is not installed on this computer.",
				"1, Notepad.",
			},
		},
	}
	for _, tt := range tests {
		if !slices.Equal(tt.got, tt.want) {
			t.Errorf("%s: got %q, want %q", tt.name, tt.got, tt.want)
		}
		for _, line := range tt.got {
			checkSpoken(t, line)
		}
	}
}

// The question about the editor, and what happened.
func TestEditorChoice(t *testing.T) {
	t.Parallel()
	settings := `C:\Users\u\AppData\Roaming\redit\settings.toml`
	checkLines(t, []lineTest{
		{
			"ask",
			AskEditor(),
			"Which editor? Type its number and press Enter, or press Enter alone to keep the one used now.",
		},
		{
			"saved",
			EditorSaved("Notepad++", settings),
			"Saved Notepad++ as your editor, in " + settings + ". If redit-local run is running, stop it and start it again.",
		},
		{"kept", EditorKept(), "Kept: the editor is as it was."},
		{"cancelled", EditorCancelled(), "Cancelled: the editor is as it was."},
		{
			"own only",
			EditorOwnOnly("gedit"),
			"Kept: your own command, gedit, is the editor; redit-local knows no other editor on this computer.",
		},
		{
			"not saved",
			EditorNotSaved(
				settings,
				&fs.PathError{Op: "open", Path: settings, Err: fs.ErrPermission},
			),
			"Problem: redit-local could not save your editor in " + settings + ": permission denied. Check that you " +
				"can write to that folder, then choose again with redit-local editor.",
		},
		{
			"none found",
			NoEditorsFound("/home/u/.config/redit/settings.toml"),
			"Problem: redit-local found no editor it knows how to start on this computer. Set editor_command in " +
				"/home/u/.config/redit/settings.toml to your editor's command, for example: editor_command = ['gedit']. " +
				"The settings are described at https://github.com/orderofdan/redit/blob/main/docs/SETTINGS.md",
		},
	})
}

// IsSessionEnd takes the lines a session ends with, and no other line the
// helper says (RD-71).
func TestIsSessionEnd(t *testing.T) {
	t.Parallel()
	for _, line := range []string{
		HelperFinished([]string{"hosts"}, "web1", true),
		HelperFinished([]string{"hosts"}, "web1", false),
		HelperKept([]string{"hosts"}, []string{`C:\s\1\hosts`}, KeptCancelled),
	} {
		if !IsSessionEnd(line) {
			t.Errorf("%q is not taken as a session's end", line)
		}
	}
	names, err := []string{"hosts"}, errors.New("denied")
	for _, line := range []string{
		HelperSystemEditor("Notepad", "s.toml", "", true),
		HelperReady(23400, true),
		HelperReady(23400, false),
		HelperOpened(names, "web1", "Notepad"),
		HelperEditorFailed(names, "web1", "Notepad", 1),
		HelperNotRemoved(names, `C:\s\1`, err),
		HelperNotOpened(names, `C:\s`, err),
		HelperNotRead("hosts", `C:\s\1\hosts`, err),
		HelperTooMuch(names),
		HelperWrongKey(),
		HelperNoServerKey(names, "web1"),
		ServerKeyUnusable(`C:\k`, true, err),
		HelperRunsElsewhere(23401, 23400),
		AcceptFailing(err),
		OldNotRemoved(`C:\s`, err),
		HelperStopping(names, true),
		HelperStopping(nil, false),
		StopWaiting(names),
		HelperHasStopped(),
		HelperNotOpenedStopping(names, "web1"),
		HelperNotOpenedTooMany(names, "web1", 8),
		HelperNotOpenedDropped(names, "web1", 100, `C:\s`),
		HelperNotOpenedTooFast(names, "web1", 20),
		HelperStopRefused(),
		StopFileNotWritten(`C:\stop`, err, "hint"),
		LogNotWritten(`C:\log`, err),
		LogStartedAgain(`C:\log.1`, err),
		NotifyFailed(err, "hint"),
		WindowNotOpened(err),
	} {
		if IsSessionEnd(line) {
			t.Errorf("%q is taken as a session's end", line)
		}
	}
}
