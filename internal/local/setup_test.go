package local

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

var testProgram = []byte("redit for x86_64")

const forward = "RemoteForward /run/user/1000/redit-pc.sock 127.0.0.1:23348"

// aSetup is a setup with a key file and SSH config in temporary folders, a
// resolver that reports the forward when the config holds setup's line, as
// ssh -G would, and the answers given.
type aSetup struct {
	*Setup
	server   *scripted
	out, err *strings.Builder
}

// answering gives setup the answers to its questions and program as the
// redit it installs, and gives what it will say and the problems it will
// report.
func (s *Setup) answering(answers string, program []byte) (out, errs *strings.Builder) {
	out, errs = &strings.Builder{}, &strings.Builder{}
	s.Answers = bufio.NewReader(strings.NewReader(answers))
	s.Out, s.Errors = out, errs
	s.reditFor = func(string, string) ([]byte, error) { return program, nil }
	return out, errs
}

func newSetup(t *testing.T, answers string, server *scripted) aSetup {
	t.Helper()
	dir := t.TempDir()
	s := aSetup{server: server, Setup: &Setup{
		Host: "web1", Name: "pc", Port: 23348, KeyFile: filepath.Join(dir, "redit", "key"),
		ConfigFile: filepath.Join(dir, ".ssh", "config"), Server: server,
	}}
	s.out, s.err = s.answering(answers, testProgram)
	s.Resolve = func(context.Context, string) (string, error) {
		config, err := readTestFile(s.ConfigFile)
		if strings.Contains(string(config), forward) {
			return "\nuser bob\nremoteforward /run/user/1000/redit-pc.sock [127.0.0.1]:23348\n", err
		}
		return "\nuser bob\n", err
	}
	return s
}

// keyText makes this computer's key and web1's own, and gives web1's as the
// server would hold it (RD-67).
func (s aSetup) keyText(t *testing.T) []byte {
	t.Helper()
	if _, err := CreateKey(s.KeyFile); err != nil {
		t.Fatal(err)
	}
	key := make([]byte, proto.KeySize)
	key[0] = 1
	if err := writeServerKey(serverKeysFolder(s.KeyFile), "web1", key); err != nil {
		t.Fatal(err)
	}
	return []byte(proto.KeyText(key))
}

// serverKeyText is web1's own key as the server holds it, which keyText made.
func (s aSetup) serverKeyText(t *testing.T) []byte {
	t.Helper()
	key, _, err := findServerKey(serverKeysFolder(s.KeyFile), "web1")
	if err != nil || key == nil {
		t.Fatalf("web1's key: %v", err)
	}
	return []byte(proto.KeyText(key))
}

// onceWritten makes ssh -G answer as check does once setup's lines are in the
// config, and before that, when setup looks for a forward elsewhere, find none.
func (s *Setup) onceWritten(check func(context.Context, string) (string, error)) {
	s.Resolve = func(ctx context.Context, host string) (string, error) {
		if config, _ := readTestFile(s.ConfigFile); !core.HasHostBlock(string(config), host) {
			return "\nuser bob\n", nil
		}
		return check(ctx, host)
	}
}

// config writes the SSH config the setup starts from.
func (s aSetup) config(t *testing.T, text string) {
	t.Helper()
	writeFiles(t, map[string]string{s.ConfigFile: text})
}

func TestSetupBadHost(t *testing.T) {
	t.Parallel()
	s := newSetup(t, "", &scripted{})
	s.Host = "bob@web1"
	if s.Run(t.Context()) != exitFailed || s.err.String() != output.BadHost("bob@web1")+"\n" ||
		len(s.server.scripts) != 0 {
		t.Errorf("errors %q, %d scripts", s.err, len(s.server.scripts))
	}
}

// Declining the key ends setup with nothing changed.
func TestSetupNoKey(t *testing.T) {
	t.Parallel()
	s := newSetup(t, "n\n", &scripted{})
	if s.Run(t.Context()) != exitFailed {
		t.Error("setup went on without a key")
	}
	want := output.ChangeCreateKey(
		s.KeyFile,
	) + "\n" + output.Ask() + "\n" + output.SetupNothingAgreed(
		"web1",
	) + "\n"
	if s.out.String() != want || len(s.server.scripts) != 0 {
		t.Errorf("said %q, %d scripts", s.out, len(s.server.scripts))
	}
	if _, err := os.Stat(s.KeyFile); err == nil {
		t.Error("a key was made")
	}
}

// A key that cannot be used is replaced only after asking.
func TestSetupBrokenKey(t *testing.T) {
	t.Parallel()
	s := newSetup(t, "y\n", &scripted{err: errors.New("stop after the key")})
	writeFiles(t, map[string]string{s.KeyFile: "not a key"})
	s.Run(t.Context())
	if !strings.HasPrefix(s.out.String(), output.ChangeReplaceLocalKey(s.KeyFile)+"\n") {
		t.Errorf("said %q", s.out)
	}
	if _, err := ReadKey(s.KeyFile); err != nil {
		t.Errorf("the new key: %v", err)
	}
}

// A key other users can read is made private after asking, and stays the
// same key, so no server needs setup again (owner, 2026-12-21).
func TestSetupSharedKey(t *testing.T) {
	t.Parallel()
	s := newSetup(t, "y\n", &scripted{err: errors.New("stop after the key")})
	key := strings.Repeat("ab", proto.KeySize)
	writeKeyFile(t, s.KeyFile, key+"\n")
	shareWithOthers(t, s.KeyFile)
	s.Run(t.Context())
	if !strings.HasPrefix(s.out.String(), output.ChangeMakeKeyPrivate(s.KeyFile)+"\n") {
		t.Errorf("said %q", s.out)
	}
	if got, err := ReadKey(s.KeyFile); err != nil || hex.EncodeToString(got) != key {
		t.Errorf("the key after: %x, %v; want the same key, private", got, err)
	}
}

// A server and config already set up need nothing, and nothing is asked;
// a check, redit-local doctor HOST, says the server is ready. Setup's lines
// there that ssh ignores make setup end with that problem; a check leaves it
// to doctor's look at the forward, and an ssh -G that fails to other checks
// (RD-95).
func TestSetupUnchanged(t *testing.T) {
	t.Parallel()
	ready := output.DoctorUnlink(
		"web1",
		"bob",
		core.UnlinkYes,
		true,
	) + "\n" + output.DoctorServerReady(
		"web1",
	) + "\n"
	for _, tt := range []struct {
		name      string
		check     bool
		resolved  string // what ssh -G prints; "" keeps the usual answer
		resolveOK bool
		status    int
		out, errs string
	}{
		{"set up", false, "", true, exitOK, output.SetupUnchanged("web1") + "\n", ""},
		{"set up, a check", true, "", true, exitOK, ready, ""},
		{"lines ignored", false, "\nuser bob\n", true, exitFailed, "", "ignored"},
		{"lines ignored, a check", true, "\nuser bob\n", true, exitOK, ready, ""},
		{"ssh -G fails", false, "\n", false, exitOK, output.SetupUnchanged("web1") + "\n", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newSetup(t, "", &scripted{})
			s.Check = tt.check
			key := s.keyText(t)
			s.server.answers = []string{
				probeAnswer(core.Sum(key), core.Sum(testProgram), core.DirPrivate),
			}
			config, _, _ := core.SetHostBlock("", "web1", []string{forward}, false)
			s.config(t, config)
			if tt.resolved != "" {
				s.Resolve = func(context.Context, string) (string, error) {
					if !tt.resolveOK {
						return "", errors.New("ssh: no such config")
					}
					return tt.resolved, nil
				}
			}
			errs := tt.errs
			if errs == "ignored" {
				errs = output.ConfigBlockIgnored(s.ConfigFile, "web1") + "\n"
			}
			if got := s.Run(t.Context()); got != tt.status || s.out.String() != tt.out ||
				s.err.String() != errs || len(s.server.scripts) != 1 {
				t.Errorf(
					"status %d, said %q, errors %q, %d scripts",
					got,
					s.out,
					s.err,
					len(s.server.scripts),
				)
			}
		})
	}
}

// A /usr/local/bin/redit that differs is said after setup's last line, when
// redit there is the one this redit-local installs, and setup still ends as
// it would; it is not said when the user declined to install redit, nor
// after the user stopped at a question. One that is a link is said whatever
// redit there is.
func TestSetupRootCopy(t *testing.T) {
	t.Parallel()
	installed := "/home/bob/.local/bin/redit"
	stale := output.RootCopyStale("web1", installed)
	unsafe := output.RootCopyUnsafe("web1", core.CopyLink, installed)
	open := output.RootCopyFolderOpen("web1", "/usr/local")
	tests := []struct {
		name, input, reditSum, dir, kind string
		stopAt                           int
		want                             string
		openDir                          string // the first folder on its way others may write
	}{
		{
			"redit there is this one",
			"",
			core.Sum(testProgram),
			core.DirPrivate,
			core.CopyRoot,
			0,
			stale,
			"",
		},
		{"redit there declined", "n\n", "", core.DirPrivate, core.CopyRoot, 0, "", ""},
		// redit is right, and setup stops at the question before.
		{
			"stopped at a question",
			"",
			core.Sum(testProgram),
			core.DirOpen,
			core.CopyRoot,
			1,
			"",
			"",
		},
		// A copy others could change is said even when redit there is not this one.
		{"a link, redit declined", "n\n", "", core.DirPrivate, core.CopyLink, 0, unsafe, ""},
		// An open folder on its way is said before a stale copy, and only with a copy there.
		{
			"an open folder",
			"",
			core.Sum(testProgram),
			core.DirPrivate,
			core.CopyRoot,
			0,
			open,
			"/usr/local",
		},
		{
			"an open folder, no copy",
			"",
			core.Sum(testProgram),
			core.DirPrivate,
			core.CopyNone,
			0,
			"",
			"/usr/local",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newSetup(t, tt.input, &scripted{})
			key := s.keyText(t)
			answer := probeAnswer(core.Sum(key), tt.reditSum, tt.dir)
			if tt.kind != core.CopyNone { // the probe gives no checksum for no copy
				answer = strings.Replace(
					answer,
					"rootcopy=none",
					"rootcopy="+core.Sum([]byte("old")),
					1,
				)
			}
			answer = strings.Replace(answer, "rootcopykind=none", "rootcopykind="+tt.kind, 1)
			if tt.openDir != "" {
				answer = strings.Replace(answer, "rootcopydir=root", "rootcopydir="+tt.openDir, 1)
			}
			s.server.answers = []string{answer}
			config, _, _ := core.SetHostBlock("", "web1", []string{forward}, false)
			s.config(t, config)
			ctx := t.Context()
			if tt.stopAt > 0 {
				ctx = stopAtQuestion(t, s, tt.stopAt)
			}
			status := s.Run(ctx)
			said := s.out.String()
			for _, line := range []string{stale, unsafe, open} {
				if strings.Contains(said, line) != (line == tt.want) {
					t.Errorf("said %q; want only %q of the root copy's lines", said, tt.want)
				}
			}
			if tt.want != "" && !strings.HasSuffix(said, "\n"+tt.want+"\n") {
				t.Errorf("status %d, said %q; want the line after the last one", status, said)
			}
			if tt.name == "redit there is this one" &&
				(status != exitOK || said != output.SetupUnchanged("web1")+"\n"+stale+"\n") {
				t.Errorf("status %d, said %q", status, said)
			}
		})
	}
}

// setup sets VISUAL and EDITOR in the login shell's startup file when it
// needs it and the user agrees: a new block, or setup's old one replaced,
// written by the install script, which the probe after must show. Where it
// cannot offer it, it says why, asks nothing about it, and goes on: also
// when redit will not be there, or ~/.redit stays open to others.
func TestSetupStartup(t *testing.T) {
	t.Parallel()
	redit := "/home/bob/.local/bin/redit"
	profile, _ := core.ProfileFor("/bin/bash", func(string) bool { return false }, redit)
	block, _, _ := core.SetProfileBlock("", profile)
	old := strings.Replace(block, "export EDITOR="+redit, "export EDITOR=/old", 1)
	ask := func(change string) []string { return []string{change, output.Ask()} }
	newBlock := ask(output.ChangeStartup("web1", ".profile", profile.Lines, false))
	unchanged := output.SetupUnchanged("web1")
	tests := []struct {
		name, shell, text, answers string
		noRedit, open              bool
		want                       []string // what setup says, in order
		wantInstall                bool
	}{
		{
			name: "a new block", shell: "/bin/bash", answers: "y\n", wantInstall: true,
			want: append(newBlock, output.SetupDone("web1", false)),
		},
		{
			name: "declined", shell: "/bin/bash", text: "umask 022\n", answers: "n\n",
			want: append(newBlock, output.SetupNothingAgreed("web1")),
		},
		{
			name:        "setup's old block",
			shell:       "/bin/bash",
			text:        "a\n\n" + old,
			answers:     "y\n",
			wantInstall: true,
			want: append(
				ask(output.ChangeStartup("web1", ".profile", profile.Lines, true)),
				output.SetupDone("web1", false),
			),
		},
		{name: "redit declined", shell: "/bin/bash", noRedit: true, answers: "n\n", want: append(
			ask(output.ChangeInstallRedit("web1", "x86_64", false)),
			output.StartupNoRedit("web1"), output.SetupNothingAgreed("web1"))},
		{name: "~/.redit left open", shell: "/bin/bash", open: true, answers: "n\n", want: append(
			ask(
				output.ChangePrivateDir("web1"),
			),
			output.StartupDirOpen("web1"),
			output.SetupNothingAgreed("web1"),
		)},
		{
			name: "an unknown shell", shell: "/bin/tcsh",
			want: []string{output.StartupUnknownShell("web1", "/bin/tcsh", redit), unchanged},
		},
		{
			name: "unreadable", shell: "/bin/bash", text: unreadableProfile,
			want: []string{output.StartupUnreadable("web1", ".profile", redit), unchanged},
		},
		{
			name: "unwritable", shell: "/bin/bash", text: unwritableProfile,
			want: []string{output.StartupUnwritable("web1", ".profile", redit), unchanged},
		},
		{
			name: "too large", shell: "/bin/bash", text: tooLargeProfile,
			want: []string{output.StartupTooLarge("web1", ".profile", "256 KiB", redit), unchanged},
		},
		{
			name: "a broken block", shell: "/bin/bash", text: block + block,
			want: []string{output.StartupBrokenBlock("web1", ".profile"), unchanged},
		},
		{
			name: "a NUL byte", shell: "/bin/bash", text: "a\x00b",
			want: []string{output.StartupNotPlainText("web1", ".profile"), unchanged},
		},
		{
			name: "Windows line endings", shell: "/bin/bash", text: "umask 022\r\n",
			want: []string{output.StartupNotPlainText("web1", ".profile"), unchanged},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newSetup(t, tt.answers, &scripted{})
			key := s.keyText(t)
			reditSum, dir := core.Sum(testProgram), core.DirPrivate
			if tt.noRedit {
				reditSum = ""
			}
			if tt.open {
				dir = core.DirOpen
			}
			done := probeAnswer(core.Sum(key), reditSum, dir)
			before := strings.Replace(done, startupLines("/home/bob"), startupAnswer(tt.text), 1)
			before = strings.Replace(before, "shell=/bin/bash", "shell="+tt.shell, 1)
			written, _, _ := core.SetProfileBlock(tt.text, profile)
			after := strings.Replace(done, startupLines("/home/bob"), startupAnswer(written), 1)
			s.server.answers = []string{before, after}
			config, _, _ := core.SetHostBlock("", "web1", []string{forward}, false)
			s.config(t, config)
			s.Run(t.Context())
			if want := strings.Join(tt.want, "\n") + "\n"; s.out.String() != want {
				t.Errorf("said %q, errors %q; want %q", s.out, s.err, want)
			}
			was := "none"
			if tt.text != "" {
				was = core.Sum([]byte(tt.text))
			}
			installed := len(s.server.scripts) == 2 &&
				strings.Contains(s.server.scripts[1], `cat "$stage/new" > "$HOME/.profile"`) &&
				strings.Contains(s.server.scripts[1], `unchanged "$HOME/.profile" `+was+"\n")
			if installed != tt.wantInstall {
				t.Errorf(
					"installed %v as the probe saw it, %d scripts",
					installed,
					len(s.server.scripts),
				)
			}
		})
	}
}

// Each pattern of answers makes exactly the agreed changes: the install
// script holds only the agreed parts, the config is written only when
// agreed, and the status and last line say whether all, some or none were
// made. A missing ~/.redit is no question of its own; an open one is.
func TestSetupAgreesInPart(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, dir, answers  string
		makeDir, redit, key bool
		config, partial     bool
	}{
		{"all", core.DirMissing, "y\ny\ny\n", false, true, true, true, false},
		{"none", core.DirMissing, "n\nn\nn\n", false, false, false, false, false},
		{"redit only", core.DirMissing, "y\nn\nn\n", false, true, false, false, true},
		{"key only", core.DirMissing, "n\ny\nn\n", false, false, true, false, true},
		{"config only", core.DirMissing, "n\nn\ny\n", false, false, false, true, true},
		{"the end of the input", core.DirMissing, "y\n", false, true, false, false, true},
		{"an open folder kept open", core.DirOpen, "n\ny\ny\n", false, true, false, true, true},
		{
			"an open folder made private",
			core.DirOpen,
			"y\nn\nn\nn\n",
			true,
			false,
			false,
			false,
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := newSetup(t, tt.answers, &scripted{})
			key := s.keyText(t)
			in := core.Install{Name: "pc", MakeDir: tt.makeDir}
			if tt.redit {
				in.Redit = testProgram
			}
			if tt.key {
				in.Key = key
			}
			after := probeAnswer(core.Sum(in.Key), core.Sum(in.Redit), core.DirPrivate)
			s.server.answers = []string{probeAnswer("", "", tt.dir), after}
			status := s.Run(t.Context())
			checkAgreed(t, s, tt.makeDir || tt.redit || tt.key, in, tt.config)
			questions := 3
			switch {
			case tt.dir == core.DirOpen && tt.makeDir:
				questions = 4
			case tt.dir == core.DirOpen: // no key into a folder kept open (RD-65.4)
				if !strings.Contains(s.out.String(), output.KeyDirOpen("web1")+"\n") {
					t.Errorf("did not say the key was skipped: %q", s.out)
				}
			}
			last, wantStatus := output.SetupDone("web1", false), exitOK
			switch {
			case !tt.makeDir && !tt.redit && !tt.key && !tt.config:
				last, wantStatus = output.SetupNothingAgreed("web1"), exitFailed
			case tt.partial:
				last = output.SetupPartly("web1")
			}
			if status != wantStatus || !strings.HasSuffix(s.out.String(), last+"\n") ||
				strings.Count(s.out.String(), "Change: ") != questions {
				t.Errorf("status %d, said %q, errors %q", status, s.out, s.err)
			}
		})
	}
}

// checkAgreed checks the install script sent, if any, and the config.
func checkAgreed(t *testing.T, s aSetup, installed bool, in core.Install, config bool) {
	t.Helper()
	if installed {
		want, _ := core.InstallScript(in)
		if len(s.server.scripts) != 2 || s.server.scripts[1] != want {
			t.Errorf("%d scripts; the install is not the agreed one", len(s.server.scripts))
		}
	} else if len(s.server.scripts) != 1 {
		t.Errorf("%d scripts, want only the probe", len(s.server.scripts))
	}
	written, _ := readTestFile(s.ConfigFile)
	if strings.Contains(string(written), forward) != config {
		t.Errorf("the config holds %q", written)
	}
}

// A key of the same name that differs is named as another computer's, and an
// open ~/.redit is a change of its own, asked first, as the key goes there
// only once it is private.
func TestSetupOtherKeyOpenDir(t *testing.T) {
	t.Parallel()
	other := core.Sum([]byte("another computer's key\n"))
	s := newSetup(
		t,
		"y\n",
		&scripted{answers: []string{probeAnswer(other, core.Sum(testProgram), core.DirOpen)}},
	)
	s.keyText(t)
	s.Run(t.Context())
	for _, change := range []string{
		output.ChangePrivateDir("web1"), output.ChangeReplaceKey("web1", ".redit/keys/pc.key"),
	} {
		if !strings.Contains(s.out.String(), change+"\n") {
			t.Errorf("did not say %q in %q", change, s.out)
		}
	}
}

// stopAtQuestion makes setup answer yes to each question until the stopAt
// one, and stop there, as Ctrl+C does; it gives the context to run it with.
func stopAtQuestion(t *testing.T, s aSetup, stopAt int) context.Context {
	t.Helper()
	answers, typed := io.Pipe()
	t.Cleanup(func() { _ = typed.Close() })
	s.Answers = bufio.NewReader(answers)
	ctx, cancel := context.WithCancel(t.Context())
	asked := 0
	s.Out = writerFunc(func(p []byte) (int, error) {
		if strings.Contains(string(p), output.Ask()) {
			asked++
			if asked == stopAt {
				cancel()
			} else {
				go func() { _, _ = typed.Write([]byte("y\n")) }()
			}
		}
		return s.out.Write(p)
	})
	return ctx
}

// Ctrl+C at a question stops setup with nothing changed: at the key's
// question no key is made, and after a change was agreed nothing is sent.
func TestSetupStoppedAtQuestion(t *testing.T) {
	t.Parallel()
	for _, stopAt := range []int{1, 2} {
		t.Run("at question "+strconv.Itoa(stopAt), func(t *testing.T) {
			t.Parallel()
			// With a login shell setup does not know, a Skipped line would follow
			// a stop if setup went on looking.
			probe := strings.Replace(
				probeAnswer("", "", core.DirMissing),
				"shell=/bin/bash",
				"shell=/bin/tcsh",
				1,
			)
			s := newSetup(t, "", &scripted{answers: []string{probe}})
			if s.Run(stopAtQuestion(t, s, stopAt)) != exitFailed ||
				!strings.HasSuffix(s.out.String(), output.SetupStopped("web1")+"\n") ||
				strings.Contains(s.out.String(), "Skipped: ") {
				t.Errorf("said %q, errors %q", s.out, s.err)
			}
			if stopAt == 1 {
				if _, err := os.Stat(s.KeyFile); err == nil {
					t.Error("a key was made")
				}
			} else if len(s.server.scripts) != 1 {
				t.Errorf("%d scripts, want only the probe", len(s.server.scripts))
			}
		})
	}
}

// watchedReader is answers that record whether a read is going on.
type watchedReader struct {
	answers io.Reader
	reading atomic.Bool
}

func (w *watchedReader) Read(p []byte) (int, error) {
	w.reading.Store(true)
	defer w.reading.Store(false)
	return w.answers.Read(p)
}

// watching is a server that fails a test when the answers are being read
// while it runs, as ssh may then be asking on the same terminal.
type watching struct {
	*scripted
	t      *testing.T
	reader *watchedReader
}

func (w watching) Run(ctx context.Context, script string) (string, error) {
	if w.reader.reading.Load() {
		w.t.Error("the answers were being read while ssh ran")
	}
	return w.scripted.Run(ctx, script)
}

// Answers are read only while a question waits, never while ssh runs.
func TestSetupReadsOnlyWhenAsking(t *testing.T) {
	t.Parallel()
	answers, typed := io.Pipe()
	t.Cleanup(func() { _ = typed.Close() })
	watched := &watchedReader{answers: answers}
	server := &scripted{answers: []string{probeAnswer("", "", core.DirMissing), ""}}
	s := newSetup(t, "", server)
	s.Server = watching{scripted: server, t: t, reader: watched}
	s.Answers = bufio.NewReader(watched)
	s.Out = writerFunc(func(p []byte) (int, error) {
		if strings.Contains(string(p), output.Ask()) {
			go func() { _, _ = typed.Write([]byte("y\n")) }()
		}
		return s.out.Write(p)
	})
	s.Run(t.Context())
	if len(server.scripts) != 2 {
		t.Errorf("%d scripts, said %q, errors %q", len(server.scripts), s.out, s.err)
	}
}

// configCase sets up a server with nothing to change but the config, with
// the user agreeing.
func configCase(t *testing.T, config string) aSetup {
	t.Helper()
	s := newSetup(t, "y\n", &scripted{})
	key := s.keyText(t)
	s.server.answers = []string{probeAnswer(core.Sum(key), core.Sum(testProgram), core.DirPrivate)}
	if config != "" {
		s.config(t, config)
	}
	return s
}

// With an ssh that knows tags, setup writes its lines in the Match form that
// redit-local ssh skips, replacing a block of the Host form; with an older
// ssh, or none that answers, the Host form, replacing a Match block; and a
// block already in the form wanted is left as it is.
func TestSetupTaggedConfig(t *testing.T) {
	t.Parallel()
	block := func(tagged bool) string {
		config, _, _ := core.SetHostBlock("", "web1", []string{forward}, tagged)
		return config
	}
	tests := []struct {
		name, config    string
		versions        []string
		versionErr      error
		tagged, changed bool
	}{
		{"new, with tags", "", []string{"OpenSSH_9.6p1 Ubuntu"}, nil, true, true},
		{
			"Host form replaced", block(false),
			[]string{"OpenSSH_10.3p1", "OpenSSH_for_Windows_9.5p2, LibreSSL"},
			nil, true, true,
		},
		{"Match form kept", block(true), []string{"OpenSSH_10.3p1"}, nil, true, false},
		{
			"one ssh older",
			"",
			[]string{"OpenSSH_10.3p1", "OpenSSH_for_Windows_8.1p1"},
			nil,
			false,
			true,
		},
		{"ssh -V fails", "", nil, errors.New("not found"), false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := configCase(t, tt.config)
			s.SSHVersions = func(context.Context) ([]string, error) { return tt.versions, tt.versionErr }
			if status := s.Run(t.Context()); status != exitOK {
				t.Fatalf("status %d, errors %q", status, s.err)
			}
			if got, _ := readTestFile(s.ConfigFile); string(got) != block(tt.tagged) {
				t.Errorf("the config holds %q, want %q", got, block(tt.tagged))
			}
			question := output.ChangeConfig(
				s.ConfigFile,
				"web1",
				[]string{core.HostHeader("web1", tt.tagged), forward},
				tt.config != "", tt.tagged,
			)
			if asked := strings.Contains(s.out.String(), question); asked != tt.changed {
				t.Errorf("asked %v, want %v: %q", asked, tt.changed, s.out)
			}
			if done := output.SetupDone(
				"web1",
				tt.tagged,
			) + "\n"; tt.changed &&
				!strings.HasSuffix(s.out.String(), done) {
				t.Errorf("said %q, want it to end with %q", s.out, done)
			}
		})
	}
}

// redit-local doctor HOST, with an ssh that knows tags, says a server whose
// block is in the Match form is ready, and one in the Host form needs setup,
// listing the change setup would make.
func TestDoctorHostTaggedConfig(t *testing.T) {
	t.Parallel()
	tags := func(context.Context) ([]string, error) { return []string{"OpenSSH_10.3p1"}, nil }
	for _, tagged := range []bool{true, false} {
		config, _, _ := core.SetHostBlock("", "web1", []string{forward}, tagged)
		s := configCase(t, config)
		s.Check, s.SSHVersions = true, tags
		status := s.Run(t.Context())
		ready := output.DoctorUnlink(
			"web1",
			"bob",
			core.UnlinkYes,
			true,
		) + "\n" + output.DoctorServerReady(
			"web1",
		) + "\n"
		if tagged && (status != exitOK || s.out.String() != ready) {
			t.Errorf("Match form: status %d, said %q, errors %q", status, s.out, s.err)
		}
		change := output.ChangeConfig(
			s.ConfigFile,
			"web1",
			[]string{core.HostHeader("web1", true), forward},
			true,
			true,
		)
		if !tagged && (status != exitFailed || !strings.Contains(s.out.String(), change) ||
			!strings.Contains(s.err.String(), output.DoctorNeedsSetup("web1"))) {
			t.Errorf("Host form: status %d, said %q, errors %q", status, s.out, s.err)
		}
	}
}

// Without a block of setup's in the config, a forward ssh already makes to the
// right port is enough, unless an ssh that knows tags would not skip it for
// redit-local ssh; a block of setup's is kept up to date all the same.
func TestSetupForwardElsewhere(t *testing.T) {
	t.Parallel()
	const none = "\nuser bob\n"
	hostForm, _, _ := core.SetHostBlock("", "web1", []string{forward}, false)
	for _, tt := range []struct {
		name, config, plain, tagged string
		plainErr, taggedErr         error
		version                     string
		ready                       bool
	}{
		{name: "skipped with the tag", plain: forwardTo(23348), tagged: none, version: "OpenSSH_10.3p1", ready: true},
		{name: "ssh without tags", plain: forwardTo(23348), version: "OpenSSH_8.1p1", ready: true},
		{name: "not skipped with the tag", plain: forwardTo(23348), tagged: forwardTo(23348), version: "OpenSSH_10.3p1"},
		{name: "another port", plain: forwardTo(1), tagged: none, version: "OpenSSH_10.3p1"},
		{name: "no forward", plain: none, tagged: none, version: "OpenSSH_10.3p1"},
		{name: "ssh -G fails", plainErr: errors.New("no"), version: "OpenSSH_10.3p1"},
		{name: "ssh -G fails with the tag", plain: forwardTo(23348), taggedErr: errors.New("no"), version: "OpenSSH_10.3p1"},
		{name: "setup's older block", config: hostForm, plain: forwardTo(23348), tagged: none, version: "OpenSSH_10.3p1"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := configCase(t, tt.config)
			s.Check = true // says the change setup would offer
			s.SSHVersions = func(context.Context) ([]string, error) { return []string{tt.version}, nil }
			s.Resolve = func(context.Context, string) (string, error) { return tt.plain, tt.plainErr }
			s.ResolveTagged = func(context.Context, string) (string, error) { return tt.tagged, tt.taggedErr }
			status := s.Run(t.Context())
			offered := strings.Contains(s.out.String(), output.ChangeConfig(
				s.ConfigFile,
				"web1",
				[]string{core.HostHeader("web1", true), forward},
				tt.config != "",
				true,
			))
			if (status == exitOK) != tt.ready || offered == tt.ready {
				t.Errorf("status %d, said %q, errors %q", status, s.out, s.err)
			}
		})
	}
}

// A config already in the Match form, with another change agreed, here
// replacing redit, ends with the Done line that names redit-local ssh.
func TestSetupDoneWithMatchForm(t *testing.T) {
	t.Parallel()
	config, _, _ := core.SetHostBlock("", "web1", []string{forward}, true)
	s := configCase(t, config)
	key := s.serverKeyText(t)
	older := probeAnswer(core.Sum(key), core.Sum([]byte("an older redit")), core.DirPrivate)
	installed := probeAnswer(core.Sum(key), core.Sum(testProgram), core.DirPrivate)
	s.server.answers = []string{older, installed}
	s.SSHVersions = func(context.Context) ([]string, error) { return []string{"OpenSSH_10.3p1"}, nil }
	if status := s.Run(t.Context()); status != exitOK ||
		!strings.HasSuffix(s.out.String(), output.SetupDone("web1", true)+"\n") {
		t.Errorf("status %d, said %q, errors %q", status, s.out, s.err)
	}
}

// A config that holds setup's Match form, with an ssh on this computer that
// is too old for it, stops setup before it reaches the server, since that
// ssh refuses the whole config, and doctor HOST and doctor say the same.
func TestSetupOldSSHMeetsMatch(t *testing.T) {
	t.Parallel()
	config, _, _ := core.SetHostBlock("", "web1", []string{forward}, true)
	old := func(context.Context) ([]string, error) { return []string{"OpenSSH_10.3p1", "OpenSSH_8.1p1"}, nil }
	for _, check := range []bool{false, true} {
		s := configCase(t, config)
		s.Check = check
		s.SSHVersions = old
		want := output.ConfigNeedsNewerSSH(s.ConfigFile, "web1") + "\n"
		if s.Run(t.Context()) != exitFailed || s.err.String() != want ||
			len(s.server.scripts) != 0 {
			t.Errorf("check %v: errors %q, %d scripts", check, s.err, len(s.server.scripts))
		}
	}
	d := doctorFor(t, 1, nil, forwardTo(1))
	d.SSHVersions = old
	writeFiles(t, map[string]string{d.ConfigFile: config})
	d.forwards(t.Context(), 1)
	if want := output.ConfigNeedsNewerSSH(d.ConfigFile, "web1") + "\n"; d.errs.String() != want {
		t.Errorf("doctor said %q", d.errs.String())
	}
}

// A config ssh cannot read, or reads without setup's lines, is put back as
// it was, and a new one is removed with the folder setup made for it.
func TestSetupConfigPutBack(t *testing.T) {
	t.Parallel()
	rejects := func(context.Context, string) (string, error) {
		return "", &SSHError{Said: "line 5: Bad configuration option: x"}
	}
	ignores := func(context.Context, string) (string, error) { return "\nuser bob\n", nil }
	tests := []struct {
		name, config string
		resolve      func(context.Context, string) (string, error)
		want         func(file string) string
	}{
		{"rejected", "Host a\n", rejects, func(f string) string {
			return output.ConfigRestored(f, "line 5: Bad configuration option: x")
		}},
		{
			"not used",
			"Host a\n",
			ignores,
			func(f string) string { return output.ConfigNotUsed(f, "web1") },
		},
		{"a new config rejected", "", rejects, func(f string) string {
			return output.ConfigRestored(f, "line 5: Bad configuration option: x")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := configCase(t, tt.config)
			s.Resolve = tt.resolve
			if s.Run(t.Context()) != exitFailed || s.err.String() != tt.want(s.ConfigFile)+"\n" {
				t.Errorf("errors %q", s.err)
			}
			got, err := readTestFile(s.ConfigFile)
			if tt.config == "" {
				if _, dirErr := os.Stat(filepath.Dir(s.ConfigFile)); err == nil || dirErr == nil {
					t.Error("the new config or its folder was left")
				}
			} else if string(got) != tt.config {
				t.Errorf("the config holds %q", got)
			}
			if copies, _ := filepath.Glob(
				filepath.Join(filepath.Dir(s.KeyFile), "ssh-config-*"),
			); len(
				copies,
			) != 0 {
				t.Errorf("left copies %v", copies)
			}
		})
	}
}

// A config edited while setup asks about it is left alone.
func TestSetupConfigChanged(t *testing.T) {
	t.Parallel()
	s := configCase(t, "Host a\n")
	s.Out = writerFunc(func(p []byte) (int, error) {
		if strings.HasPrefix(string(p), "Change: ") {
			_ = os.WriteFile(s.ConfigFile, []byte("Host edited\n"), 0o600)
		}
		return s.out.Write(p)
	})
	if s.Run(t.Context()) != exitFailed ||
		s.err.String() != output.ConfigChangedMeanwhile(s.ConfigFile, "web1", false)+"\n" {
		t.Errorf("errors %q", s.err)
	}
	if got, _ := readTestFile(s.ConfigFile); string(got) != "Host edited\n" {
		t.Errorf("the config holds %q", got)
	}
}

// A config or socket path setup cannot use stops it, with its own line,
// before anything changes.
func TestSetupRefusesConfig(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, config, home string
		want               func(file string) string
	}{
		{
			"broken block", "# redit-local setup: begin web1\nHost web1\n", "",
			func(f string) string { return output.ConfigBrokenBlock(f, "web1") },
		},
		{"not plain text", "\uFEFFHost a\n", "", output.ConfigNotPlainText},
		{
			"a quote in the home",
			"",
			"/home/o'neil",
			func(string) string { return output.SocketPathBadCharacter("web1", "/home/o'neil/.redit") },
		},
		{
			"a long home",
			"",
			"/" + strings.Repeat("h", 100),
			func(string) string { return output.SocketPathTooLong("web1", "/"+strings.Repeat("h", 100)+"/.redit") },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := configCase(t, tt.config)
			if tt.home != "" {
				s.server.answers[0] = withoutRunUser(s.server.answers[0], tt.home)
			}
			if s.Run(t.Context()) != exitFailed || s.err.String() != tt.want(s.ConfigFile)+"\n" ||
				len(s.server.scripts) != 1 {
				t.Errorf("errors %q, %d scripts", s.err, len(s.server.scripts))
			}
		})
	}
}

// While ssh -G checks the written config, a private copy of the old one is
// beside the key; once the config checks out, the copy is gone.
func TestSetupKeepsCopy(t *testing.T) {
	t.Parallel()
	s := configCase(t, "Host a\n")
	resolve := s.Resolve
	s.onceWritten(func(ctx context.Context, host string) (string, error) {
		copies, _ := filepath.Glob(
			filepath.Join(filepath.Dir(s.KeyFile), "ssh-config-before-setup-*"),
		)
		if held, _ := readTestFile(copies[0]); len(copies) != 1 || string(held) != "Host a\n" {
			t.Errorf("copies %v holding %q", copies, held)
		}
		return resolve(ctx, host)
	})
	if s.Run(t.Context()) != exitOK {
		t.Errorf("errors %q", s.err)
	}
	if copies, _ := filepath.Glob(
		filepath.Join(filepath.Dir(s.KeyFile), "ssh-config-before-setup-*"),
	); len(
		copies,
	) != 0 {
		t.Errorf("left copies %v", copies)
	}
}

// A write that fails after the config was emptied puts it back, or, when
// that fails too, says where the copy is; a new config that cannot be
// removed again is said.
func TestSetupConfigWriteFails(t *testing.T) {
	t.Parallel()
	truncateThenFail := func(file string, _ []byte, existed bool) error {
		if existed {
			_ = os.WriteFile(file, nil, 0o600)
		} else {
			_ = os.MkdirAll(filepath.Join(file, "x"), 0o700) // a folder there cannot be removed
		}
		return errors.New("disk full")
	}
	t.Run("put back", func(t *testing.T) {
		t.Parallel()
		s := configCase(t, "Host a\n")
		s.putConfig = truncateThenFail
		if s.Run(t.Context()) != exitFailed ||
			s.err.String() != output.ConfigNotWritten(s.ConfigFile,
				errors.New("disk full"))+"\n" {
			t.Errorf("errors %q", s.err)
		}
		if got, _ := readTestFile(s.ConfigFile); string(got) != "Host a\n" {
			t.Errorf("the config holds %q", got)
		}
	})
	t.Run("a new config not removed", func(t *testing.T) {
		t.Parallel()
		s := configCase(t, "")
		s.putConfig = truncateThenFail
		s.Run(t.Context())
		if !strings.HasPrefix(
			s.err.String(),
			"Problem: setup made "+s.ConfigFile+" and could not remove it again",
		) {
			t.Errorf("errors %q", s.err)
		}
	})
}

// A copy that cannot be put back is named, and stays.
func TestSetupConfigNotRestored(t *testing.T) {
	t.Parallel()
	s := configCase(t, "Host a\n")
	s.putConfig = func(file string, content []byte, _ bool) error {
		if err := os.WriteFile(file, content, 0o600); err != nil {
			return err
		}
		t.Cleanup(func() { _ = os.Chmod(file, 0o600) })
		return os.Chmod(file, 0o400) // read-only now, so it cannot be written back
	}
	s.Resolve = func(context.Context, string) (string, error) { return "host web1\n", nil } // no forward: put back
	s.Run(t.Context())
	copies, _ := filepath.Glob(filepath.Join(filepath.Dir(s.KeyFile), "ssh-config-before-setup-*"))
	if len(copies) != 1 || !strings.HasPrefix(s.err.String(),
		"Problem: setup changed "+s.ConfigFile+" and could not put the earlier one back") ||
		!strings.Contains(s.err.String(), "Your earlier config is in "+copies[0]) {
		t.Errorf("copies %v, errors %q", copies, s.err)
	}
}

// A config another program changed after setup wrote it, before setup's
// check of it ended, is not put back over that change, nor removed when setup
// made it: setup says so, and why it would have, and keeps the copy of the
// earlier one; a config setup made that is gone by then is as good as
// removed, and the ~/.ssh folder setup made goes too (RD-65.5).
func TestSetupConfigChangedAfterWrite(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, config string
		gone, stop   bool
	}{
		{"an existing config changed", "Host a\n", false, false},
		{"a config setup made, changed", "", false, false},
		{"a config setup made, gone", "", true, false},
		{"changed, then stopped", "Host a\n", false, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s := configCase(t, tt.config)
			s.putConfig = func(file string, content []byte, existed bool) error {
				if err := putConfig(file, content, existed); err != nil {
					return err
				}
				if tt.gone {
					return os.Remove(file)
				}
				return os.WriteFile(
					file,
					append(content, "Host theirs\n"...),
					0o600,
				) // another program's
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			why := output.WhyNotUsed("web1")
			s.onceWritten(func(context.Context, string) (string, error) {
				if tt.stop {
					cancel()
				}
				return "host web1\n", nil // no forward: put back
			})
			if tt.stop {
				why = output.WhyStopped
			}
			if s.Run(ctx) != exitFailed {
				t.Error("setup ended well")
			}
			copies, _ := filepath.Glob(
				filepath.Join(filepath.Dir(s.KeyFile), "ssh-config-before-setup-*"),
			)
			backup := ""
			if len(copies) == 1 {
				backup = copies[0]
			}
			got, readErr := readTestFile(s.ConfigFile)
			switch {
			case tt.gone:
				if _, err := os.Stat(filepath.Dir(s.ConfigFile)); err == nil {
					t.Error("the ~/.ssh folder setup made was left")
				}
				if strings.Contains(s.err.String(), "another program changed it") {
					t.Errorf("said %q for a config that is gone", s.err)
				}
			case readErr != nil || !strings.HasSuffix(string(got), "Host theirs\n"):
				t.Errorf("the other program's change was undone: %q, %v", got, readErr)
			case s.err.String() != output.ConfigChangedAfterSetup(s.ConfigFile, backup, why)+"\n" ||
				(tt.config != "") != (backup != ""):
				t.Errorf("copies %v, errors %q", copies, s.err)
			}
		})
	}
}

// Ctrl+C while ssh -G checks the config puts the old one back and says so;
// the server, already set up, was not changed (RD-102).
func TestSetupStoppedAtCheck(t *testing.T) {
	t.Parallel()
	s := configCase(t, "Host a\n")
	ctx, cancel := context.WithCancel(t.Context())
	s.onceWritten(func(context.Context, string) (string, error) {
		cancel()
		return "", context.Canceled
	})
	if s.Run(ctx) != exitFailed ||
		!strings.HasSuffix(s.out.String(), output.SetupStopped("web1")+"\n") {
		t.Errorf("said %q, errors %q", s.out, s.err)
	}
	if got, _ := readTestFile(s.ConfigFile); string(got) != "Host a\n" {
		t.Errorf("the config holds %q", got)
	}
}

// A check, redit-local doctor HOST, says each change setup would offer, asks
// nothing, changes nothing, and ends with whether the server needs setup;
// TestSetupUnchanged has a server that is ready.
func TestSetupCheck(t *testing.T) {
	t.Parallel()
	t.Run("needs setup", func(t *testing.T) {
		t.Parallel()
		s := newSetup(t, "", &scripted{})
		s.Check = true
		s.keyText(t)
		s.server.answers = []string{probeAnswer("", "", core.DirPrivate)}
		if s.Run(t.Context()) != exitFailed || len(s.server.scripts) != 1 {
			t.Errorf("errors %q, %d scripts; want the probe only", s.err, len(s.server.scripts))
		}
		for _, change := range []string{
			output.ChangeInstallRedit("web1", "x86_64", false),
			output.ChangeCopyKey("web1", core.ServerKey("pc")),
		} {
			if !strings.Contains(s.out.String(), change+"\n") {
				t.Errorf("said %q; want %q", s.out, change)
			}
		}
		if strings.Contains(s.out.String(), output.Ask()) ||
			s.err.String() != output.DoctorNeedsSetup("web1")+"\n" {
			t.Errorf("said %q, errors %q", s.out, s.err)
		}
		if _, err := os.Stat(s.ConfigFile); err == nil {
			t.Error("the SSH config was written")
		}
	})
	t.Run("an open folder without the key", func(t *testing.T) {
		t.Parallel()
		s := newSetup(t, "", &scripted{})
		s.Check = true
		s.keyText(t)
		s.server.answers = []string{probeAnswer("", core.Sum(testProgram), core.DirOpen)}
		s.Run(t.Context())
		for _, change := range []string{
			output.ChangePrivateDir("web1"), output.ChangeCopyKey("web1", core.ServerKey("pc")),
		} {
			if !strings.Contains(s.out.String(), change+"\n") {
				t.Errorf("said %q; want %q", s.out, change)
			}
		}
		if strings.Contains(s.out.String(), output.KeyDirOpen("web1")) ||
			s.err.String() != output.DoctorNeedsSetup("web1")+"\n" {
			t.Errorf("a check takes the folder as made private: said %q, errors %q", s.out, s.err)
		}
	})
	t.Run("a server that holds this computer's old key", func(t *testing.T) {
		t.Parallel()
		s := newSetup(t, "", &scripted{})
		s.Check = true
		if _, err := CreateKey(s.KeyFile); err != nil {
			t.Fatal(err)
		}
		old, err := readTestFile(s.KeyFile)
		if err != nil {
			t.Fatal(err)
		}
		s.server.answers = []string{
			probeAnswer(core.Sum(old), core.Sum(testProgram), core.DirPrivate),
		}
		if s.Run(t.Context()) != exitFailed ||
			s.err.String() != output.DoctorNeedsSetup("web1")+"\n" ||
			!strings.Contains(
				s.out.String(),
				output.ChangeReplaceKey("web1", core.ServerKey("pc"))+"\n",
			) {
			t.Errorf(
				"said %q, errors %q; want the key's replacement listed and setup needed",
				s.out,
				s.err,
			)
		}
		if key, _, _ := findServerKey(serverKeysFolder(s.KeyFile), "web1"); key != nil {
			t.Error("doctor's check kept a key")
		}
	})
	t.Run("cannot set up the startup file", func(t *testing.T) {
		t.Parallel()
		s := newSetup(t, "", &scripted{})
		s.Check = true
		key := s.keyText(t)
		answer := strings.Replace(
			probeAnswer(core.Sum(key), core.Sum(testProgram), core.DirPrivate),
			"shell=/bin/bash",
			"shell=/bin/tcsh",
			1,
		)
		s.server.answers = []string{answer}
		config, _, _ := core.SetHostBlock("", "web1", []string{forward}, false)
		s.config(t, config)
		if s.Run(t.Context()) != exitFailed ||
			s.err.String() != output.DoctorCannotSetUp("web1")+"\n" ||
			!strings.Contains(s.out.String(), "Skipped: ") {
			t.Errorf("said %q, errors %q", s.out, s.err)
		}
	})
	t.Run("a broken key and the config stay as they are", func(t *testing.T) {
		t.Parallel()
		s := newSetup(t, "", &scripted{})
		s.Check = true
		writeFiles(t, map[string]string{s.KeyFile: "not a key"})
		s.config(t, "Host other\n")
		s.Run(t.Context())
		if s.out.String() != output.ChangeReplaceLocalKey(s.KeyFile)+"\n" ||
			s.err.String() != output.DoctorNeedsSetup("web1")+"\n" {
			t.Errorf("said %q, errors %q", s.out, s.err)
		}
		if text, err := readTestFile(s.KeyFile); err != nil || string(text) != "not a key" {
			t.Errorf("the key file holds %q, %v", text, err)
		}
		if text, err := readTestFile(s.ConfigFile); err != nil || string(text) != "Host other\n" {
			t.Errorf("the config holds %q, %v", text, err)
		}
	})
	t.Run("an open folder", func(t *testing.T) {
		t.Parallel()
		s := newSetup(t, "", &scripted{})
		s.Check = true
		key := s.keyText(t)
		s.server.answers = []string{probeAnswer(core.Sum(key), core.Sum(testProgram), core.DirOpen)}
		s.config(t, "Host other\n")
		s.Run(t.Context())
		if !strings.Contains(s.out.String(), output.ChangePrivateDir("web1")+"\n") ||
			len(s.server.scripts) != 1 {
			t.Errorf("said %q, %d scripts", s.out, len(s.server.scripts))
		}
		if text, err := readTestFile(s.ConfigFile); err != nil || string(text) != "Host other\n" {
			t.Errorf("the config holds %q, %v", text, err)
		}
	})
	t.Run("no key", func(t *testing.T) {
		t.Parallel()
		s := newSetup(t, "", &scripted{})
		s.Check = true
		if s.Run(t.Context()) != exitFailed ||
			s.out.String() != output.ChangeCreateKey(s.KeyFile)+"\n" ||
			s.err.String() != output.DoctorNeedsSetup("web1")+"\n" ||
			len(s.server.scripts) != 0 {
			t.Errorf("said %q, errors %q, %d scripts", s.out, s.err, len(s.server.scripts))
		}
		if _, err := os.Stat(s.KeyFile); err == nil {
			t.Error("a key was made")
		}
	})
}

// setup gives a server a key of its own, never this computer's: it makes one
// for a server it keeps none for, keeps it before the server has it, and
// installs it; a later setup uses the same; doctor HOST's check keeps none
// (RD-67).
func TestSetupGivesTheServerItsOwnKey(t *testing.T) {
	t.Parallel()
	for _, check := range []bool{false, true} {
		s := newSetup(t, "y\ny\n", &scripted{})
		s.Check = check
		computer, err := CreateKey(s.KeyFile)
		if err != nil {
			t.Fatal(err)
		}
		s.server.answers = []string{probeAnswer("", core.Sum(testProgram), core.DirPrivate), ""}
		s.Run(t.Context())
		key, _, err := findServerKey(serverKeysFolder(s.KeyFile), "web1")
		switch {
		case err != nil:
			t.Fatal(err)
		case check && key != nil:
			t.Error("doctor's check kept a key")
		case check:
		case key == nil || bytes.Equal(key, computer):
			t.Errorf("web1's key %x; want one of its own, not this computer's", key)
		default:
			want, _ := core.InstallScript(
				core.Install{Name: "pc", Key: []byte(proto.KeyText(key))},
			)
			if len(s.server.scripts) != 2 || s.server.scripts[1] != want {
				t.Errorf("%d scripts; the install is not web1's own key", len(s.server.scripts))
			}
			again := newSetup(t, "", &scripted{})
			again.KeyFile = s.KeyFile
			if text, ok := again.Setup.serverKeyText(); !ok ||
				string(text) != proto.KeyText(key) ||
				again.serverKeyNew {
				t.Errorf(
					"a later setup gave %q, new %v; want web1's own again",
					text,
					again.serverKeyNew,
				)
			}
		}
	}
}

// A key kept for the host that other users can read is not used: setup and
// doctor HOST, which runs setup as a check, say so, naming the file to
// delete, without counting it as a change skipped, and the host gets a new
// key, or uses its other kept key; keys of other hosts are left alone
// (RD-83).
func TestSetupKeptKeyUnusable(t *testing.T) {
	t.Parallel()
	keyFile := filepath.Join(t.TempDir(), "key")
	folder := serverKeysFolder(keyFile)
	old := bytes.Repeat([]byte{1}, proto.KeySize)
	other := bytes.Repeat([]byte{2}, proto.KeySize)
	for host, key := range map[string][]byte{"web1": old, "web2": other} {
		if err := writeServerKey(folder, host, key); err != nil {
			t.Fatal(err)
		}
	}
	shared := serverKeyFile(folder, old)
	shareWithOthers(t, shared)
	key, unusable, err := findServerKey(folder, "WEB1")
	if err != nil || key != nil || !slices.Equal(unusable, []string{shared}) {
		t.Errorf(
			"found %x, unusable %q, error %v; want none and the shared file",
			key,
			unusable,
			err,
		)
	}
	for _, check := range []bool{false, true} {
		var out strings.Builder
		s := &Setup{Host: "web1", KeyFile: keyFile, Out: &out, Check: check}
		text, ok := s.serverKeyText()
		if !ok || strings.Contains(string(text), proto.KeyText(old)) || !s.serverKeyNew ||
			s.skipped != 0 {
			t.Errorf(
				"check %v: setup gives %q, new %v, skipped %d",
				check,
				text,
				s.serverKeyNew,
				s.skipped,
			)
		}
		if out.String() != output.KeptKeyUnusable("web1", shared, false)+"\n" {
			t.Errorf("check %v: setup said %q", check, out.String())
		}
	}
	// Once web1 has a new key, the shared file is still said, with the key
	// that is used.
	fresh := bytes.Repeat([]byte{3}, proto.KeySize)
	if err := writeServerKey(folder, "web1", fresh); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	s := &Setup{Host: "web1", KeyFile: keyFile, Out: &out}
	if text, _ := s.serverKeyText(); string(text) != proto.KeyText(fresh) ||
		out.String() != output.KeptKeyUnusable("web1", shared, true)+"\n" {
		t.Errorf("with a new key kept too: setup gives %q, said %q", text, out.String())
	}
	if key, unusable, _ := findServerKey(
		folder,
		"web2",
	); !bytes.Equal(key, other) ||
		unusable != nil {
		t.Errorf("web2: found %x, unusable %q", key, unusable)
	}
}
