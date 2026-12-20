package local

import (
	"os"
	"slices"

	"github.com/orderofdan/redit/internal/output"
)

// An EditorRule is a built-in way to start an editor (docs/research/local-editors.md):
// its name in the settings, the name the user hears, the program, and the
// arguments before the file's path. Whether an editor waits for its window
// comes with wait mode in M3. A rule finds its program where it is
// installed: exe is the program's file name, which the system's list of
// installed programs may hold, "" for a program that is only ever at its
// places, and places are the usual paths, tried after. A rule with oneFile
// set is an editor that opens one file per start, such as classic Notepad.
type EditorRule struct {
	Name    string
	Display string
	Program string
	Args    []string
	exe     string
	places  []string
	oneFile bool
}

// Rule gives the built-in rule of that name, with its program found where it
// is installed, or at its first usual place when it is not; or nil.
func Rule(name string) *EditorRule {
	for _, r := range rules() {
		if r.Name == name {
			r.Program, _ = r.find(listedPrograms, isFile)
			return &r
		}
	}
	return nil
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
	for _, r := range all {
		if program, ok := r.find(listed, isFile); ok {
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
	var names []string
	for _, r := range rules() {
		names = append(names, r.Name)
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
	case SettingsBadSeveralFiles:
		return output.SettingsBadSeveralFiles(e.File, e.Value)
	case SettingsBothEditors:
		return output.SettingsBothEditors(e.File)
	case SettingsUnknownRule:
		return output.SettingsUnknownRule(e.File, e.Value, RuleNames())
	case SettingsEmptyCommand:
		return output.SettingsEmptyCommand(e.File)
	default:
		return output.SettingsNoEditor(e.File)
	}
}
