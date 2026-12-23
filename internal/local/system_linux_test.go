package local

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// The system's editor is the .desktop file xdg-mime names for text/plain,
// found in the XDG data folders, also in a subfolder its ID names; one that
// runs in a terminal, one whose TryExec program is missing, or none named, is
// no editor. VS Code's is the vscode rule, which waits for the file's tab,
// when its code command is installed, unless the entry itself is no editor,
// as when hidden (RD-53).
func TestSystemEditorOnLinux(t *testing.T) {
	for _, tt := range []struct {
		name, named, desktop string
		at                   string // where the .desktop file is, when not as named
		code                 bool   // VS Code's code command is on PATH
		want                 EditorRule
		ok                   bool
	}{
		{
			name: "gedit", named: "org.gnome.gedit.desktop",
			desktop: "[Desktop Entry]\nName=Text Editor\nExec=gedit --new-window %U\n",
			want:    EditorRule{Display: "Text Editor", Program: "gedit", Args: []string{"--new-window"}},
			ok:      true,
		},
		{
			name: "in a subfolder", named: "kde4-kate.desktop", at: "kde4/kate.desktop",
			desktop: "[Desktop Entry]\nName=Kate\nExec=kate %U\n",
			want:    EditorRule{Display: "Kate", Program: "kate"},
			ok:      true,
		},
		{
			name: "a terminal editor", named: "vim.desktop",
			desktop: "[Desktop Entry]\nName=Vim\nExec=vim %F\nTerminal=true\n",
		},
		{
			name: "its program missing", named: "x.desktop",
			desktop: "[Desktop Entry]\nName=X\nTryExec=redit-no-such-program\nExec=x\n",
		},
		{
			name: "VS Code", named: "code.desktop", code: true,
			desktop: "[Desktop Entry]\nName=Visual Studio Code\nExec=/usr/share/code/code %F\n",
			want: EditorRule{
				Name: "vscode", Display: "Visual Studio Code", Program: "code", Args: []string{"--wait", "--new-window"},
				waits: true,
			},
			ok: true,
		},
		{
			name: "VS Code's snap", named: "code_code.desktop", code: true,
			desktop: "[Desktop Entry]\nName=Visual Studio Code\nExec=code --force-user-env %F\n",
			want: EditorRule{
				Name: "vscode", Display: "Visual Studio Code", Program: "code", Args: []string{"--wait", "--new-window"},
				waits: true,
			},
			ok: true,
		},
		{
			name: "VS Code hidden", named: "code.desktop", code: true,
			desktop: "[Desktop Entry]\nName=Visual Studio Code\nExec=/usr/share/code/code %F\nHidden=true\n",
		},
		{name: "none named"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			bin, data := t.TempDir(), t.TempDir()
			script := []byte("#!/bin/sh\necho '" + tt.named + "'\n")
			//nolint:gosec // G306: a program must be executable.
			if err := os.WriteFile(filepath.Join(bin, "xdg-mime"), script, 0o700); err != nil {
				t.Fatal(err)
			}
			if tt.named != "" {
				file := filepath.Join(
					data,
					"applications",
					filepath.FromSlash(cmp.Or(tt.at, tt.named)),
				)
				writeFiles(t, map[string]string{file: tt.desktop})
			}
			if tt.code {
				//nolint:gosec // G306: a program must be executable.
				if err := os.WriteFile(
					filepath.Join(bin, "code"),
					[]byte("#!/bin/sh\n"),
					0o700,
				); err != nil {
					t.Fatal(err)
				}
				if tt.ok {
					tt.want.Program = filepath.Join(bin, "code")
				}
			}
			t.Setenv("PATH", bin)
			t.Setenv("XDG_DATA_HOME", data)
			t.Setenv("XDG_DATA_DIRS", filepath.Join(t.TempDir(), "none"))
			got, ok := systemEditor()
			if ok != tt.ok || got.Name != tt.want.Name || got.waits != tt.want.waits ||
				got.Display != tt.want.Display || got.Program != tt.want.Program ||
				!slices.Equal(got.Args, tt.want.Args) {
				t.Errorf("got %+v, %v; want %+v, %v", got, ok, tt.want, tt.ok)
			}
		})
	}
}

// A desktop file ID no rule names, or one whose rule's program is not
// installed, as VS Code's Flatpak or a code.desktop left after VS Code went,
// is no rule: the .desktop file's own Exec line is used (RD-53).
func TestRuleForDesktop(t *testing.T) {
	t.Parallel()
	vscode := EditorRule{Name: "vscode", Program: "/usr/bin/code"}
	for _, tt := range []struct {
		name, id  string
		installed []EditorRule
		ok        bool
	}{
		{"VS Code", "code.desktop", []EditorRule{vscode}, true},
		{"VS Code not installed", "code.desktop", nil, false},
		{"Flatpak", "com.visualstudio.code.desktop", []EditorRule{vscode}, false},
		{"gedit", "org.gnome.gedit.desktop", []EditorRule{vscode}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got, ok := ruleForDesktop(
				tt.id,
				tt.installed,
			); ok != tt.ok ||
				ok && got.Program != vscode.Program {
				t.Errorf("got %+v, %v; want %v", got, ok, tt.ok)
			}
		})
	}
}
