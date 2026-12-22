package local

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/orderofdan/redit/internal/output"
)

// The value in the user's Run key that starts redit-local run at login
// (docs/research/login-and-notifications.md, decision 0011). Windows runs
// commands of at most runLimit characters there, as documented. When the
// user switches the start off in Task Manager, Windows keeps a value of the
// same name under approvedKeyPath, which login on and off delete, so a
// later login on starts it again.
const (
	runKeyPath      = `Software\Microsoft\Windows\CurrentVersion\Run`
	approvedKeyPath = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`
	runValue        = "redit-local"
	runLimit        = 260
)

// runKeyRoot holds the Run key: the current user's hive; tests replace it
// with a private hive of their own.
var runKeyRoot = registry.CURRENT_USER

// loginHere says why redit-local login does not work on this Windows, or ""
// when it does.
func loginHere() string {
	return loginNeeds(allocConsoleWithOptions)
}

// loginNeeds says that login needs Windows 11 24H2 or later when proc, from
// that version, is missing: before it, Windows ignores the manifest and
// starts redit-local at login in an ordinary console window that takes the
// focus, whatever the login setting says.
func loginNeeds(proc *windows.LazyProc) string {
	if proc.Find() != nil {
		return output.LoginOldWindows()
	}
	return ""
}

// loginCommand is the command in the Run value: program, quoted, then run.
func loginCommand(program string) string {
	return `"` + program + `" run`
}

// loginSwitchedOffLine says the start at login is switched off in Task Manager's Startup apps,
// which login on switches on again.
func loginSwitchedOffLine() string {
	return output.DoctorLoginSwitchedOff(output.LoginSwitchWindows)
}

// loginWindowWay is how redit-local run shows itself with login = "window":
// it opens its own window when it starts (openWindow), so the Run value is
// the same either way.
const loginWindowWay = output.LoginWindowWindows

// startAtLogin writes the Run value that starts program's redit-local run
// at login, replacing any earlier one; it returns the problem line when it
// cannot. The login setting is read by redit-local run itself.
func startAtLogin(program string, _ bool) string {
	command := loginCommand(program)
	if len(utf16.Encode([]rune(command))) > runLimit {
		return output.LoginTooLong(program, runLimit)
	}
	key, _, err := registry.CreateKey(runKeyRoot, runKeyPath, registry.SET_VALUE)
	if err == nil {
		err = errors.Join(key.SetStringValue(runValue, command), key.Close())
	}
	if err == nil {
		_, err = deleteRunValue(approvedKeyPath)
	}
	if err != nil {
		return output.LoginNotChanged(err, true, output.LoginHintWindows)
	}
	return ""
}

// loginNow says what starts redit-local run at login: the Run value, which
// must be program's command, and Task Manager's value of the same name, odd
// in its first byte when switched off (docs/research/login-and-notifications.md).
func loginNow(program string, _ bool) (loginState, error) {
	command, err := runValueAt(runKeyPath)
	switch {
	case errors.Is(err, registry.ErrNotExist):
		return loginOff, nil
	case err != nil:
		return loginOff, err
	case !strings.EqualFold(command, loginCommand(program)): // Windows paths ignore letter case
		return loginStale, nil
	}
	key, err := registry.OpenKey(runKeyRoot, approvedKeyPath, registry.QUERY_VALUE)
	switch {
	case errors.Is(err, registry.ErrNotExist):
		return loginCurrent, nil // no switch kept: Task Manager never touched it
	case err != nil:
		return loginOff, fmt.Errorf("read Task Manager's startup switch: %w", err)
	}
	defer key.Close() //nolint:errcheck // read only.
	if state, _, err := key.GetBinaryValue(
		runValue,
	); err == nil && len(state) > 0 &&
		state[0]&1 == 1 {
		return loginSwitchedOff, nil
	}
	return loginCurrent, nil
}

// runValueAt reads redit-local's text value under the key at path.
func runValueAt(path string) (string, error) {
	key, err := registry.OpenKey(runKeyRoot, path, registry.QUERY_VALUE)
	if err != nil {
		return "", err //nolint:wrapcheck // loginNow's caller says it as it is.
	}
	defer key.Close() //nolint:errcheck // read only.
	value, _, err := key.GetStringValue(runValue)
	return value, err //nolint:wrapcheck // as above.
}

// stopAtLogin deletes the Run value, and any Task Manager left, and says
// whether there was one; it returns the problem line when it cannot.
func stopAtLogin() (wasOn bool, problem string) {
	wasOn, err := deleteRunValue(runKeyPath)
	if err == nil {
		_, err = deleteRunValue(approvedKeyPath)
	}
	if err != nil {
		return false, output.LoginNotChanged(err, false, output.LoginHintWindows)
	}
	return wasOn, ""
}

// deleteRunValue deletes redit-local's value under the key at path, and
// says whether there was one.
func deleteRunValue(path string) (bool, error) {
	key, err := registry.OpenKey(runKeyRoot, path, registry.SET_VALUE)
	if err == nil {
		err = errors.Join(key.DeleteValue(runValue), key.Close())
	}
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// The console calls for the window of login = "window", in kernel32.dll on
// Windows 11 24H2 and later.
var (
	kernel32                = windows.NewLazySystemDLL("kernel32.dll")
	allocConsoleWithOptions = kernel32.NewProc("AllocConsoleWithOptions")
	setConsoleTitle         = kernel32.NewProc("SetConsoleTitleW")
	setConsoleCtrlHandler   = kernel32.NewProc("SetConsoleCtrlHandler")
	freeConsole             = kernel32.NewProc("FreeConsole")
)

// allocConsoleOptions is ALLOC_CONSOLE_OPTIONS.
type allocConsoleOptions struct {
	mode          uint32 // ALLOC_CONSOLE_MODE
	useShowWindow int32  // BOOL
	showWindow    uint16 // the nCmdShow the window is shown with
}

// The mode ALLOC_CONSOLE_MODE_NEW_WINDOW asks for a console with a window,
// even for a process started without one; the result
// ALLOC_CONSOLE_RESULT_NEW_CONSOLE says it made one, which it does not when
// the process has a console already.
const (
	allocConsoleNewWindow = 1
	allocConsoleNew       = 1
)

// windowTitle names the window, which is what a screen reader says for it
// in Alt+Tab.
const windowTitle = "redit-local"

// openWindow opens a console window of redit-local's own, minimized and
// without taking the focus from what the user is doing, and returns its
// output; Ctrl+C there, or closing it, calls stop. Opened as Windows opens a
// console for a program started from Explorer, it would show the program's
// path as its title.
func openWindow(stop func()) (io.Writer, error) {
	if err := allocConsoleWithOptions.Find(); err != nil {
		return nil, fmt.Errorf("this Windows has no AllocConsoleWithOptions: %w", err)
	}
	options := allocConsoleOptions{
		mode:          allocConsoleNewWindow,
		useShowWindow: 1,
		showWindow:    windows.SW_SHOWMINNOACTIVE,
	}
	var result uint32
	hr, _, _ := allocConsoleWithOptions.Call(
		uintptr(unsafe.Pointer(&options)),
		uintptr(unsafe.Pointer(&result)),
	)
	switch {
	case int32(hr) < 0:
		return nil, fmt.Errorf("open a console: %w", hresult(hr))
	case result != allocConsoleNew:
		return nil, nil //nolint:nilnil // it has a console after all, its own
	}
	window, err := ownWindow(stop)
	if err != nil {
		// A window left without its handler would end the program at Ctrl+C.
		_, _, _ = freeConsole.Call() // the problem says the window failed
		return nil, err
	}
	return window, nil
}

// ownWindow makes the new console redit-local's: its handler, its title and
// its output.
func ownWindow(stop func()) (io.Writer, error) {
	// Go's own handler, set as the program started with no console, never
	// hears this one's Ctrl+C, and Windows then ends the program at once
	// (checked on Windows 11 build 26200), so the window has one of its own.
	added, _, err := setConsoleCtrlHandler.Call(windows.NewCallback(windowCtrl(stop, closeWait)), 1)
	if added == 0 {
		return nil, fmt.Errorf("hear Ctrl+C in the console: %w", err)
	}
	title, err := windows.UTF16PtrFromString(windowTitle)
	if err == nil {
		_, _, _ = setConsoleTitle.Call(uintptr(unsafe.Pointer(title))) // the path stays its title
	}
	window, err := os.OpenFile(terminalDevice, os.O_WRONLY, 0)
	if err != nil {
		return nil, fmt.Errorf("write to the console: %w", err)
	}
	return window, nil
}

// closeWait is how long the handler holds Windows back when the window is
// closed or the user logs off, so redit-local run can end as Ctrl+C ends it.
// The program ends first, through os.Exit, or Windows ends it after about
// five seconds; a notification still waiting then, which run waits up to
// notifyWait for, may be lost.
const closeWait = 10 * time.Second

// windowCtrl is the window's handler for Ctrl+C, Ctrl+Break, closing it, and
// logging off or shutting down: each calls stop. Windows ends the program as
// soon as the handler returns from the last three, so it waits for run to
// end; Go's own handler blocks for ever instead.
func windowCtrl(stop func(), wait time.Duration) func(kind uint32) uintptr {
	return func(kind uint32) uintptr {
		switch kind {
		case windows.CTRL_C_EVENT, windows.CTRL_BREAK_EVENT:
			stop()
		case windows.CTRL_CLOSE_EVENT, windows.CTRL_LOGOFF_EVENT, windows.CTRL_SHUTDOWN_EVENT:
			stop()
			time.Sleep(wait)
		default:
			return 0
		}
		return 1
	}
}
