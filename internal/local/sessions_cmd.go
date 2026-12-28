package local

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// A sessionsCmd is redit-local sessions: it lists the kept sessions under
// root, newest first, opens one's copies in the chosen editor, and removes
// one or all after asking, never one that is open now (RD-70).
type sessionsCmd struct {
	asker

	root         string
	settingsFile string
	now          time.Time
}

// A keptFolder is a kept session's folder, its copies, what it says of
// itself, and what it is shown as.
type keptFolder struct {
	dir       string
	files     []string
	available []string
	missing   []string
	about     sessionAbout
	shown     output.KeptSession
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
	c := sessionsCmd{
		asker:        newAsker("sessions", in, out, errs),
		root:         root,
		settingsFile: f.settings,
		now:          time.Now(),
	}
	defer c.reader.stop()
	return c.run(ctx, args)
}

func (c sessionsCmd) run(ctx context.Context, args []string) int {
	kept, err := keptFolders(c.root, c.now)
	if err != nil {
		return sayProblem(c.errs, output.FolderNotListed(c.root, err))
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
	release, err := lockSessions(c.root, changeLock, true)
	if err != nil {
		return sayProblem(c.errs, output.FolderNotListed(c.root, err))
	}
	defer release()
	r, err := os.OpenRoot(k.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return sayProblem(c.errs, output.SessionGone(n))
	}
	if err != nil {
		return sayProblem(c.errs, output.FolderNotListed(k.dir, err))
	}
	defer func() { _ = r.Close() }()
	return c.openCopies(n, r, readKeptIn(r, k.dir, k.shown.Began, c.now))
}

func (c sessionsCmd) openCopies(n int, r *os.Root, k keptFolder) int {
	if k.shown.Open {
		return sayProblem(c.errs, output.SessionOpenNow(n))
	}
	if len(k.files) == 0 {
		return sayProblem(c.errs, output.SessionNoCopies(n))
	}
	settings, err := LoadSettings(c.settingsFile)
	if err != nil {
		return sayProblem(c.errs, startProblem(err, c.settingsFile))
	}
	k.about.Reopened = c.now
	if err := stageAbout(r, k.about); err != nil {
		return sayProblem(c.errs, output.SessionNotMarked(n, k.dir, err))
	}
	rule := settings.ChosenEditor()
	wait, startErr := rule.Start(k.files, settings.WindowPerFile)
	if wait == nil {
		if err := r.Remove(aboutFile + ".new"); err != nil {
			_ = output.Say(c.errs, output.SessionNotMarked(n, k.dir, err))
		}
	} else {
		go func() { _ = wait() }()
		if err := r.Rename(aboutFile+".new", aboutFile); err != nil {
			return sayProblem(c.errs, output.SessionRetentionFailed(n, k.dir, err))
		}
	}
	if startErr != nil {
		return sayProblem(c.errs, editorProblem(startErr, c.settingsFile))
	}
	status := sayDone(c.out, output.SessionOpened(k.available, rule.Display))
	if len(k.missing) != 0 {
		return sayProblem(c.errs, output.SessionMissing(k.missing, k.dir))
	}
	return status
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
	r, err := os.OpenRoot(dir)
	if err != nil {
		return keptFolder{dir: dir, shown: output.KeptSession{Began: made}}
	}
	defer r.Close() //nolint:errcheck // read only.
	return readKeptIn(r, dir, made, now)
}

func readKeptIn(r *os.Root, dir string, made, now time.Time) keptFolder {
	k := keptFolder{dir: dir, shown: output.KeptSession{Began: made}}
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
			name = p
		}
		if info, err := r.Lstat(name); err == nil && info.Mode().IsRegular() {
			k.files = append(k.files, filepath.Join(dir, filepath.FromSlash(name)))
			k.available = append(k.available, path.Base(p))
		} else {
			k.missing = append(k.missing, path.Base(p))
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
	for i := 1; i <= proto.MaxFiles; i++ {
		dir := strconv.Itoa(i)
		entries, err := fs.ReadDir(r.FS(), dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.Type().IsRegular() {
				names = append(names, path.Join(dir, e.Name()))
				break
			}
		}
	}
	return names
}

// editorProblem says why the editor did not start: its own problem when it
// did not, or one with the settings.
func editorProblem(err error, settingsFile string) string {
	if launchErr, ok := errors.AsType[*LaunchError](err); ok {
		return launchErr.Problem(settingsFile)
	}
	return startProblem(err, settingsFile)
}
