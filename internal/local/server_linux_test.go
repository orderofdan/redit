package local

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// fakeSSH puts an ssh first on PATH that records its arguments and plays the
// server: sh -s in REDIT_TEST_HOME, a home whose name holds a space and a
// quote, with bash as the login shell. It gives the server and its home.
func fakeSSH(t *testing.T) (SSH, string) {
	t.Helper()
	bin := t.TempDir()
	home := filepath.Join(t.TempDir(), "a b'c")
	if err := os.Mkdir(home, 0o700); err != nil {
		t.Fatal(err)
	}
	fake := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$REDIT_TEST_ARGS\"\n" +
		"if [ -n \"${REDIT_TEST_FAIL:-}\" ]; then echo 'ssh: connect to host web1: Connection refused.' >&2; exit 255; fi\n" +
		"HOME=\"$REDIT_TEST_HOME\" SHELL=/bin/bash exec sh -s\n"
	//nolint:gosec // G306: a program.
	if err := os.WriteFile(filepath.Join(bin, "ssh"), []byte(fake), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("REDIT_TEST_HOME", home)
	t.Setenv("REDIT_TEST_ARGS", filepath.Join(bin, "args"))
	return SSH{Host: "web1"}, home
}

// installed writes a key and redit as if setup had installed them before.
func installed(t *testing.T, home string, key, program []byte) {
	t.Helper()
	for file, content := range map[string][]byte{".redit/keys/pc.key": key, ".local/bin/redit": program} {
		full := filepath.Join(home, filepath.FromSlash(file))
		if os.MkdirAll(filepath.Dir(full), 0o700) != nil ||
			os.WriteFile(full, content, 0o600) != nil {
			t.Fatalf("cannot write %s", full)
		}
	}
}

// The real scripts, through ssh, install the key and redit privately, a
// second probe sees them by checksum, and installing nothing changes nothing.
func TestInstallThroughSSH(t *testing.T) {
	srv, home := fakeSSH(t)
	p, err := ProbeServer(t.Context(), srv, "pc")
	if err != nil || p.KeySum != "" || p.ReditSum != "" || p.Home != home ||
		p.ReditDir != core.DirMissing {
		t.Fatalf("first probe %+v, %v", p, err)
	}
	args, _ := readTestFile(os.Getenv("REDIT_TEST_ARGS"))
	if want := "-T\n-o\nClearAllForwardings=yes\n-o\nForwardX11=no\n-o\nForwardAgent=no\n-o\nRemoteCommand=none\n--\nweb1\nsh -s\n"; string(
		args,
	) != want {
		t.Errorf("ssh got %q", args)
	}
	key, program := []byte(strings.Repeat("ab", 32)+"\n"), []byte("\x7fELF program\x00\xff")
	if err = InstallOnServer(
		t.Context(),
		srv,
		core.Install{Name: "pc", MakeDir: true, Key: key, Redit: program},
	); err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]os.FileMode{
		".redit": 0o700 | os.ModeDir, ".redit/keys": 0o700 | os.ModeDir, ".redit/keys/pc.key": 0o600,
		".local/bin/redit": 0o755,
	} {
		info, statErr := os.Stat(filepath.Join(home, file))
		if statErr != nil || info.Mode() != want {
			t.Errorf("%s: %v, %v; want %v", file, info, statErr, want)
		}
	}
	if got, _ := readTestFile(
		filepath.Join(home, ".local", "bin", "redit"),
	); !bytes.Equal(
		got,
		program,
	) {
		t.Errorf("redit holds %q", got)
	}
	p, err = ProbeServer(t.Context(), srv, "pc")
	if err != nil || p.KeySum != core.Sum(key) || p.ReditSum != core.Sum(program) ||
		p.ReditDir != core.DirPrivate {
		t.Errorf("second probe %+v, %v", p, err)
	}
	if err = InstallOnServer(t.Context(), srv, core.Install{Name: "pc"}); err != nil {
		t.Errorf("installing nothing: %v", err)
	}
}

// failingBase64 puts a base64 first on PATH that works for the first calls
// and then writes half a file and fails.
func failingBase64(t *testing.T, works int) {
	t.Helper()
	dir := t.TempDir()
	script := "#!/bin/sh\ncount=$(cat \"$0.count\" 2>/dev/null || echo 0)\necho $((count + 1)) > \"$0.count\"\n" +
		"if [ \"$count\" -lt " + strconv.Itoa(
		works,
	) + " ]; then exec /usr/bin/base64 \"$@\"; fi\nprintf half\nexit 1\n"
	//nolint:gosec // G306: a program.
	if err := os.WriteFile(filepath.Join(dir, "base64"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// A failed install leaves each file either as it was or fully replaced, and
// no new file beside it: failing on the key changes nothing, and failing on
// redit after the key leaves the new key and the old redit.
func TestInstallFails(t *testing.T) {
	oldKey, oldProgram, newKey := []byte("old key\n"), []byte("old program"), []byte("new key\n")
	for works, want := range map[int][2][]byte{0: {oldKey, oldProgram}, 1: {newKey, oldProgram}} {
		t.Run("base64 works "+strconv.Itoa(works)+" times", func(t *testing.T) {
			srv, home := fakeSSH(t)
			installed(t, home, oldKey, oldProgram)
			failingBase64(t, works)
			err := InstallOnServer(t.Context(), srv, core.Install{
				Name:     "pc",
				Key:      newKey,
				Redit:    []byte("new"),
				KeyWas:   core.Sum(oldKey),
				ReditWas: core.Sum(oldProgram),
			})
			if ServerProblem("web1", err) != output.ServerScriptFailed("web1", "") {
				t.Errorf("error %v, want the install's failure", err)
			}
			for i, file := range []string{".redit/keys/pc.key", ".local/bin/redit"} {
				if got, _ := readTestFile(filepath.Join(home, file)); !bytes.Equal(got, want[i]) {
					t.Errorf("%s holds %q, want %q", file, got, want[i])
				}
			}
			if left, _ := filepath.Glob(filepath.Join(home, "*", "*", "*.new")); len(left) != 0 {
				t.Errorf("left %v", left)
			}
		})
	}
}

// Everything is checked before anything is written: redit changed since the
// probe keeps the key as it was too.
func TestInstallChecksFirst(t *testing.T) {
	srv, home := fakeSSH(t)
	oldKey := []byte("old key\n")
	installed(t, home, oldKey, []byte("changed program"))
	err := InstallOnServer(t.Context(), srv, core.Install{
		Name:     "pc",
		Key:      []byte("new\n"),
		Redit:    []byte("new"),
		KeyWas:   core.Sum(oldKey),
		ReditWas: core.Sum([]byte("old")),
	})
	if !errors.Is(err, ErrChanged) {
		t.Errorf("error %v, want ErrChanged", err)
	}
	if got, _ := readTestFile(
		filepath.Join(home, ".redit", "keys", "pc.key"),
	); !bytes.Equal(
		got,
		oldKey,
	) {
		t.Errorf("the key holds %q", got)
	}
}

// A key nobody can read, or a folder where redit goes, is refused before
// anything is changed.
func TestProbeUnreadable(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads anything")
	}
	srv, home := fakeSSH(t)
	installed(t, home, []byte("key\n"), []byte("program"))
	key := filepath.Join(home, ".redit", "keys", "pc.key")
	if err := os.Chmod(key, 0); err != nil {
		t.Fatal(err)
	}
	_, err := ProbeServer(t.Context(), srv, "pc")
	if got, want := ServerProblem(
		"web1",
		err,
	), output.ServerFileUnreadable(
		"web1",
		"~/.redit/keys/pc.key",
	); got != want {
		t.Errorf("an unreadable key: %q", got)
	}
	if err = os.Remove(key); err != nil {
		t.Fatal(err)
	}
	program := filepath.Join(home, ".local", "bin", "redit")
	if os.Remove(program) != nil || os.Mkdir(program, 0o700) != nil {
		t.Fatal("cannot put a folder in redit's place")
	}
	_, err = ProbeServer(t.Context(), srv, "pc")
	if got, want := ServerProblem(
		"web1",
		err,
	), output.ServerFileUnreadable(
		"web1",
		"~/.local/bin/redit",
	); got != want {
		t.Errorf("a folder for redit: %q", got)
	}
}

// A key that changed since the probe is not replaced.
func TestInstallChangedSinceProbe(t *testing.T) {
	srv, home := fakeSSH(t)
	installed(t, home, []byte("another computer's key\n"), []byte("program"))
	err := InstallOnServer(
		t.Context(),
		srv,
		core.Install{Name: "pc", Key: []byte("new\n"), KeyWas: core.Sum([]byte("x"))},
	)
	if !errors.Is(err, ErrChanged) {
		t.Errorf("error %v, want ErrChanged", err)
	}
	if got, _ := readTestFile(
		filepath.Join(home, ".redit", "keys", "pc.key"),
	); string(
		got,
	) != "another computer's key\n" {
		t.Errorf("the key holds %q", got)
	}
}

// A ~/.redit that is a link is refused, and one others can read is seen.
func TestProbeReditDir(t *testing.T) {
	srv, home := fakeSSH(t)
	open := filepath.Join(home, ".redit", "keys")
	//nolint:gosec // G301: a folder others can read, on purpose.
	if err := os.MkdirAll(open, 0o755); err != nil {
		t.Fatal(err)
	}
	if p, err := ProbeServer(t.Context(), srv, "pc"); err != nil || p.ReditDir != core.DirOpen {
		t.Errorf("an open folder: %+v, %v", p, err)
	}
	if err := os.RemoveAll(filepath.Join(home, ".redit")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(home, ".redit")); err != nil {
		t.Fatal(err)
	}
	if _, err := ProbeServer(t.Context(), srv, "pc"); !errors.Is(err, ErrReditDirLink) {
		t.Errorf("a link: %v", err)
	}
	err := InstallOnServer(t.Context(), srv, core.Install{Name: "pc", Key: []byte("k\n")})
	if !errors.Is(err, ErrReditDirLink) {
		t.Errorf("installing through a link: %v", err)
	}
}

// ssh failing to connect, a stop, and a missing ssh are told apart, and what
// ssh says also reaches the user.
func TestSSHFailures(t *testing.T) {
	srv, _ := fakeSSH(t)
	var heard bytes.Buffer
	srv.Errors = &heard
	t.Setenv("REDIT_TEST_FAIL", "1")
	_, err := srv.Run(t.Context(), "true\n")
	if sshErr, ok := errors.AsType[*SSHError](err); !ok || sshErr.ExitCode != sshFailed ||
		sshErr.Said != "ssh: connect to host web1: Connection refused." || !strings.Contains(heard.String(), "refused") {
		t.Errorf("a failed connection: %v, heard %q", err, heard.String())
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = srv.Run(ctx, "true\n"); !errors.Is(err, context.Canceled) {
		t.Errorf("a stop: %v", err)
	}
	t.Setenv("PATH", t.TempDir())
	_, err = srv.Run(t.Context(), "true\n")
	if sshErr, ok := errors.AsType[*SSHError](
		err,
	); !ok || !sshErr.NoSSH ||
		!errors.Is(err, exec.ErrNotFound) {
		t.Errorf("no ssh: %v", err)
	}
}

// The real scripts write a startup file in place: an existing .profile keeps
// its inode and mode, a missing .zshenv is made, fish's folders are made, and
// no private file is left in ~/.redit. The probe after sees the new text.
func TestInstallStartupThroughSSH(t *testing.T) {
	srv, home := fakeSSH(t)
	profile := filepath.Join(home, ".profile")
	//nolint:gosec // G306: a startup file with a mode of its own, which the write must keep.
	if err := os.WriteFile(profile, []byte("umask 022\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	before, _ := os.Stat(profile)
	p, err := ProbeServer(t.Context(), srv, "pc")
	if err != nil || string(p.Startup[".profile"].Text) != "umask 022\n" ||
		p.Startup[".zshenv"].Sum != "" {
		t.Fatalf("probe %+v, %v", p.Startup, err)
	}
	for _, file := range []string{".profile", ".zshenv", ".config/fish/conf.d/redit.fish"} {
		text := []byte("export EDITOR=/x # " + file + "\n")
		was := p.Startup[file].Sum
		if err := InstallOnServer(t.Context(), srv, core.Install{
			Name: "pc", Startup: &core.StartupChange{File: file, Text: text, Was: was},
		}); err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		if got, _ := readTestFile(
			filepath.Join(home, filepath.FromSlash(file)),
		); !bytes.Equal(
			got,
			text,
		) {
			t.Errorf("%s holds %q", file, got)
		}
	}
	after, _ := os.Stat(profile)
	if !os.SameFile(before, after) || after.Mode().Perm() != 0o640 {
		t.Errorf(".profile was replaced, or its mode changed to %v", after.Mode())
	}
	if left, _ := filepath.Glob(filepath.Join(home, ".redit", "startup.*")); len(left) != 0 {
		t.Errorf("left behind: %q", left)
	}
}

// A write over a startup file that fails half way, here by a cat that writes
// three bytes and fails, puts the old text back, and the install fails.
func TestInstallStartupFails(t *testing.T) {
	srv, home := fakeSSH(t)
	profile := filepath.Join(home, ".profile")
	if err := os.WriteFile(profile, []byte("umask 022\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	cat, err := exec.LookPath("cat")
	if err != nil {
		t.Fatal(err)
	}
	failing := "#!/bin/sh\ncase \"$1\" in *startup.new) head -c 3 \"$1\"; exit 1 ;; esac\nexec " + cat + " \"$@\"\n"
	//nolint:gosec // G306: a program for the test's PATH.
	if writeErr := os.WriteFile(
		filepath.Join(bin, "cat"),
		[]byte(failing),
		0o700,
	); writeErr != nil {
		t.Fatal(writeErr)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	err = InstallOnServer(t.Context(), srv, core.Install{
		Name: "pc",
		Startup: &core.StartupChange{
			File: ".profile",
			Text: []byte("export EDITOR=/x\n"),
			Was:  core.Sum([]byte("umask 022\n")),
		},
	})
	if sshErr, ok := errors.AsType[*SSHError](err); !ok || !sshErr.Install {
		t.Errorf("the install gave %v", err)
	}
	if got, _ := readTestFile(profile); string(got) != "umask 022\n" {
		t.Errorf(".profile holds %q after the failed write", got)
	}
}
