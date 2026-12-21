//go:build !windows

package local

import "github.com/orderofdan/redit/internal/output"

// stopHint is how to stop redit-local run by hand.
const stopHint = output.StopHintOther

// terminalDevice is the controlling terminal, which a process started
// without one, as a login service or a desktop's autostart is, cannot open.
const terminalDevice = "/dev/tty"
