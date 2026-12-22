package core

import (
	"strconv"
	"strings"
)

// UnlinkDropIn is the file setup adds to the server's sshd configuration, as
// root, so that sshd replaces a socket file an earlier connection left
// instead of refusing the next connection's forward, for one user only
// (RD-4.6). Every supported distribution's sshd_config includes this folder.
const UnlinkDropIn = "/etc/ssh/sshd_config.d/90-redit.conf"

// UnlinkDropInText is the drop-in for user. An included file's Match block
// ends with the file, so it reaches no other setting.
func UnlinkDropInText(user string) string {
	return "# Added by redit-local setup: replace a socket file an earlier connection left, for " + user + ".\n" +
		"Match User " + user + "\n" +
		"    StreamLocalBindUnlink yes\n"
}

// The words the root script prints on a line of its own after unlinkMark,
// which setup reads among sudo's own lines.
const (
	unlinkMark       = "redit-unlink: "
	UnlinkAlready    = "already"    // sshd already replaces the user's sockets; nothing changed
	UnlinkOverridden = "overridden" // another setting wins over the drop-in, or a file is in its place
	UnlinkNoSystemd  = "nosystemd"  // no systemd to reload sshd and undo it by itself
	UnlinkInvalid    = "invalid"    // sshd -t refused the configuration; the drop-in was removed
	UnlinkFailed     = "failed"     // writing, the timer or the reload failed; the drop-in was removed
	UnlinkReloaded   = "reloaded"   // sshd was reloaded; followed by the nonce, awaiting a new login
	UnlinkDone       = "done"       // a new login worked; kept
	UnlinkUndone     = "undone"     // no new login proved it in time; removed again
)

// An UnlinkStep is what the root script needs: the user, a nonce of
// hexadecimal digits that only a new login after the reload writes, where that login writes it, and how
// long to wait for it. DropIn, Sshd and Systemd are the drop-in's path,
// sshd's and systemd's runtime folder, which tests replace.
type UnlinkStep struct {
	User, Nonce, OKFile string
	Wait                int // seconds
	DropIn, Sshd        string
	Systemd             string
}

// unlinkScript is the root script; UnlinkScript fills in each @NAME@. Its
// function on says whether sshd replaces the user's sockets now. The drop-in is
// written only where nothing is, and removed whenever a step after writing
// it fails. The timer removes it and reloads sshd unless stopped; the script
// stops it once the new login has written the nonce, and otherwise removes
// the drop-in itself. It never removes a file of the user's.
const unlinkScript = `u=@USER@; f=@DROPIN@; ok=@OK@; sshd=@SSHD@; timer=@TIMER@
on() { "$sshd" -T -C "user=$u,host=redit,addr=127.0.0.1" 2>/dev/null | grep -qix 'streamlocalbindunlink yes'; }
say() { echo "@MARK@$1"; }
if on; then say @ALREADY@; exit 0; fi
if [ -e "$f" ] || [ -L "$f" ]; then say @OVERRIDDEN@; exit 3; fi
if [ ! -d @SYSTEMD@ ] || ! command -v systemctl >/dev/null || ! command -v systemd-run >/dev/null; then say @NOSYSTEMD@; exit 5; fi
umask 022
if ! printf '%s' @TEXT@ > "$f"; then rm -f "$f"; say @FAILED@; exit 4; fi
if ! "$sshd" -t; then rm -f "$f"; say @INVALID@; exit 4; fi
if ! on; then rm -f "$f"; say @OVERRIDDEN@; exit 3; fi
if systemctl cat ssh.service >/dev/null 2>&1; then unit=ssh; else unit=sshd; fi
if ! systemd-run --quiet --on-active=@UNDO@ --unit="$timer" /bin/sh -c "rm -f '$f'; systemctl try-reload-or-restart $unit"; then rm -f "$f"; say @FAILED@; exit 4; fi
if ! systemctl try-reload-or-restart "$unit"; then rm -f "$f"; systemctl stop "$timer.timer"; systemctl try-reload-or-restart "$unit"; say @FAILED@; exit 4; fi
say "@RELOADED@ @NONCE@"
i=0
while [ $i -lt @WAIT@ ]; do
  if [ "$(cat "$ok" 2>/dev/null)" = @NONCE@ ]; then systemctl stop "$timer.timer"; say @DONE@; exit 0; fi
  sleep 1; i=$((i+1))
done
rm -f "$f"; systemctl try-reload-or-restart "$unit"; systemctl stop "$timer.timer"; say @UNDONE@; exit 6
`

// UnlinkScript is the shell script setup runs as root through sudo to add
// the drop-in safely; a change that stopped new logins undoes itself.
func UnlinkScript(u UnlinkStep) string {
	return strings.NewReplacer(
		"@USER@",
		ShellQuote(u.User),
		"@DROPIN@",
		ShellQuote(u.DropIn),
		"@OK@",
		ShellQuote(u.OKFile),
		"@SSHD@",
		ShellQuote(u.Sshd),
		"@SYSTEMD@",
		ShellQuote(u.Systemd),
		"@TIMER@",
		"redit-unlink-"+u.Nonce,
		"@TEXT@",
		ShellQuote(UnlinkDropInText(u.User)),
		"@NONCE@",
		u.Nonce,
		"@WAIT@",
		strconv.Itoa(u.Wait),
		"@UNDO@",
		strconv.Itoa(u.Wait+60),
		"@MARK@",
		unlinkMark,
		"@ALREADY@",
		UnlinkAlready,
		"@OVERRIDDEN@",
		UnlinkOverridden,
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
	).Replace(unlinkScript)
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
