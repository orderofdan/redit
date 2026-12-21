package core

import (
	"slices"
	"testing"
)

func TestParseDesktopEntry(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, text string
		want       DesktopEntry
		ok         bool
	}{
		{
			"gedit",
			"[Desktop Entry]\nName=Text Editor\nName[de]=Texteditor\nExec=gedit %U\nTerminal=false\n",
			DesktopEntry{Name: "Text Editor", Exec: []string{"gedit"}},
			true,
		},
		{
			"one file, quoted",
			"[Desktop Entry]\nName=Kate\nExec=\"/opt/my editor/kate\" --block %f\n",
			DesktopEntry{
				Name:    "Kate",
				Exec:    []string{"/opt/my editor/kate", "--block"},
				OneFile: true,
			},
			true,
		},
		{
			"escapes", "[Desktop Entry]\nName=a\\sb\nExec=ed \"a \\\"b\\\"\" 100%% %F\n",
			DesktopEntry{Name: "a b", Exec: []string{"ed", `a "b"`, "100%"}},
			true,
		},
		{
			"in a terminal", "[Desktop Entry]\nName=Vim\nExec=vim %F\nTerminal=true\n",
			DesktopEntry{Name: "Vim", Exec: []string{"vim"}, Terminal: true},
			true,
		},
		{
			"other groups",
			"[Desktop Action new]\nName=New\nExec=x\n[Desktop Entry]\nName=Y\nExec=y\n",
			DesktopEntry{Name: "Y", Exec: []string{"y"}},
			true,
		},
		{"no command", "[Desktop Entry]\nName=Y\n", DesktopEntry{Name: "Y"}, false},
		{
			"hidden",
			"[Desktop Entry]\nName=Y\nExec=y\nHidden=true\n",
			DesktopEntry{Name: "Y", Exec: []string{"y"}},
			false,
		},
		{
			"a link",
			"[Desktop Entry]\nType=Link\nName=Y\nExec=y\n",
			DesktopEntry{Name: "Y", Exec: []string{"y"}},
			false,
		},
		{
			"try exec, keys after the group",
			"[Desktop Entry]\nType=Application\nName=K\nTryExec=kate\nExec=kate --file=%f %%\n",
			DesktopEntry{
				Name:    "K",
				Exec:    []string{"kate", "--file=", "%"},
				OneFile: true,
				TryExec: "kate",
			},
			true,
		},
		{
			"a lone percent at the end", "[Desktop Entry]\nName=Y\nExec=y 5%\n",
			DesktopEntry{Name: "Y", Exec: []string{"y", "5%"}},
			true,
		},
		{"empty", "", DesktopEntry{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := ParseDesktopEntry(tt.text)
			if ok != tt.ok || got.Name != tt.want.Name || !slices.Equal(got.Exec, tt.want.Exec) ||
				got.OneFile != tt.want.OneFile || got.Terminal != tt.want.Terminal || got.TryExec != tt.want.TryExec {
				t.Errorf("got %+v, %v; want %+v, %v", got, ok, tt.want, tt.ok)
			}
		})
	}
}
