package local

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/orderofdan/redit/internal/output"
)

// A sessionsCmd is redit-local sessions: it lists the kept sessions under
// root, newest first, opens one's copies in the chosen editor, and removes
// one or all after asking, never one that is open now (RD-70).
type sessionsCmd struct {
	root         string
	settingsFile string
	reader       *answerReader
	out, errs    io.Writer
	now          time.Time
}

// A keptFolder is a kept session's folder, its copies, what it says of
// itself, and what it is shown as.
type keptFolder struct {
	dir   string
	files []string
	about sessionAbout
	shown output.KeptSession
}

// RunSessions is redit-local sessions [open NUMBER | remove NUMBER | remove
// all].
func RunSessions(ctx context.Context, args []string, in io.Reader, out, errs io.Writer) int {
	root, err := SessionsRoot()
	var f files
	if err == nil {
		f, err = localFiles()
	}
	if err != nil {
		return sayProblem(errs, startProblem(err, f.settings))
	}
	reader := newAnswerReader(bufio.NewReader(in))
	defer reader.stop()
	c := sessionsCmd{
		root:         root,
		settingsFile: f.settings,
		reader:       reader,
		out:          out,
		errs:         errs,
		now:          time.Now(),
	}
	return c.run(ctx, args)
}

func (c sessionsCmd) run(ctx context.Context, args []string) int {
	kept, err := keptFolders(c.root, c.now)
	if err != nil {
		return sayProblem(c.errs, output.SessionsNotRead(c.root, err))
	}
	switch {
	case len(args) == 0:
		return c.list(kept)
	case len(args) == 2 && args[0] == "remove" && args[1] == "all":
		return c.removeAll(ctx, kept)
	case len(args) == 2 && (args[0] == "open" || args[0] == "remove"):
		n, err := strconv.Atoi(args[1])
		switch {
		case err != nil:
			return sayProblem(c.errs, output.SessionsUsage())
		case n < 1 || n > len(kept):
			return sayProblem(c.errs, output.SessionNotThere(n, len(kept)))
		case kept[n-1].shown.Open:
			return sayProblem(c.errs, output.SessionOpenNow(n))
		case args[0] == "open":
			return c.open(n, kept[n-1])
		}
		return c.remove(ctx, n, kept[n-1])
	}
	return sayProblem(c.errs, output.SessionsUsage())
}

func (c sessionsCmd) list(kept []keptFolder) int {
	shown := make([]output.KeptSession, len(kept))
	for i := range kept {
		shown[i] = kept[i].shown
	}
	for _, line := range output.Sessions(c.root, shown) {
		_ = output.Say(c.out, line) // the terminal is gone if this fails
	}
	return exitOK
}

// open starts the chosen editor on a session's copies, without waiting for
// it: they are copies, which redit writes nothing from.
func (c sessionsCmd) open(n int, k keptFolder) int {
	if len(k.files) == 0 {
		return sayProblem(c.errs, output.SessionNoCopies(n))
	}
	settings, err := LoadSettings(c.settingsFile)
	if err != nil {
		return sayProblem(c.errs, startProblem(err, c.settingsFile))
	}
	switch err := reopen(k, c.now); {
	case errors.Is(err, fs.ErrNotExist):
		return sayProblem(c.errs, output.SessionGone(n))
	case err != nil:
		return sayProblem(c.errs, output.SessionNotMarked(n, k.dir, err))
	}
	rule := settings.ChosenEditor()
	if _, err := rule.Start(k.files, settings.WindowPerFile); err != nil {
		return sayProblem(c.errs, editorProblem(err, c.settingsFile))
	}
	return sayDone(c.out, output.SessionOpened(k.shown.Names, rule.Display))
}

// reopen notes in a session's folder that its copies were opened again now,
// so the cleanup keeps them 14 more days (RD-73). A folder from before RD-70
// gets an about file that says only that, and that its copies are guessed.
func reopen(k keptFolder, now time.Time) error {
	// So the cleanup does not remove it meanwhile, as old (RD-93).
	release, err := lockSessions(filepath.Dir(k.dir), changeLock, true)
	if err != nil {
		return err
	}
	defer release()
	r, err := os.OpenRoot(k.dir)
	if err != nil {
		return fmt.Errorf("open the session's folder: %w", err)
	}
	defer r.Close() //nolint:errcheck // Describe renamed its file whole.
	a := k.about
	a.Reopened = now
	return describeIn(r, a)
}

func (c sessionsCmd) remove(ctx context.Context, n int, k keptFolder) int {
	if status, ok := c.agree(ctx, output.ChangeRemoveSession(n, k.shown)); !ok {
		return status
	}
	release, err := lockSessions(
		c.root,
		changeLock,
		true,
	) // not at the same moment as the cleanup (RD-93)
	if err != nil {
		return sayProblem(c.errs, output.SessionsNotRemoved(k.dir, err))
	}
	defer release()
	if err := os.RemoveAll(k.dir); err != nil {
		return sayProblem(c.errs, output.SessionsNotRemoved(k.dir, err))
	}
	return sayDone(c.out, output.SessionsRemoved(1))
}

func (c sessionsCmd) removeAll(ctx context.Context, kept []keptFolder) int {
	closed := slices.DeleteFunc(slices.Clone(kept), func(k keptFolder) bool { return k.shown.Open })
	switch {
	case len(kept) == 0:
		return c.list(kept)
	case len(closed) == 0:
		return sayDone(c.out, output.SessionsAllOpen())
	}
	if status, ok := c.agree(ctx, output.ChangeRemoveAllSessions(len(closed))); !ok {
		return status
	}
	release, err := lockSessions(
		c.root,
		changeLock,
		true,
	) // not at the same moment as the cleanup (RD-93)
	if err != nil {
		return sayProblem(c.errs, output.SessionsNotRemoved(c.root, err))
	}
	defer release()
	removed := 0
	for i := range closed {
		if err := os.RemoveAll(closed[i].dir); err != nil {
			_ = output.Say(c.errs, output.SessionsNotRemoved(closed[i].dir, err))
			continue
		}
		removed++
	}
	_ = output.Say(c.out, output.SessionsRemoved(removed))
	if removed < len(closed) {
		return exitFailed
	}
	return exitOK
}

// agree asks the change's question; when the user does not agree, or stops
// redit-local first, it says so and gives the status to end with.
func (c sessionsCmd) agree(ctx context.Context, change string) (int, bool) {
	_ = output.Say(c.out, change)
	_ = output.Say(c.out, output.Ask())
	answer, ok := c.reader.read(ctx)
	switch {
	case !ok:
		return sayProblem(c.errs, output.SessionsStopped()), false
	case !yes(answer):
		return sayDone(c.out, output.SessionsKept()), false
	}
	return exitOK, true
}

// keptFolders lists the kept sessions under root, newest first, with their
// copies and what each folder says of itself.
func keptFolders(root string, now time.Time) ([]keptFolder, error) {
	folders, err := sessionFolders(root)
	if err != nil {
		return nil, err
	}
	kept := make([]keptFolder, 0, len(folders))
	for _, f := range folders {
		k := readKept(filepath.Join(root, f.name), f.made, now)
		kept = append(kept, k)
	}
	slices.SortFunc(kept, func(a, b keptFolder) int { return b.shown.Began.Compare(a.shown.Began) })
	return kept, nil
}

// readKept reads a session's folder through a root, so no name and no link
// leads outside it. A folder from before RD-70, with no about file, or one
// that reopening gave it, is named by its copies alone, found anew each time;
// one without it made in the last minute is taken as open, as one being made
// has none for a moment.
func readKept(dir string, made, now time.Time) keptFolder {
	k := keptFolder{dir: dir, shown: output.KeptSession{Began: made}}
	r, err := os.OpenRoot(dir)
	if err != nil {
		return k
	}
	defer r.Close() //nolint:errcheck // read only.
	a, ok := aboutIn(r)
	if !ok {
		k.shown.Open = now.Sub(made) < time.Minute
		a.Guessed = true
	}
	k.about = a
	if a.Guessed {
		a.Paths = oldCopies(r)
	}
	for i, p := range a.Paths {
		name := copyName(i, p)
		if a.Guessed {
			name = path.Join(strconv.Itoa(i+1), p)
		}
		if info, err := r.Lstat(name); err == nil && info.Mode().IsRegular() {
			k.files = append(k.files, filepath.Join(dir, filepath.FromSlash(name)))
		}
		k.shown.Names = append(k.shown.Names, path.Base(p))
	}
	if ok {
		k.shown.Host, k.shown.Open = a.Host, a.Open
		k.shown.Why, k.shown.Known = keptWhy(a.Kept)
	}
	return k
}

// oldCopies are the names of the copies in a folder from before RD-70: the
// first regular file in each numbered folder, in their numbers' order.
func oldCopies(r *os.Root) []string {
	var names []string
	for i := 1; ; i++ {
		entries, err := fs.ReadDir(r.FS(), strconv.Itoa(i))
		if err != nil { // past the last one
			return names
		}
		for _, e := range entries {
			if e.Type().IsRegular() {
				names = append(names, e.Name())
				break
			}
		}
	}
}

// editorProblem says why the editor did not start: its own problem when it
// did not, or one with the settings.
func editorProblem(err error, settingsFile string) string {
	if launchErr, ok := errors.AsType[*LaunchError](err); ok {
		return launchErr.Problem(settingsFile)
	}
	return startProblem(err, settingsFile)
}
