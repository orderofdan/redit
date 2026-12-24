package output

import (
	"errors"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/orderofdan/redit/internal/core"
)

// The lines redit-local prints.

// settingsDoc is where the settings are described, for a reader on any
// computer.
const settingsDoc = "https://github.com/orderofdan/redit/blob/main/docs/SETTINGS.md"

// SettingsUnreadable says the settings file cannot be read.
func SettingsUnreadable(file string, err error) string {
	return problem("redit-local cannot read its settings file "+file+" ("+reason(err)+")",
		"Check that you can open it, then start redit-local again.")
}

// SettingsNotTOML says the settings file is not valid TOML, and where.
func SettingsNotTOML(file string, line int) string {
	return problem("the settings file "+file+" is not valid TOML at line "+itoa(line),
		"Fix that line; the settings are described at "+settingsDoc)
}

// SettingsUnknownKeys names keys the settings file has that are not settings,
// and the ones it may have.
func SettingsUnknownKeys(file string, keys, known []string) string {
	return problem(
		"the settings file "+file+" has keys redit-local does not know: "+List(keys),
		"Remove them or fix their spelling; the keys are "+List(known)+", in lower case.",
	)
}

// SettingsWrongType says a setting has a value of the wrong kind, and what it
// must be.
func SettingsWrongType(file, key, found string) string {
	want := map[string]string{
		"port":           "a whole number from 1 to 65535",
		"editor":         "the name of an editor rule, in quotes",
		"editor_command": "a list of text: the program, then its arguments",
		"several_files":  `"tabs" or "windows", in quotes`,
		"editor_waits":   "true or false, without quotes",
	}[key]
	return problem("the settings file "+file+" sets "+key+" to "+found, "It must be "+want+".")
}

// SettingsBadPort says the port is not one a program can listen on.
func SettingsBadPort(file, value string) string {
	return problem("the settings file "+file+" sets port to "+value+", which is not a port",
		"Use a whole number from 1 to 65535; the default is 23348.")
}

// wordsOf are the words each setting that takes one accepts, said as the next
// step when it is set to another.
var wordsOf = map[string]string{
	"several_files": `Use "tabs", to open several files in one editor, or "windows", to open each in a window ` +
		`of its own.`,
	"notifications": `Use "problems", to be told of problems only, "all", to hear every line of redit-local ` +
		`run, or "none".`,
	"stop": `Use "refuse", to stop only when no files are open, "wait", to stop once the open files are ` +
		`applied or cancelled, or "now", to stop at once and keep the edited copies.`,
	"login": `Use "hidden", to start redit-local run at login without a window, or "window", to start it ` +
		`in a window.`,
}

// SettingsBadWord says a setting that takes one of a few words is set to
// another.
func SettingsBadWord(file, key, value string) string {
	return problem("the settings file "+file+" sets "+key+" to "+strconv.Quote(value), wordsOf[key])
}

// SettingsWaitsWithoutCommand says editor_waits is set without
// editor_command: the built-in rules know whether their editor waits.
func SettingsWaitsWithoutCommand(file string) string {
	return problem(
		"the settings file "+file+" sets editor_waits without editor_command",
		"Remove editor_waits; it is for an editor given by editor_command, and the built-in editors know whether they wait.",
	)
}

// SettingsBothEditors says both editor keys are set.
func SettingsBothEditors(file string) string {
	return problem(
		"the settings file "+file+" sets both editor and editor_command",
		"Keep one of them.",
	)
}

// SettingsUnknownRule says the editor names no built-in rule.
func SettingsUnknownRule(file, value string, rules []string) string {
	next := "There are no editor rules on this computer yet; set editor_command to your editor's command instead."
	if len(rules) > 0 {
		next = "The rules are " + List(
			rules,
		) + "; run redit-local editor to choose an installed one, or set " +
			"editor_command for another editor."
	}
	return problem(
		"the settings file "+file+" names the editor rule "+quoteName(
			value,
		)+", which redit-local does not have",
		next,
	)
}

// SettingsEmptyCommand says editor_command names no program.
func SettingsEmptyCommand(file string) string {
	return problem("the settings file "+file+" sets editor_command without a program",
		"Put the program first in the list, then its arguments.")
}

// SettingsNoEditor says no editor is set and the system has no text editor
// redit-local can start; with canChoose, redit-local editor has one to offer.
func SettingsNoEditor(file string, canChoose bool) string {
	next := setCommand(file)
	if canChoose {
		next = "Choose one with redit-local editor, or s" + next[1:]
	}
	return problem("redit-local does not know which editor to start", next)
}

// setCommand is the next step when redit-local has no editor of its own to
// offer: the user's own command, with an example and where it is described.
func setCommand(file string) string {
	return "Set editor_command in " + file + " to your editor's command, for example: editor_command = ['gedit']. " +
		"The settings are described at " + settingsDoc
}

// EditorNotFound says the editor's program is not where the settings say.
func EditorNotFound(editor, program, settingsFile string) string {
	return problem(
		"redit-local could not start "+editor+", because it cannot find "+program,
		"Install it there, "+otherEditor(settingsFile),
	)
}

// EditorNotOnPath says a program named without a folder is not on PATH.
func EditorNotOnPath(program, settingsFile string) string {
	return problem(
		"redit-local cannot find "+program+" on PATH",
		"Install it, or give its full path in editor_command in "+settingsFile+".",
	)
}

// EditorNotStarted says the editor's program was found but did not start.
// Windows words its reasons as full sentences, some with a %1 where the
// program goes, so the full stop is dropped and the %1 filled in.
func EditorNotStarted(editor, program, settingsFile string, err error) string {
	return problem(
		"redit-local could not start "+editor+" from "+program+": "+strings.ReplaceAll(
			cause(err),
			"%1",
			program,
		),
		"Check that program, "+otherEditor(settingsFile),
	)
}

// EditorNoVSCodeCLI says Visual Studio Code at program lacks the cli.js its
// bin\code.cmd names, which redit-local runs it on, as after an update that
// did not finish (RD-49).
func EditorNoVSCodeCLI(program, settingsFile string) string {
	return problem("Visual Studio Code at "+program+" has no cli.js where its bin\\code.cmd says",
		"Update or reinstall Visual Studio Code, or "+otherEditor(settingsFile))
}

// EditorNotProgram says the editor is not a program that can safely be given
// a file's name.
func EditorNotProgram(program, settingsFile string) string {
	return problem(
		"redit-local will not start "+program+" as the editor, because only a program ending in .exe or .com "+
			"can be given a file's name safely",
		"Set editor_command in "+settingsFile+" to the editor's program ending in .exe.",
	)
}

// EditorIsFolder says the editor's program is a folder.
func EditorIsFolder(program, settingsFile string) string {
	return problem(
		program+" is a folder, not a program",
		"Set editor_command in "+settingsFile+" to the editor's program, such as the one inside that folder.",
	)
}

// EditorNotRunnable says the editor's program is a file the user may not run.
func EditorNotRunnable(program, settingsFile string) string {
	return problem(
		program+" is a file you may not run as a program",
		"Make it runnable with: chmod +x "+core.ShellQuote(
			program,
		)+", or set editor_command in "+settingsFile+
			" to the editor's program.",
	)
}

// EditorIsApp says the editor's program is a macOS app, a folder that open
// starts. The suggested line is TOML, its strings written as SaveEditor
// writes them, so a quote in the app's path stays valid.
func EditorIsApp(program, settingsFile string) string {
	command := "[" + strconv.Quote(
		"open",
	) + ", " + strconv.Quote(
		"-a",
	) + ", " + strconv.Quote(
		program,
	) + "]"
	return problem(
		program+" is a macOS app, which redit-local cannot start directly",
		"Set editor_command in "+settingsFile+" to "+command+", which opens the files in it.",
	)
}

// otherEditor is the end of every line about an editor that did not start.
func otherEditor(settingsFile string) string {
	return "choose another with redit-local editor, or set editor_command in " + settingsFile + "."
}

func quoteName(value string) string {
	if value == "" {
		return "with no name"
	}
	return value
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

// LogLine is a line of the helper's log: the line as it was said, then when.
func LogLine(line string, at time.Time) string {
	return line + " At " + at.Format("15:04 on 2 January 2006") + "."
}

// LogEmpty says the helper's log has no lines yet.
func LogEmpty(file string) string {
	return "Empty: redit-local run has written nothing to its log, " + file + ", yet."
}

// LogNotWritten says the helper cannot write its log and goes on without it;
// with no file, it could not even find where the log belongs.
func LogNotWritten(file string, err error) string {
	if file == "" {
		return problem(
			"redit-local run cannot find where to keep its log: "+cause(err),
			"It goes on without the log; check that your user's folders are set, then start redit-local run again.",
		)
	}
	return problem("redit-local run cannot write its log "+file+": "+cause(err),
		"It goes on without the log; check that you can write to "+filepath.Dir(file)+".")
}

// LogStartedAgain says the log grew too big to keep and could not be moved
// aside to old, so it started again; it is the first line of the new log.
func LogStartedAgain(old string, err error) string {
	return problem("redit-local run could not move its old log lines to "+old+": "+cause(err),
		"So the log started again here; check that you can replace "+old+".")
}

// LogUnreadable says redit-local log or history, the command, cannot read
// the helper's log; with no file, it could not find where the log belongs.
func LogUnreadable(command, file string, err error) string {
	again := "then run redit-local " + command + " again."
	if file == "" {
		return problem("redit-local cannot find where its log is: "+cause(err),
			"Check that your user's folders are set, "+again)
	}
	return problem(
		"redit-local cannot read its log "+file+": "+cause(err),
		"Check that you can read it, "+again,
	)
}

// HistoryEmpty says no session has ended in the helper's log.
func HistoryEmpty(file string) string {
	return "Empty: no session has ended in redit-local run's log, " + file + ", yet."
}

// cause is the innermost reason of an error, without the file names its
// wrappers add, for a line that names the file itself, and without a full
// stop, which the line adds: Windows words its reasons as sentences.
func cause(err error) string {
	for {
		inner := errors.Unwrap(err)
		if inner == nil {
			return strings.TrimSuffix(err.Error(), ".")
		}
		err = inner
	}
}

// TakesNothing says a command, such as log or history, takes nothing after
// it.
func TakesNothing(command string) string {
	return problem(
		"redit-local "+command+" takes nothing after it",
		"Run redit-local "+command+" alone.",
	)
}

// NotifyFailed says the system's notifications failed, said once; the lines
// go on in the window and the log. The hint says where to look on this
// system.
func NotifyFailed(err error, hint string) string {
	return problem("redit-local run cannot show notifications: "+cause(err),
		"Its lines still go to its window and its log, which redit-local log says; "+hint)
}

// Where to look on each system when notifications cannot be shown, the end
// of NotifyFailed.
const (
	NotifyHintWindows = "check that Windows can show notifications and that you can change your own " +
		"registry settings, then start redit-local run again."
	NotifyHintMac = "check in System Settings, Notifications, that Script Editor or osascript may show " +
		"notifications, then start redit-local run again."
	NotifyHintLinux = "check that your desktop shows notifications, then start redit-local run again."
)
