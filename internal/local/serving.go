package local

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/orderofdan/redit/internal/idle"

	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// A serving is one Serve: the connections still in the handshake, the
// sessions open in it, and whether redit-local stop has asked it to stop.
type serving struct {
	ctx    context.Context // ends every session: Serve's own, or a stop now
	cancel context.CancelFunc
	ln     net.Listener

	mu       sync.Mutex
	greeting map[net.Conn]struct{} // not yet a session or a stop
	open     []*openFiles          // in the order they opened
	stopping bool                  // no new sessions; the end comes with the last
	ended    bool                  // the listener and greeting connections are closed
	asked    []net.Conn            // the stop requests, answered by closing them at the end
	begun    []time.Time           // when the sessions let in during the last minute began
	said     time.Time             // when the limit of a minute was last said

	opening chan struct{} // a place for each large open message read and not yet written to disk, maxOpening in all
}

// maxOpening is the most open messages larger than proto.SmallFrame the
// helper holds at once, each from its reading until its files are written
// into the session's folder (RD-89). Such a message carries a session's files, up to
// proto.MaxFrame, and every message after it is at most proto.SmallFrame, so
// a peer that holds the key, as a server does, can make the helper hold at
// most this many large messages (RD-64). One more is read and dropped,
// holding nothing, and redit is told the helper was full; a small message,
// such as redit-local stop's, never needs a place.
const maxOpening = 8

// openFiles are the names of one open session's files, as the busy and
// stopping messages say them.
type openFiles struct {
	names []string
}

func newServing(ctx context.Context, ln net.Listener) *serving {
	ctx, cancel := context.WithCancel(ctx)
	return &serving{
		ctx: ctx, cancel: cancel, ln: ln, greeting: map[net.Conn]struct{}{},
		opening: make(chan struct{}, maxOpening),
	}
}

// greet records a connection as in the handshake until done, and gives
// false when the helper no longer takes any.
func (s *serving) greet(raw net.Conn) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ended {
		return false
	}
	s.greeting[raw] = struct{}{}
	return true
}

// greeted records that a connection's handshake is over.
func (s *serving) greeted(raw net.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.greeting, raw)
}

// maxSessions is the most sessions the helper runs at once, and so the most
// sets of editor windows open from redit at once (owner's 20 for files,
// 2026-12-21, taken for sessions too). The folders kept from sessions whose
// connection dropped are bounded by maxDropped.
const maxSessions = 20

// maxDropped is how many session folders left by connections that dropped,
// in the last 14 days, may wait before redit-local refuses new sessions; it
// deletes no edited copy to make room (owner, 2026-12-22, RD-40). Sessions
// that redit cancels, or that fail, keep unmarked folders, so this bounds
// dropped connections only. Up to maxSessions running together may each see
// one fewer and open.
const maxDropped = 100

// maxPerMinute is the most sessions the helper lets begin in any minute,
// from all servers together, so a server that misuses the key, cancelling or
// finishing its sessions as fast as it opens them, cannot open editor windows
// without end (owner, 2026-12-22, RD-41).
const maxPerMinute = 20

// admit lets a session begin when fewer than maxPerMinute began in the minute
// before now, and records it; refused, it says to speak at most once a
// minute, so a flood gets one line and one notification, however the
// sessions before it were spread.
func (s *serving) admit(now time.Time) (ok, speak bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.begun = slices.DeleteFunc(
		s.begun,
		func(t time.Time) bool { return now.Sub(t) >= time.Minute },
	)
	if len(s.begun) >= maxPerMinute {
		speak = s.said.IsZero() || now.Sub(s.said) >= time.Minute
		if speak {
			s.said = now
		}
		return false, speak
	}
	s.begun = append(s.begun, now)
	return true, false
}

// begin records a session as open, in the same step that checks for a stop,
// so a stop either sees the session or the session sees the stop; nil when
// the helper is stopping, or runs as many sessions as it takes (full), and
// opens nothing new.
func (s *serving) begin(names []string) (o *openFiles, full bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.stopping:
		return nil, false
	case len(s.open) >= maxSessions:
		return nil, true
	}
	o = &openFiles{names}
	s.open = append(s.open, o)
	return o, false
}

// finished records that a session has ended; the last one to end while the
// helper is stopping ends it.
func (s *serving) finished(o *openFiles) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.open = slices.DeleteFunc(s.open, func(other *openFiles) bool { return other == o })
	if s.stopping && len(s.open) == 0 {
		s.end()
	}
}

// idle says whether no session is open and the helper still runs. A session
// that begins after it names its folder by the time it began, which no sweep
// of old folders takes, so the sweep needs no lock of its own.
func (s *serving) idle() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.open) == 0 && !s.stopping && s.ctx.Err() == nil
}

// end stops taking connections and closes those still in the handshake, so
// Serve returns once the last session has ended. The caller holds mu.
func (s *serving) end() {
	if s.ended {
		return
	}
	s.ended = true
	_ = s.ln.Close() // Serve's Accept then returns
	for raw := range s.greeting {
		_ = raw.Close() // not a session yet; it gets nothing
	}
}

// hasEnded says whether the helper stopped taking connections because it
// stops.
func (s *serving) hasEnded() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ended
}

// displayPaths makes each name fit a message, as busy and stopping carry
// them: a name redit sent as a whole path, with its server added, can be
// longer than a path may be.
func displayPaths(names []string) []string {
	fit := make([]string, len(names))
	for i, name := range names {
		fit[i] = proto.DisplayPath(name)
	}
	return fit
}

// openNames are the names of every open session's files.
func (s *serving) openNames() []string {
	var names []string
	for _, o := range s.open {
		names = append(names, o.names...)
	}
	return names
}

// stop decides a stop request in the mode the settings give: with files open
// it refuses, giving false, unless the mode is wait or now, or the helper
// already waits. Otherwise the helper is stopping: it keeps the request's
// connection for the end, and ends at once when nothing is open. It gives
// the names of the files open now, and whether the helper waits for them.
func (s *serving) stop(mode string, raw net.Conn) (names []string, stops, waits bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	names = s.openNames()
	if len(names) > 0 && mode == stopRefuse && !s.stopping {
		return names, false, false
	}
	s.stopping = true
	s.asked = append(s.asked, raw)
	if len(names) == 0 {
		s.end()
	}
	return names, true, len(names) > 0 && mode != stopNow
}

// closeAsked closes the stop requests' connections, which tells each
// redit-local stop that the helper has stopped, and says so once one asked.
func (s *serving) closeAsked(h *Helper) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.asked) > 0 {
		h.say(output.HelperHasStopped())
	}
	for _, raw := range s.asked {
		_ = raw.Close() // redit-local stop hears the end either way
	}
}

// stopAsked answers a stop: an error unless it carries this run's stop
// secret; busy, naming the open files, when the helper refuses; or stopping,
// naming them, after which the helper stops as the stop setting says.
func (h *Helper) stopAsked(s *serving, conn *proto.Conn, raw *idle.Conn, secret []byte) {
	if len(h.stopSecret) == 0 || subtle.ConstantTimeCompare(secret, h.stopSecret) != 1 {
		h.problemLine(output.HelperStopRefused())
		h.reply(conn, raw, proto.Message{Type: proto.TypeError, Code: proto.CodeWrongSecret})
		_ = raw.Close() // the helper goes on; this request is done
		return
	}
	mode := h.stopMode()
	names, stops, waits := s.stop(mode, raw)
	files := make([]proto.File, len(names))
	for i, name := range names {
		files[i] = proto.File{Path: name}
	}
	if !stops {
		h.reply(conn, raw, proto.Message{Type: proto.TypeBusy, Files: files})
		_ = raw.Close() // the helper goes on; this request is done
		return
	}
	h.say(output.HelperStopping(names, waits))
	h.reply(conn, raw, proto.Message{Type: proto.TypeStopping, Files: files, Waits: waits})
	if mode == stopNow {
		s.cancel()
	}
}

// stopMode is the stop setting as the settings file says it now, so a change
// needs no restart; the one read at the start when the file cannot be read.
func (h *Helper) stopMode() string {
	if h.SettingsFile == "" {
		return h.Settings.Stop
	}
	settings, err := loadForChoice(h.SettingsFile, noSystemEditor)
	if err != nil {
		return h.Settings.Stop
	}
	return settings.Stop
}

// reply sends redit-local stop the answer, giving it sendTimeout to take it;
// redit-local stop says it when the answer does not come.
func (*Helper) reply(conn *proto.Conn, raw *idle.Conn, m proto.Message) {
	if raw.WaitWrites(sendTimeout) == nil {
		_ = conn.Send(m) // as above
	}
}

// StopFile is where redit-local run keeps the secret redit-local stop must
// send, beside its log; it never leaves this computer, so redit on a server,
// which holds the key, cannot stop the helper.
func StopFile() (string, error) {
	sessions, err := SessionsRoot()
	if err != nil {
		return "", err
	}
	return stopFileBeside(sessions), nil
}

// stopFileBeside is the stop file beside the sessions folder.
func stopFileBeside(sessions string) string {
	return filepath.Join(filepath.Dir(sessions), "redit-local.stop")
}

// keepStopSecret writes a new stop secret for this run into its file, with
// the port it listens on, so redit-local stop and a second redit-local run
// find it after the port setting changed (RD-65.6), readable only by this
// user, and gives the function that removes it again as the run ends, unless
// another run has replaced it meanwhile. When it cannot be written, the
// helper says so and cannot be stopped with redit-local stop.
func (h *Helper) keepStopSecret(file string) func() {
	secret := make([]byte, proto.StopSecretSize)
	_, _ = rand.Read(secret) // never fails (crypto/rand)
	text := stopFileText(secret, h.Settings.Port)
	err := removeOldStopFile(file)
	if err == nil || errors.Is(err, fs.ErrNotExist) {
		err = writePrivateFile(file, text)
	}
	if err != nil {
		h.problemLine(output.StopFileNotWritten(file, err, stopHint))
		return func() {}
	}
	h.stopSecret = secret
	return func() {
		//nolint:gosec // G304: redit-local's own file, at its fixed place.
		if now, readErr := os.ReadFile(file); readErr == nil && bytes.Equal(now, text) {
			_ = os.Remove(file) // a file left behind is replaced at the next start
		}
	}
}

// stopFileWait is how long redit-local run tries to remove the stop file a
// moment's reader holds open (RD-86).
const stopFileWait = time.Second

// removeOldStopFile removes the stop file an earlier run left, trying again
// for up to stopFileWait while another process reads it for a moment, as
// redit-local stop or a second run may, which Windows refuses (RD-86).
func removeOldStopFile(file string) error {
	deadline := time.Now().Add(stopFileWait)
	for {
		err := os.Remove(file)
		if !removePassing(err) || time.Now().After(deadline) {
			return err //nolint:wrapcheck // the caller names the file.
		}
		time.Sleep(stopFileWait / 50)
	}
}

// readStopFile reads the secret redit-local run keeps in its file, and the
// port it listens on, 0 when the file names none, as one from before RD-65.6.
func readStopFile(file string) ([]byte, int, error) {
	//nolint:gosec // G304: redit-local's own file, at its fixed place.
	text, err := os.ReadFile(file)
	if err != nil {
		return nil, 0, err //nolint:wrapcheck // the caller names the file.
	}
	first, rest, _ := strings.Cut(string(text), "\n")
	secret, err := proto.ParseStopSecret([]byte(first))
	if err != nil {
		return nil, 0, err
	}
	port, err := strconv.Atoi(strings.TrimSpace(rest))
	if err != nil || port < 1 || port > 65535 { // none, or damaged: the setting's
		port = 0
	}
	return secret, port, nil
}

// stopFileText is what the stop file holds: the secret, as hexadecimal
// digits, and the port the run listens on, each on a line of its own.
func stopFileText(secret []byte, port int) []byte {
	return []byte(hex.EncodeToString(secret) + "\n" + strconv.Itoa(port) + "\n")
}
