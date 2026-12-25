package core

import (
	"errors"
	"slices"
	"strconv"
	"strings"
)

// Args is what redit makes of its command line: the files to edit, and the
// line to start on when a caller asked for one.
type Args struct {
	Files []string
	Line  int // 0 when no line was asked for
}

// OptionError is an argument that looks like an option before --. There are
// none: redit's options are set in its REDIT_ variables.
type OptionError struct {
	Arg string
}

func (e *OptionError) Error() string {
	return e.Arg + " is an option, and redit takes only file names"
}

// ErrNoFiles is a command line without a file.
var ErrNoFiles = errors.New("no file was named")

// ParseArgs reads redit's command line the way callers pass it
// (docs/research/editor-callers.md): visudo puts a lone -- before the file,
// systemctl and less put +NUMBER before it, and sudoedit and systemctl pass
// several files (systemctl gives no line then). After --, every argument is a
// file. Before it, +NUMBER is the line to start on, and a number too large to
// read is ignored, since the line is only a hint; any other argument that
// starts with - is refused, because redit's options are set in its REDIT_ variables;
// and the rest are files. An empty argument, which a caller that splits on
// single spaces can pass, names nothing and is skipped. A lone - is a name.
func ParseArgs(args []string) (Args, error) {
	var a Args
	for i, arg := range args {
		switch {
		case arg == "--":
			a.Files = append(a.Files, nonEmpty(args[i+1:])...)
			return a.withFiles()
		case isLine(arg):
			if line, err := strconv.Atoi(arg[1:]); err == nil && line >= 1 {
				a.Line = line
			}
		case strings.HasPrefix(arg, "-") && arg != "-":
			return Args{}, &OptionError{Arg: arg}
		case arg != "":
			a.Files = append(a.Files, arg)
		}
	}
	return a.withFiles()
}

func nonEmpty(args []string) []string {
	return slices.DeleteFunc(slices.Clone(args), func(arg string) bool { return arg == "" })
}

func (a Args) withFiles() (Args, error) {
	if len(a.Files) == 0 {
		return Args{}, ErrNoFiles
	}
	return a, nil
}

// isLine says whether an argument is + followed by digits only.
func isLine(arg string) bool {
	return len(arg) > 1 && arg[0] == '+' && strings.Trim(arg[1:], "0123456789") == ""
}
