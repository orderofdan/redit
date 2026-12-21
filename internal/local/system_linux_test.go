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
// no editor.
func TestSystemEditorOnLinux(t *testing.T) {
	for _, tt := range []struct {
		name, named, desktop string
		at                   string // where the .desktop file is, when not as named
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
			t.Setenv("PATH", bin)
			t.Setenv("XDG_DATA_HOME", data)
			t.Setenv("XDG_DATA_DIRS", filepath.Join(t.TempDir(), "none"))
			got, ok := systemEditor()
			if ok != tt.ok || got.Display != tt.want.Display || got.Program != tt.want.Program ||
				!slices.Equal(got.Args, tt.want.Args) {
				t.Errorf("got %+v, %v; want %+v, %v", got, ok, tt.want, tt.ok)
			}
		})
	}
}
