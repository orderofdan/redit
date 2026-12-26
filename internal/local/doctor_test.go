package local

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
	"github.com/orderofdan/redit/internal/testutil"
)

// aDoctor is the doctor's checks with settings, a key and an SSH config in
// temporary folders, for the computer "pc", and what they say.
type aDoctor struct {
	*Doctor
	out, errs strings.Builder
}

// doctorFor makes the checks for a helper on port, holding key, with the
// test binary as the editor, and an SSH config with setup's block for web1,
// whose ssh -G answer is resolved.
func doctorFor(t *testing.T, port int, key []byte, resolved string) *aDoctor {
	t.Helper()
	dir := t.TempDir()
	d := &aDoctor{}
	d.Doctor = &Doctor{
		SettingsFile: filepath.Join(dir, "settings.toml"), KeyFile: filepath.Join(dir, "key"),
		ConfigFile: filepath.Join(dir, "config"), Name: "pc",
		Resolve: func(context.Context, string) (string, error) { return resolved, nil },
		Out:     &d.out, Errors: &d.errs,
	}
	command := strings.ReplaceAll(os.Args[0], `'`, `''`)
	config, _, _ := core.SetHostBlock(
		"",
		"web1",
		[]string{"RemoteForward /run/user/1000/redit-pc.sock 127.0.0.1:1"}, false)
	writeFiles(t, map[string]string{
		d.SettingsFile: "port = " + strconv.Itoa(port) + "\neditor_command = ['" + command + "']\n",
		d.ConfigFile:   config,
	})
	if key != nil {
		writeKeyFile(t, d.KeyFile, proto.KeyText(key))
	}
	return d
}

// forwardTo is ssh -G's line forwarding pc's socket to port.
func forwardTo(port int) string {
	return "\nremoteforward /run/user/1000/redit-pc.sock [127.0.0.1]:" + strconv.Itoa(port) + "\n"
}

// A server this computer keeps a key for, without setup's lines in the SSH
// config, is checked when ssh forwards the socket there, as through a file the
// config includes, and left out when it does not or ssh -G fails; one with
// setup's lines, in any letter case, is said once.
func TestDoctorForwardElsewhere(t *testing.T) {
	t.Parallel()
	block, _, _ := core.SetHostBlock("", "WEB1", []string{forward}, false)
	for _, tt := range []struct {
		name, config, resolved string
		err                    error
		out, errs              string // "no servers" stands for that problem
	}{
		{"forwarded", "", forwardTo(23348), nil, output.DoctorForward("web1", 23348), ""},
		{"another port", "", forwardTo(1), nil, "", output.DoctorNoForward("web1", 23348)},
		{"not forwarded", "", "\nuser bob\n", nil, "", "no servers"},
		{"ssh -G fails", "", "", errors.New("no"), "", "no servers"},
		{"setup's lines too", block, forwardTo(23348), nil, output.DoctorForward("WEB1", 23348), ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := doctorFor(t, 23348, nil, tt.resolved)
			d.Resolve = func(context.Context, string) (string, error) { return tt.resolved, tt.err }
			writeFiles(t, map[string]string{d.ConfigFile: tt.config})
			if err := writeServerKey(
				serverKeysFolder(d.KeyFile),
				"web1",
				make([]byte, proto.KeySize),
			); err != nil {
				t.Fatal(err)
			}
			d.forwards(t.Context(), 23348)
			errs := tt.errs
			if errs == "no servers" {
				errs = output.DoctorNoServers(d.ConfigFile)
			}
			if got := strings.TrimSpace(d.out.String()); got != tt.out {
				t.Errorf("said %q, want %q", got, tt.out)
			}
			if got := strings.TrimSpace(d.errs.String()); got != errs {
				t.Errorf("problems %q, want %q", got, errs)
			}
		})
	}
}

// A folder of server keys that cannot be listed is a problem, and the servers
// with setup's lines are still checked. Every system refuses a NUL in a path,
// where Windows takes a file in the folder's place for no folder.
func TestDoctorServerKeysNotListed(t *testing.T) {
	t.Parallel()
	d := doctorFor(t, 1, nil, forwardTo(1))
	d.KeyFile = "a\x00b/key"
	d.forwards(t.Context(), 1)
	if !strings.HasPrefix(d.errs.String(), "Problem: redit-local could not list ") ||
		d.out.String() != output.DoctorForward("web1", 1)+"\n" {
		t.Errorf("said %q, problems %q", d.out.String(), d.errs.String())
	}
}

// With everything in place, every check is OK and says so; the helper takes
// the doctor's handshake without a word.
func TestDoctorAllOK(t *testing.T) {
	h := startHelper(t)
	port := h.port(t)
	d := doctorFor(t, port, h.Key, forwardTo(port))
	d.Login = func(bool) (loginState, error) { return loginCurrent, nil }
	d.Sessions = t.TempDir()
	writeFiles(
		t,
		map[string]string{
			filepath.Join(d.Sessions, "20261218-120000-bbbbbbbb", "1", "hosts"): "abc",
		},
	)
	if status := d.Run(t.Context()); status != exitOK || d.errs.String() != "" {
		t.Fatalf("status %d, problems %q", status, d.errs.String())
	}
	if err := h.stop(); err != nil { // Serve waits for the doctor's connection to end
		t.Fatal(err)
	}
	program, _ := EditorRule{Program: os.Args[0]}.Locate()
	want := strings.Join([]string{
		versionLine(),
		output.DoctorSettings(d.SettingsFile, true),
		output.DoctorEditor(programName(os.Args[0]), program),
		output.DoctorKey(d.KeyFile),
		output.DoctorSessions(d.Sessions, 1, 3),
		output.DoctorHelper(port),
		output.DoctorLogin(true),
		output.DoctorForward("web1", port),
		output.DoctorDone(0),
	}, "\n") + "\n"
	if d.out.String() != want {
		t.Errorf("said %q\nwant %q", d.out.String(), want)
	}
	select {
	case line := <-h.errs:
		t.Errorf("the helper said %q", line)
	case line := <-h.out:
		t.Errorf("the helper said %q", line)
	default:
	}
}

// Each check that fails says what is wrong and how to fix it, and the others
// still run.
func TestDoctorProblems(t *testing.T) {
	t.Run("no key, nothing on the port, no forward", func(t *testing.T) {
		port := freePort(t)
		d := doctorFor(t, port, nil, "\nuser bob\n")
		if status := d.Run(t.Context()); status != exitFailed {
			t.Errorf("status %d", status)
		}
		want := output.LocalKeyMissing(
			d.KeyFile,
		) + "\n" + output.DoctorNoForward(
			"web1",
			port,
		) + "\n"
		if d.errs.String() != want ||
			!strings.HasSuffix(d.out.String(), output.DoctorDone(2)+"\n") {
			t.Errorf("problems %q, said %q", d.errs.String(), d.out.String())
		}
	})
	t.Run("a key others can read", func(t *testing.T) {
		port := freePort(t)
		d := doctorFor(t, port, make([]byte, 32), forwardTo(port))
		shareWithOthers(t, d.KeyFile)
		d.Run(t.Context())
		if !strings.HasPrefix(d.errs.String(), output.LocalKeyNotPrivate(d.KeyFile)+"\n") {
			t.Errorf("problems %q", d.errs.String())
		}
	})
	t.Run("a stale start at login counts", func(t *testing.T) {
		port := freePort(t)
		d := doctorFor(t, port, make([]byte, 32), forwardTo(port))
		d.Login = func(bool) (loginState, error) { return loginStale, nil }
		if status := d.Run(t.Context()); status != exitFailed ||
			d.errs.String() != output.DoctorHelperNotRunning(
				port,
			)+"\n"+output.DoctorLoginStale()+"\n" ||
			!strings.HasSuffix(d.out.String(), output.DoctorDone(2)+"\n") {
			t.Errorf("status %d, problems %q, said %q", status, d.errs.String(), d.out.String())
		}
	})
	t.Run("not running", func(t *testing.T) {
		port := freePort(t)
		d := doctorFor(t, port, make([]byte, 32), forwardTo(port))
		d.Run(t.Context())
		if d.errs.String() != output.DoctorHelperNotRunning(port)+"\n" {
			t.Errorf("problems %q", d.errs.String())
		}
	})
	t.Run("another key", func(t *testing.T) {
		h := startHelper(t)
		port := h.port(t)
		d := doctorFor(t, port, make([]byte, 32), forwardTo(port))
		d.Run(t.Context())
		if d.errs.String() != output.DoctorHelperWrongKey(port)+"\n" {
			t.Errorf("problems %q", d.errs.String())
		}
	})
	t.Run("not redit-local", func(t *testing.T) {
		port := answerOnce(t, notRedit)
		d := doctorFor(t, port, make([]byte, 32), forwardTo(port))
		d.Run(t.Context())
		if d.errs.String() != output.PortInUse(port, d.SettingsFile)+"\n" {
			t.Errorf("problems %q", d.errs.String())
		}
	})
	t.Run("ssh fails, and no servers", func(t *testing.T) {
		port := freePort(t)
		d := doctorFor(t, port, nil, "")
		d.Resolve = func(context.Context, string) (string, error) {
			return "", &SSHError{
				Host: "web1",
				Said: "Bad configuration option: x",
				Err:  errors.New("exit status 255"),
			}
		}
		d.Run(t.Context())
		if !strings.Contains(
			d.errs.String(),
			output.ResolveFailed("web1", "Bad configuration option: x"),
		) {
			t.Errorf("problems %q", d.errs.String())
		}
		writeFiles(t, map[string]string{d.ConfigFile: "Host web1\n"})
		d.errs.Reset()
		d.Run(t.Context())
		if !strings.Contains(d.errs.String(), output.DoctorNoServers(d.ConfigFile)) {
			t.Errorf("problems %q", d.errs.String())
		}
	})
	t.Run("broken settings", func(t *testing.T) {
		port := freePort(t)
		d := doctorFor(t, port, make([]byte, 32), forwardTo(DefaultPort))
		writeFiles(t, map[string]string{d.SettingsFile: "colour = 'blue'\n"})
		// Without the settings, the login setting is unknown too.
		d.Login = func(bool) (loginState, error) {
			t.Error("doctor looked at the start at login without the settings")
			return loginOff, nil
		}
		if d.Run(t.Context()) != exitFailed ||
			!strings.HasPrefix(
				d.errs.String(),
				"Problem: the settings file "+d.SettingsFile+" has keys",
			) ||
			!strings.Contains(d.out.String(), output.DoctorPortUnknown(d.SettingsFile)) {
			t.Errorf("problems %q, said %q", d.errs.String(), d.out.String())
		}
	})
	t.Run("another version", func(t *testing.T) {
		port := answerOnce(t, func(c net.Conn) { testutil.AnswerOtherVersion(c) })
		d := doctorFor(t, port, make([]byte, 32), forwardTo(port))
		d.Run(t.Context())
		want := output.DoctorHelperVersion(
			port,
			&proto.VersionError{Ours: proto.Version, Theirs: 3},
		)
		if d.errs.String() != want+"\n" {
			t.Errorf("problems %q, want %q", d.errs.String(), want)
		}
	})
	t.Run("editor not found", func(t *testing.T) {
		port := freePort(t)
		d := doctorFor(t, port, make([]byte, 32), forwardTo(port))
		missing := filepath.Join(t.TempDir(), "editor.exe")
		// The test's own port, or doctor would check the default one, where
		// the user's own redit-local run may answer (RD-111).
		writeFiles(t, map[string]string{
			d.SettingsFile: "port = " + strconv.Itoa(
				port,
			) + "\neditor_command = ['" + missing + "']\n",
		})
		d.Run(t.Context())
		if !strings.HasPrefix(
			d.errs.String(),
			output.EditorNotFound(programName(missing), missing, d.SettingsFile),
		) {
			t.Errorf("problems %q", d.errs.String())
		}
	})
	t.Run("config unreadable", func(t *testing.T) {
		port := freePort(t)
		d := doctorFor(t, port, make([]byte, 32), forwardTo(port))
		d.ConfigFile = t.TempDir() // a folder, which cannot be read as a file
		d.Run(t.Context())
		if !strings.Contains(
			d.errs.String(),
			"Problem: doctor cannot read the SSH config "+d.ConfigFile,
		) {
			t.Errorf("problems %q", d.errs.String())
		}
	})
	t.Run("stopped", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		d := doctorFor(t, freePort(t), make([]byte, 32), "")
		if d.Run(ctx) != exitFailed ||
			!strings.HasSuffix(d.out.String(), output.DoctorCancelled()+"\n") ||
			strings.Contains(d.out.String(), "Done:") {
			t.Errorf("said %q, problems %q", d.out.String(), d.errs.String())
		}
	})
}

// doctor HOST checks the server through setup after this computer, and the
// last line counts its problems too; settings setup cannot read skip it. A
// /usr/local/bin/redit that differs from the redit it installs is a problem
// it names; one that is the same, missing or unreadable is not.
func TestDoctorWithServer(t *testing.T) {
	h := startHelper(t)
	port := h.port(t)
	installed := "/home/bob/.local/bin/redit"
	same, old := core.Sum(testProgram), core.Sum([]byte("old"))
	for _, tt := range []struct {
		name               string
		reditSum, settings string
		rootCopy, kind     string // what the probe says of /usr/local/bin/redit
		dir                string // and the first folder on its way others may write, or "" for none
		wantStatus         int
		wantLast           string
		skipped            bool
		wantLine           string // the line about root's copy, or ""
	}{
		{"ready", same, "", "none", core.CopyNone, "", exitOK, output.DoctorDone(0), false, ""},
		{"needs setup", "", "", "none", core.CopyNone, "", exitFailed, output.DoctorDone(1), false, ""},
		{"settings broken", "", "colour = 'blue'\n", "none", core.CopyNone, "", exitFailed, output.DoctorDone(1), true, ""},
		{"root's copy the same", same, "", same, core.CopyRoot, "", exitOK, output.DoctorDone(0), false, ""},
		{"root's copy unreadable", same, "", core.SumUnreadable, core.CopyRoot, "", exitOK, output.DoctorDone(0), false, ""},
		{
			"root's copy older", same, "", old, core.CopyRoot, "", exitFailed, output.DoctorDone(1), false,
			output.RootCopyStale("web1", installed),
		},
		// The same redit, but someone other than root could change it.
		{
			"root's copy a link", same, "", same, core.CopyLink, "", exitFailed, output.DoctorDone(1), false,
			output.RootCopyUnsafe("web1", core.CopyLink, installed),
		},
		{
			"root's copy not root's", same, "", same, core.CopyNotRoot, "", exitFailed, output.DoctorDone(1), false,
			output.RootCopyUnsafe("web1", core.CopyNotRoot, installed),
		},
		{
			"root's copy open", same, "", same, core.CopyOpen, "", exitFailed, output.DoctorDone(1), false,
			output.RootCopyUnsafe("web1", core.CopyOpen, installed),
		},
		// An open folder without a copy in it says nothing.
		{"an open folder, no copy", same, "", "none", core.CopyNone, "/usr/local", exitOK, output.DoctorDone(0), false, ""},
		// Root's alone, in a folder others may write.
		{
			"root's copy in an open folder", same, "", same, core.CopyRoot, "/usr/local", exitFailed, output.DoctorDone(1), false,
			output.RootCopyFolderOpen("web1", "/usr/local"),
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			d := doctorFor(t, port, h.Key, forwardTo(port))
			if tt.settings != "" {
				writeFiles(t, map[string]string{d.SettingsFile: tt.settings})
			}
			s := newSetup(t, "", &scripted{})
			key := s.keyText(t)
			answer := probeAnswer(core.Sum(key), tt.reditSum, core.DirPrivate)
			answer = strings.Replace(answer, "rootcopy=none", "rootcopy="+tt.rootCopy, 1)
			answer = strings.Replace(answer, "rootcopykind=none", "rootcopykind="+tt.kind, 1)
			if tt.dir != "" {
				answer = strings.Replace(answer, "rootcopydir=root", "rootcopydir="+tt.dir, 1)
			}
			s.server.answers = []string{answer}
			config, _, _ := core.SetHostBlock("", "web1", []string{forward}, false)
			s.config(t, config)
			status := d.RunWithServer(
				t.Context(),
				"web1",
				func() (*Setup, bool) { return s.Setup, true },
			)
			said := d.out.String()
			if status != tt.wantStatus || !strings.HasSuffix(said, tt.wantLast+"\n") {
				t.Errorf("status %d, said %q, setup said %q %q", status, said, s.out, s.err)
			}
			if skipped := strings.Contains(
				said,
				output.DoctorServerSkipped("web1"),
			); skipped != tt.skipped {
				t.Errorf("server skipped %v, want %v", skipped, tt.skipped)
			}
			setupSaid := s.out.String()
			if tt.wantLine != "" && !strings.Contains(setupSaid, tt.wantLine+"\n") ||
				tt.wantLine == "" && strings.Contains(setupSaid, core.RootCopy) {
				t.Errorf("setup said %q; want the root copy's line %q", setupSaid, tt.wantLine)
			}
		})
	}
}

// doctor says what it finds starts redit-local run at login, asking with
// the login setting, and nothing when it cannot look, as in other tests.
func TestDoctorLogin(t *testing.T) {
	t.Parallel()
	failed := errors.New("access is denied")
	tests := []struct {
		state            loginState
		err              error
		wantOut, wantErr string
	}{
		{loginOff, nil, output.DoctorLogin(false), ""},
		{loginCurrent, nil, output.DoctorLogin(true), ""},
		{loginStale, nil, "", output.DoctorLoginStale()},
		{loginSwitchedOff, nil, "", loginSwitchedOffLine()},
		{loginOff, failed, "", output.DoctorLoginUnreadable(failed)},
	}
	for _, tt := range tests {
		d := doctorFor(t, 1, nil, "")
		var asked []bool
		d.Login = func(window bool) (loginState, error) {
			asked = append(asked, window)
			return tt.state, tt.err
		}
		d.login(Settings{Login: loginWindow})
		if got := strings.TrimSuffix(d.out.String(), "\n"); got != tt.wantOut {
			t.Errorf("state %d: said %q, want %q", tt.state, got, tt.wantOut)
		}
		if got := strings.TrimSuffix(d.errs.String(), "\n"); got != tt.wantErr {
			t.Errorf("state %d: problems %q, want %q", tt.state, got, tt.wantErr)
		}
		if !slices.Equal(asked, []bool{true}) {
			t.Errorf("asked with %v, want the window setting", asked)
		}
	}
	d := doctorFor(t, 1, nil, "")
	d.login(Settings{})
	if d.out.String()+d.errs.String() != "" {
		t.Error("doctor without a way to look said something")
	}
}

// redit-local doctor says where a run answers when it started before the
// port setting changed, rather than that it is not running; with nothing on
// the stop file's port, or stopped while it looks, it says what it knows
// (RD-84).
func TestDoctorRunsElsewhere(t *testing.T) { // not parallel: startHelper sets the environment
	running := startHelper(t)
	setting := closedPort(t)
	for _, tt := range []struct {
		stopPort int
		cancel   bool
		want     string
	}{
		{running.port(t), false, output.HelperRunsElsewhere(running.port(t), setting) + "\n"},
		{closedPort(t), false, output.DoctorHelperNotRunning(setting) + "\n"},
		{running.port(t), true, ""},
	} {
		dir := t.TempDir()
		writeFiles(t, map[string]string{
			filepath.Join(dir, "redit-local.stop"): string(
				stopFileText(make([]byte, proto.StopSecretSize), tt.stopPort),
			),
		})
		d := doctorFor(t, setting, running.Key, "")
		d.Sessions = filepath.Join(dir, "sessions")
		ctx, cancel := context.WithCancel(t.Context())
		if tt.cancel {
			cancel()
		}
		d.notRunning(ctx, setting, running.Key)
		cancel()
		if d.errs.String() != tt.want {
			t.Errorf(
				"stop file's port %d, cancelled %v: said %q, want %q",
				tt.stopPort,
				tt.cancel,
				d.errs.String(),
				tt.want,
			)
		}
	}
}
