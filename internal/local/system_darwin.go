package local

// systemEditor is the editor macOS opens text files in, used when the
// settings name none: open -t asks LaunchServices for the default text
// editor (docs/research/local-editors.md, Choosing the default editor). It
// returns at once, so the prompt finishes the session.
func systemEditor() (EditorRule, bool) {
	return EditorRule{
		Display: "the default text editor",
		Program: "open",
		Args:    []string{"-t"},
	}, true
}

// systemEditorNote is said with the system's editor: TextEdit, the usual
// one, changes quotes and text as you type, which can break a config file
// (docs/DESIGN.md).
const systemEditorNote = "If that is TextEdit, turn off smart quotes, smart dashes and text replacement in its settings, " +
	"which change what you type in a config file."
