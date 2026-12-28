package output

import (
	"strconv"
	"time"
)

// A KeptSession is one kept session as redit-local sessions says it: its
// files' names, the server they came from, when it began, whether it is open
// now, and why its copies were kept, if known (RD-70).
type KeptSession struct {
	Names []string
	Host  string
	Began time.Time
	Open  bool
	Why   KeptBecause
	Known bool // Why is known: the session's folder said so
}

// sessionCount is a number of sessions, as "1 session" or "3 sessions".
func sessionCount(n int) string {
	if n == 1 {
		return "1 session"
	}
	return strconv.Itoa(n) + " sessions"
}

// noSessions says no sessions are kept in folder, as redit-local sessions
// and doctor say it.
func noSessions(folder string) string {
	return "OK: no sessions are kept in " + folder + "."
}

// Sessions lists the kept sessions, newest first, each on its own line with
// its number first, after a line that says how to open or remove one.
func Sessions(folder string, kept []KeptSession) []string {
	if len(kept) == 0 {
		return []string{noSessions(folder)}
	}
	lines := []string{
		"Kept: " + sessionCount(
			len(kept),
		) + " in " + folder + ", newest first. Open one's copies " +
			"with redit-local sessions open NUMBER, or remove one with redit-local sessions remove NUMBER, or all " +
			"with remove all.",
	}
	for i, k := range kept {
		lines = append(lines, strconv.Itoa(i+1)+", "+describeSession(k)+".")
	}
	return lines
}

// describeSession is a kept session in a few words: its files, their
// server, when it began, and whether it is open or why it was kept.
func describeSession(k KeptSession) string {
	text := List(
		k.Names,
	) + server(
		"from",
		k.Host,
	) + ", began " + k.Began.Local().
		Format("2 January at 15:04")
	switch {
	case k.Open:
		text += "; open now"
	case k.Known:
		text += "; kept because " + k.Why.text()
	}
	return text
}

// SessionOpened says the kept copies of a session opened in the editor,
// that redit writes nothing from them, and that they are kept 14 more days
// (RD-73).
func SessionOpened(names []string, editor string) string {
	return "Opened " + List(
		names,
	) + " in " + editor + ". These are kept copies: Redit writes nothing from them, " +
		"so copy what you need into a file you open with redit. They are now kept for 14 more days."
}

// SessionGone says a session's folder went after redit-local sessions read
// the list, as when redit-local run removes an old one (RD-93).
func SessionGone(number int) string {
	return problem(
		"session "+strconv.Itoa(number)+" is gone; its folder was removed after the list was read",
		"Run redit-local sessions to list the others.",
	)
}

// SessionNotMarked says a session's copies were not opened, because its
// folder could not note that they were opened again.
func SessionNotMarked(number int, dir string, err error) string {
	return problem(
		"session "+strconv.Itoa(
			number,
		)+" was not opened, because redit-local could not write in "+dir+": "+
			reason(
				err,
			),
		"Check that you can change that folder, then run redit-local sessions open "+strconv.Itoa(
			number,
		)+
			" again.",
	)
}

// SessionRetentionFailed reports a failure to extend the lifetime of copies already opened.
func SessionRetentionFailed(number int, dir string, err error) string {
	return problem("the editor started for session "+strconv.Itoa(number)+
		", but Redit could not extend its retention in "+dir+": "+reason(err),
		"Copy any edits you need before the session expires.")
}

// SessionMissing names the copies left out when only part of a session opened.
func SessionMissing(names []string, dir string) string {
	return problem("could not open "+List(names), "Check the copies in "+dir+".")
}

// SessionOpenNow says a session is open now, so redit-local sessions leaves
// it alone.
func SessionOpenNow(number int) string {
	return problem(
		"session "+strconv.Itoa(number)+" is open now",
		"Finish it in its SSH terminal first. If no redit-local run is running, start one, which marks every "+
			"session as no longer open.",
	)
}

// SessionNoCopies says a session's folder holds none of its copies.
func SessionNoCopies(number int) string {
	return problem("no copies could be opened for session "+strconv.Itoa(number),
		"Run redit-local sessions and check the session folder for files you need.")
}

// SessionNotThere says there is no session of that number.
func SessionNotThere(number, count int) string {
	return problem("there is no session "+strconv.Itoa(number)+"; "+sessionCount(count)+" kept",
		"Run redit-local sessions to list them.")
}

// ChangeRemoveSession is the question before a session's copies are
// removed.
func ChangeRemoveSession(number int, k KeptSession) string {
	return "Change: remove session " + strconv.Itoa(
		number,
	) + ", " + describeSession(
		k,
	) + ", and its copies."
}

// ChangeRemoveAllSessions is the question before the copies of every
// session not open now are removed.
func ChangeRemoveAllSessions(count int) string {
	if count == 1 {
		return "Change: remove the 1 session not open now, and its copies."
	}
	return "Change: remove the " + strconv.Itoa(count) + " sessions not open now, and their copies."
}

// SessionsRemoved says how many sessions were removed.
func SessionsRemoved(count int) string {
	return "Removed: " + sessionCount(count) + "."
}

// NothingRemoved says the user did not agree, so nothing was removed, as
// redit-local sessions and servers say it.
func NothingRemoved() string {
	return "Kept: nothing was removed."
}

// RemoveStopped says redit-local's command, sessions or servers, was stopped
// at its question.
func RemoveStopped(command string) string {
	return "Cancelled: redit-local " + command + " stopped; nothing was removed."
}

// SessionsAllOpen says remove all found only sessions open now.
func SessionsAllOpen() string {
	return "OK: nothing was removed; every session is open now."
}

// FolderNotListed says a folder of redit-local's, the sessions folder or the
// servers' keys, could not be listed.
func FolderNotListed(folder string, err error) string {
	return problem("redit-local could not list "+folder+" ("+reason(err)+")",
		"Check that the folder is yours and you can read it, then try again.")
}

// SessionsNotRemoved says redit-local could not remove a session's folder.
func SessionsNotRemoved(dir string, err error) string {
	return problem("redit-local could not remove "+dir+" ("+reason(err)+")",
		"Close its copies in your editor, then try again.")
}

// SessionsUsage says how to use redit-local sessions.
func SessionsUsage() string {
	return problem(
		"redit-local sessions takes no argument, open NUMBER, remove NUMBER or remove all",
		"Run redit-local sessions to list the kept sessions with their numbers.",
	)
}
