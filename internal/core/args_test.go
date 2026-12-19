package core

import (
	"errors"
	"slices"
	"testing"
)

// ParseArgs reads what the callers in docs/research/editor-callers.md pass.
func TestParseArgs(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		args  []string
		files []string
		line  int
	}{
		{
			"git",
			[]string{"/home/u/repo/.git/COMMIT_EDITMSG"},
			[]string{"/home/u/repo/.git/COMMIT_EDITMSG"},
			0,
		},
		{"visudo", []string{"--", "/etc/sudoers.tmp"}, []string{"/etc/sudoers.tmp"}, 0},
		{
			"sudoedit with several files",
			[]string{"/var/tmp/a.XX", "/var/tmp/b.YY"},
			[]string{"/var/tmp/a.XX", "/var/tmp/b.YY"},
			0,
		},
		{
			"systemctl drop-in",
			[]string{"+4", "/etc/systemd/system/x.d/.#override.conf"},
			[]string{"/etc/systemd/system/x.d/.#override.conf"},
			4,
		},
		{"less", []string{"+61", "notes.txt"}, []string{"notes.txt"}, 61},
		{
			"after --, all files",
			[]string{"+3", "--", "+5", "-x", "--"},
			[]string{"+5", "-x", "--"},
			3,
		},
		{"a plus name that is not a line", []string{"+notes"}, []string{"+notes"}, 0},
		{"the last line wins", []string{"+2", "+9", "a"}, []string{"a"}, 9},
		{"a lone dash is a name", []string{"-"}, []string{"-"}, 0},
		{
			"systemctl with several files gives no line",
			[]string{"/etc/a.d/.#o1", "/etc/b.d/.#o2"},
			[]string{"/etc/a.d/.#o1", "/etc/b.d/.#o2"},
			0,
		},
		{
			"empty arguments are skipped",
			[]string{"", "a", "", "--", "", "b"},
			[]string{"a", "b"},
			0,
		},
		{"line zero is ignored", []string{"+0", "a"}, []string{"a"}, 0},
		{"a line too large is ignored", []string{"+99999999999999999999", "a"}, []string{"a"}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseArgs(tt.args)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got.Files, tt.files) || got.Line != tt.line {
				t.Errorf(
					"ParseArgs(%q) = %+v, want files %q, line %d",
					tt.args,
					got,
					tt.files,
					tt.line,
				)
			}
		})
	}
}

func TestParseArgsRefuses(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"nothing", nil, "no file was named"},
		{"only a line", []string{"+3"}, "no file was named"},
		{"only --", []string{"--"}, "no file was named"},
		{
			"an option",
			[]string{"--wait", "a"},
			"--wait is an option, and redit takes only file names",
		},
		{"only empty arguments", []string{"", ""}, "no file was named"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := ParseArgs(tt.args)
			if err == nil || err.Error() != tt.want {
				t.Errorf("ParseArgs(%q) error %v, want %q", tt.args, err, tt.want)
			}
		})
	}
	var option *OptionError
	if _, err := ParseArgs([]string{"-x"}); !errors.As(err, &option) || option.Arg != "-x" {
		t.Errorf("error %v, want an OptionError for -x", err)
	}
	if _, err := ParseArgs(nil); !errors.Is(err, ErrNoFiles) {
		t.Errorf("error %v, want ErrNoFiles", err)
	}
}
