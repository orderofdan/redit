package local

import (
	"cmp"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"

	"golang.org/x/sys/windows/registry"
)

// The built-in rules are the commands docs/research/local-editors.md names.
func TestRulesOnWindows(t *testing.T) {
	notepad := Rule("notepad")
	if notepad == nil {
		t.Fatal("no notepad rule")
	}
	if !strings.HasSuffix(strings.ToLower(notepad.Program), `\system32\notepad.exe`) {
		t.Errorf("notepad's program: %s", notepad.Program)
	}
	if len(notepad.Args) > 0 || notepad.Display != "Notepad" || !notepad.oneFile ||
		notepad.lineArg != "" || !notepad.waits {
		t.Errorf("notepad: %+v", notepad)
	}
	npp := Rule("notepad++")
	if npp == nil {
		t.Fatal("no notepad++ rule")
	}
	if !strings.HasSuffix(npp.Program, `\Notepad++\notepad++.exe`) ||
		npp.Display != "Notepad++" || npp.oneFile || npp.lineArg != "-n" || !npp.waits {
		t.Errorf("notepad++: %+v", npp)
	}
	if want := []string{"-multiInst", "-nosession"}; !slices.Equal(npp.Args, want) {
		t.Errorf("notepad++'s arguments: %q", npp.Args)
	}
	if names := RuleNames(); !slices.Equal(names, []string{"notepad", "notepad++", "vscode"}) {
		t.Errorf("rule names %q", names)
	}
	if Rule("vi") != nil {
		t.Error("a rule that does not exist was found")
	}
	t.Setenv("SystemRoot", `D:\Win`)
	if got := Rule("notepad").Program; got != `D:\Win\System32\notepad.exe` {
		t.Errorf("notepad with SystemRoot set: %q", got)
	}
}

// Notepad is installed on every Windows, so it is always among the editors
// found, at the System32 path.
func TestInstalledEditorsOnWindows(t *testing.T) {
	found := InstalledEditors()
	if len(found) == 0 || found[0].Name != "notepad" ||
		!strings.HasSuffix(strings.ToLower(found[0].Program), `\system32\notepad.exe`) {
		t.Errorf("found %+v", found)
	}
	for _, path := range listedPrograms("notepad++.exe") {
		if !filepath.IsAbs(path) || strings.Contains(path, `"`) {
			t.Errorf("App Paths gave %q", path)
		}
	}
}

// The registry is read through its 64-bit view, with %VARIABLES% expanded:
// every Windows has its Program Files folder there, both as a plain value and
// as one that names %ProgramFiles%.
func TestRegistryString(t *testing.T) {
	expanded, err := registryString(
		registry.LOCAL_MACHINE,
		`SOFTWARE\Microsoft\Windows\CurrentVersion`,
		"ProgramFilesPath",
		registry.WOW64_64KEY,
	)
	if err != nil || !strings.EqualFold(expanded, os.Getenv("ProgramFiles")) {
		t.Errorf("ProgramFilesPath: %q, %v", expanded, err)
	}
	got, err := registryString(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows\CurrentVersion`,
		"ProgramFilesDir", registry.WOW64_64KEY)
	if err != nil ||
		!strings.EqualFold(got, os.Getenv("ProgramW6432")) &&
			!strings.EqualFold(got, os.Getenv("ProgramFiles")) {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := registryString(
		registry.CURRENT_USER,
		`SOFTWARE\redit-no-such-key`,
		"",
		0,
	); err == nil {
		t.Error("a key that is not there was read")
	}
	for in, want := range map[string]string{`"C:\A b\ed.exe"`: `C:\A b\ed.exe`, `C:\ed.exe`: `C:\ed.exe`, `"`: `"`} {
		if got := unquote(in); got != want {
			t.Errorf("unquote(%q) = %q", in, got)
		}
	}
}

// Notepad++ starts at redit's line for a session of one file, and not for
// several, where its manual does not say which file the line is for.
func TestEditorForLine(t *testing.T) {
	t.Parallel()
	h := &Helper{Settings: Settings{Editor: "notepad++"}}
	one := proto.Message{Line: 7, Files: []proto.File{{Path: "/etc/hosts"}}}
	if args := h.editorFor(
		one,
	).Args; !slices.Equal(
		args,
		[]string{"-multiInst", "-nosession", "-n7"},
	) {
		t.Errorf("one file: %q", args)
	}
	code := (&Helper{Settings: Settings{Editor: "vscode"}}).editorFor(one)
	if !slices.Equal(code.Args, []string{"--wait", "--new-window"}) || code.fileLine != 7 {
		t.Errorf("VS Code with a line: %q, line %d", code.Args, code.fileLine)
	}
	two := proto.Message{Line: 7, Files: []proto.File{{Path: "/a"}, {Path: "/b"}}}
	if code := (&Helper{Settings: Settings{Editor: "vscode"}}).editorFor(two); code.fileLine != 0 {
		t.Errorf("VS Code with two files got the line %d", code.fileLine)
	}
	if args := h.editorFor(two).Args; !slices.Equal(args, []string{"-multiInst", "-nosession"}) {
		t.Errorf("two files: %q", args)
	}
}

// Without an Image File Execution Options entry for notepad.exe, the path is
// classic Notepad's, which waits. With the Store Notepad's redirect, tested
// by hand, it does not (docs/research/local-editors.md).
func TestStoreNotepad(t *testing.T) {
	t.Parallel()
	if storeNotepad(registry.CURRENT_USER, `Software\redit-no-such-key\notepad.exe`) {
		t.Error("a missing entry was taken as the Store Notepad's")
	}
}

// The shell's answer for .txt becomes the editor: a built-in rule's program
// is that rule, with its options and wait; the Store Notepad, no answer and
// the Pick an app dialog are the notepad rule; another program is used as it
// is. On this PC the shell names a program.
func TestEditorFor(t *testing.T) {
	t.Parallel()
	nppExe := `C:\Program Files\Notepad++\notepad++.exe`
	codeExe := `C:\Users\u\AppData\Local\Programs\Microsoft VS Code\Code.exe`
	all := func() []EditorRule {
		return []EditorRule{
			{
				Name:    "notepad",
				Display: "Notepad",
				oneFile: true,
				places:  []string{`C:\Windows\System32\notepad.exe`},
			},
			{
				Name:    "notepad++",
				Display: "Notepad++",
				Args:    []string{"-multiInst"},
				waits:   true,
				places:  []string{nppExe},
			},
			{
				Name:    "vscode",
				Display: "Visual Studio Code",
				waits:   true,
				places:  []string{codeExe},
				env:     []string{"ELECTRON_RUN_AS_NODE=1"},
				argsFor: vscodeCLI,
			},
		}
	}
	none := func(string) []string { return nil }
	installed := func(path string) bool { return strings.EqualFold(path, nppExe) || strings.EqualFold(path, codeExe) }
	tests := []struct {
		name, exe string
		err       error
		want      string // the rule's name, or the program for a program of its own
	}{
		{"Notepad++", `C:\PROGRAM FILES\Notepad++\NOTEPAD++.EXE`, nil, "notepad++"},
		{"classic Notepad", `C:\WINDOWS\system32\NOTEPAD.EXE`, nil, "notepad"},
		{"VS Code", codeExe, nil, "vscode"},
		{
			"the Store Notepad",
			`C:\Program Files\WindowsApps\Microsoft.WindowsNotepad_11\Notepad\Notepad.exe`,
			nil,
			"notepad",
		},
		{"the Pick an app dialog", `C:\WINDOWS\system32\OpenWith.exe`, nil, "notepad"},
		{"no answer", "", errors.New("no association"), "notepad"},
		{"another program", `C:\Tools\Other.exe`, nil, `C:\Tools\Other.exe`},
		{
			"another Store app",
			`C:\Program Files\WindowsApps\Notepads_1\Notepads.exe`,
			nil,
			`C:\Program Files\WindowsApps\Notepads_1\Notepads.exe`,
		},
	}
	for _, tt := range tests {
		got := editorFor(tt.exe, tt.err, all(), none, installed)
		if name := cmp.Or(got.Name, got.Program); name != tt.want {
			t.Errorf("%s: got %+v, want %s", tt.name, got, tt.want)
		}
	}
	if npp := editorFor(nppExe, nil, all(), none, installed); !npp.waits || len(npp.Args) != 1 {
		t.Errorf("Notepad++ lost its rule's options or wait: %+v", npp)
	}
	if code := editorFor(
		codeExe,
		nil,
		all(),
		none,
		installed,
	); code.argsFor == nil ||
		len(code.env) != 1 {
		t.Errorf("VS Code lost its rule's cli.js or environment: %+v", code)
	}
	if exe, err := assocExecutable(
		".txt",
	); err != nil ||
		!strings.HasSuffix(strings.ToLower(exe), ".exe") {
		t.Errorf("the program for .txt on this PC: %q, %v", exe, err)
	}
	if _, err := assocExecutable(".redit-no-such-extension"); err == nil {
		t.Error("an extension nothing opens was given a program, not refused")
	}
}

// The editor lookup holds COM on its own thread: run while the
// notifications start and stop the Windows Runtime on other threads, the
// shell's code was unloaded under it now and then, and the test binary
// crashed (RD-21).
func TestAssocWhileWinRTComesAndGoes(t *testing.T) {
	var wg sync.WaitGroup
	stop := make(chan struct{})
	for range 4 {
		wg.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
					_ = withMTA(func() error { return nil })
				}
			}
		})
	}
	defer wg.Wait()
	defer close(stop)
	for range 300 {
		if _, err := assocExecutable(".txt"); err != nil {
			t.Fatal(err)
		}
	}
}

// VS Code's rule runs Code.exe on its cli.js with --wait and --new-window,
// as Node, from where its per-user installer puts it, then its installer for
// all users; it waits for the files' tabs (RD-49).
func TestVSCodeRule(t *testing.T) {
	local := t.TempDir()
	t.Setenv("LOCALAPPDATA", local)
	t.Setenv("ProgramFiles", `C:\Program Files`)
	vscode := Rule("vscode")
	if vscode == nil {
		t.Fatal("no vscode rule")
	}
	want := []string{
		filepath.Join(
			local,
			"Programs",
			"Microsoft VS Code",
			"Code.exe",
		),
		`C:\Program Files\Microsoft VS Code\Code.exe`,
	}
	if !slices.Equal(vscode.places, want) || vscode.Display != "Visual Studio Code" ||
		!vscode.waits ||
		!slices.Equal(vscode.Args, []string{"--wait", "--new-window"}) ||
		!slices.Equal(vscode.env, []string{"ELECTRON_RUN_AS_NODE=1", "VSCODE_DEV="}) ||
		vscode.argsFor == nil {
		t.Errorf("vscode: %+v", vscode)
	}
}

// VS Code's cli.js is where its bin\code.cmd says, in a folder for each
// release, or where older releases kept it; without one, VS Code is not
// started.
func TestVSCodeCLI(t *testing.T) {
	t.Parallel()
	install := func(t *testing.T, codeCmd, cli string) string {
		t.Helper()
		dir := t.TempDir()
		files := map[string]string{filepath.Join(dir, "Code.exe"): ""}
		if codeCmd != "" {
			files[filepath.Join(dir, "bin", "code.cmd")] = codeCmd
		}
		if cli != "" {
			files[filepath.Join(dir, cli)] = ""
		}
		writeFiles(t, files)
		return filepath.Join(dir, "Code.exe")
	}
	versioned := `"%~dp0..\Code.exe" "%~dp0..\1a2b3c4d5e\resources\app\out\cli.js" %*`
	for name, tt := range map[string]struct{ codeCmd, cli string }{
		"a folder for the release": {versioned, `1a2b3c4d5e\resources\app\out\cli.js`},
		"an older release":         {"", `resources\app\out\cli.js`},
	} {
		program := install(t, tt.codeCmd, tt.cli)
		args, err := vscodeCLI(program)
		if want := filepath.Join(
			filepath.Dir(program),
			tt.cli,
		); err != nil ||
			!slices.Equal(args, []string{want}) {
			t.Errorf("%s: %q, %v; want %s", name, args, err, want)
		}
	}
	if _, err := vscodeCLI(install(t, versioned, "")); !errors.Is(err, errNoVSCodeCLI) {
		t.Errorf("no cli.js: %v", err)
	}
}

// doctor reads VS Code's cli.js as starting it would, so a VS Code without
// it is a problem there, with what to do, not an OK that fails at the first
// edit.
func TestDoctorVSCodeWithoutCLI(t *testing.T) {
	local := t.TempDir()
	t.Setenv("LOCALAPPDATA", local)
	program := filepath.Join(local, "Programs", "Microsoft VS Code", "Code.exe")
	writeFiles(t, map[string]string{program: ""})
	d := doctorFor(t, 1, nil, "")
	d.editor(Settings{Editor: "vscode"})
	if want := output.EditorNoVSCodeCLI(program, d.SettingsFile) + "\n"; d.errs.String() != want {
		t.Errorf("doctor said %q, want %q", d.errs.String(), want)
	}
}
