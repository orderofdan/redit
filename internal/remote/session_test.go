package remote

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/orderofdan/redit/internal/output"
)

// Problems found before any connection: the command line, and a file that
// cannot be edited. Nothing is sent and the status is 1.
func TestEditRefusesBeforeConnecting(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	file := writeTestFile(t, "a\x00b")
	missing := filepath.Join(folder, "missing")
	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			"no file",
			nil,
			"Problem: no file was named. Run redit with the file to edit, for example: redit /etc/hosts",
		},
		{"two files", []string{"a", "b"}, output.OneFileOnly()},
		{"missing", []string{missing}, output.Missing(missing)},
		{"a folder", []string{folder}, output.Folder(folder)},
		{
			"not text",
			[]string{file},
			"Problem: hosts has a NUL byte, so it is not a text file. redit edits text files only.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var errs bytes.Buffer
			ed := Editor{Places: Places{SocketDirs: []string{t.TempDir()}}, Errors: &errs}
			if status := ed.Edit(
				context.Background(),
				tt.args,
			); status != 1 ||
				errs.String() != tt.want+"\n" {
				t.Errorf("status %d, problems %q; want %q", status, errs.String(), tt.want)
			}
		})
	}
}
