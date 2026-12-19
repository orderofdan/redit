package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The script runs in WSL, so it is tested on Linux only, in CI and through the
// wsl command itself, with a fake curl, uname, apt-get and dpkg, and a small
// archive in place of the Go release. The sha256sum of macOS, for one, reads checksum lines
// differently.
func TestWSLScript(t *testing.T) {
	for _, tool := range []string{"sh", "sha256sum", "tar"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is missing: %v", tool, err)
		}
	}
	tests := []struct {
		name, arch, sum string
		leftover        bool
		aptFails        bool
		wantOK          bool
		want            string
	}{
		{
			name:   "fetched, checked and run",
			arch:   "x86_64",
			wantOK: true,
			want:   "go test -run X GOTOOLCHAIN=local REDIT_TEST_SSHD=",
		},
		{name: "a leftover temporary folder", arch: "x86_64", leftover: true, wantOK: true},
		{
			name: "a wrong checksum", arch: "x86_64", sum: strings.Repeat("0", 64),
			want: "Problem: the Go download did not match its published checksum.",
		},
		{
			name:     "openssh-server not fetched",
			arch:     "x86_64",
			aptFails: true,
			want:     "Problem: apt-get could not fetch openssh-server for the end-to-end tests. Run sudo apt-get update in WSL yourself, then run the command again.",
		},
		{
			name: "an unknown machine",
			arch: "sparc",
			want: "Problem: WSL runs on sparc, and the dev program knows only x86_64 and aarch64.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newScriptWorkspace(t, tt.arch, tt.sum)
			if tt.aptFails {
				t.Setenv("REDIT_TEST_APT_FAILS", "1")
			}
			if tt.leftover {
				for _, stale := range []string{".tools/wsl/go1.99.0-amd64.tmp/stale", ".tools/wsl/openssh.tmp/stale"} {
					writeFile(t, filepath.Join(s.root, filepath.FromSlash(stale)), "x")
				}
			}
			out, err := s.run(t)
			if (err == nil) != tt.wantOK || !strings.Contains(out, tt.want) {
				t.Fatalf(
					"error %v, output %q; want success %v and %q",
					err,
					out,
					tt.wantOK,
					tt.want,
				)
			}
			installed := filepath.Join(
				s.root,
				filepath.FromSlash(".tools/wsl/go1.99.0-amd64/go/bin/go"),
			)
			if _, err := os.Stat(installed); (err == nil) != (tt.wantOK || tt.aptFails) {
				t.Errorf("Go installed: %v, want %v", err == nil, tt.wantOK || tt.aptFails)
			}
			for _, left := range []string{".tools/wsl/go1.99.0-amd64.tmp", ".tools/wsl/openssh.tmp"} {
				if _, err := os.Stat(filepath.Join(s.root, filepath.FromSlash(left))); err == nil {
					t.Errorf("the temporary folder %s was left behind", left)
				}
			}
			if !tt.wantOK {
				return
			}
			s.checkSSHD(t, out)
			before := s.calls(t)
			if _, err := s.run(t); err != nil || s.calls(t) != before {
				t.Errorf("a second run fetched again or failed: %v", err)
			}
		})
	}
}

// scriptWorkspace is a copy of the repo's script with fake tools on PATH.
type scriptWorkspace struct {
	root, bin, log string
}

func newScriptWorkspace(t *testing.T, arch, sum string) scriptWorkspace {
	t.Helper()
	s := scriptWorkspace{root: t.TempDir(), bin: t.TempDir()}
	s.log = filepath.Join(s.bin, "calls.log")
	// A link, not a copy: the script finds its workspace from its own path.
	if err := os.MkdirAll(filepath.Join(s.root, "scripts"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(
		repoFile(t, "scripts", "wsl-test"),
		filepath.Join(s.root, "scripts", "wsl-test"),
	); err != nil {
		t.Fatal(err)
	}
	archive := fakeGoArchive(t)
	if sum == "" {
		digest := sha256.Sum256(archive)
		sum = hex.EncodeToString(digest[:])
	}
	served := t.TempDir()
	writeFile(t, filepath.Join(served, "go1.99.0.linux-amd64.tar.gz"), string(archive))
	writeFile(t, filepath.Join(served, "go1.99.0.linux-amd64.tar.gz.sha256"), sum)
	writeExecutable(t, filepath.Join(s.bin, "uname"), "#!/bin/sh\necho "+arch+"\n")
	writeExecutable(t, filepath.Join(s.bin, "curl"), "#!/bin/sh\necho \"$*\" >> "+s.log+"\n"+
		"out=\nurl=\nwhile [ $# -gt 0 ]; do case $1 in -o) out=$2; shift 2 ;; -*) shift ;; *) url=$1; shift ;; esac; done\n"+
		"src="+served+"/$(basename \"$url\")\n"+
		"if [ -n \"$out\" ]; then cp \"$src\" \"$out\"; else cat \"$src\"; fi\n")
	writeExecutable(
		t,
		filepath.Join(s.bin, "apt-get"),
		"#!/bin/sh\necho apt-get \"$*\" >> "+s.log+"\n"+
			"if [ -n \"${REDIT_TEST_APT_FAILS:-}\" ]; then exit 100; fi\n"+
			"for p in openssh-server libwrap0; do echo \"$p\" > \"${p}_1_amd64.deb\"; done\n",
	)
	writeExecutable(t, filepath.Join(s.bin, "dpkg"), "#!/bin/sh\n"+
		"mkdir -p \"$3/usr/sbin\" && cat \"$2\" >> \"$3/usr/sbin/sshd\"\n")
	return s
}

// checkSSHD checks the unpacked packages and the wrapper that runs sshd with
// their library, which the tests find through REDIT_TEST_SSHD.
func (s scriptWorkspace) checkSSHD(t *testing.T, out string) {
	t.Helper()
	dir := filepath.Join(s.root, filepath.FromSlash(".tools/wsl/openssh"))
	wrapper := filepath.Join(dir, "sshd")
	if !strings.Contains(out, "REDIT_TEST_SSHD="+wrapper+"\n") {
		t.Errorf("the tests were not given the wrapper: %q", out)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close() //nolint:errcheck // only read.
	unpacked, _ := root.ReadFile("root/usr/sbin/sshd")
	script, _ := root.ReadFile("sshd")
	want := "#!/bin/sh\ndir=$(dirname \"$0\")\n" +
		"LD_LIBRARY_PATH=\"$dir/root/usr/lib/x86_64-linux-gnu\" exec \"$dir/root/usr/sbin/sshd\" \"$@\"\n"
	if string(unpacked) != "libwrap0\nopenssh-server\n" || string(script) != want {
		t.Errorf("unpacked %q, wrapper %q, want %q", unpacked, script, want)
	}
}

func (s scriptWorkspace) run(t *testing.T) (string, error) {
	t.Helper()
	script := filepath.Join(s.root, "scripts", "wsl-test")
	//nolint:gosec // G204: runs the repo's own script.
	cmd := exec.CommandContext(t.Context(), "sh", script, "go1.99.0", "-run", "X")
	cmd.Env = append(os.Environ(), "PATH="+s.bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// calls counts the fetches with curl and apt-get.
func (s scriptWorkspace) calls(t *testing.T) int {
	t.Helper()
	data, err := os.ReadFile(s.log)
	if err != nil {
		return 0
	}
	return strings.Count(string(data), "\n")
}

// fakeGoArchive is a tar.gz with go/bin/go, a script that prints its arguments,
// GOTOOLCHAIN and REDIT_TEST_SSHD.
func fakeGoArchive(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	body := "#!/bin/sh\necho go \"$@\" GOTOOLCHAIN=$GOTOOLCHAIN REDIT_TEST_SSHD=$REDIT_TEST_SSHD\n"
	for _, h := range []*tar.Header{
		{Name: "go/", Typeflag: tar.TypeDir, Mode: 0o755},
		{Name: "go/bin/", Typeflag: tar.TypeDir, Mode: 0o755},
		{Name: "go/bin/go", Typeflag: tar.TypeReg, Mode: 0o755, Size: int64(len(body))},
	} {
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := tw.Write([]byte(body)); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func writeExecutable(t *testing.T, name, content string) {
	t.Helper()
	writeFile(t, name, content)
	const runnable = 0o700                           // a test's fake tool must run
	if err := os.Chmod(name, runnable); err != nil { //nolint:gosec // G302: see runnable.
		t.Fatal(err)
	}
}
