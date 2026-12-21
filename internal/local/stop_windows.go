package local

import "github.com/orderofdan/redit/internal/output"

// stopHint is how to stop redit-local run by hand.
const stopHint = output.StopHintWindows

// terminalDevice is the console's output, which only a process with a
// console can open; one started without, as at login, has none.
const terminalDevice = "CONOUT$"
