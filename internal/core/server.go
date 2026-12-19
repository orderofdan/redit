package core

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"path"
	"strconv"
	"strings"
)

// The places redit uses on a server, relative to the user's home folder
// (decision 0008, DESIGN).
const (
	serverReditDir = ".redit"
	serverKeysDir  = ".redit/keys"
	serverProgram  = ".local/bin/redit"
)

// ServerKey is the path of a computer's key on the server, relative to home.
func ServerKey(name string) string {
	return path.Join(serverKeysDir, name+".key")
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

// ProbeScript is the shell script setup runs on the server to learn what it
// needs: the commands setup needs that are missing, the system and
// processor, the user's ID and home folder, whether /run/user/UID exists, the
// state of ~/.redit, and the checksums of the key and the program redit
// installed before, or none. HOME is the server's own for this login; redit
// on the server reads the home folder from the user database, and the two
// agree unless a login script changes HOME.
func ProbeScript(name string) (string, error) {
	if !computerNames.MatchString(name) {
		return "", ErrBadName
	}
	reditDir, keysDir := `"$HOME/`+serverReditDir+`"`, `"$HOME/`+serverKeysDir+`"`
	return `{
set -u
echo
echo '` + probeMarker + `'
` + sumFunction + `missing=
for tool in uname id sha256sum base64 cut stat; do command -v "$tool" >/dev/null 2>&1 || missing="$missing $tool"; done
printf 'missing=%s\n' "$missing"
printf 'system=%s\n' "$(uname -s)"
printf 'machine=%s\n' "$(uname -m)"
printf 'uid=%s\n' "$(id -u)"
printf 'home=%s\n' "$HOME"
if [ -d "/run/user/$(id -u)" ]; then echo runuser=yes; else echo runuser=no; fi
if [ -L ` + reditDir + ` ] || [ -L ` + keysDir + ` ]; then echo reditdir=` + DirLink + `
elif [ ! -d ` + reditDir + ` ]; then echo reditdir=` + DirMissing + `
elif [ "$(stat -c %a ` + reditDir + `)" != 700 ]; then echo reditdir=` + DirOpen + `
elif [ ! -d ` + keysDir + ` ]; then echo reditdir=` + DirMissing + `
elif [ "$(stat -c %a ` + keysDir + `)" != 700 ]; then echo reditdir=` + DirOpen + `
else echo reditdir=` + DirPrivate + `; fi
printf 'key=%s\n' "$(sum "$HOME/` + ServerKey(name) + `")"
printf 'redit=%s\n' "$(sum "$HOME/` + serverProgram + `")"
}
`, nil
}

// sumFunction prints a file's SHA-256, read from standard input so the file's
// name never reaches the output; none when nothing is at the path; and
// unreadable for something setup cannot read or replace, such as a file the
// user cannot read or a folder.
const sumFunction = `sum() {
if [ ! -e "$1" ] && [ ! -L "$1" ]; then echo none
elif [ -f "$1" ] && [ -r "$1" ]; then sha256sum < "$1" | cut -d ' ' -f 1
else echo ` + SumUnreadable + `; fi; }
`

// SumUnreadable is the probe's checksum for a key or redit that is there but
// cannot be read, or is not a file.
const SumUnreadable = "unreadable"

// A Probe is what a server told setup.
type Probe struct {
	System, Machine string
	UID             int
	Home            string
	RunUser         bool     // /run/user/UID exists
	ReditDir        string   // DirMissing, DirPrivate, DirOpen or DirLink
	Missing         []string // commands setup needs that the server lacks
	KeySum          string   // the installed key's SHA-256, "" for none, or SumUnreadable
	ReditSum        string   // the installed redit's SHA-256, "" for none, or SumUnreadable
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
	}
	if err != nil || !p.valid(values["runuser"]) {
		return Probe{}, ErrProbe
	}
	return p, nil
}

// valid says whether every value the probe read is one it could have given.
func (p Probe) valid(runuser string) bool {
	knownDir := p.ReditDir == DirMissing || p.ReditDir == DirPrivate || p.ReditDir == DirOpen ||
		p.ReditDir == DirLink
	sumsRead := p.KeySum != "?" && p.ReditSum != "?"
	known := p.System != "" && p.Machine != "" && (runuser == "yes" || runuser == "no")
	return p.UID >= 0 && path.IsAbs(p.Home) && known && knownDir && sumsRead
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
	if len(value) != 2*sha256.Size || strings.Trim(value, "0123456789abcdef") != "" {
		return "?"
	}
	return value
}

// Sum is the SHA-256 of content as sha256sum prints it.
func Sum(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

// SocketDir is the folder for the computer's socket on the server: the
// user's runtime folder when it exists, which systemd empties when the last
// session ends, and ~/.redit otherwise (decision 0008).
func SocketDir(p Probe) string {
	if p.RunUser {
		return "/run/user/" + strconv.Itoa(p.UID)
	}
	return path.Join(p.Home, serverReditDir)
}

// Install is what setup changes on the server, each part only when the user
// agreed: making ~/.redit and its keys folder private, and the key and redit,
// each nil when it stays. KeyWas and ReditWas are the checksums the probe
// found, "" for none, so a file that changed since is not replaced.
type Install struct {
	Name             string
	MakeDir          bool
	Key, Redit       []byte
	KeyWas, ReditWas string
}

// The install script's exit statuses for what changed since the probe, which
// setup reports in its own words.
const (
	ChangedSinceProbe = 3 // a file's checksum is not what the probe found
	NotFolder         = 4 // ~/.redit became a link
)

// InstallScript is the shell script that makes the agreed changes. It is
// read whole before it runs, so a connection cut in the middle runs nothing.
// It checks first that every file it will replace is as the probe saw it,
// and stops before changing anything if not. It writes each file under a new
// name and renames it, so a file is either as it was or fully replaced, and
// removes the new names on any failure or signal. It ends with the probe, so
// the checksums come back to be checked.
func InstallScript(in Install) (string, error) {
	probe, err := ProbeScript(in.Name)
	if err != nil {
		return "", err
	}
	key, program := ServerKey(in.Name), serverProgram
	var b strings.Builder
	installStart(&b, key, program)
	if in.Key != nil {
		b.WriteString("unchanged " + home(key) + " " + orNone(in.KeyWas) + "\n")
	}
	if in.Redit != nil {
		b.WriteString("unchanged " + home(program) + " " + orNone(in.ReditWas) + "\n")
	}
	if in.MakeDir || in.Key != nil {
		b.WriteString("(umask 077; mkdir -p " + home(serverKeysDir) + ")\n")
	}
	if in.MakeDir {
		b.WriteString("chmod 700 " + home(serverReditDir) + " " + home(serverKeysDir) + "\n")
	}
	if in.Key != nil {
		writeFile(&b, key, in.Key, "600")
	}
	if in.Redit != nil {
		b.WriteString("mkdir -p " + home(path.Dir(serverProgram)) + "\n")
		writeFile(&b, program, in.Redit, "755")
	}
	b.WriteString("trap - EXIT HUP INT TERM\n}\n")
	b.WriteString(probe)
	return b.String(), nil
}

// home quotes a path relative to the server's home folder for the shell.
func home(file string) string {
	return `"$HOME/` + file + `"`
}

// partial is the name a file is written under before it is renamed.
func partial(file string) string {
	return file + ".new"
}

func orNone(sum string) string {
	if sum == "" {
		return "none"
	}
	return sum
}

// installStart begins the install script: stop at the first failure, remove
// the new names on any failure or signal, check a file is as the probe saw
// it, and refuse a ~/.redit or keys folder that became a link.
func installStart(b *strings.Builder, key, program string) {
	b.WriteString("{\nset -eu\n")
	b.WriteString("trap 'rm -f " + home(partial(key)) + " " + home(partial(program)) + "' EXIT\n")
	b.WriteString("trap 'exit 1' HUP INT TERM\n")
	b.WriteString(sumFunction)
	b.WriteString(
		`unchanged() { if [ "$(sum "$1")" != "$2" ]; then echo "redit-local setup: $1 changed since setup ` +
			`looked at it" >&2; exit ` + strconv.Itoa(
			ChangedSinceProbe,
		) + "; fi; }\n",
	)
	b.WriteString(
		"if [ -L " + home(
			serverReditDir,
		) + " ] || [ -L " + home(
			serverKeysDir,
		) + ` ]; then echo "redit-local ` +
			`setup: ~/.redit or its keys folder is a link" >&2; exit ` + strconv.Itoa(
			NotFolder,
		) + "; fi\n",
	)
}

// installEnd ends each file's base64 text; base64 never holds an underscore.
const installEnd = "REDIT_END_OF_FILE"

// writeFile adds the steps that write content under a new name with mode and
// rename it over file, a path relative to home.
func writeFile(b *strings.Builder, file string, content []byte, mode string) {
	b.WriteString("(umask 077; base64 -d > " + home(partial(file)) + ") <<'" + installEnd + "'\n")
	text := base64.StdEncoding.EncodeToString(content)
	for len(text) > 76 {
		b.WriteString(text[:76] + "\n")
		text = text[76:]
	}
	b.WriteString(text + "\n" + installEnd + "\n")
	b.WriteString(
		"chmod " + mode + " " + home(
			partial(file),
		) + "\nmv -f " + home(
			partial(file),
		) + " " + home(
			file,
		) + "\n",
	)
}
