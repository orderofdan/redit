package output

import (
	"errors"
	"testing"
	"time"
)

// redit-local sessions' lines, each read whole (RD-70).
func TestSessionsLines(t *testing.T) {
	t.Parallel()
	began := time.Date(2026, 12, 24, 16, 32, 0, 0, time.Local)
	kept := []KeptSession{
		{
			Names: []string{"hosts", "motd"},
			Host:  "web1",
			Began: began,
			Why:   KeptCancelled,
			Known: true,
		},
		{Names: []string{"nginx.conf"}, Host: "web2", Began: began, Open: true},
		{Names: []string{"crontab"}, Began: began},
	}
	listed := Sessions(`C:\s`, kept)
	checkLines(t, []lineTest{
		{"none", Sessions(`C:\s`, nil)[0], `OK: no sessions are kept in C:\s.`},
		{
			"head",
			listed[0],
			`Kept: 3 sessions in C:\s, newest first. Open one's copies with redit-local sessions open NUMBER, or ` +
				"remove one with redit-local sessions remove NUMBER, or all with remove all.",
		},
		{
			"kept",
			listed[1],
			"1, hosts and motd from web1, began 24 December at 16:32; kept because the edit was cancelled.",
		},
		{"open", listed[2], "2, nginx.conf from web2, began 24 December at 16:32; open now."},
		{"from before", listed[3], "3, crontab, began 24 December at 16:32."},
		{
			"one",
			Sessions(`C:\s`, kept[:1])[0],
			`Kept: 1 session in C:\s, newest first. Open one's copies with redit-local sessions open NUMBER, or ` +
				"remove one with redit-local sessions remove NUMBER, or all with remove all.",
		},
		{
			"opened",
			SessionOpened([]string{"hosts"}, "Notepad++"),
			"Opened hosts in Notepad++. These are kept copies: Redit writes nothing from them, so copy what you " +
				"need into a file you open with redit. They are now kept for 14 more days.",
		},
		{
			"gone",
			SessionGone(2),
			"Problem: session 2 is gone; its folder was removed after the list was read. Run redit-local sessions " +
				"to list the others.",
		},
		{
			"not marked",
			SessionNotMarked(2, `C:\s\20261224-163200-aaaaaaaa`, errors.New("access is denied")),
			`Problem: session 2 was not opened, because redit-local could not write in ` +
				`C:\s\20261224-163200-aaaaaaaa: access is denied. Check that you can change that folder, then run ` +
				"redit-local sessions open 2 again.",
		},
		{
			"retention failed",
			SessionRetentionFailed(
				2,
				`C:\s\20261224-163200-aaaaaaaa`,
				errors.New("access is denied"),
			),
			`Problem: the editor started for session 2, but Redit could not extend its retention in ` +
				`C:\s\20261224-163200-aaaaaaaa: access is denied. Copy any edits you need before the session expires.`,
		},
		{
			"missing",
			SessionMissing([]string{"hosts"}, "/tmp/session"),
			"Problem: could not open hosts. Check the copies in /tmp/session.",
		},
		{
			"open now",
			SessionOpenNow(2),
			"Problem: session 2 is open now. Finish it in its SSH terminal first. If no redit-local run is " +
				"running, start one, which marks every session as no longer open.",
		},
		{
			"no copies",
			SessionNoCopies(2),
			"Problem: no copies could be opened for session 2. Run redit-local sessions and check the " +
				"session folder for files you need.",
		},
		{
			"not there",
			SessionNotThere(9, 3),
			"Problem: there is no session 9; 3 sessions kept. Run redit-local sessions to list them.",
		},
		{
			"not there, one",
			SessionNotThere(2, 1),
			"Problem: there is no session 2; 1 session kept. Run redit-local sessions to list them.",
		},
		{
			"remove one",
			ChangeRemoveSession(1, kept[0]),
			"Change: remove session 1, hosts and motd from web1, began 24 December at 16:32; kept because the " +
				"edit was cancelled, and its copies.",
		},
		{
			"remove all",
			ChangeRemoveAllSessions(2),
			"Change: remove the 2 sessions not open now, and their copies.",
		},
		{
			"remove the one",
			ChangeRemoveAllSessions(1),
			"Change: remove the 1 session not open now, and its copies.",
		},
		{"removed one", SessionsRemoved(1), "Removed: 1 session."},
		{"removed", SessionsRemoved(2), "Removed: 2 sessions."},
		{"declined", NothingRemoved(), "Kept: nothing was removed."},
		{
			"stopped",
			RemoveStopped("sessions"),
			"Cancelled: redit-local sessions stopped; nothing was removed.",
		},
		{"all open", SessionsAllOpen(), "OK: nothing was removed; every session is open now."},
		{
			"not read",
			FolderNotListed(`C:\s`, errors.New("access is denied")),
			`Problem: redit-local could not list C:\s (access is denied). Check that the folder is yours and you ` +
				"can read it, then try again.",
		},
		{
			"not removed",
			SessionsNotRemoved(`C:\s\x`, errors.New("access is denied")),
			`Problem: redit-local could not remove C:\s\x (access is denied). Close its copies in your editor, ` +
				"then try again.",
		},
		{
			"usage",
			SessionsUsage(),
			"Problem: redit-local sessions takes no argument, open NUMBER, remove NUMBER or remove all. Run " +
				"redit-local sessions to list the kept sessions with their numbers.",
		},
	})
}
