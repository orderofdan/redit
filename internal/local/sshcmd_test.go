package local

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/orderofdan/redit/internal/testutil"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// fakeSSHDir names the folder the test binary, started as a fake ssh, reads
// its answers from and writes what it was given to: version, what -V says;
// G and G-tagged, what -G says without and with -P, and G-failed, which
// makes -G fail saying it; status, its exit status when it connects; G-args,
// the arguments of each -G, a line each, and args, the arguments it connected
// with, one a line. Connecting, it copies its input to its output.
const fakeSSHDir = "REDIT_FAKE_SSH"

// actAsSSH acts as ssh for the arguments, as fakeSSHDir says.
func actAsSSH(dir string, args []string) int {
	read := func(name string) string {
		//nolint:gosec // G304: the test's own folder.
		text, _ := os.ReadFile(filepath.Join(dir, name))
		return string(text)
	}
	switch {
	case slices.Contains(args, "-V"):
		_, _ = os.Stderr.WriteString(read("version"))
		return 0
	case slices.Contains(args, "-G"):
		appendLine(filepath.Join(dir, "G-args"), strings.Join(args, " "))
		if failed := read("G-failed"); failed != "" {
			_, _ = os.Stderr.WriteString(failed)
			return 255
		}
		if slices.Contains(args, "-P") {
			_, _ = os.Stdout.WriteString(read("G-tagged"))
		} else {
			_, _ = os.Stdout.WriteString(read("G"))
		}
		return 0
	}
	//nolint:gosec // G703: the test's own folder, from the test that started this.
	_ = os.WriteFile(filepath.Join(dir, "args"), []byte(strings.Join(args, "\n")), 0o600)
	appendLine(filepath.Join(dir, "pid"), strconv.Itoa(os.Getpid()))
	_, _ = io.Copy(os.Stdout, os.Stdin)
	status, _ := strconv.Atoi(strings.TrimSpace(read("status")))
	return status
}

// appendLine adds a line to the file, for the fake ssh.
func appendLine(file, line string) {
	//nolint:gosec // G302, G304: the test's own file.
	f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err == nil {
		_, _ = f.WriteString(line + "\n")
		_ = f.Close()
	}
}

// fakeSSHRun is redit-local ssh for the computer pc with the test binary as
// ssh, which answers as fakeSSHDir says, -V included.
func fakeSSHRun(args core.SSHArgs, in io.Reader, out, errs io.Writer) SSHRun {
	r := SSHRun{Args: args, Name: "pc", Program: os.Args[0], In: in, Out: out, Errors: errs}
	r.Versions = func(ctx context.Context) ([]string, error) {
		version, err := sshVersion(ctx, r.Program)
		return []string{version}, err
	}
	return r
}

// setupLine is ssh -G's line for setup's forward of pc's socket.
const setupLine = "remoteforward /run/user/1000/redit-pc.sock [127.0.0.1]:23348\n"

// anSSHRun is redit-local ssh with the test binary as ssh, answering as the
// files written in its folder say, for the computer pc.
type anSSHRun struct {
	SSHRun
	dir       string
	out, errs strings.Builder
}

func newSSHRun(t *testing.T, args []string, answers map[string]string) *anSSHRun {
	t.Helper()
	r := &anSSHRun{dir: t.TempDir()}
	split, err := core.SplitSSHArgs(args)
	if err != nil {
		t.Fatal(err)
	}
	r.SSHRun = fakeSSHRun(split, strings.NewReader("typed\n"), &r.out, &r.errs)
	files := map[string]string{}
	for name, text := range answers {
		files[filepath.Join(r.dir, name)] = text
	}
	writeFiles(t, files)
	t.Setenv(fakeSSHDir, r.dir)
	return r
}

// redit-local ssh runs ssh with the user's options, its tag and a forward of
// a new socket for the connection beside setup's, then the host and the
// command, on its own input and output, and gives ssh's exit status.
func TestSSHRunConnects(t *testing.T) {
	r := newSSHRun(t, []string{"-p", "2222", "web1", "-t", "redit", "hosts"}, map[string]string{
		"version":  "OpenSSH_9.6p1 Ubuntu",
		"G":        "\nuser dan\n" + setupLine,
		"G-tagged": "\nuser dan\n",
		"status":   "3",
	})
	if status := r.Run(t.Context()); status != 3 || r.errs.String() != "" {
		t.Fatalf("status %d, problems %q", status, r.errs.String())
	}
	if r.out.String() != "typed\n" {
		t.Errorf("ssh did not get the terminal's input and output: %q", r.out.String())
	}
	args, _ := os.ReadFile(filepath.Join(r.dir, "args"))
	got := strings.Split(string(args), "\n")
	forward := regexp.MustCompile(
		`^/run/user/1000/redit-pc\.[0-9a-f]{16}\.sock:127\.0\.0\.1:23348$`,
	)
	want := []string{
		"-P",
		core.SSHTag,
		"-p",
		"2222",
		"-t",
		"-R",
		"",
		"--",
		"web1",
		"redit",
		"hosts",
	}
	if len(got) != len(want) || !forward.MatchString(got[6]) {
		t.Fatalf("ssh got %q", got)
	}
	got[6] = ""
	if !slices.Equal(got, want) {
		t.Errorf("ssh got %q, want %q", got, want)
	}
	resolved, _ := os.ReadFile(filepath.Join(r.dir, "G-args"))
	wantG := "-p 2222 -t -G -- web1\n-P " + core.SSHTag + " -p 2222 -t -G -- web1\n"
	if string(resolved) != wantG {
		t.Errorf("ssh -G got %q, want %q", resolved, wantG)
	}
}

// Each connection gets a socket of its own.
func TestConnectionIDs(t *testing.T) {
	t.Parallel()
	first, second := connectionID(), connectionID()
	if first == second || len(first) != 16 {
		t.Errorf("IDs %q and %q", first, second)
	}
	if _, oneConnection, ok := core.SocketName(
		core.ConnectionSocketFile("pc", first),
	); !ok ||
		!oneConnection {
		t.Errorf("the ID %q does not make a socket redit reads", first)
	}
}

// redit-local ssh refuses, with what to do, before it connects: an ssh that
// knows no tags, a host setup has not prepared, setup's lines of the Host
// form, an ssh -G that fails, and a folder too long for one connection's
// socket.
func TestSSHRunRefuses(t *testing.T) {
	long := "/" + strings.Repeat("h", 80)
	tests := []struct {
		name    string
		answers map[string]string
		want    string
	}{
		{"old ssh", map[string]string{"version": "OpenSSH_8.9p1"}, output.SSHTooOld()},
		{
			"-G fails",
			map[string]string{
				"version":  "OpenSSH_9.6p1",
				"G-failed": "line 3: Bad configuration option: x\n",
			},
			output.ResolveFailed("web1", "line 3: Bad configuration option: x"),
		},
		{
			"not set up",
			map[string]string{"version": "OpenSSH_9.6p1", "G": "\nuser dan\n"},
			output.SSHNotSetUp("web1"),
		},
		{
			"Host form",
			map[string]string{"version": "OpenSSH_9.6p1", "G": setupLine, "G-tagged": setupLine},
			output.SSHOldLines("web1"),
		},
		{
			"long folder",
			map[string]string{
				"version":  "OpenSSH_9.6p1",
				"G":        "remoteforward " + long + "/redit-pc.sock [127.0.0.1]:1\n",
				"G-tagged": "\n",
			},
			output.SocketPathTooLong("web1", long),
		},
	}
	for _, tt := range tests {
		r := newSSHRun(t, []string{"web1"}, tt.answers)
		if status := r.Run(t.Context()); status != exitFailed || r.errs.String() != tt.want+"\n" {
			t.Errorf(
				"%s: status %d, problems %q; want %q",
				tt.name,
				status,
				r.errs.String(),
				tt.want,
			)
		}
		if _, err := os.Stat(filepath.Join(r.dir, "args")); err == nil {
			t.Errorf("%s: ssh connected", tt.name)
		}
	}
	r := newSSHRun(t, []string{"web1"}, nil)
	r.Program = filepath.Join(r.dir, "no-ssh")
	r.Versions = func(ctx context.Context) ([]string, error) { // the missing program, asked for its version
		version, err := sshVersion(ctx, r.Program)
		return []string{version}, err
	}
	if status := r.Run(
		t.Context(),
	); status != exitFailed ||
		!strings.HasPrefix(r.errs.String(), "Problem: redit-local could not start ssh: ") {
		t.Errorf("no ssh: status %d, problems %q", status, r.errs.String())
	}
}

// redit-local ssh says how to use it without a host, and refuses -P.
func TestMainSSH(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		args []string
		want string
	}{
		{[]string{"ssh"}, output.SSHUsage()},
		{[]string{"ssh", "-p", "22"}, output.SSHUsage()},
		{[]string{"ssh", "-P", "x", "web1"}, output.SSHOwnTag()},
		{[]string{"ssh", "web1", "-V"}, output.SSHNotConnecting()},
	} {
		errs := new(strings.Builder)
		if status := Main(
			tt.args,
			strings.NewReader(""),
			errs,
			errs,
		); status != exitFailed ||
			errs.String() != tt.want+"\n" {
			t.Errorf("Main(%q): status %d, said %q", tt.args, status, errs)
		}
	}
}

// sshParent names the folder of a fake ssh for the test binary, started as
// redit-local running redit-local ssh web1 with that fake ssh.
const sshParent = "REDIT_TEST_SSH_PARENT"

// actAsSSHParent runs redit-local ssh web1 with the test binary as ssh,
// answering from dir, on this process's own input and output.
func actAsSSHParent(dir string) int {
	_ = os.Setenv(fakeSSHDir, dir)
	return fakeSSHRun(
		core.SSHArgs{Host: "web1"},
		os.Stdin,
		os.Stdout,
		os.Stderr,
	).Run(context.Background())
}

// When redit-local is killed during redit-local ssh, the ssh it started
// ends too, where the system can tie them (tieToUs).
func TestSSHEndsWithReditLocal(t *testing.T) {
	t.Parallel()
	if !tiesSSH {
		t.Skip("this system cannot end a child with its parent")
	}
	dir := t.TempDir()
	writeFiles(t, map[string]string{
		filepath.Join(dir, "version"):  "OpenSSH_9.6p1",
		filepath.Join(dir, "G"):        setupLine,
		filepath.Join(dir, "G-tagged"): "\n",
	})
	//nolint:gosec // G204: the test binary itself.
	parent := exec.CommandContext(t.Context(), os.Args[0])
	parent.Env = append(os.Environ(), sshParent+"="+dir)
	// A pipe of the test's own, open until the test ends, so the fake ssh
	// waits on it; exec would close a StdinPipe once the parent is gone.
	keysIn, keys, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer keys.Close()   //nolint:errcheck // a test pipe.
	defer keysIn.Close() //nolint:errcheck // a test pipe.
	parent.Stdin = keysIn
	if err := parent.Start(); err != nil {
		t.Fatal(err)
	}
	var pid int
	started := func() bool {
		pidFile := filepath.Join(dir, "pid")
		//nolint:gosec // G304: the test's own file.
		text, _ := os.ReadFile(pidFile)
		line, complete := strings.CutSuffix(string(text), "\n") // not a number half written
		pid, _ = strconv.Atoi(line)
		return complete && pid > 0
	}
	// Waiting on another process, which nothing here signals.
	if !testutil.Eventually(20*time.Second, started) {
		_ = parent.Process.Kill()
		t.Fatal("the fake ssh did not start")
	}
	if err := parent.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = parent.Wait()
	if !testutil.Eventually(10*time.Second, func() bool { return !processAlive(pid) }) {
		t.Errorf("ssh %d still runs after redit-local was killed", pid)
		killProcess(pid)
	}
}
