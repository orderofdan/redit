package output

import (
	"strconv"
	"time"
)

// A KeptServer is a server whose own key this computer keeps, as
// redit-local servers says it: the name setup was given, when its oldest
// key was kept, how many of its keys redit-local uses, and the files of
// those it does not, as other users can read them (RD-99).
type KeptServer struct {
	Host     string
	Since    time.Time
	Keys     int
	Unusable []string
}

// keyCount is a number of keys, as "the key" or "the 2 keys".
func keyCount(n int) string {
	if n == 1 {
		return "the key"
	}
	return "the " + strconv.Itoa(n) + " keys"
}

// untilSetup says what removing a server's keys does to host.
func untilSetup(host string) string {
	return host + " opens nothing on this computer until redit-local setup " + host + " gives it a new one"
}

// listServers is the next step that lists the servers.
const listServers = "Run redit-local servers to list the servers this computer keeps keys for."

// Servers lists the servers whose keys this computer keeps, each on its own
// line, after a line that says how to remove one's, with a line after a
// server for each of its keys redit-local does not use.
func Servers(folder string, kept []KeptServer) []string {
	if len(kept) == 0 {
		return []string{"OK: no server's key is kept in " + folder + "."}
	}
	count := "1 server"
	if len(kept) > 1 {
		count = strconv.Itoa(len(kept)) + " servers"
	}
	lines := []string{
		"Kept: keys for " + count + " in " + folder + ". Remove a server's keys with redit-local servers " +
			"remove HOST; then " + untilSetup(
			"HOST",
		) + ".",
	}
	for _, s := range kept {
		text := s.Host
		if total := s.Keys + len(s.Unusable); total > 1 {
			text += ", " + strconv.Itoa(total) + " keys"
		}
		lines = append(lines, text+", kept since "+s.Since.Local().Format("2 January 2006")+".")
		for _, file := range s.Unusable {
			lines = append(lines, "Skipped: the key kept for "+s.Host+" in "+file+
				", because other users can read it; redit-local does not use it. Delete "+file+".")
		}
	}
	return lines
}

// ChangeRemoveServer is the question before a server's keys are removed.
func ChangeRemoveServer(s KeptServer) string {
	return "Change: remove " + keyCount(
		s.Keys+len(s.Unusable),
	) + " this computer keeps for " + s.Host +
		", so " + untilSetup(
		s.Host,
	) + "."
}

// ServerRemoved says a server's keys were removed.
func ServerRemoved(host string, count int) string {
	return "Removed: " + keyCount(count) + " for " + host + ". " + untilSetup(host) + "."
}

// ServerPartlyRemoved says some of a server's keys were removed, before the
// problems that say which were not.
func ServerPartlyRemoved(host string, removed, total int) string {
	return "Removed: " + strconv.Itoa(
		removed,
	) + " of the " + strconv.Itoa(
		total,
	) + " keys for " + host + "."
}

// stillOpens says what a key that was not removed lets host do.
func stillOpens(host string) string {
	return host + " can still open files on this computer"
}

// removeAgain is the command that tries the removal again.
func removeAgain(host string) string {
	return "redit-local servers remove " + host
}

// ServerKeyNotRemoved says a server's key file could not be removed, and
// whether the server can still open files with it.
func ServerKeyNotRemoved(host, file string, usable bool, err error) string {
	what := "redit-local could not remove " + file + " (" + reason(err) + ")"
	if usable {
		what += ", so " + stillOpens(host)
	}
	return problem(what, "Check that the file is yours, then run "+removeAgain(host)+" again.")
}

// ServerLockHeld says servers remove removed nothing, as a setup for the
// same server, or another servers remove, holds its setup lock (RD-101).
func ServerLockHeld(host string) string {
	return problem(
		lockHolders(host)+", so nothing was removed and "+stillOpens(host),
		"Let it finish, or stop it with Ctrl+C in its terminal, then run "+removeAgain(
			host,
		)+" again.",
	)
}

// ServerLockFailed says servers remove could not take the server's setup
// lock, so it removed nothing (RD-101).
func ServerLockFailed(host, file string, err error) string {
	return problem(
		"redit-local could not lock "+file+" ("+reason(err)+"), so nothing was removed and "+
			stillOpens(host),
		lockNotTaken(removeAgain(host)),
	)
}

// ServerNotKept says this computer keeps no key for the host it was given.
func ServerNotKept(host string) string {
	return problem("this computer keeps no key for "+quoteName(host), listServers)
}

// ServersUsage says how to use redit-local servers.
func ServersUsage() string {
	return problem("redit-local servers takes no argument, or remove HOST", listServers)
}
