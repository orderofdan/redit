package core

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// unlinkFakes are sshd, systemctl, systemd-run, runuser and sudo for the root
// script, in a bin folder whose parent holds the state files: sshd -T says
// yes for the user once the drop-in is there, unless "override" is, or
// always when "on" is, and something else for another user once the drop-in
// is there when "leak" is; sshd -t fails when "invalid" is; systemctl says
// the unit is inactive when "inactive" is, fails to reload when
// "reloadfails" is and to stop a timer when "stopfails" is; systemd-run fails
// when "runfails" is; runuser and sudo run their command; all but sudo log
// their arguments to "log".
var unlinkFakes = map[string]string{
	"sshd": `#!/bin/sh
d=$(dirname "$0")/..; f="$d/sshd_config.d/90-redit-bob.conf"
case "$1 $3" in
"-T user=redit-other-user"*) echo 'passwordauthentication no'; if [ -e "$f" ] && [ -e "$d/leak" ]; then echo leaked; fi ;;
-T*) if [ -e "$d/on" ] || { [ -e "$f" ] && [ ! -e "$d/override" ]; }; then echo 'streamlocalbindunlink yes'; else echo 'streamlocalbindunlink no'; fi ;;
-t*) [ ! -e "$d/invalid" ] ;;
esac
`,
	"systemctl": `#!/bin/sh
d=$(dirname "$0")/..; echo "systemctl $*" >> "$d/log"
case "$1" in
is-active) [ ! -e "$d/inactive" ] && [ "$3" = ssh.service ] ;;
try-reload-or-restart) [ ! -e "$d/reloadfails" ] ;;
stop) [ ! -e "$d/stopfails" ] ;;
esac
`,
	"systemd-run": "#!/bin/sh\nd=$(dirname \"$0\")/..; echo \"systemd-run $*\" >> \"$d/log\"; " +
		"for a; do last=$a; done; printf '%s' \"$last\" > \"$d/timer\"; [ ! -e \"$d/runfails\" ]\n",
	"runuser": "#!/bin/sh\necho \"runuser $*\" >> \"$(dirname \"$0\")/../log\"\n" +
		"while [ \"$1\" != -- ]; do shift; done; shift; exec \"$@\"\n",
	"sudo": "#!/bin/sh\nexec \"$@\"\n",
}

// An unlinkCase is how the root script runs: files names state files to make
// first, among on, override, leak, invalid, inactive, reloadfails, stopfails,
// runfails, sshd_config.d/90-redit-bob.conf, the user's drop-in, and
// sshd_config.d/90-redit.conf, another user's earlier one, and nodir and noinclude, which
// take the drop-in folder or the main config's Include away; stale leaves an
// earlier nonce in the proof file; login writes the nonce as a new login
// would once the script says it reloaded, and signal is sent to the script
// then instead.
type unlinkCase struct {
	files                 []string
	login, systemd, stale bool
	signal                syscall.Signal
}

// unlinkRun runs the root script, through UnlinkCommand and the fake sudo,
// with the fakes in a folder of its own, as c says. It gives what the script
// said, "kept" when the drop-in is there after, "proof left" when the proof
// file is, and the log, and the folder it ran in.
func unlinkRun(t *testing.T, c unlinkCase) (said []string, log, dir string) {
	t.Helper()
	dir = t.TempDir()
	bin := filepath.Join(dir, "bin")
	for _, folder := range []string{bin, filepath.Join(dir, "sshd_config.d")} {
		if err := os.Mkdir(folder, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for name, text := range unlinkFakes {
		fake := filepath.Join(bin, name)
		//nolint:gosec // G306: the fakes must be runnable.
		if err := os.WriteFile(fake, []byte(text), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	main := "Include /etc/ssh/sshd_config.d/*.conf\n"
	for _, name := range c.files {
		switch name {
		case "nodir":
			_ = os.Remove(filepath.Join(dir, "sshd_config.d"))
		case "noinclude":
			main = "PasswordAuthentication no\n"
		default:
			if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	step := UnlinkStep{
		User:       "bob",
		Nonce:      "0123456789abcdef",
		OKFile:     filepath.Join(dir, "ok"),
		Wait:       2,
		DropIn:     filepath.Join(dir, "sshd_config.d", "90-redit-bob.conf"),
		MainConfig: filepath.Join(dir, "sshd_config"),
		Sshd:       filepath.Join(bin, "sshd"),
		Systemd:    dir,
		Path:       bin + ":" + os.Getenv("PATH"),
	}
	if !c.systemd {
		step.Systemd = filepath.Join(dir, "none")
	}
	if c.stale {
		if err := os.WriteFile(step.OKFile, []byte("fedcba9876543210"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(step.MainConfig, []byte(main), 0o600); err != nil {
		t.Fatal(err)
	}
	script, err := UnlinkScript(step)
	if err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G204: the command under test.
	cmd := exec.CommandContext(t.Context(), "sh", "-c", UnlinkCommand(script))
	cmd.Env = append(os.Environ(), "PATH="+step.Path)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // a signal reaches the whole script
	which := exec.CommandContext(t.Context(), "sh", "-c", "command -v sudo")
	which.Env = cmd.Env
	sudo, _ := which.Output()
	if strings.TrimSpace(string(sudo)) != filepath.Join(bin, "sudo") {
		t.Fatalf("sudo is %q, not the fake", sudo) // never the real one
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	for lines := bufio.NewScanner(out); lines.Scan(); {
		word, rest := UnlinkWord(lines.Text())
		if word == "" {
			continue
		}
		said = append(said, strings.TrimSpace(word+" "+rest))
		switch {
		case word != UnlinkReloaded:
		case c.signal != 0:
			_ = syscall.Kill(-cmd.Process.Pid, c.signal)
		case c.login:
			if err := os.WriteFile(step.OKFile, []byte(rest), 0o600); err != nil {
				t.Error(err)
			}
		}
	}
	_ = cmd.Wait()                                      // what it said is checked, not its status
	logged, _ := os.ReadFile(filepath.Join(dir, "log")) //nolint:gosec // G304: the fakes' own log.
	if info, err := os.Stat(step.DropIn); err == nil {
		said = append(said, "kept")
		text, _ := os.ReadFile(step.DropIn)
		if info.Size() > 0 &&
			(string(text) != unlinkOwn(step.Nonce)+"\n"+UnlinkDropInText("bob") || info.Mode().Perm() != 0o644) {
			t.Errorf("the drop-in is %q, mode %v", text, info.Mode().Perm())
		}
	}
	if _, err := os.Stat(step.OKFile); err == nil {
		said = append(said, "proof left")
	}
	return said, string(logged), dir
}

// The root script adds the drop-in only where sshd does not already replace
// the user's sockets, reads the folder and runs under systemd, and nothing
// is in its place; it arms the timer before writing, keeps the drop-in only
// once a new login after the reload wrote the nonce, and removes it and stops
// the timer whenever a check fails or no login proves it.
func TestUnlinkScript(t *testing.T) {
	t.Parallel()
	stopped := "systemctl stop redit-unlink-0123456789abcdef.timer"
	reloaded := "reloaded 0123456789abcdef"
	normal := unlinkCase{login: true, systemd: true}
	with := func(c unlinkCase, files ...string) unlinkCase { c.files = files; return c }
	tests := []struct {
		name       string
		c          unlinkCase
		said, logs []string
		notLogged  string
	}{
		{"done", normal, []string{reloaded, "done", "kept"}, []string{
			"systemd-run --quiet --on-active=122 --unit=redit-unlink-0123456789abcdef ",
			"systemctl try-reload-or-restart ssh", stopped, "runuser -u bob -- head -c 64 ",
			"runuser -u bob -- rm -f ",
		}, ""},
		{
			"no new login",
			unlinkCase{systemd: true},
			[]string{reloaded, "undone"},
			[]string{stopped},
			"",
		},
		{
			"an earlier nonce",
			unlinkCase{systemd: true, stale: true},
			[]string{reloaded, "undone"},
			nil,
			"",
		},
		{
			"hung up while checking",
			unlinkCase{systemd: true, signal: syscall.SIGHUP},
			[]string{reloaded, "failed"},
			[]string{stopped, "systemctl try-reload-or-restart ssh"},
			"",
		},
		{
			"Ctrl+C while checking",
			unlinkCase{systemd: true, signal: syscall.SIGINT},
			[]string{reloaded, "failed"},
			[]string{stopped},
			"",
		},
		{"already on", with(normal, "on"), []string{"already"}, nil, "systemd-run"},
		{
			"another user's earlier file", with(normal, "sshd_config.d/90-redit.conf"),
			[]string{reloaded, "done", "kept"},
			nil, "",
		},
		{
			"a file in its place", with(normal, "sshd_config.d/90-redit-bob.conf", "override"),
			[]string{"overridden", "kept"},
			nil, "systemd-run",
		},
		{"refused by sshd -t", with(normal, "invalid"), []string{"invalid"}, []string{stopped}, ""},
		{
			"another setting wins",
			with(normal, "override"),
			[]string{"overridden"},
			[]string{stopped},
			"",
		},
		{
			"it reaches other users",
			with(normal, "leak"),
			[]string{"overridden"},
			[]string{stopped},
			"",
		},
		{"no drop-in folder", with(normal, "nodir"), []string{"nodir"}, nil, "systemd-run"},
		{"not included", with(normal, "noinclude"), []string{"nodir"}, nil, "systemd-run"},
		{"no systemd", unlinkCase{login: true}, []string{"nosystemd"}, nil, "systemd-run"},
		{"sshd not running", with(normal, "inactive"), []string{"nosystemd"}, nil, "systemd-run"},
		{
			"no timer",
			with(normal, "runfails"),
			[]string{"failed"},
			nil,
			"systemctl try-reload-or-restart",
		},
		{"reload fails", with(normal, "reloadfails"), []string{"failed"}, []string{stopped}, ""},
		{
			"timer will not stop",
			with(normal, "stopfails"),
			[]string{reloaded, "failed"},
			[]string{stopped},
			"",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			said, log, _ := unlinkRun(t, tt.c)
			if strings.Join(said, "; ") != strings.Join(tt.said, "; ") {
				t.Errorf("said %q, want %q", said, tt.said)
			}
			for _, want := range tt.logs {
				if !strings.Contains(log, want) {
					t.Errorf("no %q in the log:\n%s", want, log)
				}
			}
			for line := range strings.Lines(log) {
				if tt.notLogged != "" &&
					strings.HasPrefix(line, tt.notLogged) { // a command's own line, not an argument
					t.Errorf("%q ran:\n%s", tt.notLogged, log)
				}
			}
		})
	}
}

// The timer that undoes the change removes the drop-in and reloads sshd only
// while the drop-in holds its run's own line, so it never removes one a
// later run, with its own line, or an administrator wrote meanwhile
// (RD-65.8).
func TestUnlinkTimerOwnOnly(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name, text string
		removes    bool
	}{
		{"its own", "", true},
		{"a later run's", unlinkOwn("fedcba9876543210") + "\n" + UnlinkDropInText("bob"), false},
		{"an administrator's", UnlinkDropInText("bob"), false},
	} {
		_, log, dir := unlinkRun(t, unlinkCase{login: true, systemd: true})
		record := filepath.Join(dir, "timer")
		timer, err := os.ReadFile(record) //nolint:gosec // G304: the fake's own record.
		if err != nil {
			t.Fatal(err)
		}
		dropIn := filepath.Join(dir, "sshd_config.d", "90-redit-bob.conf")
		if tt.text != "" {
			if err := os.WriteFile(dropIn, []byte(tt.text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		//nolint:gosec // G204: the timer's command, from the script under test.
		cmd := exec.CommandContext(t.Context(), "/bin/sh", "-c", string(timer))
		cmd.Env = append(os.Environ(), "PATH="+filepath.Join(dir, "bin")+":"+os.Getenv("PATH"))
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: the timer's command: %v: %s", tt.name, err, out)
		}
		if _, err := os.Stat(dropIn); (err == nil) == tt.removes {
			t.Errorf("%s: the drop-in is there: %v", tt.name, err == nil)
		}
		logFile := filepath.Join(dir, "log")
		after, _ := os.ReadFile(logFile) //nolint:gosec // G304: the fakes' own log.
		reload := "systemctl try-reload-or-restart ssh"
		if reloads := strings.Count(
			string(after),
			reload,
		) - strings.Count(
			log,
			reload,
		); (reloads == 1) != tt.removes {
			t.Errorf("%s: %d more reloads", tt.name, reloads)
		}
	}
}
