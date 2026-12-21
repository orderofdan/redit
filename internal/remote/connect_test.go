package remote

import (
	"errors"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

func TestReadKey(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write := func(name, content string) string {
		file := filepath.Join(dir, name)
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return file
	}
	if key, err := readKey(
		write("good.key", strings.Repeat("ab", proto.KeySize)+"\n"),
		os.Getuid(),
	); err != nil ||
		len(key) != proto.KeySize ||
		key[0] != 0xab {
		t.Errorf("a good key: %x, %v", key, err)
	}
	for name, file := range map[string]string{
		"missing":      filepath.Join(dir, "missing.key"),
		"not hex":      write("bad.key", strings.Repeat("zz", proto.KeySize)),
		"wrong length": write("short.key", "abcd"),
	} {
		var keyErr *KeyError
		if _, err := readKey(file, os.Getuid()); !errors.As(err, &keyErr) || keyErr.File != file {
			t.Errorf("%s: error %v, want a KeyError naming the file", name, err)
		}
	}
}

// Sockets pair with keys by name; files that are not sockets of a computer
// setup could name are left out.
func TestSockets(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for _, name := range []string{
		"redit-pc.sock", "redit-Bad.sock", "other.sock", "redit-laptop.sock",
		"redit-pc.0123456789abcdef.sock", "redit-pc.x.sock",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	keys := t.TempDir()
	places := Places{SocketDirs: []string{filepath.Join(dir, "missing"), dir}, Keys: keys, Owner: 7}
	got := sockets(places)
	want := []socket{
		{
			path:  filepath.Join(dir, "redit-laptop.sock"),
			name:  "laptop",
			key:   filepath.Join(keys, "laptop.key"),
			owner: 7,
		},
		{
			path:          filepath.Join(dir, "redit-pc.0123456789abcdef.sock"),
			name:          "pc",
			key:           filepath.Join(keys, "pc.key"),
			owner:         7,
			oneConnection: true,
		},
		{
			path:  filepath.Join(dir, "redit-pc.sock"),
			name:  "pc",
			key:   filepath.Join(keys, "pc.key"),
			owner: 7,
		},
	}
	if !slices.Equal(got, want) {
		t.Errorf("sockets %+v, want %+v", got, want)
	}
}

func TestConnectProblem(t *testing.T) {
	t.Parallel()
	const file = "/home/u/.redit/keys/pc.key"
	bad := errors.New("it does not hold 64 hexadecimal digits")
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"key missing", &KeyError{File: file, Err: fs.ErrNotExist}, output.KeyMissing(file)},
		{
			"key not private",
			&KeyError{File: file, Err: errKeyNotPrivate},
			output.KeyNotPrivate(file),
		},
		{"key unusable", &KeyError{File: file, Err: bad}, output.KeyUnusable(file, bad)},
		{"wrong key", proto.ErrWrongKey, output.Problem("", proto.ErrWrongKey)},
	}
	for _, tt := range tests {
		if got := ConnectProblem(tt.err); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

// timeout is a network error that timed out, as a deadline gives.
type timeout struct{}

func (timeout) Error() string   { return "i/o timeout" }
func (timeout) Timeout() bool   { return true }
func (timeout) Temporary() bool { return true }

var _ net.Error = timeout{}

func TestSessionProblem(t *testing.T) {
	t.Parallel()
	names := []string{"hosts", "motd"}
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"timed out", &net.OpError{Op: "read", Err: timeout{}}, output.HelperStopped(names)},
		{"closed", proto.ErrClosed, output.ConnectionClosed(names)},
		{
			"reset",
			&net.OpError{Op: "read", Err: syscall.ECONNRESET},
			output.ConnectionClosed(names),
		},
		{
			"other",
			proto.ErrWrongKey,
			output.Problem("hosts and motd", proto.ErrWrongKey, output.CopiesStay),
		},
	}
	for _, tt := range tests {
		if got := SessionProblem(names, tt.err); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}
