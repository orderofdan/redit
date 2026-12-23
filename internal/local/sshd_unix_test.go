//go:build linux || darwin

package local

import (
	"context"
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/orderofdan/redit/internal/testutil"
)

// testSSHD names the sshd the end-to-end tests run. When it is set, as in CI
// and in WSL, where scripts/wsl-test sets it, the tests fail rather than skip
// for anything missing; when it is not, they use /usr/sbin/sshd or skip.
const testSSHD = "REDIT_TEST_SSHD"

// testHost is the host the end-to-end tests' ssh config names.
const testHost = "e2e"

// sshServer is an OpenSSH server run as the test's own user on 127.0.0.1,
// with its own host key and config in a temporary folder under /tmp. Its
// sessions get a temporary HOME, also under /tmp, the server's home for redit
// built with the e2e tag and for setup's scripts. The ssh first on PATH reads
// config, a client config for testHost, and nothing of the user's.
type sshServer struct {
	config, home string
	port         int
}

// cannotRun skips the test, or fails it when testSSHD says the tests must
// run.
func cannotRun(t *testing.T, format string, args ...any) {
	t.Helper()
	if os.Getenv(testSSHD) != "" {
		t.Fatalf(format+" (%s is set, so the end-to-end tests must run)", append(args, testSSHD)...)
	}
	t.Skipf(format, args...)
}

// findSSHD finds the sshd to run, or skips the test.
func findSSHD(t *testing.T) string {
	t.Helper()
	sshd := os.Getenv(testSSHD)
	if sshd == "" {
		sshd = "/usr/sbin/sshd"
	}
	info, err := os.Stat(sshd) //nolint:gosec // G703: the test's own setting, or the system's sshd.
	switch {
	case err != nil:
		cannotRun(
			t,
			"no sshd to run at %s: %v; on Windows, go run ./internal/dev wsl brings one",
			sshd,
			err,
		)
	case info.Mode().Perm()&0o111 == 0:
		cannotRun(t, "the sshd at %s cannot be run: it is not executable", sshd)
	}
	return sshd
}

// startSSHD starts sshd and stops it when the test ends, failed or not.
func startSSHD(t *testing.T) sshServer {
	t.Helper()
	sshd := findSSHD(t)
	if os.Getuid() == 0 {
		cannotRun(t, "sshd run as root would switch users; the end-to-end tests run as a user")
	}
	ssh, err := exec.LookPath("ssh")
	if err != nil {
		cannotRun(t, "no ssh client: %v", err)
	}
	// The client's ControlPath and the forwarded sockets in the server's home
	// need folders short enough for macOS's sockets.
	dir := testutil.SocketDir(t)
	for _, key := range []string{"host", "user"} {
		//nolint:gosec // G204: ssh-keygen makes a key in the test's folder.
		if out, keyErr := exec.CommandContext(t.Context(), "ssh-keygen", "-q", "-t", "ed25519", "-N", "",
			"-f", filepath.Join(dir, key)).
			CombinedOutput(); keyErr != nil {
			cannotRun(t, "ssh-keygen cannot make a key: %v, %s", keyErr, out)
		}
	}
	s := sshServer{home: testutil.SocketDir(t), port: freePort(t)}
	s.writeConfigs(t, dir, ssh)
	runSSHD(t, sshd, dir)
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(s.port))
	if !testutil.Eventually(10*time.Second, func() bool { return answers(t, addr) }) {
		t.Fatal("sshd did not listen within ten seconds")
	}
	// ControlPersist keeps a master connection after the test's last ssh.
	t.Cleanup(func() { _ = sshCommand(context.Background(), "-O", "exit", testHost).Run() })
	return s
}

// answers says whether something accepts connections at addr.
func answers(t *testing.T, addr string) bool {
	t.Helper()
	conn, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", addr)
	if err == nil {
		_ = conn.Close()
	}
	return err == nil
}

// writeConfigs writes sshd's config, the client's, and an ssh first on PATH
// that runs the real client with the client's config only. The client's
// ControlMaster and RemoteCommand are there because a user's config may have
// them: setup must still work, and a login through setup's master connection
// must still forward.
func (s *sshServer) writeConfigs(t *testing.T, dir, ssh string) {
	t.Helper()
	me, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	in := func(name string) string { return filepath.Join(dir, name) }
	hostKey, err := os.ReadFile(in("host.pub"))
	userKey, userErr := os.ReadFile(in("user.pub"))
	if err != nil || userErr != nil {
		t.Fatal(err, userErr)
	}
	fields := strings.Fields(string(hostKey))
	p := strconv.Itoa(s.port)
	s.config = in("ssh_config")
	wrapper := in(filepath.Join("bin", "ssh"))
	writeFiles(t, map[string]string{
		in("authorized_keys"): string(userKey),
		in("known_hosts"):     "[127.0.0.1]:" + p + " " + fields[0] + " " + fields[1] + "\n",
		in("sshd_config"):     sshdConfig(in, p, s.home),
		s.config:              clientConfig(in, p, me.Username),
		wrapper:               "#!/bin/sh\nexec '" + ssh + "' -F '" + s.config + "' \"$@\"\n",
	})
	//nolint:gosec // G302: the wrapper is a program the test runs.
	if err := os.Chmod(wrapper, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Dir(wrapper)+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// sshdConfig is sshd's config: the test's user only, by key only, with no
// PAM, no user rc file, and HOME set to the server's home.
func sshdConfig(in func(string) string, port, home string) string {
	sshd := []string{
		"ListenAddress 127.0.0.1",
		"Port " + port,
		"HostKey " + in("host"),
		"PidFile " + in("sshd.pid"),
		"AuthorizedKeysFile " + in("authorized_keys"),
		"UsePAM no",
		"StrictModes no",
		"PasswordAuthentication no",
		"KbdInteractiveAuthentication no",
		"PermitUserRC no",
		"StreamLocalBindUnlink yes",
		"SetEnv HOME=" + home,
	}
	return strings.Join(sshd, "\n") + "\n"
}

// clientConfig is the client's config for testHost: the test's keys only, no
// agent and no prompt.
func clientConfig(in func(string) string, port, userName string) string {
	client := []string{
		"Host " + testHost,
		"    HostName 127.0.0.1",
		"    Port " + port,
		"    User " + userName,
		"    IdentityFile " + in("user"),
		"    IdentitiesOnly yes",
		"    IdentityAgent none",
		"    UserKnownHostsFile " + in("known_hosts"),
		"    GlobalKnownHostsFile /dev/null",
		"    StrictHostKeyChecking yes",
		"    UpdateHostKeys no",
		"    BatchMode yes",
		"    ControlMaster auto",
		"    ControlPath " + in("m"),
		"    ControlPersist 30",
		"    RemoteCommand false",
	}
	return strings.Join(client, "\n") + "\n"
}

// runSSHD starts sshd in its own process group, logging to a file the test
// shows when it fails, and stops the listener when the test ends: with
// SIGTERM, then SIGKILL if it is still there after five seconds. Each
// connection runs in a session of its own, so this does not end connections:
// they end with their ssh, and the master with startSSHD's ssh -O exit.
func runSSHD(t *testing.T, sshd, dir string) {
	t.Helper()
	logFile := filepath.Join(dir, "sshd.log")
	log, err := os.Create(logFile) //nolint:gosec // G304: in the test's folder.
	if err != nil {
		t.Fatal(err)
	}
	// Not the test's context, which ends before Cleanup stops the group.
	//nolint:gosec // G204: the sshd the test found, with its own config.
	cmd := exec.CommandContext(
		context.Background(),
		sshd,
		"-D",
		"-e",
		"-f",
		filepath.Join(dir, "sshd_config"),
	)
	cmd.Stdout, cmd.Stderr = log, log
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	_ = log.Close() // sshd holds its own copy
	t.Cleanup(func() {
		ended := make(chan struct{})
		go func() {
			_ = cmd.Wait()
			close(ended)
		}()
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
		select {
		case <-ended:
		case <-time.After(5 * time.Second):
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			<-ended
		}
		if t.Failed() {
			said, _ := os.ReadFile(logFile) //nolint:gosec // G304: in the test's folder.
			t.Logf("sshd said:\n%s", said)
		}
	})
}

// sshCommand is ssh, through the wrapper first on PATH, with the arguments.
func sshCommand(ctx context.Context, args ...string) *exec.Cmd {
	//nolint:gosec // G204: the test's own arguments.
	return exec.CommandContext(ctx, "ssh", args...)
}

// masterPID is the process ID of the client's master connection, from
// ssh -O check, which says "Master running (pid=N)".
func masterPID(t *testing.T) string {
	t.Helper()
	said, err := sshCommand(t.Context(), "-O", "check", testHost).CombinedOutput()
	_, pid, found := strings.Cut(string(said), "(pid=")
	pid, _, closed := strings.Cut(pid, ")")
	if err != nil || !found || !closed {
		t.Fatalf("no master connection: %v, ssh said %q", err, said)
	}
	return pid
}

// sshd stops when its test ends early: here by SkipNow, which ends a test
// the way Fatal does.
func TestSSHDStopsWithItsTest(t *testing.T) {
	port := 0
	t.Run("server", func(t *testing.T) {
		port = startSSHD(t).port
		t.SkipNow()
	})
	if port == 0 {
		t.Skip("no sshd ran")
	}
	if answers(t, net.JoinHostPort("127.0.0.1", strconv.Itoa(port))) {
		t.Error("sshd still listens after its test ended")
	}
}
