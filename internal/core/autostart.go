package core

import "strings"

// AutostartEntry is redit-local's XDG autostart file on Linux: the desktop
// runs args once as the user logs in (Desktop Application Autostart
// Specification). Terminal is false, since systemd's autostart generator,
// which GNOME and KDE use, ignores it; a terminal is part of args instead
// (decision 0013).
func AutostartEntry(args []string) string {
	return "[Desktop Entry]\n" +
		"Type=Application\n" +
		"Name=redit-local\n" +
		"Comment=Opens files from redit in your editor\n" +
		"Exec=" + desktopExec(args) + "\n" +
		"Terminal=false\n"
}

// desktopReserved are the characters that make an Exec argument need
// quotes (Desktop Entry Specification 1.5, The Exec key).
const desktopReserved = " \t\n\"'\\><~|&;$*?#()`"

// desktopExec is args as an Exec value: each argument with % doubled,
// quoted when it holds a reserved character, with ", `, $ and \ escaped
// inside the quotes, and then the whole value escaped as a string, which
// doubles each backslash again and writes line breaks as \n.
func desktopExec(args []string) string {
	quoted := make([]string, len(args))
	for i, arg := range args {
		arg = strings.ReplaceAll(arg, "%", "%%")
		if arg != "" && !strings.ContainsAny(arg, desktopReserved) {
			quoted[i] = arg
			continue
		}
		var b strings.Builder
		b.WriteByte('"')
		for i := range len(arg) { // byte by byte, so a path that is not UTF-8 stays as it is
			if strings.IndexByte("\"`$\\", arg[i]) >= 0 {
				b.WriteByte('\\')
			}
			b.WriteByte(arg[i])
		}
		b.WriteByte('"')
		quoted[i] = b.String()
	}
	return strings.NewReplacer(`\`, `\\`, "\n", `\n`, "\t", `\t`, "\r", `\r`).
		Replace(strings.Join(quoted, " "))
}
