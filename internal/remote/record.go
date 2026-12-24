package remote

import (
	"cmp"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/orderofdan/redit/internal/core"
)

// keptRecord ends the name of the record beside a kept original. A copy's
// own name ends in digits, never in this, and neither does a record being
// rewritten, which ends in newRecord, so no run reads either as a record.
const keptRecord = ".target"

// newRecord ends the name a record is rewritten under before it is renamed
// over the old one (RD-44).
const newRecord = ".new"

// writeRecords writes the record of each original WriteAll keeps, once no
// file is a conflict and before any is written: the file, the real file
// behind a caller's copy, this server, which file it is, the checksums of the
// original and of the new content, the session's write, and whether the write
// created the file (RD-61), so a later run
// can tell a write that was cut off from one that finished, also partway
// through several files. Each stays locked while WriteAll runs, so a run at
// the same time sees a write in progress, and the kernel ends the lock with a
// redit that dies (RD-39). Without a server name, records cannot be told
// apart from another server's, and none is written.
func writeRecords(opened []*pending, changes []Change) error {
	host, err := os.Hostname()
	if err != nil || host == "" {
		return nil //nolint:nilerr // no name: no records, and the write goes on
	}
	batch := make([]byte, 8)
	_, _ = rand.Read(batch) // crypto/rand does not fail on Linux
	for i, p := range opened {
		c := changes[i]
		if p.kept == "" || p.done ||
			c.Expect != nil { // nothing to write, or a copy that is not an original
			continue
		}
		file, err := recordedName(c, p.info)
		if err == nil {
			dev, inode := fileID(p.info)
			r := core.KeptRecord{
				File:  file,
				Shown: cmp.Or(c.Shown, file),
				Host:  host,
				Dev:   dev,
				Inode: inode,
				Original: core.Sum(
					p.original,
				),
				Content: core.Sum(c.Content),
				Batch:   hex.EncodeToString(batch),
				Written: time.Now().Unix(),
				New:     p.created,
			}
			p.record, err = createRecord(p.kept+keptRecord, r)
		}
		if err != nil {
			return &BatchError{
				File: c.File,
				Err:  &CopyError{Folder: filepath.Dir(p.kept), Err: err},
			}
		}
	}
	return nil
}

// recordedName is the file a record names: the absolute name, or the file it
// leads to when that name is a link, which the write followed, since a later
// run puts an original back only into a regular file, never through a link
// (RD-60). That is the path the name led to when redit read the file, links
// in its folders followed too (RD-90), or, for a change without one, the
// link's target found again. Only while that file is the one the write
// opened: a link pointed elsewhere or removed meanwhile keeps its own name,
// which the next run sees as changed or gone and offers only D and Enter for.
func recordedName(c Change, opened os.FileInfo) (string, error) {
	if c.Resolved != "" {
		if abs, err := filepath.Abs(c.Resolved); err == nil {
			if now, err := os.Lstat(abs); err == nil && os.SameFile(now, opened) { // never a link
				return abs, nil
			}
		}
	}
	file := c.File
	abs, err := filepath.Abs(file)
	if err != nil {
		return "", fmt.Errorf("name the file: %w", err)
	}
	if !isLink(abs) {
		return abs, nil
	}
	target, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return abs, nil //nolint:nilerr // the link's own name, as said above
	}
	if now, err := os.Stat(target); err != nil || !os.SameFile(now, opened) {
		return abs, nil //nolint:nilerr // as above
	}
	return target, nil
}

// createRecord makes a record, locked, synced, with its name synced in the
// folder, and gives it open to hold the lock.
func createRecord(name string, r core.KeptRecord) (*os.File, error) {
	//nolint:gosec // G304: a new file in redit's own copies folder.
	f, err := os.OpenFile(name, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, fmt.Errorf("make the record: %w", err)
	}
	err = lockFile(f, true)
	if err == nil {
		_, err = f.WriteString(r.Format())
	}
	if err == nil {
		err = f.Sync()
	}
	if err != nil {
		_ = os.Remove(name)
		_ = f.Close()
		return nil, fmt.Errorf("write the record: %w", err)
	}
	syncFolder(filepath.Dir(name))
	return f, nil
}

// dropKept deletes a kept original and its record, the record first, with
// its lock held until it is gone. One that cannot be deleted is private to
// the user; a record left is asked about on the next run.
func (p *pending) dropKept() {
	if p.record != nil {
		if os.Remove(p.kept+keptRecord) != nil { // a system that removes no open file
			_ = p.record.Close()
			_ = os.Remove(p.kept + keptRecord)
		}
		syncFolder(filepath.Dir(p.kept))
		_ = p.record.Close()
		p.record = nil
	}
	_ = os.Remove(p.kept)
}
