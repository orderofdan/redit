package core

import "strings"

// A DesktopEntry is what redit needs of a Linux .desktop file: the program's
// name, its command line without the places of the files, whether it opens
// one file per start (%f or %u), whether it runs in a terminal, and the
// program TryExec says must be installed for the entry to count.
type DesktopEntry struct {
	Name     string
	Exec     []string
	OneFile  bool
	Terminal bool
	TryExec  string
}

// ParseDesktopEntry reads the [Desktop Entry] group of a .desktop file
// (Desktop Entry Specification 1.5): the unlocalised Name, Exec split into
// arguments, with double quotes and their backslash escapes, and Terminal.
// Field codes go, as redit-local adds the files at the end; %% is a %. It
// gives false for a file without a name or a command, one marked Hidden,
// which the specification says to treat as not there, and one whose Type is
// not Application.
func ParseDesktopEntry(text string) (DesktopEntry, bool) {
	var e DesktopEntry
	var exec string
	inEntry, hidden, application := false, false, true
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "["):
			inEntry = line == "[Desktop Entry]"
		case !inEntry || strings.HasPrefix(line, "#"):
		default:
			key, value, ok := strings.Cut(line, "=")
			key, value = strings.TrimSpace(key), unescapeDesktop(strings.TrimSpace(value))
			switch {
			case !ok:
			case key == "Name":
				e.Name = value
			case key == "Exec":
				exec = value
			case key == "Terminal":
				e.Terminal = value == "true"
			case key == "TryExec":
				e.TryExec = value
			case key == "Hidden":
				hidden = value == "true"
			case key == "Type":
				application = value == "Application"
			}
		}
	}
	e.Exec, e.OneFile = execArgs(exec)
	return e, e.Name != "" && len(e.Exec) > 0 && !hidden && application
}

// unescapeDesktop undoes the escapes of a .desktop string value.
func unescapeDesktop(value string) string {
	return strings.NewReplacer(`\s`, " ", `\n`, "\n", `\t`, "\t", `\r`, "\r", `\\`, `\`).
		Replace(value)
}

// execArgs splits an Exec value into arguments and drops its field codes,
// saying whether one of them asks for one file per start.
func execArgs(exec string) ([]string, bool) {
	var args []string
	var arg strings.Builder
	oneFile, quoted, started := false, false, false
	for i := 0; i < len(exec); i++ {
		c := exec[i]
		switch {
		case quoted && c == '\\' && i+1 < len(exec):
			i++
			arg.WriteByte(exec[i])
		case c == '"':
			quoted, started = !quoted, true
		case c == ' ' && !quoted:
			if started {
				args = append(args, arg.String())
			}
			arg.Reset()
			started = false
		case c == '%' && i+1 < len(exec):
			i++
			switch exec[i] {
			case '%':
				arg.WriteByte('%')
			case 'f', 'u':
				oneFile = true
			}
			started = started || exec[i] == '%'
		default:
			arg.WriteByte(c)
			started = true
		}
	}
	if started {
		args = append(args, arg.String())
	}
	return args, oneFile
}
