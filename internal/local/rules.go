package local

import (
	"os"
	"slices"
	"strconv"

	"github.com/orderofdan/redit/internal/output"
)

// An EditorRule is a built-in way to start an editor (docs/research/local-editors.md):
// its name in the settings, the name the user hears, the program, and the
// arguments before the file's path. A rule finds its program where it is
// installed: exe is the program's file name, which the system's list of
// installed programs may hold, "" for a program that is only ever at its
// places, and places are the usual paths, tried after. A rule with oneFile
// set is an editor that opens one file per start, such as classic Notepad.
// The option lineArg starts the editor at a line, followed by the number with
// no space, such as Notepad++'s -n; it is "" for an editor without one. A
// rule that waits is an editor whose process stays until its window closes,
// so closing it applies (decision 0005). A rule may also need variables in
// the editor's environment, and arguments that depend on where its program
// was found, which come first.
type EditorRule struct {
	Name    string
	Display string
	Program string
	Args    []string
	exe     string
	places  []string
	oneFile bool
	lineArg string
	waits   bool // the editor's process stays until its window closes
	env     []string
	argsFor func(program string) ([]string, error)
	// gotoArg is an option followed by the file and its line, FILE:LINE,
	// as VS Code's --goto, for an editor without a lineArg; fileLine is the
	// line AtLine gave it (RD-50). A copy's path with a colon after its
	// volume, as under a home folder with one, gets no line (RD-51); a copy's
	// own name never holds one, since core.SafeName replaces it.
	gotoArg  string
	fileLine int
}

// AtLine is the rule with its option to start at the line added to its
// arguments, when it has one and the line is a line: redit sends 0 for none.
func (r EditorRule) AtLine(line int) EditorRule {
	switch {
	case line <= 0:
	case r.lineArg != "":
		r.Args = append(slices.Clip(r.Args), r.lineArg+strconv.Itoa(line))
	case r.gotoArg != "":
		r.fileLine = line // groups puts it, and gotoArg, with the one file
	}
	return r
}

// Rule gives the built-in rule of that name, with its program found where it
// is installed, or at its first usual place when it is not; or nil.
func Rule(name string) *EditorRule {
	all := rules()
	for i := range all {
		if r := &all[i]; r.Name == name {
			r.Program, _ = r.find(listedPrograms, isFile)
			return r
		}
	}
	return nil
}

// vscodeRule is Visual Studio Code on every system, its program exe found at
// places: it waits for the files' tabs with --wait, in a new window, and
// starts at a line with --goto FILE:LINE. On macOS and Linux exe is its code
// command, a script redit-local may start directly; Windows adds what runs
// Code.exe as that command does (RD-49, RD-51).
func vscodeRule(exe string, places []string) EditorRule {
	return EditorRule{
		Name: "vscode", Display: "Visual Studio Code", exe: exe,
		Args: []string{"--wait", "--new-window"}, waits: true, gotoArg: "--goto", places: places,
	}
}

// InstalledEditors are the built-in rules whose program is installed here,
// each with the program as found, in the order of the rules.
func InstalledEditors() []EditorRule {
	return installedRules(rules(), listedPrograms, isFile)
}

// installedRules keeps the rules whose program find finds, with that program.
func installedRules(
	all []EditorRule,
	listed func(exe string) []string,
	isFile func(string) bool,
) []EditorRule {
	var found []EditorRule
	for i := range all {
		if program, ok := all[i].find(listed, isFile); ok {
			r := all[i]
			r.Program = program
			found = append(found, r)
		}
	}
	return found
}

// find gives where the rule's program is: the first that is a file of the
// paths listed gives for its file name, when it has one, then of its usual
// places; or, with false, its first usual place, for a message that names it.
func (r EditorRule) find(
	listed func(exe string) []string,
	isFile func(string) bool,
) (string, bool) {
	var candidates []string
	if r.exe != "" {
		candidates = listed(r.exe)
	}
	for _, candidate := range slices.Concat(candidates, r.places) {
		if isFile(candidate) {
			return candidate, true
		}
	}
	return r.places[0], false
}

// isFile says whether a path is a file, following links.
func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// RuleNames are the names of the built-in rules, for a message that lists them.
func RuleNames() []string {
	all := rules()
	names := make([]string, len(all))
	for i := range all {
		names[i] = all[i].Name
	}
	return names
}

// Problem is the line redit-local prints for a settings problem.
func (e *SettingsError) Problem() string {
	switch e.Kind {
	case SettingsUnreadable:
		return output.SettingsUnreadable(e.File, e.Err)
	case SettingsNotTOML:
		return output.SettingsNotTOML(e.File, e.Line)
	case SettingsUnknownKeys:
		return output.SettingsUnknownKeys(e.File, e.Keys, settingsKeys)
	case SettingsWrongType:
		return output.SettingsWrongType(e.File, e.Key, e.Found)
	case SettingsBadPort:
		return output.SettingsBadPort(e.File, e.Value)
	case SettingsBadWord:
		return output.SettingsBadWord(e.File, e.Key, e.Value)
	case SettingsBothEditors:
		return output.SettingsBothEditors(e.File)
	case SettingsUnknownRule:
		return output.SettingsUnknownRule(e.File, e.Value, RuleNames())
	case SettingsEmptyCommand:
		return output.SettingsEmptyCommand(e.File)
	case SettingsWaitsWithoutCommand:
		return output.SettingsWaitsWithoutCommand(e.File)
	default:
		return output.SettingsNoEditor(e.File, len(InstalledEditors()) > 0)
	}
}
