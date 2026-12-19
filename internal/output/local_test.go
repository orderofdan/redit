package output

import (
	"errors"
	"testing"
)

func TestLocal(t *testing.T) {
	t.Parallel()
	const file = `C:\Users\u\AppData\Roaming\redit\settings.toml`
	tests := []lineTest{
		{
			"unreadable",
			SettingsUnreadable(file, errors.New("access is denied")),
			"Problem: redit-local cannot read its " +
				`settings file ` + file + ` (access is denied). Check that you can open it, then start redit-local again.`,
		},
		{
			"not TOML",
			SettingsNotTOML(file, 3),
			"Problem: the settings file " + file + " is not valid TOML at line 3. " +
				"Fix that line; the settings are described at https://github.com/orderofdan/redit/blob/main/docs/SETTINGS.md",
		},
		{
			"unknown keys",
			SettingsUnknownKeys(file, []string{"edtor", "extra"}),
			"Problem: the settings file " + file +
				" has keys redit-local does not know: edtor and extra. Remove them or fix their spelling; the keys are port, " +
				"editor and editor_command, in lower case.",
		},
		{
			"wrong type",
			SettingsWrongType(file, "port", "text"),
			"Problem: the settings file " + file +
				" sets port to text. It must be a whole number from 1 to 65535.",
		},
		{
			"wrong command",
			SettingsWrongType(file, "editor_command", "text"),
			"Problem: the settings file " + file +
				" sets editor_command to text. It must be a list of text: the program, then its arguments.",
		},
		{
			"bad port",
			SettingsBadPort(file, "70000"),
			"Problem: the settings file " + file + " sets port to 70000, " +
				"which is not a port. Use a whole number from 1 to 65535; the default is 23348.",
		},
		{"both editors", SettingsBothEditors(file), "Problem: the settings file " + file +
			" sets both editor and editor_command. Keep one of them."},
		{
			"unknown rule",
			SettingsUnknownRule(file, "vi", []string{"notepad", "notepad++"}),
			"Problem: the settings file " +
				file + " names the editor rule vi, which redit-local does not have. The rules are notepad and notepad++; " +
				"for another editor, set editor_command instead.",
		},
		{
			"no rules",
			SettingsUnknownRule(file, "", nil),
			"Problem: the settings file " + file + " names the editor rule " +
				"with no name, which redit-local does not have. There are no editor rules on this computer yet; " +
				"set editor_command to your editor's command instead.",
		},
		{"empty command", SettingsEmptyCommand(file), "Problem: the settings file " + file +
			" sets editor_command without a program. Put the program first in the list, then its arguments."},
		{
			"no editor",
			SettingsNoEditor("/home/u/.config/redit/settings.toml"),
			"Problem: redit-local does not know which " +
				"editor to start. Set editor_command in /home/u/.config/redit/settings.toml to your editor's command, " +
				"for example: editor_command = ['gedit']",
		},
	}
	checkLines(t, tests)
}
