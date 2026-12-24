package core

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"path"
	"slices"
	"strconv"
	"strings"
)

// The places redit uses on a server, relative to a home folder (decision
// 0008, DESIGN): setup makes ~/.redit and its keys folder, and redit reads
// them; redit alone makes the copies folder, in the running user's own home;
// and setup installs the program there. Each user's runtime folder is in
// runUserBase.
const (
	ServerReditDir  = ".redit"
	ServerKeysDir   = ServerReditDir + "/keys"
	ServerCopiesDir = ServerReditDir + "/copies"
	// CopiesLook is the file in the copies folder whose lock a run holds
	// while it looks at the kept originals, which stays there; its name is
	// neither a copy's nor a record's (RD-65.1).
	CopiesLook    = "looking.lock"
	serverProgram = ".local/bin/redit"
	// RootCopy is the copy of redit only root may change that the README
	// gives for sudo visudo and sudo systemctl edit; setup checks it and
	// never changes it (RD-36).
	RootCopy    = "/usr/local/bin/redit"
	runUserBase = "/run/user"
)

// KeyFileName is the file name of a computer's key in the keys folder.
func KeyFileName(name string) string {
	return name + ".key"
}

// ServerKey is the path of a computer's key on the server, relative to home.
func ServerKey(name string) string {
	return path.Join(ServerKeysDir, KeyFileName(name))
}

// RunUserDir is the user's runtime folder, where the socket goes when it
// exists, which systemd empties when the last session ends.
func RunUserDir(uid int) string {
	return runUserBase + "/" + strconv.Itoa(uid)
}

// ErrBadName is a computer's name that ComputerName could not have given; it
// would be written into a shell script, so nothing else may pass.
var ErrBadName = errors.New("is not a computer name setup gives")

// probeMarker starts the probe's answer, after a line break, so text a login
// script printed before it, with or without its own line break, is skipped.
const probeMarker = "redit-local setup probe"

// The probe's names for the state of ~/.redit and its keys folder.
const (
	DirMissing = "missing" // ~/.redit is not there, or it is private and its keys folder is not there
	DirPrivate = "private" // both are folders with mode 700
	DirOpen    = "open"    // ~/.redit or its keys folder is there, but not with mode 700
	DirLink    = "link"    // either is a symbolic link, which setup will not follow
)

// rootCopyProbe is the probe's part on RootCopy: its checksum, what it is,
// and the first folder on its way others than root may write, so setup can
// warn of a copy someone other than root could change.
var rootCopyProbe = `printf 'rootcopy=%s\n' "$(sum ` + RootCopy + `)"
` + copyKindScript(RootCopy) + folderOpenScript(RootCopyFolders)

// copyKindScript prints rootcopykind= and what file is: a link
// first, since stat would follow it, then none, then by its owner and mode.
func copyKindScript(file string) string {
	return `if [ -L ` + file + ` ]; then echo rootcopykind=` + CopyLink + `
elif [ ! -e ` + file + ` ]; then echo rootcopykind=` + CopyNone + `
elif [ "$(owner ` + file + `)" != 0 ]; then echo rootcopykind=` + CopyNotRoot + `
elif [ $(( 0$(mode ` + file + `) & 022 )) -ne 0 ]; then echo rootcopykind=` + CopyOpen + `
else echo rootcopykind=` + CopyRoot + `; fi
`
}

// RootCopyFolders are the folders on the way to RootCopy, from its own:
// someone other than root who may write any of them could swap RootCopy, by
// replacing it or by renaming a folder and making another (RD-43).
var RootCopyFolders = []string{"/usr/local/bin", "/usr/local", "/usr", "/"}

// folderOpenScript prints rootcopydir= and the first of dirs that someone
// other than root may write, following a link to the folder it is, as writes
// do, or root when there is none. Group staff may write /usr/local and the
// folders in it on a Debian installed before 2018, or wherever
// /etc/staff-group-for-usr-local exists (Debian Policy 9.1.2).
func folderOpenScript(dirs []string) string {
	return `open=
for d in ` + strings.Join(dirs, " ") + `; do
if [ "$(owner -L "$d")" != 0 ] || [ $(( 0$(mode -L "$d") & 022 )) -ne 0 ]; then open=$d; break; fi
done
printf 'rootcopydir=%s\n' "${open:-root}"
`
}

// openDir reads the probe's rootcopydir: a folder, or root for none.
func openDir(value string) string {
	if value == "root" {
		return ""
	}
	return value
}

// The probe's names for what RootCopy is, so setup can warn of a copy that
// someone other than root could change, which sudo visudo would run as root
// (RD-38).
const (
	CopyNone    = "none"    // there is none
	CopyLink    = "link"    // it is a symbolic link
	CopyNotRoot = "notroot" // root does not own it
	CopyOpen    = "open"    // group or others may write it
	CopyRoot    = "root"    // root owns it and alone may write it
)

// copyKinds are the kinds the probe gives.
var copyKinds = []string{CopyNone, CopyLink, CopyNotRoot, CopyOpen, CopyRoot}

// ProbeScript is the shell script setup runs on the server to learn what it
// needs: the commands setup needs that are missing, the system and
// processor, the user's ID and home folder, whether /run/user/UID exists, the
// state of ~/.redit, the checksums of the key and the program redit
// installed before, or none, and of the copy of redit only root may change,
// with what that copy is and whether others than root may write a folder on
// its way, the login shell, which sshd sets in SHELL from
// the user database, and the checksum and text of each startup file setup
// may write VISUAL and EDITOR into. HOME is the server's own for this login; redit
// on the server reads the home folder from the user database, and the two
// agree unless a login script changes HOME.
func ProbeScript(name string) (string, error) {
	if !computerNames.MatchString(name) {
		return "", ErrBadName
	}
	reditDir, keysDir := `"$HOME/`+ServerReditDir+`"`, `"$HOME/`+ServerKeysDir+`"`
	return `{
set -u
echo
echo '` + probeMarker + `'
` + shellFunctions + `missing=
for tool in uname id base64 cut stat wc tr mktemp; do command -v "$tool" >/dev/null 2>&1 || missing="$missing $tool"; done
command -v sha256sum >/dev/null 2>&1 || command -v shasum >/dev/null 2>&1 || command -v sha256 >/dev/null 2>&1 || missing="$missing sha256sum"
printf 'missing=%s\n' "$missing"
printf 'system=%s\n' "$(uname -s)"
printf 'machine=%s\n' "$(uname -m)"
printf 'uid=%s\n' "$(id -u)"
printf 'home=%s\n' "$HOME"
if [ -d "` + runUserBase + `/$(id -u)" ]; then echo runuser=yes; else echo runuser=no; fi
if [ -L ` + reditDir + ` ] || [ -L ` + keysDir + ` ]; then echo reditdir=` + DirLink + `
elif [ ! -d ` + reditDir + ` ]; then echo reditdir=` + DirMissing + `
elif [ "$(mode ` + reditDir + `)" != 700 ]; then echo reditdir=` + DirOpen + `
elif [ ! -d ` + keysDir + ` ]; then echo reditdir=` + DirMissing + `
elif [ "$(mode ` + keysDir + `)" != 700 ]; then echo reditdir=` + DirOpen + `
else echo reditdir=` + DirPrivate + `; fi
printf 'key=%s\n' "$(sum "$HOME/` + ServerKey(name) + `")"
printf 'redit=%s\n' "$(sum "$HOME/` + serverProgram + `")"
` + rootCopyProbe + unlinkProbe + `printf 'shell=%s\n' "${SHELL:-}"
for file in ` + strings.Join(StartupFiles, " ") + `; do
s=$(sum "$HOME/$file")
if [ "$s" != none ] && [ "$s" != ` + SumUnreadable + ` ] && [ ! -w "$HOME/$file" ]; then s=` + SumUnwritable + `; fi
printf 'startup %s=%s\n' "$file" "$s"
if [ "$s" = none ] || [ "$s" = ` + SumUnreadable + ` ] || [ "$s" = ` + SumUnwritable + ` ]; then :
elif [ $(( $(wc -c < "$HOME/$file") )) -gt ` + strconv.Itoa(MaxStartupFile) + ` ]; then printf 'text %s=` + tooLarge + `\n' "$file"
else printf 'text %s=%s\n' "$file" "$(base64 < "$HOME/$file" | tr -d '\n')"; fi
done
}
`, nil
}

// shellFunctions defines the shell functions the probe and the install script
// use, each in the form the server's system has (RD-52): mode and owner of a
// file, through GNU's stat -c or the BSDs' stat -f, which takes -L too;
// digest, the SHA-256 of standard input, through sha256sum, macOS's shasum or
// FreeBSD's sha256; decode64, through base64 -d, or -D where -d does not
// decode, as on older macOS, tried rather than told by the system's name, since
// GNU's base64 may come first on a Mac. The function
// sum prints a file's SHA-256, read from standard input so the file's name
// never reaches the output; none when nothing is at the path; and unreadable
// for something setup cannot read or replace, such as a file the user cannot
// read or a folder.
const shellFunctions = `if stat -c %a / >/dev/null 2>&1; then mode() { stat -c %a "$@"; }; owner() { stat -c %u "$@"; }
else mode() { stat -f %Lp "$@"; }; owner() { stat -f %u "$@"; }; fi
digest() { if command -v sha256sum >/dev/null 2>&1; then sha256sum; elif command -v shasum >/dev/null 2>&1; then shasum -a 256; else sha256 -q; fi | cut -d ' ' -f 1; }
if [ "$(printf cmVkaXQ= | base64 -d 2>/dev/null)" = redit ]; then decode64() { base64 -d; }; else decode64() { base64 -D; }; fi
sum() {
if [ ! -e "$1" ] && [ ! -L "$1" ]; then echo none
elif [ -f "$1" ] && [ -r "$1" ]; then digest < "$1"
else echo ` + SumUnreadable + `; fi; }
`

// SumUnreadable is the probe's checksum for a key or redit that is there but
// cannot be read, or is not a file.
const SumUnreadable = "unreadable"

// MaxStartupFile is the largest startup file the probe sends whole, and
// tooLarge what it sends for a larger one, which is not base64.
const (
	MaxStartupFile = 256 << 10
	tooLarge       = "too-large"
)

// SumUnwritable is the probe's checksum for a startup file the user can read
// but not write, such as a .profile that root owns.
const SumUnwritable = "unwritable"

// A StartupFile is what the probe found of a startup file: its SHA-256, ""
// for none, SumUnreadable or SumUnwritable, and its text, unless it is larger
// than setup takes. A file that changed while the probe read it, so its text
// does not match its checksum, counts as unreadable.
type StartupFile struct {
	Sum      string
	Text     []byte
	TooLarge bool
}

// A Probe is what a server told setup.
type Probe struct {
	System, Machine string
	UID             int
	Home            string
	RunUser         bool                   // /run/user/UID exists
	ReditDir        string                 // DirMissing, DirPrivate, DirOpen or DirLink
	Missing         []string               // commands setup needs that the server lacks
	KeySum          string                 // the installed key's SHA-256, "" for none, or SumUnreadable
	ReditSum        string                 // the installed redit's SHA-256, "" for none, or SumUnreadable
	RootCopySum     string                 // RootCopy's SHA-256, "" for none, or SumUnreadable
	RootCopyKind    string                 // what RootCopy is: CopyNone, CopyLink, CopyNotRoot, CopyOpen or CopyRoot
	RootCopyOpenDir string                 // the first of RootCopyFolders others than root may write, or ""
	Shell           string                 // the login shell, "" when SHELL was not set
	User            string                 // the user's name
	Unlink          string                 // whether setup's sshd drop-in is there: UnlinkYes, UnlinkNo or UnlinkUnknown
	Sudo            bool                   // the server has sudo
	Startup         map[string]StartupFile // by name from StartupFiles
}

// RootCopyUnsafe says whether someone other than root could change what
// RootCopy runs as root: it is a link, wherever it leads, which setup does not
// judge, or root does not own it alone.
func (p Probe) RootCopyUnsafe() bool {
	return p.RootCopyKind == CopyLink || p.RootCopyKind == CopyNotRoot || p.RootCopyKind == CopyOpen
}

// ErrProbe is a probe answer that lacks a value or holds one that cannot be
// right.
var ErrProbe = errors.New("the server's answer could not be read")

// ParseProbe reads the probe script's answer, from its marker on; a value
// printed twice counts as the last, which the real probe prints. A server
// that lacks a command setup needs gives a probe with only Missing, System
// and Machine set, so setup can say which; anything else wrong is ErrProbe.
func ParseProbe(answer string) (Probe, error) {
	answer = strings.ReplaceAll(answer, "\r\n", "\n")
	_, after, found := strings.Cut(answer, "\n"+probeMarker+"\n")
	if !found {
		return Probe{}, ErrProbe
	}
	values := map[string]string{}
	for line := range strings.Lines(after) {
		if key, value, ok := strings.Cut(strings.TrimSuffix(line, "\n"), "="); ok {
			values[key] = value
		}
	}
	if missing := strings.Fields(values["missing"]); len(missing) > 0 {
		return Probe{Missing: missing, System: values["system"], Machine: values["machine"]}, nil
	}
	uid, err := strconv.Atoi(values["uid"])
	p := Probe{
		System: values["system"], Machine: values["machine"], UID: uid, Home: values["home"],
		RunUser: values["runuser"] == "yes", ReditDir: values["reditdir"],
		KeySum: sumOrNone(values["key"]), ReditSum: sumOrNone(values["redit"]),
		RootCopySum: sumOrNone(values["rootcopy"]), RootCopyKind: values["rootcopykind"],
		RootCopyOpenDir: openDir(values["rootcopydir"]),
		User:            values["user"], Unlink: values["unlink"], Sudo: values["sudo"] == "yes",
	}
	p.Shell = values["shell"]
	startup, startupOK := parseStartup(values)
	p.Startup = startup
	dirRead := values["rootcopydir"] == "root" ||
		slices.Contains(RootCopyFolders, values["rootcopydir"])
	_, userSaid := values["user"] // empty for a user ID without a name, as when the user database is offline
	unlinkRead := userSaid &&
		slices.Contains([]string{UnlinkYes, UnlinkNo, UnlinkUnknown}, p.Unlink) &&
		(values["sudo"] == "yes" || values["sudo"] == "no")
	if err != nil || !startupOK || !dirRead || !unlinkRead || !p.valid(values["runuser"]) {
		return Probe{}, ErrProbe
	}
	return p, nil
}

// parseStartup reads the probe's lines on each startup file, and says
// whether they could be right: a checksum, and text that matches it, unless
// the file is missing, unreadable or too large.
func parseStartup(values map[string]string) (map[string]StartupFile, bool) {
	files := map[string]StartupFile{}
	for _, name := range StartupFiles {
		raw := values["startup "+name]
		f := StartupFile{Sum: sumOrNone(raw)}
		text, hasText := values["text "+name]
		switch {
		case raw == SumUnwritable:
			f.Sum = SumUnwritable
		case f.Sum == "?":
			return nil, false
		case f.Sum == "" || f.Sum == SumUnreadable:
		case text == tooLarge:
			f.TooLarge = true
		default:
			decoded, err := base64.StdEncoding.DecodeString(text)
			switch {
			case !hasText || err != nil:
				return nil, false
			case Sum(decoded) != f.Sum:
				f.Sum = SumUnreadable
			default:
				f.Text = decoded
			}
		}
		files[name] = f
	}
	return files, true
}

// valid says whether every value the probe read is one it could have given.
func (p Probe) valid(runuser string) bool {
	knownDir := p.ReditDir == DirMissing || p.ReditDir == DirPrivate || p.ReditDir == DirOpen ||
		p.ReditDir == DirLink
	sumsRead := p.KeySum != "?" && p.ReditSum != "?" && p.RootCopySum != "?" &&
		slices.Contains(copyKinds, p.RootCopyKind)
	known := p.System != "" && p.Machine != "" && (runuser == "yes" || runuser == "no")
	return p.UID >= 0 && path.IsAbs(p.Home) && known && knownDir && sumsRead
}

// IsSum says whether a value from the probe is a checksum, not none,
// unreadable or unknown.
func IsSum(value string) bool {
	return len(value) == 2*sha256.Size && strings.Trim(value, "0123456789abcdef") == ""
}

// sumOrNone reads a checksum: "" for none, SumUnreadable as it is, and "?"
// for anything that is not one.
func sumOrNone(value string) string {
	switch value {
	case "none":
		return ""
	case SumUnreadable:
		return SumUnreadable
	}
	if !IsSum(value) {
		return "?"
	}
	return value
}

// Sum is the SHA-256 of content as sha256sum prints it.
func Sum(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

// InstalledRedit is where setup installs redit on a server, given the
// server's home folder.
func InstalledRedit(home string) string {
	return path.Join(home, serverProgram)
}

// SocketDir is the folder for the computer's socket on the server: the
// user's runtime folder when it exists, which systemd empties when the last
// session ends, and ~/.redit otherwise (decision 0008).
func SocketDir(p Probe) string {
	if p.RunUser {
		return RunUserDir(p.UID)
	}
	return path.Join(p.Home, ServerReditDir)
}

// Install is what setup changes on the server, each part only when the user
// agreed: making ~/.redit and its keys folder private, the key and redit,
// each nil when it stays, and a startup file, nil when it stays. KeyWas and
// ReditWas are the checksums the probe found, "" for none, so a file that
// changed since is not replaced.
type Install struct {
	Name             string
	MakeDir          bool
	Key, Redit       []byte
	KeyWas, ReditWas string
	Startup          *StartupChange
}

// A StartupChange is a startup file's new text, by its name from
// StartupFiles, and the checksum the probe found, "" for none.
type StartupChange struct {
	File string
	Text []byte
	Was  string
}

// The install script's exit statuses for what changed since the probe, and
// for a startup file it could not write or put back, which setup reports in
// its own words.
const (
	ChangedSinceProbe = 3 // a file's checksum is not what the probe found
	NotFolder         = 4 // ~/.redit became a link
	StartupKept       = 5 // the startup file may be incomplete; its old text is kept
)

// KeptMarker starts the line the install script writes on standard error
// with the path of a startup file's kept old text.
const KeptMarker = "redit-local setup: kept "

// InstallScript is the shell script that makes the agreed changes. It is
// read whole before it runs, so a connection cut in the middle runs nothing.
// It checks first that every file it will replace is as the probe saw it,
// and stops before changing anything if not. It writes redit's own files
// in a private folder beside each and renames them into place, so each is
// either as it was or fully replaced, and removes those folders on any
// failure or signal. A startup
// file is the user's own, so it is written in place, keeping its inode,
// mode and any link, and put back as it was when the write fails. It ends
// with the probe, so the checksums come back to be checked.
func InstallScript(in Install) (string, error) {
	probe, err := ProbeScript(in.Name)
	if err != nil {
		return "", err
	}
	key, program := ServerKey(in.Name), serverProgram
	var b strings.Builder
	installStart(&b)
	if in.Key != nil {
		b.WriteString("unchanged " + home(key) + " " + orNone(in.KeyWas) + "\n")
	}
	if in.Redit != nil {
		b.WriteString("unchanged " + home(program) + " " + orNone(in.ReditWas) + "\n")
	}
	if in.Startup != nil {
		b.WriteString("unchanged " + home(in.Startup.File) + " " + orNone(in.Startup.Was) + "\n")
	}
	if in.MakeDir || in.Key != nil {
		b.WriteString("(umask 077; mkdir -p " + home(ServerKeysDir) + ")\n")
	}
	if in.MakeDir {
		b.WriteString("chmod 700 " + home(ServerReditDir) + " " + home(ServerKeysDir) + "\n")
	}
	if in.Key != nil {
		writeFile(&b, key, in.Key, "600", stageKey)
	}
	if in.Redit != nil {
		b.WriteString("mkdir -p " + home(path.Dir(serverProgram)) + "\n")
		writeFile(&b, program, in.Redit, "755", stageRedit)
	}
	if in.Startup != nil {
		writeStartup(&b, *in.Startup)
	}
	b.WriteString("trap - EXIT HUP INT TERM\n}\n")
	b.WriteString(probe)
	return b.String(), nil
}

// home quotes a path relative to the server's home folder for the shell.
func home(file string) string {
	return `"$HOME/` + file + `"`
}

// stageKey and stageRedit are the shell variables that name the private
// folders the key and redit are written in before they are renamed into
// place, "" when there is none, which the cleanup removes (RD-85).
const (
	stageKey   = "stagekey"
	stageRedit = "stageredit"
)

func orNone(sum string) string {
	if sum == "" {
		return "none"
	}
	return sum
}

// installStart begins the install script: stop at the first failure, remove
// the staging folders on any failure or signal, check a file is as the probe
// saw it, and refuse a ~/.redit or keys folder that became a link.
func installStart(b *strings.Builder) {
	b.WriteString("{\nset -eu\nwriting=\ncopied=\nstage=\n" + stageKey + "=\n" + stageRedit + "=\n")
	b.WriteString("cleanup() {\n")
	for _, v := range []string{stageKey, stageRedit} {
		b.WriteString(`if [ -n "$` + v + `" ]; then rm -rf "$` + v + `"; fi` + "\n")
	}
	b.WriteString(
		`if [ -n "$writing" ] && [ -n "$copied" ] && cat "$stage/old" > "$writing"; then rm -rf "$stage"
elif [ -n "$writing" ] && [ -n "$copied" ]; then echo "` + KeptMarker + `$stage/old" >&2; exit ` +
			strconv.Itoa(
				StartupKept,
			) + `
elif [ -n "$writing" ]; then rm -f "$writing"; rm -rf "$stage"
elif [ -n "$stage" ]; then rm -rf "$stage"; fi
}
trap cleanup EXIT
`,
	)
	b.WriteString("trap 'exit 1' HUP INT TERM\n")
	b.WriteString(shellFunctions)
	b.WriteString(
		`unchanged() { if [ "$(sum "$1")" != "$2" ]; then echo "redit-local setup: $1 changed since setup ` +
			`looked at it" >&2; exit ` + strconv.Itoa(
			ChangedSinceProbe,
		) + "; fi; }\n",
	)
	b.WriteString(
		"if [ -L " + home(
			ServerReditDir,
		) + " ] || [ -L " + home(
			ServerKeysDir,
		) + ` ]; then echo "redit-local ` +
			`setup: ~/.redit or its keys folder is a link" >&2; exit ` + strconv.Itoa(
			NotFolder,
		) + "; fi\n",
	)
}

// installEnd ends each file's base64 text; base64 never holds an underscore.
const installEnd = "REDIT_END_OF_FILE"

// stagePrefix begins the name of the folder setup writes redit's own files
// in before it renames them into place (RD-85).
const stagePrefix = ".redit-setup."

// writeFile adds the steps that write content with mode and rename it over
// file, a path relative to home: in a folder of this run's own beside file,
// made by mktemp, whose path the shell variable dirVar names, with that
// folder as the working directory, so the decode, the chmod and the rename
// go to the folder made even when someone who may write file's folder
// renames it and puts another under its name, and only once the folder is
// seen to be the user's own with mode 700; nothing planted, a link, a pipe or
// a device, can take the bytes or the chmod (RD-65.4, RD-85). Then the
// folder goes.
func writeFile(b *strings.Builder, file string, content []byte, mode, dirVar string) {
	b.WriteString(dirVar + "=$(mktemp -d " + home(path.Dir(file)+"/"+stagePrefix+"XXXXXX") + ")\n")
	b.WriteString(
		`(cd "$` + dirVar + `" && [ "$(owner .)" = "$(id -u)" ] && [ "$(mode .)" = 700 ] && ` +
			"(set -C; umask 077; decode64 > new) && chmod " + mode + " new && mv -f new " + home(file) +
			") <<'" + installEnd + "'\n",
	)
	writeBase64(b, content)
	b.WriteString(`rmdir "$` + dirVar + `"` + "\n" + dirVar + "=\n")
}

// decode adds the steps that write content, carried as base64 lines, into
// target, already quoted for the shell, readable only by the user, made new:
// with set -C the shell refuses a target that is there by then.
func decode(b *strings.Builder, target string, content []byte) {
	b.WriteString("(set -C; umask 077; decode64 > " + target + ") <<'" + installEnd + "'\n")
	writeBase64(b, content)
}

// writeBase64 adds content as base64 lines of 76 characters, then the end
// of the text that installEnd marks.
func writeBase64(b *strings.Builder, content []byte) {
	text := base64.StdEncoding.EncodeToString(content)
	for len(text) > 76 {
		b.WriteString(text[:76] + "\n")
		text = text[76:]
	}
	b.WriteString(text + "\n" + installEnd + "\n")
}

// writeStartup adds the steps that write a startup file in place: in a
// private folder of this run's own in ~/.redit, decode the new text and check
// it, and keep a copy of the old text; then write over the file with cat,
// which keeps its inode, mode and links, and sync it. Should the write fail,
// the cleanup puts the old text back, or removes a file that was not there;
// should that fail too, it keeps the copy and names it.
func writeStartup(b *strings.Builder, c StartupChange) {
	target := home(c.File)
	b.WriteString("(umask 077; mkdir -p " + home(ServerReditDir) + ")\n")
	b.WriteString("stage=$(mktemp -d " + home(ServerReditDir+"/startup.XXXXXX") + ")\n")
	if dir := path.Dir(c.File); dir != "." {
		b.WriteString("mkdir -p " + home(dir) + "\n")
	}
	decode(b, `"$stage/new"`, c.Text)
	b.WriteString(`if [ "$(sum "$stage/new")" != ` + Sum(c.Text) +
		` ]; then echo "redit-local setup: the new ` + c.File + ` did not arrive whole" >&2; exit 1; fi` + "\n")
	b.WriteString(
		"if [ -e " + target + " ]; then cat " + target + " > \"$stage/old\"; copied=yes; fi\n",
	)
	if c.Was != "" { // what would be put back must be what the probe saw
		b.WriteString(`unchanged "$stage/old" ` + c.Was + "\n")
	}
	b.WriteString("writing=" + target + "\ncat \"$stage/new\" > " + target + "\n")
	b.WriteString("sync " + target + " 2>/dev/null || sync\nwriting=\nrm -rf \"$stage\"\nstage=\n")
}
