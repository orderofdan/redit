//go:build linux || darwin

package install

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// curl is the fake curl's name.
const curl = "curl"

// program is this computer's program in a release.
const program = "redit-local-" + runtime.GOOS + "-" + runtime.GOARCH

// after is what the PATH advice says to do once the line is added: a
// terminal on Linux starts no login shell, so the change counts from the next
// login there.
var after = map[string]string{"linux": "log out and in again", "darwin": "open a new Terminal window"}[runtime.GOOS]

// tools are the programs install.sh runs, besides curl and a checksum tool.
var tools = []string{
	"uname",
	"mktemp",
	"rm",
	"cut",
	"awk",
	"mkdir",
	"cp",
	"chmod",
	"mv",
	"grep",
	"sysctl",
}

// shellRun is how a test runs install.sh.
type shellRun struct {
	home       string
	shell      string // the user's shell, by name
	hasher     string // the checksum tool on PATH: sha256sum, shasum or none
	pathHasBin bool   // whether ~/.local/bin is on PATH
	script     []byte // what sh reads, when not install.sh as it is
}

// shell runs install.sh as curl ... | sh does, reading it from a pipe, with
// only the tools it needs on PATH; it says the output and the error.
func (r release) shell(t *testing.T, s shellRun) (string, error) {
	t.Helper()
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Fatal(err)
	}
	if s.script == nil {
		s.script = readScript(t, "install.sh")
	}
	if s.hasher == "" {
		s.hasher = "sha256sum"
		if _, err := exec.LookPath(s.hasher); err != nil {
			s.hasher = "shasum"
		}
	}
	path := r.bin + ":" + toolsOnly(t, s.hasher)
	if s.pathHasBin {
		path += ":" + filepath.Join(s.home, ".local", "bin")
	}
	tmp := t.TempDir()
	defer empty(t, tmp)
	cmd := exec.CommandContext(t.Context(), sh) //nolint:gosec // G204: the system's sh.
	// Not an *os.File, so sh reads from a pipe, as from curl.
	cmd.Stdin = bytes.NewReader(s.script)
	return r.run(t, cmd, "HOME="+s.home, "TMPDIR="+tmp, "SHELL=/bin/"+s.shell, "PATH="+path)
}

// toolsOnly is a folder with links to the tools install.sh runs and to
// hasher, unless it is none.
func toolsOnly(t *testing.T, hasher string) string {
	t.Helper()
	dir := t.TempDir()
	names := tools
	if hasher != "none" {
		names = append([]string{hasher}, tools...)
	}
	for _, name := range names {
		file, err := exec.LookPath(name)
		if err != nil {
			if name == "sysctl" {
				continue // only macOS needs it
			}
			t.Skipf("%s is not on this computer", name)
		}
		if err := os.Symlink(file, filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// putFiles writes files, by their paths under home.
func putFiles(t *testing.T, home string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		file := filepath.Join(home, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// advice is what install.sh says when ~/.local/bin is not on PATH and
// profile does not add it.
func advice(profile string) string {
	return "Next: ~/.local/bin is not on your PATH. Run this line, then " + after + ":\n" +
		"echo 'export PATH=\"$HOME/.local/bin:$PATH\"' >> ~/" + profile + "\n"
}

// install.sh installs this computer's program into ~/.local/bin, over an
// earlier one, with either checksum tool, and says how to put the folder on
// PATH in the startup file the user's login shell reads (RD-5.7).
func TestShellInstalls(t *testing.T) {
	t.Parallel()
	bashDefault := ".profile"
	if runtime.GOOS == "darwin" {
		bashDefault = ".bash_profile"
	}
	tests := []struct {
		name   string
		run    shellRun
		files  map[string]string // in HOME
		advice string
	}{
		{name: "on PATH", run: shellRun{shell: "zsh", pathHasBin: true}},
		{name: "zsh", run: shellRun{shell: "zsh"}, advice: advice(".zprofile")},
		{name: "bash", run: shellRun{shell: "bash"}, advice: advice(bashDefault)},
		{
			name: "bash_profile", run: shellRun{shell: "bash"},
			files:  map[string]string{".bash_profile": "x", ".profile": "x"},
			advice: advice(".bash_profile"),
		},
		{
			name: "bash_login", run: shellRun{shell: "bash"},
			files:  map[string]string{".bash_login": "x", ".profile": "x"},
			advice: advice(".bash_login"),
		},
		{
			name: "profile", run: shellRun{shell: "bash"},
			files: map[string]string{".profile": "x"}, advice: advice(".profile"),
		},
		{
			name: "Debian's profile", run: shellRun{shell: "bash"},
			files: map[string]string{".profile": "PATH=\"$HOME/.local/bin:$PATH\"\n"},
			advice: "Next: ~/.profile mentions ~/.local/bin in PATH. Please " + after +
				" and check with command -v redit-local.\n",
		},
		{
			name: "commented PATH", run: shellRun{shell: "bash"},
			files:  map[string]string{".profile": "  # export PATH=$HOME/.local/bin:$PATH\n"},
			advice: advice(".profile"),
		},
		{name: "sha256sum", run: shellRun{shell: "zsh", hasher: "sha256sum", pathHasBin: true}},
		{name: "shasum", run: shellRun{shell: "zsh", hasher: "shasum", pathHasBin: true}},
		{
			name: "over an earlier one", run: shellRun{shell: "zsh", pathHasBin: true},
			files: map[string]string{".local/bin/redit-local": "the old redit-local"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newRelease(t)
			tt.run.home = t.TempDir()
			putFiles(t, tt.run.home, tt.files)
			out, err := r.shell(t, tt.run)
			bin := filepath.Join(tt.run.home, ".local", "bin")
			want := "Installed: " + bin + "/redit-local.\n" + tt.advice
			if err != nil || out != want {
				t.Fatalf("install.sh said %q, %v, want %q", out, err, want)
			}
			installed(t, filepath.Join(bin, "redit-local"), newProgram)
			info, err := os.Stat(filepath.Join(bin, "redit-local"))
			if err != nil || info.Mode().Perm() != 0o755 {
				t.Errorf("redit-local: %v, %v, want mode 0755", info, err)
			}
			empty(t, bin, "redit-local")
		})
	}
}

func TestShellDestinationFolder(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	dir := filepath.Join(home, ".local", "bin", "redit-local")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	out, err := newRelease(t).shell(t, shellRun{home: home, shell: "bash"})
	if err == nil || !strings.Contains(out, dir+" is a folder") ||
		strings.Contains(out, "Installed:") {
		t.Fatalf("install.sh said %q, %v", out, err)
	}
	empty(t, dir)
}

// fakeUname is a uname that says the system and processor given.
func fakeUname(system, processor string) string {
	return "#!/bin/sh\ncase $1 in -s) echo " + system + " ;; -m) echo " + processor + " ;; esac\n"
}

// shellFailure is a run of install.sh that must install nothing.
type shellFailure struct {
	failure
	run      shellRun
	fakes    map[string]string // programs put first on PATH, by name, as scripts
	files    map[string]string // in HOME
	toolSays bool              // whether a tool says why first, in words of its own
}

// install.sh installs nothing, and leaves nothing behind, when a download
// fails, the program does not match SHA256SUMS, there is no build for this
// computer, no checksum tool, no temporary folder or no way to write
// ~/.local/bin (RD-5.7).
func TestShellInstallsNothing(t *testing.T) {
	t.Parallel()
	tests := []shellFailure{
		{
			name: "another system",
			want: "Problem: there is no redit-local for FreeBSD. " +
				"Releases are for Windows, macOS and Linux.\n",
			fakes: map[string]string{"uname": fakeUname("FreeBSD", "amd64")},
		},
		{
			name: "another processor",
			want: "Problem: there is no redit-local for this " +
				"processor, mips. Releases are for x86_64 and arm64.\n",
			fakes: map[string]string{"uname": fakeUname("Linux", "mips")},
		},
		{
			name: "no checksum tool",
			want: "Problem: checking the download needs sha256sum " +
				"or shasum, and this computer has neither. Install one, then run this again.\n",
			run: shellRun{hasher: "none"},
		},
		{
			name: "no temporary folder",
			want: "Problem: making a temporary folder failed. " +
				"Check that TMPDIR, or /tmp, is a folder you can write to, then run this again.\n",
			// macOS's mktemp makes its folder elsewhere when TMPDIR is
			// not one, so a mktemp that fails stands in.
			fakes: map[string]string{
				"mktemp": "#!/bin/sh\necho 'mktemp: no space left' >&2\nexit 1\n",
			},
			toolSays: true,
		},
		{
			name: "cannot write",
			want: "Problem: installing HOME/.local/bin/redit-local " +
				"failed. Check that you can write to HOME/.local/bin, then run this again.\n",
			files:    map[string]string{".local": "a file, not a folder"},
			toolSays: true,
		},
	}
	for _, f := range failures() {
		tests = append(tests, shellFailure{failure: f})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tt.check(t)
		})
	}
}

// check runs install.sh for the failure and checks that it failed with the
// line wanted and left HOME as it was.
func (tt shellFailure) check(t *testing.T) {
	t.Helper()
	r := newRelease(t)
	if tt.file != "" {
		r.put(t, tt.file, tt.content)
	}
	for name, script := range tt.fakes {
		//nolint:gosec // G306: a fake program must be executable.
		if err := os.WriteFile(filepath.Join(r.bin, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	tt.run.home, tt.run.shell = t.TempDir(), "zsh"
	putFiles(t, tt.run.home, tt.files)
	out, err := r.shell(t, tt.run)
	want := strings.ReplaceAll(tt.want, "HOME", tt.run.home)
	ok := out == want
	if tt.toolSays {
		ok = strings.HasSuffix(out, "\n"+want)
	}
	if err == nil || !ok {
		t.Errorf("install.sh said %q, %v, want %q and a failure", out, err, want)
	}
	keep := make([]string, 0, len(tt.files))
	for name := range tt.files {
		keep = append(keep, name)
	}
	empty(t, tt.run.home, keep...)
}

// install.sh, cut short on its way, runs nothing: everything is in main,
// which only its last line calls (RD-5.7).
func TestShellCutShort(t *testing.T) {
	t.Parallel()
	script := readScript(t, "install.sh")
	cut := bytes.TrimSuffix(bytes.TrimRight(script, "\n"), []byte("main"))
	if len(cut) == len(script) {
		t.Fatal("install.sh does not end by calling main")
	}
	r := newRelease(t)
	home := t.TempDir()
	out, err := r.shell(t, shellRun{home: home, shell: "zsh", script: cut})
	if err != nil || out != "" {
		t.Errorf("install.sh cut short said %q, %v, want nothing", out, err)
	}
	empty(t, home)
}
