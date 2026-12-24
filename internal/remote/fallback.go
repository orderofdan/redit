package remote

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"github.com/orderofdan/redit/internal/output"
)

// fallbackSetting names the variable that chooses the terminal editor redit
// runs when no redit-local answers.
const fallbackSetting = "REDIT_FALLBACK"

// fallbackMarker is set in the fallback editor's environment to redit's
// process ID, which the editor keeps, since redit replaces itself with it. A
// redit whose own ID or parent's ID is the marker was started by that
// fallback editor, or by a script that replaced itself with it, for example
// sensible-editor while EDITOR is redit, and must not fall back again, or
// the two would start each other without end. A redit started further down,
// such as by git run from a shell inside vi, is not a loop and falls back
// as usual; a wrapper that starts redit two or more processes down is not
// caught.
const fallbackMarker = "REDIT_FALLING_BACK"

// startedByFallback says whether marker, the value of fallbackMarker, names
// this process or its parent.
func startedByFallback(marker string, pid, ppid int) bool {
	return marker != "" && (marker == strconv.Itoa(pid) || marker == strconv.Itoa(ppid))
}

// fallbackEditors are tried in order when fallbackSetting is not set;
// output.NoFallback names them.
var fallbackEditors = []string{"nano", "vi"}

// A fallbackError is a fallback editor redit cannot use.
type fallbackError struct {
	program string
	err     error
}

func (e *fallbackError) Error() string {
	return "the fallback editor " + e.program + ": " + e.err.Error()
}

func (e *fallbackError) Unwrap() error {
	return e.err
}

// The ways the fallback cannot be used.
var (
	errFallbackMissing = errors.New("not found")
	errFallbackIsRedit = errors.New("it is redit itself")
	errNoFallback      = errors.New("no fallback editor is installed")
	errFallbackLoop    = errors.New("the fallback editor started redit again")
)

// findFallback finds the terminal editor to run when no redit-local answers:
// the program setting names, else the first of nano and vi found by lookPath.
// The argument again says redit was started by its own fallback, and self is
// redit's own program. A fallback that is redit, through a link of either
// kind such as the system's editor link, would only ask again: the one
// setting names is refused, and nano or vi is passed over, and named when no
// other is found.
func findFallback(
	setting string,
	again bool,
	lookPath func(string) (string, error),
	self string,
) (string, error) {
	if again {
		return "", errFallbackLoop
	}
	selfInfo, selfErr := os.Stat(self)
	isSelf := func(program string) bool {
		//nolint:gosec // G703: the editor REDIT_FALLBACK or PATH names, only compared with redit.
		info, err := os.Stat(program)
		return selfErr == nil && err == nil && os.SameFile(info, selfInfo)
	}
	if setting != "" {
		program, err := lookPath(setting)
		switch {
		case err != nil:
			return "", &fallbackError{program: setting, err: errFallbackMissing}
		case isSelf(program):
			return "", &fallbackError{program: program, err: errFallbackIsRedit}
		}
		return program, nil
	}
	skipped := ""
	for _, name := range fallbackEditors {
		program, err := lookPath(name)
		switch {
		case err != nil:
		case isSelf(program):
			skipped = program
		default:
			return program, nil
		}
	}
	if skipped != "" {
		return "", &fallbackError{program: skipped, err: errFallbackIsRedit}
	}
	return "", errNoFallback
}

// fallbackProblem chooses the line for an error from findFallback.
func fallbackProblem(err error, chosen bool) string {
	var fallback *fallbackError
	switch {
	case errors.Is(err, errFallbackLoop):
		return output.FallbackLoop(chosen)
	case errors.As(err, &fallback) && errors.Is(err, errFallbackIsRedit):
		return output.FallbackIsRedit(fallback.program, chosen)
	case errors.As(err, &fallback):
		return output.FallbackMissing(fallback.program, chosen)
	default:
		return output.NoFallback(chosen)
	}
}

// fallback runs the terminal editor on redit's own arguments, in redit's
// place, when no redit-local answered, or when the user chose it at the
// question which computer (chosen, RD-81): the caller, such as git or sudoedit,
// then gets that editor's terminal, signals and exit status, as if it had
// started it. It returns only when the editor could not be found or started,
// or a signal came first.
func (ed Editor) fallback(
	ctx context.Context,
	args []string,
	cancelled cancelledLine,
	chosen bool,
) int {
	names := cancelled.names
	program, err := ed.FindFallback()
	if err != nil {
		return ed.problem(fallbackProblem(err, chosen))
	}
	// A signal from here until the exec, a few microseconds, is not seen:
	// the editor starts anyway, or redit ends by the signal.
	if ctx.Err() != nil { // a signal came while redit was looking
		ed.say(cancelled.String())
		return exitFailed
	}
	ed.say(output.Fallback(names, filepath.Base(program), chosen))
	return ed.problem(output.FallbackNotStarted(program, ed.Exec(program, args), chosen))
}

// userFallback finds the fallback editor with the user's setting and PATH,
// never redit itself. When redit's own program cannot be found, nothing is
// taken for redit.
func userFallback() (string, error) {
	self, err := os.Executable()
	if err != nil {
		self = ""
	}
	again := startedByFallback(os.Getenv(fallbackMarker), os.Getpid(), os.Getppid())
	return findFallback(os.Getenv(fallbackSetting), again, exec.LookPath, self)
}
