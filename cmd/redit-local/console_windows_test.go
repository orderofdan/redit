package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/orderofdan/redit/internal/local"
	"github.com/orderofdan/redit/internal/testutil"
)

// launchAs, set in a copy of the test binary, makes it the launcher:
// started with no console, as Explorer and the Run key are, it starts the
// program its value names, the ordinary way, and says whether that program
// got a console. The other two are the creation flags it starts it with,
// and the port the program's helper listens on.
const (
	launchAs    = "REDIT_TEST_LAUNCH"
	launchFlags = "REDIT_TEST_LAUNCH_FLAGS"
	launchPort  = "REDIT_TEST_LAUNCH_PORT"
)

// controlProgram, as launchAs, makes the launcher start the control: ping,
// a console program without redit-local's manifest, which stays running.
const controlProgram = "control"

// The launcher's answers.
const (
	hadConsole = "console"
	noConsole  = "no console"
	notRunning = "not running" // the program had ended before it was looked at
)

func TestMain(m *testing.M) {
	if exe := os.Getenv(launchAs); exe != "" {
		os.Exit(launch(exe))
	}
	status := m.Run()
	_ = os.RemoveAll(buildDir) // the programs the tests built, once each
	os.Exit(status)
}

// Started at login, from a process with no console, redit-local gets none:
// Windows reads the detached console allocation policy in its manifest,
// which holds even when the parent asks for a new console, as start in cmd
// does. The control, ping, which has no such manifest, started the same way
// but with no window, gets one, which shows the check can see a console.
// Every start is hidden or has no window, so even a failure shows nothing,
// and the helper runs with settings of its own in a temporary folder,
// notifications off (RD-4.3.1.1).
func TestNoConsoleAtLogin(t *testing.T) {
	if *update {
		t.Skip("the .syso files are being written")
	}
	if version := windows.RtlGetVersion(); version.BuildNumber < 26100 {
		t.Skipf(
			"Windows build %d is older than 24H2, which ignores the policy",
			version.BuildNumber,
		)
	}
	exe := buildProgram(t, runtime.GOARCH)
	env := helperPlaces(t)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name, program string
		flags         uint32
		want          string
	}{
		{"as at login", exe, 0, noConsole},
		{"asking for a console, as start in cmd does", exe, windows.CREATE_NEW_CONSOLE, noConsole},
		{"control: a program without the manifest", controlProgram, windows.CREATE_NO_WINDOW, hadConsole},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.CommandContext(t.Context(), self, "-test.run=^$")
			cmd.Env = append(slices.Clone(env), launchAs+"="+tt.program,
				launchFlags+"="+strconv.FormatUint(uint64(tt.flags), 10))
			cmd.SysProcAttr = &syscall.SysProcAttr{
				CreationFlags: windows.DETACHED_PROCESS,
				HideWindow:    true,
			}
			out, err := cmd.Output()
			if got := string(out); err != nil || got != tt.want {
				t.Errorf("the program had %q (%v), want %q", got, err, tt.want)
			}
		})
	}
}

// helperPlaces gives redit-local run a key and settings of its own in a
// temporary folder, on a free port, with notifications off, and gives the
// environment that points it there.
func helperPlaces(t *testing.T) []string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("APPDATA", filepath.Join(home, "Roaming"))
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "Local"))
	keyFile, err := local.KeyFile()
	if err == nil {
		_, err = local.CreateKey(keyFile)
	}
	if err != nil {
		t.Fatal(err)
	}
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr, _ := ln.Addr().(*net.TCPAddr)
	_ = ln.Close()
	settings := fmt.Sprintf("port = %d\nnotifications = \"none\"\neditor_command = [%q]\n",
		addr.Port, systemProgram(t, "notepad.exe"))
	file, err := local.SettingsFile()
	if err != nil || os.MkdirAll(filepath.Dir(file), 0o700) != nil ||
		os.WriteFile(file, []byte(settings), 0o600) != nil {
		t.Fatal("cannot write the settings")
	}
	return append(os.Environ(), launchPort+"="+strconv.Itoa(addr.Port))
}

// systemProgram is a program in Windows' system folder, wherever Windows is.
func systemProgram(t *testing.T, name string) string {
	t.Helper()
	dir, err := windows.GetSystemDirectory()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, name)
}

// launch is the launcher: it starts the program with the flags it was given,
// hidden, waits until it is ready, and says whether Windows gave it a
// console; the program is stopped before it returns, and within 30 seconds
// whatever happens.
func launch(program string) int {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	flags, _ := strconv.ParseUint(os.Getenv(launchFlags), 10, 32)
	//nolint:gosec // G204, G702: the program the test built, from the test's own variable.
	cmd := exec.CommandContext(ctx, program, "run")
	if program == controlProgram {
		dir, _ := windows.GetSystemDirectory()
		//nolint:gosec // G204: ping from Windows' system folder.
		cmd = exec.CommandContext(ctx, filepath.Join(dir, "PING.EXE"), "-n", "30", "127.0.0.1")
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: uint32(flags), HideWindow: true}
	if err := cmd.Start(); err != nil {
		return 2
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	pid := uint32(cmd.Process.Pid) //nolint:gosec // G115: a process ID.
	// Polled: the program is another process that signals nothing.
	if program == controlProgram {
		testutil.Eventually(
			10*time.Second,
			func() bool { _, console := lookAt(pid); return console },
		)
	} else if !testutil.Eventually(20*time.Second, func() bool { return listening(ctx, os.Getenv(launchPort)) }) {
		return 3
	}
	running, console := lookAt(pid)
	answer := map[bool]string{true: hadConsole, false: noConsole}[console]
	if !running {
		answer = notRunning
	}
	_, _ = os.Stdout.WriteString(answer)
	return 0
}

// listening says whether something accepts connections on the port.
func listening(ctx context.Context, port string) bool {
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", "127.0.0.1:"+port)
	if err == nil {
		_ = conn.Close()
	}
	return err == nil
}

// lookAt says whether a process is running and whether Windows gave it a
// console, as it then starts a console host, conhost.exe, as the process's
// child.
func lookAt(pid uint32) (running, console bool) {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false, false
	}
	defer windows.CloseHandle(snapshot) //nolint:errcheck // only read.
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		running = running || entry.ProcessID == pid
		console = console || entry.ParentProcessID == pid &&
			strings.EqualFold(windows.UTF16ToString(entry.ExeFile[:]), "conhost.exe")
	}
	return running, console
}
