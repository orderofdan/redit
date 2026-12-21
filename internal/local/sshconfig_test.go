package local

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/orderofdan/redit/internal/core"
)

// This computer's ssh, when it knows tags, reads setup's Match form as
// planned: plain ssh makes the forward, in any letter case of the name, and
// keeps the user's own lines; ssh -P redit-local-ssh, as redit-local ssh runs
// it, makes only its own forward and keeps them too. Reading the config with
// ssh -G connects nowhere. Where the end-to-end tests must run, so must this.
func TestTaggedBlockWithSSH(t *testing.T) {
	t.Parallel()
	version, err := exec.CommandContext(t.Context(), "ssh", "-V").CombinedOutput()
	if err != nil || !core.TagsWork(string(version)) {
		if os.Getenv("REDIT_TEST_SSHD") != "" {
			t.Fatalf("no ssh 9.4 or later here: %q, %v", version, err)
		}
		t.Skipf("no ssh 9.4 or later here: %q, %v", version, err)
	}
	const line = "RemoteForward /run/user/1000/redit-pc.sock 127.0.0.1:23348"
	config, _, _ := core.SetHostBlock("Host Web1\n    User bob\n", "Web1", []string{line}, true)
	file := filepath.Join(t.TempDir(), "config")
	writeFiles(t, map[string]string{file: config})
	resolve := func(args ...string) string {
		t.Helper()
		//nolint:gosec // G204: ssh -G on the test's own config, which connects nowhere.
		out, err := exec.CommandContext(t.Context(), "ssh", append([]string{"-G", "-F", file}, args...)...).
			Output()
		if err != nil {
			t.Fatalf("ssh -G %q: %v", args, err)
		}
		// Windows' own ssh ends its lines with CRLF.
		return strings.ReplaceAll(string(out), "\r\n", "\n")
	}
	fixed := core.Forward{Socket: "/run/user/1000/redit-pc.sock", Port: 23348}
	plain := resolve("Web1")
	if got := core.Forwards(
		plain,
	); !slices.Equal(got, []core.Forward{fixed}) ||
		!strings.Contains(plain, "\nuser bob\n") {
		t.Errorf("plain ssh forwards %v, want %v, with the user's lines", got, fixed)
	}
	if got := core.Forwards(resolve("web1")); !slices.Equal(got, []core.Forward{fixed}) {
		t.Errorf("another letter case forwards %v, want %v", got, fixed)
	}
	own := core.Forward{Socket: "/run/user/1000/redit-pc.0123456789abcdef.sock", Port: 23348}
	tagged := resolve("-P", core.SSHTag, "-R", own.Socket+":127.0.0.1:23348", "Web1")
	if got := core.Forwards(
		tagged,
	); !slices.Equal(got, []core.Forward{own}) ||
		!strings.Contains(tagged, "\nuser bob\n") {
		t.Errorf("tagged ssh forwards %v, want only %v, with the user's lines", got, own)
	}
}
