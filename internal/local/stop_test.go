package local

import (
	"bytes"
	"crypto/rand"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/orderofdan/redit/internal/idle"
	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
	"github.com/orderofdan/redit/internal/testutil"
)

// newStopper is redit-local stop for the port and key, with the stop file,
// saying its lines into out and errs.
func newStopper(port int, key []byte, stopFile string) (s stopper, out, errs lines) {
	out, errs = make(lines, 10), make(lines, 10)
	return stopper{
		port:         port,
		settingsFile: "s.toml",
		key:          key,
		stopFile:     stopFile,
		sessions:     "sessions",
		out:          out,
		errs:         errs,
		endTimeout:   stopEndTimeout,
	}, out, errs
}

// stopper is redit-local stop for the helper, as on its own computer.
func (h aHelper) stopper(t *testing.T) (s stopper, out, errs lines) {
	t.Helper()
	return newStopper(h.port(t), h.Key, h.stopFile)
}

// waitEnded waits until the helper's Serve has returned by itself.
func (h aHelper) waitEnded(t *testing.T) {
	t.Helper()
	select {
	case <-h.ended:
	case <-time.After(10 * time.Second):
		t.Fatal("the helper did not stop")
	}
}

// stillServes checks that the helper's Serve has not returned.
func (h aHelper) stillServes(t *testing.T) {
	t.Helper()
	select {
	case <-h.ended:
		t.Fatal("the helper stopped")
	default:
	}
}

// stopWith runs redit-local stop and checks its exit status.
func stopWith(t *testing.T, s stopper, want int) {
	t.Helper()
	if status := s.run(t.Context()); status != want {
		t.Errorf("status %d, want %d", status, want)
	}
}

// With no files open, every mode stops the helper, and redit-local stop says
// so once it has ended.
func TestStopNothingOpen(t *testing.T) {
	for _, mode := range []string{stopRefuse, stopWait, stopNow} {
		t.Run(mode, func(t *testing.T) {
			h := startHelperWith(t, Settings{Stop: mode})
			s, out, _ := h.stopper(t)
			stopWith(t, s, exitOK)
			says(t, out, output.StopDone(nil, "sessions"))
			says(t, h.out, output.HelperStopping(nil, false))
			says(t, h.out, output.HelperHasStopped())
			h.waitEnded(t)
		})
	}
}

// refuse, the default, leaves the helper and its open session as they are,
// and names the open files with their server.
func TestStopRefused(t *testing.T) {
	h := startHelper(t)
	conn, _, _ := h.open(t)
	s, _, errs := h.stopper(t)
	stopWith(t, s, exitFailed)
	says(t, errs, output.StopRefused([]string{"hosts from web1"}, "s.toml"))
	h.stillServes(t)
	if err := conn.Send(
		proto.Message{Type: proto.TypeDone, Outcome: proto.OutcomeSaved},
	); err != nil {
		t.Fatal(err)
	}
	says(t, h.out, output.HelperFinished([]string{"hosts"}, "web1", true))
	h.stillServes(t)
}

// wait opens no new files, still answers redit-local stop, and stops once
// the open session ends.
func TestStopWaits(t *testing.T) {
	h := startHelperWith(t, Settings{Stop: stopWait})
	conn, _, _ := h.open(t)
	s, out, _ := h.stopper(t)
	stopWith(t, s, exitOK)
	open := []string{"hosts from web1"}
	says(t, out, output.StopWaiting(open))
	says(t, h.out, output.HelperStopping(open, true))
	again, _, err := h.connect(t, h.Key)
	if err != nil {
		t.Fatal(err)
	}
	refused := proto.Message{
		Type:  proto.TypeOpen,
		Host:  "web2",
		Files: []proto.File{{Path: "/etc/hosts"}},
	}
	if err := again.Send(refused); err != nil {
		t.Fatal(err)
	}
	if _, err := again.Receive(); !proto.Reported(err, proto.CodeNotOpened) {
		t.Errorf("a new session while waiting got %v, want not-opened", err)
	}
	says(t, h.errs, output.HelperNotOpenedStopping([]string{"hosts"}, "web1"))
	writeFiles(t, map[string]string{h.SettingsFile: "stop = 'refuse'\n"})
	stopWith(t, s, exitOK) // it stops already, so refuse has nothing to refuse
	says(t, out, output.StopWaiting(open))
	says(t, h.out, output.HelperStopping(open, true))
	h.stillServes(t)
	if err := conn.Send(
		proto.Message{Type: proto.TypeDone, Outcome: proto.OutcomeSaved},
	); err != nil {
		t.Fatal(err)
	}
	says(t, h.out, output.HelperFinished([]string{"hosts"}, "web1", true))
	says(t, h.out, output.HelperHasStopped())
	h.waitEnded(t)
}

// A helper that waits can be told to stop now: the setting is read at each
// stop.
func TestStopWaitThenNow(t *testing.T) {
	h := startHelperWith(t, Settings{Stop: stopWait})
	_, _, copyFile := h.open(t)
	s, out, _ := h.stopper(t)
	stopWith(t, s, exitOK)
	open := []string{"hosts from web1"}
	says(t, out, output.StopWaiting(open))
	says(t, h.out, output.HelperStopping(open, true))
	writeFiles(t, map[string]string{h.SettingsFile: "stop = 'now'\n"})
	stopWith(t, s, exitOK)
	says(t, out, output.StopDone(open, "sessions"))
	says(t, h.out, output.HelperStopping(open, false))
	says(t, h.out, output.HelperKept([]string{"hosts"}, []string{copyFile}, output.KeptStopped))
	h.waitEnded(t)
}

// now ends the open session at once, keeping its copy, and says where.
func TestStopNow(t *testing.T) {
	h := startHelperWith(t, Settings{Stop: stopNow})
	_, _, copyFile := h.open(t)
	s, out, _ := h.stopper(t)
	stopWith(t, s, exitOK)
	open := []string{"hosts from web1"}
	says(t, out, output.StopDone(open, "sessions"))
	says(t, h.out, output.HelperStopping(open, false))
	says(t, h.out, output.HelperKept([]string{"hosts"}, []string{copyFile}, output.KeptStopped))
	says(t, h.out, output.HelperHasStopped())
	h.waitEnded(t)
	if _, err := os.Stat(copyFile); err != nil {
		t.Errorf("the copy is gone: %v", err)
	}
}

// A connection still in the handshake, such as a stranger who says nothing,
// does not hold the helper once it stops.
func TestStopClosesHandshakes(t *testing.T) {
	h := startHelper(t)
	stranger, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", h.addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stranger.Close() })
	s, out, _ := h.stopper(t)
	s.endTimeout = 5 * time.Second // well under the handshake's 10 seconds
	stopWith(t, s, exitOK)
	says(t, out, output.StopDone(nil, "sessions"))
	h.waitEnded(t)
}

// The helper runs at most maxSessions sessions at once; one more is refused
// as full, and taken again once one ends.
func TestSessionsAtOnce(t *testing.T) {
	t.Parallel()
	s := newServing(t.Context(), &fakeListener{closed: make(chan struct{})})
	var first *openFiles
	for i := range maxSessions {
		o, full := s.begin([]string{"file " + strconv.Itoa(i)})
		if o == nil || full {
			t.Fatalf("session %d refused", i)
		}
		if first == nil {
			first = o
		}
	}
	if o, full := s.begin([]string{"one more"}); o != nil || !full {
		t.Errorf("session %d: %v, full %v; want it refused as full", maxSessions+1, o, full)
	}
	s.finished(first)
	if o, full := s.begin([]string{"one more"}); o == nil || full {
		t.Error("a session was refused after one ended")
	}
}

// The helper refuses a session beyond maxSessions at once, says so, makes
// nothing for it, and redit hears not-opened; once a session ends, another
// opens.
func TestHelperSessionsAtOnce(t *testing.T) {
	h := startHelper(t)
	open := proto.Message{
		Type:  proto.TypeOpen,
		Host:  "web1",
		Files: []proto.File{{Path: "/etc/hosts", Content: []byte("a\n")}},
	}
	opens := func() *proto.Conn {
		t.Helper()
		conn, _, err := h.connect(t, h.Key)
		if err != nil {
			t.Fatal(err)
		}
		if opened := exchange(t, conn, open); opened.Type != proto.TypeOpened {
			t.Fatalf("not opened: %+v", opened)
		}
		h.out.next(t) // Opened
		h.waitForEditor(t)
		return conn
	}
	conns := make([]*proto.Conn, maxSessions)
	for i := range conns {
		conns[i] = opens()
	}
	again, _, err := h.connect(t, h.Key)
	if err != nil {
		t.Fatal(err)
	}
	more := proto.Message{
		Type:  proto.TypeOpen,
		Host:  "web2",
		Files: []proto.File{{Path: "/etc/hosts"}},
	}
	if err := again.Send(more); err != nil {
		t.Fatal(err)
	}
	if _, err := again.Receive(); !proto.Reported(err, proto.CodeNotOpened) {
		t.Errorf("session %d got %v, want not-opened", maxSessions+1, err)
	}
	says(t, h.errs, output.HelperNotOpenedTooMany([]string{"hosts"}, "web1", maxSessions))
	if folders, _ := os.ReadDir(h.Sessions); len(folders) != maxSessions {
		t.Errorf("%d session folders, want %d: the refused one made one", len(folders), maxSessions)
	}
	for _, conn := range conns {
		if err := conn.Send(
			proto.Message{Type: proto.TypeDone, Outcome: proto.OutcomeCancelled},
		); err != nil {
			t.Fatal(err)
		}
		h.out.next(t) // Cancelled
	}
	h.later.Store(int64(time.Minute)) // past the minute of the first twenty
	conns[0] = opens()
	if err := conns[0].Send(
		proto.Message{Type: proto.TypeDone, Outcome: proto.OutcomeCancelled},
	); err != nil {
		t.Fatal(err)
	}
	h.out.next(t) // Cancelled
}

// A stop is recorded with the sessions in one step: a session that began
// is named by a refused stop, and none begins once the helper stops.
func TestStopAndBeginTogether(t *testing.T) {
	t.Parallel()
	ln := &fakeListener{closed: make(chan struct{})}
	s := newServing(t.Context(), ln)
	o, _ := s.begin([]string{"hosts from web1"})
	if names, stops, _ := s.stop(
		stopRefuse,
		nil,
	); stops ||
		!slices.Equal(names, []string{"hosts from web1"}) {
		t.Errorf("refuse with a session open: %q, stops %v", names, stops)
	}
	if names, stops, waits := s.stop(stopWait, nil); !stops || !waits || len(names) != 1 {
		t.Errorf("wait: %q, stops %v, waits %v", names, stops, waits)
	}
	if late, full := s.begin([]string{"crontab"}); late != nil || full {
		t.Error("a session began while the helper stops, or it was taken as full")
	}
	select {
	case <-ln.closed:
		t.Fatal("the helper stopped listening with a session open")
	default:
	}
	s.finished(o)
	select {
	case <-ln.closed:
	default:
		t.Error("the helper still listens after its last session")
	}
}

// A stop without this run's secret, as from a program on a server, which
// holds the key but not the stop file, is refused, and both sides say so.
func TestStopWrongSecret(t *testing.T) {
	h := startHelperWith(t, Settings{Stop: stopNow})
	other := filepath.Join(t.TempDir(), "redit-local.stop")
	writeFiles(t, map[string]string{other: strings.Repeat("ab", proto.StopSecretSize)})
	h.open(t) // the refusal names no open file
	s, _, errs := newStopper(h.port(t), h.Key, other)
	stopWith(t, s, exitFailed)
	says(t, errs, output.StopSecretRefused(h.port(t), other, stopHint))
	says(t, h.errs, output.HelperStopRefused())
	h.stillServes(t)
}

// Without the stop file, redit-local stop says so and how to stop it.
func TestStopNoSecret(t *testing.T) {
	h := startHelper(t)
	missing := filepath.Join(t.TempDir(), "redit-local.stop")
	s, _, errs := newStopper(h.port(t), h.Key, missing)
	stopWith(t, s, exitFailed)
	if line := errs.next(
		t,
	); !strings.HasPrefix(
		line,
		"Problem: redit-local stop cannot read the stop file "+missing,
	) {
		t.Errorf("said %q", line)
	}
	h.stillServes(t)
}

// With nothing on the port there is nothing to stop, which is no problem.
func TestStopNotRunning(t *testing.T) {
	t.Parallel()
	port := freePort(t)
	s, out, _ := newStopper(port, make([]byte, proto.KeySize), "none")
	stopWith(t, s, exitOK)
	says(t, out, output.StopNotRunning(port))
}

// A computer with no key yet cannot have a helper of its own running: with
// nothing on the port it is Not running, as usual, and with something there
// the missing key is the problem (RD-48).
func TestStopNoKey(t *testing.T) { // not parallel: startHelper sets the environment
	noKey := &KeyError{File: "key", Err: fs.ErrNotExist}
	port := freePort(t)
	s, out, _ := newStopper(port, nil, "none")
	s.noKey = noKey
	stopWith(t, s, exitOK)
	says(t, out, output.StopNotRunning(port))

	h := startHelper(t)
	s, _, errs := newStopper(h.port(t), nil, h.stopFile)
	s.noKey = noKey
	stopWith(t, s, exitFailed)
	says(t, errs, startProblem(noKey, "s.toml"))
	h.stillServes(t)
}

// A program that does not pass the handshake is not asked anything, and
// each kind is said: another key, another version, not redit-local at all.
func TestStopOtherPrograms(t *testing.T) {
	t.Run("another key", func(t *testing.T) {
		h := startHelper(t)
		s, _, errs := newStopper(h.port(t), make([]byte, proto.KeySize), h.stopFile)
		stopWith(t, s, exitFailed)
		says(t, errs, output.StopWrongKey(h.port(t), stopHint))
		says(t, h.errs, output.HelperWrongKey())
		h.stillServes(t)
	})
	t.Run("another version", func(t *testing.T) {
		port := answerOnce(t, func(c net.Conn) { testutil.AnswerOtherVersion(c) })
		s, _, errs := newStopper(port, make([]byte, proto.KeySize), "none")
		stopWith(t, s, exitFailed)
		says(t, errs, output.StopOther(port, stopHint))
	})
	t.Run("not redit-local", func(t *testing.T) {
		port := answerOnce(t, notRedit)
		s, _, errs := newStopper(port, make([]byte, proto.KeySize), "none")
		stopWith(t, s, exitFailed)
		says(t, errs, output.PortInUse(port, "s.toml"))
	})
}

// fakeHelper answers one connection with the handshake under key, then does
// what serve does.
func fakeHelper(t *testing.T, key []byte, serve func(*proto.Conn)) int {
	t.Helper()
	return answerOnce(t, func(raw net.Conn) {
		if conn, err := proto.HandshakeHelper(
			raw,
			func(string) []byte { return key },
			rand.Reader,
		); err == nil {
			serve(conn)
		}
	})
}

// secretFile writes a stop file and gives its path.
func secretFile(t *testing.T) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "redit-local.stop")
	writeFiles(t, map[string]string{file: strings.Repeat("ab", proto.StopSecretSize)})
	return file
}

// A redit-local run from before stop reads it as a message it does not know
// and closes the connection, which is said as another version; one that
// answers with something else is said as a failure.
func TestStopOlderHelper(t *testing.T) {
	t.Parallel()
	key := make([]byte, proto.KeySize)
	port := fakeHelper(t, key, func(conn *proto.Conn) { _, _ = conn.Receive() })
	s, _, errs := newStopper(port, key, secretFile(t))
	stopWith(t, s, exitFailed)
	says(t, errs, output.StopOther(port, stopHint))
	port = fakeHelper(t, key, func(conn *proto.Conn) {
		if _, err := conn.Receive(); err == nil {
			_ = conn.Send(proto.Message{Type: proto.TypeClosed})
		}
	})
	s.port = port
	stopWith(t, s, exitFailed)
	says(t, errs, output.StopUnexpected(port, "closed"))
}

// A helper that closes the stop's connection without an answer and then no
// longer answers stopped meanwhile, as when two stops come at once: that is
// said as stopped, not as another program.
func TestStopHelperWentAway(t *testing.T) {
	t.Parallel()
	key := make([]byte, proto.KeySize)
	ln, err := Listen(t.Context(), 0)
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		raw, err := ln.Accept()
		_ = ln.Close() // it stops listening, as a helper that stops does
		if err != nil {
			return
		}
		if conn, err := proto.HandshakeHelper(
			raw,
			func(string) []byte { return key },
			rand.Reader,
		); err == nil {
			_, _ = conn.Receive()
		}
		_ = raw.Close()
	}()
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("listening on %v", ln.Addr())
	}
	s, out, _ := newStopper(addr.Port, key, secretFile(t))
	stopWith(t, s, exitOK)
	says(t, out, output.StopDone(nil, "sessions"))
}

// A helper that says it stops but does not end is said as still running.
func TestStopStillRuns(t *testing.T) {
	t.Parallel()
	key := make([]byte, proto.KeySize)
	hold := make(chan struct{})
	t.Cleanup(func() { close(hold) })
	port := fakeHelper(t, key, func(conn *proto.Conn) {
		if _, err := conn.Receive(); err == nil {
			_ = conn.Send(proto.Message{Type: proto.TypeStopping})
			<-hold
		}
	})
	s, _, errs := newStopper(port, key, secretFile(t))
	s.endTimeout = 2 * time.Second
	stopWith(t, s, exitFailed)
	says(t, errs, output.StopStillRuns(port, 2, stopHint))
}

// redit-local stop reads its port and key where redit-local keeps them.
func TestMainStop(t *testing.T) {
	placesIn(t)
	port := freePort(t)
	writeSetup(t, port)
	// A key others can read does not keep stop from working: the stop file
	// proves this computer (decision 0010).
	keyFile, err := KeyFile()
	if err != nil {
		t.Fatal(err)
	}
	shareWithOthers(t, keyFile)
	out := new(strings.Builder)
	if status := Main([]string{"stop"}, strings.NewReader(""), out, out); status != exitOK {
		t.Errorf("status %d: %s", status, out)
	}
	if got, want := out.String(), output.StopNotRunning(port)+"\n"; got != want {
		t.Errorf("said %q, want %q", got, want)
	}
}

// On a computer with no key yet, redit-local stop says Not running, read from
// the real places, where the key file is missing (RD-48).
func TestMainStopNoKey(t *testing.T) {
	placesIn(t)
	port := freePort(t)
	writeSetup(t, port)
	keyFile, err := KeyFile()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(keyFile); err != nil {
		t.Fatal(err)
	}
	out := new(strings.Builder)
	if status := Main([]string{"stop"}, strings.NewReader(""), out, out); status != exitOK {
		t.Errorf("status %d: %s", status, out)
	}
	if got, want := out.String(), output.StopNotRunning(port)+"\n"; got != want {
		t.Errorf("said %q, want %q", got, want)
	}
}

// redit-local run, started without a terminal, says so in its Ready line,
// which comes as a notification with notifications = "all"; it writes its
// stop file, which redit-local stop reads to stop it, and removes it as it
// ends.
func TestRunWithoutTerminal(t *testing.T) {
	placesIn(t)
	port := freePort(t)
	writeSetup(t, port)
	addSetting(t, "notifications = 'all'\n")
	seen := &notices{}
	notifyHere, inTerminal = seen.notify, func() bool { return false }
	t.Cleanup(func() { notifyHere, inTerminal = noNotify, func() bool { return true } })
	out, errs := make(lines, 10), make(lines, 10)
	status := make(chan int, 1)
	go func() { status <- Run(t.Context(), out, errs) }()
	ready := output.HelperReady(port, false)
	says(t, out, ready)
	stopRun(t, status)
	if !slices.Contains(seen.all(), notification{ready, false}) {
		t.Errorf("notifications %v, want the Ready line", seen.all())
	}
	file, _ := StopFile()
	if _, err := os.Stat(file); err == nil {
		t.Error("the stop file was left behind")
	}
}

// A stop file that cannot be written is said, and then no stop is taken; a
// stop file another run replaced is left to that run.
func TestKeepStopSecret(t *testing.T) {
	t.Parallel()
	errs := make(lines, 10)
	h := &Helper{Out: io.Discard, Errors: errs}
	folder := filepath.Join(t.TempDir(), "redit-local.stop")
	writeFiles(t, map[string]string{filepath.Join(folder, "in the way"): ""})
	h.keepStopSecret(folder)()
	if line := errs.next(
		t,
	); !strings.HasPrefix(
		line,
		"Problem: redit-local could not write its stop file "+folder,
	) {
		t.Errorf("said %q", line)
	}
	if len(h.stopSecret) != 0 {
		t.Error("a secret was kept that no file holds")
	}
	file := filepath.Join(t.TempDir(), "redit-local.stop")
	remove := h.keepStopSecret(file)
	writeFiles(t, map[string]string{file: strings.Repeat("cd", proto.StopSecretSize)})
	remove()
	if _, err := os.Stat(file); err != nil {
		t.Errorf("the other run's stop file was removed: %v", err)
	}
}

// A name redit sent as a whole path of the longest size still fits a busy
// message once its server is added.
func TestDisplayPathsFit(t *testing.T) {
	t.Parallel()
	long := "/" + strings.Repeat("a", proto.MaxPathSize-1)
	name := displayPaths(output.FromServer([]string{long}, "web1"))[0]
	if len(name) > proto.MaxPathSize || !strings.HasSuffix(name, " from web1") {
		t.Errorf("a name of %d bytes, ending %q", len(name), name[len(name)-12:])
	}
}

// Once as many folders of sessions whose connection dropped are waiting as
// the helper allows, it refuses a new session with not-opened and says why
// and where, deleting none of them; one fewer, and it opens.
func TestHelperRefusesPastDropped(t *testing.T) {
	h := startHelper(t)
	leaveDropped(t, h.Sessions, maxDropped-1)
	open := proto.Message{
		Type:  proto.TypeOpen,
		Host:  "web1",
		Files: []proto.File{{Path: "/etc/hosts", Content: []byte("a\n")}},
	}
	conn, _, err := h.connect(t, h.Key)
	if err != nil {
		t.Fatal(err)
	}
	if opened := exchange(t, conn, open); opened.Type != proto.TypeOpened {
		t.Fatalf("one fewer than the most: %+v, want opened", opened)
	}
	h.out.next(t) // Opened
	h.waitForEditor(t)
	if err = conn.Send(
		proto.Message{Type: proto.TypeDone, Outcome: proto.OutcomeCancelled},
	); err != nil {
		t.Fatal(err)
	}
	h.out.next(t) // Cancelled, kept unmarked
	leaveDropped(t, h.Sessions, 1)
	again, _, err := h.connect(t, h.Key)
	if err != nil {
		t.Fatal(err)
	}
	if err = again.Send(open); err != nil {
		t.Fatal(err)
	}
	if _, err := again.Receive(); !proto.Reported(err, proto.CodeNotOpened) {
		t.Errorf("got %v, want not-opened", err)
	}
	says(
		t,
		h.errs,
		output.HelperNotOpenedDropped([]string{"hosts"}, "web1", maxDropped, h.Sessions),
	)
	if got := CountDropped(h.Sessions, time.Now()); got != maxDropped {
		t.Errorf("%d marked folders, want all %d kept", got, maxDropped)
	}
}

// The helper lets in at most maxPerMinute sessions in any minute; past that
// it refuses, saying so at most once a minute, also while the sessions before
// age out one by one and let one more in each time.
func TestAdmit(t *testing.T) {
	t.Parallel()
	s := newServing(t.Context(), nil)
	start := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	for i := range maxPerMinute { // one every second
		if ok, _ := s.admit(start.Add(time.Duration(i) * time.Second)); !ok {
			t.Fatalf("session %d refused", i+1)
		}
	}
	spoken := 0
	for second := 30; second < 90; second++ { // a flood, while the first ones age out
		for range 3 {
			if _, speak := s.admit(start.Add(time.Duration(second) * time.Second)); speak {
				spoken++
			}
		}
	}
	if spoken != 1 {
		t.Errorf("said %d times in a minute of refusals, want once", spoken)
	}
	if _, speak := s.admit(start.Add(91 * time.Second)); !speak {
		t.Error("not said again once a minute had passed")
	}
}

// A session refused for coming too fast gets not-opened, no folder, and the
// line with its notification once; the next is refused without either.
func TestHelperRefusesTooFast(t *testing.T) {
	t.Parallel()
	var seen notices
	errs := make(lines, 2)
	key := make([]byte, proto.KeySize)
	h := &Helper{
		Key:      key,
		Sessions: t.TempDir(),
		Out:      io.Discard,
		Errors:   errs,
		Notify:   seen.notify,
	}
	asServer(t, h)
	s := newServing(t.Context(), nil)
	for range maxPerMinute {
		s.admit(time.Now())
	}
	open := proto.Message{
		Type:  proto.TypeOpen,
		Host:  "web1",
		Files: []proto.File{{Path: "/etc/hosts"}},
	}
	for attempt := range 2 {
		client, server := net.Pipe()
		go h.serve(s, server)
		conn, err := proto.HandshakeRedit(client, key, rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		if err := conn.Send(open); err != nil {
			t.Fatal(err)
		}
		if _, err := conn.Receive(); !proto.Reported(err, proto.CodeNotOpened) {
			t.Errorf("attempt %d: %v, want not-opened", attempt+1, err)
		}
		_ = client.Close()
	}
	says(t, errs, output.HelperNotOpenedTooFast([]string{"hosts"}, "web1", maxPerMinute))
	select {
	case line := <-errs:
		t.Errorf("said again: %q", line)
	default:
	}
	seen.mu.Lock()
	defer seen.mu.Unlock()
	if len(seen.seen) != 1 || !seen.seen[0].problem {
		t.Errorf("notifications %+v, want one problem", seen.seen)
	}
	if entries, _ := os.ReadDir(h.Sessions); len(entries) != 0 {
		t.Errorf("a session folder was made: %v", entries)
	}
}

// A place to read a large message is given back once a message cut short
// ends, and held for a whole one until the session lets it go, once its
// files are on disk (RD-64, RD-89).
func TestGreetGivesPlacesBack(t *testing.T) {
	t.Parallel()
	for _, cut := range []bool{false, true} {
		key := make([]byte, proto.KeySize)
		h := &Helper{Key: key, Sessions: t.TempDir(), Out: io.Discard, Errors: io.Discard}
		asServer(t, h)
		s := newServing(t.Context(), &fakeListener{closed: make(chan struct{})})
		helperEnd, reditEnd := net.Pipe()
		greeted := make(chan greeting, 1)
		go func() {
			g, ok := h.greet(s, idle.New(helperEnd))
			if !ok {
				g = greeting{}
			}
			greeted <- g
		}()
		conn, err := proto.HandshakeRedit(reditEnd, key, rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		if cut { // a length that promises a large body, then the end
			_, _ = reditEnd.Write([]byte{0, 1, 0, 0, '{'})
			_ = reditEnd.Close()
		} else if err := conn.Send(proto.Message{Type: proto.TypeOpen, Files: []proto.File{
			{Path: "/etc/hosts", Content: make([]byte, proto.SmallFrame)},
		}}); err != nil {
			t.Fatal(err)
		}
		g := <-greeted
		if ok := g.conn != nil; ok == cut {
			t.Errorf("cut %v: greeted %v", cut, ok)
		}
		if want := map[bool]int{true: 0, false: 1}[cut]; len(s.opening) != want {
			t.Errorf("cut %v: %d places taken, want %d", cut, len(s.opening), want)
		}
		if !cut {
			g.release()
			g.release() // once only
			if len(s.opening) != 0 {
				t.Errorf("released: %d places still taken", len(s.opening))
			}
		}
		_ = helperEnd.Close()
		_ = reditEnd.Close()
	}
}

// With every place to read a large message taken, redit's open message with
// files is read and dropped, and redit hears the helper was full, through
// the deadlines greet sets; redit-local stop's small message still gets in
// (RD-64).
func TestGreetWhenOpeningFull(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name string
		send proto.Message
		ok   bool
	}{
		{"open", proto.Message{Type: proto.TypeOpen, Files: []proto.File{
			{Path: "/etc/hosts", Content: make([]byte, proto.SmallFrame)},
		}}, false},
		{"stop", proto.Message{Type: proto.TypeStop, Proof: make([]byte, proto.StopSecretSize)}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			key := make([]byte, proto.KeySize)
			h := &Helper{Key: key, Sessions: t.TempDir(), Out: io.Discard, Errors: io.Discard}
			asServer(t, h)
			s := newServing(t.Context(), &fakeListener{closed: make(chan struct{})})
			for range maxOpening {
				s.opening <- struct{}{}
			}
			helperEnd, reditEnd := net.Pipe()
			defer helperEnd.Close() //nolint:errcheck // a test pipe.
			defer reditEnd.Close()  //nolint:errcheck // a test pipe.
			greeted := make(chan bool, 1)
			go func() {
				_, ok := h.greet(s, idle.New(helperEnd))
				greeted <- ok
			}()
			conn, err := proto.HandshakeRedit(reditEnd, key, rand.Reader)
			if err != nil {
				t.Fatal(err)
			}
			if err := conn.Send(tt.send); err != nil {
				t.Fatalf("send: %v", err)
			}
			if tt.ok {
				if !<-greeted {
					t.Error("a small message was not let in")
				}
				return
			}
			if _, err := conn.Receive(); !proto.Reported(err, proto.CodeOpeningFull) {
				t.Errorf("redit heard %v, want opening-full", err)
			}
			if <-greeted {
				t.Error("a large message was let in with every place taken")
			}
			if len(s.opening) != maxOpening {
				t.Errorf("%d places taken, want %d as before", len(s.opening), maxOpening)
			}
		})
	}
}

// A stop file another process holds open for a moment at the start, as
// redit-local stop or a second run reading it may, is replaced once it is
// let go, which Windows refuses until then, trying for up to stopFileWait;
// one held longer is said as not written there. Other systems remove an
// open file at once (RD-86).
func TestStopFileHeldAtStart(t *testing.T) {
	t.Parallel()
	for _, held := range []time.Duration{stopFileWait / 5, 2 * stopFileWait} {
		synctest.Test(t, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "redit-local.stop")
			writeFiles(
				t,
				map[string]string{file: strings.Repeat("ab", proto.StopSecretSize) + "\n"},
			)
			open, err := os.Open(file) //nolint:gosec // G304: the test's own file.
			if err != nil {
				t.Fatal(err)
			}
			closed := make(chan struct{})
			go func() {
				time.Sleep(held)
				_ = open.Close()
				close(closed)
			}()
			defer func() { <-closed }() // the bubble ends only with every goroutine in it
			errs := make(lines, 10)
			h := &Helper{Out: io.Discard, Errors: errs, Settings: Settings{Port: 23400}}
			start := time.Now()
			h.keepStopSecret(file)
			if held > stopFileWait && openFilesRefuseRemoval {
				if line := errs.next(
					t,
				); !strings.HasPrefix(line, "Problem: redit-local could not write its stop file "+file) ||
					len(h.stopSecret) != 0 ||
					time.Since(start) < stopFileWait {
					t.Errorf(
						"held %v: said %q after %v, kept %x",
						held,
						line,
						time.Since(start),
						h.stopSecret,
					)
				}
				return
			}
			secret, port, err := readStopFile(file)
			if err != nil || len(h.stopSecret) == 0 || !bytes.Equal(secret, h.stopSecret) ||
				port != 23400 ||
				len(errs) != 0 {
				t.Errorf(
					"held %v: read %x, port %d, %v; kept %x",
					held,
					secret,
					port,
					err,
					h.stopSecret,
				)
			}
		})
	}
}

// The stop file holds the run's secret and its port; one from before
// RD-65.6, with the secret alone, reads with no port.
func TestStopFilePort(t *testing.T) {
	t.Parallel()
	h := &Helper{Out: io.Discard, Errors: io.Discard, Settings: Settings{Port: 23400}}
	file := filepath.Join(t.TempDir(), "redit-local.stop")
	h.keepStopSecret(file)
	secret, port, err := readStopFile(file)
	if err != nil || !bytes.Equal(secret, h.stopSecret) || port != 23400 {
		t.Errorf("read %x, port %d, %v", secret, port, err)
	}
	writeFiles(t, map[string]string{file: strings.Repeat("ab", proto.StopSecretSize) + "\n"})
	if _, port, err := readStopFile(file); err != nil || port != 0 {
		t.Errorf("a stop file without a port: port %d, %v", port, err)
	}
}

// A second redit-local run does not start while one answers on the port its
// stop file names, after the port setting changed; one that holds another
// key, or nothing there, does not stop it (RD-65.6).
func TestRunningElsewhere(t *testing.T) { // not parallel: startHelper sets the environment
	running := startHelper(t)
	dir := t.TempDir()
	stopFile := filepath.Join(dir, "redit-local.stop")
	writeFiles(t, map[string]string{
		stopFile: strings.Repeat(
			"ab",
			proto.StopSecretSize,
		) + "\n" + strconv.Itoa(
			running.port(t),
		) + "\n",
	})
	second := &Helper{
		Key: running.Key, Sessions: filepath.Join(dir, "sessions"),
		Settings: Settings{Port: running.port(t) + 1},
	}
	if got, want := runsElsewhere(
		t.Context(),
		second.Sessions,
		second.Settings.Port,
		second.Key,
	), output.HelperRunsElsewhere(
		running.port(t),
		running.port(t)+1,
	); got != want {
		t.Errorf("said %q, want %q", got, want)
	}
	second.Key = make([]byte, proto.KeySize) // another key: not this computer's helper
	if got := runsElsewhere(
		t.Context(),
		second.Sessions,
		second.Settings.Port,
		second.Key,
	); got != "" {
		t.Errorf("with another key: %q", got)
	}
	second.Key, second.Settings.Port = running.Key, running.port(t)
	if got := runsElsewhere(
		t.Context(),
		second.Sessions,
		second.Settings.Port,
		second.Key,
	); got != "" {
		t.Errorf("on the same port, which Listen decides: %q", got)
	}
	writeFiles(
		t,
		map[string]string{
			stopFile: string(stopFileText(make([]byte, proto.StopSecretSize), closedPort(t))),
		},
	)
	second.Settings.Port = running.port(t) + 1
	if got := runsElsewhere(
		t.Context(),
		second.Sessions,
		second.Settings.Port,
		second.Key,
	); got != "" {
		t.Errorf("with nothing on the stop file's port: %q", got)
	}
}

// redit-local stop asks on the port the stop file names when a helper of
// this computer answers there, as one that runs from before the port setting
// changed does; when none answers there, as after a crash left the file, it
// asks on the setting's port (RD-65.6).
func TestStopFindsThePort(t *testing.T) { // not parallel: startHelper sets the environment
	for _, stale := range []bool{false, true} {
		h := startHelperWith(t, Settings{Stop: stopNow})
		elsewhere := closedPort(t)
		filePort, settingPort := h.port(t), elsewhere
		if stale {
			filePort, settingPort = elsewhere, h.port(t)
		}
		writeFiles(t, map[string]string{h.stopFile: string(stopFileText(h.stopSecret, filePort))})
		s, out, _ := newStopper(settingPort, h.Key, h.stopFile)
		stopWith(t, s, exitOK)
		says(t, out, output.StopDone(nil, "sessions"))
		h.waitEnded(t)
	}
}

// closedPort is a port on 127.0.0.1 where nothing listens, as far as a test
// can tell: one that was just let go.
func closedPort(t *testing.T) int {
	t.Helper()
	ln, err := Listen(t.Context(), 0)
	if err != nil {
		t.Fatal(err)
	}
	addr, ok := ln.Addr().(*net.TCPAddr)
	_ = ln.Close()
	if !ok {
		t.Fatalf("Listen gave %v", ln.Addr())
	}
	return addr.Port
}

// redit-local stop reads the stop file once its handshake passed, so a
// file written after it began, as by a run that just began listening, or
// written over one a killed run left, gives the answering run's secret
// (RD-72).
func TestStopReadsSecretAfterHandshake(t *testing.T) {
	h := startHelper(t)
	file := filepath.Join(t.TempDir(), "redit-local.stop")
	writeFiles(
		t,
		map[string]string{
			file: string(stopFileText(bytes.Repeat([]byte{7}, proto.StopSecretSize), 0)),
		},
	)
	s, out, _ := newStopper(h.port(t), h.Key, file)
	c, err := connectHelper(t.Context(), s.port, s.key)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	text, err := os.ReadFile(h.stopFile)
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, map[string]string{file: string(text)})
	if status := s.ask(t.Context(), c); status != exitOK {
		t.Errorf("status %d", status)
	}
	says(t, out, output.StopDone(nil, s.sessions))
}
