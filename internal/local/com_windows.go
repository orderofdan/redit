package local

import (
	"fmt"
	"runtime"
)

// withMTA runs f on one locked thread in the multithreaded apartment, which
// RoInitialize enters as CoInitializeEx(COINIT_MULTITHREADED) does, and
// leaves it after. Every call of redit-local's into COM or the shell goes
// through it: a call made on a thread that has not entered borrows the
// process's apartment, which another thread may tear down under it; the
// editor lookup crashed that way while notifications came and went (RD-21).
// A thread already in another apartment keeps it.
func withMTA(f func() error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const multithreaded, changedMode = 1, 0x80010106 // RO_INIT_MULTITHREADED, RPC_E_CHANGED_MODE
	hr, _, _ := roInitialize.Call(multithreaded)
	switch {
	case int32(hr) >= 0: //nolint:gosec // G115: an HRESULT is 32 bits, negative when it failed.
		defer roUninitialize.Call() //nolint:errcheck // returns nothing.
	case uint32(hr) != changedMode: //nolint:gosec // G115: as above.
		return fmt.Errorf("start COM: %w", hresult(hr))
	}
	return f()
}
