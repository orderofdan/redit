package remote

import (
	"strings"
	"testing"
)

// redit --version, as the one argument, says which build it is; anything
// else is left to the argument rules, which refuse --version beside files.
func TestSayVersion(t *testing.T) {
	t.Parallel()
	var out strings.Builder
	status, asked := sayVersion([]string{"--version"}, &out)
	said := out.String()
	if !asked || status != exitOK || !strings.HasPrefix(said, "Version: redit ") ||
		strings.Count(said, "\n") != 1 {
		t.Errorf("asked %v, status %d, said %q; want one version line", asked, status, said)
	}
	for _, args := range [][]string{nil, {"file"}, {"--version", "file"}, {"file", "--version"}, {"./--version"}} {
		out.Reset()
		if _, asked := sayVersion(args, &out); asked || out.Len() != 0 {
			t.Errorf("%q: taken as asking the version", args)
		}
	}
}
