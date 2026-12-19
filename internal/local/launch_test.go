package local

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/orderofdan/redit/internal/output"
)

// fakeEditorOut names the file the test binary, started as a fake editor,
// writes its arguments to. No test starts a real editor or opens a window.
const fakeEditorOut = "REDIT_FAKE_EDITOR_OUT"

func TestMain(m *testing.M) {
	if out := os.Getenv(fakeEditorOut); out != "" {
		os.Exit(fakeEditor(out))
	}
	os.Exit(m.Run())
}

// The text the fake editor changes, as a user would, and what it changes it
// to.
const (
	editMe = "edit me\n"
	edited = "edited\n"
)

// fakeEditor records the arguments it was started with, and its session in a
// file named like the first with .session added. First it changes each file
// whose text is editMe to edited, so a test that finds the record knows the
// edit is saved.
func fakeEditor(out string) int {
	for _, file := range os.Args[1:] {
		//nolint:gosec // G304: a session's copy, from the helper the test started.
		if text, err := os.ReadFile(file); err == nil && string(text) == editMe &&
			os.WriteFile(file, []byte(edited), 0o600) != nil {
			return 1
		}
	}
	args := []byte(strings.Join(os.Args[1:], "\n"))
	session := []byte(strconv.Itoa(processSession()))
	//nolint:gosec // G703: the test that started this fake editor chose the file, in its temporary folder.
	if os.WriteFile(out, args, 0o600) != nil ||
		os.WriteFile(out+".session", session, 0o600) != nil {
		return 1
	}
	return 0
}

// startFake starts the test binary as the editor on the files, waits for it,
// and gives the file it wrote its arguments to.
func startFake(t *testing.T, args, files []string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "args")
	t.Setenv(fakeEditorOut, out)
	wait, err := EditorRule{Display: "Fake", Program: os.Args[0], Args: args}.Start(files)
	if err != nil {
		t.Fatal(err)
	}
	if err := wait(); err != nil {
		t.Fatalf("the fake editor failed: %v", err)
	}
	return out
}

// The editor gets its exact arguments, then each file's real path, as they
// are: spaces, other alphabets, and characters a shell or cmd.exe would read.
func TestStart(t *testing.T) {
	files := []string{
		filepath.Join(t.TempDir(), "nginx.conf"),
		filepath.Join(t.TempDir(), "a file", "Grüße.txt"),
		filepath.Join(t.TempDir(), "a&b %PATH% ^x $HOME !y.txt"),
	}
	args := []string{"-multiInst", "two words"}
	out := startFake(t, args, files)
	got, err := os.ReadFile(out) //nolint:gosec // G304: a file in the test's temporary folder.
	if err != nil {
		t.Fatal(err)
	}
	if want := slices.Concat(args, files); !slices.Equal(strings.Split(string(got), "\n"), want) {
		t.Errorf("the editor got %q, want %q", got, want)
	}
}

// An editor that is not there is said in plain words: by its path, or for a
// bare name, as not on PATH.
func TestStartMissing(t *testing.T) {
	t.Parallel()
	missing := filepath.Join(t.TempDir(), "editor.exe")
	tests := []struct{ program, want string }{
		{missing, output.EditorNotFound("Notepad++", missing, "s.toml")},
		{"redit-no-such-editor", output.EditorNotOnPath("redit-no-such-editor", "s.toml")},
	}
	for _, tt := range tests {
		_, err := EditorRule{Display: "Notepad++", Program: tt.program}.Start([]string{"x"})
		launchErr, ok := errors.AsType[*LaunchError](err)
		if !ok || !launchErr.NotFound || launchErr.Program != tt.program {
			t.Fatalf("%s: error %v, want a LaunchError saying it was not found", tt.program, err)
		}
		if got := launchErr.Problem("s.toml"); got != tt.want {
			t.Errorf("problem %q, want %q", got, tt.want)
		}
		if !strings.Contains(err.Error(), tt.program) {
			t.Errorf("Error() = %q", err.Error())
		}
	}
}

// A program found only in the current folder is not run: Go refuses it, so a
// file left in whatever folder redit-local started in cannot become the editor.
func TestStartCurrentFolder(t *testing.T) {
	dir := t.TempDir()
	name := "redit-dot-editor"
	for _, program := range []string{name, name + ".exe"} {
		//nolint:gosec // G306: a program must be executable.
		if err := os.WriteFile(filepath.Join(dir, program), nil, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	t.Setenv("PATH", ".")
	_, err := EditorRule{Display: name, Program: name}.Start([]string{"x"})
	launchErr, ok := errors.AsType[*LaunchError](err)
	if !ok || !errors.Is(err, exec.ErrDot) || !launchErr.NotFound {
		t.Fatalf("error %v, want ErrDot as not found", err)
	}
	if got, want := launchErr.Problem(
		"s.toml",
	), output.EditorNotOnPath(
		name,
		"s.toml",
	); got != want {
		t.Errorf("problem %q, want %q", got, want)
	}
}

// A program that is found but cannot start gives the cause without Go's
// copy of the path.
func TestLaunchProblem(t *testing.T) {
	t.Parallel()
	rule := EditorRule{Display: "vi", Program: "vi"}
	cause := errors.New("permission denied")
	tests := []struct {
		name string
		err  *LaunchError
		want string
	}{
		{
			"not a program", &LaunchError{Editor: rule, Program: "code.cmd", Err: errNotProgram},
			output.EditorNotProgram("code.cmd", "s.toml"),
		},
		{
			"other",
			&LaunchError{
				Editor:  rule,
				Program: "/usr/bin/vi",
				Err:     &exec.Error{Name: "/usr/bin/vi", Err: cause},
			},
			output.EditorNotStarted("vi", "/usr/bin/vi", "s.toml", cause),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.err.Problem("s.toml"); got != tt.want {
				t.Errorf("problem %q, want %q", got, tt.want)
			}
		})
	}
}

func TestChosenEditor(t *testing.T) {
	t.Parallel()
	command := Settings{
		EditorCommand: []string{filepath.Join("tools", "MyEditor.exe"), "--new-window"},
	}
	got := command.ChosenEditor()
	if got.Display != programName(command.EditorCommand[0]) ||
		got.Program != command.EditorCommand[0] ||
		!slices.Equal(got.Args, []string{"--new-window"}) {
		t.Errorf("from a command: %+v", got)
	}
	// Outside Windows there are no rules until M3, so this checks nothing there.
	for _, name := range RuleNames() {
		if got := (Settings{Editor: name}).ChosenEditor(); got.Name != name {
			t.Errorf("rule %s gave %+v", name, got)
		}
	}
}
