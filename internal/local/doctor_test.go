package local

import (
	"context"
	"encoding/hex"
	"errors"
	"net"
	"os"
	"path/filepath"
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
		[]string{"RemoteForward /run/user/1000/redit-pc.sock 127.0.0.1:1"},
	)
	writeFiles(t, map[string]string{
		d.SettingsFile: "port = " + strconv.Itoa(port) + "\neditor_command = ['" + command + "']\n",
		d.ConfigFile:   config,
	})
	if key != nil {
		writeFiles(t, map[string]string{d.KeyFile: hex.EncodeToString(key) + "\n"})
	}
	return d
}

// forwardTo is ssh -G's line forwarding pc's socket to port.
func forwardTo(port int) string {
	return "\nremoteforward /run/user/1000/redit-pc.sock [127.0.0.1]:" + strconv.Itoa(port) + "\n"
}

// With everything in place, every check is OK and says so; the helper takes
// the doctor's handshake without a word.
func TestDoctorAllOK(t *testing.T) {
	h := startHelper(t)
	port := h.port(t)
	d := doctorFor(t, port, h.Key, forwardTo(port))
	if status := d.Run(t.Context()); status != exitOK || d.errs.String() != "" {
		t.Fatalf("status %d, problems %q", status, d.errs.String())
	}
	if err := h.stop(); err != nil { // Serve waits for the doctor's connection to end
		t.Fatal(err)
	}
	program, _ := EditorRule{Program: os.Args[0]}.Locate()
	want := strings.Join([]string{
		output.DoctorSettings(d.SettingsFile, true),
		output.DoctorEditor(programName(os.Args[0]), program),
		output.DoctorKey(d.KeyFile),
		output.DoctorHelper(port),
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
		d := doctorFor(t, port, nil, "\nuser dan\n")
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
		ln, err := Listen(t.Context(), 0)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = ln.Close() })
		go func() {
			if c, err := ln.Accept(); err == nil {
				_, _ = c.Write([]byte("SSH-2.0-not redit\r\n"))
				_ = c.Close()
			}
		}()
		addr, ok := ln.Addr().(*net.TCPAddr)
		if !ok {
			t.Fatalf("listening on %v", ln.Addr())
		}
		port := addr.Port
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
			output.DoctorResolveFailed("web1", "Bad configuration option: x"),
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
		ln, err := Listen(t.Context(), 0)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = ln.Close() })
		go func() {
			if c, err := ln.Accept(); err == nil {
				testutil.AnswerOtherVersion(c)
				_ = c.Close()
			}
		}()
		addr, ok := ln.Addr().(*net.TCPAddr)
		if !ok {
			t.Fatalf("listening on %v", ln.Addr())
		}
		d := doctorFor(t, addr.Port, make([]byte, 32), forwardTo(addr.Port))
		d.Run(t.Context())
		want := output.DoctorHelperVersion(
			addr.Port,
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
		writeFiles(t, map[string]string{d.SettingsFile: "editor_command = ['" + missing + "']\n"})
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
// last line counts its problems too; settings setup cannot read skip it.
func TestDoctorWithServer(t *testing.T) {
	h := startHelper(t)
	port := h.port(t)
	for _, tt := range []struct {
		name       string
		reditSum   string
		settings   string
		wantStatus int
		wantLast   string
		skipped    bool
	}{
		{"ready", core.Sum(testProgram), "", exitOK, output.DoctorDone(0), false},
		{"needs setup", "", "", exitFailed, output.DoctorDone(1), false},
		{"settings broken", "", "colour = 'blue'\n", exitFailed, output.DoctorDone(1), true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			d := doctorFor(t, port, h.Key, forwardTo(port))
			if tt.settings != "" {
				writeFiles(t, map[string]string{d.SettingsFile: tt.settings})
			}
			s := newSetup(t, "", &scripted{})
			key := s.keyText(t)
			s.server.answers = []string{probeAnswer(core.Sum(key), tt.reditSum, core.DirPrivate)}
			config, _, _ := core.SetHostBlock("", "web1", []string{forward})
			s.config(t, config)
			status := d.RunWithServer(
				t.Context(),
				"web1",
				func() (*Setup, bool) { return s.Setup, true },
			)
			if status != tt.wantStatus || !strings.HasSuffix(d.out.String(), tt.wantLast+"\n") {
				t.Errorf(
					"status %d, said %q, setup said %q %q",
					status,
					d.out.String(),
					s.out,
					s.err,
				)
			}
			if skipped := strings.Contains(
				d.out.String(),
				output.DoctorServerSkipped("web1"),
			); skipped != tt.skipped {
				t.Errorf("server skipped %v, want %v", skipped, tt.skipped)
			}
		})
	}
}
