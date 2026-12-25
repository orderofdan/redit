package local

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// newSession makes a session in a temporary folder and closes it when the
// test ends, so an open folder never blocks the folder's cleanup on Windows.
func newSession(t *testing.T, paths ...string) *Session {
	t.Helper()
	s, err := NewSession(t.TempDir(), "", paths, sessionTime)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// lines collects what the helper says, one line at a time, from any goroutine.
type lines chan string

func (l lines) Write(p []byte) (int, error) {
	for line := range strings.Lines(string(p)) {
		l <- strings.TrimSuffix(line, "\n")
	}
	return len(p), nil
}

// next is the next line said, waiting at most ten seconds.
func (l lines) next(t *testing.T) string {
	t.Helper()
	select {
	case line := <-l:
		return line
	case <-time.After(10 * time.Second):
		t.Fatal("the helper said nothing")
		return ""
	}
}

// says checks the next line of lines.
func says(t *testing.T, l lines, want string) {
	t.Helper()
	if line := l.next(t); line != want {
		t.Errorf("said %q, want %q", line, want)
	}
}

// placesIn points every folder redit-local looks up into a temporary folder.
func placesIn(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	for name, dir := range map[string]string{
		"HOME": home, "APPDATA": filepath.Join(home, "Roaming"), "LOCALAPPDATA": filepath.Join(home, "Local"),
		"XDG_CONFIG_HOME": filepath.Join(home, ".config"), "XDG_STATE_HOME": filepath.Join(home, ".local", "state"),
	} {
		t.Setenv(name, dir)
	}
}

// writeFiles writes each file with its text, making its folders.
func writeFiles(t *testing.T, files map[string]string) {
	t.Helper()
	for file, text := range files {
		if os.MkdirAll(filepath.Dir(file), 0o700) != nil ||
			os.WriteFile(file, []byte(text), 0o600) != nil {
			t.Fatalf("cannot write %s", file)
		}
	}
}

// writeKeyFile writes this computer's key as setup does, readable only by
// the user, which redit-local's ReadKey insists on: on Windows a file made
// the plain way takes its access list from its folder, which may let other
// accounts read it.
func writeKeyFile(t *testing.T, file, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := writePrivateFile(file, []byte(text)); err != nil {
		t.Fatal(err)
	}
}

// writeRunSettings writes settings for the port with the editor as its command,
// one that waits for its window, where redit-local looks for them; placesIn
// must come first. The fake editor exits at once unless told to stay, which
// the helper takes as handing the files on, so the prompt stays.
func writeRunSettings(t *testing.T, port int, editor string) {
	t.Helper()
	settingsFile := settingsFileIn(t)
	writeFiles(t, map[string]string{
		settingsFile: "port = " + strconv.Itoa(port) + "\neditor_command = ['" + editor + "']\n" +
			"editor_waits = true\n",
	})
}

// writeSetup writes settings for the port with an editor command, and a key,
// where redit-local looks for them; placesIn must come first.
func writeSetup(t *testing.T, port int) {
	t.Helper()
	writeRunSettings(t, port, "editor")
	keyFile, err := KeyFile()
	if err != nil {
		t.Fatal(err)
	}
	writeKeyFile(t, keyFile, strings.Repeat("ab", proto.KeySize))
}

// settingsFileIn is the settings file in the places placesIn made.
func settingsFileIn(t *testing.T) string {
	t.Helper()
	file, err := SettingsFile()
	if err != nil {
		t.Fatal(err)
	}
	return file
}

// loginSays runs redit-local login with arg and checks its status and line.
func loginSays(t *testing.T, arg string, wantStatus int, want string) {
	t.Helper()
	out := new(strings.Builder)
	if status := Main(
		[]string{"login", arg},
		strings.NewReader(""),
		out,
		out,
	); status != wantStatus {
		t.Errorf("login %s gave %d: %s", arg, status, out)
	}
	if got := out.String(); got != want+"\n" {
		t.Errorf("login %s said %q, want %q", arg, got, want)
	}
}

// addSetting adds lines to the settings file writeSetup wrote.
func addSetting(t *testing.T, text string) {
	t.Helper()
	settingsFile := settingsFileIn(t)
	old, err := os.ReadFile(settingsFile) //nolint:gosec // G304: the test's own file.
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, map[string]string{settingsFile: string(old) + text})
}

// stopRun stops the redit-local run that gives its status on status with
// redit-local stop, and checks that it stopped as asked.
func stopRun(t *testing.T, status <-chan int) {
	t.Helper()
	if stopped := Main(
		[]string{"stop"},
		strings.NewReader(""),
		io.Discard,
		io.Discard,
	); stopped != exitOK {
		t.Errorf("redit-local stop gave %d", stopped)
	}
	select {
	case got := <-status:
		if got != exitOK {
			t.Errorf("redit-local run gave %d", got)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("redit-local run did not stop")
	}
}

// startRun starts redit-local run until ctx ends, waits until it says it is
// ready on the port, and gives its exit status once it ends.
func startRun(ctx context.Context, t *testing.T, port int, out, errs lines) <-chan int {
	t.Helper()
	status := make(chan int, 1)
	go func() { status <- Run(ctx, out, errs) }()
	if line := out.next(t); line != output.HelperReady(port, true) {
		t.Fatalf("redit-local run said %q", line)
	}
	return status
}

// answerOnce listens on a port of its own on 127.0.0.1 until the test ends,
// and gives the one connection it accepts to answer, which closes it after.
func answerOnce(t *testing.T, answer func(net.Conn)) int {
	t.Helper()
	ln, err := Listen(t.Context(), 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		if c, err := ln.Accept(); err == nil {
			answer(c)
			_ = c.Close()
		}
	}()
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("listening on %v", ln.Addr())
	}
	return addr.Port
}

// notRedit answers as a program that is not redit-local would.
func notRedit(c net.Conn) { _, _ = c.Write([]byte("SSH-2.0-not redit\r\n")) }

// freePort is a port on 127.0.0.1 that was free a moment ago.
func freePort(t *testing.T) int {
	t.Helper()
	ln, err := Listen(t.Context(), 0)
	if err != nil {
		t.Fatal(err)
	}
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("listening on %v", ln.Addr())
	}
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	return addr.Port
}

// scripted is a server that answers each script in turn, or fails with err
// when it is set, and records the scripts.
type scripted struct {
	answers []string
	err     error
	scripts []string
}

func (s *scripted) Run(_ context.Context, script string) (string, error) {
	s.scripts = append(s.scripts, script)
	if s.err != nil {
		return "", s.err
	}
	if len(s.answers) == 0 {
		return "", errors.New("no answer left")
	}
	answer := s.answers[0]
	s.answers = s.answers[1:]
	return answer, nil
}

// probeAnswer is the probe's answer for a Linux server with /run/user/1000,
// a key and redit with these checksums ("" for none), ~/.redit as dir, and
// bash as the login shell with setup's lines already in .profile.
func probeAnswer(keySum, reditSum, dir string) string {
	none := func(sum string) string {
		if sum == "" {
			return "none"
		}
		return sum
	}
	return "\nredit-local setup probe\nmissing=\nsystem=Linux\nmachine=x86_64\nuid=1000\nhome=/home/bob\n" +
		"runuser=yes\nreditdir=" + dir + "\nkey=" + none(
		keySum,
	) + "\nredit=" + none(
		reditSum,
	) + "\nrootcopy=none\nrootcopykind=none\nrootcopydir=root\nuser=bob\nunlink=yes\nsudo=yes\nshell=/bin/bash\n" + startupLines(
		"/home/bob",
	)
}

// The texts startupAnswer takes for a .profile the probe could not send.
const (
	unreadableProfile = "\x00unreadable"
	unwritableProfile = "\x00unwritable"
	tooLargeProfile   = "\x00too large"
)

// startupAnswer is the probe's answer on the startup files when .profile
// holds text, "" for none, or is one of the texts above, and the others are
// missing.
func startupAnswer(text string) string {
	var lines strings.Builder
	for _, file := range core.StartupFiles {
		switch {
		case file != ".profile" || text == "":
			lines.WriteString("startup " + file + "=none\n")
		case text == unreadableProfile:
			lines.WriteString("startup " + file + "=" + core.SumUnreadable + "\n")
		case text == unwritableProfile:
			lines.WriteString("startup " + file + "=" + core.SumUnwritable + "\n")
		case text == tooLargeProfile:
			// The probe's word for a file larger than it sends, which is not base64.
			lines.WriteString(
				"startup " + file + "=" + core.Sum(nil) + "\ntext " + file + "=too-large\n",
			)
		default:
			lines.WriteString("startup " + file + "=" + core.Sum([]byte(text)) + "\n")
			lines.WriteString(
				"text " + file + "=" + base64.StdEncoding.EncodeToString([]byte(text)) + "\n",
			)
		}
	}
	return lines.String()
}

// startupLines is the probe's answer on the startup files for a bash user
// whose .profile already holds setup's lines for redit in home, so setup
// asks nothing about them; for a home setup cannot offer them in, none.
func startupLines(home string) string {
	profile, err := core.ProfileFor(
		"/bin/bash",
		func(string) bool { return false },
		core.InstalledRedit(home),
	)
	if err != nil {
		return startupAnswer("")
	}
	text, _, _ := core.SetProfileBlock("", profile)
	return startupAnswer(text)
}

// readTestFile reads a file of the test's.
func readTestFile(name string) ([]byte, error) {
	return os.ReadFile(name) //nolint:gosec // G304: a file in the test's temporary folders.
}

// withoutRunUser is a probe answer for a server without /run/user, with home.
func withoutRunUser(answer, home string) string {
	answer = strings.Replace(answer, "runuser=yes", "runuser=no", 1)
	answer = strings.Replace(answer, startupLines("/home/bob"), startupLines(home), 1)
	return strings.Replace(answer, "home=/home/bob", "home="+home, 1)
}

// writerFunc is a writer made of a function.
type writerFunc func(p []byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

// The decoy helper's settings, when the test binary runs as one: its socket,
// its key in hexadecimal, and the file it makes when a session opens.
const (
	decoySocket = "REDIT_TEST_DECOY_SOCKET"
	decoyKey    = "REDIT_TEST_DECOY_KEY"
	decoyOpened = "REDIT_TEST_DECOY_OPENED"
)

// runDecoy is the test binary as a decoy helper: it listens on the socket,
// answers the handshake with the key, and makes the opened file when a
// session sends it files, until it is killed. It returns only when it cannot
// go on, so the process's status is then 1.
func runDecoy(socket string) {
	key, err := hex.DecodeString(os.Getenv(decoyKey))
	if err != nil {
		return
	}
	l, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", socket)
	if err != nil {
		return
	}
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		if conn, err := proto.HandshakeHelper(
			c,
			func(string) []byte { return key },
			rand.Reader,
		); err == nil {
			if m, err := conn.Receive(); err == nil && m.Type == proto.TypeOpen {
				//nolint:gosec // G703: the file the test that started the decoy chose.
				_ = os.WriteFile(os.Getenv(decoyOpened), nil, 0o600)
			}
		}
		_ = c.Close()
	}
}

// notepadSystem plays a system whose text editor is Notepad.
func notepadSystem() (EditorRule, bool) { return testEditors[0], true }

// withNotepadSystem is settings that name no editor, read on such a system.
func withNotepadSystem(s Settings) Settings {
	if s.Editor == "" && s.EditorCommand == nil {
		r, _ := notepadSystem()
		s.system = &r
	}
	return s
}

// notices records the notifications asked of it, safely from several
// goroutines, and fails with err when it is set.

// noNotify shows nothing, so tests never show a notification.
func noNotify(string, bool) error { return nil }

type notices struct {
	mu   sync.Mutex
	seen []notification
	err  error
}

func (n *notices) notify(text string, problem bool) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.seen = append(n.seen, notification{text, problem})
	return n.err
}

func (n *notices) all() []notification {
	n.mu.Lock()
	defer n.mu.Unlock()
	return slices.Clone(n.seen)
}

// aboutOf reads what a session's folder says of it (RD-70).
func aboutOf(t *testing.T, dir string) (sessionAbout, bool) {
	t.Helper()
	r, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close() //nolint:errcheck // read only.
	return aboutIn(r)
}

// askerFor asks for command with answers to its questions, and gives what
// it said.
func askerFor(t *testing.T, command, answers string) (a asker, out, errs *bytes.Buffer) {
	t.Helper()
	out, errs = new(bytes.Buffer), new(bytes.Buffer)
	a = newAsker(command, strings.NewReader(answers), out, errs)
	t.Cleanup(a.reader.stop)
	return a, out, errs
}

// holdSetupLock takes the lock of setup for host, as another setup running
// does, beside keyFile (holdLock).
func holdSetupLock(t *testing.T, keyFile, host string) (release func()) {
	t.Helper()
	folder := serverKeysFolder(keyFile)
	if err := ensureServersFolder(folder); err != nil {
		t.Fatal(err)
	}
	return holdLock(t, setupLockFile(folder, host))
}

// holdLock takes the lock on file, as another process does; the test lets
// it go with the release it gives, or at its end.
func holdLock(t *testing.T, file string) (release func()) {
	t.Helper()
	held, err := lockAt(file, false)
	if err != nil {
		t.Fatal(err)
	}
	release = sync.OnceFunc(held)
	t.Cleanup(release)
	return release
}

// blockLockFile puts a folder where a lock file goes, which no system opens
// as a file, so taking the lock fails.
func blockLockFile(t *testing.T, file string) {
	t.Helper()
	if err := os.MkdirAll(file, 0o700); err != nil {
		t.Fatal(err)
	}
}

// stillWaiting checks, in a synctest bubble, that what sends on done has not
// ended after a few tries of a lock.
func stillWaiting[T any](t *testing.T, done <-chan T) {
	t.Helper()
	time.Sleep(3 * setupLockWait)
	synctest.Wait()
	select {
	case <-done:
		t.Fatal("went on while another held the lock")
	default:
	}
}
