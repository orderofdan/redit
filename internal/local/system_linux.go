package local

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/orderofdan/redit/internal/core"
)

// systemEditor is the editor the desktop opens plain text in, used when the
// settings name none: the .desktop file xdg-mime names for text/plain, found
// in the applications folders of the XDG data folders, and started as its
// Exec line says (docs/research/local-editors.md, Choosing the default
// editor). An editor a built-in rule starts is that rule, so it keeps its
// wait, as on Windows (RD-53). One that runs in a terminal cannot be started
// without one, and none is no editor.
func systemEditor() (EditorRule, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "xdg-mime", "query", "default", "text/plain")
	cmd.WaitDelay = time.Second // a child left holding the output must not hold redit-local
	out, err := cmd.Output()
	desktop := strings.TrimSpace(string(out))
	if err != nil || desktop == "" || strings.ContainsAny(desktop, "/\\") {
		return EditorRule{}, false
	}
	for _, file := range desktopFiles(desktop) {
		//nolint:gosec // G304: a .desktop file in the XDG data folders.
		text, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		entry, ok := core.ParseDesktopEntry(string(text))
		if ok && entry.TryExec != "" {
			_, err := exec.LookPath(entry.TryExec)
			ok = err == nil
		}
		if !ok || entry.Terminal {
			return EditorRule{}, false
		}
		if r, ok := ruleForDesktop(desktop, InstalledEditors()); ok {
			return r, true // the entry counts, its Hidden and TryExec too, but not its Exec
		}
		return EditorRule{
			Display: entry.Name,
			Program: entry.Exec[0],
			Args:    entry.Exec[1:],
			oneFile: entry.OneFile,
		}, true
	}
	return EditorRule{}, false
}

// desktopRules are the desktop file IDs of editors a built-in rule starts:
// VS Code's .deb and .rpm install code.desktop and its snap code_code.desktop,
// whose Exec lines start VS Code without --wait, so neither waits for the
// file's tab (RD-53).
var desktopRules = map[string]string{"code.desktop": "vscode", "code_code.desktop": "vscode"}

// ruleForDesktop is the installed built-in rule desktopRules names for a
// desktop file ID, if there is one.
func ruleForDesktop(id string, installed []EditorRule) (EditorRule, bool) {
	name, ok := desktopRules[id]
	if !ok {
		return EditorRule{}, false
	}
	i := slices.IndexFunc(installed, func(r EditorRule) bool { return r.Name == name })
	if i < 0 {
		return EditorRule{}, false
	}
	return installed[i], true
}

// systemEditorNote is said with the system's editor; Linux needs none.
const systemEditorNote = ""

// desktopFiles are where the .desktop file of a desktop file ID may be, in
// the order to try: in each data folder's applications, as named, and with
// each - read as a subfolder, as kde4-kate.desktop is kde4/kate.desktop.
func desktopFiles(id string) []string {
	names := []string{id}
	for strings.Contains(id, "-") {
		id = strings.Replace(id, "-", "/", 1)
		names = append(names, id)
	}
	var files []string
	for _, dir := range dataDirs() {
		for _, name := range names {
			files = append(files, filepath.Join(dir, "applications", filepath.FromSlash(name)))
		}
	}
	return files
}

// dataDirs are the XDG data folders, the user's first.
func dataDirs() []string {
	home := os.Getenv("XDG_DATA_HOME")
	if home == "" {
		if h, err := os.UserHomeDir(); err == nil {
			home = filepath.Join(h, ".local", "share")
		}
	}
	dirs := os.Getenv("XDG_DATA_DIRS")
	if dirs == "" {
		dirs = "/usr/local/share:/usr/share"
	}
	return append([]string{home}, filepath.SplitList(dirs)...)
}
