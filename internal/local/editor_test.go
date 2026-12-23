package local

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// testEditors are two editors as if found installed.
var testEditors = []EditorRule{
	{Name: "notepad", Display: "Notepad"},
	{Name: "notepad++", Display: "Notepad++"},
}

// testNames are the names the list says for testEditors.
var testNames = []string{"Notepad", "Notepad++"}

// The choice lists the editors and saves the one picked by number. No
// number, or one out of range, keeps the one used now, and saves it when it is
// the system's editor, Notepad here; the editor chosen now is kept as it is. A stop gives errStopped; a settings file with another problem is
// not written, and its problem is given.
func TestEditorChoiceAsk(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, answer, old string
		current           Settings
		stopped           bool
		saved             bool // the last line says Notepad++ was saved
		kept              bool // the last line says the editor is kept
		wantErr           bool
	}{
		{name: "picked", answer: "2\n", saved: true},
		{name: "no answer", answer: "", kept: true},
		{name: "Enter alone", answer: "\n", kept: true},
		{name: "out of range", answer: "3\n", kept: true},
		{
			name:    "the one chosen now",
			answer:  " 2 \n",
			current: Settings{Editor: "notepad++"},
			kept:    true,
		},
		{name: "stopped", stopped: true, wantErr: true},
		{name: "a broken file", answer: "1\n", old: "colour = 'blue'\n", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			file := filepath.Join(t.TempDir(), "redit", "settings.toml")
			if tt.old != "" {
				writeFiles(t, map[string]string{file: tt.old})
			}
			choice := editorChoice{
				file:    file,
				found:   testEditors,
				current: withNotepadSystem(tt.current),
			}
			now := choice.now()
			want := slices.Concat(output.ChooseEditor(testNames, now), []string{output.AskEditor()})
			savedDefault := tt.kept && now.Default != ""
			switch {
			case tt.saved:
				want = append(want, output.EditorSaved("Notepad++", file))
			case savedDefault:
				want = append(want, output.EditorSaved(now.Default, file))
			case tt.kept:
				want = append(want, output.EditorKept())
			}
			var said []string
			err := choice.ask(
				func(line string) { said = append(said, line) },
				func() (string, bool) { return tt.answer, !tt.stopped },
			)
			if (err != nil) != tt.wantErr || tt.stopped != errors.Is(err, errStopped) ||
				strings.Join(said, "\n") != strings.Join(want, "\n") {
				t.Errorf("error %v, said %q; want %q", err, said, want)
			}
			text, _ := readTestFile(file)
			if tt.saved && !strings.Contains(string(text), `editor = "notepad++"`) ||
				savedDefault && !strings.Contains(string(text), `editor = "notepad"`) ||
				tt.old != "" && string(text) != tt.old {
				t.Errorf("the file holds %q", text)
			}
		})
	}
}

// The list says which editor is used now: the user's own command, a chosen
// rule, a chosen one that is not installed, or the default when nothing is
// chosen and it is installed.
func TestEditorNow(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		current Settings
		found   []EditorRule
		want    output.EditorNow
	}{
		{
			"own command",
			Settings{EditorCommand: []string{`C:\Tools\MyEditor.exe`}},
			testEditors,
			output.EditorNow{Own: programName(`C:\Tools\MyEditor.exe`)},
		},
		{
			"own command of open -a",
			Settings{EditorCommand: []string{"open", "-a", "TextEdit"}},
			testEditors,
			output.EditorNow{Own: "TextEdit"},
		},
		{
			"chosen",
			Settings{Editor: "notepad++"},
			testEditors,
			output.EditorNow{Chosen: "Notepad++"},
		},
		{
			"chosen, not installed",
			Settings{Editor: "notepad++"},
			testEditors[:1],
			output.EditorNow{Missing: missingName()},
		},
		{
			"nothing chosen",
			withNotepadSystem(Settings{}),
			testEditors,
			output.EditorNow{Default: "Notepad"},
		},
		{
			"nothing chosen, the default not listed", // named on the Choose line (RD-51)
			withNotepadSystem(Settings{}),
			testEditors[1:],
			output.EditorNow{System: "Notepad"},
		},
	}
	for _, tt := range tests {
		if got := (editorChoice{found: tt.found, current: tt.current}).now(); got != tt.want {
			t.Errorf("%s: got %+v, want %+v", tt.name, got, tt.want)
		}
	}
}

// missingName is how the list names Notepad++ when it is chosen but not
// installed: by its rule's name for the user, or as written where this
// system has no such rule.
func missingName() string {
	if r := Rule("notepad++"); r != nil {
		return r.Display
	}
	return "notepad++"
}

// setup asks only when the settings choose no editor and there is more than
// one to choose from.
func TestEditorQuestion(t *testing.T) {
	t.Parallel()
	if q := editorQuestion(
		"s.toml",
		Settings{},
		testEditors,
	); q == nil || q.file != "s.toml" ||
		len(q.found) != 2 {
		t.Errorf("nothing chosen, two found: %+v", q)
	}
	for name, settings := range map[string]Settings{
		"an editor chosen": {Editor: "notepad"}, "a command": {EditorCommand: []string{"ed"}},
	} {
		if q := editorQuestion("s.toml", settings, testEditors); q != nil {
			t.Errorf("%s: asked", name)
		}
	}
	if q := editorQuestion("s.toml", Settings{}, testEditors[:1]); q != nil {
		t.Error("one found: asked")
	}
}

// A choice that could not be saved says what is wrong with the settings, or
// why the file could not be written.
func TestSaveProblem(t *testing.T) {
	t.Parallel()
	settingsErr := &SettingsError{
		File: "s.toml",
		Kind: SettingsUnknownKeys,
		Keys: []string{"colour"},
	}
	if got := saveProblem(settingsErr, "s.toml"); got != settingsErr.Problem() {
		t.Errorf("a settings problem: %q", got)
	}
	written := errors.New("no space left on device")
	if got := saveProblem(written, "s.toml"); got != output.EditorNotSaved("s.toml", written) {
		t.Errorf("a write that failed: %q", got)
	}
}

// redit-local editor, through Main, lists the editors found here and saves
// the first when asked; where it knows none, it says so.
func TestRunEditor(t *testing.T) {
	placesIn(t)
	file := settingsFileIn(t)
	found := InstalledEditors()
	var out, errs strings.Builder
	status := Main([]string{"editor"}, strings.NewReader("1\n"), &out, &errs)
	if len(found) == 0 {
		if status != exitFailed || errs.String() != output.NoEditorsFound(file)+"\n" {
			t.Errorf("status %d, said %q, errors %q", status, out.String(), errs.String())
		}
		return
	}
	if status != exitOK ||
		!strings.HasSuffix(out.String(), output.EditorSaved(found[0].Display, file)+"\n") {
		t.Errorf("status %d, said %q, errors %q", status, out.String(), errs.String())
	}
	if settings, err := LoadSettings(file); err != nil || settings.Editor != found[0].Name {
		t.Errorf("the settings: %+v, %v", settings, err)
	}
}

// With the editors given: the end of the input keeps the editor used now,
// saving the default where there is one, a stop says so and fails, and with
// none found, the user's own command is kept, or redit-local says it knows
// none.
func TestRunEditorCases(t *testing.T) {
	placesIn(t)
	file := settingsFileIn(t)
	run := func(ctx context.Context, found []EditorRule) (int, string, string) {
		var out, errs strings.Builder
		status := runEditor(
			ctx,
			strings.NewReader(""),
			&out,
			&errs,
			editorsHere{found, notepadSystem},
		)
		return status, out.String(), errs.String()
	}
	kept := output.EditorSaved("Notepad", file) // the system's editor, now chosen
	if status, out, _ := run(
		t.Context(),
		testEditors,
	); status != exitOK ||
		!strings.HasSuffix(out, kept+"\n") {
		t.Errorf("the end of the input: %d, %q", status, out)
	}
	stopped, cancel := context.WithCancel(t.Context())
	cancel()
	if status, out, _ := run(stopped, testEditors); status != exitFailed ||
		!strings.HasSuffix(out, output.EditorCancelled()+"\n") {
		t.Errorf("stopped: %d, %q", status, out)
	}
	if status, _, errs := run(
		t.Context(),
		nil,
	); status != exitFailed ||
		errs != output.NoEditorsFound(file)+"\n" {
		t.Errorf("none found: %d, %q", status, errs)
	}
	writeFiles(t, map[string]string{file: "editor_command = ['gedit']\n"})
	if status, out, _ := run(
		t.Context(),
		nil,
	); status != exitOK ||
		out != output.EditorOwnOnly("gedit")+"\n" {
		t.Errorf("none found, a command set: %d, %q", status, out)
	}
	if status := runEditor(
		t.Context(),
		strings.NewReader("1\n"),
		io.Discard,
		io.Discard,
		editorsHere{testEditors, notepadSystem},
	); status != exitOK {
		t.Errorf("picked: %d", status)
	}
}

// setup asks which editor first, before anything about the server, and
// saves it; a stop at that question stops setup with nothing changed.
func TestSetupChoosesEditor(t *testing.T) {
	t.Parallel()
	s := newSetup(t, "2\n", &scripted{})
	key := s.keyText(t)
	s.server.answers = []string{probeAnswer(core.Sum(key), core.Sum(testProgram), core.DirPrivate)}
	config, _, _ := core.SetHostBlock("", "web1", []string{forward}, false)
	s.config(t, config)
	file := filepath.Join(t.TempDir(), "settings.toml")
	s.editor = editorQuestion(file, Settings{}, testEditors)
	want := strings.Join(append(
		output.ChooseEditor(testNames, s.editor.now()),
		output.AskEditor(),
		output.EditorSaved("Notepad++", file),
		output.SetupUnchanged("web1"),
	), "\n") + "\n"
	if s.Run(t.Context()) != exitOK || s.out.String() != want {
		t.Errorf("said %q, errors %q; want %q", s.out, s.err, want)
	}
	stopped := newSetup(t, "", &scripted{})
	stopped.editor = editorQuestion(file, Settings{}, testEditors)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if stopped.Run(ctx) != exitFailed ||
		!strings.HasSuffix(stopped.out.String(), output.SetupStoppedAtQuestion("web1")+"\n") ||
		len(stopped.server.scripts) != 0 {
		t.Errorf("stopped: said %q, %d scripts", stopped.out, len(stopped.server.scripts))
	}
}
