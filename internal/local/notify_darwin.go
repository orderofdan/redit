package local

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// notifyHint is where to look when notifications cannot be shown.
const notifyHint = output.NotifyHintMac

// systemNotify shows text as a macOS notification through osascript, which
// VoiceOver announces. The modern notification API needs an app bundle,
// which redit-local is not (docs/research/login-and-notifications.md).
func systemNotify(text string, _ bool) error {
	_, err := runOsascript(core.OsascriptArgs(core.NotifyTitle, text)...)
	return err
}

// runOsascript runs /usr/bin/osascript with args and gives what it printed,
// or its own words on stderr when it fails; it is ended after 10 seconds, and
// its output let go a second after, so a child holding it cannot hang the
// caller. Its callers give it a fixed script, with their text only as the
// script's arguments.
func runOsascript(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	//nolint:gosec // G204: a fixed program; its callers' text goes in only as the script's arguments.
	cmd := exec.CommandContext(ctx, "/usr/bin/osascript", args...)
	cmd.WaitDelay = time.Second
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if said := strings.TrimSpace(stderr.String()); said != "" {
			err = errors.New(said) // osascript's own words say more than its exit status
		}
		return "", fmt.Errorf("osascript: %w", err)
	}
	return string(out), nil
}
