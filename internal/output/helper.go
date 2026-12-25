package output

import (
	"errors"
	"strconv"
	"strings"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/proto"
)

// The lines redit-local run prints while it serves redit's sessions.

// The next steps several of the helper's problems share.
const (
	startAgain    = "Start redit-local run again, and if it fails the same way, " + reportIssue
	setupEachTime = "run redit-local setup again for each server."
)

// HelperSystemEditor says which editor redit-local opens files in when none
// is chosen, the system's own for text, and how to choose another: with
// redit-local editor where it knows editors, else with editor_command; with
// any note about that editor.
func HelperSystemEditor(editor, settingsFile, note string, canChoose bool) string {
	next := " Set editor_command in " + settingsFile + " to use another."
	if canChoose {
		next = " Choose another with redit-local editor, or set editor_command in " + settingsFile + "."
	}
	line := "Default: redit-local opens files in " + editor + ", as no editor is chosen." + next
	if note != "" {
		line += " " + note
	}
	return line
}

// HelperReady says the helper is listening, and how to stop it: in a
// terminal with Ctrl+C, and without one, as when it was started without a
// window, with redit-local stop.
func HelperReady(port int, terminal bool) string {
	ready := "Ready: redit-local is waiting for redit on port " + itoa(port)
	if !terminal {
		return ready + ", without a window. Run redit-local stop to stop it."
	}
	return ready + ". Leave it running while you edit, and press Ctrl+C or run redit-local stop to stop it."
}

// HelperOpened says which files from which server opened in which editor.
func HelperOpened(names []string, host, editor string) string {
	return "Opened " + List(names) + server("from", host) + " in " + editor + "."
}

// HelperEditorFailed says an editor that waits ended with an exit status
// other than 0, so closing it did not apply, and the question in the SSH
// terminal decides (RD-63). A status outside 0 to 255, such as a Windows
// crash's ten-digit code, or none, is said as ending unexpectedly.
func HelperEditorFailed(names []string, host, editor string, status int) string {
	how := "unexpectedly"
	if status > 0 && status < 256 {
		how = "with exit status " + strconv.Itoa(status)
	}
	return problem(
		editor+" ended "+how+", so redit-local did not apply "+List(names)+server("from", host),
		"Press Enter in the SSH terminal to apply what you saved, or C to cancel.",
	)
}

// How a session's end begins, in HelperFinished and HelperKept, which
// IsSessionEnd finds in the helper's log (RD-71).
const (
	endSaved     = "Saved "
	endUnchanged = "Unchanged: "
	endKept      = "Kept: "
)

// HelperFinished says a session ended with the files saved or unchanged, and
// its copies are removed.
func HelperFinished(names []string, host string, saved bool) string {
	if saved {
		return endSaved + List(names) + server("on", host) + "."
	}
	return endUnchanged + List(names) + server("on", host) + "."
}

// IsSessionEnd says whether a line of the helper's log is a session's end,
// for redit-local history (RD-71). No other line the helper says begins with
// these words, which TestIsSessionEnd checks.
func IsSessionEnd(line string) bool {
	return strings.HasPrefix(line, endSaved) || strings.HasPrefix(line, endUnchanged) ||
		strings.HasPrefix(line, endKept)
}

// KeptBecause is why a session's edited copies are kept.
type KeptBecause int

// The reasons a session's copies are kept.
const (
	KeptConnectionEnded KeptBecause = iota
	KeptCancelled
	KeptFailed
	KeptStopped
	KeptNotAllOpened
)

func (why KeptBecause) text() string {
	switch why {
	case KeptCancelled:
		return "the edit was cancelled"
	case KeptFailed:
		return "the edit failed"
	case KeptStopped:
		return "redit-local was stopped"
	case KeptNotAllOpened:
		return "not every window opened, so redit writes nothing from them"
	default:
		return "the connection to redit ended"
	}
}

// HelperKept says where each edited copy stays, by its full path, and why.
func HelperKept(names, files []string, why KeptBecause) string {
	places := make([]string, len(names))
	for i, name := range names {
		places[i] = name + " at " + files[i]
	}
	pronoun, them := "It is", "it"
	if len(names) > 1 {
		pronoun, them = "They are", "them"
	}
	return endKept + List(
		places,
	) + ", because " + why.text() + ". " + pronoun + " removed after 14 days; redit-local sessions lists " +
		them + "."
}

// HelperNotRemoved says the copies of a finished session could not be removed.
func HelperNotRemoved(names []string, dir string, err error) string {
	return problem(
		"redit-local could not remove the copy of "+List(names)+" in "+dir+": "+reason(err),
		"Close it in your editor; redit-local removes it after 14 days.",
	)
}

// HelperNotOpened says the helper could not make its copies of the files.
func HelperNotOpened(names []string, root string, err error) string {
	return problem(
		"redit-local could not make its copy of "+List(names)+" in "+root+": "+reason(err),
		"Check that you can write to that folder, then run redit again.",
	)
}

// HelperNotRead says the helper could not read an edited copy to send it,
// and how to go on: redit asks again.
func HelperNotRead(name, file string, err error) string {
	if errors.Is(err, core.ErrTooLarge) {
		return "Problem: your edited copy of " + name + " at " + file + " " + core.ErrTooLarge.Error() +
			". Make it smaller in your editor, then press Enter in the SSH terminal again."
	}
	return problem(
		"redit-local could not read your edited copy of "+name+" at "+file+": "+reason(err),
		"Check that your editor saved it, then press Enter in the SSH terminal again.",
	)
}

// HelperTooMuch says the edited copies are each small enough but together
// larger than one message holds, and how to go on: redit asks again.
func HelperTooMuch(names []string) string {
	return "Problem: your edited copies of " + List(names) + " are larger than " +
		proto.SizeText(proto.MaxTotalSize) + " together. Make them smaller in your editor, " +
		"then press Enter in the SSH terminal again."
}

// HelperWrongKey says a connection did not prove it holds a key the helper keeps.
func HelperWrongKey() string {
	return problem(
		"a program connected to redit-local without a key it keeps, and was refused",
		"If it was redit on one of your servers, run redit-local setup for that server again.",
	)
}

// HelperVersion says redit and redit-local speak different protocol versions,
// from the helper's side.
func HelperVersion(e *proto.VersionError) string {
	return problem(
		"redit on a server speaks protocol version "+itoa(
			e.Theirs,
		)+" and redit-local version "+itoa(
			e.Ours,
		),
		"Update "+olderOf(
			e.Ours,
			e.Theirs,
			"redit-local on this computer",
			"redit on that server",
		)+".",
	)
}

// PortInUse says another program holds the helper's port.
func PortInUse(port int, settingsFile string) string {
	return problem(
		"another program is using port "+itoa(port)+", perhaps another redit-local run",
		"Stop that program, or set port in "+settingsFile+" to another port and "+setupEachTime,
	)
}

// PortReserved says Windows keeps the helper's port for Hyper-V or WSL.
func PortReserved(port int, settingsFile string) string {
	return problem(
		"Windows reserves port "+itoa(
			port,
		)+", usually for Hyper-V or WSL, so redit-local cannot use it",
		"Run netsh interface ipv4 show excludedportrange protocol=tcp to see the reserved ranges, then set port "+
			"in "+settingsFile+" to a port outside them and "+setupEachTime,
	)
}

// PortPrivileged says the system keeps ports below 1024 for administrators.
func PortPrivileged(port int, settingsFile string) string {
	return problem(
		"port "+itoa(
			port,
		)+" needs administrator rights on this computer, so redit-local cannot use it",
		"Set port in "+settingsFile+" to a port from 1024 up, then "+setupEachTime,
	)
}

// ServerKeyUnusable says redit-local cannot use the key file it keeps for a
// server, and why: others can read it, or another reason, such as it not
// holding a key and the server's name; it then opens nothing from that
// server (RD-67).
func ServerKeyUnusable(file string, shared bool, err error) string {
	why := reason(err)
	if shared {
		why = "other users can read it"
	}
	return problem("redit-local cannot use the server key "+file+": "+why,
		"Delete it, then run redit-local setup for that server again, which gives it a new key.")
}

// HelperNoServerKey says redit on a server asked to open files with this
// computer's own key, which servers no longer hold, so the helper opened
// nothing; claimed is the server the request names, which nothing proves
// (RD-67).
func HelperNoServerKey(names []string, claimed string) string {
	who := "a server"
	if claimed != "" {
		who = "a server that says it is " + claimed
	}
	return problem(
		who+" asked to open "+List(
			names,
		)+" with this computer's own key, which servers no longer hold, "+
			"so redit-local opened nothing",
		"Run redit-local setup for that server again; it gives the server a key "+
			"of its own.",
	)
}

// SessionsLockFailed says redit-local could not take a lock file in its
// sessions folder, for another reason than another run holding it (RD-93).
func SessionsLockFailed(file, folder string, err error) string {
	return problem("redit-local could not lock "+file+" ("+reason(err)+")",
		"Check that you can change "+folder+", then start redit-local run again.")
}

// HelperFolderTaken says another redit-local run already serves the
// sessions folder, so this one does not start (RD-93).
func HelperFolderTaken(folder string) string {
	return problem("another redit-local run already serves "+folder,
		"Stop it with redit-local stop, then start redit-local run again.")
}

// HelperRunsElsewhere says a redit-local run already runs on the port it
// started with, other than the port setting now: redit-local run says it
// rather than start beside it, and doctor says it too (RD-65.6, RD-84).
func HelperRunsElsewhere(running, setting int) string {
	return problem("redit-local run is already running, on port "+strconv.Itoa(running)+
		", which it started with before the port setting became "+strconv.Itoa(setting),
		"Stop it with redit-local stop, then start redit-local run again.")
}

// AcceptFailing says the helper cannot take a connection for now, as when
// it ran out of file handles, and tries again (RD-65.6).
func AcceptFailing(err error) string {
	return problem("redit-local cannot take a connection for now: "+reason(err),
		"It tries again; if this goes on, close other programs or restart redit-local run.")
}

// AcceptFailed says the helper stopped taking connections.
func AcceptFailed(err error) string {
	return problem(
		"redit-local stopped taking connections: "+reason(err),
		startAgain,
	)
}

// ListenFailed says the helper could not listen on its port for another reason.
func ListenFailed(port int, err error) string {
	return problem(
		"redit-local could not listen on port "+itoa(port)+": "+reason(err),
		startAgain,
	)
}

// LocalKeyMissing says this computer has no key yet.
func LocalKeyMissing(file string) string {
	return problem(
		"redit-local has no key at "+file,
		"Run redit-local setup for a server first; it makes the key.",
	)
}

// LocalKeyNotPrivate says other users can read this computer's key, worded
// as redit says it of the server's copy, KeyNotPrivate.
func LocalKeyNotPrivate(file string) string {
	return problem(
		"this computer's key "+file+" is not private to you: other users can read it",
		"Run redit-local setup for one of your servers, which offers to make it private, keeping the key.",
	)
}

// LocalKeyNotValid says this computer's key file cannot be used.
func LocalKeyNotValid(file string, err error) string {
	return problem(
		"redit-local cannot use its key at "+file+": "+reason(err),
		"Run redit-local setup for one of your servers; it makes a new key.",
	)
}

// OldNotRemoved says old session folders could not all be removed. The helper
// goes on.
func OldNotRemoved(root string, err error) string {
	return problem(
		"redit-local could not remove some old copies in "+root+": "+reason(err),
		"Close them in your editor; redit-local tries again within an hour while it runs, and when it next starts.",
	)
}

// NoPlace says the helper cannot find the folders it keeps its files in.
func NoPlace(err error) string {
	return problem(
		"redit-local cannot find the folders for its settings and copies: "+reason(err),
		"Check that your user has a home folder, then try again.",
	)
}

// LocalUsage says what redit-local was given that it does not know.
func LocalUsage(args []string) string {
	what := "redit-local needs a command"
	if len(args) > 0 {
		what = "redit-local does not know the command " + quoteName(args[0])
	}
	return problem(
		what,
		"Run redit-local setup HOST, which prepares a server for redit, redit-local editor, which chooses "+
			"your editor, redit-local run, which waits for redit and opens files in your editor, "+
			"redit-local doctor, which checks that everything is in place, redit-local sessions, which lists "+
			"the copies kept from sessions, redit-local servers, which lists the servers this computer keeps keys "+
			"for, redit-local history, which says how the latest sessions ended, "+
			"redit-local log, which says "+
			"the latest lines of redit-local run, redit-local stop, which stops redit-local run, "+
			"redit-local login on, which starts redit-local run when you log in, redit-local ssh HOST, "+
			"which connects as ssh does and "+ownSocket+", or redit-local version, which says which "+
			"build this is.",
	)
}

// server names the server a session's files are from or on, when it gave its
// name.
func server(preposition, host string) string {
	if host == "" {
		return ""
	}
	return " " + preposition + " " + host
}
