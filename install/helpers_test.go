//go:build linux || darwin || windows

// Package install tests the install scripts each release publishes
// (decision 0018), running them with the test binary as curl, which serves
// the files of a fake release from a temporary folder.
package install

import (
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/orderofdan/redit/internal/core"
)

// releaseURL is where the scripts download from.
const releaseURL = "https://github.com/orderofdan/redit/releases/latest/download/"

// releaseEnv names the folder whose files the fake curl serves; set, it makes
// the test binary act as curl.
const releaseEnv = "REDIT_TEST_RELEASE"

// newProgram is the content of the program a fake release holds.
const newProgram = "the new redit-local"

func TestMain(m *testing.M) {
	if dir := os.Getenv(releaseEnv); dir != "" {
		os.Exit(fakeCurl(dir, os.Args[1:]))
	}
	os.Exit(m.Run())
}

// fakeCurl does what curl -fsSL --proto =https --tlsv1.2 -o FILE URL does against a release: it writes
// the file dir holds under the URL's last element to FILE, or exits 22, as
// curl does for a 404, when dir has none. A URL outside the release fails as
// a name that does not resolve would.
func fakeCurl(dir string, args []string) int {
	flags := []string{"-fsSL", "--proto", "=https", "--tlsv1.2", "-o"}
	if len(args) != len(flags)+2 || !slices.Equal(args[:len(flags)], flags) {
		fmt.Fprintln(os.Stderr, "fake curl: unexpected arguments:", args)
		return 2
	}
	url := args[len(args)-1]
	if !strings.HasPrefix(url, releaseURL) {
		fmt.Fprintln(os.Stderr, "curl: (6) Could not resolve host")
		return 6
	}
	//nolint:gosec // G304: the test's own folder.
	data, err := os.ReadFile(filepath.Join(dir, path.Base(url)))
	if err != nil {
		fmt.Fprintln(os.Stderr, "curl: (22) The requested URL returned error: 404")
		return 22
	}
	//nolint:gosec // G306: a file in the test's own folder.
	if err := os.WriteFile(args[len(args)-2], data, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "curl: (23)", err)
		return 23
	}
	return 0
}

// release is a fake release for this computer: files, the folder the fake
// curl serves, and bin, a folder with the fake curl, to put first on PATH.
type release struct {
	files, bin string
	program    string // the name of this computer's program in a release
}

// newRelease makes a release holding program, this computer's program in
// a release, and a SHA256SUMS that matches it.
func newRelease(t *testing.T) release {
	t.Helper()
	r := release{files: t.TempDir(), bin: t.TempDir(), program: program}
	r.put(t, r.program, newProgram)
	r.put(t, "SHA256SUMS", core.Sum([]byte("other"))+"  redit-local-other\n"+
		core.Sum([]byte(newProgram))+"  "+r.program+"\n")
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(self) //nolint:gosec // G304: the test binary.
	if err != nil {
		t.Fatal(err)
	}
	//nolint:gosec // G306: the fake curl must be executable.
	if err := os.WriteFile(
		filepath.Join(r.bin, curl),
		data,
		0o755,
	); err != nil {
		t.Fatal(err)
	}
	return r
}

// put writes a file of the release, or removes it when content is empty.
func (r release) put(t *testing.T, name, content string) {
	t.Helper()
	file := filepath.Join(r.files, name)
	if content == "" {
		if err := os.Remove(file); err != nil {
			t.Fatal(err)
		}
		return
	}
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// run runs a script's command with the fake curl first on PATH and env added,
// and says its output, with Windows' line ends made plain.
func (r release) run(t *testing.T, cmd *exec.Cmd, env ...string) (string, error) {
	t.Helper()
	// A proxy that answers nothing, so a real curl found by mistake fails
	// rather than reach the network.
	noNetwork := "http://127.0.0.1:9"
	cmd.Env = append(os.Environ(), releaseEnv+"="+r.files,
		"PATH="+r.bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"https_proxy="+noNetwork, "HTTPS_PROXY="+noNetwork,
		// Under -cover the fake curl writes coverage data as it exits; a
		// folder for each run keeps parallel runs from racing on one file.
		"GOCOVERDIR="+t.TempDir())
	cmd.Env = append(cmd.Env, env...)
	out, err := cmd.CombinedOutput()
	return strings.ReplaceAll(string(out), "\r\n", "\n"), err
}

// installed checks that file holds the release's program, or, when want is
// empty, that there is no file.
func installed(t *testing.T, file, want string) {
	t.Helper()
	data, err := os.ReadFile(file) //nolint:gosec // G304: the test's own folder.
	if want == "" {
		if err == nil {
			t.Errorf("%s was installed", file)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != want {
		t.Errorf("%s holds %q, want %q", file, data, want)
	}
}

// empty checks that dir holds nothing but the names given, so the scripts
// left nothing behind in it.
func empty(t *testing.T, dir string, keep ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !slices.Contains(keep, e.Name()) {
			t.Errorf("the script left %s in %s", e.Name(), dir)
		}
	}
}

// failure is a release a script must install nothing from: one of its
// files changed, or removed when content is empty, and what the script says.
type failure struct {
	name, file, content, want string
}

// failures are the releases both scripts must install nothing from: a
// download that fails, or a program that does not match SHA256SUMS.
func failures() []failure {
	notFound := "curl: (22) The requested URL returned error: 404\n"
	changed := "Problem: " + program + " does not match SHA256SUMS, so nothing was installed. Run this again.\n"
	return []failure{
		{
			name: "no program", file: program,
			want: notFound + "Problem: downloading " + program +
				" failed. Check the connection and run this again.\n",
		},
		{
			name: "no SHA256SUMS", file: "SHA256SUMS",
			want: notFound +
				"Problem: downloading SHA256SUMS failed. Check the connection and run this again.\n",
		},
		{name: "changed", file: program, content: "something else", want: changed},
		{
			name:    "not in SHA256SUMS",
			file:    "SHA256SUMS",
			content: "abc  redit-local-other\n",
			want:    changed,
		},
	}
}

// readScript is an install script as the repo holds it.
func readScript(t *testing.T, name string) []byte {
	t.Helper()
	script, err := os.ReadFile(name) //nolint:gosec // G304: the repo's own script.
	if err != nil {
		t.Fatal(err)
	}
	return script
}

// The README's install lines fetch the scripts from where they download the
// programs, and the scripts are ASCII, since irm decodes a file GitHub serves
// without a character set as Latin-1 in Windows PowerShell (RD-5.7).
func TestScripts(t *testing.T) {
	t.Parallel()
	readme, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		"irm " + releaseURL + "install.ps1 | iex\n",
		"curl -fsSL " + releaseURL + "install.sh | sh\n",
	} {
		if !strings.Contains(string(readme), line) {
			t.Errorf("README.md does not have %q", line)
		}
	}
	for _, name := range []string{"install.sh", "install.ps1"} {
		script := readScript(t, name)
		if i := slices.IndexFunc(script, func(b byte) bool { return b > 0x7e }); i >= 0 {
			t.Errorf("%s has a byte that is not ASCII at %d", name, i)
		}
		if !strings.Contains(string(script), releaseURL[:len(releaseURL)-1]+"\n") &&
			!strings.Contains(string(script), releaseURL[:len(releaseURL)-1]+"'\n") {
			t.Errorf("%s does not download from %s", name, releaseURL)
		}
	}
}
