package local

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/orderofdan/redit/internal/proto"
	"github.com/orderofdan/redit/internal/testutil"
)

// mib is a size as the docs say it, failing for one that is not a whole
// number of MiB, which the docs could not say so.
func mib(t *testing.T, n int) string {
	t.Helper()
	if n%(1<<20) != 0 {
		t.Fatalf("%d bytes is not a whole number of MiB", n)
	}
	return fmt.Sprintf("%d MiB", n>>20)
}

// mustSay checks that doc holds each phrase.
func mustSay(t *testing.T, name, doc string, phrases []string) {
	t.Helper()
	for _, want := range phrases {
		if !strings.Contains(doc, want) {
			t.Errorf("%s does not say %q", name, want)
		}
	}
}

// The limits SECURITY.md and DESIGN.md quote in digits are the ones the code
// has, so a limit that changes fails here until the documents say so too;
// redit's own lock wait and timeouts are checked in internal/remote (RD-94).
func TestDocLimits(t *testing.T) {
	t.Parallel()
	file, total := mib(t, proto.MaxFileSize), mib(t, proto.MaxTotalSize)
	days := int(sessionAge / (24 * time.Hour))
	seconds := func(d time.Duration) int { return int(d / time.Second) }
	mustSay(t, "SECURITY.md", testutil.RepoDoc(t, "SECURITY.md"), []string{
		fmt.Sprintf(
			"At most %d files in a session, %s each and %s together.",
			proto.MaxFiles,
			file,
			total,
		),
		fmt.Sprintf("files larger than %s, files larger than %s together", file, total),
		fmt.Sprintf("redit's limits of %s, %s and text only", file, total),
		fmt.Sprintf("At most %d sessions open at once", maxSessions),
		fmt.Sprintf("At most %d sessions beginning in any minute", maxPerMinute),
		fmt.Sprintf("At most %d sessions' files being received", maxOpening),
		fmt.Sprintf("%d seconds for the handshake, after which a connection that goes %d seconds",
			seconds(handshakeTimeout), seconds(openTimeout)),
		fmt.Sprintf(
			"No new sessions while %d folders kept from dropped connections in the last %d days",
			maxDropped,
			days,
		),
		fmt.Sprintf("keep their copies for %d days, up to %d sessions a minute of up to %s each",
			days, maxPerMinute, total),
		fmt.Sprintf("and kept for %d days, then removed", days),
		fmt.Sprintf("outside redit's folder and its %d days", days),
	})
	mustSay(t, "DESIGN.md", testutil.RepoDoc(t, "docs/DESIGN.md"), []string{
		fmt.Sprintf("gives a connection %d seconds for the handshake and %d more",
			seconds(handshakeTimeout), seconds(openTimeout)),
		fmt.Sprintf("once %d such folders from the last %d days", maxDropped, days),
		fmt.Sprintf("at most %d sessions may begin in any minute", maxPerMinute),
		fmt.Sprintf("A kept folder is removed %d days after it was made", days),
		fmt.Sprintf("It opens at most %d files at once", proto.MaxFiles),
		fmt.Sprintf("at most %d sessions at once", maxSessions),
		fmt.Sprintf("files larger than %s together", total),
		"larger than " + file,
		fmt.Sprintf("such as %s a file, %s together", file, total),
	})
}
