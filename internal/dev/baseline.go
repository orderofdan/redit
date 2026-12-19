package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
)

// A session's baseline is what was already changed when it started, so that
// the stop hook judges only the work done in the session.

// sessionsDir holds one baseline per Claude Code session; it is git-ignored.
const sessionsDir = ".claude/state/sessions"

// baselineAge is how long a session's baseline is kept.
const baselineAge = 14 * 24 * time.Hour

// sessionIDs are the IDs used as file names; anything else gets no baseline.
var sessionIDs = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

type baseline struct {
	Head  string            `json:"head"`  // the commit HEAD named
	Files map[string]string `json:"files"` // each changed file's content hash
}

func baselineFile(sessionID string) (string, bool) {
	if !sessionIDs.MatchString(sessionID) {
		return "", false
	}
	return path.Join(sessionsDir, sessionID+".json"), true
}

// saveBaseline records the session's starting point once. Resuming or
// compacting a session keeps its first baseline, so work done before a resume
// still counts.
func saveBaseline(ctx context.Context, e *env, sessionID string) error {
	file, ok := baselineFile(sessionID)
	if !ok {
		return nil
	}
	if _, err := os.Stat(file); err == nil {
		return nil
	}
	head, err := e.r.run(ctx, command{args: []string{"git", "rev-parse", "HEAD"}})
	if err != nil {
		return err
	}
	b := baseline{Head: strings.TrimSpace(string(head))}
	if b.Files, err = snapshot(ctx, e, b.Head); err != nil {
		return err
	}
	data, _ := json.Marshal(b) // a string and a map of strings always marshal
	if err := os.MkdirAll(sessionsDir, 0o750); err != nil {
		return errWriting(sessionsDir, err)
	}
	if err := os.WriteFile(file, data, 0o600); err != nil {
		return errWriting(file, err)
	}
	return removeOldBaselines(e.now())
}

func removeOldBaselines(now time.Time) error {
	entries, err := os.ReadDir(sessionsDir)
	if err != nil {
		return errReading(sessionsDir, err)
	}
	for _, entry := range entries {
		info, err := entry.Info()
		if err == nil && now.Sub(info.ModTime()) > baselineAge {
			name := path.Join(sessionsDir, entry.Name())
			if err := os.Remove(name); err != nil {
				return errWriting(name, err)
			}
		}
	}
	return nil
}

// loadBaseline reads the session's baseline. Without one, as when the hooks
// were added in the middle of a session, every uncommitted change counts.
func loadBaseline(sessionID string) (baseline, error) {
	none := baseline{Head: "HEAD"}
	file, ok := baselineFile(sessionID)
	if !ok {
		return none, nil
	}
	data, err := os.ReadFile(file) //nolint:gosec // G304: a file name checked against sessionIDs.
	if errors.Is(err, fs.ErrNotExist) {
		return none, nil
	}
	if err != nil {
		return none, errReading(file, err)
	}
	var b baseline
	if err := json.Unmarshal(data, &b); err != nil {
		return none, errReading(file, err)
	}
	return b, nil
}

// touchedFiles lists the files the session changed: files whose content
// differs from what it was at the start, including files committed since.
func touchedFiles(ctx context.Context, e *env, sessionID string) ([]string, error) {
	b, err := loadBaseline(sessionID)
	if err != nil {
		return nil, err
	}
	now, err := snapshot(ctx, e, b.Head)
	if err != nil {
		return nil, err
	}
	var touched []string
	for _, name := range slices.Sorted(maps.Keys(now)) {
		if b.Files[name] != now[name] {
			touched = append(touched, name)
		}
	}
	for name := range b.Files {
		if _, ok := now[name]; !ok { // changed at the start, and since put back
			touched = append(touched, name)
		}
	}
	slices.Sort(touched)
	return touched, nil
}

// snapshot hashes every file that differs from the commit, and every untracked
// file git does not ignore.
func snapshot(ctx context.Context, e *env, commit string) (map[string]string, error) {
	changed, err := e.r.run(
		ctx,
		command{args: []string{"git", "diff", "--name-only", "-z", commit, "--"}},
	)
	if err != nil {
		return nil, err
	}
	untracked, err := e.r.run(ctx, command{
		args: []string{"git", "ls-files", "--others", "--exclude-standard", "-z"},
	})
	if err != nil {
		return nil, err
	}
	files := map[string]string{}
	for name := range bytes.SplitSeq(append(changed, untracked...), []byte{0}) {
		if len(name) > 0 {
			files[string(name)] = fileHash(string(name))
		}
	}
	return files, nil
}

// fileHash is the file's content hash, or "deleted" when it is gone.
func fileHash(name string) string {
	data, err := os.ReadFile(name) //nolint:gosec // G304: a path git listed in this repo.
	if err != nil {
		return "deleted"
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
