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
	"slices"
	"strings"
	"testing"
)

func TestWSL(t *testing.T) {
	if !wslAvailable {
		e, buf := testEnv(&fakeRunner{})
		if status := run(
			t.Context(),
			[]string{"wsl"},
			e,
		); status != 1 ||
			buf.String() != msgNoWSL+"\n" {
			t.Errorf("status %d, output %q", status, buf)
		}
		return
	}
	root, err := workingFolder()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"every package", nil, "./..."},
		{
			"arguments given",
			[]string{"-run", "TestX", "./internal/core"},
			"-run TestX ./internal/core",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &fakeRunner{respond: func(c command) ([]byte, error) {
				if c.args[0] == "wsl.exe" {
					return []byte("ok  \tgithub.com/orderofdan/redit/internal/core\t1.1s\n"), nil
				}
				return goodRepo(c)
			}}
			e, buf := testEnv(r)
			if status := run(t.Context(), append([]string{"wsl"}, tt.args...), e); status != 0 {
				t.Fatalf("status %d, output %s", status, buf)
			}
			want := []string{
				"go mod edit -json go.mod",
				"WSL_UTF8=1 wsl.exe --cd " + root + " --exec sh scripts/wsl-test go1.27.5 -race -count=1 " + tt.want,
			}
			if got := r.lines(); !slices.Equal(got, want) {
				t.Errorf("commands:\n%q\nwant:\n%q", got, want)
			}
			wantOutput := []string{
				"Checking: the tests in WSL with go1.27.5, which takes a few minutes the first time.",
				"ok  \tgithub.com/orderofdan/redit/internal/core\t1.1s",
				"OK: the tests in WSL.",
			}
			if got := outputLines(buf); !slices.Equal(got, wantOutput) {
				t.Errorf("output:\n%q\nwant:\n%q", got, wantOutput)
			}
		})
	}
}

func TestWSLFailures(t *testing.T) {
	if !wslAvailable {
		t.Skip("the wsl command runs on Windows only")
	}
	root, err := workingFolder()
	if err != nil {
		t.Fatal(err)
	}
	checking := "Checking: the tests in WSL with go1.27.5, which takes a few minutes the first time.\n"
	tests := []struct {
		name    string
		respond func(command) ([]byte, error)
		missing bool
		want    string
	}{
		{
			name:    "no toolchain line",
			respond: modFileAnswer("go.mod", `{"Go":"1.27.0"}`, goodRepo),
			want: "Problem: the tests in WSL failed.\n" +
				"go.mod has no toolchain line, so the wsl command does not know which Go to fetch; " +
				"add one with go get toolchain@go1.27.5\n",
		},
		{
			name:    "a toolchain that is not a release",
			respond: modFileAnswer("go.mod", `{"Toolchain":"go1.27/../../x"}`, goodRepo),
			want: "Problem: the tests in WSL failed.\n" +
				"go.mod's toolchain line names go1.27/../../x, which is not a Go release the wsl command can fetch\n",
		},
		{
			name:    "WSL missing",
			missing: true,
			want: "Problem: WSL is not installed. Install it with wsl --install, " +
				"then run go run ./internal/dev wsl again.\n",
		},
		{
			name:    "a test fails",
			respond: failOn("wsl.exe", "--- FAIL: TestX", goodRepo),
			want: checking + "Problem: the tests in WSL failed.\n" +
				"wsl --cd " + root + " --exec sh scripts/wsl-test go1.27.5 -race -count=1 ./...: " +
				"exit status 1\n--- FAIL: TestX\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &fakeRunner{respond: tt.respond, missing: map[string]bool{"wsl.exe": tt.missing}}
			e, buf := testEnv(r)
			if status := run(
				t.Context(),
				[]string{"wsl"},
				e,
			); status != 1 ||
				buf.String() != tt.want {
				t.Errorf("status %d, output:\n%s\nwant:\n%s", status, buf, tt.want)
			}
		})
	}
}

// The script runs in WSL, so it is tested on Linux, in CI and through the wsl
// command itself, with a fake curl and uname, and a small archive in place of
// the Go release.
func TestWSLScript(t *testing.T) {
	if wslAvailable {
		t.Skip("scripts/wsl-test runs in WSL; go run ./internal/dev wsl runs this test there")
	}
	for _, tool := range []string{"sh", "sha256sum", "tar"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is missing: %v", tool, err)
		}
	}
	tests := []struct {
		name, arch, sum string
		leftover        bool
		wantOK          bool
		want            string
	}{
		{
			name:   "fetched, checked and run",
			arch:   "x86_64",
			wantOK: true,
			want:   "go test -run X GOTOOLCHAIN=local",
		},
		{name: "a leftover temporary folder", arch: "x86_64", leftover: true, wantOK: true},
		{
			name: "a wrong checksum", arch: "x86_64", sum: strings.Repeat("0", 64),
			want: "Problem: the Go download did not match its published checksum.",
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
			if tt.leftover {
				writeFile(
					t,
					filepath.Join(
						s.root,
						filepath.FromSlash(".tools/wsl/go1.99.0-amd64.tmp/stale"),
					),
					"x",
				)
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
			if _, err := os.Stat(installed); (err == nil) != tt.wantOK {
				t.Errorf("Go installed: %v, want %v", err == nil, tt.wantOK)
			}
			if _, err := os.Stat(
				filepath.Join(s.root, filepath.FromSlash(".tools/wsl/go1.99.0-amd64.tmp")),
			); err == nil {
				t.Error("the temporary folder was left behind")
			}
			if !tt.wantOK {
				return
			}
			before := s.curlCalls(t)
			if _, err := s.run(t); err != nil || s.curlCalls(t) != before {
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
	s.log = filepath.Join(s.bin, "curl.log")
	script, err := os.ReadFile(repoFile(t, "scripts", "wsl-test"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(s.root, "scripts", "wsl-test"), string(script))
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
	return s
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

func (s scriptWorkspace) curlCalls(t *testing.T) int {
	t.Helper()
	data, err := os.ReadFile(s.log)
	if err != nil {
		return 0
	}
	return strings.Count(string(data), "\n")
}

// fakeGoArchive is a tar.gz with go/bin/go, a script that prints its arguments
// and GOTOOLCHAIN.
func fakeGoArchive(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	body := "#!/bin/sh\necho go \"$@\" GOTOOLCHAIN=$GOTOOLCHAIN\n"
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
