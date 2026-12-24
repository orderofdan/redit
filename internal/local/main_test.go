package local

import (
	"context"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// The helper listens on 127.0.0.1 only, and a port in use is said with what
// to do.
func TestListen(t *testing.T) {
	t.Parallel()
	ln, err := Listen(t.Context(), 0)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close() //nolint:errcheck // a test listener.
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok || !addr.IP.Equal(net.IPv4(127, 0, 0, 1)) {
		t.Errorf("listening on %v, want 127.0.0.1", ln.Addr())
	}
	_, err = Listen(t.Context(), addr.Port)
	listenErr, ok := errors.AsType[*ListenError](err)
	if !ok || !portInUse(err) {
		t.Fatalf("a second listener: %v, want the port in use", err)
	}
	if got, want := listenErr.Problem(
		"s.toml",
	), output.PortInUse(
		addr.Port,
		"s.toml",
	); got != want {
		t.Errorf("problem %q, want %q", got, want)
	}
	other := &ListenError{Port: 1, Err: errors.New("no route")}
	if got, want := other.Problem("s.toml"), output.ListenFailed(1, other.Err); got != want {
		t.Errorf("problem %q, want %q", got, want)
	}
}

// The key is read as setup writes it, and a missing or broken one, or one
// other users can read, is said with what to do.
func TestReadKey(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	good, bad, missing := filepath.Join(
		dir,
		"good",
	), filepath.Join(
		dir,
		"bad",
	), filepath.Join(
		dir,
		"missing",
	)
	key := strings.Repeat("ab", proto.KeySize)
	shared := filepath.Join(dir, "shared")
	writeKeyFile(t, good, key+"\n")
	writeKeyFile(t, bad, "xyz")
	writeKeyFile(t, shared, key+"\n")
	shareWithOthers(t, shared)
	if got, err := ReadKey(good); err != nil || hex.EncodeToString(got) != key {
		t.Errorf("good key: %x, %v", got, err)
	}
	tests := []struct{ file, want string }{
		{missing, output.LocalKeyMissing(missing)},
		{bad, output.LocalKeyNotValid(bad, proto.ErrKeyFormat)},
		{shared, output.LocalKeyNotPrivate(shared)},
	}
	for _, tt := range tests {
		_, err := ReadKey(tt.file)
		keyErr, ok := errors.AsType[*KeyError](err)
		if !ok {
			t.Fatalf("%s: error %v, want a KeyError", tt.file, err)
		}
		if got := keyErr.Problem(); got != tt.want {
			t.Errorf("problem %q, want %q", got, tt.want)
		}
	}
}

// redit-local run starts with its settings and key, removes old session
// folders, says it is ready, and stops when asked; without an editor or a key
// it says so and fails. What it says goes to its log too.
func TestRun(t *testing.T) {
	placesIn(t)
	var seen notices
	quiet := notifyHere
	notifyHere = seen.notify
	t.Cleanup(func() { notifyHere = quiet })
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	out, errs := make(lines, 10), make(lines, 10)
	if Run(ctx, out, errs) != exitFailed {
		t.Error("ran without settings for an editor or a key")
	}
	settingsFile := settingsFileIn(t)
	keyFile, _ := KeyFile()
	if line := errs.next(
		t,
	); line != output.LocalKeyMissing(keyFile) &&
		line != output.SettingsNoEditor(settingsFile, len(InstalledEditors()) > 0) {
		t.Errorf("said %q", line)
	}
	port := freePort(t)
	writeSetup(t, port)
	root, _ := SessionsRoot()
	old := filepath.Join(root, "20200101-000000-aaaaaaaa")
	writeFiles(t, map[string]string{filepath.Join(old, "1", "hosts"): "edited\n"})
	status := startRun(ctx, t, port, out, errs)
	if _, err := os.Stat(old); err == nil {
		t.Error("the old session folder was kept")
	}
	cancel()
	if got := <-status; got != exitOK {
		t.Errorf("status %d after a stop, want %d", got, exitOK)
	}
	// The problem at the start came as a notification too; Ready did not,
	// as notifications are for problems by default.
	if got := seen.all(); len(got) != 1 || !got[0].problem ||
		!strings.HasPrefix(got[0].text, "Problem: ") {
		t.Errorf("notified %+v", got)
	}
	logFile, _ := LogFile()
	if text, _ := readTestFile(
		logFile,
	); !strings.Contains(
		string(text),
		output.HelperReady(port, true)+" At ",
	) {
		t.Errorf("the log holds %q", text)
	}
}

func TestMainUsage(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{
		nil,
		{"setup"},
		{"run", "extra"},
		{"setup", "a", "b"},
		{"doctor", "a", "b"},
		{"check"},
		{"editor", "x"},
		{"log", "x"},
		{"history", "x"},
		{"stop", "x"},
		{"version", "x"},
		{"--version", "x"},
		{"login"},
		{"login", "x"},
		{"login", "on", "x"},
	} {
		errs := make(lines, 1)
		if got := Main(args, strings.NewReader(""), io.Discard, errs); got != exitFailed {
			t.Errorf("Main(%q) = %d, want %d", args, got, exitFailed)
		}
		want := output.LocalUsage(args)
		switch {
		case len(args) > 0 && args[0] == "setup":
			want = output.SetupUsage()
		case len(args) > 0 && args[0] == "doctor":
			want = output.DoctorUsage()
		case len(args) > 1 && slices.Contains([]string{"log", "history", "run", "stop", "editor", "version", "--version"}, args[0]):
			want = output.TakesNothing(args[0])
		case len(args) > 0 && args[0] == "login":
			want = output.LoginUsage()
		}
		if line := errs.next(t); line != want {
			t.Errorf("Main(%q) said %q", args, line)
		}
	}
}

// A second redit-local run finds the port taken before it touches the
// sessions folder, so it cannot remove the folders of the one that runs.
func TestRunSecond(t *testing.T) {
	placesIn(t)
	held, err := Listen(t.Context(), 0)
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close() //nolint:errcheck // a test listener.
	addr, ok := held.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("listening on %v", held.Addr())
	}
	writeSetup(t, addr.Port)
	root, _ := SessionsRoot()
	old := filepath.Join(root, "20200101-000000-aaaaaaaa")
	writeFiles(t, map[string]string{filepath.Join(old, "1", "hosts"): "edited\n"})
	errs := make(lines, 10)
	if Run(t.Context(), io.Discard, errs) != exitFailed {
		t.Error("a second helper ran")
	}
	settingsFile := settingsFileIn(t)
	if line := errs.next(t); line != output.PortInUse(addr.Port, settingsFile) {
		t.Errorf("said %q", line)
	}
	if _, err := os.Stat(old); err != nil {
		t.Errorf("the running helper's old folder was removed: %v", err)
	}
}

// A redit-local run that finds another holding the sessions folder, as one
// started at the same moment on another port would, stops before it touches
// the folder (RD-93).
func TestRunFolderTaken(t *testing.T) {
	placesIn(t)
	writeSetup(t, closedPort(t))
	root, _ := SessionsRoot()
	old := filepath.Join(root, "20200101-000000-aaaaaaaa")
	writeFiles(t, map[string]string{filepath.Join(old, "1", "hosts"): "edited\n"})
	release, err := lockSessions(root, runLock, false)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	errs := make(lines, 10)
	if Run(t.Context(), io.Discard, errs) != exitFailed {
		t.Error("a second helper ran")
	}
	if line := errs.next(t); line != output.HelperFolderTaken(root) {
		t.Errorf("said %q", line)
	}
	if _, err := os.Stat(old); err != nil {
		t.Errorf("the running helper's old folder was removed: %v", err)
	}
}

func TestKeyFile(t *testing.T) {
	placesIn(t)
	root, _ := SessionsRoot()
	if file, err := KeyFile(); err != nil || file != filepath.Join(filepath.Dir(root), "key") {
		t.Errorf("key file %s, %v", file, err)
	}
}

// setup reads its settings and goes on even without an editor, which it does
// not need, as far as checking the host.
func TestRunSetup(t *testing.T) {
	placesIn(t)
	var errs strings.Builder
	if RunSetup(t.Context(), "bob@web1", strings.NewReader(""), io.Discard, &errs) != exitFailed ||
		errs.String() != output.BadHost("bob@web1")+"\n" {
		t.Errorf("errors %q", errs.String())
	}
}

// redit-local run says which editor it uses when none is chosen, and nothing
// about it when one is.
func TestDefaultLine(t *testing.T) {
	t.Parallel()
	got := defaultLine(withNotepadSystem(Settings{}), "s.toml")
	if want := output.HelperSystemEditor(
		"Notepad",
		"s.toml",
		systemEditorNote,
		otherEditor(InstalledEditors(), "notepad"),
	); got != want {
		t.Errorf("nothing chosen: %q, want %q", got, want)
	}
	for _, chosen := range []Settings{{Editor: "notepad++"}, {EditorCommand: []string{"ed"}}} {
		if got := defaultLine(chosen, "s.toml"); got != "" {
			t.Errorf("%+v chosen: said %q", chosen, got)
		}
	}
}

// The run's line offers redit-local editor only when it has an editor other
// than the system's own, so not when VS Code is the default and the only one
// installed (RD-53).
func TestOtherEditor(t *testing.T) {
	t.Parallel()
	vscode, notepad := EditorRule{Name: "vscode"}, EditorRule{Name: "notepad"}
	for _, tt := range []struct {
		name      string
		installed []EditorRule
		system    string
		want      bool
	}{
		{"none installed", nil, "", false},
		{"only the default", []EditorRule{vscode}, "vscode", false},
		{"another", []EditorRule{notepad, vscode}, "vscode", true},
		{"the default is no rule", []EditorRule{vscode}, "", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := otherEditor(tt.installed, tt.system); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

// redit-local version and --version say which build it is.
func TestMainVersion(t *testing.T) {
	t.Parallel()
	for _, arg := range []string{"version", "--version"} {
		var out strings.Builder
		if got := Main([]string{arg}, strings.NewReader(""), &out, io.Discard); got != exitOK ||
			out.String() != versionLine()+"\n" {
			t.Errorf("%s: status %d, said %q", arg, got, out.String())
		}
	}
	if !strings.HasPrefix(versionLine(), "Version: redit-local ") {
		t.Errorf("version line %q", versionLine())
	}
}
