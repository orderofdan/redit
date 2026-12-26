//go:build linux || darwin

package local

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
	"github.com/orderofdan/redit/internal/testutil"
)

// The whole path through a real OpenSSH server (RD-2.6): setup prepares the
// server through it, with a client config that has ControlMaster and
// RemoteCommand; redit-local run serves with the fake editor; and redit, run
// through ssh with a terminal and the forwarded socket, applies an edit,
// cancels one and finds one unchanged. The edits go through setup's master
// connection, which asked for no forwarding of its own. Before redit-local
// runs, redit falls back to a terminal editor.
func TestEditThroughSSHD(t *testing.T) {
	srv := startSSHD(t)    // first, so a machine without sshd skips at once
	redit := buildRedit(t) // before placesIn, which moves Go's caches
	placesIn(t)
	name := "e2e" + strconv.Itoa(os.Getpid())
	// Setup forwards to /run/user/UID when it exists, outside the test's
	// folders; sshd leaves the socket behind.
	t.Cleanup(func() {
		runUser := core.RunUserDir(os.Getuid())
		_ = os.Remove(filepath.Join(runUser, core.SocketFile(name)))
		own, _ := filepath.Glob(filepath.Join(runUser, "redit-"+name+".*.sock"))
		for _, socket := range own {
			_ = os.Remove(socket)
		}
	})
	keyFile, err := KeyFile()
	if err != nil {
		t.Fatal(err)
	}
	setup := Setup{
		Host:       testHost,
		Name:       name,
		Port:       freePort(t),
		KeyFile:    keyFile,
		ConfigFile: srv.config,
		Server: SSH{
			Host: testHost,
		},
		Resolve:       ResolveWithSSH,
		ResolveTagged: ResolveTaggedWithSSH,
		SSHVersions:   SSHVersionsWithSSH,
	}
	tagged := tagsWork(t.Context(), SSHVersionsWithSSH)
	wantAllDone(t, testHost, 5, runSetup(t, setup, strings.Repeat("y\n", 5), redit), tagged)
	// With an ssh that knows tags, as Ubuntu's does, the edits below go
	// through setup's Match form.
	config, _ := os.ReadFile(srv.config)
	if tagged && !core.HasTaggedBlock(string(config), testHost) {
		t.Errorf("setup wrote no Match form with an ssh that knows tags: %q", config)
	}
	loginEditor(t, srv)
	again := runSetup(t, setup, "", redit)
	if again.status != exitOK || again.out != output.SetupUnchanged(testHost)+"\n" {
		t.Errorf("a second setup: %d, said %q, errors %q", again.status, again.out, again.errors)
	}
	master := masterPID(t)
	fallBack(t, srv)
	editorRan := filepath.Join(t.TempDir(), "args")
	t.Setenv(fakeEditorOut, editorRan)
	serve(t, setup.Port)
	decoy(t, srv)
	editor := programName(os.Args[0])
	files := t.TempDir()
	for _, tt := range []struct {
		name, text string
		steps      []step
		wantStatus int
		wantLast   string
		wantText   string
		stays      string // how long the fake editor stays before it exits
	}{
		{
			name: "applied.txt", text: editMe, wantStatus: exitOK,
			steps:    []step{{output.Opened([]string{"applied.txt"}, editor, "", nil, true), "\r"}},
			wantLast: output.Saved("applied.txt", core.Repairs{}), wantText: edited,
		},
		{
			name: "cancelled.txt", text: editMe, wantStatus: exitFailed,
			steps:    []step{{output.Opened([]string{"cancelled.txt"}, editor, "", nil, true), "c"}},
			wantLast: output.Cancelled([]string{"cancelled.txt"}), wantText: editMe,
		},
		{
			name: "unchanged.txt", text: "leave me\n", wantStatus: exitOK,
			steps: []step{
				{output.Opened([]string{"unchanged.txt"}, editor, "", nil, true), "\r"},
				{output.NothingChanged([]string{"unchanged.txt"}), "\r"},
			},
			wantLast: output.Unchanged([]string{"unchanged.txt"}), wantText: "leave me\n",
		},
		{
			// The fake editor stays a few seconds, longer than the helper takes
			// as handing the files on, then exits as a closed window does:
			// redit applies without a key.
			name: "closed.txt", text: editMe, wantStatus: exitOK, stays: "4s",
			steps:    []step{{output.Opened([]string{"closed.txt"}, editor, "", nil, true), ""}},
			wantLast: output.Saved("closed.txt", core.Repairs{}), wantText: edited,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			file := filepath.Join(files, tt.name)
			writeFiles(t, map[string]string{file: tt.text})
			_ = os.Remove(editorRan)
			t.Setenv(fakeEditorStays, tt.stays)
			status, shown := run(t, remoteRedit+" '"+file+"'", editorRan, tt.steps, tt.wantLast)
			if status != tt.wantStatus || !strings.HasSuffix(shown, "\n"+tt.wantLast+"\n") {
				t.Errorf("status %d, the terminal showed %q; want %d and last %q",
					status, shown, tt.wantStatus, tt.wantLast)
			}
			if text, err := readTestFile(file); err != nil || string(text) != tt.wantText {
				t.Errorf("the file holds %q, %v; want %q", text, err, tt.wantText)
			}
			copies, _ := os.ReadDir(filepath.Join(srv.home, ".redit", "copies"))
			copies = slices.DeleteFunc(
				copies,
				func(e os.DirEntry) bool { return e.Name() == core.CopiesLook },
			)
			if len(copies) != 0 {
				t.Errorf("copies of originals were left: %v", copies)
			}
		})
	}
	callers(t, editorRan, editor)
	if tagged {
		throughOwnSocket(t, name, editorRan, editor)
	} else {
		t.Log("redit-local ssh is not tried: an ssh here is older than 9.4")
	}
	if now := masterPID(t); now != master {
		t.Errorf("the master connection was %s after setup and %s after the edits", master, now)
	}
}

// throughOwnSocket edits a file through redit-local ssh (RD-4.5.3). The
// socket of setup's is removed first, as a stale one would be, so the connection's own
// socket is the only way to the helper; setup's Match form makes no fixed
// forward for the tagged connection, so that socket does not come back.
func throughOwnSocket(t *testing.T, name, editorRan, editor string) {
	t.Helper()
	resolved, err := ResolveWithSSH(t.Context(), testHost)
	fixed, ok := forwardFor(resolved, name)
	if err != nil || !ok {
		t.Fatalf("no forward of setup's: %v, %q", err, resolved)
	}
	if removeErr := os.Remove(fixed.Socket); removeErr != nil {
		t.Fatal(removeErr)
	}
	file := filepath.Join(t.TempDir(), "own-socket.txt")
	writeFiles(t, map[string]string{file: editMe})
	_ = os.Remove(editorRan)
	// A connection of its own, not through the master, which already holds
	// setup's forward from the edits before, so the socket coming back would
	// show a fixed forward; and the way Windows always connects.
	args := []string{
		"-q", "-tt", "-e", "none", "-o", "RemoteCommand=none", "-o", "ControlPath=none",
		testHost, remoteRedit + " '" + file + "'",
	}
	split, err := core.SplitSSHArgs(args)
	if err != nil {
		t.Fatal(err)
	}
	start := func(ctx context.Context, keys, out *os.File) func() int {
		r := SSHRun{
			Args:     split,
			Name:     name,
			Program:  "ssh",
			Versions: SSHVersionsWithSSH,
			In:       keys,
			Out:      out,
			Errors:   out,
		}
		status := make(chan int, 1)
		go func() { status <- r.Run(ctx) }()
		return func() int { return <-status }
	}
	saved := output.Saved("own-socket.txt", core.Repairs{})
	steps := []step{{output.Opened([]string{"own-socket.txt"}, editor, "", nil, true), "\r"}}
	status, shown := runWith(t, start, editorRan, steps, saved)
	if status != exitOK || !strings.HasSuffix(shown, "\n"+saved+"\n") {
		t.Errorf("status %d, the terminal showed %q", status, shown)
	}
	if text, err := readTestFile(file); err != nil || string(text) != edited {
		t.Errorf("the file holds %q, %v", text, err)
	}
	if _, err := os.Lstat(fixed.Socket); err == nil {
		t.Error("redit-local ssh made setup's fixed forward too")
	}
}

// remoteRedit is where setup installs redit on the server.
const remoteRedit = "~/.local/bin/redit"

// callers runs programs that start redit as their editor, through ssh
// (RD-3.7): git commit, whose message redit applies; visudo -f on a scratch
// file, a valid one with a comment the fake editor changes in visudo's copy,
// cancelled, so visudo finds it unchanged and the file stays; and crontab -e, cancelled, so crontab installs
// nothing and the machine's crontab never changes (.claude/rules/tests.md).
// Each program runs by the path found here, as the server's PATH may lack
// /usr/sbin. A program that is not installed is skipped with a note, and
// fails the test where REDIT_TEST_SSHD is set, as in CI and the wsl command.
func callers(t *testing.T, editorRan, editor string) {
	t.Helper()
	for _, tt := range []struct {
		name, program string
		command       func(t *testing.T, program string) (string, func(t *testing.T))
		steps         []step
		wantStatus    int
		wantLast      string
	}{
		{
			name: "git commit", program: "git", command: gitCommit,
			steps:    []step{{output.Opened([]string{"COMMIT_EDITMSG"}, editor, "", nil, true), "\r"}},
			wantLast: output.Saved("COMMIT_EDITMSG", core.Repairs{}),
		},
		{
			name: "visudo", program: "visudo", command: visudoScratch,
			// sudo's visudo edits sudoers.tmp, sudo-rs's a copy named sudoers.
			steps:    []step{{"Opened sudoers", "c"}},
			wantLast: "Cancelled: sudoers",
		},
		{
			name: "crontab", program: "crontab",
			command: func(*testing.T, string) (string, func(*testing.T)) { return "", func(*testing.T) {} },
			// Debian's crontab edits crontab in a folder of its own, macOS's
			// /tmp/crontab.XXXXXXXXXX, which redit names crontab (RD-58).
			steps:      []step{{output.Opened([]string{"crontab"}, editor, "", nil, true), "c"}},
			wantStatus: exitFailed, wantLast: output.Cancelled([]string{"crontab"}),
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			program, err := exec.LookPath(tt.program)
			if err != nil {
				cannotRun(t, "%s is not installed", tt.program)
			}
			command, check := tt.command(t, program)
			if command == "" {
				command = "VISUAL=" + remoteRedit + " '" + program + "' -e"
			}
			_ = os.Remove(editorRan)
			status, shown := run(t, command, editorRan, tt.steps, tt.wantLast)
			if status != tt.wantStatus || !strings.Contains(shown, tt.wantLast) {
				t.Errorf(
					"status %d, the terminal showed %q; want %d and %q",
					status,
					shown,
					tt.wantStatus,
					tt.wantLast,
				)
			}
			check(t)
		})
	}
}

// gitCommit gives a git commit in a new repository whose message redit edits,
// and the check that the commit holds the edit.
func gitCommit(t *testing.T, git string) (string, func(*testing.T)) {
	t.Helper()
	repo := t.TempDir()
	//nolint:gosec // G204: git on the test's own temporary folder.
	if out, err := exec.CommandContext(t.Context(), git, "init", "-q", repo).
		CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	command := "cd '" + repo + "' && GIT_EDITOR=" + remoteRedit + " '" + git + "' -c user.name=t " +
		"-c user.email=t@example.invalid commit -q --allow-empty -e -m 'edit me'"
	return command, func(t *testing.T) {
		t.Helper()
		//nolint:gosec // G204: as above.
		msg, err := exec.CommandContext(t.Context(), git, "-C", repo, "log", "-1", "--format=%B").
			Output()
		if err != nil || strings.TrimSpace(string(msg)) != "edited" {
			t.Errorf("the commit's message is %q, %v; want the edit", msg, err)
		}
	}
}

// visudoScratch gives visudo -f on a scratch file, which the fake editor
// changes in visudo's copy, and the check that the file is as it was.
func visudoScratch(t *testing.T, visudo string) (string, func(*testing.T)) {
	t.Helper()
	sudoers := filepath.Join(t.TempDir(), "sudoers")
	writeFiles(t, map[string]string{sudoers: "# " + editMe})
	return "EDITOR=" + remoteRedit + " '" + visudo + "' -f '" + sudoers + "'", func(t *testing.T) {
		t.Helper()
		if text, err := readTestFile(sudoers); err != nil || string(text) != "# "+editMe {
			t.Errorf("visudo's file holds %q, %v; want it unchanged", text, err)
		}
	}
}

// fallBack runs redit before redit-local runs: the socket leads nowhere, so
// redit says so and replaces itself with the fallback editor REDIT_FALLBACK
// names, here a script that writes the file and exits with 3, which reaches
// the caller through ssh, as the editor's own status would.
// A fallback that starts redit again, as sensible-editor would while EDITOR
// is redit, gets the loop problem from the second redit instead of another
// fallback.
func fallBack(t *testing.T, srv sshServer) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "fallback.txt")
	writeFiles(t, map[string]string{file: editMe})
	status, shown := runFallback(t, srv, "printf 'fallback\\n' > \"$1\"\nexit 3", file)
	if status != 3 ||
		!strings.Contains(
			shown,
			output.Fallback([]string{"fallback.txt"}, "fallback-editor", false)+"\n",
		) {
		t.Fatalf("status %d; the terminal showed %q", status, shown)
	}
	if text, err := readTestFile(file); err != nil || string(text) != "fallback\n" {
		t.Errorf("the file holds %q, %v; the fallback editor did not run", text, err)
	}
	status, shown = runFallback(t, srv, "exec "+remoteRedit+" \"$@\"", file)
	if status != exitFailed || !strings.HasSuffix(shown, "\n"+output.FallbackLoop(false)+"\n") ||
		strings.Count(shown, "Fallback: ") != 1 {
		t.Errorf("a fallback that starts redit: status %d; the terminal showed %q", status, shown)
	}
}

// runFallback runs redit on the file through ssh with REDIT_FALLBACK naming a
// script with the body, and gives the exit status and what the terminal
// showed.
func runFallback(t *testing.T, srv sshServer, body, file string) (int, string) {
	t.Helper()
	editor := filepath.Join(srv.home, "fallback-editor")
	writeFiles(t, map[string]string{editor: "#!/bin/sh\n" + body + "\n"})
	//nolint:gosec // G302: the fallback editor is a program the test runs.
	if err := os.Chmod(editor, 0o700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	said, err := sshCommand(ctx, "-q", "-tt", "-o", "RemoteCommand=none", testHost,
		"REDIT_FALLBACK='"+editor+"' "+remoteRedit+" '"+file+"'").CombinedOutput()
	shown := strings.ReplaceAll(string(said), "\r", "")
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return exitErr.ExitCode(), shown
	}
	if err != nil {
		t.Fatalf("ssh: %v; the terminal showed %q", err, shown)
	}
	return exitOK, shown
}

// loginEditor checks that a login shell on the server, the user's own one
// started as at an SSH login, has VISUAL and EDITOR set to redit by the
// startup file setup wrote.
func loginEditor(t *testing.T, srv sshServer) {
	t.Helper()
	said, err := sshCommand(t.Context(), "-o", "RemoteCommand=none", testHost,
		`"$SHELL" -l -c 'echo "$VISUAL $EDITOR"'`).CombinedOutput()
	redit := filepath.Join(srv.home, ".local", "bin", "redit")
	if err != nil || strings.TrimSpace(string(said)) != redit+" "+redit {
		t.Errorf("a login shell has %q, %v; want VISUAL and EDITOR %s", said, err, redit)
	}
}

// buildRedit builds redit for this system with the e2e tag (lookup_e2e.go)
// and gives the program.
func buildRedit(t *testing.T) []byte {
	t.Helper()
	program := filepath.Join(t.TempDir(), "redit")
	//nolint:gosec // G204: go build of this module's redit into the test's folder.
	cmd := exec.CommandContext(t.Context(), "go", "build", "-tags", "e2e", "-o", program,
		"github.com/orderofdan/redit/cmd/redit")
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if said, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, said)
	}
	built, err := readTestFile(program)
	if err != nil {
		t.Fatal(err)
	}
	return built
}

// decoy starts a second helper on the server, as redit-local on another
// computer would be, on a socket of its own with a key the server holds, so it
// passes the handshake. It runs in a child process, as another computer's
// sshd is no ancestor of redit; the test itself is one, since it started the
// sshd. Run through ssh, redit must use the socket of its own connection,
// whose sshd is its ancestor (RD-3.5), without asking which computer: the
// edits expect no such question, and the decoy fails the test if a session
// opens through it.
func decoy(t *testing.T, srv sshServer) {
	t.Helper()
	name := "decoy" + strconv.Itoa(os.Getpid())
	key := make([]byte, proto.KeySize)
	_, _ = rand.Read(key)
	writeFiles(t, map[string]string{
		filepath.Join(srv.home, core.ServerKey(name)): proto.KeyText(key),
	})
	socket := filepath.Join(srv.home, ".redit", core.SocketFile(name))
	opened := filepath.Join(t.TempDir(), "opened")
	//nolint:gosec // G204: the test binary itself, as the decoy.
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(),
		decoySocket+"="+socket, decoyKey+"="+hex.EncodeToString(key), decoyOpened+"="+opened)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		_ = os.Remove(socket)
		if _, err := os.Stat(opened); err == nil {
			t.Error("a session opened through the decoy, the socket of no ancestor")
		}
	})
	// Waiting on another process, which says nothing when it listens.
	if !testutil.Eventually(10*time.Second, func() bool {
		info, err := os.Lstat(socket)
		return err == nil && info.Mode().Type() == os.ModeSocket
	}) {
		t.Fatal("the decoy did not listen")
	}
}

// serve runs redit-local run, with the test binary as the editor, until the
// test ends.
func serve(t *testing.T, port int) {
	t.Helper()
	writeRunSettings(t, port, os.Args[0])
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel) // also when startRun stops the test
	status := startRun(ctx, t, port, make(lines, 100), make(lines, 100))
	t.Cleanup(func() {
		cancel()
		if got := <-status; got != exitOK {
			t.Errorf("redit-local run ended with %d", got)
		}
	})
}

// A step is a question redit asks and the key the user presses for it.
type step struct {
	question, key string
}

// run runs the command on testHost through plain ssh with a terminal, as
// runWith says.
func run(t *testing.T, command, editorRan string, steps []step, last string) (int, string) {
	t.Helper()
	// RemoteCommand=none: the config's RemoteCommand would refuse a command.
	args := []string{"-q", "-tt", "-e", "none", "-o", "RemoteCommand=none", testHost, command}
	return runWith(t, func(ctx context.Context, keys, out *os.File) func() int {
		cmd := sshCommand(ctx, args...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = keys, out, out
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		return func() int {
			err := cmd.Wait()
			if status, ran := exitStatus(err); ran {
				return status
			}
			if err != nil {
				t.Errorf("ssh did not run: %v", err)
			}
			return exitOK
		}
	}, editorRan, steps, last)
}

// A starter starts what runs redit on the server, reading the keys the test
// presses and writing what the terminal shows, and gives a wait for its exit
// status.
type starter func(ctx context.Context, keys, out *os.File) (wait func() int)

// runWith runs redit through what start starts, waits until it asks the
// first step's question and the fake editor has run, presses each step's key
// until the next step's question or last shows, and gives the exit status
// and what the terminal showed. Keys and output go through pipes, which ssh
// gets as files of its own, as it gets a terminal's.
func runWith(
	t *testing.T,
	start starter,
	editorRan string,
	steps []step,
	last string,
) (int, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	keysIn, keys, err := os.Pipe()
	outPipe, out, outErr := os.Pipe()
	if err != nil || outErr != nil {
		t.Fatal(err, outErr)
	}
	// On every way out, even a failed test's, ssh reads the end of its input
	// and redit-local ssh's checks see the output closed.
	defer func() {
		_ = keys.Close()
		_ = outPipe.Close()
	}()
	s := session{keys: keys, ended: make(chan struct{})}
	copied := make(chan struct{})
	go func() {
		_, _ = io.Copy(&s.out, outPipe)
		close(copied)
	}()
	wait := start(ctx, keysIn, out)
	var status int
	go func() {
		status = wait()
		// The ends of the pipes kept here close only now, as redit-local ssh
		// writes to its own; then the output ends once everything is read.
		_ = keysIn.Close()
		_ = out.Close()
		<-copied
		close(s.ended)
	}()
	if !testutil.Eventually(20*time.Second, s.showsOrEnds(steps[0].question)) || s.over() {
		t.Fatalf("redit did not ask %q; the terminal showed %q", steps[0].question, s.shown())
	}
	ran := func() bool {
		info, statErr := os.Stat(editorRan)
		return statErr == nil && info.Size() > 0
	}
	if !testutil.Eventually(20*time.Second, ran) {
		t.Fatal("the fake editor did not run within twenty seconds")
	}
	for i, step := range steps {
		next := last
		if i+1 < len(steps) {
			next = steps[i+1].question
		}
		s.press(t, step.key, next)
	}
	<-s.ended
	return status, s.shown()
}

// A session is one ssh running redit with a terminal: the keys the test
// presses, what the terminal shows, and a channel closed when ssh has ended.
type session struct {
	keys  io.Writer
	out   testutil.Buffer
	ended chan struct{}
}

// shown is what the terminal showed, without its carriage returns.
func (s *session) shown() string {
	return strings.ReplaceAll(s.out.String(), "\r", "")
}

// over says whether ssh has ended.
func (s *session) over() bool {
	select {
	case <-s.ended:
		return true
	default:
		return false
	}
}

// showsOrEnds is a condition that holds once the terminal shows the text or
// ssh has ended.
func (s *session) showsOrEnds(text string) func() bool {
	return func() bool { return strings.Contains(s.shown(), text) || s.over() }
}

// press presses the key, again every three seconds, up to five times, until
// the terminal shows next or ssh ends. A question shows before redit asks
// it, and redit drops the keys typed before it asks, so a key that came too
// early is pressed again. A key pressed more than once is logged, so a redit
// that starts to ignore keys shows in verbose runs.
func (s *session) press(t *testing.T, key, next string) {
	t.Helper()
	for count := 1; count <= 5; count++ {
		if s.over() {
			t.Fatalf("ssh ended before %q was pressed; the terminal showed %q", key, s.shown())
		}
		if _, err := s.keys.Write([]byte(key)); err != nil {
			t.Fatal(err)
		}
		if testutil.Eventually(3*time.Second, s.showsOrEnds(next)) {
			if count > 1 {
				t.Logf("pressed %q %d times", key, count)
			}
			return
		}
	}
	t.Fatalf("pressing %q five times had no effect; the terminal showed %q", key, s.shown())
}
