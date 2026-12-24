package remote

import (
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"
	"time"

	"golang.org/x/term"

	"github.com/orderofdan/redit/internal/core"
)

// Ask waits on the terminal for the user's answer (core.AnswerOf): Enter
// applies, and C, Escape or Ctrl+C cancel. First it discards keys typed before
// it asked, so a second Enter typed after the command does not answer. The
// terminal is in raw mode while it waits, so Ctrl+C arrives as a key rather
// than as a signal that would also stop git, visudo or sudoedit. A closed stop
// channel, which a signal such as SIGHUP closes when the SSH connection drops,
// and the end of the terminal's input cancel.
//
// Keys are read in chunks rather than one byte at a time, because only a chunk
// tells Escape from an arrow, which starts with the same byte. The reading
// stops at the answer, and Ask always stops its reader before it restores the
// terminal's mode and returns, so no later key, meant for git, crontab or a
// second question, is taken.
//
// When closed is closed, the editor that waits has closed its window, which
// answers core.Closed, as Enter does (decision 0005); a nil closed never is.
func Ask(tty *os.File, stop, closed <-chan struct{}) (core.Answer, error) {
	return askWith(tty, stop, closed, core.AnswerOf)
}

// AskConflict is Ask for the question after a file changed on the server
// meanwhile: O overwrites, as Apply, and Enter decides nothing
// (core.ConflictAnswerOf).
func AskConflict(tty *os.File, stop <-chan struct{}) (core.Answer, error) {
	return askWith(tty, stop, nil, core.ConflictAnswerOf)
}

// AskCreate is Ask for the question before redit opens files that do not
// exist (core.CreateAnswerOf): only Y goes on.
func AskCreate(tty *os.File, stop <-chan struct{}) (core.Answer, error) {
	return askWith(tty, stop, nil, core.CreateAnswerOf)
}

// AskRestore is Ask for the question about a write that did not finish
// (core.RestoreAnswerOf): Apply puts the original back, where restore says
// it may be offered, Delete deletes it, and Cancel leaves it.
func AskRestore(tty *os.File, stop <-chan struct{}, restore bool) (core.Answer, error) {
	return askWith(
		tty,
		stop,
		nil,
		func(chunk []byte) core.Answer { return core.RestoreAnswerOf(chunk, restore) },
	)
}

// AskChoice is Ask for a question with choices numbered from 1 to n
// (core.ChoiceOf): it gives the number pressed, with Apply, or 0 with the
// answer: Here for T, or Cancel when the user cancelled or a signal came.
func AskChoice(tty *os.File, stop <-chan struct{}, n int, here bool) (int, core.Answer, error) {
	choice := 0 // set by the reader, which askWith waits for before it returns
	answer, err := askWith(tty, stop, nil, func(chunk []byte) core.Answer {
		number, answer := core.ChoiceOf(chunk, n, here)
		if answer == core.Apply {
			choice = number
		}
		return answer
	})
	if answer != core.Apply {
		return 0, answer, err
	}
	return choice, answer, err
}

// askWith waits for an answer, reading each chunk of keys with answerOf, or
// until closed is closed, which answers core.Closed; a nil closed never is.
func askWith(
	tty *os.File,
	stop, closed <-chan struct{},
	answerOf func([]byte) core.Answer,
) (core.Answer, error) {
	var state *term.State
	err := withFD(tty, func(fd int) error {
		discardInput(fd)
		var err error
		state, err = term.MakeRaw(fd)
		return err //nolint:wrapcheck // wrapped below, with what was being done.
	})
	if err != nil {
		return core.Cancel, fmt.Errorf("put the terminal in raw mode: %w", err)
	}
	answer, err := wait(tty, stop, closed, answerOf)
	restoreErr := withFD(tty, func(fd int) error { return term.Restore(fd, state) })
	// A terminal that is gone has no mode left to restore.
	if restoreErr != nil && !inputEnded(restoreErr) {
		err = errors.Join(err, fmt.Errorf("restore the terminal: %w", restoreErr))
	}
	return answer, err
}

// withFD runs f with the terminal's file descriptor. It does not use Fd,
// which would put the file in blocking mode, where read deadlines no longer
// stop a read.
func withFD(tty *os.File, f func(fd int) error) error {
	conn, err := tty.SyscallConn()
	if err != nil {
		return fmt.Errorf("reach the terminal: %w", err)
	}
	var ferr error
	if err := conn.Control(
		func(fd uintptr) { ferr = f(int(fd)) },
	); err != nil {
		return fmt.Errorf("reach the terminal: %w", err)
	}
	return ferr
}

// asked is what the reader found: an answer, keyed when a key gave it, or
// the end of input.
type asked struct {
	answer core.Answer
	keyed  bool
	err    error
}

// wait reads until an answer, the end of input, stop closes, which cancels,
// or closed closes, which is core.Closed. On either, it ends the read with a
// deadline and waits for the reader to finish, so no later key is taken.
func wait(
	tty *os.File,
	stop, closed <-chan struct{},
	answerOf func([]byte) core.Answer,
) (core.Answer, error) {
	done := make(chan asked, 1)
	go read(tty, done, answerOf)
	answer := core.Cancel
	select {
	case r := <-done:
		return r.answer, r.err
	case <-stop:
	case <-closed:
		answer = core.Closed
	}
	if tty.SetReadDeadline(time.Now()) == nil {
		// A C the user typed as the editor closed wins over the close.
		if r := <-done; r.keyed && r.answer == core.Cancel {
			answer = core.Cancel
		}
		_ = tty.SetReadDeadline(time.Time{}) // the reader has stopped; this only clears it
	}
	return answer, nil
}

// read reads chunks until one answers or the input ends, and reports it once.
func read(tty *os.File, done chan<- asked, answerOf func([]byte) core.Answer) {
	buf := make([]byte, 64)
	for {
		n, err := tty.Read(buf)
		if answer := answerOf(buf[:n]); answer != core.NoAnswer {
			done <- asked{answer: answer, keyed: true}
			return
		}
		if err != nil {
			if inputEnded(err) || errors.Is(err, os.ErrDeadlineExceeded) {
				err = nil
			} else {
				err = fmt.Errorf("read the terminal: %w", err)
			}
			done <- asked{answer: core.Cancel, err: err}
			return
		}
	}
}

// inputEnded says whether a read error means the terminal's input ended: the
// end of the file, a closed file, or what a terminal whose connection dropped
// returns, EIO on Linux and macOS and ENXIO on FreeBSD, whose terminal is
// gone with its connection (RD-54).
func inputEnded(err error) bool {
	return errors.Is(err, io.EOF) || errors.Is(err, os.ErrClosed) || errors.Is(err, syscall.EIO) ||
		errors.Is(err, syscall.ENXIO)
}
