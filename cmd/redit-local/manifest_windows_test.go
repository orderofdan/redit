package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/testutil"
)

// redit-local.exe, built as dist builds it for amd64 and arm64, carries
// manifest.xml as its manifest, read back as Windows reads it; and started
// by a shell in a console, as from cmd, PowerShell or Windows Terminal, it
// uses that console and prints there: the detached policy only keeps Windows
// from making a console when there is none (RD-4.3.1.1). The console is a
// pseudo console, which has no window.
func TestBuiltProgramHasManifest(t *testing.T) {
	if *update {
		t.Skip("the .syso files are being written")
	}
	t.Parallel()
	want, err := os.ReadFile("manifest.xml")
	if err != nil {
		t.Fatal(err)
	}
	for _, arch := range []string{"amd64", "arm64"} {
		if got := programManifest(t, buildProgram(t, arch)); !bytes.Equal(got, want) {
			t.Errorf("%s: the program's manifest is %q", arch, got)
		}
	}
	home := t.TempDir()
	env := withVariables(os.Environ(), "APPDATA="+home, "LOCALAPPDATA="+home)
	line := output.LogEmpty(filepath.Join(home, "redit", "redit-local.log"))
	command := `"` + systemProgram(
		t,
		"cmd.exe",
	) + `" /d /s /c ""` + buildProgram(
		t,
		"amd64",
	) + `" log"`
	if said, status := inConsole(
		t,
		command,
		env,
		line,
	); status != 0 ||
		!strings.Contains(said, line) {
		t.Errorf(
			"in a console, redit-local log ended with %d and said %q; want %q",
			status,
			said,
			line,
		)
	}
}

// buildDir holds the programs the tests build, made at the first build and
// removed by TestMain after the tests.
var buildDir string

// builds builds redit-local.exe once for each architecture.
var builds = map[string]func() (string, error){
	"amd64": sync.OnceValues(func() (string, error) { return build("amd64") }),
	"arm64": sync.OnceValues(func() (string, error) { return build("arm64") }),
}

// buildMu guards the making of buildDir, which both builds share.
var buildMu sync.Mutex

// buildProgram is redit-local.exe built from this package for the
// architecture, as dist builds it, once for all the tests.
func buildProgram(t *testing.T, arch string) string {
	t.Helper()
	exe, err := builds[arch]()
	if err != nil {
		t.Fatal(err)
	}
	return exe
}

// build builds redit-local.exe for the architecture with dist's flags.
func build(arch string) (string, error) {
	buildMu.Lock()
	if buildDir == "" {
		dir, err := os.MkdirTemp("", "redit-local-build-")
		if err != nil {
			buildMu.Unlock()
			return "", fmt.Errorf("make a folder for the build: %w", err)
		}
		buildDir = dir
	}
	exe := filepath.Join(buildDir, arch, "redit-local.exe")
	buildMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	//nolint:gosec // G204: the go command, building this package.
	cmd := exec.CommandContext(ctx, "go", "build", "-trimpath", "-ldflags=-s -w", "-o", exe, ".")
	cmd.Env = append(os.Environ(), "GOFLAGS=", "CGO_ENABLED=0", "GOOS=windows", "GOARCH="+arch)
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("build for %s: %w\n%s", arch, err, out)
	}
	return exe, nil
}

// programManifest is resource 1 of type RT_MANIFEST in a program, as Windows
// finds it; the program may be for another architecture.
func programManifest(t *testing.T, exe string) []byte {
	t.Helper()
	module, err := windows.LoadLibraryEx(
		exe,
		0,
		windows.LOAD_LIBRARY_AS_DATAFILE|windows.LOAD_LIBRARY_AS_IMAGE_RESOURCE,
	)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.FreeLibrary(module) //nolint:errcheck // only read.
	info, err := windows.FindResource(module, windows.ResourceID(1), windows.RT_MANIFEST)
	if err != nil {
		t.Fatalf("%s has no manifest: %v", exe, err)
	}
	data, err := windows.LoadResourceData(module, info)
	if err != nil {
		t.Fatal(err)
	}
	return bytes.Clone(data)
}

// inConsole runs a command line in a pseudo console of its own, which has no
// window, and gives its exit status and what it wrote to the console, with
// the console's own control sequences. The console sends what was written a
// moment after the program ends, so it waits until want has come, or ten
// seconds, before closing the console.
func inConsole(t *testing.T, commandLine string, env []string, want string) (string, uint32) {
	t.Helper()
	var inRead, inWrite, outRead, outWrite windows.Handle
	if windows.CreatePipe(&inRead, &inWrite, nil, 0) != nil ||
		windows.CreatePipe(&outRead, &outWrite, nil, 0) != nil {
		t.Fatal("cannot make the console's pipes")
	}
	defer windows.CloseHandle(inWrite) //nolint:errcheck // the console's input, never written.
	var console windows.Handle
	err := windows.CreatePseudoConsole(windows.Coord{X: 2000, Y: 50}, inRead, outWrite, 0, &console)
	_ = windows.CloseHandle(inRead) // the console holds its own copies
	_ = windows.CloseHandle(outWrite)
	if err != nil {
		t.Fatal(err)
	}
	var said testutil.Buffer
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(&said, os.NewFile(uintptr(outRead), "console"))
		close(done)
	}()
	closeConsole := func() {
		windows.ClosePseudoConsole(console) // ends the output, so the copy returns
		<-done
	}
	process := startInConsole(t, console, commandLine, env)
	defer windows.CloseHandle(process) //nolint:errcheck // a handle of the test's own.
	if event, err := windows.WaitForSingleObject(
		process,
		60_000,
	); err != nil ||
		event != windows.WAIT_OBJECT_0 {
		_ = windows.TerminateProcess(process, 1)
		closeConsole()
		t.Fatalf("the program did not end: %v", err)
	}
	var status uint32
	_ = windows.GetExitCodeProcess(process, &status)
	// Polled: the console is another process that signals nothing.
	testutil.Eventually(
		10*time.Second,
		func() bool { return strings.Contains(said.String(), want) },
	)
	closeConsole()
	return said.String(), status
}

// startInConsole starts a command line attached to the pseudo console, with
// the environment, and gives its process.
func startInConsole(
	t *testing.T,
	console windows.Handle,
	commandLine string,
	env []string,
) windows.Handle {
	t.Helper()
	attributes, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		t.Fatal(err)
	}
	defer attributes.Delete()
	// The handle itself is the attribute's value.
	value := *(*unsafe.Pointer)(unsafe.Pointer(&console)) //nolint:gosec // G103: as the API takes it.
	err = attributes.Update(
		windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE,
		value,
		unsafe.Sizeof(console),
	)
	if err != nil {
		t.Fatal(err)
	}
	info := windows.StartupInfoEx{ProcThreadAttributeList: attributes.List()}
	info.Cb = uint32(unsafe.Sizeof(info))
	// No standard handles of the test's own, which go test redirects, so the
	// program writes to the pseudo console.
	info.Flags = windows.STARTF_USESTDHANDLES
	block := utf16.Encode(
		[]rune(strings.Join(env, "\x00") + "\x00\x00"),
	) // NUL after each, then one more
	line, err := windows.UTF16PtrFromString(commandLine)
	if err != nil {
		t.Fatal(err)
	}
	var process windows.ProcessInformation
	err = windows.CreateProcess(nil, line, nil, nil, false,
		windows.EXTENDED_STARTUPINFO_PRESENT|windows.CREATE_UNICODE_ENVIRONMENT, &block[0], nil,
		&info.StartupInfo, &process)
	if err != nil {
		t.Fatal(err)
	}
	_ = windows.CloseHandle(process.Thread)
	return process.Process
}

// withVariables is env with each of set in place of the variable of its
// name, which Windows names in any case. An environment block passed to
// CreateProcess keeps duplicates, and Windows reads the first, so a
// variable is replaced rather than added again.
func withVariables(env []string, set ...string) []string {
	out := slices.Clone(env)
	for _, variable := range set {
		name, _, _ := strings.Cut(variable, "=")
		out = slices.DeleteFunc(out, func(kept string) bool {
			keptName, _, _ := strings.Cut(kept, "=")
			return strings.EqualFold(keptName, name)
		})
		out = append(out, variable)
	}
	return out
}
