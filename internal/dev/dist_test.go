package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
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
		f.calls = distCommands("d", tt.goos, tt.goarch)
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
		if ok := dist(t.Context(), e, dir, "", ""); ok == fail || buf.String() != want {
			t.Errorf("fail %v: ok %v, output %q, want %q", fail, ok, buf, want)
		}
		if entries, _ := os.ReadDir(dir); len(entries) != 0 {
			t.Errorf("fail %v: left %v", fail, entries)
		}
	}
}

func TestDistArguments(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"darwin"}, {"darwin/"}, {"/arm64"}, {"a/b", "c/d"}} {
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
