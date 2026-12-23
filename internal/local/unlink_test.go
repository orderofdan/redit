package local

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// What the server prints reaches the terminal as it comes, a prompt without a
// line break at once, while the lines the root script marks go to the step
// instead, even when they arrive in pieces; a start of the mark held at the
// end is passed on.
func TestMarkedLines(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	var marked []string
	m := &markedLines{out: &out, line: func(line string) { marked = append(marked, line) }}
	for _, piece := range []string{
		"[sudo] password for bob: ", "\r\n", "\r\n", "re\r\n", "redit-un", "link: reloaded ab12\r\n", "red alert\r\n",
		"redit-unlink: done\r\n", "r",
	} {
		if _, err := m.Write([]byte(piece)); err != nil {
			t.Fatal(err)
		}
		if piece == "[sudo] password for bob: " && out.String() != piece {
			t.Errorf("the prompt was held: %q", out.String())
		}
	}
	m.flush()
	if want := "[sudo] password for bob: \r\nre\r\nred alert\r\nr"; out.String() != want { // empty lines dropped
		t.Errorf("passed %q, want %q", out.String(), want)
	}
	if want := []string{
		"redit-unlink: reloaded ab12\r\n",
		"redit-unlink: done\r\n",
	}; strings.Join(
		marked,
		"|",
	) !=
		strings.Join(
			want,
			"|",
		) {
		t.Errorf("marked %q, want %q", marked, want)
	}
}

// rootScripted is a server that also runs scripts as root: it prints sudo's
// prompt, then the script's words given, with the nonce after reloaded alone, and
// ends with exit as ssh's status, 0 for none; it records the root script and
// the script of each new login, which fails when proveFails.
type rootScripted struct {
	scripted
	said       []string
	exit       int
	proveFails bool
	rootScript string // the script it ran as root, "" for none
	proved     []string
}

var nonceInScript = regexp.MustCompile(`reloaded ([0-9a-f]{16})`)

func (r *rootScripted) RunAsRoot(script string, out io.Writer, line func(string)) error {
	r.rootScript = script
	m := &markedLines{out: out, line: line}
	_, _ = m.Write([]byte("[sudo] password for bob: \r\n"))
	for _, word := range r.said {
		if word == core.UnlinkReloaded {
			word += " " + nonceInScript.FindStringSubmatch(script)[1]
		}
		_, _ = m.Write([]byte("\r\nredit-unlink: " + word + "\r\n"))
	}
	if r.exit != 0 {
		return &SSHError{Host: "web1", ExitCode: r.exit, Err: errors.New("exit status")}
	}
	return nil
}

func (r *rootScripted) Prove(_ context.Context, script string) error {
	r.proved = append(r.proved, script)
	if r.proveFails {
		return errors.New("Permission denied (publickey)")
	}
	return nil
}

// unlinkSetup is a setup of a server that is already set up, where the probe
// says the user, unlink and sudo given, answering answers.
func unlinkSetup(t *testing.T, answers string, probe [3]string, server *rootScripted) aSetup {
	t.Helper()
	s := newSetup(t, answers, &server.scripted)
	s.Server = server
	key := s.keyText(t)
	answer := probeAnswer(core.Sum(key), core.Sum(testProgram), core.DirPrivate)
	for i, name := range []string{"user=", "unlink=", "sudo="} {
		answer = regexp.MustCompile("(?m)^"+name+".*").ReplaceAllString(answer, name+probe[i])
	}
	server.answers = []string{answer, ""}
	config, _, _ := core.SetHostBlock("", "web1", []string{forward}, false)
	s.config(t, config)
	return s
}

// After its own changes, setup offers to let sshd replace a leftover socket.
// A yes runs the root script; once it says it reloaded sshd, setup says it is
// checking and proves a new login with a connection of its own, writing the
// nonce, and removes that file at the end; the line after says how it went,
// from the script's last word, or from how ssh ended when the script said
// none. A no runs nothing; without sudo, or for a user name setup will not
// write, it says so; with the drop-in there it offers nothing.
func TestSetupUnlink(t *testing.T) {
	t.Parallel()
	unchanged := output.SetupUnchanged("web1") + "\n"
	asked := unchanged + output.UnlinkQuestion("web1", "bob") + "\n" + output.Ask() + "\n" +
		"[sudo] password for bob: \r\n"
	checking := output.UnlinkChecking("web1", unlinkWait) + "\r\n"
	result := func(word string) string { return output.UnlinkResult("web1", "bob", word, unlinkWait) + "\n" }
	tests := []struct {
		name, answers, user, unlink, sudo string
		server                            rootScripted
		want                              string
	}{
		{
			"done", "y\n", "bob", core.UnlinkNo, "yes",
			rootScripted{said: []string{core.UnlinkReloaded, core.UnlinkDone}},
			asked + checking + result(core.UnlinkDone),
		},
		{
			"no new login", "y\n", "bob", core.UnlinkNo, "yes",
			rootScripted{said: []string{core.UnlinkReloaded, core.UnlinkUndone}, proveFails: true},
			asked + checking + result(core.UnlinkUndone),
		},
		{
			"not seen, already on", "y\n", "bob", core.UnlinkUnknown, "yes",
			rootScripted{said: []string{core.UnlinkAlready}},
			asked + result(core.UnlinkAlready),
		},
		{
			"lost while checking", "y\n", "bob", core.UnlinkNo, "yes",
			rootScripted{said: []string{core.UnlinkReloaded}, exit: sshFailed},
			asked + checking + output.UnlinkLost("web1") + "\n",
		},
		{
			"lost at once", "y\n", "bob", core.UnlinkNo, "yes",
			rootScripted{exit: sshFailed},
			asked + output.UnlinkLost("web1") + "\n",
		},
		{
			"sudo refused", "y\n", "bob", core.UnlinkNo, "yes",
			rootScripted{exit: 1},
			asked + output.UnlinkNotRun("web1") + "\n",
		},
		{
			"declined", "n\n", "bob", core.UnlinkNo, "yes",
			rootScripted{},
			unchanged + output.UnlinkQuestion("web1", "bob") + "\n" + output.Ask() + "\n",
		},
		{
			"no sudo",
			"",
			"bob",
			core.UnlinkNo,
			"no",
			rootScripted{},
			unchanged + output.UnlinkNoSudo("web1", "bob") + "\n",
		},
		{
			"a user name not written", "", "d*n", core.UnlinkNo, "yes",
			rootScripted{},
			unchanged + output.UnlinkUserNotOK("web1") + "\n",
		},
		{
			"no user name",
			"",
			"",
			core.UnlinkNo,
			"yes",
			rootScripted{},
			unchanged + output.UnlinkUserNotOK("web1") + "\n",
		},
		{"there", "", "bob", core.UnlinkYes, "yes", rootScripted{}, unchanged},
		// A nonce not this run's is not proved.
		{
			"another nonce",
			"y\n",
			"bob",
			core.UnlinkNo,
			"yes",
			rootScripted{
				said: []string{core.UnlinkReloaded + " 0000000000000000", core.UnlinkUndone},
			},
			asked + result(core.UnlinkUndone),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			server := tt.server
			s := unlinkSetup(t, tt.answers, [3]string{tt.user, tt.unlink, tt.sudo}, &server)
			if status := s.Run(t.Context()); status != exitOK || s.out.String() != tt.want {
				t.Errorf("status %d, said %q\nwant %q", status, s.out, tt.want)
			}
			if server.rootScript == "" {
				return
			}
			nonce := nonceInScript.FindStringSubmatch(server.rootScript)[1]
			proved := strings.Join(server.proved, "\n")
			reloaded := len(tt.server.said) > 0 && tt.server.said[0] == core.UnlinkReloaded
			if strings.Contains(
				proved,
				"printf %s "+nonce+" > /home/bob/.redit/unlink-ok",
			) != reloaded {
				t.Errorf("the new login: %q; want the nonce written only after reloaded", proved)
			}
		})
	}
}

// doctor HOST says what the probe saw of setup's drop-in, and runs nothing
// as root.
func TestDoctorUnlink(t *testing.T) {
	t.Parallel()
	for _, seen := range []string{core.UnlinkYes, core.UnlinkNo, core.UnlinkUnknown} {
		server := &rootScripted{}
		s := unlinkSetup(t, "", [3]string{"bob", seen, "yes"}, server)
		s.Check = true
		want := output.DoctorUnlink(
			"web1",
			"bob",
			seen,
			true,
		) + "\n" + output.DoctorServerReady(
			"web1",
		) + "\n"
		if status := s.Run(
			t.Context(),
		); status != exitOK || s.out.String() != want ||
			server.rootScript != "" {
			t.Errorf("%s: status %d, said %q", seen, status, s.out)
		}
	}
}

// No test runs anything as root: TestMain turns RunAsRoot off.
func TestRunAsRootOffInTests(t *testing.T) {
	t.Parallel()
	if err := (SSH{Host: "web1"}).RunAsRoot("true",
		io.Discard,
		func(string) {},
	); !errors.Is(
		err,
		errRootOff,
	) {
		t.Errorf("RunAsRoot ran: %v", err)
	}
}

// RunAsRoot runs ssh with a terminal, quiet but for errors and without
// setup's forwards, and the base64 command after -- and the host; Prove runs
// a connection of its own that asks nothing. Through the fake ssh, with
// running as root on for this test alone, which runs before the parallel
// ones.
func TestRootCommands(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(fakeSSHDir, dir)
	rootAllowed = true
	defer func() { rootAllowed = false }()
	server := SSH{Host: "web1", Program: os.Args[0]}
	writeFiles(t, map[string]string{filepath.Join(dir, "status"): "255"})
	err := server.RunAsRoot("echo hi", io.Discard, func(string) {})
	if failed, ok := errors.AsType[*SSHError](err); !ok || failed.ExitCode != sshFailed {
		t.Errorf("ssh failing: %v", err)
	}
	args, _ := readTestFile(filepath.Join(dir, "args"))
	want := strings.Join(append(append([]string{
		"-t", "-o", "LogLevel=ERROR", "-o", "ServerAliveInterval=15", "-o", "ServerAliveCountMax=4",
	}, sshQuiet...),
		"--", "web1", core.UnlinkCommand("echo hi")), "\n")
	if string(args) != want {
		t.Errorf("RunAsRoot ran ssh %q\nwant %q", args, want)
	}
	writeFiles(t, map[string]string{filepath.Join(dir, "status"): "0"})
	if err := server.Prove(t.Context(), "true"); err != nil {
		t.Fatal(err)
	}
	args, _ = readTestFile(filepath.Join(dir, "args"))
	want = strings.Join(
		append(append(append([]string{}, sshOptions...), sshFresh...), "--", "web1", "sh -s"),
		"\n",
	)
	if string(args) != want {
		t.Errorf("Prove ran ssh %q\nwant %q", args, want)
	}
}

// On a server that is not Linux, setup runs nothing as root and gives the
// lines to add by hand (RD-52).
func TestSetupUnlinkNotLinux(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, system, user, want string
		check                    bool
	}{
		{"macOS", "Darwin", "bob", output.UnlinkNotLinux("web1", "bob", "Darwin"), false},
		{"FreeBSD", "FreeBSD", "bob", output.UnlinkNotLinux("web1", "bob", "FreeBSD"), false},
		{"macOS, a user ID with no name", "Darwin", "", output.UnlinkUserNotOK("web1"), false},
		{"doctor on FreeBSD", "FreeBSD", "bob", output.DoctorUnlink("web1", "bob", core.UnlinkNo, false), true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			server := &rootScripted{}
			s := unlinkSetup(t, "", [3]string{tt.user, core.UnlinkNo, "yes"}, server)
			s.Check = tt.check
			server.answers[0] = strings.Replace(
				server.answers[0],
				"system=Linux",
				"system="+tt.system,
				1,
			)
			first := output.SetupUnchanged("web1") + "\n" + tt.want + "\n"
			if tt.check {
				first = tt.want + "\n" + output.DoctorServerReady("web1") + "\n"
			}
			if status := s.Run(
				t.Context(),
			); status != exitOK || s.out.String() != first ||
				server.rootScript != "" {
				t.Errorf("status %d, said %q\nwant %q", status, s.out, first)
			}
		})
	}
}
