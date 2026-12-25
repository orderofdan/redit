package output

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/proto"
)

// The lines redit prints, in the order a session meets them. Files are named
// by their base name, as the editor's title says them; a full path appears
// where the next step is a command to type.

// Opened says the files are open and how to finish, and on which computer
// when redit could not tell that it is the one the user is at, so a file that
// opened elsewhere is heard at once; "" names none. When files are callers'
// temporary copies, it says whose copies of which real files they are. When
// the editor's close applies, it says so (owner, 2026-12-20).
func Opened(names []string, editor, computer string, copies []core.Copy, closeApplies bool) string {
	where := ""
	if computer != "" {
		where = " on " + computer
	}
	finish := " Press Enter to apply, or C to cancel."
	if closeApplies {
		finish = " Close the editor or press Enter to apply, or C to cancel."
	}
	return "Opened " + List(
		names,
	) + " in " + editor + where + copiesOf(
		names,
		copies,
	) + "." + finish
}

// copiesOf says whose copies of which files a session's files are, such as
// " (sudoedit of /etc/hosts and /etc/hostname)", or "" when there are none. A
// file whose name is already its whole path, as when two share a base name,
// or whose real file is a bare name, as crontab's copy is, is left out, so
// nothing is said twice.
func copiesOf(names []string, copies []core.Copy) string {
	var callers []string
	reals := map[string][]string{}
	for _, c := range copies {
		if slices.Contains(names, c.Real) {
			continue
		}
		if reals[c.Caller] == nil {
			callers = append(callers, c.Caller)
		}
		reals[c.Caller] = append(reals[c.Caller], c.Real)
	}
	parts := make([]string, len(callers))
	for i, caller := range callers {
		parts[i] = caller + " of " + List(reals[caller])
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, "; ") + ")"
}

// saveFirst asks the user to save in the editor before the second Enter.
const saveFirst = "If you have not saved yet, save in your editor and press Enter again; "

// allOrNone says why a file was not written when another failed.
const allOrNone = "redit writes all the files or none."

// NothingChanged asks whether the user saved, because an editor can still hold
// unsaved text.
func NothingChanged(names []string) string {
	leave := "leave it as it is"
	if len(names) > 1 {
		leave = "leave them as they are"
	}
	return "Unchanged: " + List(names) + ". " + saveFirst + "press C to " + leave + "."
}

// NothingChangedWithNew is NothingChanged for a session with new files, said
// as empty, since redit does not create a file left empty; the second Enter
// leaves them so, and C cancels (owner, 2026-12-22). With no new files it is
// NothingChanged.
func NothingChangedWithNew(existing, fresh []string) string {
	switch {
	case len(fresh) == 0:
		return NothingChanged(existing)
	case len(existing) == 0:
		leave := "it"
		if len(fresh) > 1 {
			leave = "them"
		}
		return "Empty: " + List(fresh) + ". " + saveFirst + "press Enter again to leave " + leave +
			" uncreated, or C to cancel."
	default:
		empty := List(fresh) + " " + are(fresh) + " empty"
		return "Unchanged: " + List(existing) + ", and " + empty + ". " + saveFirst +
			"press Enter again to leave them as they are, or C to cancel."
	}
}

// CancelledWithNew is Cancelled for a session with new files, which were not
// created; with no new files it is Cancelled.
func CancelledWithNew(existing, fresh []string) string {
	notCreated := List(fresh) + " " + was(fresh) + " not created"
	switch {
	case len(fresh) == 0:
		return Cancelled(existing)
	case len(existing) == 0:
		return "Cancelled: " + notCreated + "."
	default:
		untouched := List(existing) + " " + are(existing) + " untouched"
		return "Cancelled: " + untouched + ", and " + notCreated + "."
	}
}

// NoneWrittenWithNew is NoneWritten for a session with new files, which were
// not created; with no new files it is NoneWritten.
func NoneWrittenWithNew(existing, fresh []string) string {
	switch {
	case len(fresh) == 0:
		return NoneWritten(existing)
	case len(existing) == 0:
		return "Not created: " + List(fresh) + ". " + allOrNone
	default:
		notCreated := List(fresh) + " " + was(fresh) + " not created"
		return "Unchanged: " + List(existing) + ", and " + notCreated + ". " + allOrNone
	}
}

// Saved says a file was written, and what was repaired on the way.
func Saved(name string, repairs core.Repairs) string {
	return written("Saved ", name, repairs)
}

// Created says redit created a new file with the user's content, and what it
// repaired, as Saved does (owner, 2026-12-22).
func Created(name string, repairs core.Repairs) string {
	return written("Created ", name, repairs)
}

// NotCreated names new files left empty, which redit did not create.
func NotCreated(names []string) string {
	return "Not created: " + List(names) + " " + was(names) + " left empty."
}

// written is the line for a file written, after word, with its repairs.
func written(word, name string, repairs core.Repairs) string {
	line := word + name + "."
	switch {
	case repairs.LineEndings && repairs.ByteOrderMark:
		line += " Changed the editor's Windows line endings back to Unix ones, " +
			"and removed the byte-order mark it added."
	case repairs.LineEndings:
		line += " Changed the editor's Windows line endings back to Unix ones."
	case repairs.ByteOrderMark:
		line += " Removed the byte-order mark the editor added."
	}
	return line
}

// Unchanged says a session ended with nothing to write.
func Unchanged(names []string) string {
	return "Unchanged: " + List(names) + ". Nothing was written."
}

// Conflict says files changed on the server since redit opened them, or,
// when replaced, that one may be another file now, as an editor that saves a
// new file leaves (RD-74), and asks whether to write the edits over them
// (owner, 2026-12-20). Enter does nothing at this question, so it is not
// offered. When the session has other files too, it says that O and C are
// about all of them, since redit writes all of a session's files or none.
func Conflict(names []string, files int, replaced bool) string {
	what := " changed on the server since redit opened it. "
	switch {
	case len(names) > 1 && replaced:
		what = " changed on the server, or were replaced by other files, since redit opened them. "
	case len(names) > 1:
		what = " changed on the server since redit opened them. "
	case replaced:
		what = " was replaced by another file on the server since redit opened it. "
	}
	switch {
	case files == 1:
		return "Problem: " + List(names) + what +
			"Press O to write your edit over it, or C to cancel and keep your edited copy."
	case files == len(names):
		return "Problem: " + List(names) + what +
			"Press O to write your edits over them, or C to cancel and keep your edited copies."
	default:
		return "Problem: " + List(names) + what +
			"Press O to write all your edits, over that too, or C to cancel all of them and keep your edited copies."
	}
}

// NoneWritten names the files left untouched because another could not be
// written: redit writes all of a session's files or none (owner, 2026-12-20).
func NoneWritten(names []string) string {
	return "Unchanged: " + List(names) + ". " + allOrNone
}

// AlsoUnchanged names the files that did not change in a session that wrote
// others.
func AlsoUnchanged(names []string) string {
	return "Unchanged: " + List(names) + "."
}

// Cancelled says a session ended without writing, by the user's choice or a
// signal.
func Cancelled(names []string) string {
	return "Cancelled: " + List(names) + " " + are(names) + " untouched."
}

// The problems redit meets, each with what to do next. A problem that comes
// after the edit takes CopyStays as an extra sentence, which goes before the
// next step, never after a command the user would type.

// CopyStays says where the user's edits are once a session failed.
const CopyStays = "Your edited copy stays on your computer."

// CopiesStay is CopyStays for a session of several files.
const CopiesStay = "Your edited copies stay on your computer."

// CopiesStayFor is CopyStays or CopiesStay, for the files named.
func CopiesStayFor(names []string) string {
	if len(names) > 1 {
		return CopiesStay
	}
	return CopyStays
}

// problem builds a line: what happened, any extra sentences, then the next step.
func problem(what, next string, extra ...string) string {
	parts := append([]string{"Problem: " + what + "."}, extra...)
	return strings.Join(append(parts, next), " ")
}

// lookAtHelper is the next step when redit-local failed or went away.
const lookAtHelper = lookWhy + ", then run redit again."

// lookWhy sends the user to the helper's window, which says why.
const lookWhy = "Look at redit-local on your computer for why"

// setupAgain is the next step when the keys on the two sides do not match.
const setupAgain = "Run redit-local setup for this server again on your computer."

// NotServerSystem says redit was started on a system it does not run on.
func NotServerSystem() string {
	return problem(
		"redit runs on Linux, macOS and FreeBSD servers only",
		"On your own computer, use redit-local.",
	)
}

// NoTerminal says redit cannot ask whether to apply.
func NoTerminal() string {
	return problem(
		"redit needs a terminal to ask whether to apply, and has none",
		"Run it from an SSH session.",
	)
}

// NoHome says redit cannot find the home folder of the user running it.
func NoHome() string {
	return problem("redit cannot find your home folder, where it keeps its keys and copies",
		"Make sure HOME names your own home folder, then run redit again.")
}

// Missing says a file that existed when redit opened it is gone.
func Missing(file string, extra ...string) string {
	return problem(file+" does not exist any more; it was removed after redit opened it",
		"Run redit again to create it.", extra...)
}

// MissingFolder says the folder for a new file does not exist, so redit
// cannot create the file (owner, 2026-12-22).
func MissingFolder(file, folder string, extra ...string) string {
	return problem(folder+" does not exist, so redit cannot create "+file+" in it",
		"Create the folder first, for example with: mkdir -p "+core.ShellQuote(folder), extra...)
}

// LinkAppeared says a link appeared at a new file's name after redit opened
// it, so redit wrote nothing, since it does not write through a link there.
func LinkAppeared(file string, extra ...string) string {
	return problem(
		"a link appeared at "+file+" after redit opened it, and redit does not write through it, "+
			"so nothing was written",
		"Find out who made it and remove it, then run redit again.",
		extra...)
}

// LockFailed says redit could not lock a file it was about to write, for
// another reason than another program's lock or a file system without
// locks, so it wrote nothing (RD-77).
func LockFailed(file string, err error, extra ...string) string {
	return problem(
		"redit could not lock "+file+" ("+reason(err)+"), so it did not change it",
		"Run redit again; if it still fails, check the file system that holds "+file+".",
		extra...)
}

// LeadsElsewhere says the name of a file redit opened leads to another file
// now, through a link changed since or as a hard link, which redit does not
// write (RD-74).
func LeadsElsewhere(file string, extra ...string) string {
	return problem(
		file+" now leads to another file than the one redit opened, such as through a link changed since, "+
			"so nothing was written",
		"Look at what "+file+" leads to now, then run redit again.",
		extra...)
}

// LinkInPathBroken says a part of a new file's path is a link to a folder
// that does not exist, target, or "" when it could not be read, and the one
// mkdir -p that makes what is missing of the new file's folder, folder
// (core.FolderToMake; RD-37, RD-42).
func LinkInPathBroken(file, link, target, folder string) string {
	if target == "" {
		return problem(
			link+" is a link to a folder that does not exist, so redit cannot create "+file+" through it",
			"Create the folder it leads to first, or remove the link.",
		)
	}
	return problem(
		link+" is a link to "+target+", a folder that does not exist, so redit cannot create "+file+" through it",
		"Remove the link, or create what is missing with: mkdir -p "+core.ShellQuote(folder),
	)
}

// BrokenLink says a file is a link to a file that does not exist, target, or
// "" when it could not be read, which redit does not create through.
func BrokenLink(file, target string) string {
	if target == "" {
		return problem(file+" is a link to a file that does not exist",
			"Create the file it leads to first, or remove the link.")
	}
	return problem(file+" is a link to "+target+", which does not exist",
		"Create that file first, or remove the link.")
}

// Interrupted says a write of a file was cut off, or failed and was not put
// back, so the file may be incomplete, and asks what to do with the original
// redit kept (owner, 2026-12-22). Enter leaves it, so it is offered. A file
// another program changed within a minute of the write looks the same, so
// the question says it may be that too, before R writes over it (RD-65.2).
func Interrupted(file, kept string) string {
	return didNotFinish(file) + mayHold + "; its original is kept at " + kept +
		". Press R to put the original back, D to delete the kept copy, or Enter to leave it for now."
}

// mayHold says what a file a write did not finish may hold: the write's
// part, or a change another program made within a minute of it, which looks
// the same and which R would write over or remove (RD-65.2).
const mayHold = ", so it may be incomplete, or hold another program's later change"

// keepOrLeave is the end of a question about a kept original that redit
// will not put back.
const keepOrLeave = "Press D to delete the kept copy, or Enter to leave it for now."

// didNotFinish starts each question about a kept original.
func didNotFinish(file string) string {
	return "Kept: a write of " + file + " did not finish"
}

// InterruptedGone says a write of a file did not finish and the file is gone
// now; redit does not make it again, so it offers only D and Enter.
func InterruptedGone(file, kept string) string {
	return didNotFinish(
		file,
	) + ", and " + file + " is gone now; its original is kept at " + kept + ". " + keepOrLeave
}

// InterruptedChanged says a write of a file did not finish and the file was
// replaced or changed since, so putting the original back would undo that or
// write another file, and redit offers only D and Enter.
func InterruptedChanged(file, kept string) string {
	return didNotFinish(
		file,
	) + ", and " + file + " was changed or replaced since; its original is kept at " +
		kept + ". " + keepOrLeave
}

// InterruptedCopy says a write of a caller's copy did not finish: putting
// the copy's original back would not repair the real file, which its program
// may have installed, so redit offers only D and Enter.
func InterruptedCopy(shown, file, kept string) string {
	return "Kept: a write of " + shown + ", through the copy " + file + " that its program made, did not finish; " +
		shown + " may be incomplete if that program installed the copy. Its original is kept at " + kept + ". " +
		keepOrLeave
}

// InterruptedDamaged says the kept copy of a file's original is not the
// original any more, so redit does not write it back.
func InterruptedDamaged(file, kept string) string {
	return didNotFinish(file) + ", and the copy of its original kept at " + kept +
		" is damaged, so redit does not put it back. " + keepOrLeave
}

// InterruptedPartial says a file holds the edit of a session whose other
// files did not get theirs, and offers its original, so all or none hold it
// again (decision 0004, Update 2026-12-20).
func InterruptedPartial(file, kept string) string {
	return heldEdit(file) + "its original is kept at " + kept + ". " + undoOrKeep
}

// InterruptedFinished says a write finished but redit stopped before it
// removed the original it kept, and offers it, as a run cannot tell this
// from a session's other files that were lost.
func InterruptedFinished(file, kept string) string {
	return "Kept: a write of " + file + " finished, but redit stopped before it removed the original it kept at " +
		kept + ". " + undoOrKeep
}

// undoOrKeep ends the questions about a file that holds the user's edit.
const undoOrKeep = "Press R to put the original back, undoing your edit there, D to delete the kept copy, " +
	"or Enter to leave it for now."

// Restored says a file holds its kept original again.
func Restored(file string) string {
	return "Restored: " + file + " holds its original again."
}

// KeptDeleted says the kept original of a file was deleted.
func KeptDeleted(file string) string {
	return "Deleted: the kept original of " + file + "."
}

// KeptLeft says the kept original of a file stays, to be offered again.
func KeptLeft(file string) string {
	return "Left: the kept original of " + file + "; redit asks again next time."
}

// InterruptedMade says a write that created a file did not finish, so the
// file may be incomplete, and offers to remove it, as it was before (RD-61).
func InterruptedMade(file string) string {
	return didNotFinish(file) + mayHold + "; redit created it in that write. " + removeOrKeep
}

// InterruptedMadePartial says a file a session created holds its edit, but
// the session's other files did not get theirs, and offers to remove it, so
// all or none hold the edit again.
func InterruptedMadePartial(file string) string {
	return heldEdit(file) + "redit created it in that write. " + removeOrKeepEdit
}

// InterruptedMadeFinished says a file a write created holds the edit, as
// every file of its session does, but its record is still there, and offers
// to remove the file, as a run cannot tell this from a session's other files
// that were lost, or from a file redit could not remove again.
func InterruptedMadeFinished(file string) string {
	return "Kept: " + file + ", which redit created, holds your edit, but redit did not remove its record of " +
		"that write. " + removeOrKeepEdit
}

// InterruptedMadeChanged says a file that a write that did not finish
// created was changed or replaced since, so redit does not remove it, and
// offers only D and Enter.
func InterruptedMadeChanged(file string) string {
	return didNotFinish(
		file,
	) + "; redit created it in that write, and it was changed or replaced since, " +
		"so redit does not remove it. Press " + keepMade
}

// heldEdit starts the questions about a file that holds the edit of a
// session whose other files did not get theirs.
func heldEdit(file string) string {
	return "Kept: " + file + " holds your edit, but a write of the other files edited with it did not finish; "
}

// keepMade ends the questions about a file a write created: D and Enter.
const keepMade = "D to keep it and stop asking, or Enter to leave it for now."

// removeOrKeep ends the questions about a file a write created.
const removeOrKeep = "Press R to remove it, " + keepMade

// removeOrKeepEdit ends the questions about a file a write created that
// holds the user's edit.
const removeOrKeepEdit = "Press R to remove it, undoing your edit there, " + keepMade

// Removed says a file a write created that did not finish was removed.
func Removed(file string) string {
	return "Removed: " + file + ", which redit had created."
}

// MadeForgotten says redit no longer asks about a file a write created, which
// stays as it is.
func MadeForgotten(file string) string {
	return "Done: " + file + " stays as it is, and redit does not ask about it again."
}

// MadeLeft says a file a write created stays, to be asked about again.
func MadeLeft(file string) string {
	return "Left: " + file + " as it is; redit asks again next time."
}

// RemoveFailed says redit could not remove a file a write created.
func RemoveFailed(file string, err error) string {
	return problem("redit could not remove "+file+" ("+reason(err)+")", putBackStep(file, ""),
		"redit asks again next time.")
}

// RemoveChanged says a file a write created was changed or replaced while
// redit asked whether to remove it, so redit left it.
func RemoveChanged(file string) string {
	return notRemoved(file, "it was changed or replaced while redit asked")
}

// notRemoved says redit left a file a write created, and why.
func notRemoved(file, why string) string {
	return problem("redit did not remove "+file+", because "+why, "redit asks again next time.")
}

// RemoveLocked says redit did not remove a file a write created, because
// another program holds a lock on it now, which may be writing it (RD-75).
func RemoveLocked(file string) string {
	return notRemoved(file, "another program holds a lock on it now")
}

// RestoreFailed says redit could not put a kept original back.
func RestoreFailed(file, kept string, err error) string {
	return problem(
		notPutBack(file)+" ("+reason(err)+")",
		"It stays kept at "+kept+"; redit asks again next time.",
	)
}

// RestoreChanged says a file was changed or replaced while redit asked
// whether to put its original back, so redit wrote nothing.
func RestoreChanged(file, kept string) string {
	return problem(notPutBack(file)+", because "+file+" was changed or replaced while redit asked",
		"It stays kept at "+kept+"; redit asks again next time.")
}

// notPutBack starts the lines that say an original was not put back.
func notPutBack(file string) string {
	return "redit could not put the original of " + file + " back"
}

// NewFiles says which files do not exist yet: redit creates them when the
// user applies with content in them (owner, 2026-12-22).
func NewFiles(names []string) string {
	if len(names) == 1 {
		return "New: " + names[0] + " does not exist yet; redit creates it when you apply."
	}
	return "New: " + List(names) + " do not exist yet; redit creates them when you apply."
}

// CreateAsk asks, with REDIT_CREATE=ask, before redit opens files that do not
// exist. Enter does nothing at this question, so it is not offered.
func CreateAsk(names []string) string {
	if len(names) == 1 {
		return "Create: " + names[0] + " does not exist. Press Y to open it empty, " +
			"to be created when you apply, or C to cancel."
	}
	return "Create: " + List(names) + " do not exist. Press Y to open them empty, " +
		"to be created when you apply, or C to cancel."
}

// UnknownCreateSetting says REDIT_CREATE has a value redit does not know.
func UnknownCreateSetting(value string) string {
	return problem(
		"REDIT_CREATE is set to "+strconv.Quote(value)+", which redit does not know, "+
			"so redit does not ask before opening a file that does not exist",
		"Set it to ask, or unset it.",
	)
}

// ParentNotFolder says a part of a file's path is a file, not a folder.
func ParentNotFolder(file, part string, extra ...string) string {
	return problem(part+" is a file, not a folder, so "+file+" cannot be in it",
		"Check the path, then run redit again.", extra...)
}

// Folder says a name given to redit is a folder.
func Folder(file string, extra ...string) string {
	return problem(file+" is a folder", "Run redit with a file in it.", extra...)
}

// NoPermission says the user cannot change a file, and names the command to
// use instead (docs/DESIGN.md, Writing files safely).
func NoPermission(file string, extra ...string) string {
	return problem(
		"no permission to change "+file,
		"Use: sudoedit "+core.ShellQuote(file),
		extra...)
}

// Waiting says redit waits for another program's lock on a file before it
// writes, and for how long it tries (RD-80).
func Waiting(file string, seconds int) string {
	return "Waiting: another program holds a lock on " + file + ", such as another redit writing it; " +
		"redit tries again for up to " + itoa(
		seconds,
	) + " seconds."
}

// Busy says another program, such as another redit writing the file, held
// a lock on it for longer than redit waits, so redit changed nothing (RD-62).
func Busy(file string, extra ...string) string {
	return problem(
		"another program holds a lock on "+file+", such as another redit writing it, so redit did not change it",
		"Run redit again once that program is done.",
		extra...)
}

// ChangedMeanwhile says a file written earlier in a session's write was
// changed by another program before a later file failed, so redit did not
// put its original back over that change, or remove it, for a file it
// created, and gives the command that does, after a look (RD-62).
func ChangedMeanwhile(file, kept string) string {
	if kept == "" {
		return problem(
			"redit created "+file+", and another program changed it after redit wrote it, so redit did not "+
				"remove it, while the other files are unchanged",
			"Look at what it holds now; to remove it anyway, use: rm "+core.ShellQuote(file),
			CopyStays,
		)
	}
	return problem(
		file+" was changed by another program after redit wrote it, so redit did not put its original back "+
			"over that change, while the other files are unchanged",
		"Look at what it holds now; to put the original back over that change, use: cp "+
			core.ShellQuote(kept)+" "+core.ShellQuote(file),
		CopyStays,
	)
}

// RestoreBusy says redit did not put a kept original back because another
// program, such as another redit writing the file, held a lock on it.
func RestoreBusy(file, kept string) string {
	return problem(
		notPutBack(
			file,
		)+", because another program holds a lock on it, such as another redit writing it",
		"It stays kept at "+kept+"; redit asks again next time.",
	)
}

// ReadOnly says a file is on a file system mounted read-only.
func ReadOnly(file string, extra ...string) string {
	return problem(
		file+" is on a read-only file system",
		"Remount it read-write, or edit it where it can be changed.",
		extra...)
}

// NotRegular says a name leads to a device, a pipe or another special file.
func NotRegular(file string, extra ...string) string {
	return problem(
		file+" is a device, a pipe or another special file",
		"redit edits regular files only.",
		extra...)
}

// WriteFailed says a write failed after the file was truncated, so it may be
// incomplete, and how to put the kept original back. The edited copy stays in
// the helper's sessions folder.
func WriteFailed(file, kept string, err error) string {
	what := "writing " + file + " failed partway (" + reason(err) + "), so it may be incomplete"
	if kept == "" {
		what = "writing " + file + ", which redit created, failed (" + reason(
			err,
		) + "), and redit could not remove it"
	}
	return problem(what, putBackStep(file, kept), CopyStays)
}

// putBackStep says how to put a file back as it was: copy the kept original
// over it, or, when kept is "", remove the file redit created (RD-29).
func putBackStep(file, kept string) string {
	if kept == "" {
		return "Remove it with: rm " + core.ShellQuote(file)
	}
	return "The original is kept; put it back with: cp " + core.ShellQuote(
		kept,
	) + " " + core.ShellQuote(
		file,
	)
}

// NotMade says the name of a file redit created leads to another file by now,
// put there by another program, which redit left alone; it gives no command,
// since that file is not the user's edit.
func NotMade(file string) string {
	return problem(
		"another file is at "+file+" now, put there after redit created it, and redit left it alone, "+
			"so your edit is not in it",
		"Look at what is there, then run redit again.",
		CopyStays,
	)
}

// CreateUndone says creating a new file failed and redit removed it again, so
// nothing was created.
func CreateUndone(file string, err error) string {
	return problem(
		"creating "+file+" failed ("+reason(err)+"), so redit removed it again",
		"Try again once the cause is fixed.",
		CopyStays,
	)
}

// CreateLeftEmpty says redit made a new file and left it there, empty, since
// it could not look at it to check that the file at the name was still the
// one it made (RD-105).
func CreateLeftEmpty(file string, err error) string {
	return problem(
		"creating "+file+" failed ("+reason(
			err,
		)+"), and redit left it there, empty, since it could not "+
			"check that it was the file it made",
		"Look at what is there and remove it if you do not want it, then run redit again.",
		CopyStays,
	)
}

// WriteUndone says a write failed and the original was put back, so the file
// is as it was.
func WriteUndone(file string, err error) string {
	return problem(
		"writing "+file+" failed ("+reason(err)+"), so redit put the original back, and "+file+
			" is unchanged",
		"Try again once the cause is fixed.",
		CopyStays,
	)
}

// NotPutBack says a file written before another failed could not be given its
// original back, so it may be incomplete, since putting it back truncates it
// first, and how to put the original back; or, when kept is "", that a file
// redit created could not be removed again, and holds the edit.
func NotPutBack(file, kept string, err error) string {
	why := reason(err)
	if kept == "" {
		return problem(
			"redit created "+file+" and could not remove it again ("+why+"), so it holds your edit, "+
				"while the other files are unchanged",
			putBackStep(file, kept),
			CopyStays,
		)
	}
	return problem(
		notPutBack(file)+" ("+why+"), so it may be incomplete, "+
			"while the other files are unchanged",
		putBackStep(file, kept),
		CopyStays,
	)
}

// CopyFailed says redit could not keep a copy of the original, so it left the
// file as it was.
func CopyFailed(file, folder string, err error) string {
	return problem(
		"redit could not keep a copy of "+file+" in "+folder+" ("+reason(
			err,
		)+"), so it did not change "+
			file,
		"Make room there, or fix that folder, then run redit again.",
		CopyStays,
	)
}

// NamedTwice says a file was named twice on the command line, perhaps through
// a link, which redit cannot write twice from two edited copies.
func NamedTwice(file string) string {
	return problem(file+" is named more than once", "Name each file once.")
}

// TooMany says more files were named than redit opens at once.
func TooMany(count int) string {
	return problem(
		"redit opens at most "+itoa(
			proto.MaxFiles,
		)+" files at once, and "+itoa(
			count,
		)+" were named",
		"Edit fewer files at a time.",
	)
}

// TooMuch says the files together are too large for one session.
func TooMuch() string {
	return problem(
		"the files together are larger than "+proto.SizeText(proto.MaxTotalSize),
		"Edit fewer files at a time.",
	)
}

// KeyMissing says this server has no key for the computer a socket leads to.
func KeyMissing(file string) string {
	return problem("this server has no key for your computer: "+file+" is missing", setupAgain)
}

// KeyNotPrivate says other users can reach a key, so redit will not use it.
func KeyNotPrivate(file string) string {
	return problem(
		"the key "+file+" is not private to you",
		"Make it private with: chmod 600 "+core.ShellQuote(file),
	)
}

// KeyNotYours says a key belongs to another user.
func KeyNotYours(file string) string {
	return problem("the key "+file+" belongs to another user", setupAgain)
}

// KeyUnusable says a key cannot be used for another reason.
func KeyUnusable(file string, err error) string {
	return problem("the key "+file+" cannot be used ("+reason(err)+")", setupAgain)
}

// OpenTimedOut says redit-local did not open the files in time; no editor
// opened, so there is no edited copy.
func OpenTimedOut(names []string) string {
	return problem("redit-local did not open "+List(names)+" in time", lookAtHelper)
}

// HelperStopped says redit-local stopped answering after the files were
// opened.
func HelperStopped(names []string) string {
	return problem(
		"redit-local stopped answering, so nothing was written to "+List(names),
		lookAtHelper,
		CopiesStayFor(names),
	)
}

// ConnectionClosed says redit-local closed the connection after the files
// were opened.
func ConnectionClosed(names []string) string {
	return problem(
		"redit-local closed the connection, so nothing was written to "+List(names),
		lookAtHelper,
		CopiesStayFor(names),
	)
}

// ChooseComputer asks which computer to open the files on, when redit-local
// answers on several and redit cannot tell which one the user is at, as
// inside tmux, or on one when REDIT_CHOOSE_COMPUTER asks even then: a Choose
// line, offering T only when terminal says a terminal editor would start here
// (RD-98), then each computer on its own line with its number first.
func ChooseComputer(names []string, terminal bool) []string {
	choices := ", or C to cancel."
	if terminal {
		choices = ", " + useTerminal + ", or C to cancel."
	}
	head := "Choose: redit-local answers on more than one computer. Press the number of the one you are at" + choices
	if len(names) == 1 {
		head = "Choose: redit-local answers on " + names[0] + ", but redit cannot tell that it is the " +
			"computer you are at. Press 1 to open the files there" + choices
	}
	lines := []string{head}
	for i, name := range names {
		lines = append(lines, numbered(i, name)+".")
	}
	return lines
}

// staleSocket says what a stale socket is, the same way each time.
const staleSocket = "a socket an earlier SSH connection left behind"

// StaleRemoved names the sockets redit removed because nothing listened on
// them: an earlier SSH connection left them behind. When no socket answered at
// all, one of them most likely kept this connection's forward from being made,
// so it says to reconnect.
func StaleRemoved(paths []string, reconnect bool) string {
	line := "Removed: " + List(paths) + ", " + staleSocket + "."
	if len(paths) > 1 {
		line = "Removed: " + List(paths) + ", sockets earlier SSH connections left behind."
	}
	if reconnect {
		line += " It may have kept this connection from reaching redit-local; reconnect with ssh to edit on your computer."
	}
	return line
}

// StaleNotRemoved says a stale socket could not be removed, and how to remove
// it, then to reconnect when it is one that stops later forwards.
func StaleNotRemoved(path string, err error, reconnect bool) string {
	next := "Remove it with: rm " + core.ShellQuote(path) + "."
	if reconnect {
		next = "Remove it with: rm " + core.ShellQuote(path) + ", then reconnect with ssh."
	}
	return problem(
		"redit could not remove "+path+", a socket an earlier SSH connection left behind ("+reason(
			err,
		)+")",
		next,
	)
}

// noAnswer starts every line about no redit-local answering.
const noAnswer = "redit-local did not answer"

// setFallback is the next step when the fallback editor cannot be used.
const setFallback = "Set REDIT_FALLBACK to the name or path of a terminal editor that runs here, without arguments."

// Fallback says no redit-local answered, so the files open in a terminal
// editor on the server instead.
func Fallback(names []string, editor string, chosen bool) string {
	verb := " opens in "
	if len(names) > 1 {
		verb = " open in "
	}
	why := ", because " + noAnswer + "."
	if chosen {
		why = ", as you chose."
	}
	return "Fallback: " + List(names) + verb + editor + " on this server" + why
}

// fallbackLead is why redit turned to the fallback editor, which each of its
// problems starts with: no redit-local answered, or the user chose it at the
// question which computer (RD-81).
func fallbackLead(chosen bool) string {
	if chosen {
		return "you chose a terminal editor here"
	}
	return noAnswer
}

// useTerminal is the choice at the question which computer that turns to the
// fallback editor (RD-81).
const useTerminal = "T to use a terminal editor on this server"

// FallbackMissing says the fallback editor REDIT_FALLBACK names is not there.
func FallbackMissing(program string, chosen bool) string {
	return problem(
		fallbackLead(chosen)+", and REDIT_FALLBACK names "+program+", which is not a program here",
		setFallback,
	)
}

// NoFallback says no redit-local answered and none of the fallback editors
// redit tries, nano and vi, is installed.
func NoFallback(chosen bool) string {
	return problem(
		fallbackLead(chosen)+", and neither nano nor vi is installed here",
		"Install nano here, or set REDIT_FALLBACK to a terminal editor.",
	)
}

// FallbackIsRedit says the fallback editor is redit itself, which would only
// ask again.
func FallbackIsRedit(program string, chosen bool) string {
	return problem(
		fallbackLead(chosen)+", and the fallback editor "+program+" is redit itself",
		setFallback,
	)
}

// FallbackLoop says the fallback editor started redit again, for example a
// command that starts whatever EDITOR names while EDITOR is redit.
func FallbackLoop(chosen bool) string {
	return problem(
		fallbackLead(chosen)+", and the fallback editor started redit again",
		"Set REDIT_FALLBACK to a terminal editor itself, such as nano, not a command that starts the one EDITOR names.",
	)
}

// FallbackNotStarted says the fallback editor could not be started.
func FallbackNotStarted(program string, err error, chosen bool) string {
	return problem(
		fallbackLead(chosen)+", and the fallback editor "+program+" did not start: "+reason(err),
		setFallback,
	)
}

// UnknownChooseSetting says REDIT_CHOOSE_COMPUTER has a value redit does not
// know, which it then ignores.
func UnknownChooseSetting(value string) string {
	return problem(
		"REDIT_CHOOSE_COMPUTER is set to "+strconv.Quote(value)+", which redit does not know, "+
			"so redit asks only when several computers answer",
		"Set it to ask, or unset it.",
	)
}

// HelperBusy says redit-local was receiving as many other sessions' files as
// it receives at once, so it did not open the files (RD-64).
func HelperBusy(names []string) string {
	return problem(
		"redit-local was busy receiving other sessions' files, so it did not open "+List(names),
		"Run redit again in a moment.",
	)
}

// NotOpened says the helper could not open the files in the editor; it says
// why on its own side.
func NotOpened(names []string) string {
	return problem("redit-local could not open "+List(names)+" in your editor", lookAtHelper)
}

// CopyNotRead says the helper could not read an edited copy, and how to go
// on: it says which, and why, on its own side.
func CopyNotRead(names []string) string {
	copies := "your edited copy of " + List(names)
	if len(names) > 1 {
		copies = "one of your edited copies"
	}
	return problem(
		"redit-local could not read "+copies,
		lookWhy+", then press Enter to apply again, or C to cancel.",
	)
}

// EditedNotText says the edited copy came back as something redit will not
// write, and how to go on.
func EditedNotText(name string, err error) string {
	switch {
	case errors.Is(err, core.ErrBinary):
		return "Problem: your edited copy of " + name + " " + core.ErrBinary.Error() + "; it may have been saved as UTF-16. " +
			"Save it as UTF-8 in your editor and press Enter again, or press C to cancel."
	case errors.Is(err, core.ErrTooLarge):
		return "Problem: your edited copy of " + name + " " + core.ErrTooLarge.Error() +
			". Make it smaller in your editor and press Enter again, or press C to cancel."
	default:
		return Problem(name, err)
	}
}

// Problem turns an error from internal/core or internal/proto, or one the
// helper reported, into one line about the named file, with what to do next,
// and any extra sentences before that.
func Problem(name string, err error, extra ...string) string {
	what, next, ok := explainProto(err)
	if !ok {
		what, next = explain(name, err)
	}
	return problem(what, next, extra...)
}

// explain says what happened and what to do next for an error from core, or
// any other error about the named file.
func explain(name string, err error) (what, next string) {
	var option *core.OptionError
	const report = "Run redit again, and if it fails the same way, report it."
	switch {
	case errors.Is(err, core.ErrNoFiles):
		return core.ErrNoFiles.Error(), "Run redit with the file to edit, for example: redit /etc/hosts"
	case errors.As(err, &option) && option.Arg == "--version":
		return "redit takes --version only on its own", "Run redit --version, or put two dashes before a " +
			"file named --version."
	case errors.As(err, &option):
		return "redit takes only file names, and " + option.Arg + " is an option", "Set redit's options in its " +
			"REDIT_ variables, or put two dashes before a file name that starts with a dash."
	case errors.Is(err, core.ErrBinary):
		return name + " " + core.ErrBinary.Error(), "redit edits text files only."
	case errors.Is(err, core.ErrTooLarge):
		return name + " " + core.ErrTooLarge.Error(), "redit edits smaller files only."
	case name != "":
		return name + ": " + reason(err), report
	default:
		return reason(err), report
	}
}

// explainProto says what happened and what to do next for an error from the
// protocol or the helper, and whether it is one.
func explainProto(err error) (what, next string, ok bool) {
	var version *proto.VersionError
	var size *proto.FrameSizeError
	var remote *proto.RemoteError
	switch {
	case errors.Is(err, proto.ErrWrongKey):
		return proto.ErrWrongKey.Error(), setupAgain, true
	case errors.As(err, &version):
		return versionText(version), "Update " + older(version) + ".", true
	case errors.Is(err, proto.ErrClosed):
		return "redit-local closed the connection", lookAtHelper, true
	case errors.Is(err, proto.ErrBadMessage), errors.As(err, &size):
		return "redit could not read what redit-local sent", "Another program may be using redit-local's port, " +
			"or the two are different versions: check that redit-local run is running, and update both.", true
	case errors.As(err, &remote):
		return "redit-local reported " + remoteText(remote), lookAtHelper, true
	default:
		return "", "", false
	}
}

// VersionOfCopy is the version problem for a redit older than redit-local
// that is not the one setup installs, such as /usr/local/bin/redit from the
// README, which setup does not update; it says how, with sudo when root owns
// the copy.
func VersionOfCopy(e *proto.VersionError, running, installed string, sudo bool) string {
	return problem(
		versionText(e),
		"This redit, "+running+", is not the one redit-local setup installs, "+
			"and setup does not update it. Run redit-local setup for this server if you have not, "+
			"then update this copy with: "+updateCopy(installed, running, sudo),
	)
}

// updateCopy is the command that copies setup's redit over a copy of it,
// with sudo when root owns the copy.
func updateCopy(installed, copied string, sudo bool) string {
	command := "install -m 755 " + core.ShellQuote(installed) + " " + core.ShellQuote(copied)
	if sudo {
		return "sudo " + command
	}
	return command
}

func versionText(e *proto.VersionError) string {
	return fmt.Sprintf(
		"redit speaks protocol version %d and redit-local version %d",
		e.Ours,
		e.Theirs,
	)
}

func older(e *proto.VersionError) string {
	return olderOf(e.Ours, e.Theirs, "redit on this server", "redit-local on your computer")
}

// olderOf names the side with the older protocol version: this side, ours,
// or the other.
func olderOf(ours, theirs int, this, other string) string {
	if theirs > ours {
		return this
	}
	return other
}

func remoteText(e *proto.RemoteError) string {
	words := strings.ReplaceAll(string(e.Code), "-", " ")
	if e.Text == "" {
		return words
	}
	return words + ": " + e.Text
}

// reason is an error's text without the operation and path a file system error
// repeats, which the line names already.
func reason(err error) string {
	if path, ok := errors.AsType[*fs.PathError](err); ok {
		return path.Err.Error()
	}
	if errno, ok := errors.AsType[syscall.Errno](
		err,
	); ok { // as a socket's error, without its addresses
		return errno.Error()
	}
	return err.Error()
}

// List names files the way they are read aloud: "a", "a and b", "a, b and c".
func List(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// was is the verb in the past for a list of names: was for one, were for
// several.
func was(names []string) string {
	if len(names) > 1 {
		return "were"
	}
	return "was"
}

// are is the verb for a list of names: is for one, are for several.
func are(names []string) string {
	if len(names) > 1 {
		return "are"
	}
	return "is"
}
