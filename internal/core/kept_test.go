package core

import (
	"strings"
	"testing"
)

// A record reads back as it was written, a name with a line break in it too;
// anything else is not read.
func TestKeptRecord(t *testing.T) {
	t.Parallel()
	r := KeptRecord{
		File: "/var/tmp/hosts\nXYZ", Shown: "/etc/hosts", Host: "web1", Dev: 2049, Inode: 1234567,
		Original: Sum([]byte("old")), Content: Sum([]byte("new")), Batch: "1a2b",
		Written: 1766400000,
	}
	if got, ok := ParseKeptRecord(r.Format()); !ok || got != r {
		t.Errorf("read back %+v, %v", got, ok)
	}
	// crontab's copy on macOS and FreeBSD is shown by a bare name (RD-58).
	cron := r
	cron.File, cron.Shown = "/tmp/crontab.Ab3dE6gH9z", "crontab"
	if got, ok := ParseKeptRecord(cron.Format()); !ok || got != cron {
		t.Errorf("read back %+v, %v", got, ok)
	}
	// A file the write created (RD-61).
	made := r
	made.New = true
	if got, ok := ParseKeptRecord(made.Format()); !ok || got != made {
		t.Errorf("read back %+v, %v", got, ok)
	}
	good := r.Format()
	// A record from before RD-61 has no new line, and its file existed.
	before := strings.Replace(good, "new=\"false\"\n", "", 1)
	if got, ok := ParseKeptRecord(before); !ok || got != r {
		t.Errorf("a record without new: read back %+v, %v", got, ok)
	}
	for name, text := range map[string]string{
		"empty":               "",
		"not quoted":          strings.Replace(good, `host="web1"`, "host=web1", 1),
		"a relative file":     strings.Replace(good, `file="/var`, `file="var`, 1),
		"no shown name":       strings.Replace(good, `shown="/etc/hosts"`, `shown=""`, 1),
		"no host":             strings.Replace(good, `host="web1"`, `host=""`, 1),
		"no batch":            strings.Replace(good, `batch="1a2b"`, `batch=""`, 1),
		"no time":             strings.Replace(good, `written="1766400000"`, `written=""`, 1),
		"a bad sum":           strings.Replace(good, r.Original, "abc", 1),
		"a bad inode":         strings.Replace(good, `inode="1234567"`, `inode="x"`, 1),
		"a line of its own":   good + "junk\n",
		"new not a yes or no": strings.Replace(good, `new="false"`, `new="maybe"`, 1),
	} {
		if _, ok := ParseKeptRecord(text); ok {
			t.Errorf("%s: read", name)
		}
	}
}
