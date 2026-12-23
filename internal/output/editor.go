package output

// EditorNow is the editor redit-local uses now, as the list of editors says
// it: Chosen, the name of the rule the settings choose, or Default, the name
// of the rule used because none is chosen; Own, the program of the user's own
// command; Missing, the name of a chosen rule that is not installed; or
// System, the system's default editor, used because none is chosen, when it
// is not one of the list's (RD-51).
type EditorNow struct {
	Chosen, Default, Own, Missing, System string
}

// ChooseEditor lists the editors found on this computer by number, for the
// user to choose which redit-local opens files in: a Choose line, which also
// names the user's own command or a choice that is not installed, then one
// line per editor, so a screen reader says each on its own.
func ChooseEditor(names []string, now EditorNow) []string {
	head := "Choose: the editor redit-local opens files in"
	switch {
	case now.Own != "":
		head += "; your own command, " + now.Own + ", is chosen now"
	case now.Missing != "":
		head += "; your choice, " + now.Missing + ", is not installed on this computer"
	case now.System != "":
		head += "; the system's default, " + now.System + ", is used now"
	}
	lines := []string{head + "."}
	for i, name := range names {
		line := numbered(i, name)
		switch name {
		case now.Chosen:
			line += ", chosen now"
		case now.Default:
			line += ", used now by default"
		}
		lines = append(lines, line+".")
	}
	return lines
}

// AskEditor asks for the number of the editor to choose.
func AskEditor() string {
	return "Which editor? Type its number and press Enter, or press Enter alone to keep the one used now."
}

// EditorSaved says the chosen editor is saved in the settings file.
func EditorSaved(editor, file string) string {
	return "Saved " + editor + " as your editor, in " + file + ". If redit-local run is running, stop it and " +
		"start it again."
}

// EditorKept says the editor stays as it was.
func EditorKept() string {
	return "Kept: the editor is as it was."
}

// EditorCancelled says the choice was stopped, and the editor stays.
func EditorCancelled() string {
	return "Cancelled: the editor is as it was."
}

// EditorOwnOnly says the user's own command is the editor, and redit-local
// knows no other on this computer to choose from.
func EditorOwnOnly(own string) string {
	return "Kept: your own command, " + own + ", is the editor; redit-local knows no other editor on this computer."
}

// EditorNotSaved says the chosen editor could not be written to the settings
// file.
func EditorNotSaved(file string, err error) string {
	return problem(
		"redit-local could not save your editor in "+file+": "+reason(err),
		"Check that you can write to that folder, then choose again with redit-local editor.",
	)
}

// NoEditorsFound says redit-local found none of the editors it knows on this
// computer.
func NoEditorsFound(file string) string {
	return problem(
		"redit-local found no editor it knows how to start on this computer",
		setCommand(file),
	)
}
