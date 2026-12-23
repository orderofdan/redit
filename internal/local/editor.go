package local

import (
	"bufio"
	"context"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/orderofdan/redit/internal/output"
)

// An editorChoice asks which of the editors found on this computer
// redit-local opens files in, and saves the answer in the settings file.
type editorChoice struct {
	file    string       // the settings file
	found   []EditorRule // the editors installed here, from InstalledEditors
	current Settings     // what the settings choose now
}

// errStopped is a question the user stopped, with Ctrl+C or a signal.
var errStopped = errors.New("stopped at the question")

// ask lists the editors by number, reads one answer, and saves the editor
// chosen. Enter alone, or anything that is not a number, keeps the one used
// now: the default, when nothing is chosen, is then saved, so setup does not
// ask again; a chosen editor, or the one chosen now, is kept as it is.
// It gives errStopped when the user stopped, or why the choice could not be
// saved.
func (c editorChoice) ask(say func(string), read func() (string, bool)) error {
	names := make([]string, len(c.found))
	for i := range c.found {
		names[i] = c.found[i].Display
	}
	now := c.now()
	for _, line := range output.ChooseEditor(names, now) {
		say(line)
	}
	say(output.AskEditor())
	answer, ok := read()
	if !ok {
		return errStopped
	}
	picked, ok := numbered(answer, len(c.found))
	if !ok && now.Default != "" {
		picked, ok = c.index(
			c.current.systemName(),
		), true // keeps the default, and saves it, so it is chosen from now on
	}
	if !ok || c.found[picked].Name == c.current.Editor {
		say(output.EditorKept())
		return nil
	}
	if err := SaveEditor(c.file, c.found[picked].Name); err != nil {
		return err
	}
	say(output.EditorSaved(c.found[picked].Display, c.file))
	return nil
}

// now says which editor is used now: the user's own command, a chosen rule,
// one that is chosen but not installed, or the default when nothing is
// chosen and the default is installed.
func (c editorChoice) now() output.EditorNow {
	display := func(name string) (string, bool) {
		for i := range c.found {
			if c.found[i].Name == name {
				return c.found[i].Display, true
			}
		}
		return "", false
	}
	switch {
	case len(c.current.EditorCommand) > 0:
		return output.EditorNow{Own: c.current.ChosenEditor().Display}
	case c.current.Editor == "":
		if name, ok := display(c.current.systemName()); ok {
			return output.EditorNow{Default: name}
		}
		return output.EditorNow{System: c.current.ChosenEditor().Display}
	}
	if name, ok := display(c.current.Editor); ok {
		return output.EditorNow{Chosen: name}
	}
	if r := Rule(c.current.Editor); r != nil {
		return output.EditorNow{Missing: r.Display}
	}
	return output.EditorNow{Missing: c.current.Editor} // a rule this system does not have
}

// index is the position of the rule of that name among the editors found.
func (c editorChoice) index(name string) int {
	return slices.IndexFunc(c.found, func(r EditorRule) bool { return r.Name == name })
}

// numbered reads an answer as one of count items numbered from 1, and gives
// its index, or false for anything else.
func numbered(answer string, count int) (int, bool) {
	n, err := strconv.Atoi(strings.TrimSpace(answer))
	return n - 1, err == nil && n >= 1 && n <= count
}

// editorQuestion is the question setup asks first: only when the settings
// choose no editor and more than one is found, since with one there is
// nothing to choose; otherwise nil.
func editorQuestion(file string, settings Settings, found []EditorRule) *editorChoice {
	if settings.Editor != "" || len(settings.EditorCommand) > 0 || len(found) < 2 {
		return nil
	}
	return &editorChoice{file: file, current: settings, found: found}
}

// saveProblem is the line for a choice that could not be saved: what is
// wrong with the settings file, or why it could not be written.
func saveProblem(err error, file string) string {
	if settingsErr, ok := errors.AsType[*SettingsError](err); ok {
		return settingsErr.Problem()
	}
	return output.EditorNotSaved(file, err)
}

// RunEditor is redit-local editor: it lists the editors found on this
// computer, says which is used now, and saves the one the user picks.
func RunEditor(ctx context.Context, in io.Reader, out, errs io.Writer) int {
	return runEditor(ctx, in, out, errs, editorsHere{InstalledEditors(), systemEditor})
}

// editorsHere are the editors installed on this computer, and the way to find
// the system's text editor, which tests replace.
type editorsHere struct {
	found  []EditorRule
	system func() (EditorRule, bool)
}

// runEditor is RunEditor with the editors here given.
func runEditor(ctx context.Context, in io.Reader, out, errs io.Writer, here editorsHere) int {
	found := here.found
	say := func(line string) { _ = output.Say(out, line) } // the terminal is gone if this fails
	problem := func(line string) int {
		_ = output.Say(errs, line) // as above
		return exitFailed
	}
	file, err := SettingsFile()
	var settings Settings
	if err == nil {
		settings, err = loadForChoice(file, here.system)
	}
	switch {
	case err != nil:
		return problem(startProblem(err, file))
	case len(found) == 0 && len(settings.EditorCommand) > 0:
		say(output.EditorOwnOnly(programName(settings.EditorCommand[0])))
		return exitOK
	case len(found) == 0:
		return problem(output.NoEditorsFound(file))
	}
	reader := newAnswerReader(bufio.NewReader(in))
	defer reader.stop()
	err = editorChoice{file: file, found: found, current: settings}.ask(say, func() (string, bool) {
		return reader.read(ctx)
	})
	switch {
	case errors.Is(err, errStopped):
		say(output.EditorCancelled())
		return exitFailed
	case err != nil:
		return problem(saveProblem(err, file))
	}
	return exitOK
}
