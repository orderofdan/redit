package local

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/orderofdan/redit/internal/proto"
)

// newSession makes a session in a temporary folder and closes it when the
// test ends, so an open folder never blocks the folder's cleanup on Windows.
func newSession(t *testing.T, paths ...string) *Session {
	t.Helper()
	s, err := NewSession(t.TempDir(), paths, sessionTime)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// lines collects what the helper says, one line at a time, from any goroutine.
type lines chan string

func (l lines) Write(p []byte) (int, error) {
	for line := range strings.Lines(string(p)) {
		l <- strings.TrimSuffix(line, "\n")
	}
	return len(p), nil
}

// next is the next line said, waiting at most ten seconds.
func (l lines) next(t *testing.T) string {
	t.Helper()
	select {
	case line := <-l:
		return line
	case <-time.After(10 * time.Second):
		t.Fatal("the helper said nothing")
		return ""
	}
}

// placesIn points every folder redit-local looks up into a temporary folder.
func placesIn(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	for name, dir := range map[string]string{
		"HOME": home, "APPDATA": filepath.Join(home, "Roaming"), "LOCALAPPDATA": filepath.Join(home, "Local"),
		"XDG_CONFIG_HOME": filepath.Join(home, ".config"), "XDG_STATE_HOME": filepath.Join(home, ".local", "state"),
	} {
		t.Setenv(name, dir)
	}
}

// writeFiles writes each file with its text, making its folders.
func writeFiles(t *testing.T, files map[string]string) {
	t.Helper()
	for file, text := range files {
		if os.MkdirAll(filepath.Dir(file), 0o700) != nil ||
			os.WriteFile(file, []byte(text), 0o600) != nil {
			t.Fatalf("cannot write %s", file)
		}
	}
}

// writeSetup writes settings for the port with an editor command, and a key,
// where redit-local looks for them; placesIn must come first.
func writeSetup(t *testing.T, port int) {
	t.Helper()
	settingsFile, err := SettingsFile()
	if err != nil {
		t.Fatal(err)
	}
	keyFile, err := KeyFile()
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, map[string]string{
		settingsFile: "port = " + strconv.Itoa(port) + "\neditor_command = ['editor']\n",
		keyFile:      strings.Repeat("ab", proto.KeySize),
	})
}

// freePort is a port on 127.0.0.1 that was free a moment ago.
func freePort(t *testing.T) int {
	t.Helper()
	ln, err := Listen(t.Context(), 0)
	if err != nil {
		t.Fatal(err)
	}
	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("listening on %v", ln.Addr())
	}
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	return addr.Port
}
