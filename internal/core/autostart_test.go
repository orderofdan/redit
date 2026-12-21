package core

import (
	"slices"
	"testing"
)

func TestAutostartEntry(t *testing.T) {
	t.Parallel()
	got := AutostartEntry([]string{"/home/u/bin/redit-local", "run"})
	want := "[Desktop Entry]\nType=Application\nName=redit-local\nComment=Opens files from redit in your editor\n" +
		"Exec=/home/u/bin/redit-local run\nTerminal=false\n"
	if got != want {
		t.Errorf("AutostartEntry gave\n%s\nwant\n%s", got, want)
	}
}

// Every argument comes back as it was when the desktop reads the entry.
func TestDesktopExecReadsBack(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{
		{"/home/u/bin/redit-local", "run"},
		{"/usr/bin/gnome-terminal", "--", "/home/u/My Tools/redit-local", "run"},
		{`/home/u/a "b" $c` + "`d`" + `\e`, "run"},
		{"/home/u/100%/redit-local", "%f", "run"},
		{"/home/u/it's (new); & more|<>~*?#", "run"},
		{"/home/u/line\nbreak\ttab", ""},
	} {
		exec := desktopExec(args)
		entry, ok := ParseDesktopEntry("[Desktop Entry]\nName=x\nExec=" + exec + "\n")
		if !ok || !slices.Equal(entry.Exec, args) || entry.OneFile {
			t.Errorf("%q gave Exec=%s, read back as %q", args, exec, entry.Exec)
		}
	}
	if got, want := desktopExec([]string{"/opt/a b/x", "run"}), `"/opt/a b/x" run`; got != want {
		t.Errorf("a space gave %s, want %s", got, want)
	}
	// The parser here accepts string escapes real readers refuse, so the
	// escapes are pinned as well.
	for arg, want := range map[string]string{
		`/opt/a\b`:          `"/opt/a\\\\b"`,
		`/a "b" $c` + "`d`": `"/a \\"b\\" \\$c\\` + "`d\\\\`" + `"`,
	} {
		if got := desktopExec([]string{arg}); got != want {
			t.Errorf("%q gave %s, want %s", arg, got, want)
		}
	}
}
