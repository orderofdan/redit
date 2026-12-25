package output

import (
	"errors"
	"testing"

	"github.com/orderofdan/redit/internal/proto"
)

func TestDoctor(t *testing.T) {
	t.Parallel()
	const settings = `C:\Users\u\AppData\Roaming\redit\settings.toml`
	checkLines(t, []lineTest{
		{
			"settings",
			DoctorSettings(settings, true),
			"OK: the settings in " + settings + " are valid.",
		},
		{
			"no settings", DoctorSettings(settings, false),
			"OK: there is no settings file at " + settings + ", so redit-local uses its defaults.",
		},
		{
			"editor",
			DoctorEditor("Notepad++", `C:\Program Files\Notepad++\notepad++.exe`),
			`OK: redit-local opens files in Notepad++, at C:\Program Files\Notepad++\notepad++.exe.`,
		},
		{"key", DoctorKey(`C:\k\key`), `OK: this computer's key is at C:\k\key.`},
		{"no sessions", DoctorSessions(`C:\s`, 0, 0), `OK: no sessions are kept in C:\s.`},
		{
			"one session",
			DoctorSessions(`C:\s`, 1, 3),
			`OK: 1 session is kept in C:\s, holding 3 bytes; redit-local sessions lists it, and redit-local run ` +
				`removes it 14 days after it was made or last opened again.`,
		},
		{
			"sessions",
			DoctorSessions(`C:\s`, 12, 5<<20+300<<10),
			`OK: 12 sessions are kept in C:\s, holding about 5 MiB; redit-local sessions lists them, and ` +
				`redit-local run removes each 14 days after it was made or last opened again.`,
		},
		{
			"sessions unreadable",
			DoctorSessionsUnreadable(`C:\s`, errors.New("access is denied")),
			`Problem: redit-local doctor could not read C:\s (access is denied). Check that it is a folder of yours ` +
				`that you may open.`,
		},

		{"helper", DoctorHelper(23348), "OK: redit-local run answers on port 23348."},
		{
			"helper not running", DoctorHelperNotRunning(23348),
			"Problem: redit-local run is not running: nothing answers on port 23348. " +
				"Start it in a window of its own with: redit-local run",
		},
		{
			"helper with another key", DoctorHelperWrongKey(23348),
			"Problem: the program on port 23348 does not hold this computer's key. " +
				"Stop it, and start redit-local run again in a window of its own.",
		},

		{
			"no servers",
			DoctorNoServers(`C:\Users\u\.ssh\config`),
			`Problem: no server is set up for Redit in C:\Users\u\.ssh\config. Run redit-local setup HOST ` +
				"for each server, where HOST is the name you type after ssh.",
		},
		{
			"forward",
			DoctorForward("web1", 23348),
			"OK: ssh web1 forwards this computer's socket to port 23348.",
		},
		{
			"no forward",
			DoctorNoForward("web1", 23348),
			"Problem: ssh web1 does not forward this computer's socket to port 23348; an earlier Host block " +
				"may set another forward, or the port has changed. Run: redit-local setup web1",
		},
		{
			"ssh failed", ResolveFailed("web1", "Bad configuration option: x"),
			"Problem: ssh could not read its settings for web1: Bad configuration option: x. " +
				"Check that ssh web1 works in this terminal.",
		},
		{
			"ssh failed silently",
			ResolveFailed("web1", ""),
			"Problem: ssh could not read its settings for web1. Check that ssh web1 works in this terminal.",
		},
		{
			"server ready",
			DoctorServerReady("web1"),
			"OK: web1 is set up for Redit; nothing needs to change.",
		},
		{
			"server needs setup", DoctorNeedsSetup("web1"),
			"Problem: web1 needs the changes above. Run: redit-local setup web1",
		},
		{
			"usage",
			DoctorUsage(),
			"Problem: doctor takes at most one server. Run redit-local doctor to check this computer, " +
				"or redit-local doctor HOST to check a server too.",
		},
		{
			"another version",
			DoctorHelperVersion(23348, &proto.VersionError{Ours: 1, Theirs: 2}),
			"Problem: redit-local run on port 23348 speaks protocol version 2 and this redit-local version 1. " +
				"Stop that redit-local run and start this one, or update the older of the two.",
		},
		{
			"port unknown",
			DoctorPortUnknown(settings),
			"Skipped: the checks of redit-local run and the servers' forwards, which need the port, until the " +
				"settings in " + settings + " are fixed.",
		},
		{
			"config unreadable",
			DoctorConfigUnreadable(`C:\Users\u\.ssh\config`, errors.New("access is denied")),
			`Problem: doctor cannot read the SSH config C:\Users\u\.ssh\config (access is denied). ` +
				"Check that you can open it, then run doctor again.",
		},
		{
			"cannot set up", DoctorCannotSetUp("web1"),
			"Problem: web1 needs a change setup cannot make. Do what the Skipped line above says.",
		},
		{
			"server skipped", DoctorServerSkipped("web1"),
			"Skipped: checking web1, until this computer's settings are fixed.",
		},
		{"cancelled", DoctorCancelled(), "Cancelled: doctor stopped; it changed nothing."},
		{"done", DoctorDone(0), "Done: every check is OK."},
		{"done, one", DoctorDone(1), "Done: one check found a problem, said above."},
		{"done, two", DoctorDone(2), "Done: 2 checks found problems, said above."},
	})
}
