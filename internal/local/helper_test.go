package local

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/orderofdan/redit/internal/testutil"

	"github.com/orderofdan/redit/internal/idle"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// aHelper is a helper serving on 127.0.0.1 with the test binary as its editor,
// a new key and its own sessions folder, until the test ends or stop.
type aHelper struct {
	*Helper
	out, errs lines
	addr      string
	argsFile  string        // where the fake editor writes its arguments
	exited    chan error    // hears each time an editor exits
	ended     chan struct{} // closed when Serve returns
	stopFile  string        // where the helper's stop secret is
	stop      func() error
	later     *atomic.Int64 // how far its clock is ahead, for the limit of sessions a minute
}

func startHelper(t *testing.T, command ...string) aHelper {
	t.Helper()
	return startHelperWith(t, Settings{EditorCommand: command})
}

// startHelperWith starts a helper with the settings, whose editor is the test
// binary when they name none.
func startHelperWith(t *testing.T, settings Settings) aHelper {
	t.Helper()
	h := aHelper{
		out: make(lines, 10), errs: make(lines, 10), argsFile: filepath.Join(t.TempDir(), "args"),
		exited: make(chan error, 10), ended: make(chan struct{}), later: &atomic.Int64{},
	}
	t.Setenv(fakeEditorOut, h.argsFile)
	if len(settings.EditorCommand) == 0 {
		settings.EditorCommand = []string{os.Args[0]}
	}
	key := make([]byte, proto.KeySize)
	_, _ = rand.Read(key)
	h.Helper = &Helper{
		Settings: settings, SettingsFile: "s.toml", Sessions: t.TempDir(),
		Key: key, Out: h.out, Errors: h.errs, editorExited: func(err error) { h.exited <- err },
		clock: func() time.Time { return time.Now().Add(time.Duration(h.later.Load())) },
	}
	if settings.Stop != "" { // read again at each stop, so it is in a file
		h.SettingsFile = filepath.Join(t.TempDir(), "settings.toml")
		writeFiles(t, map[string]string{h.SettingsFile: "stop = '" + settings.Stop + "'\n"})
	}
	asServer(t, h.Helper)
	h.stopFile = filepath.Join(t.TempDir(), "redit-local.stop")
	t.Cleanup(h.keepStopSecret(h.stopFile))
	ln, err := Listen(t.Context(), 0)
	if err != nil {
		t.Fatal(err)
	}
	h.addr = ln.Addr().String()
	ctx, cancel := context.WithCancel(t.Context())
	served := make(chan error, 1)
	go func() {
		served <- h.Serve(ctx, ln)
		close(h.ended)
	}()
	h.stop = sync.OnceValue(func() error {
		cancel()
		return <-served
	})
	t.Cleanup(func() {
		if err := h.stop(); err != nil {
			t.Errorf("Serve: %v", err)
		}
	})
	return h
}

// port is the port the helper listens on.
func (h aHelper) port(t *testing.T) int {
	t.Helper()
	_, port, err := net.SplitHostPort(h.addr)
	if err != nil {
		t.Fatal(err)
	}
	n, err := strconv.Atoi(port)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

// connect connects as redit with the key and passes the handshake.
func (h aHelper) connect(t *testing.T, key []byte) (*proto.Conn, net.Conn, error) {
	t.Helper()
	raw, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", h.addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = raw.Close() })
	conn, err := proto.HandshakeRedit(raw, key, rand.Reader)
	return conn, raw, err
}

// open connects and opens /etc/hosts from web1, and gives the session's copy.
func (h aHelper) open(t *testing.T) (*proto.Conn, net.Conn, string) {
	t.Helper()
	conn, raw, err := h.connect(t, h.Key)
	if err != nil {
		t.Fatal(err)
	}
	open := proto.Message{
		Type:  proto.TypeOpen,
		Host:  "web1",
		Files: []proto.File{{Path: "/etc/hosts", Content: []byte("a\n")}},
	}
	opened := exchange(t, conn, open)
	if opened.Type != proto.TypeOpened || opened.Editor != programName(os.Args[0]) {
		t.Fatalf("opened %+v", opened)
	}
	if line, want := h.out.next(
		t,
	), output.HelperOpened(
		[]string{"hosts"},
		"web1",
		opened.Editor,
	); line != want {
		t.Errorf("said %q, want %q", line, want)
	}
	copies, _ := filepath.Glob(filepath.Join(h.Sessions, "*", "1", "hosts"))
	if len(copies) != 1 {
		t.Fatalf("copies %q", copies)
	}
	h.waitForEditor(t)
	if starts := readStarts(t, h.argsFile); len(starts) != 1 ||
		!slices.Equal(starts[0], []string{copies[0]}) {
		t.Fatalf("the editor was started with %q, want the copy %s", starts, copies[0])
	}
	return conn, raw, copies[0]
}

func exchange(t *testing.T, conn *proto.Conn, m proto.Message) proto.Message {
	t.Helper()
	if err := conn.Send(m); err != nil {
		t.Fatal(err)
	}
	reply, err := conn.Receive()
	if err != nil {
		t.Fatal(err)
	}
	return reply
}

// A session opens the file in the editor, sends the edited copy when asked,
// and deletes the copy after saved or unchanged; after a cancel, a failure or
// a lost connection it keeps it and says where.
func TestHelperSession(t *testing.T) {
	tests := []struct {
		name    string
		outcome proto.Outcome // empty: the connection ends without done
		kept    bool
		why     output.KeptBecause
	}{
		{name: "saved", outcome: proto.OutcomeSaved},
		{name: "unchanged", outcome: proto.OutcomeUnchanged},
		{"cancelled", proto.OutcomeCancelled, true, output.KeptCancelled},
		{"failed", proto.OutcomeFailed, true, output.KeptFailed},
		{"connection lost", "", true, output.KeptConnectionEnded},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := startHelper(t)
			conn, raw, copyFile := h.open(t)
			got, _ := os.ReadFile(copyFile) //nolint:gosec // G304: the session's copy.
			if string(got) != "a\n" {
				t.Errorf("the copy holds %q", got)
			}
			// The folder says what the session is, for redit-local sessions (RD-70).
			dir := filepath.Dir(filepath.Dir(copyFile))
			if a, ok := aboutOf(t, dir); !ok || a.Host != "web1" || !a.Open || a.Kept != "" ||
				len(a.Paths) != 1 {
				t.Errorf("while open, the folder says %+v, %v", a, ok)
			}
			if err := os.WriteFile(copyFile, []byte("b\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			content := exchange(t, conn, proto.Message{Type: proto.TypeFetch})
			if content.Type != proto.TypeContent || len(content.Files) != 1 ||
				string(content.Files[0].Content) != "b\n" ||
				content.Files[0].Path != "hosts" {
				t.Errorf("content %+v", content)
			}
			if tt.outcome == "" {
				_ = raw.Close()
			} else if err := conn.Send(proto.Message{Type: proto.TypeDone, Outcome: tt.outcome}); err != nil {
				t.Fatal(err)
			}
			want := output.HelperFinished(
				[]string{"hosts"},
				"web1",
				tt.outcome == proto.OutcomeSaved,
			)
			if tt.kept {
				want = output.HelperKept([]string{"hosts"}, []string{copyFile}, tt.why)
			}
			if line := h.out.next(t); line != want {
				t.Errorf("said %q, want %q", line, want)
			}
			if _, err := os.Stat(copyFile); (err == nil) != tt.kept {
				t.Errorf("the copy is there: %v, want %v", err == nil, tt.kept)
			}
			if tt.kept {
				if a, ok := aboutOf(
					t,
					dir,
				); !ok || a.Open || a.Kept != keptWords[tt.why] ||
					a.Host != "web1" {
					t.Errorf("once kept, the folder says %+v, %v", a, ok)
				}
			}
			// Only a dropped connection marks the folder it leaves (RD-40).
			mark := filepath.Join(dir, droppedMark)
			if _, err := os.Stat(
				mark,
			); (err == nil) != (tt.kept && tt.why == output.KeptConnectionEnded) {
				t.Errorf("marked as dropped: %v", err == nil)
			}
		})
	}
}

// waitForEditor waits until the session's editors have ended, which the
// helper hears once for all of a session's starts, and fails the test if they
// failed.
func (h aHelper) waitForEditor(t *testing.T) {
	t.Helper()
	if err := h.editorEnded(t); err != nil {
		t.Fatalf("the fake editor failed: %v", err)
	}
}

// editorEnded waits for the fake editor to exit and gives how it ended.
func (h aHelper) editorEnded(t *testing.T) error {
	t.Helper()
	select {
	case err := <-h.exited:
		return err
	case <-time.After(10 * time.Second):
		t.Fatal("the fake editor did not run")
		return nil
	}
}

// openSeveral opens the files, with the content "a\n" except the last, which
// the fake editor edits, and gives the copies in the order sent.
func (h aHelper) openSeveral(t *testing.T, paths ...string) (*proto.Conn, []string) {
	t.Helper()
	conn, _, err := h.connect(t, h.Key)
	if err != nil {
		t.Fatal(err)
	}
	open := proto.Message{Type: proto.TypeOpen, Host: "web1"}
	for i, p := range paths {
		content := "a\n"
		if i == len(paths)-1 {
			content = editMe
		}
		open.Files = append(open.Files, proto.File{Path: p, Content: []byte(content)})
	}
	if opened := exchange(t, conn, open); opened.Type != proto.TypeOpened {
		t.Fatalf("opened %+v", opened)
	}
	h.waitForEditor(t)
	copies := make([]string, len(paths))
	for i, p := range paths {
		found, _ := filepath.Glob(filepath.Join(h.Sessions, "*", strconv.Itoa(i+1), path.Base(p)))
		if len(found) != 1 {
			t.Fatalf("copies of %s: %q", p, found)
		}
		copies[i] = found[0]
	}
	return conn, copies
}

// Several files open in one editor, or in one editor each with a window per
// file, and come back together, named as redit names them.
func TestHelperSeveralFiles(t *testing.T) {
	for _, perFile := range []bool{false, true} {
		t.Run(fmt.Sprintf("window per file %v", perFile), func(t *testing.T) {
			h := startHelperWith(t, Settings{WindowPerFile: perFile})
			conn, copies := h.openSeveral(t, "/etc/a.d/x.conf", "/etc/b.d/x.conf")
			want := [][]string{copies}
			if perFile {
				want = [][]string{{copies[0]}, {copies[1]}}
			}
			if starts := readStarts(t, h.argsFile); !slices.EqualFunc(starts, want, slices.Equal) {
				t.Errorf("the editor was started with %q, want %q", starts, want)
			}
			names := []string{"/etc/a.d/x.conf", "/etc/b.d/x.conf"}
			if line := h.out.next(
				t,
			); line != output.HelperOpened(
				names,
				"web1",
				programName(os.Args[0]),
			) {
				t.Errorf("said %q", line)
			}
			content := exchange(t, conn, proto.Message{Type: proto.TypeFetch})
			if len(content.Files) != 2 || string(content.Files[0].Content) != "a\n" ||
				string(content.Files[1].Content) != edited || content.Files[1].Path != names[1] {
				t.Errorf("content %+v", content)
			}
		})
	}
}

// Edited copies that are each small enough, but together larger than one
// message holds, are not sent: the helper says so, and redit asks again.
func TestHelperTooMuchTogether(t *testing.T) {
	h := startHelper(t)
	var paths []string
	for i := range proto.MaxTotalSize/proto.MaxFileSize + 1 {
		paths = append(paths, "/etc/"+strconv.Itoa(i))
	}
	conn, copies := h.openSeveral(t, paths...)
	h.out.next(t) // Opened
	large := bytes.Repeat([]byte("a"), proto.MaxTotalSize/len(copies)+1)
	for _, c := range copies {
		if err := os.WriteFile(c, large, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := conn.Send(proto.Message{Type: proto.TypeFetch}); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Receive(); !proto.Reported(err, proto.CodeNotRead) {
		t.Errorf("reply %v, want not-read", err)
	}
	names := core.DisplayNames(paths)
	if line := h.errs.next(t); line != output.HelperTooMuch(names) {
		t.Errorf("said %q, want %q", line, output.HelperTooMuch(names))
	}
}

// An editor that does not start is reported on both sides, and leaves no copy.
func TestHelperEditorFails(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "editor.exe")
	h := startHelper(t, missing)
	conn, _, err := h.connect(t, h.Key)
	if err != nil {
		t.Fatal(err)
	}
	if err = conn.Send(
		proto.Message{Type: proto.TypeOpen, Files: []proto.File{{Path: "/etc/hosts"}}},
	); err != nil {
		t.Fatal(err)
	}
	_, err = conn.Receive()
	if !proto.Reported(err, proto.CodeNotOpened) {
		t.Errorf("redit got %v, want the code %s", err, proto.CodeNotOpened)
	}
	want := output.EditorNotFound(programName(missing), missing, "s.toml")
	if line := h.errs.next(t); line != want {
		t.Errorf("said %q, want %q", line, want)
	}
	if entries, _ := os.ReadDir(h.Sessions); len(entries) != 0 {
		t.Errorf("a session folder was left: %v", entries)
	}
}

// A copy that cannot be read is reported on both sides, and the session goes
// on to its end.
func TestHelperCopyNotRead(t *testing.T) {
	h := startHelper(t)
	conn, _, copyFile := h.open(t)
	if err := os.WriteFile(
		copyFile,
		bytes.Repeat([]byte("x"), proto.MaxFileSize+1),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
	if err := conn.Send(proto.Message{Type: proto.TypeFetch}); err != nil {
		t.Fatal(err)
	}
	_, err := conn.Receive()
	if !proto.Reported(err, proto.CodeNotRead) {
		t.Errorf("redit got %v, want the code %s", err, proto.CodeNotRead)
	}
	if line, want := h.errs.next(
		t,
	), output.HelperNotRead(
		"hosts",
		copyFile,
		core.ErrTooLarge,
	); line != want {
		t.Errorf("said %q, want %q", line, want)
	}
	if err := conn.Send(
		proto.Message{Type: proto.TypeDone, Outcome: proto.OutcomeFailed},
	); err != nil {
		t.Fatal(err)
	}
	want := output.HelperKept([]string{"hosts"}, []string{copyFile}, output.KeptFailed)
	if line := h.out.next(t); line != want {
		t.Errorf("said %q, want %q", line, want)
	}
}

// A program without the key is refused and told so, and one that sends files
// before the handshake gets nothing; neither makes a session.
func TestHelperStranger(t *testing.T) {
	h := startHelper(t)
	if _, _, err := h.connect(t, make([]byte, proto.KeySize)); !errors.Is(err, proto.ErrWrongKey) {
		t.Errorf("a stranger's handshake: %v, want ErrWrongKey", err)
	}
	if line, want := h.errs.next(t), output.HelperWrongKey(); line != want {
		t.Errorf("said %q, want %q", line, want)
	}
	raw, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", h.addr)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close() //nolint:errcheck // read to the end below.
	if _, err := raw.Write([]byte("\x00\x00\x00\x0f{\"type\":\"open\"}")); err != nil {
		t.Fatal(err)
	}
	if reply, err := io.ReadAll(raw); err != nil || len(reply) != 0 {
		t.Errorf("a stranger got %q, %v", reply, err)
	}
	if entries, _ := os.ReadDir(h.Sessions); len(entries) != 0 {
		t.Errorf("a stranger made a session: %v", entries)
	}
}

// Stopping the helper in the middle of a session keeps the edited copy and
// says why.
func TestHelperStopped(t *testing.T) {
	h := startHelper(t)
	_, _, copyFile := h.open(t)
	if err := h.stop(); err != nil {
		t.Errorf("Serve: %v", err)
	}
	want := output.HelperKept([]string{"hosts"}, []string{copyFile}, output.KeptStopped)
	if line := h.out.next(t); line != want {
		t.Errorf("said %q, want %q", line, want)
	}
	if _, err := os.Stat(copyFile); err != nil {
		t.Errorf("the copy is gone: %v", err)
	}
}

// letGo checks that serve lets a connection go after the deadline, not before.
func letGo(t *testing.T, done <-chan struct{}, deadline time.Duration) {
	t.Helper()
	time.Sleep(deadline - time.Second) // in a synctest bubble: no real wait
	synctest.Wait()
	select {
	case <-done:
		t.Fatalf("let go before %v", deadline)
	default:
	}
	time.Sleep(2 * time.Second)
	synctest.Wait()
	select {
	case <-done:
	default:
		t.Fatalf("still held after %v", deadline)
	}
}

// A stranger who connects and says nothing is let go after 10 seconds, as is
// one who sends a byte now and then, and a redit that passes the handshake
// but sends no files after 30 more; none leaves a session.
func TestHelperDeadlines(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		key := make([]byte, proto.KeySize)
		h := &Helper{Key: key, Sessions: t.TempDir(), Out: io.Discard, Errors: io.Discard}
		asServer(t, h)
		serve := func() (net.Conn, <-chan struct{}) {
			client, server := net.Pipe()
			done := make(chan struct{})
			go func() {
				h.serve(newServing(t.Context(), nil), server)
				close(done)
			}()
			t.Cleanup(func() { _ = client.Close() })
			return client, done
		}
		_, done := serve()
		letGo(t, done, handshakeTimeout)
		// One who sends a frame's body a byte at a time is let go at the same
		// deadline: the handshake has one for all of it (RD-27).
		client, done := serve()
		trickled := make(chan struct{})
		go func() {
			defer close(trickled)
			if _, err := client.Write([]byte{0, 0, 1, 0}); err != nil { // a 256-byte frame
				return
			}
			for {
				time.Sleep(handshakeTimeout / 4)
				if _, err := client.Write([]byte{'x'}); err != nil {
					return // let go
				}
			}
		}()
		letGo(t, done, handshakeTimeout)
		<-trickled
		client, done = serve()
		if _, err := proto.HandshakeRedit(client, key, rand.Reader); err != nil {
			t.Fatal(err)
		}
		letGo(t, done, openTimeout)
		if entries, _ := os.ReadDir(h.Sessions); len(entries) != 0 {
			t.Errorf("a session was made: %v", entries)
		}
	})
}

// fakeListener gives what accept gives, and records that it was closed.
type fakeListener struct {
	accept func() (net.Conn, error)
	closed chan struct{}
	once   sync.Once
}

func (l *fakeListener) Accept() (net.Conn, error) { return l.accept() }

func (l *fakeListener) Close() error {
	l.once.Do(func() { close(l.closed) })
	return nil
}

func (*fakeListener) Addr() net.Addr { return &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)} }

// An Accept error that passes, as running out of file handles does, is said
// once a minute at most, also when a connection comes between failures, and
// tried again after a pause, rather than ending the helper; the helper then
// ends only when asked (RD-65.6).
func TestServeAcceptPasses(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		errs := make(lines, 5)
		h := &Helper{Out: io.Discard, Errors: errs}
		var tries atomic.Int32
		ln := &fakeListener{closed: make(chan struct{})}
		ln.accept = func() (net.Conn, error) {
			switch tries.Add(1) {
			case 1, 2, 4: // failures with a success between, as near the limit
				return nil, acceptPassing[0]
			case 3:
				conn, other := net.Pipe()
				_ = other.Close() // a connection that ends at once
				return conn, nil
			}
			<-ln.closed
			return nil, net.ErrClosed
		}
		ctx, cancel := context.WithCancel(t.Context())
		served := make(chan error, 1)
		go func() { served <- h.Serve(ctx, ln) }()
		time.Sleep(time.Second) // longer than the pauses between the three tries
		synctest.Wait()         // the fourth try waits for a connection
		if n := tries.Load(); n != 5 {
			t.Errorf("%d tries, want 5", n)
		}
		if line := errs.next(t); line != output.AcceptFailing(acceptPassing[0]) || len(errs) > 0 {
			t.Errorf("said %q, then %d more lines", line, len(errs))
		}
		cancel()
		if err := <-served; err != nil {
			t.Errorf("Serve: %v", err)
		}
	})
}

// A listener that fails stops the helper at once: it is closed, the problem
// is said, and Serve returns the error.
func TestServeAcceptFails(t *testing.T) {
	t.Parallel()
	errs := make(lines, 1)
	h := &Helper{Out: io.Discard, Errors: errs}
	failure := errors.New("too many open files")
	ln := &fakeListener{
		accept: func() (net.Conn, error) { return nil, failure },
		closed: make(chan struct{}),
	}
	if err := h.Serve(t.Context(), ln); !errors.Is(err, failure) {
		t.Errorf("Serve: %v, want the accept error", err)
	}
	if line := errs.next(t); line != output.AcceptFailed(failure) {
		t.Errorf("said %q", line)
	}
	select {
	case <-ln.closed:
	default:
		t.Error("the listener was left open")
	}
}

// A connection accepted as the helper stops gets nothing and is closed.
func TestServeAcceptedAtStop(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	client, server := net.Pipe()
	defer client.Close() //nolint:errcheck // read to the end below.
	ln := &fakeListener{closed: make(chan struct{}), accept: func() (net.Conn, error) {
		cancel()
		return server, nil
	}}
	h := &Helper{Out: io.Discard, Errors: io.Discard}
	if err := h.Serve(ctx, ln); err != nil {
		t.Errorf("Serve: %v", err)
	}
	if got, err := io.ReadAll(client); err != nil || len(got) != 0 {
		t.Errorf("the connection got %q, %v; want nothing and its end", got, err)
	}
}

// A reply redit takes nothing of for 30 seconds ends the session.
func TestSendDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, server := net.Pipe()
		defer client.Close() //nolint:errcheck // a test pipe.
		_, conn := testutil.Handshaken(t, client, server)
		done := make(chan struct{})
		go func() {
			out := &sender{raw: idle.New(server), conn: conn}
			if out.send(proto.Message{Type: proto.TypeOpened, Editor: "Fake"}) == nil {
				t.Error("a reply nobody took was sent")
			}
			close(done)
		}()
		letGo(t, done, sendTimeout)
	})
}

// A large message on a slow link takes as long as it needs on the helper's
// side: an open that keeps moving is read to the end, and a reply redit keeps
// taking is sent whole, each over many times its deadline (RD-27).
func TestHelperWaitsForProgress(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		key := make([]byte, proto.KeySize)
		h := &Helper{Key: key, Sessions: t.TempDir(), Out: io.Discard, Errors: io.Discard}
		asServer(t, h)
		client, server := net.Pipe()
		defer client.Close() //nolint:errcheck // a test pipe.
		raw := idle.New(server)
		greeted := make(chan *proto.Conn, 1)
		go func() {
			g, _ := h.greet(newServing(t.Context(), nil), raw)
			greeted <- g.conn
		}()
		slow := testutil.Slow{
			Conn:  client,
			Every: handshakeTimeout / 8,
		} // the handshake, 6 waits, fits its deadline
		redit, err := proto.HandshakeRedit(slow, key, rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		files := testutil.BigFiles()
		start := time.Now()
		if err := redit.Send(
			proto.Message{Type: proto.TypeOpen, Host: "web1", Files: files},
		); err != nil {
			t.Fatal(err)
		}
		conn := <-greeted
		if took := time.Since(start); conn == nil || took <= openTimeout {
			t.Fatalf(
				"the open took %v and was taken: %v; want it taken after more than %v",
				took,
				conn != nil,
				openTimeout,
			)
		}
		sent := make(chan error, 1)
		go func() {
			sent <- (&sender{raw: raw, conn: conn}).send(proto.Message{Type: proto.TypeContent, Files: files})
		}()
		start = time.Now()
		if m, err := redit.Receive(); err != nil || len(m.Files) != 1 ||
			len(m.Files[0].Content) != len(files[0].Content) {
			t.Errorf("the reply: %v", err)
		}
		if err := <-sent; err != nil || time.Since(start) <= sendTimeout {
			t.Errorf(
				"the reply took %v: %v; want it sent after more than %v",
				time.Since(start),
				err,
				sendTimeout,
			)
		}
	})
}

// An editor that waits tells redit when it closes, once, after opened says it
// waits; one that exits within the hand-on time, as a launcher that hands the
// files to another program does, does not, and nor does one that ends with a
// problem, as a crash does, which the helper says instead, so the question
// in the SSH terminal decides (RD-63).
func TestHelperClosed(t *testing.T) {
	for _, tt := range []struct {
		name       string
		handedOn   time.Duration
		fails      bool
		wantClosed bool
	}{
		{"closed", time.Nanosecond, false, true},
		{"handed on", time.Hour, false, false},
		{"crashed", time.Nanosecond, true, false},
		{"failed while handing on", time.Hour, true, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.fails {
				t.Setenv(fakeEditorFails, "1")
			}
			h := startHelperWith(t, Settings{EditorWaits: true})
			h.handedOn = tt.handedOn
			conn, _, err := h.connect(t, h.Key)
			if err != nil {
				t.Fatal(err)
			}
			open := proto.Message{
				Type:  proto.TypeOpen,
				Files: []proto.File{{Path: "/etc/hosts", Content: []byte("a\n")}},
			}
			if opened := exchange(t, conn, open); opened.Type != proto.TypeOpened || !opened.Waits {
				t.Fatalf("opened %+v, want one that waits", opened)
			}
			if err := h.editorEnded(t); (err != nil) != tt.fails {
				t.Fatalf("the fake editor ended with %v; want a failure: %v", err, tt.fails)
			}
			if tt.fails && tt.handedOn < time.Hour {
				want := output.HelperEditorFailed(
					[]string{"hosts"},
					"web1",
					h.Settings.ChosenEditor().Display,
					1,
				)
				if line := h.errs.next(t); line != want {
					t.Errorf("said %q, want %q", line, want)
				}
			}
			if len(h.errs) > 0 {
				t.Errorf("also said %q", h.errs.next(t))
			}
			if tt.wantClosed {
				if closed, err := conn.Receive(); err != nil || closed.Type != proto.TypeClosed {
					t.Fatalf("after the editor exited: %+v, %v; want closed", closed, err)
				}
			}
			// The content comes next: nothing else, a closed message least of all
			// when the editor handed the files on.
			if content := exchange(
				t,
				conn,
				proto.Message{Type: proto.TypeFetch},
			); content.Type != proto.TypeContent {
				t.Errorf("after a fetch: %+v", content)
			}
		})
	}
}

// collect passes on how an editor that waits ended only after the hand-on
// time, whatever its exit status, so a launcher that fails as it hands the
// files on is never taken as a crash; and never for an editor that does not
// wait (RD-63).
func TestCollect(t *testing.T) {
	t.Parallel()
	failed := errors.New("exit status 1")
	for _, tt := range []struct {
		name     string
		handedOn time.Duration
		waits    bool
		want     bool
	}{
		{"after the hand-on time", time.Nanosecond, true, true},
		{"within it", time.Hour, true, false},
		{"an editor that does not wait", time.Nanosecond, false, false},
	} {
		h := &Helper{handedOn: tt.handedOn}
		closed := make(chan error, 1)
		h.collect(func() error {
			time.Sleep(time.Millisecond) // the editor ran, if only for a moment
			return failed
		}, tt.waits, closed)
		select {
		case err := <-closed:
			if !tt.want || !errors.Is(err, failed) {
				t.Errorf("%s: got %v", tt.name, err)
			}
		default:
			if tt.want {
				t.Errorf("%s: got nothing, want the failure", tt.name)
			}
		}
	}
}

// An editor that closes after redit said how the session ended is not
// reported, nor one that fails then: the session is over, and no question
// is left for the failure's line to send the user to (RD-63).
func TestHelperNoClosedAfterDone(t *testing.T) {
	t.Setenv(fakeEditorStays, "500ms") // the editor closes after done
	t.Setenv(fakeEditorFails, "1")
	h := startHelperWith(t, Settings{EditorWaits: true})
	h.handedOn = time.Nanosecond
	conn, _, err := h.connect(t, h.Key)
	if err != nil {
		t.Fatal(err)
	}
	open := proto.Message{
		Type:  proto.TypeOpen,
		Files: []proto.File{{Path: "/etc/hosts", Content: []byte("a\n")}},
	}
	if opened := exchange(t, conn, open); opened.Type != proto.TypeOpened {
		t.Fatalf("opened %+v", opened)
	}
	if err := conn.Send(
		proto.Message{Type: proto.TypeDone, Outcome: proto.OutcomeCancelled},
	); err != nil {
		t.Fatal(err)
	}
	if m, err := conn.Receive(); err == nil {
		t.Errorf("after done the helper sent %+v; want the connection closed", m)
	}
	if err := h.editorEnded(t); err == nil {
		t.Fatal("the fake editor did not fail")
	}
	if len(h.errs) > 0 {
		t.Errorf("said %q after the session ended", h.errs.next(t))
	}
}

// A server with a key of its own is named by that key, which this computer
// keeps with the server's name, whatever host the server says; a key the
// helper does not hold is a wrong key; this computer's own key, which
// servers no longer hold, opens nothing; a server key file the helper
// cannot use is said (RD-67).
func TestHelperServerKeys(t *testing.T) {
	h := startHelper(t)
	own := make([]byte, proto.KeySize)
	own[0] = 7
	if err := writeServerKey(h.ServerKeys, "db1", own); err != nil {
		t.Fatal(err)
	}
	open := proto.Message{
		Type:  proto.TypeOpen,
		Host:  "bank",
		Files: []proto.File{{Path: "/etc/hosts", Content: []byte("a\n")}},
	}
	conn, _, err := h.connect(t, own)
	if err != nil {
		t.Fatal(err)
	}
	if opened := exchange(t, conn, open); opened.Type != proto.TypeOpened {
		t.Fatalf("its own key: %+v", opened)
	}
	program := h.Settings.ChosenEditor().Display
	if line := h.out.next(t); line != output.HelperOpened([]string{"hosts"}, "db1", program) {
		t.Errorf("said %q, want it opened from db1", line)
	}
	_ = conn.Send(proto.Message{Type: proto.TypeDone, Outcome: proto.OutcomeCancelled})
	h.waitForEditor(t)
	h.out.next(t) // the session's end
	stranger := make([]byte, proto.KeySize)
	stranger[0] = 9
	if _, _, err = h.connect(t, stranger); !errors.Is(err, proto.ErrWrongKey) {
		t.Errorf("a key the helper does not hold: %v, want a wrong key", err)
	}
	h.errs.next(t) // the helper's wrong-key line
	// The key is this computer's alone from here.
	if err = os.Remove(serverKeyFile(h.ServerKeys, h.Key)); err != nil {
		t.Fatal(err)
	}
	conn, _, err = h.connect(t, h.Key)
	if err != nil {
		t.Fatal(err)
	}
	if err = conn.Send(open); err != nil {
		t.Fatal(err)
	}
	if _, err = conn.Receive(); !errors.Is(err, proto.ErrWrongKey) {
		t.Errorf("a session with this computer's key: %v, want a wrong key", err)
	}
	if line := h.errs.next(t); line != output.HelperNoServerKey([]string{"hosts"}, "bank") {
		t.Errorf("said %q", line)
	}
	// redit-local stop's and doctor's handshake still pass with this
	// computer's own key, which opens nothing.
	if !helperAnswers(t.Context(), h.port(t), h.Key) {
		t.Error("doctor's check with this computer's key did not pass")
	}
	broken := filepath.Join(h.ServerKeys, proto.KeyID(stranger)+".key")
	writeFiles(t, map[string]string{broken: "not a key\n"})
	if _, _, err = h.connect(t, stranger); !errors.Is(err, proto.ErrWrongKey) {
		t.Errorf("a broken server key: %v, want a wrong key", err)
	}
	brokenLine := output.ServerKeyUnusable(broken, false, errServerKeyText)
	wrongKey := output.HelperWrongKey()
	for _, tt := range []struct {
		name  string
		later time.Duration
		lines []string
	}{
		{"at first", 0, []string{brokenLine, wrongKey}},
		{"again within a minute", 0, []string{wrongKey}},
		{"a minute later", time.Minute, []string{brokenLine, wrongKey}},
	} {
		h.later.Add(int64(tt.later))
		if tt.name != "at first" { // the first connection is the one above
			if _, _, err = h.connect(t, stranger); !errors.Is(err, proto.ErrWrongKey) {
				t.Errorf("%s: %v, want a wrong key", tt.name, err)
			}
		}
		for _, want := range tt.lines {
			if line := h.errs.next(t); line != want {
				t.Errorf("%s: said %q, want %q", tt.name, line, want)
			}
		}
		if len(h.errs) > 0 {
			t.Errorf("%s: also said %q", tt.name, h.errs.next(t))
		}
	}
}

// asServer makes a helper's key also server web1's own, as setup gives it, so
// a test opens sessions with it as that server does (RD-67).
func asServer(t *testing.T, h *Helper) {
	t.Helper()
	h.ServerKeys = filepath.Join(t.TempDir(), "servers")
	if err := writeServerKey(h.ServerKeys, "web1", h.Key); err != nil {
		t.Fatal(err)
	}
}

// readServerKey reads a server's key and its name, and refuses a file others
// can read, one without a key and a name, one whose name is not a host, and
// one whose key is not the KeyID it is filed under, so a copied file cannot
// name a server (RD-67).
func TestReadServerKey(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	key := make([]byte, proto.KeySize)
	key[0] = 5
	if err := writeServerKey(folder, "web1", key); err != nil {
		t.Fatal(err)
	}
	id := proto.KeyID(key)
	if sk, err := readServerKey(
		folder,
		id,
	); err != nil || sk.host != "web1" ||
		!bytes.Equal(sk.key, key) {
		t.Errorf("read %+v, %v", sk, err)
	}
	text := proto.KeyText(key)
	other := make([]byte, proto.KeySize)
	for _, tt := range []struct{ name, id, text string }{
		{"no name", id, text},
		{"a name with spaces", id, text + "web one\n"},
		{"filed under another key", proto.KeyID(other), text + "web1\n"},
		{"not a key", id, "not a key\nweb1\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			writeKeyFile(t, serverKeyPath(dir, tt.id), tt.text)
			if _, err := readServerKey(dir, tt.id); !errors.Is(err, errServerKeyText) {
				t.Errorf("%v, want errServerKeyText", err)
			}
		})
	}
	shareWithOthers(t, serverKeyFile(folder, key))
	// Named, so setup can say whose it is, but never with its key (RD-83).
	if sk, err := readServerKey(
		folder,
		id,
	); !errors.Is(err, errKeyNotPrivate) || sk.key != nil ||
		sk.host != "web1" {
		t.Errorf(
			"a file others can read: %+v, %v; want web1's name, no key and errKeyNotPrivate",
			sk,
			err,
		)
	}
}

// A large open message's place goes once its files are written into the
// session's folder, not when the session ends: more sessions with large
// files than there are places open one after another while the first ones
// still run (RD-89).
func TestOpeningPlaceGoesOnceWritten(t *testing.T) {
	h := startHelper(t)
	content := bytes.Repeat([]byte("a\n"), proto.SmallFrame)
	for i := range maxOpening + 1 {
		conn, _, err := h.connect(t, h.Key)
		if err != nil {
			t.Fatal(err)
		}
		open := proto.Message{
			Type: proto.TypeOpen, Host: "web1",
			Files: []proto.File{{Path: "/etc/big" + strconv.Itoa(i), Content: content}},
		}
		if opened := exchange(t, conn, open); opened.Type != proto.TypeOpened {
			t.Fatalf("session %d: %+v", i+1, opened)
		}
		h.out.next(t) // its Opened line
		h.waitForEditor(t)
	}
}
