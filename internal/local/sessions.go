package local

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"time"

	"github.com/orderofdan/redit/internal/core"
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
}

// NewSession makes a new private folder under root for the files redit sent,
// named by their paths on the server. Each file gets a numbered subfolder of
// its own and keeps its name, made safe for this system, so the editor's title
// and the screen reader say the real name, and two files never share a path,
// even when their names match or differ only in case. A folder left half made
// by a failure is removed.
func NewSession(root string, paths []string, now time.Time) (*Session, error) {
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, fmt.Errorf("make the sessions folder: %w", err)
	}
	random := make([]byte, 4)
	_, _ = rand.Read(random) // crypto/rand.Read never fails
	dir := filepath.Join(root, now.UTC().Format(sessionStamp)+"-"+hex.EncodeToString(random))
	if err := makePrivateDir(dir); err != nil {
		return nil, fmt.Errorf("make the session folder: %w", err)
	}
	s, err := fill(dir, paths)
	if err != nil {
		_ = os.RemoveAll(dir) // the error that matters is the one returned
		return nil, err
	}
	return s, nil
}

// fill opens a new session folder as a root and makes a subfolder per file.
func fill(dir string, paths []string) (*Session, error) {
	r, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open the session folder: %w", err)
	}
	s := &Session{Dir: dir, root: r}
	for i, p := range paths {
		sub := strconv.Itoa(i + 1)
		if err := r.Mkdir(sub, 0o700); err != nil {
			_ = r.Close()
			return nil, fmt.Errorf("make the session folder: %w", err)
		}
		name := path.Join(sub, core.SafeName(path.Base(p)))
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

// RemoveOld deletes session folders under root that were made more than two
// weeks before now: kept after a cancel or a failure, and forgotten. The age
// comes from the time in the folder's name, which editing a file inside does
// not change. A folder that cannot be removed, such as one whose file an
// editor still holds open on Windows, does not stop the others.
func RemoveOld(root string, now time.Time) error {
	entries, err := os.ReadDir(root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("list the sessions folder: %w", err)
	}
	var problems []error
	for _, entry := range entries {
		name := entry.Name()
		if len(name) < len(sessionStamp) || !entry.IsDir() {
			continue
		}
		made, err := time.Parse(sessionStamp, name[:len(sessionStamp)])
		if err != nil || now.Sub(made) <= sessionAge {
			continue // not a session folder, or not old yet
		}
		if err := os.RemoveAll(filepath.Join(root, name)); err != nil {
			problems = append(problems, fmt.Errorf("remove an old session folder: %w", err))
		}
	}
	return errors.Join(problems...)
}
