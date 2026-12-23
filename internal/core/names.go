package core

import (
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// reservedNames are the device names Windows refuses as a file's base name,
// whatever the extension (learn.microsoft.com, Naming Files, Paths, and
// Namespaces). COM and LPT also take the superscript digits 1, 2 and 3.
var reservedNames = func() []string {
	names := []string{"CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$"}
	for _, digit := range []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "¹", "²", "³"} {
		names = append(names, "COM"+digit, "LPT"+digit)
	}
	return names
}()

// SafeName turns the name of a file on the server into a name Windows accepts
// in the helper's sessions folder, changing as little as it can so the editor's
// title and the screen reader still say the real name. Characters Windows
// refuses, which are <>:"/\|?* and the control characters below space, become
// _, and so do bytes that are not UTF-8. A name longer than 150 UTF-16 units
// is cut to that length, keeping an extension of up to 16. A trailing dot or
// space, which Windows would drop, becomes _. A reserved device name, which
// Windows checks before the first dot, gets a _ after it: CON becomes CON_,
// and nul.tar.gz becomes nul_.tar.gz.
func SafeName(name string) string {
	var safe []rune
	for name != "" {
		r, size := utf8.DecodeRuneInString(name)
		if r == utf8.RuneError && size == 1 || r < 0x20 || strings.ContainsRune(`<>:"/\|?*`, r) {
			r = '_' // bytes that are not UTF-8, such as a Latin-1 name, too
		}
		safe = append(safe, r)
		name = name[size:]
	}
	// Cut first, so a cut that ends in a dot or a space is repaired too.
	safe = []rune(shorten(string(safe)))
	for i := len(safe) - 1; i >= 0 && (safe[i] == '.' || safe[i] == ' '); i-- {
		safe[i] = '_'
	}
	name = string(safe)
	if name == "" {
		return "_"
	}
	base, rest, dotted := strings.Cut(name, ".")
	device := strings.TrimRight(base, " ") // "CON .txt" is the device too
	if !slices.ContainsFunc(
		reservedNames,
		func(r string) bool { return strings.EqualFold(device, r) },
	) {
		return name
	}
	if dotted {
		return base + "_." + rest
	}
	return base + "_"
}

// computerNames are the names redit-local setup gives computers: lower-case
// letters, digits and hyphens (decision 0008).
var computerNames = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// The parts of a forwarded socket's file name around the computer's name.
const (
	socketPrefix = "redit-"
	socketSuffix = ".sock"
)

// SocketFile is the file name of a computer's forwarded socket, redit-NAME.sock.
func SocketFile(name string) string {
	return socketPrefix + name + socketSuffix
}

// ConnectionSocketFile is the file name of the socket redit-local ssh
// forwards for one connection: redit-NAME.ID.sock, with ID 16 lower-case
// hexadecimal digits (decision 0008, Update 2026-12-21).
func ConnectionSocketFile(name, id string) string {
	return socketPrefix + name + "." + id + socketSuffix
}

// connectionIDs are the IDs redit-local ssh gives one connection's socket:
// 16 lower-case hexadecimal digits.
var connectionIDs = regexp.MustCompile(`^[0-9a-f]{16}$`)

// SocketName reads a computer's name from a forwarded socket's file name,
// redit-NAME.sock, or redit-NAME.ID.sock for a socket redit-local ssh made
// for one connection, and says whether the name is one setup could
// have given. The name also names the computer's key, so nothing else may
// pass. A computer's name has no dot, so the dot marks the ID.
func SocketName(file string) (name string, oneConnection, ok bool) {
	rest, ok := strings.CutPrefix(file, socketPrefix)
	if !ok {
		return "", false, false
	}
	if rest, ok = strings.CutSuffix(rest, socketSuffix); !ok {
		return "", false, false
	}
	if name, id, dotted := strings.Cut(rest, "."); dotted {
		return name, true, computerNames.MatchString(name) && connectionIDs.MatchString(id)
	}
	return rest, false, computerNames.MatchString(rest)
}

// maxNameUnits is how long a name may be, in UTF-16 units, as Windows counts:
// with the sessions folder before it, a path stays well under the 260 that
// classic Notepad and many editors can open. A reserved device name can take
// one _ more.
const maxNameUnits = 150

// maxExtUnits is the longest extension shorten keeps.
const maxExtUnits = 16

// shorten cuts a name that is too long, keeping its extension when that is
// short, so the editor still knows the kind of file. It counts in one pass,
// so a name of any length costs time in proportion to its length.
func shorten(name string) string {
	if utf16Len(name) <= maxNameUnits {
		return name
	}
	ext := path.Ext(name)
	if utf16Len(ext) > maxExtUnits {
		ext = ""
	}
	budget := maxNameUnits - utf16Len(ext)
	var b strings.Builder
	for _, r := range strings.TrimSuffix(name, ext) {
		if budget -= utf16.RuneLen(r); budget < 0 {
			break
		}
		b.WriteRune(r)
	}
	return b.String() + ext
}

func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}

// ServerSystems and ServerArchitectures are the systems and processors redit
// is built for as a server, by Go's names (decision 0009, RD-52).
var (
	ServerSystems       = []string{"linux", "darwin", "freebsd"}
	ServerArchitectures = []string{"amd64", "arm64"}
)

// ReditProgram is the name of redit built for a system and processor, by
// Go's names, as dist writes it and redit-local embeds it.
func ReditProgram(goos, arch string) string {
	return "redit-" + goos + "-" + arch
}

// ServerSystem gives Go's name for a server's system as uname -s names it,
// and whether redit runs there.
func ServerSystem(system string) (string, bool) {
	goos, ok := map[string]string{"Linux": "linux", "Darwin": "darwin", "FreeBSD": "freebsd"}[system]
	return goos, ok
}

// ServerTarget gives Go's names for a server's system and processor as uname
// -s and uname -m name them, and whether redit is built for them: x86_64 on
// Linux and macOS is amd64 on FreeBSD, and aarch64 on Linux is arm64
// elsewhere.
func ServerTarget(system, machine string) (goos, arch string, ok bool) {
	goos, known := ServerSystem(system)
	arch, knownArch := map[string]string{
		"x86_64": "amd64", "amd64": "amd64", "aarch64": "arm64", "arm64": "arm64",
	}[machine]
	if !known || !knownArch {
		return "", "", false
	}
	return goos, arch, true
}

// DisplayNames are the names redit's messages give the files it edits: each
// file's base name, as the editor's title says it, or the path as named when
// another file has the same base name, as in redit a/x.conf b/x.conf, so no
// two files sound alike.
func DisplayNames(files []string) []string {
	bases := make([]string, len(files))
	for i, file := range files {
		bases[i] = path.Base(file)
	}
	names := slices.Clone(bases)
	for i, base := range bases {
		if slices.Index(bases, base) != i || slices.Index(bases[i+1:], base) >= 0 {
			names[i] = files[i]
		}
	}
	return names
}

// A Copy is a temporary copy a caller passed to redit in place of the real
// file: the real file, and the program that made the copy.
type Copy struct {
	Real, Caller string
}

// copyLetters are the characters of the random parts of sudoedit's copies
// and of the copies mkstemp makes for crontab.
const copyLetters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// CopiesOf works out the real files behind a caller's temporary copies, one
// Copy for each file, empty for a file it cannot tell, from the files' paths
// and the command line of the program that started redit
// (docs/research/editor-callers.md, "Update 2026-12-20, the copies of sudoedit
// and systemctl edit"). The copy of systemctl edit sits beside the real file
// as .# and the real name followed by sixteen hexadecimal digits, and counts
// only when systemctl edit started redit, as other programs leave files of
// that form behind. The copies of sudoedit sit in a temporary folder, each the
// real name with eight random letters or digits before its extension, in the
// order of sudoedit's files, which end its command line; so the files are
// paired with the last arguments in order, and named only when every pair
// fits, which also keeps two files of the same name apart. The copies of
// crontab -e are named crontab, as Debian's own copy already is, when crontab
// may have started redit, by their form and what can be read of the parent's
// command line (crontabCopy, RD-58, RD-59).
func CopiesOf(files, parentArgs []string) []Copy {
	copies := make([]Copy, len(files))
	switch {
	case isSystemctlEdit(parentArgs):
		for i, file := range files {
			copies[i] = systemctlCopy(file)
		}
	case isSudoedit(parentArgs) && len(parentArgs) > len(files):
		operands := parentArgs[len(parentArgs)-len(files):]
		for i, file := range files {
			if !isSudoeditCopy(path.Base(file), path.Base(operands[i])) {
				return make([]Copy, len(files))
			}
			copies[i] = Copy{Real: operands[i], Caller: "sudoedit"}
		}
	default:
		for i, file := range files {
			copies[i] = crontabCopy(file, parentArgs)
		}
	}
	return copies
}

// crontabCopy gives the user's crontab for a copy named as a crontab -e
// names it, when crontab may have started redit (mayBeCrontab), or an empty
// Copy, so a file the user names the same way and opens from their own shell
// keeps its name. The copies are, in /tmp, crontab.XXXXXX from cronie and
// dcron, crontab.XXXXXXXXXX from the crontab of macOS and FreeBSD and
// crontab_XXXXXX from systemd-cron's, each X a random letter or digit, and
// BusyBox's spool folder crontabs followed by a dot and crontab's process
// number, in whatever folder its build keeps the spool
// (docs/research/editor-callers.md).
func crontabCopy(file string, parentArgs []string) Copy {
	dir, base := path.Split(file)
	inTmp := dir == "/tmp/"
	random, dotted := strings.CutPrefix(base, "crontab.")
	underscored, isUnderscored := strings.CutPrefix(base, "crontab_")
	pid, isSpool := strings.CutPrefix(base, "crontabs.")
	isCopy := (inTmp && dotted && (isRandom(random, 6) || isRandom(random, 10))) ||
		(inTmp && isUnderscored && isRandom(underscored, 6)) ||
		(isSpool && pid != "" && len(pid) <= 10 && strings.Trim(pid, "0123456789") == "")
	if !isCopy || !mayBeCrontab(parentArgs, file) {
		return Copy{}
	}
	return Copy{Real: "crontab", Caller: "crontab"}
}

// mayBeCrontab says whether crontab may have started redit: the parent's
// command line cannot be read, as macOS keeps a root crontab's from other
// users; or it is crontab's, or BusyBox's crontab; or it is a shell's run with
// -c and a command ending in the file, as dash keeps its own process rather
// than becoming the editor, whoever ran that shell.
func mayBeCrontab(args []string, file string) bool {
	switch {
	case len(args) == 0:
		return true
	case path.Base(args[0]) == "crontab",
		path.Base(args[0]) == "busybox" && len(args) > 1 && args[1] == "crontab":
		return true
	default:
		return len(args) == 3 && slices.Contains(shells, path.Base(args[0])) &&
			args[1] == "-c" && strings.HasSuffix(args[2], " "+file)
	}
}

// shells are the shells a crontab runs the editor through as /bin/sh.
var shells = []string{"sh", "dash", "bash", "ash", "ksh"}

// isRandom says whether s is n random letters or digits, as mkstemp and
// sudoedit make them.
func isRandom(s string, n int) bool {
	return len(s) == n && strings.Trim(s, copyLetters) == ""
}

// systemctlCopy gives the real file of a copy named as systemctl edit names
// it, or an empty Copy.
func systemctlCopy(file string) Copy {
	dir, base := path.Split(file)
	name, ok := strings.CutPrefix(base, ".#")
	if !ok || len(name) <= 16 || strings.Trim(name[len(name)-16:], "0123456789abcdef") != "" {
		return Copy{}
	}
	return Copy{Real: dir + name[:len(name)-16], Caller: "systemctl edit"}
}

// isSudoeditCopy says whether a copy's name is the real name with eight
// random letters or digits before the extension, which sudo takes from the
// last dot, so .bashrc has an empty stem.
func isSudoeditCopy(copyName, realName string) bool {
	ext := path.Ext(realName)
	rest, hasStem := strings.CutPrefix(copyName, strings.TrimSuffix(realName, ext))
	middle, hasExt := strings.CutSuffix(rest, ext)
	return hasStem && hasExt && isRandom(middle, 8)
}

// isSystemctlEdit says whether a command line is systemctl's edit.
func isSystemctlEdit(args []string) bool {
	return len(args) > 1 && path.Base(args[0]) == "systemctl" && slices.Contains(args[1:], "edit")
}

// isSudoedit says whether a command line is sudoedit's, or sudo's with -e,
// --edit, or -e among short options written together, such as -ne.
func isSudoedit(args []string) bool {
	if len(args) == 0 {
		return false
	}
	switch path.Base(args[0]) {
	case "sudoedit":
		return true
	case "sudo":
		return slices.ContainsFunc(args[1:], func(arg string) bool {
			return arg == "--edit" || len(arg) > 1 && arg[0] == '-' && arg[1] != '-' &&
				strings.ContainsRune(arg[1:], 'e')
		})
	default:
		return false
	}
}

// OpenAppName is the name of the app a command of macOS's open starts with
// -a, such as TextEdit for open -a TextEdit or open -a
// /Applications/TextEdit.app, so lines name the editor rather than open; it
// says false for any other command.
func OpenAppName(command []string) (string, bool) {
	if len(command) == 0 || path.Base(command[0]) != "open" {
		return "", false
	}
	if args := slices.Index(command, "--args"); args >= 0 {
		command = command[:args] // what follows is the app's own
	}
	i := slices.Index(command, "-a")
	if i < 0 || i+1 >= len(command) {
		return "", false
	}
	name := path.Base(strings.TrimRight(command[i+1], "/"))
	if ext := path.Ext(name); strings.EqualFold(ext, ".app") {
		name = strings.TrimSuffix(name, ext)
	}
	if name == "" || name == "." || name == "/" || strings.HasPrefix(name, "-") {
		return "", false
	}
	return name, true
}

// FolderToMake is what a new file's mkdir -p must make when the file's
// folder, as typed, goes through link, a link to target, which does not
// exist: target with the rest of the folder after the link. A rest with a ..
// is kept as typed, since the system takes each part in turn, and mkdir -p
// does too; without one it is cleaned. It is "" when target is (RD-42).
func FolderToMake(folder, link, target string) string {
	rest := strings.TrimPrefix(folder, link)
	switch {
	case target == "":
		return ""
	case slices.Contains(strings.Split(rest, "/"), ".."):
		return target + rest
	default:
		return path.Join(target, rest)
	}
}
