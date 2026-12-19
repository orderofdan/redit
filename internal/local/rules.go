package local

import "github.com/orderofdan/redit/internal/output"

// An EditorRule is a built-in way to start an editor (docs/research/local-editors.md):
// its name in the settings, the name the user hears, the program, and the
// arguments before the file's path. Whether an editor waits for its window
// comes with wait mode in M3.
type EditorRule struct {
	Name    string
	Display string
	Program string
	Args    []string
}

// Rule gives the built-in rule of that name, or nil.
func Rule(name string) *EditorRule {
	for _, r := range rules() {
		if r.Name == name {
			return &r
		}
	}
	return nil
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
		return output.SettingsUnknownKeys(e.File, e.Keys)
	case SettingsWrongType:
		return output.SettingsWrongType(e.File, e.Key, e.Found)
	case SettingsBadPort:
		return output.SettingsBadPort(e.File, e.Value)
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
