package output

import (
	"testing"

	"github.com/orderofdan/redit/internal/core"
)

// The version line names the program, its release or a development build,
// and the commit.
func TestVersion(t *testing.T) {
	t.Parallel()
	checkLines(t, []lineTest{
		{
			"release",
			Version("redit-local", core.Build{Release: "0.1.0", Commit: "0123456789ab"}),
			"Version: redit-local 0.1.0, commit 0123456789ab.",
		},
		{
			"development",
			Version("redit", core.Build{Commit: "0123456789ab"}),
			"Version: redit development build, commit 0123456789ab.",
		},
		{
			"changed",
			Version("redit", core.Build{Commit: "0123456789ab", Modified: true}),
			"Version: redit development build, commit 0123456789ab with uncommitted changes.",
		},
		{
			"unknown",
			Version("redit-local", core.Build{}),
			"Version: redit-local development build.",
		},
	})
}
