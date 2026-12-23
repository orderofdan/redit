package local

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// ChosenEditor is the editor the settings choose: the user's own command, or a
// built-in rule. A command is named after its program, so messages say
// "editor" for C:\Tools\editor.exe. With neither, it is the system's text
// editor, which LoadSettings found, or reported missing.
func (s Settings) ChosenEditor() EditorRule {
	if len(s.EditorCommand) > 0 {
		display := programName(s.EditorCommand[0])
		if app, ok := core.OpenAppName(s.EditorCommand); ok { // open -a TextEdit is TextEdit
			display = app
		}
		return EditorRule{
			Display: display,
			Program: s.EditorCommand[0],
			Args:    s.EditorCommand[1:],
			waits:   s.EditorWaits,
		}
	}
	if s.Editor == "" {
		if s.system == nil { // LoadSettings finds one, or says there is none
			return EditorRule{}
		}
		return *s.system
	}
	return *Rule(s.Editor)
}

// A LaunchError is an editor that could not be started. Program is the
// program as found, such as code.cmd for code, or as given when NotFound says
// it was not found: not there, not on PATH, or only in the current folder,
// which Go refuses to run from.
type LaunchError struct {
	Editor   EditorRule
	Program  string
	NotFound bool
	Err      error
}

func (e *LaunchError) Error() string {
	return fmt.Sprintf("start %s (%s): %v", e.Editor.Display, e.Program, e.Err)
}

func (e *LaunchError) Unwrap() error { return e.Err }

// errNotProgram is an editor Windows would not start directly.
var errNotProgram = errors.New("the editor is not a program Windows starts directly")

// errIsFolder and errIsApp are an editor_command whose program is a folder,
// or a macOS app, which is a folder too, rather than a program.
var (
	errIsFolder = errors.New("the editor is a folder")
	errIsApp    = errors.New("the editor is a macOS app")
	// A plain file the user may not run, on macOS and Linux, which
	// LookPath reports as permission denied.
	errNotRunnable = errors.New("the editor is a file you may not run")
	// A VS Code without the cli.js its bin\code.cmd names (RD-49).
	errNoVSCodeCLI = errors.New("VS Code has no cli.js where its bin\\code.cmd says")
)

// Problem is the line redit-local prints for an editor it could not start,
// naming the settings file where the editor is chosen.
func (e *LaunchError) Problem(settingsFile string) string {
	switch {
	case errors.Is(e.Err, errNotProgram):
		return output.EditorNotProgram(e.Program, settingsFile)
	case errors.Is(e.Err, errIsApp):
		return output.EditorIsApp(e.Program, settingsFile)
	case errors.Is(e.Err, errIsFolder):
		return output.EditorIsFolder(e.Program, settingsFile)
	case errors.Is(e.Err, errNotRunnable):
		return output.EditorNotRunnable(e.Program, settingsFile)
	case errors.Is(e.Err, errNoVSCodeCLI):
		return output.EditorNoVSCodeCLI(e.Program, settingsFile)
	case e.NotFound && filepath.Base(e.Program) == e.Program:
		return output.EditorNotOnPath(e.Program, settingsFile)
	case e.NotFound:
		return output.EditorNotFound(e.Editor.Display, e.Program, settingsFile)
	}
	cause := e.Err
	if execErr, ok := errors.AsType[*exec.Error](cause); ok {
		cause = execErr.Err // without Go's quoted copy of the path
	}
	return output.EditorNotStarted(e.Editor.Display, e.Program, settingsFile, cause)
}

// Locate finds the editor's program as Windows would find it, and checks
// that it starts directly, without starting it; a LaunchError says why not.
func (r EditorRule) Locate() (string, error) {
	program, err := exec.LookPath(r.Program)
	if err != nil {
		notFound := errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) ||
			errors.Is(err, exec.ErrDot)
		if what := notAProgram(r.Program, err); what != nil {
			return "", &LaunchError{Editor: r, Program: r.Program, Err: what}
		}
		return "", &LaunchError{Editor: r, Program: r.Program, NotFound: notFound, Err: err}
	}
	if !startsDirectly(program) {
		return "", &LaunchError{Editor: r, Program: program, Err: errNotProgram}
	}
	return program, nil
}

// notAProgram says what a program given with its folder is, when it is there
// but is no program to start, by LookPath's error: a macOS app, which is a
// folder ending in .app, another folder, on Windows, which starts only a
// program with an extension such as .exe, a file without one, which LookPath
// reports as not found, and on macOS and Linux a file the user may not run,
// which it reports as permission denied. Anything else, or a name to look up
// on PATH, gives nil.
func notAProgram(program string, lookErr error) error {
	if filepath.Base(program) == program {
		return nil
	}
	info, err := os.Stat(program)
	switch {
	case err != nil:
		return nil //nolint:nilerr // nothing there: LookPath's own error says it
	case info.IsDir() && strings.EqualFold(filepath.Ext(strings.TrimRight(program, `/\`)), ".app"):
		return errIsApp
	case info.IsDir():
		return errIsFolder
	case !info.Mode().IsRegular():
		return nil
	case errors.Is(lookErr, exec.ErrNotFound) || errors.Is(lookErr, fs.ErrNotExist):
		return errNotProgram
	case errors.Is(lookErr, fs.ErrPermission) && info.Mode().Perm()&0o111 == 0:
		// No one may run it: chmod +x helps. A file someone may run, or one
		// on a drive mounted without exec, is said as permission denied.
		return errNotRunnable
	}
	return nil
}

// colonAfterVolume says whether a path holds a colon after its volume, such
// as a drive letter, which an editor reading FILE:LINE could take for the
// line; such a path gets no line (RD-51).
func colonAfterVolume(path string) bool {
	return strings.Contains(path[len(filepath.VolumeName(path)):], ":")
}

// groups are the files for each start: all at once, or one per start with
// perFile or for an editor that opens one file per start; one file with a
// line for gotoArg comes after that option, with the line after a colon.
func (r EditorRule) groups(files []string, perFile bool) [][]string {
	if r.fileLine > 0 && len(files) == 1 && !colonAfterVolume(files[0]) {
		files = []string{r.gotoArg, files[0] + ":" + strconv.Itoa(r.fileLine)}
		return [][]string{files} // one file: a window of its own either way
	}
	if !perFile && !r.oneFile {
		return [][]string{files}
	}
	groups := make([][]string, 0, len(files))
	for _, file := range files {
		groups = append(groups, []string{file})
	}
	return groups
}

// startArgs are the arguments before the files, for the program found: the
// rule's, after those its program's place gives, as for VS Code.
func (r EditorRule) startArgs(program string) ([]string, error) {
	if r.argsFor == nil {
		return r.Args, nil
	}
	first, err := r.argsFor(program)
	if err != nil {
		return nil, &LaunchError{Editor: r, Program: program, Err: err}
	}
	return slices.Concat(first, r.Args), nil
}

// Start starts the editor on the files: its exact program and arguments, then
// each file's real path, never "open with the default app", which on Windows
// shows a "Pick an app" dialog for .conf and files without an extension. With
// perFile, or for an editor that takes one file, such as classic Notepad, it
// starts the editor once for each file, so each gets a window of its own;
// otherwise once with every file. The program is found first, as Windows
// would find it, so the check that it starts directly sees what really runs.
// Start does not wait for the windows; it returns wait, which collects the
// editors when they end and must be called once, in the background if need
// be. When a later start fails, wait still collects the ones that started,
// and is nil only when none did.
func (r EditorRule) Start(files []string, perFile bool) (wait func() error, err error) {
	program, err := r.Locate()
	if err != nil {
		return nil, err
	}
	args, err := r.startArgs(program)
	if err != nil {
		return nil, err
	}
	var started []*exec.Cmd
	for _, group := range r.groups(files, perFile) {
		// No context: stopping the helper must never kill the editor, which
		// may hold the user's unsaved text.
		//nolint:gosec,noctx // G204: it runs the editor the user configured.
		cmd := exec.Command(startPath(program), slices.Concat(args, group)...)
		cmd.SysProcAttr = detached()
		if len(r.env) > 0 {
			cmd.Env = append(os.Environ(), r.env...)
		}
		if err = cmd.Start(); err != nil {
			err = &LaunchError{Editor: r, Program: program, Err: err}
			break
		}
		started = append(started, cmd)
	}
	if len(started) == 0 {
		return nil, err
	}
	return func() error {
		var errs []error
		for _, cmd := range started {
			errs = append(errs, cmd.Wait())
		}
		return errors.Join(errs...)
	}, err
}
