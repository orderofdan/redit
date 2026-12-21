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
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	//nolint:gosec // G204: the text goes to the script as an argument, never into it.
	cmd := exec.CommandContext(
		ctx,
		"/usr/bin/osascript",
		core.OsascriptArgs(core.NotifyTitle, text)...)
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	if err == nil {
		return nil
	}
	if said := strings.TrimSpace(string(out)); said != "" {
		err = errors.New(said) // osascript's own words say more than its exit status
	}
	return fmt.Errorf("osascript: %w", err)
}
