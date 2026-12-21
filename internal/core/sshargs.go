package core

import (
	"errors"
	"path"
	"strconv"
	"strings"
)

// sshValueOptions are ssh's options that take a value, from the getopt list
// of OpenSSH's ssh.c: b c e i l m o p B D E F I J L O P Q R S W w.
const sshValueOptions = "bceilmopBDEFIJLOPQRSWw"

// sshOnlyOptions are ssh's options that make it do something other than
// connect, which redit-local ssh does not pass on: -G, -O, -Q and -V.
const sshOnlyOptions = "GOQV"

// ErrNoSSHHost is redit-local ssh's arguments without a host.
var ErrNoSSHHost = errors.New("no host")

// ErrOwnTag is redit-local ssh's arguments with -P, the tag redit-local ssh
// sets itself.
var ErrOwnTag = errors.New("-P is redit-local ssh's own")

// ErrNotConnecting is redit-local ssh's arguments with an option that makes
// ssh do something other than connect.
var ErrNotConnecting = errors.New("an option of ssh's that does not connect")

// SSHArgs are redit-local ssh's arguments, read as ssh reads its own: the
// options, the host, and the command after it.
type SSHArgs struct {
	Options []string
	Host    string
	Command []string
}

// SplitSSHArgs reads redit-local ssh's arguments as OpenSSH's ssh does:
// options, which may be grouped (-tt, -vp 22) and take their value in the
// same word or the next, until -- or the first word that is not one, which is
// the host; then, unless -- came before the host, options again, so ssh HOST
// -p 2222 works as ssh takes it, until -- or the first word that is not one;
// the rest is the command (checked with OpenSSH 10.3p1 and 9.5p2). An option
// -P, which would replace the tag redit-local ssh gives the connection, and
// options that do not connect are refused.
func SplitSSHArgs(args []string) (SSHArgs, error) {
	var a SSHArgs
	rest, terminated, err := a.options(args)
	if err != nil {
		return SSHArgs{}, err
	}
	if len(rest) == 0 {
		return SSHArgs{}, ErrNoSSHHost
	}
	a.Host, rest = rest[0], rest[1:]
	if !terminated {
		if rest, _, err = a.options(rest); err != nil {
			return SSHArgs{}, err
		}
	}
	a.Command = rest
	return a, nil
}

// options reads option words from args into a, and gives the words after
// them, without a -- that ended them, and whether one did.
func (a *SSHArgs) options(args []string) (rest []string, terminated bool, err error) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--":
			return args[i+1:], true, nil
		case !strings.HasPrefix(arg, "-") || arg == "-":
			return args[i:], false, nil
		}
		takesNext, err := optionWord(arg)
		if err != nil {
			return nil, false, err
		}
		a.Options = append(a.Options, arg)
		if takesNext && i+1 < len(args) {
			i++
			a.Options = append(a.Options, args[i])
		}
	}
	return nil, false, nil
}

// optionWord reads one word of grouped options, such as -vp, and says
// whether its last option takes the next word as its value.
func optionWord(word string) (takesNext bool, err error) {
	for j := 1; j < len(word); j++ {
		c := word[j]
		switch {
		case c == 'P':
			return false, ErrOwnTag
		case strings.IndexByte(sshOnlyOptions, c) >= 0:
			return false, ErrNotConnecting
		case strings.IndexByte(sshValueOptions, c) >= 0:
			return j == len(word)-1, nil // the rest of the word is the value, or the next word is
		}
	}
	return false, nil
}

// ConnectionForward is the value of ssh -R for one connection's socket, in
// the folder of setup's socket, to the helper's port: it must fit the 103
// bytes setup keeps every socket path within, and the folder already passed
// setup's checks.
func ConnectionForward(dir, name, id string, port int) (string, error) {
	socket := path.Join(dir, ConnectionSocketFile(name, id))
	if len(socket) > maxSocketPath {
		return "", ErrLongSocketPath
	}
	return socket + ":127.0.0.1:" + strconv.Itoa(port), nil
}
