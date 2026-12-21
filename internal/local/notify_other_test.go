//go:build !windows && !darwin

package local

import (
	"bufio"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/godbus/dbus/v5"
)

// fakeNotifications answers as a desktop's notification service does,
// keeping what it was sent.
type fakeNotifications struct {
	sent   chan []any
	markup atomic.Bool // the service reads markup in the body
}

func (f *fakeNotifications) GetCapabilities() ([]string, *dbus.Error) {
	if f.markup.Load() {
		return []string{"body", "body-markup"}, nil
	}
	return []string{"body"}, nil
}

//nolint:revive // argument-limit: the method the specification names, as D-Bus calls it.
func (f *fakeNotifications) Notify(
	app string,
	replaces uint32,
	icon, summary, body string,
	actions []string,
	hints map[string]dbus.Variant,
	timeout int32,
) (uint32, *dbus.Error) {
	f.sent <- []any{app, replaces, icon, summary, body, actions, hints["urgency"].Value(), timeout}
	return 1, nil
}

// A notification reaches the desktop's notification service on the session
// bus with redit-local's name, the line, and the urgency for a problem or
// another line; a service that reads markup gets the line escaped. The bus
// is a private dbus-daemon in a temporary folder.
func TestNotifyOnBus(t *testing.T) {
	address := privateBus(t)
	service := connectBus(t, address)
	fake := &fakeNotifications{sent: make(chan []any, 1)}
	if err := service.Export(
		fake,
		"/org/freedesktop/Notifications",
		"org.freedesktop.Notifications",
	); err != nil {
		t.Fatal(err)
	}
	if reply, err := service.RequestName("org.freedesktop.Notifications", 0); err != nil ||
		reply != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("take the service's name: %v, %v", reply, err)
	}
	// The real path, as redit-local run takes it, on the private bus.
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", address)
	if err := systemNotify("Problem: a.conf is gone.", true); err != nil {
		t.Fatal(err)
	}
	if got := <-fake.sent; got[4] != "Problem: a.conf is gone." || got[6] != byte(2) {
		t.Errorf("sent %v", got)
	}
	client := connectBus(t, address)
	for _, tt := range []struct {
		text, body      string
		problem, markup bool
		urgency         byte
	}{
		{"Problem: <a&b>.conf is gone.", "Problem: <a&b>.conf is gone.", true, false, 2},
		{"Saved a.conf.", "Saved a.conf.", false, false, 1},
		{"Saved <a&b>.conf.", "Saved &lt;a&amp;b&gt;.conf.", false, true, 1},
	} {
		fake.markup.Store(tt.markup)
		if err := notifyOn(client, tt.text, tt.problem); err != nil {
			t.Fatal(err)
		}
		got := <-fake.sent
		if got[0] != "redit-local" || got[3] != "redit-local" || got[4] != tt.body ||
			got[6] != tt.urgency ||
			got[7] != int32(-1) {
			t.Errorf("sent %v", got)
		}
	}
}

// privateBus starts a dbus-daemon of the test's own, stopped after the test,
// and gives its address.
func privateBus(t *testing.T) string {
	t.Helper()
	daemon, err := exec.LookPath("dbus-daemon")
	if err != nil {
		t.Skip("dbus-daemon is not installed")
	}
	//nolint:gosec // G204: dbus-daemon from PATH, with the test's own arguments.
	cmd := exec.CommandContext(t.Context(), daemon, "--session", "--nofork", "--print-address=1",
		"--address=unix:path="+filepath.Join(t.TempDir(), "bus"))
	stdout, err := cmd.StdoutPipe()
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		t.Fatalf("start dbus-daemon: %v", err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	address, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(address)
}

// connectBus is a connection to the bus at address, closed after the test.
func connectBus(t *testing.T, address string) *dbus.Conn {
	t.Helper()
	conn, err := dbus.Connect(address)
	if err != nil {
		t.Fatalf("connect to %s: %v", address, err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}
