package local

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/orderofdan/redit/internal/output"
)

// guardLogin keeps tests from the user's own Run key: without
// privateRunKey, the key's root is no key at all, which every change fails
// on.
func guardLogin() {
	runKeyRoot = 0
}

// regLoadAppKey loads a registry hive from a file as a key of its own, seen
// by this process only.
var regLoadAppKey = windows.NewLazySystemDLL("advapi32.dll").NewProc("RegLoadAppKeyW")

// privateRunKey makes the Run key's root a new private hive in a temporary
// folder, so the tests never touch the user's own Run key, and returns it.
func privateRunKey(t *testing.T) registry.Key {
	t.Helper()
	name, err := windows.UTF16PtrFromString(filepath.Join(t.TempDir(), "hive"))
	if err != nil {
		t.Fatal(err)
	}
	var root registry.Key
	status, _, _ := regLoadAppKey.Call(
		uintptr(unsafe.Pointer(name)),
		uintptr(unsafe.Pointer(&root)),
		registry.ALL_ACCESS,
		0,
		0,
	)
	if status != 0 {
		t.Fatalf("load a private hive: %v", syscall.Errno(status))
	}
	runKeyRoot = root
	t.Cleanup(func() {
		runKeyRoot = 0
		_ = root.Close() // the hive goes with its folder
	})
	return root
}

// runValueIn is the Run value under root, "" when there is none.
func runValueIn(t *testing.T, root registry.Key) string {
	t.Helper()
	key, err := registry.OpenKey(root, runKeyPath, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	defer key.Close() //nolint:errcheck // read only.
	value, _, err := key.GetStringValue(runValue)
	if errors.Is(err, registry.ErrNotExist) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return value
}

// disabled writes the value Task Manager writes when the user switches
// redit-local's start off: 3, then the time, as 12 bytes.
func disabled(t *testing.T, root registry.Key) {
	t.Helper()
	switchAt(t, root, 3)
}

// switchAt writes Task Manager's value for redit-local with the first byte
// given, 3 for off and 2 for on, then the time.
func switchAt(t *testing.T, root registry.Key, first byte) {
	t.Helper()
	key, _, err := registry.CreateKey(root, approvedKeyPath, registry.SET_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer key.Close() //nolint:errcheck // written and checked below.
	if err := key.SetBinaryValue(
		runValue,
		[]byte{first, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	); err != nil {
		t.Fatal(err)
	}
}

// approved says whether Task Manager's value for redit-local is there.
func approved(t *testing.T, root registry.Key) bool {
	t.Helper()
	key, err := registry.OpenKey(root, approvedKeyPath, registry.QUERY_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer key.Close() //nolint:errcheck // read only.
	_, _, err = key.GetBinaryValue(runValue)
	return !errors.Is(err, registry.ErrNotExist)
}

// redit-local login on writes the Run value with this program and run, as
// a hidden or window start, again over an earlier one, and switched on again
// after Task Manager switched it off; login off removes it, and Task
// Manager's value, saying when there was none.
func TestLogin(t *testing.T) {
	placesIn(t)
	root := privateRunKey(t)
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	want := `"` + program + `" run`
	loginSays(t, "off", exitOK, output.LoginOff(false))
	loginSays(t, "on", exitOK, output.LoginOn(false, settingsFileIn(t), output.LoginWindowWindows))
	if got := runValueIn(t, root); got != want {
		t.Errorf("the Run value is %q, want %q", got, want)
	}
	disabled(t, root)
	writeFiles(t, map[string]string{settingsFileIn(t): "login = 'window'\n"})
	loginSays(t, "on", exitOK, output.LoginOn(true, settingsFileIn(t), output.LoginWindowWindows))
	if approved(t, root) {
		t.Error("login on left Task Manager's value, which keeps the start switched off")
	}
	if got := runValueIn(t, root); got != want {
		t.Errorf("the Run value is %q, want %q", got, want)
	}
	disabled(t, root)
	loginSays(t, "off", exitOK, output.LoginOff(true))
	if approved(t, root) {
		t.Error("login off left Task Manager's value")
	}
	if got := runValueIn(t, root); got != "" {
		t.Errorf("the Run value %q stayed", got)
	}
	loginSays(t, "off", exitOK, output.LoginOff(false))
}

// login on refuses settings run would refuse, and a program whose command
// is longer than Windows runs at login, and writes nothing then.
func TestLoginRefuses(t *testing.T) {
	placesIn(t)
	root := privateRunKey(t)
	file := settingsFileIn(t)
	for text, want := range map[string]string{
		"login = 'minimized'\n": output.SettingsBadWord(file, "login", "minimized"),
		"editor = 'vi'\n":       output.SettingsUnknownRule(file, "vi", RuleNames()),
		"editor_command = []\n": output.SettingsEmptyCommand(file),
	} {
		writeFiles(t, map[string]string{file: text})
		loginSays(t, "on", exitFailed, want)
	}
	// A program whose command, with its quotes and " run", is just at the
	// limit, and one a character longer.
	end := `\redit-local.exe`
	fits := `C:\` + strings.Repeat("f", runLimit-len(loginCommand(`C:\`+end))) + end
	long := `C:\f` + fits[len(`C:`):]
	if got, want := startAtLogin(long, false), output.LoginTooLong(long, runLimit); got != want {
		t.Errorf("a long path gave %q, want %q", got, want)
	}
	if got := runValueIn(t, root); got != "" {
		t.Errorf("the Run value %q was written", got)
	}
	if got := startAtLogin(fits, false); got != "" || len(loginCommand(fits)) != runLimit {
		t.Errorf("%d characters gave %q", len(loginCommand(fits)), got)
	}
}

// A Run key that cannot be changed is said, for login on and off.
func TestLoginNotChanged(t *testing.T) {
	invalid := windows.ERROR_INVALID_HANDLE
	want := output.LoginNotChanged(invalid, true, output.LoginHintWindows)
	if got := startAtLogin(`C:\redit-local.exe`, false); got != want {
		t.Errorf("login on said %q, want %q", got, want)
	}
	if wasOn, got := stopAtLogin(); wasOn ||
		got != output.LoginNotChanged(invalid, false, output.LoginHintWindows) {
		t.Errorf("login off said %v, %q", wasOn, got)
	}
}

// login refuses Windows before 11 24H2, which lacks AllocConsoleWithOptions
// and would start redit-local at login in an ordinary window.
func TestLoginNeeds(t *testing.T) {
	t.Parallel()
	if got := loginNeeds(kernel32.NewProc("NoSuchFunction")); got != output.LoginOldWindows() {
		t.Errorf("without the function: %q", got)
	}
	if got := loginNeeds(allocConsoleWithOptions); got != "" {
		t.Errorf("on this Windows: %q", got)
	}
}

// The options passed to AllocConsoleWithOptions have the C layout: two
// 32-bit fields and a 16-bit one, padded to 12 bytes.
func TestAllocConsoleOptions(t *testing.T) {
	t.Parallel()
	var options allocConsoleOptions
	if size := unsafe.Sizeof(options); size != 12 {
		t.Errorf("ALLOC_CONSOLE_OPTIONS is %d bytes here, want 12", size)
	}
	if offset := unsafe.Offsetof(options.showWindow); offset != 8 {
		t.Errorf("showWindow is at %d, want 8", offset)
	}
}

// The window's handler stops redit-local run for Ctrl+C, Ctrl+Break, closing
// the window, logging off and shutting down, and leaves other events to the
// next handler.
func TestWindowCtrl(t *testing.T) {
	t.Parallel()
	for _, kind := range []uint32{
		windows.CTRL_C_EVENT,
		windows.CTRL_BREAK_EVENT,
		windows.CTRL_CLOSE_EVENT,
		windows.CTRL_LOGOFF_EVENT,
		windows.CTRL_SHUTDOWN_EVENT,
	} {
		stopped := false
		if handled := windowCtrl(func() { stopped = true }, 0)(kind); handled != 1 || !stopped {
			t.Errorf("event %d: handled %d, stopped %v", kind, handled, stopped)
		}
	}
	if windowCtrl(func() { t.Error("stopped for event 9") }, 0)(9) != 0 {
		t.Error("event 9 was taken")
	}
}

// What starts redit-local run at login is off, this program's, another
// program's, or switched off in Task Manager, and switched on again there.
func TestLoginNowWindows(t *testing.T) {
	root := privateRunKey(t)
	program := `C:\Tools\redit-local.exe`
	check := func(want loginState) {
		t.Helper()
		if got, err := loginNow(program, false); err != nil || got != want {
			t.Errorf("state %d, %v; want %d", got, err, want)
		}
	}
	check(loginOff)
	if problem := startAtLogin(program, false); problem != "" {
		t.Fatal(problem)
	}
	check(loginCurrent)
	disabled(t, root)
	check(loginSwitchedOff)
	switchAt(t, root, 2)
	check(loginCurrent)
	// Windows paths ignore letter case, so another case of the same path is
	// the same program.
	if got, err := loginNow(strings.ToLower(program), false); err != nil || got != loginCurrent {
		t.Errorf("the path in another case: state %d, %v", got, err)
	}
	if problem := startAtLogin(`D:\Old\redit-local.exe`, false); problem != "" {
		t.Fatal(problem)
	}
	check(loginStale)
}
