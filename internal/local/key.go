package local

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// KeyFile is this computer's key, beside the sessions folder in redit-local's
// own data folder, which is private to the user and does not roam with a
// Windows profile (decision 0008, Update 2026-12-19).
func KeyFile() (string, error) {
	root, err := SessionsRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(root), "key"), nil
}

// errKeyNotPrivate is a key file, this computer's or a server's, with an
// access list or mode that lets other users read it.
var errKeyNotPrivate = errors.New("other users can read it")

// A KeyError is a key the helper cannot use.
type KeyError struct {
	File string
	Err  error
}

func (e *KeyError) Error() string { return fmt.Sprintf("read the key %s: %v", e.File, e.Err) }

func (e *KeyError) Unwrap() error { return e.Err }

// Problem is the line redit-local prints for a key it cannot use.
func (e *KeyError) Problem() string {
	switch {
	case errors.Is(e.Err, fs.ErrNotExist):
		return output.LocalKeyMissing(e.File)
	case errors.Is(e.Err, errKeyNotPrivate):
		return output.LocalKeyNotPrivate(e.File)
	}
	return output.LocalKeyNotValid(e.File, e.Err)
}

// CreateKey makes this computer's key: 32 random bytes, written as 64
// hexadecimal digits in a new file only the user can read. It fails when the
// file exists, so a key is never replaced.
func CreateKey(file string) ([]byte, error) {
	key := make([]byte, proto.KeySize)
	_, _ = rand.Read(key) // crypto/rand.Read never fails
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return nil, fmt.Errorf("make the folder for the key: %w", err)
	}
	if err := writePrivateFile(file, []byte(proto.KeyText(key))); err != nil {
		return nil, err
	}
	return key, nil
}

// writeAndClose writes content to a new file, syncs and closes it, and
// removes it when any of that fails, so no half file is left.
func writeAndClose(f *os.File, content []byte) error {
	err := writeSyncClose(f, content)
	if err != nil {
		_ = os.Remove(f.Name()) // the error that matters is the write's
	}
	return err
}

// writeSyncClose writes content to an open file, syncs and closes it.
func writeSyncClose(f *os.File, content []byte) error {
	_, err := f.Write(content)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("write %s: %w", f.Name(), err)
	}
	return nil
}

// ReadKey reads this computer's key, as setup writes it, and refuses one
// other users can read: as redit refuses such a key on the server, and ssh a
// private key, since another program could have copied it.
func ReadKey(file string) ([]byte, error) {
	key, shared, err := readKey(file)
	switch {
	case err != nil:
		return nil, &KeyError{File: file, Err: err}
	case shared:
		return nil, &KeyError{File: file, Err: errKeyNotPrivate}
	}
	return key, nil
}

// maxKeyFile is more than a key file holds: 64 digits and a line end, and
// for a server's key its name too.
const maxKeyFile = 1024

// errKeyNotFile is a key path that is not a plain file, such as a folder or
// a pipe, which reading could hang on.
var errKeyNotFile = errors.New("it is not a file")

// readKey reads the key through one open file, which must be a plain file,
// at most maxKeyFile bytes of it, and says whether others may use that
// file. The stop command takes the key without that last check, since its
// stop file is what proves it is this computer's (decision 0010).
func readKey(file string) (key []byte, shared bool, err error) {
	text, shared, err := readKeyText(file)
	if err != nil {
		return nil, false, err
	}
	if key, err = proto.ParseKey(text); err != nil {
		return nil, false, err
	}
	return key, shared, nil
}

// readKeyText reads a key file's text through one open file, which must be
// a plain file, and says whether others can read it.
func readKeyText(file string) (text []byte, shared bool, err error) {
	info, err := os.Lstat(file)
	switch {
	case err != nil:
		return nil, false, err //nolint:wrapcheck // KeyError names the file.
	case !info.Mode().IsRegular():
		return nil, false, errKeyNotFile
	}
	f, err := os.Open(file) //nolint:gosec // G304: the key in redit-local's own folder.
	if err != nil {
		return nil, false, err //nolint:wrapcheck // as above.
	}
	defer f.Close() //nolint:errcheck // read only.
	text, err = io.ReadAll(io.LimitReader(f, maxKeyFile))
	if err != nil {
		return nil, false, err //nolint:wrapcheck // as above.
	}
	shared, err = sharedWithOthers(f)
	return text, shared, err
}

// serverKeysFolder is where this computer keeps each server's own key, beside
// its own key (RD-67).
func serverKeysFolder(keyFile string) string {
	return filepath.Join(filepath.Dir(keyFile), "servers")
}

// A serverKey is a server's own key and the name setup knows the server by.
type serverKey struct {
	key  []byte
	host string
}

// serverKeyFile is where a server's key is kept: a file named by its KeyID.
func serverKeyFile(folder string, key []byte) string {
	return serverKeyPath(folder, proto.KeyID(key))
}

// serverKeyPath is the file of the server key with KeyID id.
func serverKeyPath(folder, id string) string {
	return filepath.Join(folder, id+".key")
}

// errServerKeyText is a server key file that does not hold a key and the
// server's name, or a key with another KeyID than its name.
var errServerKeyText = errors.New("it does not hold a key and a server's name")

// readServerKey reads the key with KeyID id, which redit's challenge
// started with, as 16 hexadecimal digits, so it is a file name and never a
// path: its key on the first line, the server's name on the second, refusing
// one others can read, as this computer's key is.
func readServerKey(folder, id string) (serverKey, error) {
	text, shared, err := readKeyText(serverKeyPath(folder, id))
	if err != nil {
		return serverKey{}, err
	}
	first, rest, _ := strings.Cut(string(text), "\n")
	key, err := proto.ParseKey([]byte(first))
	host := strings.TrimSpace(rest)
	switch {
	case err != nil || core.CheckHost(host) != nil || proto.KeyID(key) != id:
		return serverKey{}, errServerKeyText
	case shared: // named, so setup can say which server's key it is (RD-83)
		return serverKey{host: host}, errKeyNotPrivate
	}
	return serverKey{key: key, host: host}, nil
}

// A keptKey is a server's own key that this computer keeps: its file, the
// name setup was given, the key, nil when other users can read the file, and
// when the file was made.
type keptKey struct {
	file string
	host string
	key  []byte
	made time.Time
}

// keptKeys lists the server keys kept in folder, in their files' order,
// leaving out a file that does not hold a key and a server's name, as the
// helper leaves it out; none when there is no folder.
func keptKeys(folder string) ([]keptKey, error) {
	entries, err := os.ReadDir(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list the server keys: %w", err)
	}
	var kept []keptKey
	for _, entry := range entries {
		id, ok := strings.CutSuffix(entry.Name(), ".key")
		if !ok {
			continue
		}
		sk, err := readServerKey(folder, id)
		if err != nil && !errors.Is(err, errKeyNotPrivate) {
			continue
		}
		info, err := entry.Info()
		if err != nil { // gone since the folder was listed
			continue
		}
		kept = append(kept, keptKey{
			file: serverKeyPath(folder, id), host: sk.host, key: sk.key, made: info.ModTime(),
		})
	}
	return kept, nil
}

// findServerKey finds the key this computer keeps for host, named as setup
// was given it, in any letter case, as ssh matches it; nil when it keeps
// none. A file it cannot use is left out, as the helper leaves it out, and
// one for host that others can read is named in unusable (RD-83).
func findServerKey(folder, host string) (key []byte, unusable []string, err error) {
	kept, err := keptKeys(folder)
	for _, k := range kept {
		switch {
		case !strings.EqualFold(k.host, host):
		case k.key == nil:
			unusable = append(unusable, k.file)
		case key == nil:
			key = k.key
		}
	}
	return key, unusable, err
}

// writeServerKey keeps a server's key in folder, made private, in a new
// file only the user can read (RD-67).
func writeServerKey(folder, host string, key []byte) error {
	if err := ensureServersFolder(folder); err != nil {
		return err
	}
	return writePrivateFile(
		serverKeyFile(folder, key),
		[]byte(proto.KeyText(key)+host+"\n"),
	)
}

// ensureServersFolder makes the folder of the servers' keys, private to the
// user, when it is not there, with the folder it is in.
func ensureServersFolder(folder string) error {
	if _, err := os.Stat(folder); !errors.Is(err, fs.ErrNotExist) {
		return nil // a folder that is there, or cannot be looked at, is said when it is used
	}
	if err := os.MkdirAll(filepath.Dir(folder), 0o700); err != nil {
		return fmt.Errorf("make %s: %w", filepath.Dir(folder), err)
	}
	// Another setup may make it meanwhile, which is as good.
	if err := makePrivateDir(folder); err != nil && !errors.Is(err, fs.ErrExist) {
		return err
	}
	return nil
}
