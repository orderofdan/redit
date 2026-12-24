package core

import (
	"bytes"
	"encoding/base64"
	"errors"
	"reflect"
	"strings"
	"testing"
)

const goodSum = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"

const goodAnswer = "\nredit-local setup probe\nmissing=\nsystem=Linux\nmachine=x86_64\nuid=1000\nhome=/home/bob\n" +
	"runuser=yes\nreditdir=private\nkey=none\nredit=" + goodSum + "\nrootcopy=none\nrootcopykind=none\nrootcopydir=root\nuser=bob\nunlink=no\nsudo=yes\nshell=/bin/bash\n" +
	"startup .bash_profile=none\nstartup .bash_login=unreadable\nstartup .profile=" + goodSum + "\n" +
	"text .profile=dGVzdA==\nstartup .zshenv=" + goodSum + "\ntext .zshenv=too-large\n" +
	"startup .config/fish/conf.d/redit.fish=none\n"

func TestParseProbe(t *testing.T) {
	t.Parallel()
	want := Probe{
		System:       "Linux",
		Machine:      "x86_64",
		UID:          1000,
		Home:         "/home/bob",
		RunUser:      true,
		ReditDir:     DirPrivate,
		ReditSum:     goodSum,
		RootCopyKind: CopyNone,
		Shell:        "/bin/bash",
		User:         "bob",
		Unlink:       UnlinkNo,
		Sudo:         true,
		Startup: map[string]StartupFile{
			".bash_profile":                  {},
			".bash_login":                    {Sum: SumUnreadable},
			".profile":                       {Sum: goodSum, Text: []byte("test")},
			".zshenv":                        {Sum: goodSum, TooLarge: true},
			".config/fish/conf.d/redit.fish": {},
		},
	}
	for name, answer := range map[string]string{
		"plain":                         goodAnswer,
		"a greeting before":             "Welcome to web1!\nhome=/elsewhere\n" + goodAnswer,
		"a greeting without line break": "Welcome" + goodAnswer,
		"CRLF":                          strings.ReplaceAll(goodAnswer, "\n", "\r\n"),
		"a fake marker before":          "\nredit-local setup probe\nhome=/tmp/evil\nkey=" + goodSum + "\n" + goodAnswer,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got, err := ParseProbe(answer); err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, %v", got, err)
			}
		})
	}
	missing, err := ParseProbe(
		strings.Replace(goodAnswer, "missing=", "missing= sha256sum base64", 1),
	)
	wantMissing := Probe{
		Missing: []string{"sha256sum", "base64"},
		System:  "Linux",
		Machine: "x86_64",
	}
	if err != nil || !reflect.DeepEqual(missing, wantMissing) {
		t.Errorf("missing commands: %+v, %v", missing, err)
	}
	changed, err := ParseProbe(strings.Replace(goodAnswer, "dGVzdA==", "dGVzdHM=", 1))
	if err != nil || changed.Startup[".profile"].Sum != SumUnreadable ||
		changed.Startup[".profile"].Text != nil {
		t.Errorf(
			"a startup file that changed while the probe read it: %+v, %v",
			changed.Startup[".profile"],
			err,
		)
	}
	unwritable, err := ParseProbe(
		strings.Replace(
			goodAnswer,
			"startup .bash_profile=none",
			"startup .bash_profile=unwritable",
			1,
		),
	)
	if err != nil || unwritable.Startup[".bash_profile"].Sum != SumUnwritable {
		t.Errorf("an unwritable startup file: %+v, %v", unwritable.Startup[".bash_profile"], err)
	}
	unreadable, err := ParseProbe(strings.Replace(goodAnswer, "key=none", "key=unreadable", 1))
	if err != nil || unreadable.KeySum != SumUnreadable {
		t.Errorf("an unreadable key: %+v, %v", unreadable, err)
	}
}

func TestParseProbeRefuses(t *testing.T) {
	t.Parallel()
	for name, broken := range map[string]string{
		"no marker":       strings.Replace(goodAnswer, "redit-local setup probe", "", 1),
		"no uid":          strings.Replace(goodAnswer, "uid=1000", "uid=", 1),
		"relative home":   strings.Replace(goodAnswer, "home=/home/bob", "home=bob", 1),
		"no system":       strings.Replace(goodAnswer, "system=Linux", "", 1),
		"bad runuser":     strings.Replace(goodAnswer, "runuser=yes", "runuser=maybe", 1),
		"bad reditdir":    strings.Replace(goodAnswer, "reditdir=private", "reditdir=", 1),
		"bad checksum":    strings.Replace(goodAnswer, "key=none", "key=", 1),
		"short checksum":  strings.Replace(goodAnswer, goodSum, "abc", 1),
		"no startup line": strings.Replace(goodAnswer, "startup .bash_profile=none\n", "", 1),
		"text not base64": strings.Replace(goodAnswer, "dGVzdA==", "!", 1),
		"no text":         strings.Replace(goodAnswer, "text .profile=dGVzdA==\n", "", 1),
		"empty":           "",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := ParseProbe(broken); !errors.Is(err, ErrProbe) {
				t.Errorf("%v, want ErrProbe", err)
			}
		})
	}
}

func TestSocketDir(t *testing.T) {
	t.Parallel()
	if got := SocketDir(
		Probe{UID: 1000, Home: "/home/bob", RunUser: true},
	); got != "/run/user/1000" {
		t.Errorf("with /run/user: %s", got)
	}
	if got := SocketDir(Probe{UID: 1000, Home: "/home/bob"}); got != "/home/bob/.redit" {
		t.Errorf("without /run/user: %s", got)
	}
}

func TestSum(t *testing.T) {
	t.Parallel()
	if Sum([]byte("test")) != goodSum {
		t.Errorf("Sum = %s", Sum([]byte("test")))
	}
}

// A name that ComputerName could not have given never reaches a script.
func TestScriptsRefuseNames(t *testing.T) {
	t.Parallel()
	for _, name := range []string{`x"; rm -rf ~; "`, "", "-pc", "PC", "a/b"} {
		if _, err := ProbeScript(name); !errors.Is(err, ErrBadName) {
			t.Errorf("ProbeScript(%q): %v", name, err)
		}
		if _, err := InstallScript(Install{Name: name}); !errors.Is(err, ErrBadName) {
			t.Errorf("InstallScript(%q): %v", name, err)
		}
	}
}

// The install script checks each file is as the probe saw it, carries it as
// base64 lines that decode to it, writes it under a new name, renames it, and
// ends with the probe.
func TestInstallScript(t *testing.T) {
	t.Parallel()
	program := bytes.Repeat([]byte{0, 1, 2, 250}, 100)
	script, err := InstallScript(
		Install{Name: "pc", MakeDir: true, Key: []byte("ab\n"), Redit: program, ReditWas: goodSum},
	)
	if err != nil {
		t.Fatal(err)
	}
	probe, _ := ProbeScript("pc")
	for _, want := range []string{
		"set -eu\nwriting=\ncopied=\nstage=\nstagekey=\nstageredit=\ncleanup() {\n" +
			`if [ -n "$stagekey" ]; then rm -rf "$stagekey"; fi` + "\n" + `if [ -n "$stageredit" ]; then rm -rf "$stageredit"; fi`,
		"trap cleanup EXIT",
		"trap 'exit 1' HUP INT TERM",
		`unchanged "$HOME/.redit/keys/pc.key" none` + "\n" + `unchanged "$HOME/.local/bin/redit" ` + goodSum + "\n" +
			`(umask 077; mkdir -p "$HOME/.redit/keys")` + "\n" + `chmod 700 "$HOME/.redit" "$HOME/.redit/keys"`,
		`stagekey=$(mktemp -d "$HOME/.redit/keys/.redit-setup.XXXXXX")` + "\n" +
			`(cd "$stagekey" && [ "$(owner .)" = "$(id -u)" ] && [ "$(mode .)" = 700 ] && ` +
			`(set -C; umask 077; decode64 > new) && chmod 600 new && mv -f new "$HOME/.redit/keys/pc.key") ` +
			`<<'REDIT_END_OF_FILE'`,
		`rmdir "$stagekey"` + "\nstagekey=\n",
		`stageredit=$(mktemp -d "$HOME/.local/bin/.redit-setup.XXXXXX")`,
		`chmod 755 new && mv -f new "$HOME/.local/bin/redit") <<'REDIT_END_OF_FILE'`,
		"trap - EXIT HUP INT TERM\n}\n" + probe,
	} {
		if !strings.Contains(script, want) {
			t.Errorf("the script lacks %q", want)
		}
	}
	_, rest, _ := strings.Cut(script, `"$HOME/.local/bin/redit") <<'REDIT_END_OF_FILE'`+"\n")
	text, _, _ := strings.Cut(rest, "REDIT_END_OF_FILE")
	for line := range strings.Lines(text) {
		if len(line) > 77 {
			t.Errorf("a base64 line of %d characters", len(line))
		}
	}
	if decoded, err := base64.StdEncoding.DecodeString(
		strings.ReplaceAll(text, "\n", ""),
	); err != nil ||
		!bytes.Equal(decoded, program) {
		t.Errorf("the program does not decode back: %v", err)
	}
	if only, _ := InstallScript(
		Install{Name: "pc"},
	); strings.Contains(only, "decode64 >") ||
		strings.Contains(only, "chmod 700") {
		t.Error("nothing to install still changed something")
	}
}

// A startup file is checked as the probe saw it, decoded and checked in a
// private folder of the run's own in ~/.redit, copied there, written over in
// place with cat and synced, with its folder made first for fish; the
// cleanup puts the copy back or keeps and names it.
func TestInstallScriptStartup(t *testing.T) {
	t.Parallel()
	text := []byte("export EDITOR=/home/u/.local/bin/redit\n")
	script, err := InstallScript(Install{
		Name:    "pc",
		Startup: &StartupChange{File: ".config/fish/conf.d/redit.fish", Text: text, Was: goodSum},
	})
	if err != nil {
		t.Fatal(err)
	}
	file := `"$HOME/.config/fish/conf.d/redit.fish"`
	for _, want := range []string{
		`unchanged ` + file + ` ` + goodSum,
		`stage=$(mktemp -d "$HOME/.redit/startup.XXXXXX")`,
		`mkdir -p "$HOME/.config/fish/conf.d"`,
		`(set -C; umask 077; decode64 > "$stage/new") <<'REDIT_END_OF_FILE'` + "\n" +
			base64.StdEncoding.EncodeToString(text) + "\nREDIT_END_OF_FILE\n",
		`if [ "$(sum "$stage/new")" != ` + Sum(text) + ` ]`,
		`if [ -e ` + file + ` ]; then cat ` + file + ` > "$stage/old"; copied=yes; fi` + "\n" +
			`unchanged "$stage/old" ` + goodSum + "\n",
		"writing=" + file + "\ncat \"$stage/new\" > " + file + "\nsync " + file + " 2>/dev/null || sync\nwriting=\n",
		`echo "redit-local setup: kept $stage/old" >&2; exit 5`,
	} {
		if !strings.Contains(script, want) {
			t.Errorf("the script lacks %q", want)
		}
	}
	if strings.Contains(script, "mv -f") {
		t.Error("a startup file was renamed into place")
	}
}

// The copy of redit only root may change is read as the other checksums
// are: a sum, none, or unreadable, and an answer without the line, which
// the real probe always prints, is not read.
func TestParseProbeRootCopy(t *testing.T) {
	t.Parallel()
	for line, want := range map[string]string{
		"rootcopy=" + goodSum + "\n": goodSum,
		"rootcopy=unreadable\n":      SumUnreadable,
		"rootcopy=none\n":            "",
	} {
		p, err := ParseProbe(strings.Replace(goodAnswer, "rootcopy=none\n", line, 1))
		if err != nil || p.RootCopySum != want {
			t.Errorf("%q: %q, %v; want %q", line, p.RootCopySum, err, want)
		}
	}
	if _, err := ParseProbe(
		strings.Replace(goodAnswer, "rootcopy=none\n", "", 1),
	); !errors.Is(
		err,
		ErrProbe,
	) {
		t.Errorf("an answer without the line: %v", err)
	}
}

// What the copy of redit only root may change is, is read as one of its
// kinds; an answer without it, or with another, is not read.
func TestParseProbeRootCopyKind(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{CopyNone, CopyLink, CopyNotRoot, CopyOpen, CopyRoot} {
		p, err := ParseProbe(
			strings.Replace(goodAnswer, "rootcopykind=none", "rootcopykind="+kind, 1),
		)
		if err != nil || p.RootCopyKind != kind {
			t.Errorf("%s: %q, %v", kind, p.RootCopyKind, err)
		}
	}
	for name, instead := range map[string]string{"without it": "", "another kind": "rootcopykind=yes\n"} {
		if _, err := ParseProbe(
			strings.Replace(goodAnswer, "rootcopykind=none\n", instead, 1),
		); !errors.Is(
			err,
			ErrProbe,
		) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// The first folder on the copy's way that others than root may write is
// read from the probe; an answer without it, or with another folder, is not
// read.
func TestParseProbeRootCopyDir(t *testing.T) {
	t.Parallel()
	for value, want := range map[string]string{"/usr/local": "/usr/local", "/": "/", "root": ""} {
		p, err := ParseProbe(
			strings.Replace(goodAnswer, "rootcopydir=root", "rootcopydir="+value, 1),
		)
		if err != nil || p.RootCopyOpenDir != want {
			t.Errorf("%s: %q, %v", value, p.RootCopyOpenDir, err)
		}
	}
	for name, instead := range map[string]string{"without it": "", "another folder": "rootcopydir=/home\n"} {
		if _, err := ParseProbe(
			strings.Replace(
				goodAnswer,
				"rootcopydir=root\nuser=bob\nunlink=no\nsudo=yes\n",
				instead,
				1,
			),
		); !errors.Is(
			err,
			ErrProbe,
		) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// The probe says the user's name, whether setup's sshd drop-in is there, and
// whether the server has sudo; an answer without them, or with a value it
// never gives, is not read.
func TestParseProbeUnlink(t *testing.T) {
	t.Parallel()
	for _, unlink := range []string{UnlinkYes, UnlinkNo, UnlinkUnknown} {
		p, err := ParseProbe(strings.Replace(goodAnswer, "unlink=no", "unlink="+unlink, 1))
		if err != nil || p.Unlink != unlink {
			t.Errorf("%s: %q, %v", unlink, p.Unlink, err)
		}
	}
	if p, err := ParseProbe(
		strings.Replace(goodAnswer, "sudo=yes", "sudo=no", 1),
	); err != nil ||
		p.Sudo {
		t.Errorf("no sudo: %v, %v", p.Sudo, err)
	}
	for name, change := range map[string][2]string{
		"no user line":  {"user=bob\n", ""},
		"another value": {"unlink=no", "unlink=maybe"},
		"no sudo line":  {"sudo=yes\n", ""},
	} {
		if _, err := ParseProbe(
			strings.Replace(goodAnswer, change[0], change[1], 1),
		); !errors.Is(
			err,
			ErrProbe,
		) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
