package core

import (
	"cmp"
	"strconv"
	"strings"
)

// A KeptRecord is what redit writes beside each original it keeps while it
// writes a file, so a later run can tell a write that was cut off from one
// that finished, and offer to put the original back only where that is safe
// (RD-39).
type KeptRecord struct {
	File     string // the file written, a whole path
	Shown    string // the file the user knows: the real one behind a caller's copy, or File
	Host     string // the server's name, as the home folder may be shared
	Dev      uint64 // the file written, as the system knows it
	Inode    uint64
	Original string // the SHA-256 of what the file held before
	Content  string // the SHA-256 of what redit was writing
	Batch    string // the session's write, the same for each of its files
	Written  int64  // when the write began, in Unix seconds, by this server's clock
	New      bool   // the write created the file, so its original is no file at all (RD-61)
}

// recordKeys are the record's lines, in order.
var recordKeys = []string{
	"file",
	"shown",
	"host",
	"dev",
	"inode",
	"original",
	"content",
	"batch",
	"written",
	"new",
}

// Format gives the record as lines of key=value, each value quoted, so a
// name with a line break stays one value.
func (r KeptRecord) Format() string {
	values := r.values()
	var b strings.Builder
	for _, key := range recordKeys {
		b.WriteString(key + "=" + strconv.Quote(values[key]) + "\n")
	}
	return b.String()
}

func (r KeptRecord) values() map[string]string {
	return map[string]string{
		"file": r.File, "shown": r.Shown, "host": r.Host,
		"dev": strconv.FormatUint(r.Dev, 10), "inode": strconv.FormatUint(r.Inode, 10),
		"original": r.Original, "content": r.Content, "batch": r.Batch,
		"written": strconv.FormatInt(r.Written, 10),
		"new":     strconv.FormatBool(r.New),
	}
}

// ParseKeptRecord reads a record Format wrote; it gives false for anything
// else, which a run then leaves alone.
func ParseKeptRecord(text string) (KeptRecord, bool) {
	values := map[string]string{}
	for line := range strings.Lines(text) {
		key, quoted, ok := strings.Cut(strings.TrimSuffix(line, "\n"), "=")
		value, err := strconv.Unquote(quoted)
		if !ok || err != nil {
			return KeptRecord{}, false
		}
		values[key] = value
	}
	dev, devErr := strconv.ParseUint(values["dev"], 10, 64)
	inode, inodeErr := strconv.ParseUint(values["inode"], 10, 64)
	written, writtenErr := strconv.ParseInt(values["written"], 10, 64)
	isNew, newErr := strconv.ParseBool(cmp.Or(values["new"], "false")) // none before RD-61
	r := KeptRecord{
		File:     values["file"],
		Shown:    values["shown"],
		Host:     values["host"],
		Dev:      dev,
		Inode:    inode,
		Original: values["original"],
		Content:  values["content"],
		Batch:    values["batch"],
		Written:  written,
		New:      isNew,
	}
	if devErr != nil || inodeErr != nil || writtenErr != nil || newErr != nil ||
		!strings.HasPrefix(r.File, "/") ||
		r.Shown == "" ||
		r.Host == "" ||
		r.Batch == "" ||
		!IsSum(r.Original) ||
		!IsSum(r.Content) {
		return KeptRecord{}, false
	}
	return r, true
}
