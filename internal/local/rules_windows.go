package local

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// defaultEditor is the rule used when the settings name no editor: classic
// Notepad, the system's text editor on Windows. Asking the system for the
// user's chosen editor comes in M3.
const defaultEditor = "notepad"

// rules are the built-in editors on Windows, with the paths their installers
// use (docs/research/local-editors.md). Where Store Notepad is installed, the
// System32 path opens it instead of classic Notepad; only that path is taken,
// never another program listed as notepad.exe. Classic Notepad takes the
// rest of its command line as one file name, so it opens one file per start.
// Notepad++ gets its own window, without the last session, with a tab for
// each file, and starts at a line with -nNUMBER; its 64-bit and 32-bit
// installers and a per-user install each have their own folder. Classic
// Notepad has no option to start at a line.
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
	}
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
