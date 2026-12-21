package core

import (
	"errors"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// maxComputerName keeps the computer's name, and so the socket's path, short:
// a Unix socket's path is limited to about 100 bytes.
const maxComputerName = 32

// ComputerName makes the computer's name for its socket and key from its host
// name (decision 0008): the first label, in lower case, with anything but
// letters and digits made a hyphen, so DESKTOP-AB12 is desktop-ab12 and
// Bobs-MacBook.local is bobs-macbook; an IP address keeps all its numbers. A
// name with nothing left is "computer".
func ComputerName(hostname string) string {
	label, _, _ := strings.Cut(strings.ToLower(hostname), ".")
	if strings.Trim(hostname, "0123456789.") == "" {
		label = hostname // an IP address keeps all its numbers: 10.0.0.5 is 10-0-0-5
	}
	var b strings.Builder
	for _, r := range label {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "-"):
			b.WriteByte('-')
		}
	}
	name := strings.TrimRight(b.String(), "-")
	if len(name) > maxComputerName {
		name = strings.TrimRight(name[:maxComputerName], "-")
	}
	if name == "" {
		return "computer"
	}
	return name
}

// ErrBadHost is a host name setup cannot write into an SSH config's Host
// line so that ssh HOST matches it: empty, starting with a dash, with spaces,
// quotes, a backslash or control characters, with user@, brackets or an
// ssh:// address, which ssh takes apart before matching, or with the pattern
// characters * ? ! , that would match other hosts.
var ErrBadHost = errors.New("is not a single host name")

// CheckHost checks a host name as the user typed it after setup. Host lines
// match with the case kept, so the user must type it the same way later.
func CheckHost(host string) error {
	if host == "" || strings.HasPrefix(host, "-") ||
		strings.ContainsAny(host, " \t\"'\\*?!,#=@[]/") ||
		strings.ContainsFunc(host, func(r rune) bool { return r < 0x20 || r == 0x7f }) ||
		!utf8.ValidString(host) {
		return ErrBadHost
	}
	return nil
}

// maxSocketPath is the longest socket path setup writes, as written, with
// each % doubled: the client refuses the whole config over a path as long as
// its own system's socket limit, 108 bytes on Linux and Windows and 104 on
// macOS, and a Linux server only logs a warning for one over 107
// (docs/research/ssh-socket-forwarding.md, Update 2026-12-19).
const maxSocketPath = 103

// ErrBadSocketPath is a socket path an SSH config line cannot hold: ssh
// refuses the whole config, for every host, over a quote, a backslash, a
// colon, a # or a $ in it (docs/research/ssh-socket-forwarding.md, Update
// 2026-12-19), or it is not an absolute path of plain characters.
var ErrBadSocketPath = errors.New("cannot be written into an SSH config")

// ErrLongSocketPath is a socket path longer than every system allows.
var ErrLongSocketPath = errors.New("is longer than the 103 bytes every system allows for a socket")

// ForwardLine is the RemoteForward line that makes the server's socket in dir
// reach the helper on 127.0.0.1, not localhost, which can mean ::1 first,
// where the helper does not listen. The name must come from ComputerName.
// The folder comes from the server, so anything that would break the user's
// SSH config is refused: a % is written as %%, which ssh reads as one, and a
// path with a space is quoted.
func ForwardLine(dir, name string, port int) (string, error) {
	socket := path.Join(dir, SocketFile(name))
	written := strings.ReplaceAll(socket, "%", "%%")
	switch {
	case !path.IsAbs(dir) || !utf8.ValidString(socket) || strings.ContainsAny(socket, "\"'\\:#$") ||
		strings.ContainsFunc(socket, func(r rune) bool { return r < 0x20 || r == 0x7f }):
		return "", ErrBadSocketPath
	case len(written) > maxSocketPath:
		return "", ErrLongSocketPath
	}
	if strings.Contains(written, " ") {
		written = `"` + written + `"`
	}
	return "RemoteForward " + written + " 127.0.0.1:" + strconv.Itoa(port), nil
}

// The lines that mark the block setup writes for a host, so it can find and
// replace its own block and never touch the user's lines.
const (
	blockBegin = "# redit-local setup: begin "
	blockNote  = "# Lines between these markers are replaced when redit-local setup runs again."
	blockEnd   = "# redit-local setup: end "
)

// ErrBrokenBlock is a block of redit's in an SSH config that lacks its end,
// or appears twice, which setup will not guess about.
var ErrBrokenBlock = errors.New(
	"has redit-local setup's begin and end lines missing one, out of order, or twice",
)

// ErrConfigEncoding is an SSH config that is not plain text setup can add to:
// it holds NUL bytes, as a UTF-16 file does, starts with a byte order mark,
// which OpenSSH on Linux and Git for Windows refuse, or ends lines with a lone
// carriage return.
var ErrConfigEncoding = errors.New("is not saved as plain UTF-8 text without a byte order mark")

// SSHTag is the tag redit-local ssh gives its connections (ssh -P), so that
// setup's lines, written with HostHeader's Match form, make no forward of
// their own for them (RD-4.5).
const SSHTag = "redit-local-ssh"

// sshVersions read the version from what ssh -V prints, such as
// "OpenSSH_10.3p1, OpenSSL ..." or "OpenSSH_for_Windows_9.5p2, LibreSSL ...".
var sshVersions = regexp.MustCompile(`OpenSSH_(?:for_Windows_)?(\d+)\.(\d+)`)

// TagsWork says whether the ssh that printed version, as ssh -V prints it,
// knows Match tagged and ssh -P, which OpenSSH 9.4 added; an older ssh
// refuses a config that uses them, for every host.
func TagsWork(version string) bool {
	m := sshVersions.FindStringSubmatch(version)
	if m == nil {
		return false
	}
	major, errMajor := strconv.Atoi(m[1])
	minor, errMinor := strconv.Atoi(m[2])
	return errMajor == nil && errMinor == nil && (major > 9 || major == 9 && minor >= 4)
}

// HostHeader is the line that starts setup's lines for host: Host HOST, or,
// when tagged, a Match line that applies to host unless the connection
// carries SSHTag, so redit-local ssh makes only its own forward while plain
// ssh is unchanged. The originalhost criterion matches the name as typed,
// as Host does, but in any letter case, where Host keeps the case (checked
// with OpenSSH 10.3p1 and 9.5p2).
func HostHeader(host string, tagged bool) string {
	if tagged {
		return matchHeader + host + " !tagged " + SSHTag
	}
	return "Host " + host
}

// SetHostBlock gives the SSH config with redit's block for host holding
// lines, under HostHeader: the block replaced where it is, or added at the
// end, after a blank line. Everything between the block's markers is setup's
// and is replaced, lines a user added there included, as a comment in the
// block says. Every line outside it stays as it was, and the config's line
// endings are kept. It reports no change when the block was already there as
// it should be.
func SetHostBlock(
	config, host string,
	lines []string,
	tagged bool,
) (result string, changed bool, err error) {
	if hostErr := CheckHost(host); hostErr != nil {
		return config, false, hostErr
	}
	body := []string{HostHeader(host, tagged)}
	for _, line := range lines {
		body = append(body, "    "+line)
	}
	return setBlock(config, host, body)
}

// setBlock gives the text with setup's block named name holding the body
// lines, replaced where it is or added at the end after a blank line, as
// SetHostBlock describes. Text that is not plain UTF-8 setup can add to is
// refused with ErrConfigEncoding.
func setBlock(text, name string, body []string) (result string, changed bool, err error) {
	if strings.ContainsRune(text, 0) || strings.HasPrefix(text, "\uFEFF") ||
		strings.Count(text, "\r") != strings.Count(text, "\r\n") {
		return text, false, ErrConfigEncoding
	}
	eol := "\n"
	if strings.Contains(text, "\r\n") {
		eol = "\r\n"
	}
	block := append(append([]string{blockBegin + name, blockNote}, body...), blockEnd+name)
	wanted := strings.Join(block, eol) + eol
	start, end, err := findBlock(text, name)
	switch {
	case err != nil:
		return text, false, err
	case start < 0:
		prefix := text
		if prefix != "" && !strings.HasSuffix(prefix, "\n") {
			prefix += eol
		}
		if prefix != "" {
			prefix += eol
		}
		return prefix + wanted, true, nil
	case text[start:end] == wanted:
		return text, false, nil
	default:
		return text[:start] + wanted + text[end:], true, nil
	}
}

// matchHeader starts the Match form of HostHeader.
const matchHeader = "Match originalhost "

// HasTaggedBlock says whether the config holds setup's block for host in the
// Match form, which an ssh older than 9.4 refuses, with the whole config.
func HasTaggedBlock(config, host string) bool {
	start, end, err := findBlock(config, host)
	if err != nil || start < 0 {
		return false
	}
	for line := range strings.Lines(config[start:end]) {
		if strings.HasPrefix(strings.TrimSpace(line), matchHeader) {
			return true
		}
	}
	return false
}

// HasHostBlock says whether the config already holds setup's block for host.
func HasHostBlock(config, host string) bool {
	start, _, err := findBlock(config, host)
	return err == nil && start >= 0
}

// findBlock finds setup's block named name: from the start of its first line
// to the end of its last, line ending included, or -1 when there is none.
func findBlock(config, name string) (start, end int, err error) {
	begin, finish := blockBegin+name, blockEnd+name
	start, end = -1, -1
	offset := 0
	for line := range strings.Lines(config) {
		trimmed := strings.TrimSpace(line) // an editor may have indented it
		switch {
		case trimmed == begin && start >= 0:
			return 0, 0, ErrBrokenBlock
		case trimmed == begin:
			start = offset
		case trimmed == finish && (start < 0 || end >= 0):
			return 0, 0, ErrBrokenBlock
		case trimmed == finish:
			end = offset + len(line)
		}
		offset += len(line)
	}
	if start >= 0 && end < 0 {
		return 0, 0, ErrBrokenBlock
	}
	return start, end, nil
}

// SetupHosts lists the hosts the SSH config has a block of setup's for, in
// the order of their begin lines.
func SetupHosts(config string) []string {
	var hosts []string
	for line := range strings.Lines(config) {
		host, ok := strings.CutPrefix(strings.TrimSpace(line), blockBegin)
		if ok && host != "" && !slices.Contains(hosts, host) {
			hosts = append(hosts, host)
		}
	}
	return hosts
}

// A Forward is a RemoteForward ssh would make: the socket on the server and
// the port on this computer it leads to.
type Forward struct {
	Socket string
	Port   int
}

// Forwards reads the remoteforward lines of what ssh -G prints, such as
// "remoteforward /run/user/1000/redit-pc.sock [127.0.0.1]:23348", keeping
// those to 127.0.0.1 or localhost.
func Forwards(resolved string) []Forward {
	var found []Forward
	for line := range strings.Lines(resolved) {
		fields := strings.Fields(line)
		if len(fields) != 3 || fields[0] != "remoteforward" {
			continue
		}
		host, port, ok := strings.Cut(fields[2], "]:")
		if !ok {
			host, port, _ = strings.Cut(fields[2], ":")
		}
		number, err := strconv.Atoi(port)
		host = strings.TrimPrefix(host, "[")
		if err == nil && (host == "127.0.0.1" || host == "localhost") {
			found = append(found, Forward{Socket: fields[1], Port: number})
		}
	}
	return found
}
