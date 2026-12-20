package core

import (
	"errors"
	"slices"
	"testing"
)

const testRedit = "/home/u/.local/bin/redit"

// Each login shell gets the startup file it reads at an SSH login, and the
// lines in its own syntax; bash takes the first of its login files that
// exists, and .profile when none does.
func TestProfileFor(t *testing.T) {
	t.Parallel()
	posix := []string{"export VISUAL=" + testRedit, "export EDITOR=" + testRedit}
	tests := []struct {
		name, shell string
		existing    []string
		want        Profile
		wantErr     error
	}{
		{"bash, nothing yet", "/bin/bash", nil, Profile{".profile", posix}, nil},
		{"bash on Debian", "/bin/bash", []string{".profile"}, Profile{".profile", posix}, nil},
		{
			"bash on Fedora",
			"/usr/bin/bash",
			[]string{".bash_profile", ".profile"},
			Profile{".bash_profile", posix},
			nil,
		},
		{
			"bash with .bash_login",
			"/bin/bash",
			[]string{".bash_login", ".profile"},
			Profile{".bash_login", posix},
			nil,
		},
		{"zsh", "/usr/bin/zsh", []string{".profile"}, Profile{".zshenv", posix}, nil},
		{"dash", "/bin/dash", nil, Profile{".profile", posix}, nil},
		{"busybox ash", "/bin/ash", nil, Profile{".profile", posix}, nil},
		{"mksh", "/bin/mksh", nil, Profile{".profile", posix}, nil},
		{
			"fish",
			"/usr/bin/fish",
			nil,
			Profile{
				".config/fish/conf.d/redit.fish",
				[]string{"set -gx VISUAL " + testRedit, "set -gx EDITOR " + testRedit},
			},
			nil,
		},
		{"tcsh", "/bin/tcsh", nil, Profile{}, ErrUnknownShell},
		{"no shell", "", nil, Profile{}, ErrUnknownShell},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			exists := func(file string) bool { return slices.Contains(tt.existing, file) }
			got, err := ProfileFor(tt.shell, exists, testRedit)
			if got.File != tt.want.File || !slices.Equal(got.Lines, tt.want.Lines) ||
				!errors.Is(err, tt.wantErr) {
				t.Errorf("got %+v, %v; want %+v, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

// A path to redit that a caller would split, or a shell read differently, is
// refused for every shell.
func TestProfileForUnplainPath(t *testing.T) {
	t.Parallel()
	for _, redit := range []string{"/home/a b/.local/bin/redit", "/home/$u/redit", "relative/redit", "/home/u'/redit", ""} {
		if _, err := ProfileFor(
			"/bin/bash",
			func(string) bool { return false },
			redit,
		); !errors.Is(
			err,
			ErrUnplainPath,
		) {
			t.Errorf("%q: got %v, want ErrUnplainPath", redit, err)
		}
	}
}

// The block goes at the end of a startup file after a blank line, keeps the
// file's own lines, is replaced where it is when it changes,
// and changes nothing when it is already right. A new file holds the block
// alone.
func TestSetProfileBlock(t *testing.T) {
	t.Parallel()
	p, err := ProfileFor("/bin/bash", func(string) bool { return false }, testRedit)
	if err != nil {
		t.Fatal(err)
	}
	block := "# redit-local setup: begin editor\n" + blockNote + "\n" +
		"export VISUAL=" + testRedit + "\nexport EDITOR=" + testRedit + "\n# redit-local setup: end editor\n"
	old := "# redit-local setup: begin editor\n" + blockNote + "\nexport EDITOR=/old\n# redit-local setup: end editor\n"
	tests := []struct {
		name, text, want string
		changed          bool
	}{
		{"new file", "", block, true},
		{
			"after the user's lines",
			"umask 022\nexport PATH=$HOME/bin:$PATH",
			"umask 022\nexport PATH=$HOME/bin:$PATH\n\n" + block,
			true,
		},
		{"already there", "umask 022\n\n" + block, "umask 022\n\n" + block, false},
		{"replaced where it is", "a\n\n" + old + "b\n", "a\n\n" + block + "b\n", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, changed, err := SetProfileBlock(tt.text, p)
			if err != nil || got != tt.want || changed != tt.changed {
				t.Errorf("got %q, %v, %v; want %q, %v", got, changed, err, tt.want, tt.changed)
			}
		})
	}
	if !HasProfileBlock("a\n"+block) || HasProfileBlock("a\n") || HasProfileBlock(block+block) {
		t.Error("HasProfileBlock is wrong")
	}
	if _, _, err := SetProfileBlock("a\r\n", p); !errors.Is(err, ErrConfigEncoding) {
		t.Errorf("Windows line endings: %v", err)
	}
	if _, _, err := SetProfileBlock("a\x00b", p); !errors.Is(err, ErrConfigEncoding) {
		t.Errorf("a NUL byte: %v", err)
	}
	if _, _, err := SetProfileBlock(block+block, p); !errors.Is(err, ErrBrokenBlock) {
		t.Errorf("two blocks: %v", err)
	}
}
