//go:build linux || darwin

package local

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/proto"

	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/testutil"
)

// realResolver is ssh -G -F config HOST with this computer's own ssh, found
// before any fake ssh goes first on PATH, with the options given before it;
// the test is skipped without one.
func realResolver(
	t *testing.T,
	config string,
	options ...string,
) func(context.Context, string) (string, error) {
	t.Helper()
	ssh, err := exec.LookPath("ssh")
	if err != nil {
		t.Skip("no ssh client to read the config")
	}
	return func(ctx context.Context, host string) (string, error) {
		args := append(slices.Clone(options), "-G", "-F", config, "--", host)
		//nolint:gosec // G204: the test's own ssh and config.
		printed, resolveErr := exec.CommandContext(ctx, ssh, args...).Output()
		return "\n" + string(printed), resolveErr
	}
}

// setupRun is what one run of setup gave: its status and what it said.
type setupRun struct {
	status      int
	out, errors string
}

// runSetup runs setup as s describes it, with answers to its questions and
// program as the redit it installs. The probe reads the test machine's own
// /usr/local/bin/redit, which setup only reads; the lines about it, which
// depend on that machine, are left out of what it said.
func runSetup(t *testing.T, s Setup, answers string, program []byte) setupRun {
	t.Helper()
	s.Server = withoutRoot{s.Server} // never sudo on the machine running the tests
	out, errs := s.answering(answers, program)
	status := s.Run(t.Context())
	var said strings.Builder
	for line := range strings.Lines(out.String()) {
		if !strings.HasPrefix(line, "Skipped: updating "+core.RootCopy+" on ") &&
			!strings.HasPrefix(line, "Skipped: replacing "+core.RootCopy+" on ") &&
			!slices.ContainsFunc(core.RootCopyFolders, func(dir string) bool {
				return strings.HasPrefix(line, "Skipped: securing "+dir+" on ")
			}) {
			said.WriteString(line)
		}
	}
	return setupRun{status: status, out: said.String(), errors: errs.String()}
}

// withoutRoot is a server that cannot run anything as root, so setup never
// offers its step through sudo (RD-4.6): the tests' sshd is this machine.
type withoutRoot struct{ Server }

// wantAllDone fails the test unless setup made all the changes it listed,
// as many as given, and said it was done, naming redit-local ssh when it
// wrote the Match form (tagged). A new server takes five: this
// computer's key, redit, the key on the server, the startup file's lines and
// the config's lines.
func wantAllDone(t *testing.T, host string, changes int, r setupRun, tagged bool) {
	t.Helper()
	if r.status != exitOK || !strings.HasSuffix(r.out, output.SetupDone(host, tagged)+"\n") ||
		strings.Count(r.out, "Change: ") != changes {
		t.Fatalf("setup: status %d, said %q, errors %q", r.status, r.out, r.errors)
	}
}

// Setup through ssh, with the real scripts in a server's home and the real
// ssh -G reading the config it wrote: the first run asks four changes and
// makes them, skipping the startup file for a home whose name has a space;
// the second finds nothing to change and asks nothing.
func TestSetupThroughSSH(t *testing.T) {
	local := t.TempDir()
	config := filepath.Join(local, ".ssh", "config")
	resolve := realResolver(t, config)
	srv, _ := fakeSSH(t)
	// Short enough for the socket's path on macOS.
	home := filepath.Join(testutil.SocketDir(t), "home dir")
	if err := os.Mkdir(home, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("REDIT_TEST_HOME", home)
	base := Setup{
		Host:       "web1",
		Name:       "pc",
		Port:       23348,
		KeyFile:    filepath.Join(local, "key"),
		ConfigFile: config,
		Server:     srv,
		Resolve:    resolve,
	}
	wantAllDone(t, base.Host, 4, runSetup(t, base, strings.Repeat("y\n", 4), testProgram), false)
	if info, statErr := os.Stat(
		filepath.Join(local, "key"),
	); statErr != nil ||
		info.Mode().Perm() != 0o600 {
		t.Errorf("the local key: %v, %v", info, statErr)
	}
	written, _ := readTestFile(config)
	if !strings.Contains(string(written), "Host web1\n    RemoteForward ") {
		t.Errorf("the config holds %q", written)
	}
	// The server holds its own key, which this computer keeps for web1, not
	// this computer's (RD-67).
	key, _, _ := findServerKey(serverKeysFolder(filepath.Join(local, "key")), base.Host)
	onServer, _ := readTestFile(filepath.Join(home, ".redit", "keys", "pc.key"))
	program, _ := readTestFile(filepath.Join(home, ".local", "bin", "redit"))
	if string(onServer) != proto.KeyText(key) || !bytes.Equal(program, testProgram) {
		t.Errorf("the server holds key %q and redit %q; web1's own is %x", onServer, program, key)
	}
	if _, err := os.Stat(filepath.Join(home, ".profile")); err == nil {
		t.Error("a .profile was written for a home whose name has a space")
	}
	skipped := output.StartupUnplainPath("web1", filepath.Join(home, ".local", "bin", "redit"))
	if r := runSetup(t, base, "", testProgram); r.status != exitOK ||
		r.out != skipped+"\n"+output.SetupUnchanged("web1")+"\n" {
		t.Errorf("second run: status %d, said %q, errors %q", r.status, r.out, r.errors)
	}
}

// The real ssh -G reads the line setup writes for a socket in a home folder
// with a space and a %, so the quoting and the doubled % are what ssh takes.
func TestSetupOddHome(t *testing.T) {
	s := configCase(t, "")
	s.Resolve = realResolver(t, s.ConfigFile)
	s.server.answers[0] = withoutRunUser(s.server.answers[0], "/home/a b/50%off")
	if status := s.Run(
		t.Context(),
	); status != exitOK ||
		!strings.HasSuffix(s.out.String(), output.SetupDone("web1", false)+"\n") {
		t.Errorf("status %d, said %q, errors %q", status, s.out, s.err)
	}
	written, _ := readTestFile(s.ConfigFile)
	if !strings.Contains(
		string(written),
		`RemoteForward "/home/a b/50%%off/.redit/redit-pc.sock" 127.0.0.1:23348`,
	) {
		t.Errorf("the config holds %q", written)
	}
}

// Lines for several servers in a file the SSH config includes, as this
// computer's own ssh reads them, are enough: setup asks nothing and leaves the
// config as it was.
func TestSetupIncludedLines(t *testing.T) {
	included := filepath.Join(t.TempDir(), "shared")
	config := `Include "` + included + `"` + "\n"
	s := configCase(t, config)
	s.Resolve = realResolver(t, s.ConfigFile)
	s.ResolveTagged = realResolver(t, s.ConfigFile, "-P", core.SSHTag)
	header := "Host web0 web1"
	if tagsWork(t.Context(), SSHVersionsWithSSH) {
		s.SSHVersions = SSHVersionsWithSSH
		header = "Match originalhost web0,web1 !tagged " + core.SSHTag
	}
	writeFiles(t, map[string]string{included: header + "\n    " + forward + "\n"})
	if status := s.Run(t.Context()); status != exitOK ||
		s.out.String() != output.SetupUnchanged("web1")+"\n" {
		t.Errorf("status %d, said %q, errors %q", status, s.out, s.err)
	}
	if got, _ := readTestFile(s.ConfigFile); string(got) != config {
		t.Errorf("the config holds %q, want it as it was", got)
	}
}
