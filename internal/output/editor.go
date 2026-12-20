package output

import (
	"strconv"
	"strings"
)

// EditorNow is the editor redit-local uses now, as the list of editors says
// it: Chosen, the name of the rule the settings choose, or Default, the name
// of the rule used because none is chosen; Own, the program of the user's own
// command; or Missing, the name of a chosen rule that is not installed.
type EditorNow struct {
	Chosen, Default, Own, Missing string
}

// ChooseEditor lists the editors found on this computer by number, for the
// user to choose which redit-local opens files in, and says which is used
// now.
func ChooseEditor(names []string, now EditorNow) string {
	var line strings.Builder
	line.WriteString("Choose: the editor redit-local opens files in.")
	for i, name := range names {
		line.WriteString(" " + strconv.Itoa(i+1) + ", " + name)
		switch name {
		case now.Chosen:
			line.WriteString(", chosen now")
		case now.Default:
			line.WriteString(", used now by default")
		}
		line.WriteString(".")
	}
	if now.Own != "" {
		line.WriteString(" Your own command, " + now.Own + ", is chosen now.")
	}
	if now.Missing != "" {
		line.WriteString(" Your choice, " + now.Missing + ", is not installed on this computer.")
	}
	return line.String()
}

// AskEditor asks for the number of the editor to choose.
func AskEditor() string {
	return "Which editor? Type its number and press Enter; anything else keeps the editor as it is."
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
