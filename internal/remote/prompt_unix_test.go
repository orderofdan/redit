//go:build linux || darwin || freebsd

package remote

import (
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/testutil"
)

// openPty opens a pseudo-terminal: the test types into the master, and the
// prompt reads the slave as its terminal. Both are closed when the test ends.
// Each system has its own openMaster, which skips the test where there are
// no pseudo-terminals, and slaveName.
func openPty(t *testing.T) (master, slave *os.File) {
	t.Helper()
	master = openMaster(t)
	slave, err := os.OpenFile(slaveName(t, master), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = slave.Close() })
	return master, slave
}

// lineMode says whether the terminal reads whole lines and echoes them, as it
// does outside the prompt.
func lineMode(t *testing.T, tty *os.File) bool {
	t.Helper()
	var lines bool
	err := withFD(tty, func(fd int) error {
		termios, err := unix.IoctlGetTermios(fd, getTermios)
		if err == nil {
			lines = termios.Lflag&unix.ICANON != 0 && termios.Lflag&unix.ECHO != 0
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return lines
}

// waitForRaw waits, up to the same time as result, until the prompt has put
// the terminal in raw mode, so that what the test types is read as keys.
func waitForRaw(t *testing.T, tty *os.File) {
	t.Helper()
	// Polling terminal state, which nothing signals; synctest cannot fake it.
	if !testutil.Eventually(5*time.Second, func() bool { return !lineMode(t, tty) }) {
		t.Fatal("the prompt never put the terminal in raw mode")
	}
}

type askResult struct {
	answer core.Answer
	err    error
}

// ask runs Ask on the slave in the background.
func ask(slave *os.File, stop <-chan struct{}) <-chan askResult {
	done := make(chan askResult, 1)
	go func() {
		answer, err := Ask(slave, stop, nil)
		done <- askResult{answer, err}
	}()
	return done
}

func result(t *testing.T, done <-chan askResult) askResult {
	t.Helper()
	select {
	case r := <-done:
		return r
	case <-time.After(5 * time.Second):
		t.Fatal("the prompt did not answer")
		return askResult{}
	}
}

// typeKeys writes keys into the master, as the user typing.
func typeKeys(t *testing.T, master *os.File, keys string) {
	t.Helper()
	if _, err := master.WriteString(keys); err != nil {
		t.Fatal(err)
	}
}

// askAndType asks on the slave, types the key once the terminal is raw, and
// checks the answer and that the terminal is back in line mode.
func askAndType(t *testing.T, master, slave *os.File, key string, want core.Answer) {
	t.Helper()
	done := ask(slave, nil)
	waitForRaw(t, slave)
	typeKeys(t, master, key)
	if r := result(t, done); r.err != nil || r.answer != want {
		t.Errorf("key %q: answer %v, error %v; want %v", key, r.answer, r.err, want)
	}
	if !lineMode(t, slave) {
		t.Errorf("key %q: the terminal was left in raw mode", key)
	}
}

// Each key gives its answer, and the terminal is back in line mode after.
func TestAskKeys(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		key  string
		want core.Answer
	}{
		{"Enter", "\r", core.Apply},
		{"c", "c", core.Cancel},
		{"C", "C", core.Cancel},
		{"Ctrl+C", "\x03", core.Cancel},
		{"Escape", "\x1b", core.Cancel},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			master, slave := openPty(t)
			if !lineMode(t, slave) {
				t.Fatal("a new terminal is not in line mode")
			}
			askAndType(t, master, slave, tt.key, tt.want)
		})
	}
}

// A second question on the same terminal gets its own answer: the first
// question's reader stopped at its answer and takes no later key.
func TestAskTwice(t *testing.T) {
	t.Parallel()
	master, slave := openPty(t)
	askAndType(t, master, slave, "\r", core.Apply)
	askAndType(t, master, slave, "c", core.Cancel)
}

// A line typed after the answer reaches whatever reads the terminal next,
// such as git or crontab.
func TestAskLeavesLaterInput(t *testing.T) {
	t.Parallel()
	master, slave := openPty(t)
	askAndType(t, master, slave, "\r", core.Apply)
	typeKeys(t, master, "y\n")
	if err := slave.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 16)
	n, err := slave.Read(buf)
	if err != nil || string(buf[:n]) != "y\n" {
		t.Errorf("the next reader got %q, error %v; want the typed line", buf[:n], err)
	}
}

// A key typed before the question, such as a second Enter after the command,
// does not answer it.
func TestAskDiscardsEarlierKeys(t *testing.T) {
	t.Parallel()
	master, slave := openPty(t)
	typeKeys(t, master, "\r")
	askAndType(t, master, slave, "c", core.Cancel)
}

// A signal, such as SIGHUP when the SSH connection drops, cancels; the reader
// is stopped and the terminal is back in line mode.
func TestAskSignal(t *testing.T) {
	t.Parallel()
	master, slave := openPty(t)
	stop := make(chan struct{})
	done := ask(slave, stop)
	waitForRaw(t, slave)
	close(stop)
	if r := result(t, done); r.err != nil || r.answer != core.Cancel {
		t.Errorf("answer %v, error %v; want cancel", r.answer, r.err)
	}
	if !lineMode(t, slave) {
		t.Error("the terminal was left in raw mode")
	}
	askAndType(t, master, slave, "\r", core.Apply) // the stopped reader took nothing
}

// When the other end of the terminal goes away, the input ends, which cancels.
func TestAskInputEnds(t *testing.T) {
	t.Parallel()
	master, slave := openPty(t)
	done := ask(slave, nil)
	waitForRaw(t, slave)
	if err := master.Close(); err != nil {
		t.Fatal(err)
	}
	if r := result(t, done); r.err != nil || r.answer != core.Cancel {
		t.Errorf("answer %v, error %v; want cancel", r.answer, r.err)
	}
}

// A file that is not a terminal cannot be put in raw mode, which cancels.
func TestAskNotATerminal(t *testing.T) {
	t.Parallel()
	file := writeTestFile(t, "")
	f, err := os.Open(file) //nolint:gosec // G304: a file the test made.
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	if answer, err := Ask(f, nil, nil); err == nil || answer != core.Cancel {
		t.Errorf("answer %v, error %v; want cancel with an error", answer, err)
	}
}

// The editor closing answers core.Closed, restores the terminal, and leaves
// a line typed afterwards for the program that reads the terminal next.
func TestAskClosed(t *testing.T) {
	t.Parallel()
	master, slave := openPty(t)
	closed := make(chan struct{})
	done := make(chan askResult, 1)
	go func() {
		answer, err := Ask(slave, nil, closed)
		done <- askResult{answer, err}
	}()
	waitForRaw(t, slave)
	close(closed)
	if r := result(t, done); r.answer != core.Closed || r.err != nil {
		t.Fatalf("answer %v, error %v; want Closed", r.answer, r.err)
	}
	if !lineMode(t, slave) {
		t.Error("the terminal was left in raw mode")
	}
	typeKeys(t, master, "y\n")
	if err := slave.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 16)
	if n, err := slave.Read(buf); err != nil || string(buf[:n]) != "y\n" {
		t.Errorf("the next reader got %q, error %v; want the typed line", buf[:n], err)
	}
}

// What a terminal gives when its connection dropped ends the input, on each
// system: EIO on Linux and macOS, ENXIO on FreeBSD, where restoring the
// terminal's mode after the end failed with it (RD-54).
func TestInputEnded(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		err  error
		want bool
	}{
		{io.EOF, true},
		{os.ErrClosed, true},
		{fmt.Errorf("read: %w", syscall.EIO), true},
		{fmt.Errorf("restore: %w", syscall.ENXIO), true},
		{syscall.EBADF, false},
		{errors.New("other"), false},
	} {
		if got := inputEnded(tt.err); got != tt.want {
			t.Errorf("%v: got %v, want %v", tt.err, got, tt.want)
		}
	}
}
