package output

import (
	"errors"
	"testing"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/proto"
)

func TestHelper(t *testing.T) {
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
			HelperReady(23348),
			"Ready: redit-local is waiting for redit on port 23348. Leave it running while " +
				"you edit, and press Ctrl+C to stop it.",
		},
		{
			"opened",
			HelperOpened(hosts, "web1", "Notepad++"),
			"Opened hosts from web1 in Notepad++.",
		},
		{"opened without a host", HelperOpened(hosts, "", "Notepad"), "Opened hosts in Notepad."},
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
			"Problem: a program connected to redit-local without this computer's key, " +
				"and was refused. If it was redit on one of your servers, run redit-local setup for that server again.",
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
				"on port 23348: no buffer space. Start redit-local run again, and if it fails the same way, report it.",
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
				": it does not hold 64 hexadecimal digits. Run redit-local setup for your servers again; it makes a new key.",
		},
		{
			"old not removed",
			OldNotRemoved(`C:\s`, denied),
			`Problem: redit-local could not remove some old copies ` +
				`in C:\s: access is denied. Close them in your editor; redit-local tries again when it next starts.`,
		},
		{
			"no place",
			NoPlace(errors.New("$HOME is not defined")),
			"Problem: redit-local cannot find the folders for " +
				"its settings and copies: $HOME is not defined. Check that your user has a home folder, then start " +
				"redit-local run again.",
		},
		{
			"no command",
			LocalUsage(nil),
			"Problem: redit-local needs a command. Run redit-local run, which waits " +
				"for redit and opens files in your editor.",
		},
		{
			"unknown command",
			LocalUsage([]string{"setup"}),
			"Problem: redit-local does not know the command setup. " +
				"Run redit-local run, which waits for redit and opens files in your editor.",
		},
		{
			"kept after cancel",
			HelperKept(hosts, []string{dir + `\1\hosts`}, KeptCancelled),
			"Kept: hosts at " + dir +
				`\1\hosts, because the edit was cancelled. It is removed after 14 days.`,
		},
		{
			"kept after failure",
			HelperKept(hosts, []string{dir + `\1\hosts`}, KeptFailed),
			"Kept: hosts at " + dir +
				`\1\hosts, because the edit failed. It is removed after 14 days.`,
		},
		{
			"kept after a lost connection",
			HelperKept(hosts, []string{dir + `\1\hosts`}, KeptConnectionEnded),
			"Kept: hosts at " + dir + `\1\hosts, because the connection to redit ended. It is removed after 14 days.`,
		},
		{
			"kept after a stop",
			HelperKept(hosts, []string{dir + `\1\hosts`}, KeptStopped),
			"Kept: hosts at " + dir +
				`\1\hosts, because redit-local was stopped. It is removed after 14 days.`,
		},
		{
			"two kept",
			HelperKept([]string{"a", "b"}, []string{dir + `\1\a`, dir + `\2\b`}, KeptCancelled),
			"Kept: a at " + dir + `\1\a and b at ` + dir + `\2\b, because the edit was cancelled. They are removed ` +
				"after 14 days.",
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
				"connections: too many open files. Start redit-local run again, and if it fails the same way, report it.",
		},
		{
			"no redit built",
			NoReditBuilt(),
			"Problem: this redit-local was built without redit for Linux, so setup " +
				"cannot install it. Build redit-local with go run ./internal/dev dist, then run setup again.",
		},
		{
			"machine not supported",
			MachineNotSupported("web1", "armv7l"),
			"Problem: web1 runs on armv7l, and redit " +
				"is built for x86_64 and aarch64 Linux only. To ask for this processor, open an issue at " +
				"https://github.com/orderofdan/redit/issues.",
		},
		{
			"machine not said",
			MachineNotSupported("web1", ""),
			"Problem: web1 did not say which processor it has. " +
				"Run setup again, and if it fails the same way, report it at https://github.com/orderofdan/redit/issues.",
		},
		{
			"redit not read",
			ReditNotRead(errors.New("bad file")),
			"Problem: redit-local could not read the redit " +
				"built into it: bad file. Build redit-local again with go run ./internal/dev dist, then run setup again.",
		},
	}
	checkLines(t, tests)
}
