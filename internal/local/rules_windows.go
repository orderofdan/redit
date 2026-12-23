package local

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/orderofdan/redit/internal/core"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// systemEditor is the editor Windows opens text files in, used when the
// settings name none: the program the shell names for .txt files, asked
// through AssocQueryString, which follows the user's choice (RD-4.2), as
// editorFor makes it.
func systemEditor() (EditorRule, bool) {
	exe, err := assocExecutable(".txt")
	return editorFor(exe, err, rules(), listedPrograms, isFile), true
}

// editorFor makes the shell's answer an editor. A program a built-in rule
// starts is that rule, so it keeps its options and its wait. The Notepad from
// the Microsoft Store, an app under WindowsApps or notepad.exe, is the notepad
// rule, which knows it does not wait; another app from the Store is used as
// it is. No answer, or only the "Pick an app"
// dialog, OpenWith.exe, is classic Notepad. Any other program is used as it is.
func editorFor(
	exe string,
	err error,
	all []EditorRule,
	listed func(string) []string,
	isFile func(string) bool,
) EditorRule {
	notepad := func() EditorRule {
		for i := range all {
			if all[i].Name == "notepad" {
				all[i].Program, _ = all[i].find(listed, isFile)
				return all[i]
			}
		}
		return EditorRule{Display: "Notepad", Program: "notepad.exe"}
	}
	base := strings.ToLower(filepath.Base(exe))
	switch {
	case err != nil || base == "openwith.exe":
		return notepad()
	case base == "notepad.exe" || strings.Contains(strings.ToLower(exe), `\windowsapps\microsoft.windowsnotepad_`):
		return notepad()
	}
	for i := range all {
		program, found := all[i].find(listed, isFile)
		if found && strings.EqualFold(filepath.Clean(program), filepath.Clean(exe)) {
			all[i].Program = program
			return all[i]
		}
	}
	return EditorRule{Display: programName(exe), Program: exe}
}

// systemEditorNote is said with the system's editor; Windows needs none.
const systemEditorNote = ""

// assocExecutable asks the shell which program opens files with the
// extension (AssocQueryStringW, ASSOCSTR_EXECUTABLE, the open verb), in the
// multithreaded apartment of its own thread (withMTA).
func assocExecutable(ext string) (exe string, err error) {
	err = withMTA(func() error {
		exe, err = queryExecutable(ext)
		return err
	})
	return exe, err
}

// queryExecutable is AssocQueryStringW's answer for the extension; the
// caller has entered COM.
func queryExecutable(ext string) (string, error) {
	const (
		assocStrExecutable      = 2
		assocfNoTruncate        = 0x20  // fail rather than cut a long path
		assocfInitIgnoreUnknown = 0x400 // fail rather than name the Pick an app dialog
	)
	extPtr, err := windows.UTF16PtrFromString(ext)
	if err != nil {
		return "", err //nolint:wrapcheck // only says the shell named none.
	}
	verb, err := windows.UTF16PtrFromString("open")
	if err != nil {
		return "", err //nolint:wrapcheck // as above.
	}
	const bufSize = windows.MAX_LONG_PATH
	buf := make([]uint16, bufSize)
	size := uint32(bufSize)
	//nolint:gosec // G103: the way to pass pointers to a Windows call, which keeps none.
	hr, _, _ := assocQueryString.Call(
		assocfNoTruncate|assocfInitIgnoreUnknown,
		assocStrExecutable,
		uintptr(unsafe.Pointer(extPtr)),
		uintptr(
			unsafe.Pointer(verb),
		),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)),
	)
	if hr != 0 || size == 0 {
		return "", fmt.Errorf("AssocQueryString for %s: %#x", ext, hr)
	}
	return windows.UTF16ToString(buf[:size]), nil
}

// assocQueryString is shlwapi's AssocQueryStringW.
var assocQueryString = windows.NewLazySystemDLL("shlwapi.dll").NewProc("AssocQueryStringW")

// rules are the built-in editors on Windows, with the paths their installers
// use (docs/research/local-editors.md). Where Store Notepad is installed, the
// System32 path opens it instead of classic Notepad; only that path is taken,
// never another program listed as notepad.exe. Classic Notepad takes the
// rest of its command line as one file name, so it opens one file per start.
// Notepad++ gets its own window, without the last session, with a tab for
// each file, and starts at a line with -nNUMBER; its 64-bit and 32-bit
// installers and a per-user install each have their own folder. VS Code
// starts at a line with --goto FILE:NUMBER. Classic Notepad has no option to
// start at a line.
func rules() []EditorRule {
	return []EditorRule{
		{
			Name:    "notepad",
			Display: "Notepad",
			oneFile: true,
			waits:   !storeNotepad(registry.LOCAL_MACHINE, ifeoNotepad),
			places: []string{
				filepath.Join(envOr("SystemRoot", `C:\Windows`), "System32", "notepad.exe"),
			},
		},
		{
			Name: "notepad++", Display: "Notepad++", exe: "notepad++.exe",
			Args:    []string{"-multiInst", "-nosession"},
			lineArg: "-n",
			waits:   true,
			places:  nppPlaces(),
		},
		{
			// Code.exe run as Node on VS Code's own cli.js, as bin\code.cmd
			// does, since a batch file is never started; cli.js waits for the
			// files' tabs, where Code.exe alone may not (RD-49).
			Name: "vscode", Display: "Visual Studio Code", exe: "Code.exe",
			Args:    []string{"--wait", "--new-window"},
			waits:   true,
			places:  vscodePlaces(),
			env:     []string{"ELECTRON_RUN_AS_NODE=1", "VSCODE_DEV="},
			argsFor: vscodeCLI,
			gotoArg: "--goto",
		},
	}
}

// vscodePlaces are where VS Code's per-user installer puts it, then its
// installer for all users.
func vscodePlaces() []string {
	places := []string{
		filepath.Join(envOr("ProgramFiles", `C:\Program Files`), "Microsoft VS Code", "Code.exe"),
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		places = append(
			[]string{filepath.Join(local, "Programs", "Microsoft VS Code", "Code.exe")},
			places...)
	}
	return places
}

// vscodeCLI is the first argument for VS Code found at program: its cli.js,
// as its bin\code.cmd names it, or where older releases kept it.
func vscodeCLI(program string) ([]string, error) {
	dir := filepath.Dir(program)
	rel := core.VSCodeCLIDefault
	//nolint:gosec // G304: the code.cmd beside the VS Code the rule found.
	if text, err := os.ReadFile(filepath.Join(dir, "bin", "code.cmd")); err == nil {
		if found, ok := core.VSCodeCLI(string(text)); ok {
			rel = found
		}
	}
	cli := filepath.Join(dir, rel)
	//nolint:gosec // G703: a file beside the VS Code the rule found, as its own code.cmd names it.
	if info, err := os.Stat(cli); err != nil || !info.Mode().IsRegular() {
		return nil, errNoVSCodeCLI
	}
	return []string{cli}, nil
}

// nppPlaces are where Notepad++'s 64-bit and 32-bit installers put it, then
// where a per-user install does.
func nppPlaces() []string {
	places := []string{
		filepath.Join(envOr("ProgramFiles", `C:\Program Files`), "Notepad++", "notepad++.exe"),
		filepath.Join(
			envOr("ProgramFiles(x86)", `C:\Program Files (x86)`),
			"Notepad++",
			"notepad++.exe",
		),
	}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		places = append(places, filepath.Join(local, "Programs", "Notepad++", "notepad++.exe"))
	}
	return places
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

// ifeoNotepad is where Windows keeps the Image File Execution Options of
// notepad.exe, which the Notepad from the Microsoft Store uses to take over
// classic Notepad's path (docs/research/local-editors.md).
const ifeoNotepad = `SOFTWARE\Microsoft\Windows NT\CurrentVersion\Image File Execution Options\notepad.exe`

// storeNotepad says whether the path to notepad.exe opens the Notepad from
// the Microsoft Store: an entry under path, one of its numbered subkeys, has
// AppExecutionAliasRedirect set. That Notepad's launcher hands the file to
// the app and exits, so its process does not stay until the window closes,
// and closing does not apply; the hand-on time is a second guard.
func storeNotepad(root registry.Key, path string) bool {
	k, err := registry.OpenKey(root, path, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return false // no entry: classic Notepad
	}
	defer k.Close() //nolint:errcheck // only read.
	subkeys, err := k.ReadSubKeyNames(-1)
	if err != nil {
		return true // an entry that cannot be read: do not trust the close
	}
	for _, name := range subkeys {
		sub, err := registry.OpenKey(k, name, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		redirect, _, err := sub.GetIntegerValue("AppExecutionAliasRedirect")
		_ = sub.Close() // only read
		if err == nil && redirect != 0 {
			return true
		}
	}
	return false
}

// appPaths is where Windows lists installed programs by file name, as the
// Run box and ShellExecute find them.
const appPaths = `SOFTWARE\Microsoft\Windows\CurrentVersion\App Paths\`

// listedPrograms gives the paths Windows lists for a program's file name in
// App Paths: the user's own, then the machine's in the 64-bit and 32-bit
// views of the registry, where 64-bit and 32-bit installers write. A value
// that is not a full path is left out: it would be looked up elsewhere than
// where it was checked.
func listedPrograms(exe string) []string {
	var paths []string
	for _, key := range []struct {
		root   registry.Key
		access uint32
	}{
		{registry.CURRENT_USER, 0},
		{registry.LOCAL_MACHINE, registry.WOW64_64KEY},
		{registry.LOCAL_MACHINE, registry.WOW64_32KEY},
	} {
		value, err := registryString(key.root, appPaths+exe, "", key.access)
		if path := unquote(value); err == nil && filepath.IsAbs(path) {
			paths = append(paths, path)
		}
	}
	return paths
}

// registryString reads a text value, "" for the key's default one, with
// %VARIABLES% expanded when its type says so.
func registryString(root registry.Key, path, name string, access uint32) (string, error) {
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE|access)
	if err != nil {
		return "", err //nolint:wrapcheck // the caller only checks that it failed.
	}
	defer k.Close() //nolint:errcheck // only read.
	value, kind, err := k.GetStringValue(name)
	if err != nil {
		return "", err //nolint:wrapcheck // as above.
	}
	if kind == registry.EXPAND_SZ {
		return registry.ExpandString(value) //nolint:wrapcheck // as above.
	}
	return value, nil
}

// unquote takes the quotes off a path that some installers write quoted.
func unquote(path string) string {
	if len(path) >= 2 && strings.HasPrefix(path, `"`) && strings.HasSuffix(path, `"`) {
		return path[1 : len(path)-1]
	}
	return path
}
