package output

import "strconv"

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

// SettingsUnknownKeys names keys the settings file has that are not settings.
func SettingsUnknownKeys(file string, keys []string) string {
	return problem(
		"the settings file "+file+" has keys redit-local does not know: "+list(keys),
		"Remove them or fix their spelling; the keys are port, editor and editor_command, in lower case.",
	)
}

// SettingsWrongType says a setting has a value of the wrong kind, and what it
// must be.
func SettingsWrongType(file, key, found string) string {
	want := map[string]string{
		"port":           "a whole number from 1 to 65535",
		"editor":         "the name of an editor rule, in quotes",
		"editor_command": "a list of text: the program, then its arguments",
	}[key]
	return problem("the settings file "+file+" sets "+key+" to "+found, "It must be "+want+".")
}

// SettingsBadPort says the port is not one a program can listen on.
func SettingsBadPort(file, value string) string {
	return problem("the settings file "+file+" sets port to "+value+", which is not a port",
		"Use a whole number from 1 to 65535; the default is 23348.")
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
		next = "The rules are " + list(rules) + "; for another editor, set editor_command instead."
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

// SettingsNoEditor says no editor is set where redit-local has no default.
func SettingsNoEditor(file string) string {
	return problem(
		"redit-local does not know which editor to start",
		"Set editor_command in "+file+" to your editor's command, for example: editor_command = ['gedit']",
	)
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
