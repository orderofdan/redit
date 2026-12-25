package output

import (
	"errors"
	"slices"
	"testing"
	"time"
)

// redit-local servers' list: none, then one line saying how to remove a
// server's keys, each server on its own line, and after it each of its keys
// redit-local does not use (RD-99).
func TestServersList(t *testing.T) {
	t.Parallel()
	since := time.Date(2026, 3, 9, 12, 0, 0, 0, time.Local)
	if got, want := Servers(
		`C:\k`,
		nil,
	), []string{
		`OK: no server's key is kept in C:\k.`,
	}; !slices.Equal(
		got,
		want,
	) {
		t.Errorf("none: got %q, want %q", got, want)
	}
	got := Servers(`C:\k`, []KeptServer{
		{Host: "web1", Since: since, Keys: 1},
		{Host: "web2", Since: since, Keys: 2},
		{Host: "web3", Since: since, Keys: 1, Unusable: []string{`C:\k\a.key`}},
	})
	want := []string{
		`Kept: keys for 3 servers in C:\k. Remove a server's keys with redit-local servers remove HOST; then ` +
			"HOST opens nothing on this computer until redit-local setup HOST gives it a new one.",
		"web1, kept since 9 March 2026.",
		"web2, 2 keys, kept since 9 March 2026.",
		"web3, 2 keys, kept since 9 March 2026.",
		`Skipped: the key kept for web3 in C:\k\a.key, because other users can read it; redit-local does not ` +
			`use it. Delete C:\k\a.key.`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q,\nwant %q", got, want)
	}
	if got := Servers(`C:\k`, []KeptServer{{Host: "web1", Since: since, Keys: 1}})[0]; got !=
		`Kept: keys for 1 server in C:\k. Remove a server's keys with redit-local servers remove HOST; then `+
			"HOST opens nothing on this computer until redit-local setup HOST gives it a new one." {
		t.Errorf("one: got %q", got)
	}
}

// redit-local servers remove's lines (RD-99).
func TestServersRemoveLines(t *testing.T) {
	t.Parallel()
	denied := errors.New("access is denied")
	checkLines(t, []lineTest{
		{
			"ask one",
			ChangeRemoveServer(KeptServer{Host: "web1", Keys: 1}),
			"Change: remove the key this computer keeps for web1, so web1 opens nothing on this computer until " +
				"redit-local setup web1 gives it a new one.",
		},
		{
			"ask several",
			ChangeRemoveServer(KeptServer{Host: "web1", Keys: 1, Unusable: []string{"a"}}),
			"Change: remove the 2 keys this computer keeps for web1, so web1 opens nothing on this computer " +
				"until redit-local setup web1 gives it a new one.",
		},
		{
			"removed",
			ServerRemoved("web1", 1),
			"Removed: the key for web1. web1 opens nothing on this computer until redit-local setup web1 " +
				"gives it a new one.",
		},
		{
			"removed several",
			ServerRemoved("web1", 2),
			"Removed: the 2 keys for web1. web1 opens nothing on this computer until redit-local setup web1 " +
				"gives it a new one.",
		},
		{"removed some", ServerPartlyRemoved("web1", 1, 3), "Removed: 1 of the 3 keys for web1."},
		{
			"not removed, used",
			ServerKeyNotRemoved("web1", `C:\k\ab.key`, true, denied),
			`Problem: redit-local could not remove C:\k\ab.key (access is denied), so web1 can still open ` +
				"files on this computer. Check that the file is yours, then run redit-local servers remove web1 " +
				"again.",
		},
		{
			"not removed, not used",
			ServerKeyNotRemoved("web1", `C:\k\ab.key`, false, denied),
			`Problem: redit-local could not remove C:\k\ab.key (access is denied). Check that the file is ` +
				"yours, then run redit-local servers remove web1 again.",
		},
		{
			"setup running",
			ServerLockHeld("web1"),
			"Problem: a redit-local setup or servers remove for web1 is running, so nothing was removed and " +
				"web1 can still open files on this computer. Let it finish, or stop it with Ctrl+C in its " +
				"terminal, then run redit-local servers remove web1 again.",
		},
		{
			"lock failed",
			ServerLockFailed("web1", `C:\k\.setup-ab.lock`, denied),
			`Problem: redit-local could not lock C:\k\.setup-ab.lock (access is denied), so nothing was removed ` +
				"and web1 can still open files on this computer. Check that the folder is yours and you can write " +
				"to it, then run redit-local servers remove web1 again.",
		},
		{
			"not kept",
			ServerNotKept("web9"),
			"Problem: this computer keeps no key for web9. Run redit-local servers to list the servers this " +
				"computer keeps keys for.",
		},
		{
			"usage",
			ServersUsage(),
			"Problem: redit-local servers takes no argument, or remove HOST. Run redit-local servers to list " +
				"the servers this computer keeps keys for.",
		},
		{
			"stopped",
			RemoveStopped("servers"),
			"Cancelled: redit-local servers stopped; nothing was removed.",
		},
	})
}
