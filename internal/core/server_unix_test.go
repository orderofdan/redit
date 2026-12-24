//go:build linux || darwin || freebsd

package core

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The probe's part on what a copy is, run in sh against files of each kind:
// none, a link (also one that leads nowhere), the test user's own file, a
// file root owns alone, and one root owns that others may write.
func TestCopyKindScript(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	mine := filepath.Join(dir, "mine")
	if err := os.WriteFile(mine, []byte("redit"), 0o600); err != nil {
		t.Fatal(err)
	}
	for link, target := range map[string]string{"link": mine, "dangling": filepath.Join(dir, "gone")} {
		if err := os.Symlink(target, filepath.Join(dir, link)); err != nil {
			t.Fatal(err)
		}
	}
	tests := map[string]string{
		filepath.Join(dir, "none"):     CopyNone,
		filepath.Join(dir, "link"):     CopyLink,
		filepath.Join(dir, "dangling"): CopyLink,
		mine:                           CopyNotRoot,
		"/etc/passwd":                  CopyRoot, // root's, 0644, never a link (/usr/bin/env is one on some systems)
		"/dev/null":                    CopyOpen, // root's, 0666
	}
	if os.Getuid() == 0 {
		delete(tests, mine) // root owns it then
	}
	for path, want := range tests {
		if got := probePart(t, shellFunctions+copyKindScript(path)); got != "rootcopykind="+want {
			t.Errorf("%s: %q; want %s", path, got, want)
		}
	}
}

// probePart runs a part of the probe in sh and gives what it printed.
func probePart(t *testing.T, script string) string {
	t.Helper()
	//nolint:gosec // G204: the probe's own script, for the test's own files.
	out, err := exec.CommandContext(t.Context(), "sh", "-c", script).Output()
	if err != nil {
		t.Errorf("sh: %v", err)
	}
	return strings.TrimSpace(string(out))
}

// The probe's part on the copy's folders, run in sh: it names the first
// that someone other than root may write, following a link to the folder it
// is, or root when there is none.
func TestFolderOpenScript(t *testing.T) {
	t.Parallel()
	mine := t.TempDir()
	toEtc := filepath.Join(t.TempDir(), "etc")
	if err := os.Symlink("/etc", toEtc); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		dirs []string
		want string
	}{
		{[]string{"/etc", "/"}, "root"},
		{[]string{toEtc}, "root"}, // the link itself is 777, the folder it leads to is not
		{[]string{"/etc", "/tmp", "/"}, "/tmp"},
		{[]string{mine, "/tmp"}, mine}, // the first open one
	}
	if os.Getuid() == 0 {
		tests = tests[:3] // root owns mine then
	}
	for _, tt := range tests {
		if got := probePart(
			t,
			shellFunctions+folderOpenScript(tt.dirs),
		); got != "rootcopydir="+tt.want {
			t.Errorf("%v: %q; want %s", tt.dirs, got, tt.want)
		}
	}
}

// The probe's part on setup's sshd drop-in, run in sh: it names the user and
// says whether sudo is there; in a folder of drop-ins it says yes for the
// user's own file, or the earlier shared file or sshd's main file whose
// Match line is exactly the user's, read as plain text, and no for another
// user's files or none.
func TestUnlinkProbe(t *testing.T) {
	t.Parallel()
	got := probePart(t, unlinkProbe)
	if !regexp.MustCompile(`^user=\S+\nunlink=(yes|no|unknown)\nsudo=(yes|no)$`).MatchString(got) {
		t.Errorf("printed %q", got)
	}
	me := strings.TrimPrefix(strings.SplitN(got, "\n", 2)[0], "user=")
	for name, files := range map[string]map[string]string{
		"yes, the user's own":               {"90-redit-" + me + ".conf": ""},
		"yes, the earlier one for the user": {"90-redit.conf": "Match User " + me + "\n"},
		"no, another user's": {
			"90-redit-someone-else.conf": "", "90-redit.conf": "Match User someone-else\n",
		},
		"no, a name that only begins the same": {"90-redit.conf": "Match User " + me + "x\n"},
		"no, a pattern":                        {"90-redit.conf": "Match User " + me[:len(me)-1] + ".\n"},
		"no, none":                             {},
	} {
		dir := t.TempDir()
		for file, text := range files {
			if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		want, _, _ := strings.Cut(name, ",")
		if got := probePart(
			t,
			unlinkProbeIn(dir, filepath.Join(dir, "sshd_config")),
		); !strings.Contains(
			got,
			"\nunlink="+want+"\n",
		) {
			t.Errorf("%s: printed %q", name, got)
		}
	}
}

// The probe and the install script's shell functions work with the system's
// own tools, GNU's on Linux and the BSDs' on macOS and FreeBSD (RD-52): a
// file's mode and owner, through a link with -L, its SHA-256 as Sum gives it,
// and base64 decoded.
func TestShellFunctions(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	if err := os.WriteFile(file, []byte("redit\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G302: a mode the umask would not give, which the test reads back.
	if err := os.Chmod(file, 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(file, filepath.Join(dir, "l")); err != nil {
		t.Fatal(err)
	}
	q := ShellQuote
	got := probePart(
		t,
		shellFunctions+"mode "+q(file)+"; owner "+q(file)+"; mode -L "+q(filepath.Join(dir, "l"))+
			"; sum "+q(file)+"; printf cmVkaXQ= | decode64; echo",
	)
	want := strings.Join(
		[]string{"640", strconv.Itoa(os.Getuid()), "640", Sum([]byte("redit\n")), "redit"},
		"\n",
	)
	if got != want {
		t.Errorf("printed %q\nwant %q", got, want)
	}
}

// runIn runs a script in sh with home as HOME, and gives what it printed.
func runIn(t *testing.T, home, script string) string {
	t.Helper()
	//nolint:gosec // G204: setup's own script, in the test's own home folder.
	cmd := exec.CommandContext(t.Context(), "sh", "-c", script)
	cmd.Env = append(os.Environ(), "HOME="+home)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("sh: %v: %s", err, out)
	}
	return string(out)
}

// setup's whole probe and install run in this system's sh with its own tools,
// GNU's or the BSDs' (RD-52): the probe's answer is read, with a startup file
// sent as base64; the install writes the key, redit and the startup file, and
// the probe then gives their checksums.
func TestProbeAndInstallHere(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	profile := []byte("export PATH=$PATH:/opt/bin\n")
	if err := os.WriteFile(filepath.Join(home, ".profile"), profile, 0o600); err != nil {
		t.Fatal(err)
	}
	probe, err := ProbeScript("pc")
	if err != nil {
		t.Fatal(err)
	}
	before, err := ParseProbe(runIn(t, home, probe))
	if err != nil {
		t.Fatalf("the probe's answer: %v", err)
	}
	if _, _, ok := ServerTarget(before.System, before.Machine); !ok || before.KeySum != "" ||
		!bytes.Equal(before.Startup[".profile"].Text, profile) {
		t.Errorf("probe %+v", before)
	}
	key, program := []byte("a key\n"), bytes.Repeat([]byte("redit"), 9000)
	newProfile := slices.Concat(profile, []byte("x\n"))
	install, err := InstallScript(Install{
		Name: "pc", MakeDir: true, Key: key, Redit: program,
		Startup: &StartupChange{File: ".profile", Text: newProfile, Was: Sum(profile)},
	})
	if err != nil {
		t.Fatal(err)
	}
	runIn(t, home, install)
	after, err := ParseProbe(runIn(t, home, probe))
	if err != nil {
		t.Fatalf("the probe's answer after: %v", err)
	}
	if after.KeySum != Sum(key) || after.ReditSum != Sum(program) ||
		after.Startup[".profile"].Sum != Sum(newProfile) ||
		after.ReditDir != DirPrivate {
		t.Errorf("after the install: %+v", after)
	}
}

// The key and redit are staged in a folder of the install's own, which no
// one else may change, so nothing planted beside them, such as a link at the
// names setup used before, takes the bytes; the folder is gone afterwards
// (RD-65.4, RD-85).
func TestInstallNotThroughALink(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	victims := t.TempDir()
	for _, folder := range []string{".local/bin", ".redit/keys"} {
		if err := os.MkdirAll(filepath.Join(home, folder), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	links := map[string]string{
		".local/bin/redit.new":   filepath.Join(victims, "program"),
		".redit/keys/pc.key.new": filepath.Join(victims, "key"),
	}
	for name, victim := range links {
		if err := os.WriteFile(victim, []byte("theirs\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(victim, filepath.Join(home, name)); err != nil {
			t.Fatal(err)
		}
	}
	key, program := []byte("a key\n"), []byte("redit\n")
	install, err := InstallScript(Install{Name: "pc", Key: key, Redit: program})
	if err != nil {
		t.Fatal(err)
	}
	runIn(t, home, install)
	for _, victim := range links {
		got, err := os.ReadFile(victim) //nolint:gosec // G304: the test's own file.
		if err != nil || string(got) != "theirs\n" {
			t.Errorf("%s holds %q, %v; written through the link", victim, got, err)
		}
	}
	for name, want := range map[string][]byte{".local/bin/redit": program, ".redit/keys/pc.key": key} {
		info, err := os.Lstat(filepath.Join(home, name))
		got, _ := os.ReadFile(filepath.Join(home, name)) //nolint:gosec // G304: as above.
		if err != nil || !info.Mode().IsRegular() || !bytes.Equal(got, want) {
			t.Errorf("%s: %v, %q; want a file of its own with the new content", name, err, got)
		}
	}
	if left, _ := filepath.Glob(filepath.Join(home, "*", "*", stagePrefix+"*")); len(left) != 0 {
		t.Errorf("staging folders left: %v", left)
	}
}

// decode's line makes its file only where nothing is: this system's sh
// refuses a link to a file and a link that leads nowhere, and writes nothing
// where either leads (RD-65.4).
func TestDecodeMakesOnlyNewFiles(t *testing.T) {
	t.Parallel()
	for _, dangling := range []bool{false, true} {
		dir := t.TempDir()
		victim := filepath.Join(dir, "victim")
		if !dangling {
			if err := os.WriteFile(victim, []byte("theirs\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		target := filepath.Join(dir, "target")
		if err := os.Symlink(victim, target); err != nil {
			t.Fatal(err)
		}
		var b strings.Builder
		b.WriteString(shellFunctions)
		decode(&b, ShellQuote(target), []byte("mine\n"))
		//nolint:gosec // G204: the test's own script.
		out, err := exec.CommandContext(t.Context(), "sh", "-c", b.String()).CombinedOutput()
		if err == nil {
			t.Errorf("dangling %v: the write through the link went ahead: %s", dangling, out)
		}
		got, readErr := os.ReadFile(victim) //nolint:gosec // G304: the test's own file.
		switch {
		case dangling && !errors.Is(readErr, fs.ErrNotExist):
			t.Errorf("a file was made where the dangling link leads: %q", got)
		case !dangling && string(got) != "theirs\n":
			t.Errorf("the file the link leads to holds %q", got)
		}
	}
}

// Someone who may write ~/.local/bin and renames the staging folder during
// the install, putting a folder of theirs under its name with a link at
// the name setup writes, gets neither the bytes nor the chmod: those go to
// the folder the install made, and the link's target keeps its mode
// (RD-85).
func TestInstallStagingSwapped(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	bin := filepath.Join(home, ".local", "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	victim := filepath.Join(t.TempDir(), "id_ed25519")
	if err := os.WriteFile(victim, []byte("secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	realBase64, err := exec.LookPath("base64")
	if err != nil {
		t.Skip("no base64 here")
	}
	// A base64 that, at the decode, swaps the staging folder as the
	// attacker would, then decodes as the real one does.
	tools := t.TempDir()
	fake := "#!/bin/sh\nin=$(cat)\nif [ \"$in\" = cmVkaXQ= ]; then printf redit; exit 0; fi\n" +
		"for d in \"$HOME\"/.local/bin/" + stagePrefix + "*; do mv \"$d\" \"$d.aside\"; mkdir \"$d\"; " +
		"ln -s '" + victim + "' \"$d/new\"; done\n" +
		"printf '%s\\n' \"$in\" | '" + realBase64 + "' \"$@\"\n"
	//nolint:gosec // G306: a program.
	if err = os.WriteFile(filepath.Join(tools, "base64"), []byte(fake), 0o700); err != nil {
		t.Fatal(err)
	}
	install, err := InstallScript(Install{Name: "pc", Redit: []byte("redit\n")})
	if err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G204: setup's own script, in the test's own home folder.
	cmd := exec.CommandContext(t.Context(), "sh", "-c", install)
	cmd.Env = append(
		os.Environ(),
		"HOME="+home,
		"PATH="+tools+string(os.PathListSeparator)+os.Getenv("PATH"),
	)
	_, _ = cmd.CombinedOutput() // the rmdir of the folder swapped in fails, which ends the script
	if info, statErr := os.Stat(victim); statErr != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("the link's target: %v, %v; want it 0600 as it was", info, statErr)
	}
	//nolint:gosec // G304: the test's own file.
	if got, _ := os.ReadFile(victim); string(got) != "secret\n" {
		t.Errorf("the link's target holds %q", got)
	}
	got, err := os.ReadFile(filepath.Join(bin, "redit")) //nolint:gosec // G304: as above.
	if err != nil || string(got) != "redit\n" {
		t.Errorf("redit holds %q, %v; want the install's own", got, err)
	}
}
