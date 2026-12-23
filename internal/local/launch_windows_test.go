package local

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/orderofdan/redit/internal/output"
)

// processSession is 0: the fake editor's session is checked on Unix only.
func processSession() int {
	return 0
}

func TestProgramName(t *testing.T) {
	t.Parallel()
	for program, want := range map[string]string{
		`C:\Tools\MyEditor.exe`: "MyEditor", `C:\x\NOTEPAD.EXE`: "NOTEPAD", "edit.com": "edit", "org.gnome.TextEditor": "org.gnome.TextEditor",
	} {
		t.Run(program, func(t *testing.T) {
			t.Parallel()
			if got := programName(program); got != want {
				t.Errorf("programName(%q) = %q, want %q", program, got, want)
			}
		})
	}
}

// Every way of naming a batch file is refused before it runs: its full path,
// another case, a bare name found on PATH, a full or relative path without
// the extension, and a trailing dot Windows drops.
func TestStartBatchFile(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"edit.cmd", "other.BAT"} {
		if err := os.WriteFile(
			filepath.Join(dir, name),
			[]byte("@echo off\r\n"),
			0o600,
		); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	t.Chdir(filepath.Dir(dir))
	tests := []struct{ name, program string }{
		{"full path", filepath.Join(dir, "edit.cmd")},
		{"upper case", filepath.Join(dir, "other.BAT")},
		{"bare name on PATH", "edit"},
		{"full path without extension", filepath.Join(dir, "edit")},
		{"relative path without extension", filepath.Join(filepath.Base(dir), "edit")},
		{"trailing dot", filepath.Join(dir, "edit.cmd.")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wait, err := EditorRule{
				Display: "Edit",
				Program: tt.program,
			}.Start(
				[]string{"a&b.txt"},
				false,
			)
			if wait != nil {
				_ = wait()
			}
			launchErr, ok := errors.AsType[*LaunchError](err)
			if !ok || !errors.Is(err, errNotProgram) {
				t.Fatalf("error %v, want errNotProgram", err)
			}
			if lower := strings.ToLower(
				strings.TrimRight(launchErr.Program, "."),
			); !strings.HasSuffix(
				lower,
				".cmd",
			) &&
				!strings.HasSuffix(lower, ".bat") {
				t.Errorf("the problem names %s, not the batch file found", launchErr.Program)
			}
		})
	}
}

func TestStartsDirectly(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name, program string
		want          bool
	}{
		{"exe", `C:\a\code.exe`, true},
		{"com", `C:\a\x.COM`, true},
		{"exe with a trailing dot", `C:\a\notepad.exe.`, true},
		{"cmd", `C:\a\code.cmd`, false},
		{"bat in upper case", "x.Bat", false},
		{"cmd with trailing dots and spaces", `C:\a\code.cmd. .`, false},
		{"script", `C:\a\edit.vbs`, false},
		{"no extension", `C:\a\cmd`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := startsDirectly(tt.program); got != tt.want {
				t.Errorf("startsDirectly(%q) = %v", tt.program, got)
			}
		})
	}
}

// A file without an extension, which Windows does not start, is said as such,
// though Go reports it as not found.
func TestLocateNoExtension(t *testing.T) {
	t.Parallel()
	bare := filepath.Join(t.TempDir(), "editor")
	writeFiles(t, map[string]string{bare: "not a program"})
	_, err := EditorRule{Display: "Edit", Program: bare}.Locate()
	if launchErr, ok := errors.AsType[*LaunchError](err); !ok ||
		launchErr.Problem("s.toml") != output.EditorNotProgram(bare, "s.toml") {
		t.Errorf("a file without an extension: %v", err)
	}
}

// A drive letter's colon is the volume's, not one that hides a line.
func TestColonAfterDrive(t *testing.T) {
	t.Parallel()
	if colonAfterVolume(`C:\Users\u\x.conf`) || !colonAfterVolume(`C:\Users\u\x:5`) {
		t.Error("a drive letter's colon was taken for one after the volume, or the other way")
	}
}
