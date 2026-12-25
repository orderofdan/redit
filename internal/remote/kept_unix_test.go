//go:build unix

package remote

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/orderofdan/redit/internal/output"

	"github.com/orderofdan/redit/internal/core"
)

// keptFor leaves what a write of "new\n" over file, holding "old\n", leaves
// when it is cut off: the kept original and its record, unlocked, and the
// file, the same file, holding holds. The file the user knows is shown, or
// file for "".
func keptFor(t *testing.T, copies, file, shown, holds string) string {
	t.Helper()
	writeOver(t, file, "old\n")
	p, err := prepare(file, copies, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	change := Change{File: file, Shown: shown, Content: []byte("new\n")}
	if err = writeRecords([]*pending{p}, []Change{change}); err != nil {
		t.Fatal(err)
	}
	closeAll([]*pending{p})
	writeOver(t, file, holds) // in place, as the write was
	return p.kept
}

// A record names the file, the file the user knows, this server, which file
// it is, and the checksums of the original and the new content; it is locked
// while WriteAll runs, and a closed one is not.
func TestWriteRecords(t *testing.T) {
	t.Parallel()
	copies := filepath.Join(t.TempDir(), "copies")
	file := writeTestFile(t, "old\n")
	p, err := prepare(file, copies, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = writeRecords(
		[]*pending{p},
		[]Change{{File: file, Content: []byte("new\n")}},
	); err != nil {
		t.Fatal(err)
	}
	r, ok := core.ParseKeptRecord(readTestFile(t, p.kept+keptRecord))
	host, _ := os.Hostname()
	dev, inode := fileID(p.info)
	want := core.KeptRecord{
		File: file, Shown: file, Host: host, Dev: dev, Inode: inode,
		Original: core.Sum([]byte("old\n")), Content: core.Sum([]byte("new\n")),
	}
	want.Batch, want.Written = r.Batch, r.Written // random, and the time the write began
	if since := time.Since(time.Unix(r.Written, 0)); since < 0 || since > time.Minute {
		t.Errorf("the write began %v ago", since)
	}
	if !ok || r != want || len(r.Batch) != 16 {
		t.Errorf("record %+v, want %+v with a batch", r, want)
	}
	other, err := os.Open(p.kept + keptRecord)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close() //nolint:errcheck // read only.
	if lockFile(other, false) == nil {
		t.Error("another run could lock the record of a write in progress")
	}
	p.dropKept()
	closeAll([]*pending{p})
	if left, _ := os.ReadDir(copies); len(left) > 0 {
		t.Errorf("left behind: %v", left)
	}
}

// keptWrites offers only this server's records of writes that are not in
// progress and still have their copy, removes a record whose copy is gone,
// and reads no copies folder that others may use.
func TestKeptWrites(t *testing.T) {
	t.Parallel()
	copies := filepath.Join(t.TempDir(), "copies")
	if got := keptWrites(copies); got != nil {
		t.Errorf("no folder: %v", got)
	}
	cut := keptFor(t, copies, writeTestFile(t, ""), "", "cut")
	elsewhere := keptFor(t, copies, writeTestFile(t, ""), "", "x")
	writeOver(t, elsewhere+keptRecord, replaceHost(t, readTestFile(t, elsewhere+keptRecord)))
	copyGone := keptFor(t, copies, writeTestFile(t, ""), "", "y")
	if err := os.Remove(copyGone); err != nil {
		t.Fatal(err)
	}
	busy := keptFor(t, copies, writeTestFile(t, ""), "", "z")
	held, err := os.Open(busy + keptRecord) //nolint:gosec // G304: the test's own record.
	if err != nil || lockFile(held, false) != nil {
		t.Fatal("could not hold a record as a write in progress does")
	}
	defer held.Close() //nolint:errcheck // read only.
	writeOver(t, filepath.Join(copies, "junk.1"), "a copy")
	writeOver(t, filepath.Join(copies, "junk.1"+keptRecord), "not a record")
	found := keptWrites(copies)
	for _, kw := range found {
		_ = kw.lock.Close()
	}
	if len(found) != 1 || found[0].kept != cut {
		t.Errorf("found %+v, want only %s", found, cut)
	}
	if _, err := os.Stat(copyGone + keptRecord); err == nil {
		t.Error("the record of a copy that is gone was left")
	}
	//nolint:gosec // G302: a folder others may read, on purpose.
	if err := os.Chmod(copies, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := keptWrites(copies); got != nil {
		t.Errorf("a copies folder others may read was read: %v", got)
	}
}

// writeOver writes a file of the test's, private to the user.
func writeOver(t *testing.T, name, content string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// replaceHost gives a record of another server's.
func replaceHost(t *testing.T, text string) string {
	t.Helper()
	r, ok := core.ParseKeptRecord(text)
	if !ok {
		t.Fatal("not a record")
	}
	r.Host += "-elsewhere"
	return r.Format()
}

// A kept original's file is settled when it holds the original, finished
// when it holds the new content, cut when it holds something else, gone,
// changed when it is another file or a link, and only a copy, whatever else
// it is, when it is a caller's.
func TestKeptState(t *testing.T) {
	t.Parallel()
	copies := filepath.Join(t.TempDir(), "copies")
	tests := []struct {
		name, holds, shown string
		change             func(t *testing.T, file string)
		want               keptState
	}{
		{"holds the original", "old\n", "", nil, keptSettled},
		{"holds the new content", "new\n", "", nil, keptFinished},
		{
			"a caller's copy, gone",
			"ne",
			"/etc/hosts",
			func(_ *testing.T, file string) { _ = os.Remove(file) },
			keptCopyOnly,
		},
		{"cut off", "ne", "", nil, keptCut},
		{"a caller's copy", "ne", "/etc/hosts", nil, keptCopyOnly},
		{"crontab's copy, shown by a bare name", "ne", "crontab", nil, keptCopyOnly},
		{"gone", "ne", "", func(_ *testing.T, file string) { _ = os.Remove(file) }, keptGone},
		{"replaced", "ne", "", func(t *testing.T, file string) {
			t.Helper()
			other := writeTestFile(t, "ne")
			if err := os.Rename(other, file); err != nil {
				t.Fatal(err)
			}
		}, keptChanged},
		{"a link now", "ne", "", func(t *testing.T, file string) {
			t.Helper()
			linkInPlace(t, file)
		}, keptChanged},
	}
	for _, tt := range tests {
		file := writeTestFile(t, "")
		kept := keptFor(t, copies, file, tt.shown, tt.holds)
		if tt.change != nil {
			tt.change(t, file)
		}
		kw, ok := openKept(kept, mustHost(t))
		if !ok {
			t.Fatalf("%s: the record was not read", tt.name)
		}
		if got, _, _ := kw.look(); got != tt.want {
			t.Errorf("%s: state %v, want %v", tt.name, got, tt.want)
		}
		_ = kw.lock.Close()
	}
}

// linkedTestFile makes a file and a link to it in another folder, and gives
// the file by its name with no link in it, as a record names it, and the
// link.
func linkedTestFile(t *testing.T) (target, link string) {
	t.Helper()
	target, err := filepath.EvalSymlinks(writeTestFile(t, ""))
	if err != nil {
		t.Fatal(err)
	}
	link = filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	return target, link
}

// A write made through a link is recorded by the file the link leads to, so
// the next run offers R for it as for any file, also once the link leads
// elsewhere; that file replaced by a link later is changed (RD-60).
func TestKeptThroughALink(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		change func(t *testing.T, target, link string)
		want   keptState
	}{
		{"as it was", nil, keptCut},
		{"the file a link now", func(t *testing.T, target, _ string) {
			t.Helper()
			linkInPlace(t, target)
		}, keptChanged},
		{"the link pointed elsewhere", func(t *testing.T, _, link string) {
			t.Helper()
			linkInPlace(t, link)
		}, keptCut},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			copies := filepath.Join(t.TempDir(), "copies")
			target, link := linkedTestFile(t)
			kept := keptFor(t, copies, link, "", "ne")
			if tt.change != nil {
				tt.change(t, target, link)
			}
			kw, ok := openKept(kept, mustHost(t))
			if !ok {
				t.Fatal("the record was not read")
			}
			defer kw.lock.Close() //nolint:errcheck // a lock only.
			if kw.record.File != target || kw.record.Shown != target {
				t.Errorf(
					"the record names %q shown as %q, want %q",
					kw.record.File,
					kw.record.Shown,
					target,
				)
			}
			if got, _, _ := kw.look(); got != tt.want {
				t.Errorf("state %v, want %v", got, tt.want)
			}
		})
	}
}

// A link pointed at another file between the write's opening and its record
// keeps its own name in the record, which is never offered for writing back
// (RD-60).
func TestKeptLinkMovedBeforeTheRecord(t *testing.T) {
	t.Parallel()
	copies := filepath.Join(t.TempDir(), "copies")
	target, link := linkedTestFile(t)
	writeOver(t, target, "old\n")
	p, err := prepare(link, copies, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	linkInPlace(t, link)
	change := Change{File: link, Content: []byte("new\n")}
	if err = writeRecords([]*pending{p}, []Change{change}); err != nil {
		t.Fatal(err)
	}
	closeAll([]*pending{p})
	kw, ok := openKept(p.kept, mustHost(t))
	if !ok {
		t.Fatal("the record was not read")
	}
	defer kw.lock.Close() //nolint:errcheck // a lock only.
	if kw.record.File != link {
		t.Errorf("the record names %q, want the link's own name, %q", kw.record.File, link)
	}
	if got, _, _ := kw.look(); got != keptChanged {
		t.Errorf("state %v, want %v", got, keptChanged)
	}
}

// linkInPlace replaces a name with a link to another file, which holds "ne",
// and gives that file.
func linkInPlace(t *testing.T, name string) string {
	t.Helper()
	other := writeTestFile(t, "ne")
	if err := os.Remove(name); err != nil || os.Symlink(other, name) != nil {
		t.Fatal("could not make the link")
	}
	return other
}

// newTestFile is a name in a folder of its own where nothing is yet; the
// tests of files redit creates run on unix only.
func newTestFile(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "new.conf")
}

func mustHost(t *testing.T) string {
	t.Helper()
	host, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	return host
}

// A kept original is put back only into the file the record names: one
// replaced since, between the question and the write, is refused.
func TestRestoreOnlyTheSameFile(t *testing.T) {
	t.Parallel()
	file := writeTestFile(t, "cut")
	info, err := os.Lstat(file)
	if err != nil {
		t.Fatal(err)
	}
	other := writeTestFile(t, "cut")
	if err := os.Rename(other, file); err != nil {
		t.Fatal(err)
	}
	change := Change{
		File:     file,
		Content:  []byte("old\n"),
		Original: []byte("cut"),
		Expect:   info,
	}
	if err := WriteAll(
		[]Change{change},
		filepath.Join(t.TempDir(), "copies"),
		nil, nil); !errors.Is(
		err,
		ErrReplaced,
	) {
		t.Errorf("error %v, want ErrReplaced", err)
	}
	if got := readTestFile(t, file); got != "cut" {
		t.Errorf("the other file holds %q", got)
	}
}

// A file the user named itself, by a relative name too, has no real file
// behind it; a caller's copy has.
func TestCallerReal(t *testing.T) {
	t.Parallel()
	if got := (target{file: "hosts", shown: "hosts"}).callerReal(); got != "" {
		t.Errorf("a file named by the user: %q", got)
	}
	if got := (target{file: "/var/tmp/hostsXYZ", shown: "/etc/hosts"}).callerReal(); got != "/etc/hosts" {
		t.Errorf("a caller's copy: %q", got)
	}
}

// A record that cannot be written stops the write before anything is
// written, as a copy that cannot be kept does, so CopyFailed is said.
func TestWriteRecordsFails(t *testing.T) {
	t.Parallel()
	file := writeTestFile(t, "old\n")
	p, err := prepare(file, filepath.Join(t.TempDir(), "copies"), 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(p.kept+keptRecord, 0o700); err != nil { // its name taken
		t.Fatal(err)
	}
	err = writeRecords([]*pending{p}, []Change{{File: file, Content: []byte("new\n")}})
	_, batch := errors.AsType[*BatchError](err)
	if _, copyErr := errors.AsType[*CopyError](err); !batch || !copyErr {
		t.Errorf("error %v, want a BatchError of a CopyError", err)
	}
	closeAll([]*pending{p})
}

// keptBatch leaves what a session's write of "new\n" over each of files,
// holding "old\n", leaves when it is cut off, each then holding what holds
// gives, and gives the kept originals. A file that does not exist is one the
// write creates (RD-61), and gone in holds removes it again.
func keptBatch(t *testing.T, copies string, files, holds []string) []string {
	t.Helper()
	opened := make([]*pending, len(files))
	changes := make([]Change, len(files))
	for i, file := range files {
		changes[i] = Change{File: file, Content: []byte("new\n"), Original: []byte("old\n")}
		if _, err := os.Lstat(file); errors.Is(err, fs.ErrNotExist) {
			changes[i].New, changes[i].Original = true, nil
		} else {
			writeOver(t, file, "old\n")
		}
		p, err := prepareChange(changes[i], copies)
		if err != nil {
			t.Fatal(err)
		}
		opened[i] = p
	}
	if err := writeRecords(opened, changes); err != nil {
		t.Fatal(err)
	}
	closeAll(opened)
	kept := make([]string, len(files))
	for i, file := range files {
		if holds[i] == gone {
			_ = os.Remove(file)
		} else {
			writeOver(t, file, holds[i])
		}
		kept[i] = opened[i].kept
	}
	return kept
}

// gone in keptBatch's holds is a file removed after the write.
const gone = "\x00gone"

// A file a session's write created is recorded as made, with an empty copy,
// and looked at as such (RD-61): one gone holds its original, which is no
// file, and is settled, while one that holds the edit holds the session's
// other files, which hold their originals, so none is settled without a word
// and the created file is asked about with R removing it; an empty one, as
// made, is cut. One replaced since is in TestLookAllMadeReplaced.
func TestLookAllMade(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		holds []string
		want  []keptState
	}{
		{
			"created, the other not begun",
			[]string{"new\n", "old\n"},
			[]keptState{keptPartial, keptHeld},
		},
		{"created, the other cut", []string{"new\n", "ne"}, []keptState{keptPartial, keptCut}},
		{"cut while created", []string{"ne", "new\n"}, []keptState{keptCut, keptPartial}},
		{"empty as made", []string{"", "old\n"}, []keptState{keptCut, keptSettled}},
		{"finished", []string{"new\n", "new\n"}, []keptState{keptFinished, keptFinished}},
		{"removed again", []string{gone, "old\n"}, []keptState{keptSettled, keptSettled}},
		{
			"removed again, the other written",
			[]string{gone, "new\n"},
			[]keptState{keptHeld, keptPartial},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			copies := filepath.Join(t.TempDir(), "copies")
			files := []string{newTestFile(t), writeTestFile(t, "")}
			kept := keptBatch(t, copies, files, tt.holds)
			got := map[string]keptState{}
			for _, l := range lookAll(keptWrites(copies)) {
				got[l.kept] = l.state
				if l.kept == kept[0] && !l.record.New {
					t.Error("the created file's record does not say it was made")
				}
				_ = l.lock.Close()
			}
			for i := range files {
				if got[kept[i]] != tt.want[i] {
					t.Errorf("file %d: %v, want %v", i, got[kept[i]], tt.want[i])
				}
			}
		})
	}
}

// A created file replaced since by another, or by a link, is asked about
// with D and Enter only, as a file that existed is (RD-61), and its question
// says so; the other states' questions say redit created it.
func TestLookAllMadeReplaced(t *testing.T) {
	t.Parallel()
	for _, link := range []bool{false, true} {
		copies := filepath.Join(t.TempDir(), "copies")
		file := newTestFile(t)
		kept := keptBatch(t, copies, []string{file}, []string{"ne"})
		if link {
			linkInPlace(t, file)
		} else if err := os.Rename(writeTestFile(t, "theirs"), file); err != nil {
			t.Fatal(err)
		}
		for _, l := range lookAll(keptWrites(copies)) {
			if l.kept == kept[0] && l.state != keptChanged {
				t.Errorf("link %v: %v, want changed", link, l.state)
			}
			if got := keptQuestion(l); got != output.InterruptedMadeChanged(file) {
				t.Errorf("link %v: asked %q", link, got)
			}
			_ = l.lock.Close()
		}
	}
}

// A created file's question in each state says that redit created it.
func TestKeptQuestionMade(t *testing.T) {
	t.Parallel()
	r := core.KeptRecord{File: "/etc/new.conf", Shown: "/etc/new.conf", New: true}
	for state, want := range map[keptState]string{
		keptCut:      output.InterruptedMade(r.File),
		keptPartial:  output.InterruptedMadePartial(r.File),
		keptFinished: output.InterruptedMadeFinished(r.File),
		keptChanged:  output.InterruptedMadeChanged(r.File),
	} {
		l := &keptLook{state: state}
		l.record = r
		if got := keptQuestion(l); got != want {
			t.Errorf("state %v: %q, want %q", state, got, want)
		}
	}
}

// In a session's write cut off partway, a file that holds its edit is
// offered its original, as one cut off is; when every file holds its edit,
// each is asked about as finished; a kept copy that is not its original any
// more is never offered for putting back.
func TestLookAll(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		holds  []string
		damage bool
		want   []keptState
	}{
		{"cut partway", []string{"new\n", "ne"}, false, []keptState{keptPartial, keptCut}},
		{
			"not begun on the second",
			[]string{"new\n", "old\n"},
			false,
			[]keptState{keptPartial, keptHeld},
		},
		{"finished", []string{"new\n", "new\n"}, false, []keptState{keptFinished, keptFinished}},
		{"not begun", []string{"old\n", "old\n"}, false, []keptState{keptSettled, keptSettled}},
		{"a damaged copy", []string{"ne", "new\n"}, true, []keptState{keptDamaged, keptPartial}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			copies := filepath.Join(t.TempDir(), "copies")
			files := []string{writeTestFile(t, ""), writeTestFile(t, "")}
			kept := keptBatch(t, copies, files, tt.holds)
			if tt.damage {
				writeOver(t, kept[0], "not the original")
			}
			looks := lookAll(keptWrites(copies))
			got := map[string]keptState{}
			for _, l := range looks {
				got[l.kept] = l.state
				_ = l.lock.Close()
			}
			for i := range files {
				if got[kept[i]] != tt.want[i] {
					t.Errorf("file %d: %v, want %v", i, got[kept[i]], tt.want[i])
				}
			}
		})
	}
}

// A kept original is not put back through a link that is at its name now,
// and no copy is left from trying.
func TestRestoreNotThroughALink(t *testing.T) {
	t.Parallel()
	file := writeTestFile(t, "cut")
	info, err := os.Lstat(file)
	if err != nil {
		t.Fatal(err)
	}
	target := linkInPlace(t, file)
	copies := filepath.Join(t.TempDir(), "copies")
	change := Change{File: file, Content: []byte("old\n"), Original: []byte("cut"), Expect: info}
	if err := WriteAll([]Change{change}, copies, nil, nil); !errors.Is(err, ErrReplaced) {
		t.Errorf("error %v, want ErrReplaced", err)
	}
	if got := readTestFile(t, target); got != "ne" {
		t.Errorf("written through the link: %q", got)
	}
	if left, _ := os.ReadDir(copies); len(left) > 0 {
		t.Errorf("left in the copies folder: %v", left)
	}
}

// A session's write cut off between its files stays partway after the user
// leaves the question with Enter: the next run asks again, and keeps the
// record of the file not yet written.
func TestPartialAskedAgain(t *testing.T) {
	t.Parallel()
	copies := filepath.Join(t.TempDir(), "copies")
	files := []string{writeTestFile(t, ""), writeTestFile(t, "")}
	kept := keptBatch(t, copies, files, []string{"new\n", "old\n"})
	for run := range 2 {
		got := map[string]keptState{}
		for _, l := range lookAll(keptWrites(copies)) {
			got[l.kept] = l.state
			_ = l.lock.Close() // Enter, or held
		}
		if got[kept[0]] != keptPartial || got[kept[1]] != keptHeld {
			t.Errorf("run %d: %v, want the first partial and the second held", run, got)
		}
	}
}

// A restore that was refused because the file changed or was replaced says
// so; another failure says why.
func TestRestoreProblem(t *testing.T) {
	t.Parallel()
	const file, kept = "/etc/hosts", "/root/.redit/copies/hosts.1"
	other := errors.New("no space left on device")
	for name, tt := range map[string]struct {
		err  error
		want string
	}{
		"replaced": {&BatchError{File: file, Err: ErrReplaced}, output.RestoreChanged(file, kept)},
		"changed":  {&ConflictError{Files: []string{file}}, output.RestoreChanged(file, kept)},
		"another":  {other, output.RestoreFailed(file, kept, other)},
		"locked":   {&BatchError{File: file, Err: ErrBusy}, output.RestoreBusy(file, kept)},
	} {
		if got := restoreProblem(file, kept, tt.err); got != tt.want {
			t.Errorf("%s: %q, want %q", name, got, tt.want)
		}
	}
}

// A caller's copy whose kept original is damaged keeps its own question,
// which names the real file.
func TestLookAllDamagedCallerCopy(t *testing.T) {
	t.Parallel()
	copies := filepath.Join(t.TempDir(), "copies")
	kept := keptFor(t, copies, writeTestFile(t, ""), "/etc/hosts", "ne")
	writeOver(t, kept, "not the original")
	looks := lookAll(keptWrites(copies))
	if len(looks) != 1 || looks[0].state != keptCopyOnly {
		t.Errorf("looks %v, want a caller's copy", looks)
	}
	for _, l := range looks {
		_ = l.lock.Close()
	}
}

// A record rewritten with a new time reads back with it, whole, and stays
// locked against another run; nothing else is left in the folder.
func TestRewriteRecord(t *testing.T) {
	t.Parallel()
	copies := filepath.Join(t.TempDir(), "copies")
	kept := keptFor(t, copies, writeTestFile(t, ""), "", "ne")
	kw, ok := openKept(kept, mustHost(t))
	if !ok {
		t.Fatal("the record was not read")
	}
	defer func() { _ = kw.lock.Close() }()
	later := time.Unix(time.Now().Unix()+3600, 0)
	if err := kw.rewriteRecord(later); err != nil {
		t.Fatal(err)
	}
	if r, ok := core.ParseKeptRecord(
		readTestFile(t, kept+keptRecord),
	); !ok ||
		r.Written != later.Unix() {
		t.Errorf("record %+v, %v; want the new time", r, ok)
	}
	other, err := os.Open(kept + keptRecord) //nolint:gosec // G304: the test's own record.
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close() //nolint:errcheck // read only.
	if lockFile(other, false) == nil {
		t.Error("the rewritten record is not locked")
	}
	if left, _ := os.ReadDir(copies); len(left) != 2 {
		t.Errorf("in the copies folder: %v, want the copy and its record", left)
	}
}

// A crash while rewriting a record leaves a new one beside it, which the next
// rewrite replaces and forget removes; a rewrite that cannot rename keeps the
// old record and its lock, and leaves nothing.
func TestRewriteRecordLeftovers(t *testing.T) {
	t.Parallel()
	copies := filepath.Join(t.TempDir(), "copies")
	kept := keptFor(t, copies, writeTestFile(t, ""), "", "ne")
	next := kept + keptRecord + newRecord
	leave(t, next, "left by a crash")
	kw, ok := openKept(kept, mustHost(t))
	if !ok {
		t.Fatal("the record was not read")
	}
	if err := kw.rewriteRecord(time.Now()); err != nil {
		t.Fatal(err)
	}
	leave(t, next, "left by a crash")
	kw.forget()
	if left, _ := os.ReadDir(copies); len(left) != 0 {
		t.Errorf("after forget: %v, want nothing", left)
	}

	kept = keptFor(t, copies, writeTestFile(t, ""), "", "ne")
	kw, ok = openKept(kept, mustHost(t))
	if !ok {
		t.Fatal("the second record was not read")
	}
	defer func() { _ = kw.lock.Close() }()
	held := kw.lock
	// A folder that is not empty at the record's name makes the rename fail.
	if err := os.Remove(kept + keptRecord); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(kept+keptRecord, 0o700); err != nil {
		t.Fatal(err)
	}
	leave(t, filepath.Join(kept+keptRecord, "x"), "")
	if err := kw.rewriteRecord(time.Now()); err == nil {
		t.Error("the rewrite did not fail")
	}
	if kw.lock != held {
		t.Error("a failed rewrite let the old record's lock go")
	}
	if _, err := os.Lstat(next); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the new record is left: %v", err)
	}
}

// A run that opened a record before another renamed a new one over it does
// not act on it, even once it can lock it.
func TestLockedRecordReplaced(t *testing.T) {
	t.Parallel()
	copies := filepath.Join(t.TempDir(), "copies")
	kept := keptFor(t, copies, writeTestFile(t, ""), "", "ne")
	name := kept + keptRecord
	old, err := os.Open(name) //nolint:gosec // G304: the test's own record.
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close() //nolint:errcheck // read only.
	leave(t, name+newRecord, readTestFile(t, name))
	if err = os.Rename(name+newRecord, name); err != nil {
		t.Fatal(err)
	}
	if _, ok := lockedRecord(old, name); ok {
		t.Error("a record renamed over was read")
	}
	current, err := os.Open(name) //nolint:gosec // G304: the test's own record.
	if err != nil {
		t.Fatal(err)
	}
	defer current.Close() //nolint:errcheck // read only.
	if _, ok := lockedRecord(current, name); !ok {
		t.Error("the record at its name was not read")
	}
}

// leave writes a file the test needs, readable only by its user.
func leave(t *testing.T, file, content string) {
	t.Helper()
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// removeIfSame removes a file only while it is the file the question looked
// at, holding what it held then, and never through a link; one gone is as
// good as removed (RD-61).
func TestRemoveIfSame(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		change func(t *testing.T, file string)
		want   error
		stays  bool
	}{
		{"as seen", nil, nil, false},
		{"gone", func(t *testing.T, file string) {
			t.Helper()
			_ = os.Remove(file)
		}, nil, false},
		{"changed", func(t *testing.T, file string) {
			t.Helper()
			writeOver(t, file, "theirs")
		}, ErrReplaced, true},
		{"replaced", func(t *testing.T, file string) {
			t.Helper()
			if err := os.Rename(writeTestFile(t, "ne"), file); err != nil {
				t.Fatal(err)
			}
		}, ErrReplaced, true},
		{"a link", func(t *testing.T, file string) {
			t.Helper()
			linkInPlace(t, file)
		}, ErrReplaced, true},
		{"locked by another program", func(t *testing.T, file string) {
			t.Helper()
			holdLock(t, file)
		}, errLocked, true},
		{"its folder gone", func(t *testing.T, file string) {
			t.Helper()
			if err := os.RemoveAll(filepath.Dir(file)); err != nil {
				t.Fatal(err)
			}
		}, nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			file := writeTestFile(t, "ne")
			seen, err := os.Lstat(file)
			if err != nil {
				t.Fatal(err)
			}
			if tt.change != nil {
				tt.change(t, file)
			}
			if err := removeIfSame(file, []byte("ne"), seen); !errors.Is(err, tt.want) {
				t.Errorf("error %v, want %v", err, tt.want)
			}
			if _, err := os.Lstat(file); (err == nil) != tt.stays {
				t.Errorf("the name is there: %v, want %v", err == nil, tt.stays)
			}
		})
	}
}

// swapFolder, set as beforeRemove, moves the folder of file aside and puts a
// link to a folder holding a file of the same name in its place, as another
// user who may write the folder above could; it gives the moved file and the
// decoy (RD-75).
func swapFolder(t *testing.T, file string) (moved, decoy string) {
	t.Helper()
	dir := filepath.Dir(file)
	movedDir, decoyDir := dir+".moved", dir+".decoy"
	if err := os.Mkdir(decoyDir, 0o700); err != nil {
		t.Fatal(err)
	}
	decoy = filepath.Join(decoyDir, filepath.Base(file))
	writeOver(t, decoy, "theirs")
	beforeRemove = func(string) {
		if err := os.Rename(dir, movedDir); err != nil {
			t.Error(err)
		}
		if err := os.Symlink(decoyDir, dir); err != nil {
			t.Error(err)
		}
	}
	t.Cleanup(func() { beforeRemove = nil })
	return filepath.Join(movedDir, filepath.Base(file)), decoy
}

// A folder swapped for a link between the last look and the removal does not
// make removeIfSame or uncreate remove the same name in another folder: they
// remove the file in the folder they looked in (RD-75).
func TestRemoveInTheFolderLookedAt(t *testing.T) { //nolint:paralleltest // sets beforeRemove.
	file := filepath.Join(t.TempDir(), "sub", "made.conf")
	if err := os.Mkdir(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	writeOver(t, file, "ne")
	seen, err := os.Lstat(file)
	if err != nil {
		t.Fatal(err)
	}
	moved, decoy := swapFolder(t, file)
	if err = removeIfSame(file, []byte("ne"), seen); err != nil {
		t.Fatal(err)
	}
	checkSwapped(t, moved, decoy)

	file = filepath.Join(t.TempDir(), "sub", "new.conf")
	if err = os.Mkdir(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	p, err := create(file)
	if err != nil {
		t.Fatal(err)
	}
	moved, decoy = swapFolder(t, file)
	if err = p.uncreate(); err != nil {
		t.Fatal(err)
	}
	checkSwapped(t, moved, decoy)
}

// Another program may put something at the name between the last look and
// the removal. Neither removal removes a folder put there (RD-106), nor, on
// FreeBSD, another file (RD-107), and both say another file is at the name;
// on Linux and macOS another file is removed, the gap SECURITY.md states. A
// name gone by then is as good as removed.
func TestRemoveWhatIsPutAtTheName(t *testing.T) { //nolint:paralleltest // sets beforeRemove.
	t.Cleanup(func() { beforeRemove = nil })
	for _, tt := range []struct {
		name  string
		put   func(file string) error
		stays bool
	}{
		{"nothing", func(string) error { return nil }, false},
		{"a folder", func(file string) error { return os.Mkdir(file, 0o700) }, true},
		{"another file", func(file string) error { return os.WriteFile(file, []byte("theirs"), 0o600) }, removesOnlyTheOpenFile},
	} {
		t.Run(tt.name, func(t *testing.T) {
			beforeRemove = func(file string) {
				err := os.Remove(file)
				if err == nil {
					err = tt.put(file)
				}
				if err != nil {
					t.Error(err)
				}
			}
			check := func(file string, err, other error) {
				t.Helper()
				if !tt.stays {
					other = nil
				}
				if !errors.Is(err, other) {
					t.Errorf("error %v, want %v", err, other)
				}
				if _, err := os.Lstat(file); (err == nil) != tt.stays {
					t.Errorf("there %v, want %v", err == nil, tt.stays)
				}
			}

			file := writeTestFile(t, "ne")
			seen, err := os.Lstat(file)
			if err != nil {
				t.Fatal(err)
			}
			check(file, removeIfSame(file, []byte("ne"), seen), ErrReplaced)

			file = newTestFile(t)
			p, err := create(file)
			if err != nil {
				t.Fatal(err)
			}
			check(file, p.uncreate(), ErrNotMade)
		})
	}
}

// checkSwapped checks that the file in the folder looked at is gone and the
// decoy in the folder swapped in stays.
func checkSwapped(t *testing.T, moved, decoy string) {
	t.Helper()
	if _, err := os.Lstat(moved); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the file looked at is still there: %v", err)
	}
	if got := readTestFile(t, decoy); got != "theirs" {
		t.Errorf("the decoy holds %q", got)
	}
}

// A link swapped in between removeIfSame's look and its open, which a root
// follows while it stays in the folder, is not taken for the file gone,
// whether it leads to a missing name beside it or out of the folder; and the
// file's lock is held while it is removed (RD-75).
func TestRemoveIfSameLinkAtTheOpen(
	t *testing.T,
) { //nolint:paralleltest // sets beforeOpen and beforeRemove.
	for _, target := range []string{"missing", filepath.Join(t.TempDir(), "outside")} {
		file := writeTestFile(t, "ne")
		seen, err := os.Lstat(file)
		if err != nil {
			t.Fatal(err)
		}
		beforeOpen = func(string) {
			if removeErr := os.Remove(file); removeErr != nil {
				t.Error(removeErr)
			}
			if linkErr := os.Symlink(target, file); linkErr != nil {
				t.Error(linkErr)
			}
		}
		err = removeIfSame(file, []byte("ne"), seen)
		beforeOpen = nil
		if !errors.Is(err, ErrReplaced) {
			t.Errorf("a link to %s: error %v, want ErrReplaced", target, err)
		}
		if _, err := os.Lstat(file); err != nil {
			t.Errorf("a link to %s: the link is gone: %v", target, err)
		}
	}
	file := writeTestFile(t, "ne")
	seen, err := os.Lstat(file)
	if err != nil {
		t.Fatal(err)
	}
	beforeRemove = func(string) {
		f, openErr := os.Open(file) //nolint:gosec // G304: the test's own file.
		if openErr != nil {
			t.Error(openErr)
			return
		}
		defer f.Close() //nolint:errcheck // read only.
		if lockErr := lockFile(f, false); !errors.Is(lockErr, errLocked) {
			t.Errorf(
				"another lock on the file: %v, want it refused while redit removes it",
				lockErr,
			)
		}
	}
	t.Cleanup(func() { beforeRemove = nil })
	if err = removeIfSame(file, []byte("ne"), seen); err != nil {
		t.Error(err)
	}
}

// settleHeld forgets a held file only when every asked file of its own
// session was settled: a session one of whose asked files keeps its record,
// as after Enter, a failed R or a signal, keeps its held files, whatever
// happened to another session's (RD-88).
func TestSettleHeld(t *testing.T) {
	t.Parallel()
	copies := filepath.Join(t.TempDir(), "copies")
	settled := keptBatch(
		t,
		copies,
		[]string{writeTestFile(t, ""), writeTestFile(t, "")},
		[]string{"new\n", "old\n"},
	)
	open := keptBatch(
		t,
		copies,
		[]string{writeTestFile(t, ""), writeTestFile(t, "")},
		[]string{"new\n", "old\n"},
	)
	var held, asked []*keptLook
	for _, l := range lookAll(keptWrites(copies)) {
		switch {
		case l.state == keptHeld:
			held = append(held, l)
			continue
		case l.kept == settled[0]:
			l.forget() // as R or D does
		default:
			_ = l.lock.Close() // left for later
		}
		asked = append(asked, l)
	}
	if len(held) != 2 || len(asked) != 2 {
		t.Fatalf("%d held and %d asked, want 2 and 2", len(held), len(asked))
	}
	still := settleHeld(held, asked)
	if len(still) != 1 || still[0].kept != open[1] {
		t.Errorf("still held: %v, want only the open session's", still)
	}
	for _, l := range still {
		_ = l.lock.Close()
	}
	if _, err := os.Stat(settled[1] + keptRecord); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the settled session's held file keeps its record: %v", err)
	}
	if _, err := os.Stat(open[1] + keptRecord); err != nil {
		t.Errorf("the open session's held file lost its record: %v", err)
	}
}
