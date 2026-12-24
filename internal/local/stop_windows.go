package local

import (
	"errors"

	"golang.org/x/sys/windows"

	"github.com/orderofdan/redit/internal/output"
)

// stopHint is how to stop redit-local run by hand.
const stopHint = output.StopHintWindows

// terminalDevice is the console's output, which only a process with a
// console can open; one started without, as at login, has none.
const terminalDevice = "CONOUT$"

// removePassing says whether removing a file failed only because another
// process has it open for a moment, as redit-local stop or a second run
// reading the stop file does, since Go opens files without
// FILE_SHARE_DELETE (RD-86).
func removePassing(err error) bool {
	return errors.Is(err, windows.ERROR_SHARING_VIOLATION)
}
