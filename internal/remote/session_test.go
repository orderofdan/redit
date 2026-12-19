package remote

import (
	"bytes"
	"context"
	"testing"
)

// A command line without a file is refused before redit connects, with
// status 1.
func TestEditRefusesNoFile(t *testing.T) {
	t.Parallel()
	var errs bytes.Buffer
	ed := Editor{Places: Places{SocketDirs: []string{t.TempDir()}}, Errors: &errs}
	want := "Problem: no file was named. Run redit with the file to edit, for example: redit /etc/hosts\n"
	if status := ed.Edit(context.Background(), nil); status != 1 || errs.String() != want {
		t.Errorf("status %d, problems %q", status, errs.String())
	}
}
