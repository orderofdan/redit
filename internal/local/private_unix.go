//go:build unix

package local

import (
	"fmt"
	"os"
)

// makePrivateDir makes a new folder only its owner can use. It fails when the
// folder exists, so a session never shares a folder.
func makePrivateDir(dir string) error {
	if err := os.Mkdir(dir, 0o700); err != nil {
		return fmt.Errorf("make %s: %w", dir, err)
	}
	// The umask may have taken bits away, never added; this makes it exact.
	//nolint:gosec // G302: a folder needs its execute bit to be used.
	if err := os.Chmod(dir, 0o700); err != nil {
		return fmt.Errorf("make %s private: %w", dir, err)
	}
	return nil
}

// writePrivateFile makes a new file only its owner can use and writes content
// to it. It fails when the file exists.
func writePrivateFile(file string, content []byte) error {
	//nolint:gosec // G304: redit-local's own file, or the user's new SSH config.
	f, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("make %s: %w", file, err)
	}
	return writeAndClose(f, content)
}

// openLog opens a log to add to its end, making it only its owner can use
// when there is none, in one step, so two processes that open it at the same
// moment both get it.
func openLog(file string) (*os.File, error) {
	//nolint:gosec // G304: redit-local's own log.
	f, err := os.OpenFile(file, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", file, err)
	}
	return f, nil
}

// sharedWithOthers says whether users other than the open file's owner
// may use it: a group or other bit in its mode, the rule redit and OpenSSH
// keep for a private key. Extended access lists are not looked at, as
// OpenSSH does not look at them either.
func sharedWithOthers(f *os.File) (bool, error) {
	info, err := f.Stat()
	if err != nil {
		return false, fmt.Errorf("look at %s: %w", f.Name(), err)
	}
	return info.Mode().Perm()&0o077 != 0, nil
}

// makePrivate makes the file readable and writable by its owner alone.
func makePrivate(file string) error {
	if err := os.Chmod(file, 0o600); err != nil {
		return fmt.Errorf("make %s private: %w", file, err)
	}
	return nil
}
