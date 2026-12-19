package output

import (
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"strings"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/proto"
)

// The lines redit prints, in the order a session meets them. Files are named
// by their base name, as the editor's title says them; a full path appears
// where the next step is a command to type.

// Opened says the files are open and how to finish.
func Opened(names []string, editor string) string {
	return "Opened " + list(names) + " in " + editor + ". Press Enter to apply, or C to cancel."
}

// NothingChanged asks whether the user saved, because an editor can still hold
// unsaved text.
func NothingChanged(names []string) string {
	leave := "leave it as it is"
	if len(names) > 1 {
		leave = "leave them as they are"
	}
	return "Unchanged: " + list(names) + ". If you have not saved yet, save in your editor " +
		"and press Enter again; press C to " + leave + "."
}

// Saved says a file was written, and what was repaired on the way.
func Saved(name string, repairs core.Repairs) string {
	line := "Saved " + name + "."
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
	return "Unchanged: " + list(names) + ". Nothing was written."
}

// Cancelled says a session ended without writing, by the user's choice or a
// signal.
func Cancelled(names []string) string {
	verb := "is"
	if len(names) > 1 {
		verb = "are"
	}
	return "Cancelled: " + list(names) + " " + verb + " untouched."
}

// The problems redit meets, each with what to do next.

// NotLinux says redit was started on a system it does not run on.
func NotLinux() string {
	return "Problem: redit runs on Linux servers only. On your own computer, use redit-local."
}

// NoTerminal says redit cannot ask whether to apply.
func NoTerminal() string {
	return "Problem: redit needs a terminal to ask whether to apply, and has none. Run it from an SSH session."
}

// Missing says a file does not exist; redit does not create files yet.
func Missing(file string) string {
	return "Problem: " + file + " does not exist, and redit edits existing files only. " +
		"Create it first, for example with: touch " + shellQuote(file)
}

// Folder says a name given to redit is a folder.
func Folder(file string) string {
	return "Problem: " + file + " is a folder. Run redit with a file in it."
}

// NoPermission says the user cannot change a file, and names the command to
// use instead (docs/DESIGN.md, Writing files safely).
func NoPermission(file string) string {
	return "Problem: no permission to change " + file + ". Use: sudoedit " + shellQuote(file)
}

// WriteFailed says a write failed after the file was truncated, so it may be
// incomplete, and how to put the kept original back. The edited copy stays in
// the helper's sessions folder.
func WriteFailed(file, kept string, err error) string {
	return "Problem: writing " + file + " failed partway (" + reason(
		err,
	) + "), so it may be incomplete. " +
		"The original is kept; put it back with: cp " + shellQuote(
		kept,
	) + " " + shellQuote(
		file,
	) +
		". Your edited copy stays on your computer."
}

// WriteUndone says a write failed and the original was put back, so the file
// is as it was.
func WriteUndone(file string, err error) string {
	return "Problem: writing " + file + " failed (" + reason(
		err,
	) + "), so redit put the original back, and " +
		file + " is unchanged. Your edited copy stays on your computer; try again once the cause is fixed."
}

// NotRegular says a name leads to a device, a pipe or another special file.
func NotRegular(file string) string {
	return "Problem: " + file + " is a device, a pipe or another special file. redit edits regular files only."
}

// CopyFailed says redit could not keep a copy of the original, so it left the
// file as it was.
func CopyFailed(file, folder string, err error) string {
	return "Problem: redit could not keep a copy of " + file + " in " + folder + " (" + reason(
		err,
	) +
		"), so it did not change " + file + ". Your edited copy stays on your computer; make room there, " +
		"or fix that folder, then run redit again."
}

// HelperUnreachable says no forwarded socket led to a helper that answered.
func HelperUnreachable() string {
	return "Problem: redit-local did not answer. Run redit-local run on your computer, then run redit again; " +
		"if that fails, reconnect with the SSH settings redit-local setup wrote."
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
// helper reported, into one line about the named file, with what to do next.
func Problem(name string, err error) string {
	var option *core.OptionError
	var version *proto.VersionError
	var size *proto.FrameSizeError
	var remote *proto.RemoteError
	switch {
	case errors.Is(err, core.ErrNoFiles):
		return "Problem: " + core.ErrNoFiles.Error() + ". Run redit with the file to edit, for example: redit /etc/hosts"
	case errors.As(err, &option):
		return "Problem: redit takes only file names, and " + option.Arg + " is an option. Put redit's options " +
			"in its config file, or put two dashes before a file name that starts with a dash."
	case errors.Is(err, core.ErrBinary):
		return "Problem: " + name + " " + core.ErrBinary.Error() + ". redit edits text files only."
	case errors.Is(err, core.ErrTooLarge):
		return "Problem: " + name + " " + core.ErrTooLarge.Error() + ". redit edits smaller files only."
	case errors.Is(err, proto.ErrWrongKey):
		return "Problem: " + proto.ErrWrongKey.Error() + ". Run redit-local setup for this server again on your computer."
	case errors.As(err, &version):
		return versionProblem(version)
	case errors.Is(err, proto.ErrClosed):
		return "Problem: redit-local closed the connection. " + lookAtHelper
	case errors.Is(err, proto.ErrBadMessage), errors.As(err, &size):
		return "Problem: redit could not read what redit-local sent. Another program may be using redit-local's " +
			"port, or the two are different versions: check that redit-local run is running, and update both."
	case errors.As(err, &remote):
		return "Problem: redit-local reported " + remoteText(remote) + ". " + lookAtHelper
	default:
		return "Problem: " + reason(
			err,
		) + ". Run redit again, and if it fails the same way, report it."
	}
}

const lookAtHelper = "Look at redit-local on your computer for why, then run redit again."

func versionProblem(e *proto.VersionError) string {
	older := "redit-local on your computer"
	if e.Theirs > e.Ours {
		older = "redit on this server"
	}
	return fmt.Sprintf(
		"Problem: redit speaks protocol version %d and redit-local version %d. Update %s.",
		e.Ours,
		e.Theirs,
		older,
	)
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
	return err.Error()
}

// list names files the way they are read aloud: "a", "a and b", "a, b and c".
func list(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// plainWord is a path the shell takes as it is.
var plainWord = regexp.MustCompile(`^[A-Za-z0-9_./+@%:,=-]+$`)

// shellQuote quotes a path for a command the user types, only when it needs it,
// so a plain path is said as it is.
func shellQuote(s string) string {
	if plainWord.MatchString(s) {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
