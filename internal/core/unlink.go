package core

import (
	"encoding/base64"
	"errors"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// UnlinkDropIn is the file setup adds to the server's sshd configuration, as
// root, so that sshd replaces a socket file an earlier connection left
// instead of refusing the next connection's forward, for user only (RD-4.6):
// each user's has the user's name, so that on a server several people use,
// each has one (RD-4.7). Every supported distribution's sshd_config includes
// this folder. The one file setup used for everyone before, 90-redit.conf,
// still counts for the user its Match line names.
func UnlinkDropIn(user string) string {
	return unlinkDropInDir + "/90-redit-" + user + ".conf"
}

// unlinkDropInDir is the folder sshd_config includes its drop-ins from.
const unlinkDropInDir = "/etc/ssh/sshd_config.d"

// UnlinkLines are the drop-in's settings for user: a Match block that Match
// all closes, so that no setting after it can ever apply to the user alone,
// whatever sshd's version does with included files.
func UnlinkLines(user string) []string {
	return []string{"Match User " + user, "    StreamLocalBindUnlink yes", "Match all"}
}

// UnlinkDropInText is the drop-in for user.
func UnlinkDropInText(user string) string {
	return "# Added by redit-local setup: replace a socket file an earlier connection left, for " + user + ".\n" +
		strings.Join(
			UnlinkLines(user),
			"\n",
		) + "\n"
}

// unlinkUser is a user name sshd reads as itself in a Match line and in
// sshd -T -C, with no pattern character (the star, question mark or
// exclamation mark) and no comma.
var unlinkUser = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]{0,31}$`)

// UnlinkUserOK says whether setup may put user in a root configuration file.
func UnlinkUserOK(user string) bool { return unlinkUser.MatchString(user) }

// unlinkNonce is the nonce's form, which the script uses without quotes.
var unlinkNonce = regexp.MustCompile(`^[0-9a-f]{16}$`)

// ErrUnlinkStep is a step with a user name or nonce the script must not use.
var ErrUnlinkStep = errors.New("a user name or nonce setup cannot use as root")

// What the probe says of setup's drop-in: there, not there, or not known,
// when the user may not look in its folder, as on Fedora and RHEL.
const (
	UnlinkYes     = "yes"
	UnlinkNo      = "no"
	UnlinkUnknown = "unknown"
)

// unlinkProbe is the probe's part on StreamLocalBindUnlink: the user's name,
// whether the user's drop-in is there, or the earlier one or sshd's main
// file, where the by-hand lines go on FreeBSD, with the user's Match line,
// read as plain text, which is all a user can learn without
// root, and not known for a user ID without a name; and whether the server
// has sudo to add it.
var unlinkProbe = unlinkProbeIn(unlinkDropInDir, "/etc/ssh/sshd_config")

// unlinkProbeIn is unlinkProbe for the drop-ins in dir and the main file
// main, which tests replace.
func unlinkProbeIn(dir, main string) string {
	d := ShellQuote(dir)
	return `u=$(id -un 2>/dev/null); printf 'user=%s\n' "$u"
if [ -z "$u" ]; then echo unlink=` + UnlinkUnknown + `
elif [ -e ` + d + `/"90-redit-$u.conf" ]; then echo unlink=` + UnlinkYes + `
elif grep -qxF "Match User $u" ` + d + `/90-redit.conf ` + ShellQuote(main) + ` 2>/dev/null; then echo unlink=` + UnlinkYes + `
elif [ ! -x ` + d + ` ]; then echo unlink=` + UnlinkUnknown + `
else echo unlink=` + UnlinkNo + `; fi
if command -v sudo >/dev/null 2>&1; then echo sudo=yes; else echo sudo=no; fi
`
}

// The words the root script prints on a line of its own after unlinkMark,
// which setup reads among sudo's own lines.
const (
	unlinkMark       = "redit-unlink: "
	UnlinkAlready    = "already"    // sshd already replaces the user's sockets; nothing changed
	UnlinkOverridden = "overridden" // a file is in the drop-in's place, or another setting wins; nothing kept
	UnlinkNoDir      = "nodir"      // sshd does not read the drop-in folder; nothing changed
	UnlinkNoSystemd  = "nosystemd"  // no systemd running sshd, or no sshd or runuser where setup looks
	UnlinkInvalid    = "invalid"    // sshd -t refused the configuration; the drop-in was removed
	UnlinkFailed     = "failed"     // a step failed or was stopped; what was done was undone
	UnlinkReloaded   = "reloaded"   // sshd was reloaded; followed by the nonce, awaiting a new login
	UnlinkDone       = "done"       // a new login worked; kept
	UnlinkUndone     = "undone"     // no new login proved it in time; removed again
)

// An UnlinkStep is what the root script needs: the user, a nonce of 16
// hexadecimal digits that only a new login after the reload writes, the file
// in the user's home that login writes, and how long to wait for it; the
// server's paths, which UnlinkStepFor fills in and tests replace.
type UnlinkStep struct {
	User, Nonce, OKFile string
	Wait                int // seconds
	DropIn, MainConfig  string
	Sshd, Systemd, Path string
}

// UnlinkStepFor is the step for a real server.
func UnlinkStepFor(user, nonce, okFile string, wait int) UnlinkStep {
	return UnlinkStep{
		User: user, Nonce: nonce, OKFile: okFile, Wait: wait,
		DropIn: UnlinkDropIn(user), MainConfig: "/etc/ssh/sshd_config", Sshd: "/usr/sbin/sshd",
		Systemd: "/run/systemd/system", Path: "/usr/sbin:/usr/bin:/sbin:/bin",
	}
}

// unlinkScript is the root script; UnlinkScript fills in each @NAME@. It
// arms the timer that undoes the change, only while the drop-in holds this
// run's own line (unlinkOwn), before it writes anything; the timer's command
// must hold no $ once the script's own double quotes have expanded it, since
// systemd-run expands $ in its arguments itself; and its
// trap undoes what was done when the connection drops or the user stops it.
// The drop-in is created only where nothing is, and kept only when sshd -t
// passes, sshd -T says yes for the user and the same as before for another
// user, the reload works, and a new login then writes the nonce, which the
// script reads and then removes as the user, never as root. Echo is off while it waits, so a
// key pressed then cannot join a marked line, and each marked line starts on
// a line of its own.
const unlinkScript = `PATH=@PATH@
u=@USER@; f=@DROPIN@; d=@DIR@; ok=@OK@; sshd=@SSHD@; timer=@TIMER@; wrote=; reloaded=; unit=
say() { printf '\n%s%s\n' '@MARK@' "$1"; }
on() { "$sshd" -T -C "user=$u,host=redit,addr=127.0.0.1" 2>/dev/null | grep -qix 'streamlocalbindunlink yes'; }
others() { "$sshd" -T -C "user=redit-other-user,host=redit,addr=127.0.0.1" 2>/dev/null; }
reload() { systemctl try-reload-or-restart "$unit"; }
gone() { runuser -u "$u" -- rm -f "$ok" 2>/dev/null; }
undo() { if [ -n "$wrote" ]; then rm -f "$f"; fi; if [ -n "$reloaded" ]; then reload; fi; systemctl stop "$timer.timer" 2>/dev/null; stty echo 2>/dev/null; gone; }
trap 'undo; say @FAILED@; exit 4' HUP INT TERM
if [ ! -x "$sshd" ] || [ ! -d @SYSTEMD@ ] || ! command -v systemctl >/dev/null || ! command -v systemd-run >/dev/null || ! command -v runuser >/dev/null; then say @NOSYSTEMD@; exit 5; fi
if on; then say @ALREADY@; exit 0; fi
if [ -e "$f" ] || [ -L "$f" ]; then say @OVERRIDDEN@; exit 3; fi
if [ ! -d "$d" ] || ! grep -qi '^[[:space:]]*Include[[:space:]].*sshd_config\.d' @MAIN@; then say @NODIR@; exit 3; fi
if systemctl is-active --quiet ssh.service; then unit=ssh; elif systemctl is-active --quiet sshd.service; then unit=sshd; else say @NOSYSTEMD@; exit 5; fi
before=$(others)
if ! systemd-run --quiet --on-active=@UNDO@ --unit="$timer" /bin/sh -c "if grep -qxF '@OWN@' '$f'; then rm -f '$f'; systemctl try-reload-or-restart $unit; fi"; then say @FAILED@; exit 4; fi
umask 022
if ! (set -C; : > "$f"); then undo; say @FAILED@; exit 4; fi
wrote=1
if ! printf '%s\n%s' '@OWN@' @TEXT@ > "$f"; then undo; say @FAILED@; exit 4; fi
if ! "$sshd" -t; then undo; say @INVALID@; exit 4; fi
if ! on || [ "$(others)" != "$before" ]; then undo; say @OVERRIDDEN@; exit 3; fi
reloaded=1
if ! reload; then undo; say @FAILED@; exit 4; fi
stty -echo 2>/dev/null
say "@RELOADED@ @NONCE@"
i=0
while [ $i -lt @WAIT@ ]; do
  if [ "$(runuser -u "$u" -- head -c 64 "$ok" 2>/dev/null)" = @NONCE@ ]; then
    if ! systemctl stop "$timer.timer"; then undo; say @FAILED@; exit 4; fi
    trap - HUP INT TERM; stty echo 2>/dev/null; gone; say @DONE@; exit 0
  fi
  sleep 1; i=$((i+1))
done
undo; say @UNDONE@; exit 6
`

// unlinkOwn is the comment line the root script writes first into the
// drop-in, naming its run, so the timer that undoes the change removes the
// drop-in only while it is this run's, not one a later run or an
// administrator wrote meanwhile (RD-65.8).
func unlinkOwn(nonce string) string {
	return "# Added by redit-local setup, run " + nonce
}

// UnlinkScript is the shell script setup runs as root through sudo to add
// the drop-in safely; a change that stopped new logins undoes itself. It
// refuses a user name or nonce it could not use safely.
func UnlinkScript(u UnlinkStep) (string, error) {
	if !UnlinkUserOK(u.User) || !unlinkNonce.MatchString(u.Nonce) {
		return "", ErrUnlinkStep
	}
	return strings.NewReplacer(unlinkValues(u)...).Replace(unlinkScript), nil
}

// unlinkWords fill the placeholders of the words the script says.
var unlinkWords = []string{
	"@MARK@",
	unlinkMark,
	"@ALREADY@",
	UnlinkAlready,
	"@OVERRIDDEN@",
	UnlinkOverridden,
	"@NODIR@",
	UnlinkNoDir,
	"@NOSYSTEMD@",
	UnlinkNoSystemd,
	"@FAILED@",
	UnlinkFailed,
	"@INVALID@",
	UnlinkInvalid,
	"@RELOADED@",
	UnlinkReloaded,
	"@DONE@",
	UnlinkDone,
	"@UNDONE@",
	UnlinkUndone,
}

// unlinkValues are the step's placeholders and what fills each, quoted for
// the shell where it is a value, then the words'.
func unlinkValues(u UnlinkStep) []string {
	return append([]string{
		"@PATH@",
		ShellQuote(u.Path),
		"@USER@",
		ShellQuote(u.User),
		"@DROPIN@",
		ShellQuote(u.DropIn),
		"@DIR@",
		ShellQuote(path.Dir(u.DropIn)),
		"@OK@",
		ShellQuote(u.OKFile),
		"@SSHD@",
		ShellQuote(u.Sshd),
		"@SYSTEMD@",
		ShellQuote(u.Systemd),
		"@MAIN@",
		ShellQuote(u.MainConfig),
		"@TIMER@",
		"redit-unlink-" + u.Nonce,
		"@TEXT@",
		ShellQuote(UnlinkDropInText(u.User)),
		"@NONCE@",
		u.Nonce,
		"@OWN@",
		unlinkOwn(u.Nonce),
		"@WAIT@",
		strconv.Itoa(u.Wait),
		"@UNDO@",
		strconv.Itoa(u.Wait + 120),
	}, unlinkWords...)
}

// UnlinkCommand is the command line that runs script as root with sudo,
// through the user's login shell, whatever it is: the script travels as one
// word of base64, which even csh takes in single quotes, and sh decodes it.
func UnlinkCommand(script string) string {
	encoded := base64.StdEncoding.EncodeToString([]byte(script))
	return `sudo sh -c 'eval "$(echo ` + encoded + ` | base64 -d)"'`
}

// UnlinkMarked says whether the start of a line may still be one the root
// script marks: a beginning of the mark, or the mark and more.
func UnlinkMarked(start []byte) bool {
	if len(start) < len(unlinkMark) {
		return strings.HasPrefix(unlinkMark, string(start))
	}
	return strings.HasPrefix(string(start), unlinkMark)
}

// UnlinkWord reads one line the root script printed, among sudo's and the
// terminal's own: the word after the mark, and the rest, such as the nonce,
// or "" when the line is not the script's.
func UnlinkWord(line string) (word, rest string) {
	_, after, found := strings.Cut(strings.TrimRight(line, "\r\n"), unlinkMark)
	if !found {
		return "", ""
	}
	word, rest, _ = strings.Cut(after, " ")
	return word, rest
}
