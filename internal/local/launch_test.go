package local

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/orderofdan/redit/internal/core"

	"github.com/orderofdan/redit/internal/output"
)

// fakeEditorOut names the file the test binary, started as a fake editor,
// writes its arguments to. No test starts a real editor or opens a window.
const fakeEditorOut = "REDIT_FAKE_EDITOR_OUT"

// fakeEditorEnv is a variable a rule may set in its editor's environment,
// which the fake editor writes beside its record.
const fakeEditorEnv = "REDIT_FAKE_EDITOR_ENV"

// fakeEditorStays, when set to a duration, makes the fake editor stay that
// long before it exits, as an editor stays until its window closes; the
// end-to-end test uses it for wait mode.
const fakeEditorStays = "REDIT_FAKE_EDITOR_STAYS"

// fakeEditorFails, when set, makes the fake editor exit with status 1 after
// it has done everything else, as an editor that crashed or was ended does.
const fakeEditorFails = "REDIT_FAKE_EDITOR_FAILS"

func TestMain(m *testing.M) {
	rootAllowed = false // no test runs a script as root, here or through ssh (RD-4.6)
	// The decoy first: it starts where the fake editor's variable is set too.
	if socket := os.Getenv(decoySocket); socket != "" {
		runDecoy(socket)
		os.Exit(1)
	}
	if out := os.Getenv(fakeEditorOut); out != "" {
		os.Exit(fakeEditor(out))
	}
	// The fake ssh first: the fake redit-local that starts it passes its
	// own variable on too.
	if dir := os.Getenv(fakeSSHDir); dir != "" {
		os.Exit(actAsSSH(dir, os.Args[1:]))
	}
	if dir := os.Getenv(sshParent); dir != "" {
		os.Exit(actAsSSHParent(dir))
	}
	// Tests never show a notification: the owner would hear it.
	notifyHere = noNotify
	// Tests run in a terminal, or not, as they are started; the Ready line
	// must not depend on it.
	inTerminal = func() bool { return true }
	// Tests never open a window: login = "window" finds none here.
	windowHere = noWindow
	// Nor do they change what starts at the user's own login.
	guardLogin()
	reached := watchDefaultPort()
	code := m.Run()
	if n := reached(); n > 0 {
		fmt.Fprintf(
			os.Stderr,
			"Problem: tests connected %d times to port %d, where the user's own "+
				"redit-local run listens. Give every test a port of its own.\n",
			n,
			DefaultPort,
		)
		code = 1
	}
	os.Exit(code)
}

// watchDefaultPort listens on the default port, where the user's own
// redit-local run listens, and says, once the tests have run, how many
// connections reached it: a test that does would reach a real helper, which
// refuses the test's key and tells the user (RD-111). Where a helper or
// another program holds the port, as on a computer with redit-local running,
// it cannot watch, and says none.
func watchDefaultPort() func() int {
	var lc net.ListenConfig
	ln, err := lc.Listen(
		context.Background(),
		"tcp",
		net.JoinHostPort("127.0.0.1", strconv.Itoa(DefaultPort)),
	)
	if err != nil {
		return func() int { return 0 }
	}
	var count atomic.Int32
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			count.Add(1)
			_ = c.Close()
		}
	}()
	return func() int {
		_ = ln.Close()
		<-done
		return int(count.Load())
	}
}

// The text the fake editor changes, as a user would, and what it changes it
// to.
const (
	editMe = editWords + "\n"
	edited = editedWords + "\n"
)

// The words the fake editor changes wherever they first are, and to what.
const (
	editWords   = "edit me"
	editedWords = "edited"
)

// fakeEditor adds a line to its record for each start: its arguments,
// separated by NUL bytes; and it writes its session to a file named like the
// record with .session added. First, in each file that holds the words of
// editMe, as git's message file does before its comments and a sudoers file
// in a comment, it changes the first of them to those of edited, so editMe
// becomes edited, and a test that finds the record knows the edit is saved.
func fakeEditor(out string) int {
	for _, file := range os.Args[1:] {
		//nolint:gosec // G304: a session's copy, from the helper the test started.
		text, err := os.ReadFile(file)
		//nolint:gosec // G703: as above.
		if before, after, ok := strings.Cut(string(text), editWords); err == nil && ok &&
			os.WriteFile(file, []byte(before+editedWords+after), 0o600) != nil {
			return 1
		}
	}
	if stay, err := time.ParseDuration(os.Getenv(fakeEditorStays)); err == nil {
		time.Sleep(stay) // another process, playing an editor whose window stays open
	}
	// What a rule's environment gave it, for the test of that.
	//nolint:gosec // G703: as below.
	if os.WriteFile(out+".env", []byte(os.Getenv(fakeEditorEnv)), 0o600) != nil {
		return 1
	}
	session := []byte(strconv.Itoa(processSession()))
	//nolint:gosec // G703: the test that started this fake editor chose the file, in its temporary folder.
	if os.WriteFile(out+".session", session, 0o600) != nil {
		return 1
	}
	//nolint:gosec // G304, G703: as above.
	record, err := os.OpenFile(out, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
	if err != nil {
		return 1
	}
	// One write per start, so starts at the same time do not mix their lines.
	_, err = record.WriteString(strings.Join(os.Args[1:], "\x00") + "\n")
	if errors.Join(err, record.Close()) != nil || os.Getenv(fakeEditorFails) != "" {
		return 1
	}
	return 0
}

// readStarts reads the fake editor's record: the arguments of each start, in
// any order, as the starts may run at the same time.
func readStarts(t *testing.T, out string) [][]string {
	t.Helper()
	record, err := os.ReadFile(out) //nolint:gosec // G304: a file in the test's temporary folder.
	if err != nil {
		t.Fatal(err)
	}
	var starts [][]string
	for line := range strings.Lines(string(record)) {
		starts = append(starts, strings.Split(strings.TrimSuffix(line, "\n"), "\x00"))
	}
	slices.SortFunc(starts, slices.Compare)
	return starts
}

// startFake starts the test binary as the editor on the files, once or once
// per file, waits for it, and gives the file it records its starts in.
func startFake(t *testing.T, rule EditorRule, files []string, perFile bool) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "args")
	t.Setenv(fakeEditorOut, out)
	rule.Display, rule.Program = "Fake", os.Args[0]
	wait, err := rule.Start(files, perFile)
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
	out := startFake(t, EditorRule{Args: args}, files, false)
	want := [][]string{slices.Concat(args, files)}
	if got := readStarts(t, out); !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("the editor got %q, want %q", got, want)
	}
}

// A rule's variables reach its editor's environment, and the arguments its
// program's place gives come before its own (RD-49).
func TestStartEnvAndArgsFor(t *testing.T) {
	file := filepath.Join(t.TempDir(), "a.conf")
	rule := EditorRule{
		Args: []string{"--wait"}, env: []string{fakeEditorEnv + "=1"},
		argsFor: func(program string) ([]string, error) { return []string{program + ".cli"}, nil },
	}
	t.Setenv(fakeEditorEnv, "0") // the rule's value wins over one already there
	out := startFake(t, rule, []string{file}, false)
	want := [][]string{{os.Args[0] + ".cli", "--wait", file}}
	if got := readStarts(t, out); !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("the editor got %q, want %q", got, want)
	}
	//nolint:gosec // G304: the test's own file.
	env, _ := os.ReadFile(out + ".env")
	if string(env) != "1" {
		t.Errorf("the editor's environment had %q", env)
	}
	rule.Display, rule.Program = "Fake", os.Args[0]
	rule.argsFor = func(string) ([]string, error) { return nil, errNoFile }
	if _, err := rule.Start([]string{file}, false); !errors.Is(err, errNoFile) {
		t.Errorf("a rule whose arguments cannot be found started: %v", err)
	}
}

// An editor that takes the line as FILE:LINE after an option, as VS Code's
// --goto, gets the option, then the one file with the line after a colon,
// also in a window of its own; without a line it gets the file as it is
// (RD-50).
func TestStartAtLineAfterFile(t *testing.T) {
	// A server file named a:5 has a copy named as SafeName makes it.
	file := filepath.Join(t.TempDir(), core.SafeName("a:5"))
	rule := EditorRule{Args: []string{"--wait"}, gotoArg: "--goto"}
	for _, perFile := range []bool{false, true} {
		out := startFake(t, rule.AtLine(7), []string{file}, perFile)
		want := [][]string{{"--wait", "--goto", filepath.Join(filepath.Dir(file), "a_5") + ":7"}}
		if got := readStarts(t, out); !slices.EqualFunc(got, want, slices.Equal) {
			t.Errorf("per file %v: the editor got %q, want %q", perFile, got, want)
		}
	}
	out := startFake(t, rule.AtLine(0), []string{file}, false)
	want := [][]string{{"--wait", file}}
	if got := readStarts(t, out); !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("no line: the editor got %q, want %q", got, want)
	}
	two := []string{file, filepath.Join(t.TempDir(), "b.conf")}
	out = startFake(t, rule.AtLine(7), two, false)
	want = [][]string{slices.Concat([]string{"--wait"}, two)}
	if got := readStarts(t, out); !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("two files: the editor got %q, want %q", got, want)
	}
}

// A path with a colon after its volume gets no line, since an editor reading
// FILE:LINE could take part of it for the line; a drive letter's colon is
// the volume's (RD-51).
func TestColonAfterVolume(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, path string
		colon      bool
	}{
		{"none", "/home/bob/x.conf", false},
		{"in a folder", "/home/da:n/x.conf", true},
		{"in the name", "/home/bob/x:5", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if colonAfterVolume(tt.path) != tt.colon {
				t.Errorf("%q: %v, want %v", tt.path, !tt.colon, tt.colon)
			}
		})
	}
	rule := EditorRule{gotoArg: "--goto"}.AtLine(7)
	if got := rule.groups([]string{"/home/da:n/x.conf"}, false); !slices.EqualFunc(got,
		[][]string{{"/home/da:n/x.conf"}}, slices.Equal) {
		t.Errorf("a path with a colon got %q", got)
	}
}

// errNoFile is a rule's arguments that cannot be found, for the test above.
var errNoFile = errors.New("no such file")

// With a window per file, or for an editor that opens one file per start, the
// editor is started once for each file, with its arguments each time.
func TestStartPerFile(t *testing.T) {
	files := []string{
		filepath.Join(t.TempDir(), "a.conf"),
		filepath.Join(t.TempDir(), "b.conf"),
	}
	want := [][]string{{"-n", files[0]}, {"-n", files[1]}}
	slices.SortFunc(want, slices.Compare)
	for _, tt := range []struct {
		name    string
		rule    EditorRule
		perFile bool
	}{
		{"a window per file", EditorRule{Args: []string{"-n"}}, true},
		{"one file per start", EditorRule{Args: []string{"-n"}, oneFile: true}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			out := startFake(t, tt.rule, files, tt.perFile)
			if got := readStarts(t, out); !slices.EqualFunc(got, want, slices.Equal) {
				t.Errorf("the editor got %q, want %q", got, want)
			}
		})
	}
}

// When a later start fails, here on a NUL byte, which no system takes in an
// argument, Start says why and still gives wait, which collects the editor
// that started.
func TestStartPartly(t *testing.T) {
	out := filepath.Join(t.TempDir(), "args")
	t.Setenv(fakeEditorOut, out)
	good := filepath.Join(t.TempDir(), "a.conf")
	rule := EditorRule{Display: "Fake", Program: os.Args[0]}
	wait, err := rule.Start([]string{good, "b\x00c"}, true)
	if _, ok := errors.AsType[*LaunchError](err); !ok || wait == nil {
		t.Fatalf("error %v, wait %v; want a LaunchError and a wait", err, wait != nil)
	}
	if err := wait(); err != nil {
		t.Fatalf("the fake editor failed: %v", err)
	}
	if starts := readStarts(t, out); !slices.EqualFunc(starts, [][]string{{good}}, slices.Equal) {
		t.Errorf("the editor got %q, want only %s", starts, good)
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
		_, err := EditorRule{Display: "Notepad++", Program: tt.program}.Start([]string{"x"}, false)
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
	_, err := EditorRule{Display: name, Program: name}.Start([]string{"x"}, false)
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

// An editor_command that names a folder, or a macOS app, which is a folder
// too, says so with what to give instead, rather than permission denied or
// not found.
func TestLocateFolder(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	folder, app := filepath.Join(dir, "Editor"), filepath.Join(dir, "TextEdit.app")
	for _, made := range []string{folder, app} {
		if err := os.Mkdir(made, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for program, want := range map[string]string{
		folder: output.EditorIsFolder(folder, "s.toml"),
		app:    output.EditorIsApp(app, "s.toml"),
	} {
		_, err := EditorRule{Display: "Edit", Program: program}.Locate()
		launchErr, ok := errors.AsType[*LaunchError](err)
		if !ok || launchErr.Problem("s.toml") != want {
			t.Errorf("%s: %v; want %q", program, err, want)
		}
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
	app := Settings{EditorCommand: []string{"open", "-a", "/Applications/TextEdit.app"}}
	if got := app.ChosenEditor(); got.Display != "TextEdit" || got.Program != "open" {
		t.Errorf("open -a: %+v; want it named TextEdit", got)
	}
	for _, name := range RuleNames() {
		if got := (Settings{Editor: name}).ChosenEditor(); got.Name != name {
			t.Errorf("rule %s gave %+v", name, got)
		}
	}
}
