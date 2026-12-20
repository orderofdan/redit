package core

import (
	"errors"
	"path"
	"regexp"
	"strings"
)

// The startup files setup may write VISUAL and EDITOR into, relative to the
// server's home folder (docs/research/shell-startup-files.md).
const (
	profileFile     = ".profile"
	bashProfileFile = ".bash_profile"
	bashLoginFile   = ".bash_login"
	zshenvFile      = ".zshenv"
	fishFile        = ".config/fish/conf.d/redit.fish"
)

// StartupFiles are the files the probe reports on, so ProfileFor can choose.
var StartupFiles = []string{bashProfileFile, bashLoginFile, profileFile, zshenvFile, fishFile}

// profileBlock names setup's block in a startup file.
const profileBlock = "editor"

// ErrUnknownShell is a login shell whose startup files setup does not know.
var ErrUnknownShell = errors.New("is a shell whose startup files redit-local setup does not know")

// ErrUnplainPath is a path to redit that callers would split or a shell
// would read differently: sudoedit and systemctl split EDITOR at spaces.
var ErrUnplainPath = errors.New("holds characters other than letters, digits, ., _, - and /")

// plainPath is an absolute path every caller of EDITOR takes as it is.
var plainPath = regexp.MustCompile(`^/[A-Za-z0-9._/-]+$`)

// A Profile is the startup file, relative to the server's home folder, that
// sets VISUAL and EDITOR for a login shell, and the lines that set them.
type Profile struct {
	File  string
	Lines []string
}

// ProfileFor chooses where the login shell, such as /bin/bash, gets VISUAL
// and EDITOR set to redit, the absolute path of the installed program. The
// function exists says whether a startup file, by its name from
// StartupFiles, exists on the server. Bash reads the first of .bash_profile,
// .bash_login and .profile at a login, and .profile is made when none
// exists; zsh reads .zshenv on every start; sh-like shells read .profile;
// fish reads every file in conf.d, so setup has one of its own.
func ProfileFor(shell string, exists func(string) bool, redit string) (Profile, error) {
	if !plainPath.MatchString(redit) {
		return Profile{}, ErrUnplainPath
	}
	posix := []string{"export VISUAL=" + redit, "export EDITOR=" + redit}
	switch path.Base(shell) {
	case "bash":
		for _, file := range []string{bashProfileFile, bashLoginFile} {
			if exists(file) {
				return Profile{File: file, Lines: posix}, nil
			}
		}
		return Profile{File: profileFile, Lines: posix}, nil
	case "zsh":
		return Profile{File: zshenvFile, Lines: posix}, nil
	case "sh", "dash", "ash", "ksh", "ksh93", "mksh", "busybox":
		return Profile{File: profileFile, Lines: posix}, nil
	case "fish":
		return Profile{
			File:  fishFile,
			Lines: []string{"set -gx VISUAL " + redit, "set -gx EDITOR " + redit},
		}, nil
	default:
		return Profile{}, ErrUnknownShell
	}
}

// SetProfileBlock gives the startup file's text with setup's block holding
// the profile's lines, as SetHostBlock does for the SSH config, and whether
// that changed anything. Unlike an SSH config, a startup file with Windows
// line endings is refused: the shell would keep the carriage return as part
// of the path to redit.
func SetProfileBlock(text string, p Profile) (result string, changed bool, err error) {
	if strings.Contains(text, "\r") {
		return text, false, ErrConfigEncoding
	}
	return setBlock(text, profileBlock, p.Lines)
}

// HasProfileBlock says whether the startup file's text already holds setup's
// block.
func HasProfileBlock(text string) bool {
	start, _, err := findBlock(text, profileBlock)
	return err == nil && start >= 0
}
