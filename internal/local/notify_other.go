//go:build !windows && !darwin

package local

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// notifyHint is where to look when notifications cannot be shown.
const notifyHint = output.NotifyHintLinux

// systemNotify shows text through the desktop's notification service on the
// session bus, which Orca announces, as the Desktop Notifications
// Specification describes; a problem is critical, which the service should
// not take away by itself. It never starts a bus of its own, which would
// outlive redit-local.
func systemNotify(text string, problem bool) error {
	conn, err := dbus.SessionBusPrivateNoAutoStartup()
	if err != nil {
		return fmt.Errorf("reach the desktop's notifications: %w", err)
	}
	defer conn.Close() //nolint:errcheck // nothing was written that closing could lose.
	if err := conn.Auth(nil); err != nil {
		return fmt.Errorf("reach the desktop's notifications: %w", err)
	}
	if err := conn.Hello(); err != nil {
		return fmt.Errorf("reach the desktop's notifications: %w", err)
	}
	return notifyOn(conn, text, problem)
}

// notifyOn sends the notification on a bus, within ten seconds. A service
// that reads markup in the body gets the text escaped, so a file name such
// as a<b>.conf is shown as it is.
func notifyOn(conn *dbus.Conn, text string, problem bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	service := conn.Object("org.freedesktop.Notifications", "/org/freedesktop/Notifications")
	var capabilities []string
	err := service.CallWithContext(ctx, "org.freedesktop.Notifications.GetCapabilities", 0).
		Store(&capabilities)
	if err != nil {
		return fmt.Errorf("ask the desktop's notifications: %w", err)
	}
	if slices.Contains(capabilities, "body-markup") {
		text = core.EscapeMarkup(text)
	}
	urgency := byte(1) // normal
	if problem {
		urgency = 2 // critical
	}
	call := service.CallWithContext(ctx, "org.freedesktop.Notifications.Notify", 0,
		core.NotifyTitle, uint32(0), "", core.NotifyTitle, text, []string{},
		map[string]dbus.Variant{"urgency": dbus.MakeVariant(urgency)}, int32(-1))
	if call.Err != nil {
		return fmt.Errorf("show a notification: %w", call.Err)
	}
	return nil
}
