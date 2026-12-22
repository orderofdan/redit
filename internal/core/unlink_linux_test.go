package core

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// unlinkFakes are sshd, systemctl and systemd-run for the root script: sshd
// -T says yes once the drop-in is there, unless "override" is, or always
// when "on" is; sshd -t fails when "invalid" is; the others log their
// arguments to "log".
var unlinkFakes = map[string]string{
	"sshd": `#!/bin/sh
d=$(dirname "$0")/..
case "$1" in
-T) if [ -e "$d/on" ] || { [ -e "$DROPIN" ] && [ ! -e "$d/override" ]; }; then echo 'streamlocalbindunlink yes'; else echo 'streamlocalbindunlink no'; fi ;;
-t) [ ! -e "$d/invalid" ] ;;
esac
`,
	"systemctl":   "#!/bin/sh\necho \"systemctl $*\" >> \"$(dirname \"$0\")/../log\"\n",
	"systemd-run": "#!/bin/sh\necho \"systemd-run $*\" >> \"$(dirname \"$0\")/../log\"\n",
}

// unlinkRun runs the root script with the fakes in a folder of its own,
// where files names empty files to make there first, among on, override,
// invalid and 90-redit.conf, the drop-in; with login,
// it writes the nonce as a new login would once the script says it reloaded.
// It gives what the script said with the mark, and the fakes' log.
func unlinkRun(
	t *testing.T,
	files []string,
	login, systemd bool,
) (said []string, log string) {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, text := range unlinkFakes {
		fake := filepath.Join(bin, name)
		//nolint:gosec // G306: the fakes must be runnable.
		if err := os.WriteFile(fake, []byte(text), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	step := UnlinkStep{
		User: "bob", Nonce: "ab12", OKFile: filepath.Join(dir, "ok"), Wait: 2,
		DropIn: filepath.Join(dir, "90-redit.conf"), Sshd: filepath.Join(bin, "sshd"), Systemd: dir,
	}
	if !systemd {
		step.Systemd = filepath.Join(dir, "none")
	}
	for _, name := range files {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	script := UnlinkScript(step)
	//nolint:gosec // G204: the script under test.
	cmd := exec.CommandContext(t.Context(), "sh", "-c", script)
	cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"), "DROPIN="+step.DropIn)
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
		if word == UnlinkReloaded && login {
			if err := os.WriteFile(step.OKFile, []byte(rest), 0o600); err != nil {
				t.Error(err)
			}
		}
	}
	_ = cmd.Wait()                                      // the exit status is checked through what it said
	logged, _ := os.ReadFile(filepath.Join(dir, "log")) //nolint:gosec // G304: the fakes' own log.
	if _, err := os.Stat(step.DropIn); err == nil {
		said = append(said, "kept")
	}
	return said, string(logged)
}

// The root script adds the drop-in only where sshd does not already replace
// the user's sockets and nothing is in its place, keeps it only once a new
// login after the reload wrote the nonce, and removes it whenever a check
// fails or no login proves it.
func TestUnlinkScript(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name          string
		files         []string
		login, system bool
		said, logs    []string
		notLogged     string
	}{
		{
			"done",
			nil,
			true,
			true,
			[]string{"reloaded ab12", "done", "kept"},
			[]string{
				"systemd-run --quiet --on-active=62 --unit=redit-unlink-ab12 ",
				"systemctl try-reload-or-restart ssh",
				"systemctl stop redit-unlink-ab12.timer",
			},
			"",
		},
		{"no new login", nil, false, true, []string{"reloaded ab12", "undone"}, []string{
			"systemctl stop redit-unlink-ab12.timer",
		}, ""},
		{"already on", []string{"on"}, true, true, []string{"already"}, nil, "systemd-run"},
		{
			"a file in its place",
			[]string{"90-redit.conf", "override"},
			true, true,
			[]string{"overridden", "kept"},
			nil, "systemd-run",
		},
		{
			"refused by sshd -t",
			[]string{"invalid"},
			true,
			true,
			[]string{"invalid"},
			nil,
			"systemd-run",
		},
		{
			"another setting wins",
			[]string{"override"},
			true,
			true,
			[]string{"overridden"},
			nil,
			"systemd-run",
		},
		{"no systemd", nil, true, false, []string{"nosystemd"}, nil, "systemd-run"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			said, log := unlinkRun(t, tt.files, tt.login, tt.system)
			if strings.Join(said, "; ") != strings.Join(tt.said, "; ") {
				t.Errorf("said %q, want %q", said, tt.said)
			}
			for _, want := range tt.logs {
				if !strings.Contains(log, want) {
					t.Errorf("no %q in the log:\n%s", want, log)
				}
			}
			if tt.notLogged != "" && strings.Contains(log, tt.notLogged) {
				t.Errorf("%q ran:\n%s", tt.notLogged, log)
			}
		})
	}
}
