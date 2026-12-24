//go:build linux || darwin || freebsd

package remote

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
	"github.com/orderofdan/redit/internal/testutil"
)

// fakeHelper plays redit-local: it answers the handshake with its key, opens
// the files in an editor named Fake, returns replies in turn on each fetch
// (the last again), each with one content per file, and reports how the
// session ended.
type fakeHelper struct {
	key     []byte
	replies [][]string
	opened  chan proto.Message
	outcome chan proto.Outcome
	// fetched, when set, hears of each fetch, and each reply waits for a
	// value on release; closeOnFetch closes the connection instead of
	// replying; refuseOpen answers the open with an error; notReadOnce
	// answers the first fetch with not-read.
	fetched      chan struct{}
	release      chan struct{}
	closeOnFetch bool
	refuseOpen   bool
	notReadOnce  bool
	// waits makes the editor one that waits; a value on closeEditor then
	// sends closed, and closedBeforeContent sends it before the first content.
	waits               bool
	closeEditor         chan struct{}
	closedBeforeContent bool
	// drop, when closed, ends the connection, as a helper that stops does.
	drop chan struct{}
}

// newFakeHelper makes a helper for one file, whose fetches return contents
// in turn.
func newFakeHelper(key []byte, contents ...string) *fakeHelper {
	h := &fakeHelper{
		key: key, opened: make(chan proto.Message, 1), outcome: make(chan proto.Outcome, 1),
	}
	for _, content := range contents {
		h.replies = append(h.replies, []string{content})
	}
	return h
}

// listen serves sessions on dir/redit-NAME.sock.
func (h *fakeHelper) listen(t *testing.T, dir, name string) {
	t.Helper()
	serveSocket(t, dir, name, h.serve)
}

func (h *fakeHelper) serve(raw net.Conn) {
	conn, err := proto.HandshakeHelper(raw, func(string) []byte { return h.key }, rand.Reader)
	if err != nil {
		return
	}
	fetches := 0
	ended := make(chan struct{})
	defer close(ended)
	for {
		m, err := conn.Receive()
		if err != nil {
			return
		}
		switch m.Type {
		case proto.TypeOpen:
			h.opened <- m
			if h.refuseOpen {
				_ = conn.Send(proto.Message{Type: proto.TypeError, Code: proto.CodeNotOpened})
				continue
			}
			_ = conn.Send(proto.Message{Type: proto.TypeOpened, Editor: "Fake", Waits: h.waits})
			if h.closeEditor != nil {
				go func() { // the serve loop only reads until the user acts
					select {
					case <-h.closeEditor:
						_ = conn.Send(proto.Message{Type: proto.TypeClosed})
					case <-ended:
					}
				}()
			}
			if h.drop != nil {
				go func() {
					select {
					case <-h.drop:
						_ = raw.Close()
					case <-ended:
					}
				}()
			}
		case proto.TypeFetch:
			if h.closeOnFetch {
				return
			}
			if h.notReadOnce {
				h.notReadOnce = false
				_ = conn.Send(proto.Message{Type: proto.TypeError, Code: proto.CodeNotRead})
				continue
			}
			if h.fetched != nil {
				h.fetched <- struct{}{}
				<-h.release
			}
			if h.closedBeforeContent {
				h.closedBeforeContent = false
				_ = conn.Send(proto.Message{Type: proto.TypeClosed})
			}
			var files []proto.File
			for _, content := range h.replies[min(fetches, len(h.replies)-1)] {
				files = append(files, proto.File{Path: "x", Content: []byte(content)})
			}
			fetches++
			_ = conn.Send(proto.Message{Type: proto.TypeContent, Files: files})
		case proto.TypeDone:
			h.outcome <- m.Outcome
			return
		default: // redit sends nothing else after the handshake
		}
	}
}

// editTest is one session: a file, a socket folder, a key, a terminal.
type editTest struct {
	file          string
	master, slave *os.File
	ed            Editor
	errs          *testutil.Buffer
	stop          chan os.Signal
	status        chan int
	screen        strings.Builder
	fallbackRan   []string // what Exec was given, with the program first
}

// resolvedTemp is a new temporary folder named by its real path, without the
// links on the way to it, such as macOS's /var, which leads to /private/var.
func resolvedTemp(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

// newEditTest makes the file hosts holding "old\n", a computer named "pc"
// with a key of zeros, and a terminal; the helper, if any, listens as pc.
func newEditTest(t *testing.T, h *fakeHelper) *editTest {
	t.Helper()
	places := Places{
		SocketDirs: []string{testutil.SocketDir(t)},
		Keys:       t.TempDir(),
		Copies:     filepath.Join(t.TempDir(), "copies"),
		Owner:      os.Getuid(),
	}
	keyFor(t, places, "pc")
	if h != nil {
		h.listen(t, places.SocketDirs[0], "pc")
	}
	e := &editTest{
		file: writeTestFile(t, "old\n"),
		errs: &testutil.Buffer{},
		stop: make(chan os.Signal, 1),
	}
	e.master, e.slave = openPty(t)
	e.ed = Editor{
		Places: places, TTY: e.slave, Errors: e.errs, Stop: e.stop, Host: "web1",
		FindFallback: func() (string, error) { return fakeFallback, nil },
		Exec: func(program string, args []string) error {
			e.fallbackRan = append([]string{program}, args...)
			return errExecRefused
		},
		// Every socket is this connection's, as the one socket of a plain
		// SSH session is; tests of other computers replace it.
		mine: func(net.Conn) bool { return true },
	}
	return e
}

// The fallback editor the session tests find, and what their Exec says,
// since a test cannot let redit replace itself.
const fakeFallback = "/usr/bin/nano"

var errExecRefused = errors.New("the test does not run it")

// noHelper is the problem a session test sees when no redit-local answers:
// the fallback was found, and the test's Exec refused to run it.
var noHelper = output.FallbackNotStarted(fakeFallback, errExecRefused, false)

// start runs the session in the background.
func (e *editTest) start(args ...string) {
	e.status = make(chan int, 1)
	go func() { e.status <- e.ed.Edit(context.Background(), args) }()
}

// waitForScreen reads the terminal until it shows text.
func (e *editTest) waitForScreen(t *testing.T, text string) {
	t.Helper()
	buf := make([]byte, 256)
	for !strings.Contains(e.screen.String(), text) {
		if err := e.master.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
		n, err := e.master.Read(buf)
		if err != nil {
			t.Fatalf(
				"the terminal never showed %q; it showed %q (%v)",
				text,
				e.screen.String(),
				err,
			)
		}
		e.screen.Write(buf[:n])
	}
}

// answer waits for the prompt's raw mode, then types a key.
func (e *editTest) answer(t *testing.T, key string) {
	t.Helper()
	waitForRaw(t, e.slave)
	typeKeys(t, e.master, key)
}

// waitForProblem waits until standard error, a buffer the session fills and
// nothing signals, shows text.
func (e *editTest) waitForProblem(t *testing.T, text string) {
	t.Helper()
	if !testutil.Eventually(
		5*time.Second,
		func() bool { return strings.Contains(e.errs.String(), text) },
	) {
		t.Fatalf("standard error never showed %q; it showed %q", text, e.errs.String())
	}
}

func (e *editTest) finish(t *testing.T) int {
	t.Helper()
	select {
	case status := <-e.status:
		return status
	case <-time.After(10 * time.Second):
		t.Fatal("the session did not end")
		return -1
	}
}

func outcomeOf(t *testing.T, h *fakeHelper) proto.Outcome {
	t.Helper()
	select {
	case o := <-h.outcome:
		return o
	case <-time.After(5 * time.Second):
		t.Fatal("the helper heard no outcome")
		return ""
	}
}

// Enter after an edit writes the file, says so, and tells the helper.
func TestEditApplies(t *testing.T) {
	t.Parallel()
	h := newFakeHelper(make([]byte, proto.KeySize), "new\r\n")
	e := newEditTest(t, h)
	e.start(e.file)
	e.waitForScreen(t, output.Opened([]string{"hosts"}, "Fake", "", nil, false))
	e.answer(t, "\r")
	if status := e.finish(t); status != 0 {
		t.Fatalf("status %d, problems %q", status, e.errs.String())
	}
	if got := readTestFile(t, e.file); got != "new\n" {
		t.Errorf("file holds %q, want the edit with its line ending repaired", got)
	}
	e.waitForScreen(t, "Saved hosts. Changed the editor's Windows line endings back to Unix ones.")
	if o := outcomeOf(t, h); o != proto.OutcomeSaved {
		t.Errorf("outcome %q", o)
	}
	opened := <-h.opened
	if opened.Host != "web1" || opened.Files[0].Path != e.file ||
		string(opened.Files[0].Content) != "old\n" {
		t.Errorf("the helper got %+v", opened)
	}
}

// C cancels: nothing is written, the status is 1, and the helper keeps the copy.
func TestEditCancels(t *testing.T) {
	t.Parallel()
	h := newFakeHelper(make([]byte, proto.KeySize), "new\n")
	e := newEditTest(t, h)
	e.start(e.file)
	e.answer(t, "c")
	if status := e.finish(t); status != 1 {
		t.Errorf("status %d, want 1", status)
	}
	if got := readTestFile(t, e.file); got != "old\n" {
		t.Errorf("file holds %q, want it untouched", got)
	}
	e.waitForScreen(t, output.Cancelled([]string{"hosts"}))
	if o := outcomeOf(t, h); o != proto.OutcomeCancelled {
		t.Errorf("outcome %q", o)
	}
}

// When nothing changed, redit asks whether the user saved; a second Enter with
// still nothing changed ends with status 0 and nothing written.
func TestEditUnchangedTwice(t *testing.T) {
	t.Parallel()
	h := newFakeHelper(make([]byte, proto.KeySize), "old\n")
	e := newEditTest(t, h)
	before := time.Date(
		2020,
		1,
		2,
		3,
		4,
		5,
		0,
		time.UTC,
	) // a write would change it, however coarse the clock
	if err := os.Chtimes(e.file, before, before); err != nil {
		t.Fatal(err)
	}
	e.start(e.file)
	e.answer(t, "\r")
	e.waitForScreen(t, output.NothingChanged([]string{"hosts"}))
	e.answer(t, "\r")
	if status := e.finish(t); status != 0 {
		t.Errorf("status %d, problems %q", status, e.errs.String())
	}
	e.waitForScreen(t, output.Unchanged([]string{"hosts"}))
	if after, err := os.Stat(e.file); err != nil {
		t.Fatal(err)
	} else if !after.ModTime().Equal(before) {
		t.Error("the unchanged file was written")
	}
	if o := outcomeOf(t, h); o != proto.OutcomeUnchanged {
		t.Errorf("outcome %q", o)
	}
}

// A save after the question is written.
func TestEditSavedAfterTheQuestion(t *testing.T) {
	t.Parallel()
	h := newFakeHelper(make([]byte, proto.KeySize), "old\n", "new\n")
	e := newEditTest(t, h)
	e.start(e.file)
	e.answer(t, "\r")
	e.waitForScreen(t, output.NothingChanged([]string{"hosts"}))
	e.answer(t, "\r")
	if status := e.finish(t); status != 0 || readTestFile(t, e.file) != "new\n" {
		t.Errorf("status %d, file %q", status, readTestFile(t, e.file))
	}
}

// An edited copy saved as UTF-16 is refused and the user is asked again.
func TestEditRefusesWhatIsNotText(t *testing.T) {
	t.Parallel()
	h := newFakeHelper(make([]byte, proto.KeySize), "\xff\xfen\x00\n\x00")
	e := newEditTest(t, h)
	e.start(e.file)
	e.answer(t, "\r")
	e.waitForProblem(t, "it may have been saved as UTF-16")
	e.answer(t, "c")
	if status := e.finish(t); status != 1 || readTestFile(t, e.file) != "old\n" {
		t.Errorf("status %d, file %q", status, readTestFile(t, e.file))
	}
}

// A copy the helper cannot read is said, and the user can press Enter again.
func TestEditCopyNotRead(t *testing.T) {
	t.Parallel()
	h := newFakeHelper(make([]byte, proto.KeySize), "new\n")
	h.notReadOnce = true
	e := newEditTest(t, h)
	e.start(e.file)
	e.answer(t, "\r")
	e.waitForProblem(t, output.CopyNotRead([]string{"hosts"}))
	e.answer(t, "\r")
	if status := e.finish(t); status != 0 || readTestFile(t, e.file) != "new\n" {
		t.Errorf("status %d, file %q", status, readTestFile(t, e.file))
	}
}

// A signal during the question cancels and leaves the file untouched.
func TestEditStopped(t *testing.T) {
	t.Parallel()
	h := newFakeHelper(make([]byte, proto.KeySize), "new\n")
	e := newEditTest(t, h)
	e.start(e.file)
	waitForRaw(t, e.slave)
	e.stop <- syscall.SIGHUP
	if status := e.finish(t); status != 1 || readTestFile(t, e.file) != "old\n" {
		t.Errorf("status %d, file %q", status, readTestFile(t, e.file))
	}
	if !lineMode(t, e.slave) {
		t.Error("the terminal was left in raw mode")
	}
}

// With a helper, redit's own limits refuse what it cannot edit, after the
// handshake and before anything is sent: a file that is missing, a folder,
// not text, or not writable, with the sudoedit hint, even when it comes after
// a good one; a file named twice, also through a link; and files together too
// large for one message.
func TestEditRefusesFiles(t *testing.T) {
	t.Parallel()
	folder := resolvedTemp(t) // redit names a link's target by its real place
	notText := writeTestFile(t, "a\x00b")
	missing := filepath.Join(folder, "missing")
	noFolder := filepath.Join(folder, "gone", "new.conf")
	broken := filepath.Join(folder, "broken")
	if err := os.Symlink(missing, broken); err != nil {
		t.Fatal(err)
	}
	chained := filepath.Join(folder, "chained") // a link to the link to nothing
	relative := filepath.Join(folder, "relative")
	if err := os.Mkdir(filepath.Join(folder, "sub"), 0o700); err != nil {
		t.Fatal(err)
	}
	links := map[string]string{
		chained:  broken,
		relative: "nowhere",
		// A relative link in a chain is taken from its own folder.
		filepath.Join(folder, "outer"):        "sub/inner",
		filepath.Join(folder, "sub", "inner"): "nowhere",
		// Reached through linked, .. is from the real folder's parent.
		filepath.Join(folder, "up"): "../elsewhere-" + filepath.Base(folder),
		// File links, relative and chained, and one whose target a terminal would act on.
		filepath.Join(folder, "relfile"):   "nofile",
		filepath.Join(folder, "chainfile"): "relfile",
		filepath.Join(folder, "odd"):       "bad\x1b[2Jname",
	}
	for link, target := range links {
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
	}
	linkedFolder := filepath.Join(resolvedTemp(t), "linked")
	if err := os.Symlink(folder, linkedFolder); err != nil {
		t.Fatal(err)
	}
	shut := filepath.Join(folder, "shut")
	if err := os.Mkdir(shut, 0o500); err != nil {
		t.Fatal(err)
	}
	readOnly := writeTestFile(t, "old\n")
	if err := os.Chmod(readOnly, 0o400); err != nil {
		t.Fatal(err)
	}
	good := writeTestFile(t, "old\n")
	link := filepath.Join(folder, "link")
	if err := os.Symlink(good, link); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"not writable", []string{readOnly}, output.NoPermission(readOnly)},
		{
			"a missing folder after a good file",
			[]string{good, noFolder},
			output.MissingFolder(noFolder, filepath.Dir(noFolder)),
		},
		{"a link to nothing", []string{broken}, output.BrokenLink(broken, missing)},
		{
			"a new file through a link to nothing",
			[]string{broken + "/new.conf"},
			output.LinkInPathBroken(broken+"/new.conf", broken, missing, missing),
		},
		{
			"through it, then ..",
			[]string{broken + "/../new.conf"},
			output.LinkInPathBroken(broken+"/../new.conf", broken, missing, missing+"/.."),
		},
		{
			"through it, then a folder and ..",
			[]string{broken + "/sub/../new.conf"},
			output.LinkInPathBroken(broken+"/sub/../new.conf", broken, missing, missing+"/sub/.."),
		},
		{
			"through it, then .. and a folder",
			[]string{broken + "/../x/new.conf"},
			output.LinkInPathBroken(broken+"/../x/new.conf", broken, missing, missing+"/../x"),
		},
		{
			"deeper through it",
			[]string{broken + "/sub/new.conf"},
			output.LinkInPathBroken(broken+"/sub/new.conf", broken, missing, missing+"/sub"),
		},
		{
			"through a chain of links",
			[]string{chained + "/new.conf"},
			output.LinkInPathBroken(chained+"/new.conf", chained, missing, missing),
		},
		{
			"through a relative link",
			[]string{relative + "/new.conf"},
			output.LinkInPathBroken(
				relative+"/new.conf",
				relative,
				filepath.Join(folder, "nowhere"),
				filepath.Join(folder, "nowhere"),
			),
		},
		{
			"through a relative link in a chain",
			[]string{folder + "/outer/new.conf"},
			output.LinkInPathBroken(
				folder+"/outer/new.conf",
				folder+"/outer",
				filepath.Join(folder, "sub", "nowhere"),
				filepath.Join(folder, "sub", "nowhere"),
			),
		},
		{
			"through a link in a linked folder",
			[]string{linkedFolder + "/up/new.conf"},
			output.LinkInPathBroken(
				linkedFolder+"/up/new.conf",
				linkedFolder+"/up",
				filepath.Join(filepath.Dir(folder), "elsewhere-"+filepath.Base(folder)),
				filepath.Join(filepath.Dir(folder), "elsewhere-"+filepath.Base(folder)),
			),
		},
		{
			"a relative link to nothing",
			[]string{folder + "/relfile"},
			output.BrokenLink(folder+"/relfile", folder+"/nofile"),
		},
		{
			"a chain to nothing",
			[]string{folder + "/chainfile"},
			output.BrokenLink(folder+"/chainfile", folder+"/nofile"),
		},
		{"a link to an odd name", []string{folder + "/odd"}, output.BrokenLink(folder+"/odd", "")},
		{
			"a missing folder, then ..",
			[]string{folder + "/gone/../new.conf"},
			output.MissingFolder(folder+"/gone/../new.conf", folder+"/gone/.."),
		},
		{
			"a missing folder through a good link",
			[]string{linkedFolder + "/gone/new.conf"},
			output.MissingFolder(linkedFolder+"/gone/new.conf", linkedFolder+"/gone"),
		},
		{
			"a new name for a folder",
			[]string{folder + "/newdir/"},
			output.Folder(folder + "/newdir/"),
		},
		{"a file as a folder", []string{good + "/x/y"}, output.ParentNotFolder(good+"/x/y", good)},
		{
			"a file as a folder, then ..",
			[]string{good + "/../x"},
			output.ParentNotFolder(good+"/../x", good),
		},
		{"a file with a slash", []string{good + "/"}, output.ParentNotFolder(good+"/", good)},
		{
			"a new file named through a linked folder",
			[]string{missing, filepath.Join(linkedFolder, "missing")},
			output.NamedTwice(filepath.Join(linkedFolder, "missing")),
		},
		{
			"a new file in a folder that may not be written",
			[]string{shut + "/new.conf"},
			output.NoPermission(shut + "/new.conf"),
		},
		{
			"a new file named twice",
			[]string{missing, folder + "/./missing"},
			output.NamedTwice(folder + "/./missing"),
		},
		{"named twice", []string{good, good}, output.NamedTwice(good)},
		{"named through a link", []string{good, link}, output.NamedTwice(link)},
		{"too large together", largeFiles(t), output.TooMuch()},
		{
			// A missing file among them: the count is refused before any is read.
			"too many",
			append(manyFiles(t, proto.MaxFiles), missing),
			output.TooMany(proto.MaxFiles + 1),
		},
		{"a folder", []string{folder}, output.Folder(folder)},
		{
			"not text",
			[]string{notText},
			"Problem: hosts has a NUL byte, so it is not a text file. redit edits text files only.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if strings.Contains(tt.name, "may not be written") && os.Getuid() == 0 {
				t.Skip("root can write a read-only folder")
			}
			if tt.name == "not writable" && os.Getuid() == 0 {
				t.Skip("root can write a read-only file")
			}
			h := newFakeHelper(make([]byte, proto.KeySize))
			e := newEditTest(t, h)
			e.start(tt.args...)
			if status := e.finish(
				t,
			); status != 1 || e.errs.String() != tt.want+"\n" ||
				e.fallbackRan != nil {
				t.Errorf(
					"status %d, problems %q, fallback %q; want %q",
					status,
					e.errs.String(),
					e.fallbackRan,
					tt.want,
				)
			}
			select {
			case m := <-h.opened:
				t.Errorf("the helper was sent %+v", m)
			default:
			}
		})
	}
}

// Without a helper, redit says so on the terminal and runs the fallback
// editor with its own arguments, as they came, even for files redit itself
// would refuse; without a fallback editor, it says why and runs nothing.
// The file is not touched either way.
func TestEditFallsBack(t *testing.T) {
	t.Parallel()
	t.Run("found", func(t *testing.T) {
		t.Parallel()
		e := newEditTest(t, nil)
		e.start("--", e.file)
		if status := e.finish(t); status != 1 || e.errs.String() != noHelper+"\n" {
			t.Errorf("status %d, problems %q", status, e.errs.String())
		}
		e.waitForScreen(t, output.Fallback([]string{"hosts"}, "nano", false))
		if want := []string{fakeFallback, "--", e.file}; !slices.Equal(e.fallbackRan, want) {
			t.Errorf("Exec got %q, want %q", e.fallbackRan, want)
		}
		if got := readTestFile(t, e.file); got != "old\n" {
			t.Errorf("the file holds %q", got)
		}
	})
	t.Run("more files than redit opens at once", func(t *testing.T) {
		t.Parallel()
		e := newEditTest(t, nil)
		files := manyFiles(t, proto.MaxFiles+1)
		e.start(files...)
		// Read the line naming every file by its path, since all are named
		// hosts, which is longer than macOS's terminal holds, so redit's
		// write of it can end (RD-54).
		e.waitForScreen(t, output.Fallback(files, "nano", false))
		if status := e.finish(t); status != 1 || e.errs.String() != noHelper+"\n" {
			t.Errorf("status %d, problems %q", status, e.errs.String())
		}
		if want := append([]string{fakeFallback}, files...); !slices.Equal(e.fallbackRan, want) {
			t.Errorf("Exec got %q, want all %d files", e.fallbackRan, len(files))
		}
	})
	t.Run("files redit would refuse", func(t *testing.T) {
		t.Parallel()
		e := newEditTest(t, nil)
		missing := newTestFile(t)
		e.start(e.file, missing)
		if status := e.finish(t); status != 1 || e.errs.String() != noHelper+"\n" {
			t.Errorf("status %d, problems %q", status, e.errs.String())
		}
		e.waitForScreen(t, output.Fallback([]string{"hosts", "new.conf"}, "nano", false))
		if want := []string{fakeFallback, e.file, missing}; !slices.Equal(e.fallbackRan, want) {
			t.Errorf("Exec got %q, want %q", e.fallbackRan, want)
		}
	})
	t.Run("a signal while looking", func(t *testing.T) {
		t.Parallel()
		e := newEditTest(t, nil)
		ctx, cancel := context.WithCancel(t.Context())
		e.ed.FindFallback = func() (string, error) {
			cancel()
			return fakeFallback, nil
		}
		if status := e.ed.Edit(ctx, []string{e.file}); status != 1 || e.fallbackRan != nil {
			t.Errorf("status %d, fallback %q", status, e.fallbackRan)
		}
		e.waitForScreen(t, output.Cancelled([]string{"hosts"}))
		if strings.Contains(e.screen.String(), "Fallback: ") {
			t.Errorf("the terminal showed %q", e.screen.String())
		}
	})
	t.Run("none found", func(t *testing.T) {
		t.Parallel()
		e := newEditTest(t, nil)
		e.ed.FindFallback = func() (string, error) { return "", errNoFallback }
		e.start(e.file)
		if status := e.finish(t); status != 1 || e.errs.String() != output.NoFallback(false)+"\n" ||
			e.fallbackRan != nil {
			t.Errorf("status %d, problems %q, ran %q", status, e.errs.String(), e.fallbackRan)
		}
		if got := readTestFile(t, e.file); got != "old\n" {
			t.Errorf("the file holds %q", got)
		}
	})
}

// Without a helper, or with the wrong key, nothing is sent and the problem
// says what to do.
func TestEditCannotConnect(t *testing.T) {
	t.Parallel()
	other := make([]byte, proto.KeySize)
	other[0] = 1
	tests := []struct {
		name   string
		helper *fakeHelper
		want   string
	}{
		{"no helper", nil, noHelper},
		{"wrong key", newFakeHelper(other), output.Problem("", proto.ErrWrongKey)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e := newEditTest(t, tt.helper)
			e.start(e.file)
			if status := e.finish(t); status != 1 || e.errs.String() != tt.want+"\n" {
				t.Errorf("status %d, problems %q; want %q", status, e.errs.String(), tt.want)
			}
			if tt.helper != nil && e.fallbackRan != nil {
				t.Errorf("a helper answered, yet the fallback ran: %q", e.fallbackRan)
			}
		})
	}
	t.Run("another version, from a copy of redit", func(t *testing.T) {
		t.Parallel()
		e := newEditTest(t, nil)
		serveSocket(
			t,
			e.ed.Places.SocketDirs[0],
			"pc",
			func(c net.Conn) { testutil.AnswerOtherVersion(c) },
		)
		dir := t.TempDir()
		e.ed.Places.Installed, e.ed.Program = filepath.Join(
			dir,
			"installed",
		), filepath.Join(
			dir,
			"copy",
		)
		for _, file := range []string{e.ed.Places.Installed, e.ed.Program} {
			if err := os.WriteFile(file, []byte("redit"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		link := filepath.Join(dir, "link")
		if err := os.Symlink(e.ed.Places.Installed, link); err != nil {
			t.Fatal(err)
		}
		version := &proto.VersionError{Ours: proto.Version, Theirs: 3}
		e.start(e.file)
		want := output.VersionOfCopy(version, e.ed.Program, e.ed.Places.Installed, os.Getuid() == 0)
		if status := e.finish(t); status != 1 || e.errs.String() != want+"\n" {
			t.Errorf("status %d, problems %q; want %q", status, e.errs.String(), want)
		}
		viaLink := Editor{Program: link, Places: Places{Installed: e.ed.Places.Installed}}
		if got := viaLink.connectProblem(version); got != ConnectProblem(version) {
			t.Errorf("setup's redit through a link: %q", got)
		}
	})
	t.Run("another version", func(t *testing.T) {
		t.Parallel()
		e := newEditTest(t, nil)
		serveSocket(
			t,
			e.ed.Places.SocketDirs[0],
			"pc",
			func(c net.Conn) { testutil.AnswerOtherVersion(c) },
		)
		e.start(e.file)
		want := output.Problem("", &proto.VersionError{Ours: proto.Version, Theirs: 3})
		if status := e.finish(
			t,
		); status != 1 || e.errs.String() != want+"\n" ||
			e.fallbackRan != nil {
			t.Errorf(
				"status %d, problems %q, fallback %q; want %q",
				status,
				e.errs.String(),
				e.fallbackRan,
				want,
			)
		}
	})
}

// SIGHUP, SIGTERM and SIGINT sent to the process arrive on the stop channel
// instead of stopping it, so each cancels a session as above. A SIGINT the
// process started with ignored, as crontab starts its editor, stays ignored.
func TestStopOnSignals(t *testing.T) {
	signals := []syscall.Signal{syscall.SIGHUP, syscall.SIGTERM}
	if !signal.Ignored(os.Interrupt) { // a background job starts with SIGINT ignored
		signals = append(signals, syscall.SIGINT)
	}
	stop := stopOnSignals()
	t.Cleanup(func() { signal.Reset(syscall.SIGHUP, syscall.SIGTERM, syscall.SIGINT) })
	for _, sig := range signals {
		if err := syscall.Kill(os.Getpid(), sig); err != nil {
			t.Fatal(err)
		}
		select {
		case got := <-stop:
			if got != sig {
				t.Errorf("got %v, want %v", got, sig)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%v did not arrive", sig)
		}
	}
	signal.Reset(syscall.SIGHUP, syscall.SIGTERM, syscall.SIGINT)
	signal.Ignore(os.Interrupt)
	ignored := stopOnSignals()
	// SIGTERM, sent after the SIGINT, marks where the SIGINT would have
	// arrived: the channel holds one signal, and it must be the SIGTERM. A
	// caught SIGINT would fill it first, since kill to the process itself
	// delivers before it returns and Go hands pending signals over lowest
	// number first.
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		if err := syscall.Kill(os.Getpid(), sig); err != nil {
			t.Fatal(err)
		}
	}
	select {
	case got := <-ignored:
		if got != syscall.SIGTERM {
			t.Errorf("an ignored SIGINT arrived as %v", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("SIGTERM did not arrive")
	}
}

// A socket that leads to a helper that is not running accepts and then stays
// silent, closes, or closes with redit's hello unread, which Linux reports as
// a reset. Each counts as no helper.
func TestEditSilentSockets(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		handshake time.Duration // zero keeps the default, so only silence times out
		serve     func(*testing.T, net.Conn)
	}{
		{
			"silent",
			100 * time.Millisecond,
			func(_ *testing.T, c net.Conn) { _, _ = io.Copy(io.Discard, c) },
		},
		{"closes", 0, func(_ *testing.T, c net.Conn) { _ = c.Close() }},
		{"closes unread", 0, func(t *testing.T, c net.Conn) {
			t.Helper()
			waitForHello(t, c)
			_ = c.Close()
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e := newEditTest(t, nil)
			e.ed.handshake = tt.handshake
			serveSocket(t, e.ed.Places.SocketDirs[0], "pc", func(c net.Conn) { tt.serve(t, c) })
			e.start(e.file)
			if status := e.finish(
				t,
			); status != 1 ||
				e.errs.String() != noHelper+"\n" {
				t.Errorf("status %d, problems %q", status, e.errs.String())
			}
		})
	}
}

// waitForHello waits, without reading it, until redit's hello is waiting on
// the socket, or redit hung up: the poller runs the check again each time the
// socket becomes readable, and a peek that would block means neither yet. It
// runs on the server's goroutine, so it reports with t.Error.
func waitForHello(t *testing.T, c net.Conn) {
	t.Helper()
	unixConn, ok := c.(*net.UnixConn)
	if !ok {
		t.Errorf("the connection is a %T, not a Unix socket", c)
		return
	}
	raw, err := unixConn.SyscallConn()
	if err == nil {
		err = raw.Read(func(fd uintptr) bool {
			var b [1]byte
			_, _, peekErr := unix.Recvfrom(int(fd), b[:], unix.MSG_PEEK|unix.MSG_DONTWAIT)
			return !errors.Is(peekErr, unix.EAGAIN)
		})
	}
	if err != nil {
		t.Errorf("waiting for redit's hello: %v", err)
	}
}

// waitForFetch waits until the helper has a fetch, which then waits for
// release.
func waitForFetch(t *testing.T, h *fakeHelper) {
	t.Helper()
	select {
	case <-h.fetched:
	case <-time.After(5 * time.Second):
		t.Fatal("redit never fetched")
	}
}

// A signal while the edited content is on its way cancels: nothing is
// written, even though the content arrives, also after the question whether
// the user saved.
func TestEditSignalDuringFetch(t *testing.T) {
	t.Parallel()
	for _, second := range []bool{false, true} {
		h := newFakeHelper(make([]byte, proto.KeySize), "old\n", "new\n")
		if !second {
			h.replies = [][]string{{"new\n"}}
		}
		h.fetched, h.release = make(chan struct{}, 1), make(chan struct{}, 1)
		e := newEditTest(t, h)
		e.start(e.file)
		e.answer(t, "\r")
		if second {
			waitForFetch(t, h)
			h.release <- struct{}{}
			e.waitForScreen(t, output.NothingChanged([]string{"hosts"}))
			e.answer(t, "\r")
		}
		waitForFetch(t, h)
		e.stop <- syscall.SIGTERM
		status := e.finish(t)
		h.release <- struct{}{}
		if status != 1 || readTestFile(t, e.file) != "old\n" {
			t.Errorf("second fetch %v: status %d, file %q", second, status, readTestFile(t, e.file))
		}
		e.waitForScreen(t, output.Cancelled([]string{"hosts"}))
	}
}

// A signal while redit waits for a silent socket's handshake cancels at once,
// not after the handshake's deadline.
func TestEditSignalWhileConnecting(t *testing.T) {
	t.Parallel()
	e := newEditTest(t, nil)
	hello := make(chan struct{})
	serveSocket(t, e.ed.Places.SocketDirs[0], "pc", func(c net.Conn) {
		waitForHello(t, c)
		close(hello)
		_, _ = io.Copy(io.Discard, c) // silent until redit hangs up
	})
	start := time.Now()
	e.start(e.file)
	select {
	case <-hello: // redit is in the handshake
	case <-time.After(5 * time.Second):
		t.Fatal("redit never sent its hello")
	}
	e.stop <- syscall.SIGHUP
	if status := e.finish(
		t,
	); status != 1 || time.Since(start) > handshakeTimeout ||
		e.fallbackRan != nil {
		t.Errorf("status %d after %v, fallback %q", status, time.Since(start), e.fallbackRan)
	}
	e.waitForScreen(t, output.Cancelled([]string{"hosts"}))
}

// A helper that refuses to open the file gives its reason, without saying an
// edited copy is kept, as no editor opened.
func TestEditOpenRefused(t *testing.T) {
	t.Parallel()
	h := newFakeHelper(make([]byte, proto.KeySize))
	h.refuseOpen = true
	e := newEditTest(t, h)
	e.start(e.file)
	want := output.NotOpened([]string{"hosts"})
	if status := e.finish(t); status != 1 || e.errs.String() != want+"\n" {
		t.Errorf("status %d, problems %q; want %q", status, e.errs.String(), want)
	}
}

// Sockets are tried with their keys in order: a stale socket counts as no
// helper even without a key; a live one without a key, or with a key others
// can reach, gets that line; a wrong key outranks a silent socket.
func TestEditKeysAndSockets(t *testing.T) {
	t.Parallel()
	t.Run("live socket, no key", func(t *testing.T) {
		t.Parallel()
		e := newEditTest(t, nil)
		newFakeHelper(make([]byte, proto.KeySize)).listen(t, e.ed.Places.SocketDirs[0], "laptop")
		e.start(e.file)
		want := output.KeyMissing(filepath.Join(e.ed.Places.Keys, "laptop.key"))
		if status := e.finish(t); status != 1 || e.errs.String() != want+"\n" {
			t.Errorf("status %d, problems %q", status, e.errs.String())
		}
	})
	t.Run("key others can read", func(t *testing.T) {
		t.Parallel()
		e := newEditTest(t, newFakeHelper(make([]byte, proto.KeySize)))
		key := filepath.Join(e.ed.Places.Keys, "pc.key")
		//nolint:gosec // G302: the key must be too open here.
		if err := os.Chmod(key, 0o644); err != nil {
			t.Fatal(err)
		}
		e.start(e.file)
		if status := e.finish(t); status != 1 || e.errs.String() != output.KeyNotPrivate(key)+"\n" {
			t.Errorf("status %d, problems %q", status, e.errs.String())
		}
	})
	t.Run("stale socket without key", func(t *testing.T) {
		t.Parallel()
		e := newEditTest(t, nil)
		stale := staleSocket(t, e.ed.Places.SocketDirs[0], "old")
		e.start(e.file)
		if status := e.finish(t); status != 1 || e.errs.String() != noHelper+"\n" {
			t.Errorf("status %d, problems %q", status, e.errs.String())
		}
		e.waitForScreen(t, output.StaleRemoved([]string{stale}, true))
		if _, err := os.Lstat(stale); err == nil {
			t.Error("the stale socket is still there")
		}
	})
	t.Run("wrong key and silent socket", func(t *testing.T) {
		t.Parallel()
		other := make([]byte, proto.KeySize)
		other[0] = 1
		e := newEditTest(t, newFakeHelper(other))
		keyFor(t, e.ed.Places, "a")
		serveSocket(t, e.ed.Places.SocketDirs[0], "a", func(c net.Conn) { _ = c.Close() })
		e.start(e.file)
		want := output.Problem("", proto.ErrWrongKey)
		if status := e.finish(t); status != 1 || e.errs.String() != want+"\n" {
			t.Errorf("status %d, problems %q", status, e.errs.String())
		}
	})
}

// The helper closing in the middle of the session writes nothing and says the
// edited copy is kept.
func TestEditHelperCloses(t *testing.T) {
	t.Parallel()
	h := newFakeHelper(make([]byte, proto.KeySize), "new\n")
	h.closeOnFetch = true
	e := newEditTest(t, h)
	e.start(e.file)
	e.answer(t, "\r")
	if status := e.finish(
		t,
	); status != 1 ||
		e.errs.String() != output.ConnectionClosed([]string{"hosts"})+"\n" {
		t.Errorf("status %d, problems %q", status, e.errs.String())
	}
	if readTestFile(t, e.file) != "old\n" {
		t.Error("the file changed")
	}
}

// A file that becomes read-only during the edit gets the sudoedit hint and
// the note that the edited copy is kept; one that is read-only from the start
// is refused in TestEditRefusesFiles.
func TestEditNoPermission(t *testing.T) {
	t.Parallel()
	if os.Getuid() == 0 {
		t.Skip("root can write a read-only file")
	}
	h := newFakeHelper(make([]byte, proto.KeySize), "new\n")
	e := newEditTest(t, h)
	e.start(e.file)
	e.waitForScreen(t, output.Opened([]string{"hosts"}, "Fake", "", nil, false))
	if err := os.Chmod(e.file, 0o400); err != nil {
		t.Fatal(err)
	}
	e.answer(t, "\r")
	want := output.NoPermission(e.file, output.CopyStays)
	if status := e.finish(t); status != 1 || e.errs.String() != want+"\n" {
		t.Errorf("during: status %d, problems %q", status, e.errs.String())
	}
	if o := outcomeOf(t, h); o != proto.OutcomeFailed {
		t.Errorf("outcome %q", o)
	}
}

// manyFiles makes count small files to edit at once.
func manyFiles(t *testing.T, count int) []string {
	t.Helper()
	files := make([]string, count)
	for i := range files {
		files[i] = writeTestFile(t, "old\n")
	}
	return files
}

// largeFiles makes six files whose content together is one byte more than a
// message holds, each one within the limit for a file.
func largeFiles(t *testing.T) []string {
	t.Helper()
	dir := t.TempDir()
	full := []byte(strings.Repeat("a", proto.MaxFileSize))
	var files []string
	for i := range proto.MaxTotalSize/proto.MaxFileSize + 1 {
		content := full
		if i == proto.MaxTotalSize/proto.MaxFileSize {
			content = []byte("a")
		}
		file := filepath.Join(dir, "large"+strconv.Itoa(i))
		if err := os.WriteFile(file, content, 0o600); err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	return files
}

// severalFiles makes the files a.conf, b.conf and c.conf, holding "a\n", "b\n"
// and "c\n", in a new folder.
func severalFiles(t *testing.T) []string {
	t.Helper()
	dir := t.TempDir()
	var files []string
	for _, name := range []string{"a", "b", "c"} {
		file := filepath.Join(dir, name+".conf")
		if err := os.WriteFile(file, []byte(name+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	return files
}

// Several files go to the helper in one message, with one question; Enter
// writes each file that changed, says so for each, and names the rest.
func TestEditSeveralFiles(t *testing.T) {
	t.Parallel()
	h := newFakeHelper(make([]byte, proto.KeySize))
	h.replies = [][]string{{"a\n", "b\n", "c\n"}, {"A\r\n", "b\n", "C\n"}}
	e := newEditTest(t, h)
	files := severalFiles(t)
	names := []string{"a.conf", "b.conf", "c.conf"}
	e.start(append([]string{"+3"}, files...)...)
	e.waitForScreen(t, output.Opened(names, "Fake", "", nil, false))
	e.answer(t, "\r")
	e.waitForScreen(t, output.NothingChanged(names))
	e.answer(t, "\r")
	if status := e.finish(t); status != 0 {
		t.Fatalf("status %d, problems %q", status, e.errs.String())
	}
	e.waitForScreen(t, output.Saved("a.conf", core.Repairs{LineEndings: true}))
	e.waitForScreen(t, output.Saved("c.conf", core.Repairs{}))
	e.waitForScreen(t, output.AlsoUnchanged([]string{"b.conf"}))
	for i, want := range []string{"A\n", "b\n", "C\n"} {
		if got := readTestFile(t, files[i]); got != want {
			t.Errorf("%s holds %q, want %q", names[i], got, want)
		}
	}
	if o := outcomeOf(t, h); o != proto.OutcomeSaved {
		t.Errorf("outcome %q", o)
	}
	opened := <-h.opened
	if opened.Line != 3 || len(opened.Files) != 3 || opened.Files[1].Path != files[1] ||
		string(opened.Files[2].Content) != "c\n" {
		t.Errorf("the helper got %+v", opened)
	}
}

// A file that cannot be written stops the whole write: every file stays as
// it was, the line for that file comes first, then the names of the rest, the
// status is 1, and the helper keeps the copies.
func TestEditSeveralFilesOneFails(t *testing.T) {
	t.Parallel()
	if os.Getuid() == 0 {
		t.Skip("root can write a read-only file")
	}
	h := newFakeHelper(make([]byte, proto.KeySize))
	h.replies = [][]string{{"A\n", "B\n", "C\n"}}
	e := newEditTest(t, h)
	files := severalFiles(t)
	e.start(files...)
	e.waitForScreen(
		t,
		output.Opened([]string{"a.conf", "b.conf", "c.conf"}, "Fake", "", nil, false),
	)
	if err := os.Chmod(files[1], 0o400); err != nil {
		t.Fatal(err)
	}
	e.answer(t, "\r")
	if status := e.finish(t); status != 1 {
		t.Errorf("status %d, want 1", status)
	}
	if want := output.NoPermission(files[1], output.CopyStays) + "\n"; e.errs.String() != want {
		t.Errorf("problems %q, want %q", e.errs.String(), want)
	}
	e.waitForScreen(t, output.NoneWritten([]string{"a.conf", "c.conf"}))
	for i, want := range []string{"a\n", "b\n", "c\n"} {
		if got := readTestFile(t, files[i]); got != want {
			t.Errorf("file %d holds %q, want %q", i, got, want)
		}
	}
	if o := outcomeOf(t, h); o != proto.OutcomeFailed {
		t.Errorf("outcome %q", o)
	}
}

// Files with the same base name are named by their paths, so no two sound
// alike, and a cancel names every file.
func TestEditSeveralFilesSameName(t *testing.T) {
	t.Parallel()
	h := newFakeHelper(make([]byte, proto.KeySize), "x")
	e := newEditTest(t, h)
	other := writeTestFile(t, "old\n")
	e.start(e.file, other)
	names := []string{e.file, other}
	e.waitForScreen(t, output.Opened(names, "Fake", "", nil, false))
	e.answer(t, "c")
	if status := e.finish(t); status != 1 {
		t.Errorf("status %d, want 1", status)
	}
	e.waitForScreen(t, output.Cancelled(names))
}

// A file that changed on the server during the edit is not written until the
// user presses O at the question that says so; C leaves the other change and
// cancels, with status 1, and the helper keeps the copy.
func TestEditConflict(t *testing.T) {
	t.Parallel()
	tests := []struct {
		key, want  string
		wantStatus int
		wantLast   string
		outcome    proto.Outcome
	}{
		{"o", "new\n", 0, output.Saved("hosts", core.Repairs{}), proto.OutcomeSaved},
		{"c", "someone else's\n", 1, output.Cancelled([]string{"hosts"}), proto.OutcomeCancelled},
	}
	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			t.Parallel()
			h := newFakeHelper(make([]byte, proto.KeySize), "new\n")
			e := newEditTest(t, h)
			e.start(e.file)
			e.waitForScreen(t, output.Opened([]string{"hosts"}, "Fake", "", nil, false))
			if err := os.WriteFile(e.file, []byte("someone else's\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			e.answer(t, "\r")
			e.waitForScreen(t, output.Conflict([]string{"hosts"}, 1, false))
			e.answer(t, tt.key)
			if status := e.finish(t); status != tt.wantStatus {
				t.Errorf("status %d, problems %q", status, e.errs.String())
			}
			e.waitForScreen(t, tt.wantLast)
			if got := readTestFile(t, e.file); got != tt.want {
				t.Errorf("file holds %q, want %q", got, tt.want)
			}
			if o := outcomeOf(t, h); o != tt.outcome {
				t.Errorf("outcome %q", o)
			}
		})
	}
}

// While another program holds a lock on the file, redit says once that it
// waits, then writes when the lock is gone (RD-80).
func TestEditWaitsForALock(t *testing.T) {
	t.Parallel()
	h := newFakeHelper(make([]byte, proto.KeySize), "new\n")
	e := newEditTest(t, h)
	e.start(e.file)
	e.waitForScreen(t, output.Opened([]string{"hosts"}, "Fake", "", nil, false))
	other := holdLock(t, e.file)
	e.answer(t, "\r")
	e.waitForScreen(t, waitingLine("hosts"))
	_ = other.Close()
	if status := e.finish(t); status != 0 {
		t.Errorf("status %d, problems %q", status, e.errs.String())
	}
	if got := readTestFile(t, e.file); got != "new\n" {
		t.Errorf("file holds %q", got)
	}
}

// A file another program saved as a new file while it was open, renamed over
// it with the same content, is asked about as replaced: O writes that file,
// and C leaves it (RD-74).
func TestEditReplaced(t *testing.T) {
	t.Parallel()
	for _, key := range []string{"o", "c"} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			h := newFakeHelper(make([]byte, proto.KeySize), "new\n")
			e := newEditTest(t, h)
			e.start(e.file)
			e.waitForScreen(t, output.Opened([]string{"hosts"}, "Fake", "", nil, false))
			other := writeTestFile(t, "old\n")
			if err := os.Rename(other, e.file); err != nil {
				t.Fatal(err)
			}
			e.answer(t, "\r")
			e.waitForScreen(t, output.Conflict([]string{"hosts"}, 1, true))
			e.answer(t, key)
			want, status := "new\n", 0
			if key == "c" {
				want, status = "old\n", 1
			}
			if got := e.finish(t); got != status {
				t.Errorf("status %d, problems %q", got, e.errs.String())
			}
			if got := readTestFile(t, e.file); got != want {
				t.Errorf("file holds %q, want %q", got, want)
			}
		})
	}
}

// A name that leads elsewhere through a link by the time the user applies
// ends the session with nothing written, and the helper keeps the copy
// (RD-74).
func TestEditReplacedByLink(t *testing.T) {
	t.Parallel()
	h := newFakeHelper(make([]byte, proto.KeySize), "new\n")
	e := newEditTest(t, h)
	e.start(e.file)
	e.waitForScreen(t, output.Opened([]string{"hosts"}, "Fake", "", nil, false))
	other := writeTestFile(t, "old\n")
	if err := os.Remove(e.file); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, e.file); err != nil {
		t.Fatal(err)
	}
	e.answer(t, "\r")
	if status := e.finish(t); status != 1 ||
		!strings.Contains(e.errs.String(), output.LeadsElsewhere(e.file, output.CopyStays)) {
		t.Errorf("status %d, problems %q", status, e.errs.String())
	}
	if got := readTestFile(t, other); got != "old\n" || outcomeOf(t, h) != proto.OutcomeFailed {
		t.Errorf("the other file holds %q, outcome %q", got, outcomeOf(t, h))
	}
}

// A file removed after redit opened it is said to be missing, not to lead
// elsewhere, and the helper keeps the copy (RD-74).
func TestEditRemovedMeanwhile(t *testing.T) {
	t.Parallel()
	h := newFakeHelper(make([]byte, proto.KeySize), "new\n")
	e := newEditTest(t, h)
	e.start(e.file)
	e.waitForScreen(t, output.Opened([]string{"hosts"}, "Fake", "", nil, false))
	if err := os.Remove(e.file); err != nil {
		t.Fatal(err)
	}
	e.answer(t, "\r")
	if status := e.finish(t); status != 1 ||
		!strings.Contains(e.errs.String(), output.Missing(e.file, output.CopyStays)) {
		t.Errorf("status %d, problems %q", status, e.errs.String())
	}
	if o := outcomeOf(t, h); o != proto.OutcomeFailed {
		t.Errorf("outcome %q", o)
	}
}

// In a session of several files, the question names only the file that
// changed, and its answer is for all of them: O writes every file, C none.
func TestEditConflictInOneOfSeveral(t *testing.T) {
	t.Parallel()
	for _, key := range []string{"o", "c"} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			h := newFakeHelper(make([]byte, proto.KeySize))
			h.replies = [][]string{{"A\n", "B\n", "C\n"}}
			e := newEditTest(t, h)
			files := severalFiles(t)
			e.start(files...)
			e.waitForScreen(
				t,
				output.Opened([]string{"a.conf", "b.conf", "c.conf"}, "Fake", "", nil, false),
			)
			if err := os.WriteFile(files[1], []byte("someone else's\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			e.answer(t, "\r")
			e.waitForScreen(t, output.Conflict([]string{"b.conf"}, 3, false))
			e.answer(t, key)
			want := []string{"A\n", "B\n", "C\n"}
			if key == "c" {
				want = []string{"a\n", "someone else's\n", "c\n"}
			}
			e.finish(t)
			for i := range files {
				if got := readTestFile(t, files[i]); got != want[i] {
					t.Errorf("file %d holds %q, want %q", i, got, want[i])
				}
			}
		})
	}
}

// staleSocket makes dir/redit-NAME.sock with nothing listening on it, as a
// released sshd leaves it, and gives its path.
func staleSocket(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, core.SocketFile(name))
	var lc net.ListenConfig
	l, err := lc.Listen(t.Context(), "unix", path)
	if err != nil {
		t.Fatal(err)
	}
	ul, ok := l.(*net.UnixListener)
	if !ok {
		t.Fatal("not a Unix listener")
	}
	ul.SetUnlinkOnClose(false)
	_ = l.Close() // the socket file stays, with nothing listening
	return path
}

// Connect removes a socket nothing listens on, and only that: a file or a
// folder named like a socket, a socket that accepts, a stale socket with a
// name redit does not use, and a link named like a socket that leads to a
// stale socket outside the folder all stay. One socket accepted, so the
// result says a socket was reached.
func TestConnectRemovesStale(t *testing.T) {
	t.Parallel()
	dir, outside := testutil.SocketDir(t), testutil.SocketDir(t)
	stale := staleSocket(t, dir, "old")
	file := filepath.Join(dir, core.SocketFile("file"))
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(dir, core.SocketFile("folder"))
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	otherName := filepath.Join(dir, "other.sock")
	if err := os.Rename(staleSocket(t, dir, "x"), otherName); err != nil {
		t.Fatal(err)
	}
	target := staleSocket(t, outside, "target")
	link := filepath.Join(dir, core.SocketFile("link"))
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	serveSocket(t, dir, "live", func(c net.Conn) { _ = c.Close() })
	places := Places{SocketDirs: []string{dir}, Keys: t.TempDir(), Owner: os.Getuid()}
	keyFor(t, places, "live")
	c, err := Connect(
		t.Context(),
		places,
		ConnectOptions{Handshake: time.Second, Mine: thisConnection},
	)
	found := c.Found
	if !errors.Is(err, ErrNoHelper) || !slices.Equal(found.Removed, []string{stale}) ||
		len(found.NotRemoved) > 0 || !found.Reached {
		t.Fatalf(
			"found %+v, error %v; want only the stale socket removed, and a socket reached",
			found,
			err,
		)
	}
	live := filepath.Join(dir, core.SocketFile("live"))
	for _, kept := range []string{file, folder, otherName, link, target, live} {
		if _, err := os.Lstat(kept); err != nil {
			t.Errorf("%s was removed: %v", kept, err)
		}
	}
}

// A file is edited through a socket redit-local ssh made for one connection,
// with the key of its computer's name, and a dead socket of another
// connection is removed without a word, while a dead redit-NAME.sock is
// still said.
func TestEditThroughConnectionSocket(t *testing.T) {
	t.Parallel()
	h := newFakeHelper(make([]byte, proto.KeySize), "new\n")
	e := newEditTest(t, nil)
	dir := e.ed.Places.SocketDirs[0]
	h.listen(t, dir, "pc.0123456789abcdef")
	deadOnce := staleSocket(t, dir, "pc.fedcba9876543210")
	deadFixed := staleSocket(t, dir, "pc")
	e.start(e.file)
	e.waitForScreen(t, output.StaleRemoved([]string{deadFixed}, false))
	e.waitForScreen(t, output.Opened([]string{"hosts"}, "Fake", "", nil, false))
	e.answer(t, "\r")
	if status := e.finish(t); status != 0 {
		t.Fatalf("status %d, problems %q", status, e.errs.String())
	}
	if got := readTestFile(t, e.file); got != "new\n" {
		t.Errorf("file holds %q", got)
	}
	for _, dead := range []string{deadOnce, deadFixed} {
		if _, err := os.Lstat(dead); err == nil {
			t.Errorf("%s stayed", dead)
		}
	}
	if strings.Contains(e.screen.String(), deadOnce) {
		t.Errorf("the dead socket of one connection was said: %q", e.screen.String())
	}
}

// A stale socket in a folder the user cannot change is said, with how to
// remove it, before redit falls back; the socket stays.
func TestEditStaleNotRemoved(t *testing.T) {
	t.Parallel()
	if os.Getuid() == 0 {
		t.Skip("root can remove a file in a read-only folder")
	}
	e := newEditTest(t, nil)
	locked := filepath.Join(e.ed.Places.SocketDirs[0], "locked")
	if err := os.Mkdir(locked, 0o700); err != nil {
		t.Fatal(err)
	}
	stale := staleSocket(t, locked, "pc")
	//nolint:gosec // G302: a folder the user can read but not change.
	if err := os.Chmod(locked, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		//nolint:gosec // G302: a folder needs its execute bit, so the test can clean up.
		_ = os.Chmod(locked, 0o700)
	})
	e.ed.Places.SocketDirs = []string{locked}
	e.start(e.file)
	want := output.StaleNotRemoved(stale, syscall.EACCES, true) + "\n" + noHelper + "\n"
	if status := e.finish(t); status != 1 || e.errs.String() != want {
		t.Errorf("status %d, problems %q; want %q", status, e.errs.String(), want)
	}
	if _, err := os.Lstat(stale); err != nil {
		t.Errorf("the socket is gone: %v", err)
	}
}

// A removed stale socket is said even when another socket's problem ends the
// session, without the advice to reconnect, since a socket was reached.
func TestEditStaleAndKeyMissing(t *testing.T) {
	t.Parallel()
	e := newEditTest(t, nil)
	dir := e.ed.Places.SocketDirs[0]
	stale := staleSocket(t, dir, "pc")
	newFakeHelper(make([]byte, proto.KeySize)).listen(t, dir, "laptop")
	e.start(e.file)
	want := output.KeyMissing(filepath.Join(e.ed.Places.Keys, "laptop.key"))
	if status := e.finish(t); status != 1 || e.errs.String() != want+"\n" {
		t.Errorf("status %d, problems %q", status, e.errs.String())
	}
	e.waitForScreen(t, output.StaleRemoved([]string{stale}, false))
}

// isSocket gives a check, for Editor.mine, that a connection leads to the
// socket at path: a test cannot run its helpers as redit's ancestors.
func isSocket(path string) func(net.Conn) bool {
	return func(c net.Conn) bool { return c.RemoteAddr().String() == path }
}

// keyFor writes a key of zeros for the computer name, the key every fake
// helper here holds.
func keyFor(t *testing.T, places Places, name string) {
	t.Helper()
	if err := os.WriteFile(
		filepath.Join(places.Keys, core.KeyFileName(name)),
		[]byte(strings.Repeat("00", proto.KeySize)),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
}

// Of two sockets whose helpers answer, Connect uses the one that belongs to
// this connection, and when that one's helper does not answer, it uses no
// other: the files would open on another computer than the user's.
func TestConnectThisConnection(t *testing.T) {
	t.Parallel()
	for _, silent := range []bool{false, true} {
		dir := testutil.SocketDir(t)
		places := Places{SocketDirs: []string{dir}, Keys: t.TempDir(), Owner: os.Getuid()}
		for _, name := range []string{"a", "b"} {
			keyFor(t, places, name)
		}
		newFakeHelper(make([]byte, proto.KeySize)).listen(t, dir, "a")
		if silent {
			serveSocket(t, dir, "b", func(c net.Conn) { _ = c.Close() })
		} else {
			newFakeHelper(make([]byte, proto.KeySize)).listen(t, dir, "b")
		}
		b := filepath.Join(dir, core.SocketFile("b"))
		c, err := Connect(
			t.Context(),
			places,
			ConnectOptions{Handshake: time.Second, Mine: isSocket(b)},
		)
		switch {
		case silent && !errors.Is(err, ErrNoHelper):
			t.Errorf("silent: error %v, want ErrNoHelper", err)
		case !silent && (err != nil || c.Raw.RemoteAddr().String() != b):
			t.Errorf("answering: error %v, connection %+v; want b", err, c)
		}
		if c.Raw != nil {
			_ = c.Raw.Close()
		}
	}
}

// When helpers on two computers answer and neither belongs to this
// connection, redit asks which computer, one per line with its number, and
// opens the files there; C cancels.
func TestEditChoosesComputer(t *testing.T) {
	t.Parallel()
	for _, key := range []string{"2", "c", "signal"} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			laptop := newFakeHelper(make([]byte, proto.KeySize), "new\n")
			pc := newFakeHelper(make([]byte, proto.KeySize), "new\n")
			e := newEditTest(t, pc)
			keyFor(t, e.ed.Places, "laptop")
			laptop.listen(t, e.ed.Places.SocketDirs[0], "laptop")
			e.ed.mine = func(net.Conn) bool { return false }
			// A new file too: a cancel before the files are read says it was
			// not created.
			e.start(e.file, newTestFile(t))
			for _, line := range output.ChooseComputer([]string{"laptop", "pc"}, true) {
				e.waitForScreen(t, line)
			}
			if key == "signal" {
				waitForRaw(t, e.slave)
				e.stop <- syscall.SIGHUP
			} else {
				e.answer(t, key)
			}
			if key != "2" {
				if status := e.finish(t); status != 1 {
					t.Errorf("status %d", status)
				}
				e.waitForScreen(t, output.CancelledWithNew([]string{"hosts"}, []string{"new.conf"}))
				for _, h := range []*fakeHelper{laptop, pc} {
					select {
					case m := <-h.opened:
						t.Errorf("a helper was sent %+v", m)
					default:
					}
				}
				return
			}
			e.waitForScreen(t, output.Opened([]string{"hosts", "new.conf"}, "Fake", "", nil, false))
			e.answer(t, "c")
			e.finish(t)
			e.waitForScreen(t, output.CancelledWithNew([]string{"hosts"}, []string{"new.conf"}))
			if o := outcomeOf(t, pc); o != proto.OutcomeCancelled {
				t.Errorf("pc's helper heard %q", o)
			}
			select {
			case m := <-laptop.opened:
				t.Errorf("the laptop was sent %+v", m)
			default:
			}
		})
	}
}

// T at the question which computer runs the terminal editor on this server
// on redit's own arguments, saying it was chosen, and sends nothing to either
// computer (RD-81).
func TestEditChoosesTerminalEditor(t *testing.T) {
	t.Parallel()
	laptop := newFakeHelper(make([]byte, proto.KeySize))
	pc := newFakeHelper(make([]byte, proto.KeySize))
	e := newEditTest(t, pc)
	keyFor(t, e.ed.Places, "laptop")
	laptop.listen(t, e.ed.Places.SocketDirs[0], "laptop")
	e.ed.mine = func(net.Conn) bool { return false }
	e.start(e.file)
	for _, line := range output.ChooseComputer([]string{"laptop", "pc"}, true) {
		e.waitForScreen(t, line)
	}
	e.answer(t, "t")
	if status := e.finish(t); status != 1 ||
		e.errs.String() != output.FallbackNotStarted(fakeFallback, errExecRefused, true)+"\n" {
		t.Errorf("status %d, problems %q", status, e.errs.String())
	}
	e.waitForScreen(t, output.Fallback([]string{"hosts"}, "nano", true))
	if got := readTestFile(t, e.file); got != "old\n" {
		t.Errorf("the file holds %q", got)
	}
	if want := []string{fakeFallback, e.file}; !slices.Equal(e.fallbackRan, want) {
		t.Errorf("Exec got %q, want %q", e.fallbackRan, want)
	}
	for _, h := range []*fakeHelper{laptop, pc} {
		select {
		case m := <-h.opened:
			t.Errorf("a helper was sent %+v", m)
		default:
		}
	}
}

// Where no terminal editor would start, the question which computer does not
// offer T (RD-98).
func TestEditChoosesWithoutTerminalEditor(t *testing.T) {
	t.Parallel()
	laptop := newFakeHelper(make([]byte, proto.KeySize))
	pc := newFakeHelper(make([]byte, proto.KeySize))
	e := newEditTest(t, pc)
	keyFor(t, e.ed.Places, "laptop")
	laptop.listen(t, e.ed.Places.SocketDirs[0], "laptop")
	e.ed.mine = func(net.Conn) bool { return false }
	e.ed.FindFallback = func() (string, error) { return "", errNoFallback }
	e.start(e.file)
	for _, line := range output.ChooseComputer([]string{"laptop", "pc"}, false) {
		e.waitForScreen(t, line)
	}
	e.answer(t, "c") // T itself, not offered, does nothing: core's TestChoiceOf
	if status := e.finish(t); status != 1 || e.fallbackRan != nil {
		t.Errorf("status %d, the terminal editor ran with %q", status, e.fallbackRan)
	}
	e.waitForScreen(t, output.Cancelled([]string{"hosts"}))
}

// A computer with several live sockets, in both socket folders and one for
// one connection, is one computer: its name picks its key, so it is the same
// helper, and the files open without asking which, inside tmux, where none is
// proven and the computer is named, and when every one is this connection's.
func TestEditSameComputerTwice(t *testing.T) {
	t.Parallel()
	for _, proven := range []bool{false, true} {
		pc := newFakeHelper(make([]byte, proto.KeySize), "new\n")
		e := newEditTest(t, pc)
		second := testutil.SocketDir(t)
		e.ed.Places.SocketDirs = append(e.ed.Places.SocketDirs, second)
		newFakeHelper(make([]byte, proto.KeySize)).listen(t, second, "pc")
		newFakeHelper(make([]byte, proto.KeySize)).listen(t, second, "pc.0123456789abcdef")
		e.ed.mine = func(net.Conn) bool { return proven }
		e.start(e.file)
		named := "pc"
		if proven {
			named = ""
		}
		e.waitForScreen(t, output.Opened([]string{"hosts"}, "Fake", named, nil, false))
		if strings.Contains(e.screen.String(), "Choose:") {
			t.Errorf("proven %v: asked which computer: %q", proven, e.screen.String())
		}
		e.answer(t, "c")
		if status := e.finish(t); status != 1 {
			t.Errorf("proven %v: status %d, problems %q", proven, status, e.errs.String())
		}
	}
}

// Only a dead socket for one connection, and no helper: it is removed without
// a word, and redit falls back as with no socket at all, without the advice
// to reconnect, since such a socket never stops a later forward.
func TestEditOnlyDeadConnectionSocket(t *testing.T) {
	t.Parallel()
	e := newEditTest(t, nil)
	dead := staleSocket(t, e.ed.Places.SocketDirs[0], "pc.0123456789abcdef")
	e.start(e.file)
	if status := e.finish(t); status != 1 || e.errs.String() != noHelper+"\n" {
		t.Errorf("status %d, problems %q; want only %q", status, e.errs.String(), noHelper)
	}
	if strings.Contains(e.screen.String(), "Removed") {
		t.Errorf("the removal was said: %q", e.screen.String())
	}
	if _, err := os.Lstat(dead); err == nil {
		t.Error("the dead socket stayed")
	}
}

// One helper that is not proven to be on the user's computer opens the files
// and is named; with AskForOne, as REDIT_CHOOSE_COMPUTER=ask sets, the user
// is asked first, even for one; a helper proven to be the user's opens them
// without a question either way (RD-68).
func TestEditUnprovenComputer(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name        string
		ask, proven bool
		asked       bool
		named       string
	}{
		{"unproven, asked", true, false, true, ""},
		{"unproven, by default", false, false, false, "pc"},
		{"proven", true, true, false, ""},
	} {
		h := newFakeHelper(make([]byte, proto.KeySize), "new\n")
		e := newEditTest(t, h)
		e.ed.mine = func(net.Conn) bool { return tt.proven }
		e.ed.AskForOne = tt.ask
		e.start(e.file)
		if tt.asked {
			for _, line := range output.ChooseComputer([]string{"pc"}, true) {
				e.waitForScreen(t, line)
			}
			e.answer(t, "1")
		}
		e.waitForScreen(t, output.Opened([]string{"hosts"}, "Fake", tt.named, nil, false))
		e.answer(t, "c")
		if status := e.finish(t); status != 1 {
			t.Errorf("%s: status %d, problems %q", tt.name, status, e.errs.String())
		}
		if !tt.asked && strings.Contains(e.screen.String(), "Choose: ") {
			t.Errorf("%s: asked which computer", tt.name)
		}
	}
}

// The handshakes run at the same time: two sockets that accept and say
// nothing take one handshake's time, not two, so the helper behind them is
// still greeted in time and used.
func TestConnectHandshakesTogether(t *testing.T) {
	t.Parallel()
	dir := testutil.SocketDir(t)
	places := Places{SocketDirs: []string{dir}, Keys: t.TempDir(), Owner: os.Getuid()}
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	for _, name := range []string{"a", "b"} { // before c, in the folder's order
		keyFor(t, places, name)
		serveSocket(t, dir, name, func(net.Conn) { <-release })
	}
	keyFor(t, places, "c")
	newFakeHelper(make([]byte, proto.KeySize)).listen(t, dir, "c")
	const handshake = 2 * time.Second
	start := time.Now()
	c, err := Connect(t.Context(), places, ConnectOptions{
		Handshake: handshake,
		Mine:      func(net.Conn) bool { return false },
	})
	if err != nil || c.Computer != "c" {
		t.Fatalf("connection %+v, error %v; want c", c, err)
	}
	_ = c.Raw.Close()
	// Real sockets: one handshake's wait, with room for a slow machine, and
	// short of the two a one-at-a-time wait would take.
	if took := time.Since(start); took >= 2*handshake {
		t.Errorf("took %v, want less than two handshakes", took)
	}
}

// Connect touches only sockets of the places' owner: under sudo, root goes
// through the sudo user's folder, and a socket of anyone else, here the test
// user's own while the owner is another, is neither connected to nor removed.
func TestConnectOtherOwner(t *testing.T) {
	t.Parallel()
	dir := testutil.SocketDir(t)
	places := Places{SocketDirs: []string{dir}, Keys: t.TempDir(), Owner: os.Getuid() + 1}
	stale := staleSocket(t, dir, "old")
	keyFor(t, places, "pc")
	h := newFakeHelper(make([]byte, proto.KeySize))
	h.listen(t, dir, "pc")
	c, err := Connect(
		t.Context(),
		places,
		ConnectOptions{Handshake: time.Second, Mine: thisConnection},
	)
	if !errors.Is(err, ErrNoHelper) || len(c.Found.Removed) > 0 || c.Found.Reached {
		t.Errorf(
			"found %+v, error %v; want no helper, nothing removed and nothing reached",
			c.Found,
			err,
		)
	}
	if _, err := os.Lstat(stale); err != nil {
		t.Errorf("another user's stale socket was removed: %v", err)
	}
}

// A caller's temporary copy, here one named as systemctl edit names it, is
// said and sent to the helper by its real file, and the line that says it
// opened says whose copy it is; the copy is what redit writes.
func TestEditCallersCopy(t *testing.T) {
	t.Parallel()
	h := newFakeHelper(make([]byte, proto.KeySize), "new\n")
	e := newEditTest(t, h)
	dir := filepath.Dir(e.file)
	copyFile := filepath.Join(dir, ".#override.conf0123456789abcdef")
	if err := os.WriteFile(copyFile, []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	realFile := filepath.Join(dir, "override.conf")
	e.ed.ParentArgs = []string{"systemctl", "edit", "ssh.service"}
	e.start(copyFile)
	e.waitForScreen(t, output.Opened([]string{"override.conf"}, "Fake", "",
		[]core.Copy{{Real: realFile, Caller: "systemctl edit"}}, false))
	e.answer(t, "\r")
	if status := e.finish(t); status != 0 || readTestFile(t, copyFile) != "new\n" {
		t.Errorf("status %d, the copy holds %q", status, readTestFile(t, copyFile))
	}
	e.waitForScreen(t, output.Saved("override.conf", core.Repairs{}))
	if opened := <-h.opened; opened.Files[0].Path != realFile {
		t.Errorf("the helper was sent %q, want the real file %q", opened.Files[0].Path, realFile)
	}
}

// sudoedit's copies of two files of the same name are named by their real
// files, in the order sudoedit gave them, so neither is said as the other;
// their paths are their names, so the line does not say them again.
func TestEditSudoeditCopies(t *testing.T) {
	t.Parallel()
	h := newFakeHelper(make([]byte, proto.KeySize))
	h.replies = [][]string{{"a\n", "b\n"}}
	e := newEditTest(t, h)
	dir := t.TempDir()
	copies := []string{
		filepath.Join(dir, "sameihiqXx5Z.conf"),
		filepath.Join(dir, "same7e6lmLXt.conf"),
	}
	for i, file := range copies {
		if err := os.WriteFile(file, []byte("abc"[i:i+1]+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	e.ed.ParentArgs = []string{"sudoedit", "/root/a/same.conf", "/root/b/same.conf"}
	e.start(copies...)
	e.waitForScreen(
		t,
		output.Opened([]string{"/root/a/same.conf", "/root/b/same.conf"}, "Fake", "", []core.Copy{
			{
				Real:   "/root/a/same.conf",
				Caller: "sudoedit",
			},
			{Real: "/root/b/same.conf", Caller: "sudoedit"},
		}, false),
	)
	e.answer(t, "c")
	e.finish(t)
	opened := <-h.opened
	if opened.Files[0].Path != "/root/a/same.conf" || opened.Files[1].Path != "/root/b/same.conf" {
		t.Errorf("the helper was sent %q and %q", opened.Files[0].Path, opened.Files[1].Path)
	}
}

// With an editor that waits, closing it applies as Enter does: the edit is
// written without a key; with nothing changed the session ends unchanged at
// once, as the editor holds nothing unsaved; C still cancels before.
func TestEditWaitMode(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, content string
		cancel        bool
		want          string
		status        int
	}{
		{"edited", "new\n", false, output.Saved("hosts", core.Repairs{}), 0},
		{"nothing changed", "old\n", false, output.Unchanged([]string{"hosts"}), 0},
		{"cancelled first", "new\n", true, output.Cancelled([]string{"hosts"}), 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := newFakeHelper(make([]byte, proto.KeySize), tt.content)
			h.waits, h.closeEditor = true, make(chan struct{})
			e := newEditTest(t, h)
			e.start(e.file)
			e.waitForScreen(t, output.Opened([]string{"hosts"}, "Fake", "", nil, true))
			if tt.cancel {
				e.answer(t, "c")
			} else {
				waitForRaw(t, e.slave) // the question is waiting
				close(h.closeEditor)
			}
			if status := e.finish(t); status != tt.status {
				t.Errorf("status %d, problems %q", status, e.errs.String())
			}
			e.waitForScreen(t, tt.want)
			if strings.Contains(e.screen.String(), output.NothingChanged([]string{"hosts"})) {
				t.Error("the user was asked to save in an editor that has closed")
			}
			if !lineMode(t, e.slave) {
				t.Error("the terminal was left in raw mode")
			}
		})
	}
}

// The editor's close can come at any time, here after the user pressed
// Enter, before the content: it is passed over, the content applies, and
// with nothing changed the session ends unchanged at once. A close after the
// question whether the user saved ends that question too.
func TestEditClosedAfterEnter(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, content, want string
	}{
		{"edited", "new\n", "new\n"},
		{"nothing changed", "old\n", "old\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			h := newFakeHelper(make([]byte, proto.KeySize), tt.content)
			h.waits, h.closedBeforeContent = true, true
			e := newEditTest(t, h)
			e.start(e.file)
			e.answer(t, "\r")
			if status := e.finish(t); status != 0 || readTestFile(t, e.file) != tt.want {
				t.Errorf(
					"status %d, file %q, problems %q",
					status,
					readTestFile(t, e.file),
					e.errs.String(),
				)
			}
			if strings.Contains(e.screen.String(), output.NothingChanged([]string{"hosts"})) {
				t.Error("the user was asked to save in an editor that had closed")
			}
		})
	}
	t.Run("after the question whether the user saved", func(t *testing.T) {
		t.Parallel()
		h := newFakeHelper(make([]byte, proto.KeySize), "old\n")
		h.waits, h.closeEditor = true, make(chan struct{})
		e := newEditTest(t, h)
		e.start(e.file)
		e.answer(t, "\r")
		e.waitForScreen(t, output.NothingChanged([]string{"hosts"}))
		waitForRaw(t, e.slave) // asked again, listening again
		close(h.closeEditor)
		if status := e.finish(t); status != 0 {
			t.Errorf("status %d, problems %q", status, e.errs.String())
		}
		e.waitForScreen(t, output.Unchanged([]string{"hosts"}))
	})
}

// A helper that stops while the user is asked is said at once, without a key.
func TestEditHelperStopsDuringQuestion(t *testing.T) {
	t.Parallel()
	h := newFakeHelper(make([]byte, proto.KeySize), "new\n")
	h.waits, h.drop = true, make(chan struct{})
	e := newEditTest(t, h)
	e.start(e.file)
	waitForRaw(t, e.slave)
	close(h.drop)
	want := output.ConnectionClosed([]string{"hosts"}) + "\n"
	if status := e.finish(
		t,
	); status != 1 || e.errs.String() != want ||
		readTestFile(t, e.file) != "old\n" {
		t.Errorf(
			"status %d, problems %q, file %q",
			status,
			e.errs.String(),
			readTestFile(t, e.file),
		)
	}
}

// crontab's copy is named crontab, by a bare name that is never a path redit
// opens, and the Opened line says crontab alone, as on Debian (RD-58).
func TestNameCrontabCopy(t *testing.T) {
	t.Parallel()
	file := "/tmp/crontab.Ab3dE6gH9z"
	n := nameFiles([]string{file}, nil)
	want := []core.Copy{{Real: "crontab", Caller: "crontab"}}
	if !slices.Equal(n.shown, []string{"crontab"}) || !slices.Equal(n.names, []string{"crontab"}) ||
		!slices.Equal(n.copies, want) {
		t.Fatalf("shown %q, names %q, copies %+v", n.shown, n.names, n.copies)
	}
	got := output.Opened(n.names, "Notepad++", "", n.copies, false)
	if want := "Opened crontab in Notepad++. Press Enter to apply, or C to cancel."; got != want {
		t.Errorf("said %q, want %q", got, want)
	}
}

// As many files as redit opens at once are read, none refused for their
// number.
func TestReadMostFiles(t *testing.T) {
	t.Parallel()
	files := manyFiles(t, proto.MaxFiles)
	targets, problem := readTargets(files, nameFiles(files, nil))
	if problem != "" || len(targets) != proto.MaxFiles {
		t.Errorf("%d targets, problem %q", len(targets), problem)
	}
}
