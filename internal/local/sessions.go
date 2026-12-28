package local

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// sessionAge is how long a kept session folder stays before it is removed.
const sessionAge = 14 * 24 * time.Hour

// sessionStamp is the time at the start of a session folder's name.
const sessionStamp = "20060102-150405"

// A Session is one session's private folder and the files in it, in the order
// redit sent them. Files are full paths, for the editor; everything the
// helper does below the folder goes through an os.Root, so no name from the
// server, and no link an editor leaves, can lead it outside the folder.
type Session struct {
	Dir   string
	Files []string
	root  *os.Root
	names []string // each file's name inside the folder, such as 1/hosts
	about sessionAbout
}

// aboutFile is the file in a session's folder that says what the session
// is, for redit-local sessions (RD-70). Each file of a session is in a
// numbered folder, so no name meets it.
const aboutFile = "about"

// sessionAbout is what a session's folder says of it: the server its files
// came from, as the key that passed names it, their paths there, whether it
// is open now, why its copies were kept, as a word keptWords gives, or none,
// and when redit-local sessions last opened them again, which keeps them 14
// more days (RD-73).
type sessionAbout struct {
	Host     string    `json:"host,omitzero"`
	Paths    []string  `json:"paths"`
	Open     bool      `json:"open,omitzero"`
	Kept     string    `json:"kept,omitzero"`
	Reopened time.Time `json:"reopened,omitzero"`
	// Guessed is a folder from before RD-70, whose copies are found anew at
	// each look, as an editor's file beside one can change which is taken;
	// reopening it records only the time.
	Guessed bool `json:"guessed,omitzero"`
}

// keptWords are the words an about file gives for why a session's copies
// were kept, which stay the same whatever output.KeptBecause's order.
var keptWords = map[output.KeptBecause]string{
	output.KeptConnectionEnded: "dropped",
	output.KeptCancelled:       "cancelled",
	output.KeptFailed:          "failed",
	output.KeptStopped:         "stopped",
	output.KeptNotAllOpened:    "not-all-opened",
}

// keptWhy is why an about file says a session's copies were kept; false for
// a word it does not know, or none.
func keptWhy(word string) (output.KeptBecause, bool) {
	for why, w := range keptWords {
		if w == word {
			return why, true
		}
	}
	return 0, false
}

// copyName is the name inside a session's folder of the copy of its i'th
// file, whose path on the server is p.
func copyName(i int, p string) string {
	return path.Join(strconv.Itoa(i+1), core.SafeName(path.Base(p)))
}

// Describe writes what the session is into its folder, under a new name and
// renamed, so a reader finds it whole or not at all.
func (s *Session) Describe(a sessionAbout) error {
	err := stageAbout(s.root, a)
	if err == nil {
		err = s.root.Rename(aboutFile+".new", aboutFile)
	}
	if err != nil {
		return fmt.Errorf("describe the session: %w", err)
	}
	s.about = a
	return nil
}

func stageAbout(r *os.Root, a sessionAbout) error {
	text, err := json.Marshal(a)
	if err == nil {
		err = r.WriteFile(aboutFile+".new", text, 0o600)
	}
	if err != nil {
		return fmt.Errorf("prepare session details: %w", err)
	}
	return nil
}

// aboutIn reads what a session's folder says of it; false for a folder
// without it, as one from before RD-70.
func aboutIn(r *os.Root) (sessionAbout, bool) {
	text, err := r.ReadFile(aboutFile)
	var a sessionAbout
	if err != nil || json.Unmarshal(text, &a) != nil {
		return sessionAbout{}, false
	}
	return a, true
}

// clearOpen says of every session under root that it is not open, as none
// is when redit-local run starts; a helper that ended without saying so
// leaves its sessions marked open.
func clearOpen(root string) {
	folders, _ := sessionFolders(root) // RemoveOld, just before, said a folder it cannot list
	for _, f := range folders {
		r, err := os.OpenRoot(filepath.Join(root, f.name))
		if err != nil {
			continue
		}
		if a, ok := aboutIn(r); ok && a.Open {
			a.Open = false
			_ = describeIn(r, a) // a mark left says open; redit-local sessions then leaves it alone
		}
		_ = r.Close()
	}
}

// describeIn writes what a session's folder, open as r, says of it.
func describeIn(r *os.Root, a sessionAbout) error {
	s := &Session{Dir: r.Name(), root: r}
	return s.Describe(a)
}

// lastUsed is when a session folder was made, or when redit-local sessions
// last opened its copies again, whichever is later (RD-73).
func lastUsed(dir string, made time.Time) time.Time {
	r, err := os.OpenRoot(dir)
	if err != nil {
		return made
	}
	defer r.Close() //nolint:errcheck // read only.
	if a, ok := aboutIn(r); ok && a.Reopened.After(made) {
		return a.Reopened
	}
	return made
}

// NewSession makes a new private folder under root for the files redit sent,
// named by their paths on the server. Each file gets a numbered subfolder of
// its own and keeps its name, made safe for this system, so the editor's title
// and the screen reader say the real name, and two files never share a path,
// even when their names match or differ only in case. A folder left half made
// by a failure is removed.
func NewSession(root, host string, paths []string, now time.Time) (*Session, error) {
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, fmt.Errorf("make the sessions folder: %w", err)
	}
	random := make([]byte, 4)
	_, _ = rand.Read(random) // crypto/rand.Read never fails
	dir := filepath.Join(root, now.UTC().Format(sessionStamp)+"-"+hex.EncodeToString(random))
	if err := makePrivateDir(dir); err != nil {
		return nil, fmt.Errorf("make the session folder: %w", err)
	}
	s, err := fill(dir, host, paths)
	if err != nil {
		_ = os.RemoveAll(dir) // the error that matters is the one returned
		return nil, err
	}
	return s, nil
}

// fill opens a new session folder as a root, says in it that the session is
// open, before anything else is in it, and makes a subfolder per file.
func fill(dir, host string, paths []string) (*Session, error) {
	r, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open the session folder: %w", err)
	}
	s := &Session{Dir: dir, root: r}
	if err := s.Describe(sessionAbout{Host: host, Paths: paths, Open: true}); err != nil {
		_ = r.Close()
		return nil, err
	}
	for i, p := range paths {
		if err := r.Mkdir(strconv.Itoa(i+1), 0o700); err != nil {
			_ = r.Close()
			return nil, fmt.Errorf("make the session folder: %w", err)
		}
		name := copyName(i, p)
		s.names = append(s.names, name)
		s.Files = append(s.Files, filepath.Join(dir, filepath.FromSlash(name)))
	}
	return s, nil
}

// Write writes a file of the session, readable only by the owner.
func (s *Session) Write(i int, content []byte) error {
	if err := s.root.WriteFile(s.names[i], content, 0o600); err != nil {
		return fmt.Errorf("write the session's copy: %w", err)
	}
	return nil
}

// Read reads a file of the session as the editor left it, refusing one larger
// than redit edits.
func (s *Session) Read(i int) ([]byte, error) {
	f, err := s.root.Open(s.names[i])
	if err != nil {
		return nil, fmt.Errorf("read the session's copy: %w", err)
	}
	defer f.Close() //nolint:errcheck // read only; closing cannot lose anything.
	content, err := io.ReadAll(io.LimitReader(f, proto.MaxFileSize+1))
	if err != nil {
		return nil, fmt.Errorf("read the session's copy: %w", err)
	}
	if len(content) > proto.MaxFileSize {
		return nil, core.ErrTooLarge
	}
	return content, nil
}

// droppedMark is the file in a session's folder that says its connection
// dropped, so a server that drops sessions without end can be refused
// (RD-40). Each file of a session is in a numbered folder, so no name meets it.
const droppedMark = "dropped"

// MarkDropped marks the folder of a session whose connection dropped.
// A file of that name there already, which an editor's Save as could put
// there, is left as it is and counts as the mark.
func (s *Session) MarkDropped() error {
	f, err := s.root.OpenFile(droppedMark, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("mark the session folder: %w", err)
	}
	return f.Close() //nolint:wrapcheck // an empty file; its close adds nothing to say.
}

// CountDropped counts the session folders under root that are marked as
// left by a connection that dropped and were made in the last 14 days. A
// folder opened again stops counting then, though RemoveOld keeps it 14
// days from its reopening (RD-73).
func CountDropped(root string, now time.Time) int {
	folders, _ := sessionFolders(root) // none read, none counted
	n := 0
	for _, f := range folders {
		if now.Sub(f.made) > sessionAge {
			continue
		}
		if _, err := os.Lstat(filepath.Join(root, f.name, droppedMark)); err == nil {
			n++
		}
	}
	return n
}

// A sessionFolder is a session folder's name and when it was made.
type sessionFolder struct {
	name string
	made time.Time
}

// sessionFolders lists the session folders under root, leaving out
// anything else; a root that is not there holds none.
func sessionFolders(root string) ([]sessionFolder, error) {
	entries, err := os.ReadDir(root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list the sessions folder: %w", err)
	}
	var folders []sessionFolder
	for _, entry := range entries {
		if made, ok := sessionMade(entry); ok {
			folders = append(folders, sessionFolder{entry.Name(), made})
		}
	}
	return folders, nil
}

// Close lets go of the folder, which stays: a cancelled or failed session
// keeps the edited copy.
func (s *Session) Close() error {
	if err := s.root.Close(); err != nil {
		return fmt.Errorf("close the session folder: %w", err)
	}
	return nil
}

// Remove deletes the session's folder: the server confirmed the write, or
// nothing changed.
func (s *Session) Remove() error {
	_ = s.root.Close() // the folder goes; closing it first only frees it
	if err := os.RemoveAll(s.Dir); err != nil {
		return fmt.Errorf("remove the session folder: %w", err)
	}
	return nil
}

// sessionMade is when a session folder was made, from the time its name
// starts with; it gives false for anything that is not a session folder.
func sessionMade(entry fs.DirEntry) (time.Time, bool) {
	name := entry.Name()
	if !entry.IsDir() || len(name) < len(sessionStamp) {
		return time.Time{}, false
	}
	made, err := time.Parse(sessionStamp, name[:len(sessionStamp)])
	return made, err == nil
}

// keptSessions counts the session folders under root and the bytes their
// files hold; a folder gone by the time it is read, as when its session
// ended meanwhile, counts as none.
func keptSessions(root string) (count int, size int64, err error) {
	folders, err := sessionFolders(root)
	for _, f := range folders {
		folder := filepath.Join(root, f.name)
		_ = filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil //nolint:nilerr // a folder or file gone meanwhile counts as nothing
			}
			if path == folder {
				count++
			}
			if info, infoErr := d.Info(); infoErr == nil && info.Mode().IsRegular() {
				size += info.Size()
			}
			return nil
		})
	}
	return count, size, err
}

// RemoveOld deletes session folders under root that were made more than two
// weeks before now: kept after a cancel or a failure, and forgotten. The age
// comes from the time in the folder's name, which editing a file inside does
// not change, or from when redit-local sessions last opened its copies
// again, so copies being recovered stay (RD-73). A folder that cannot be
// removed, such as one whose file an editor still holds open on Windows,
// does not stop the others.
func RemoveOld(root string, now time.Time) error {
	folders, err := sessionFolders(root)
	if err != nil {
		return err
	}
	folders = slices.DeleteFunc(
		folders,
		func(f sessionFolder) bool { return now.Sub(f.made) <= sessionAge },
	)
	if len(folders) == 0 {
		return nil // nothing old, so nothing to lock
	}
	// So redit-local sessions does not open one again as it goes (RD-93).
	release, err := lockSessions(root, changeLock, true)
	if err != nil {
		return err
	}
	defer release()
	var problems []error
	for _, f := range folders {
		dir := filepath.Join(root, f.name)
		if now.Sub(lastUsed(dir, f.made)) <= sessionAge {
			continue // opened again lately
		}
		if err := os.RemoveAll(dir); err != nil {
			problems = append(problems, fmt.Errorf("remove an old session folder: %w", err))
		}
	}
	return errors.Join(problems...)
}
