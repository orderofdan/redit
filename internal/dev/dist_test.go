package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/orderofdan/redit/internal/core"
)

// dist builds redit for both Linux processors at their oldest level into the
// folder redit-local embeds, then redit-local, for this computer or a target
// given as GOOS/GOARCH.
func TestDistCommands(t *testing.T) {
	t.Parallel()
	redit := func(arch string) string {
		return "GOFLAGS= CGO_ENABLED=0 GOOS=linux GOARCH=" + arch + " GOAMD64=v1 GOARM64=v8.0 go build -trimpath " +
			"-ldflags=-s -w -o " + filepath.Join(
			"d",
			"redit-linux-"+arch,
		) + " ./cmd/redit"
	}
	tests := []struct{ goos, goarch, local string }{
		{
			"",
			"",
			"GOFLAGS= CGO_ENABLED=0 go build -trimpath -ldflags=-s -w -o dist/ ./cmd/redit-local",
		},
		{
			"darwin",
			"arm64",
			"GOFLAGS= CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags=-s -w -o " +
				filepath.Join(
					"dist",
					"redit-local-darwin-arm64",
				) + " ./cmd/redit-local",
		},
		{
			"windows",
			"amd64",
			"GOFLAGS= CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags=-s -w -o " +
				filepath.Join(
					"dist",
					"redit-local-windows-amd64.exe",
				) + " ./cmd/redit-local",
		},
	}
	for _, tt := range tests {
		f := &fakeRunner{}
		f.calls = distCommands("d", "dist", []target{{tt.goos, tt.goarch}})
		if want := []string{
			redit("amd64"),
			redit("arm64"),
			tt.local,
		}; !slices.Equal(
			f.lines(),
			want,
		) {
			t.Errorf("%s/%s: commands\n%q\nwant\n%q", tt.goos, tt.goarch, f.lines(), want)
		}
	}
}

// dist removes the redit it built, after success and after failure, and any
// left from before, so no other build embeds an old one.
func TestDistRemovesPrograms(t *testing.T) {
	t.Parallel()
	for _, fail := range []bool{false, true} {
		dir := t.TempDir()
		old := filepath.Join(dir, "redit-linux-amd64")
		if err := os.WriteFile(old, []byte("old"), 0o600); err != nil {
			t.Fatal(err)
		}
		builds := 0
		f := &fakeRunner{respond: func(c command) ([]byte, error) {
			if _, err := os.Stat(old); err == nil && builds == 0 {
				t.Error("the old redit was still there when the build began")
			}
			builds++
			if c.args[len(c.args)-1] == "./cmd/redit" {
				_ = os.WriteFile(c.args[len(c.args)-2], []byte("new"), 0o600)
			}
			if fail {
				return []byte("no go"), errors.New("exit 1")
			}
			return nil, nil
		}}
		e, buf := testEnv(f)
		want := msgDistDone + "\n"
		if fail {
			want = msgFailed("the build") + "\nexit 1\n"
		}
		if ok := dist(
			t.Context(),
			e,
			dir,
			t.TempDir(),
			[]target{{}},
		); ok == fail ||
			buf.String() != want {
			t.Errorf("fail %v: ok %v, output %q, want %q", fail, ok, buf, want)
		}
		if entries, _ := os.ReadDir(dir); len(entries) != 0 {
			t.Errorf("fail %v: left %v", fail, entries)
		}
	}
}

func TestDistArguments(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"darwin"}, {"darwin/"}, {"/arm64"}, {"a/b", "c/d"}, {"all", "x"}} {
		e, buf := testEnv(&fakeRunner{})
		if status := run(
			t.Context(),
			append([]string{"dist"}, args...),
			e,
		); status != 1 ||
			buf.String() != msgUsage+"\n" {
			t.Errorf("dist %q: status %d, output %q", args, status, buf)
		}
	}
}

// dist all builds redit once, then redit-local for each release target under
// its own name, with that target's system and processor.
func TestDistAllCommands(t *testing.T) {
	t.Parallel()
	f := &fakeRunner{calls: distCommands("d", "out", releaseTargets)}
	want := []string{
		"GOFLAGS= CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 GOARM64=v8.0 go build -trimpath -ldflags=-s -w -o " +
			filepath.Join(
				"d",
				"redit-linux-amd64",
			) + " ./cmd/redit",
		"GOFLAGS= CGO_ENABLED=0 GOOS=linux GOARCH=arm64 GOAMD64=v1 GOARM64=v8.0 go build -trimpath -ldflags=-s -w -o " +
			filepath.Join(
				"d",
				"redit-linux-arm64",
			) + " ./cmd/redit",
	}
	for _, name := range []string{
		"windows-amd64.exe", "windows-arm64.exe", "darwin-amd64", "darwin-arm64", "linux-amd64", "linux-arm64",
	} {
		goos, arch, _ := strings.Cut(strings.TrimSuffix(name, ".exe"), "-")
		want = append(want, "GOFLAGS= CGO_ENABLED=0 GOOS="+goos+" GOARCH="+arch+
			" go build -trimpath -ldflags=-s -w -o "+filepath.Join("out", "redit-local-"+name)+" ./cmd/redit-local")
	}
	if got := f.lines(); !slices.Equal(got, want) {
		t.Errorf("commands\n%q\nwant\n%q", got, want)
	}
}

// dist all removes an earlier SHA256SUMS before it builds, writes a new one
// after, and says so; when a program is missing it says the checksums failed
// and leaves none.
func TestDistAll(t *testing.T) {
	t.Parallel()
	for _, missing := range []bool{false, true} {
		out := t.TempDir()
		sums := filepath.Join(out, sumsFile)
		if err := os.WriteFile(sums, []byte("old"), 0o600); err != nil {
			t.Fatal(err)
		}
		f := &fakeRunner{respond: func(c command) ([]byte, error) {
			if _, err := os.Stat(sums); err == nil {
				t.Error("the old SHA256SUMS was still there during the build")
			}
			name := c.args[len(c.args)-2]
			if c.args[len(c.args)-1] == "./cmd/redit-local" &&
				(!missing || !strings.HasSuffix(name, "arm64")) {
				_ = os.WriteFile(name, []byte(name), 0o600)
			}
			return nil, nil
		}}
		e, buf := testEnv(f)
		ok := distAll(t.Context(), e, t.TempDir(), out)
		_, err := os.Stat(sums)
		built := msgDistDone + "\n" + msgSumsDone + "\n"
		failed := msgDistDone + "\n" + msgFailed("the checksums") + "\n"
		switch {
		case !missing && (!ok || err != nil || buf.String() != built):
			t.Errorf("built: ok %v, sums %v, output %q", ok, err, buf)
		case missing && (ok || err == nil || !strings.HasPrefix(buf.String(), failed)):
			t.Errorf("missing: ok %v, sums %v, output %q", ok, err, buf)
		}
	}
}

// SHA256SUMS lists each program's checksum, two spaces and its name, sorted
// by name, as sha256sum writes and reads.
func TestWriteSums(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	targets := []target{{"windows", "amd64"}, {"darwin", "arm64"}}
	for _, name := range []string{"redit-local-windows-amd64.exe", "redit-local-darwin-arm64"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := writeSums(dir, targets); err != nil {
		t.Fatal(err)
	}
	sums := filepath.Join(dir, sumsFile)
	got, err := os.ReadFile(sums) //nolint:gosec // G304: the test's own file.
	if err != nil {
		t.Fatal(err)
	}
	want := core.Sum([]byte("redit-local-darwin-arm64")) + "  redit-local-darwin-arm64\n" +
		core.Sum([]byte("redit-local-windows-amd64.exe")) + "  redit-local-windows-amd64.exe\n"
	if string(got) != want {
		t.Errorf("SHA256SUMS %q, want %q", got, want)
	}
	if err := os.Remove(filepath.Join(dir, "redit-local-darwin-arm64")); err != nil {
		t.Fatal(err)
	}
	if writeSums(dir, targets) == nil {
		t.Error("a missing program was not a problem")
	}
}
