package remote

import (
	"cmp"
	"context"
	"errors"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/orderofdan/redit/internal/idle"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// How long redit waits for the helper without a byte moving (idle.Conn), so
// a large session on a slow link takes as long as it needs: to open the
// editor, to return the edited content, and to take the last message.
const (
	openTimeout   = time.Minute
	fetchTimeout  = 30 * time.Second
	finishTimeout = 3 * time.Second
)

// Exit statuses (decision 0004): 0 when the change was written or nothing
// changed, 1 for cancel and every failure.
const (
	exitOK     = 0
	exitFailed = 1
)

// Editor is one run of redit as an editor: where its files are, the terminal
// it asks on and prints status lines to, where problems go, the signals that
// cancel, the server's name for the helper to show, and the terminal editor
// that stands in when no redit-local answers.
type Editor struct {
	Places Places
	TTY    *os.File
	Errors io.Writer
	Stop   <-chan os.Signal
	Host   string
	// FindFallback chooses the terminal editor to run when no redit-local
	// answers, and Exec runs it in redit's place, returning only when it
	// could not.
	FindFallback func() (string, error)
	Exec         func(program string, args []string) error
	// handshake is how long a socket has to pass the handshake; zero means
	// handshakeTimeout. Tests shorten it, so a silent socket takes no seconds.
	handshake time.Duration
	// ParentArgs is the command line of the program that started redit,
	// which names the real files behind sudoedit's copies.
	ParentArgs []string
	// AskForOne asks which computer even when only one answers and it is not
	// proven to be the one the user is at (REDIT_CHOOSE_COMPUTER).
	AskForOne bool
	// CreateAsks asks before opening a file that does not exist
	// (REDIT_CREATE).
	CreateAsks bool
	// Program is the redit running, which may be a copy of Places.Installed.
	Program string
	// mine says whether a socket belongs to this SSH connection; nil means
	// thisConnection. Tests replace it, since their helpers run in the test's
	// own process.
	mine func(net.Conn) bool
}

// Edit runs one session for the files on the command line and returns the
// exit status. A file is written only when the user applied and its content
// changed. The first signal on Stop cancels whatever the session is doing:
// the question, waiting for the helper, or a write about to start. When no
// helper answers, a terminal editor takes the files instead, before redit's
// own limits on them, which belong to the way to redit-local.
func (ed Editor) Edit(ctx context.Context, args []string) int {
	parsed, err := core.ParseArgs(args)
	if err != nil {
		return ed.problem(output.Problem("", err))
	}
	naming := nameFiles(parsed.Files, ed.ParentArgs)
	names := naming.names
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		select {
		case <-ed.Stop:
			cancel()
		case <-ctx.Done():
		}
	}()
	ed.offerKept(ctx)
	if ctx.Err() != nil { // a signal at its question
		ed.say(cancelledLine{parsed.Files, names}.String())
		return exitFailed
	}
	if ed.CreateAsks && !ed.mayCreate(ctx, parsed.Files, names) {
		return exitFailed
	}
	c, err := ed.connect(ctx)
	raw := c.Raw
	if ctx.Err() != nil || errors.Is(err, errNotChosen) { // a signal, or C at the question
		if err == nil {
			_ = raw.Close()
		}
		ed.say(cancelledLine{parsed.Files, names}.String())
		return exitFailed
	}
	if errors.Is(err, ErrNoHelper) || errors.Is(err, errHere) {
		return ed.fallback(ctx, args, cancelledLine{parsed.Files, names}, errors.Is(err, errHere))
	}
	if err != nil {
		return ed.problem(ed.connectProblem(err))
	}
	defer raw.Close() //nolint:errcheck // the session's outcome is decided; closing adds nothing.
	return ed.withHelper(ctx, c, parsed, naming)
}

// mayCreate asks, before anything is opened, whether to open the files that
// do not exist, to be created when the user applies; it gives true when there
// are none or the user pressed Y; otherwise it says the session was
// cancelled, after a problem with the terminal if there was one.
func (ed Editor) mayCreate(ctx context.Context, files, names []string) bool {
	existing, missing := splitMissing(files, names)
	if len(missing) == 0 {
		return true
	}
	ed.say(output.CreateAsk(missing))
	answer, err := AskCreate(ed.TTY, ctx.Done())
	if err != nil {
		ed.problem(output.Problem("", err))
	}
	if answer != core.Apply {
		ed.say(output.CancelledWithNew(existing, missing))
		return false
	}
	return true
}

// splitMissing names, before the files are read, those that exist and,
// apart, those redit would create; one that does not exist and cannot be
// created counts as existing, since it is refused later with its own line.
func splitMissing(files, names []string) (existing, missing []string) {
	for i, file := range files {
		if _, err := os.Lstat(file); errors.Is(err, fs.ErrNotExist) && newFileProblem(file) == "" {
			missing = append(missing, names[i])
		} else {
			existing = append(existing, names[i])
		}
	}
	return existing, missing
}

// cancelledLine is what a cancel before the files are read says: the files
// and their names, so a new one is said as not created.
type cancelledLine struct{ files, names []string }

func (c cancelledLine) String() string {
	return output.CancelledWithNew(splitMissing(c.files, c.names))
}

// connectProblem is ConnectProblem, except that a redit older than
// redit-local that is not the one setup installs, such as
// /usr/local/bin/redit for sudo visudo, says how to update it from setup's,
// when that one is there, since setup does not update it (RD-31).
func (ed Editor) connectProblem(err error) string {
	version, ok := errors.AsType[*proto.VersionError](err)
	if !ok || version.Theirs <= version.Ours || ed.Program == "" || ed.Places.Installed == "" {
		return ConnectProblem(err)
	}
	running, runErr := os.Stat(ed.Program)
	installed, installedErr := os.Stat(ed.Places.Installed)
	if runErr != nil || installedErr != nil ||
		os.SameFile(running, installed) { // the same, also through a link
		return ConnectProblem(err)
	}
	return output.VersionOfCopy(version, ed.Program, ed.Places.Installed, ownedBy(running, 0))
}

// errNotChosen is the question which computer to use, cancelled.
var errNotChosen = errors.New("no computer was chosen")

// errHere is T at the question which computer: a terminal editor on this
// server, as when no redit-local answers (RD-81).
var errHere = errors.New("the terminal editor here was chosen")

// connect finds the helper (Connect), saying which stale sockets it removed.
// When helpers on several computers answer and none is known to be this
// connection's, as inside tmux, or one does and AskForOne is set, it asks
// which computer the user is at, by number, and connects to that one; C
// cancels, and T chooses a terminal editor on this server (RD-81).
func (ed Editor) connect(ctx context.Context) (Connection, error) {
	o := ConnectOptions{
		Handshake: cmp.Or(ed.handshake, handshakeTimeout),
		Mine:      ed.mine,
		AskForOne: ed.AskForOne,
	}
	if o.Mine == nil {
		o.Mine = thisConnection
	}
	c, err := Connect(ctx, ed.Places, o)
	ed.sayStale(c.Found, errors.Is(err, ErrNoHelper))
	if err != nil || len(c.Choices) == 0 {
		return c, err
	}
	choices := c.Choices[:min(len(c.Choices), 9)] // one key each
	computers := make([]string, len(choices))
	for i, choice := range choices {
		computers[i] = choice.Computer
	}
	// T only when a terminal editor would start here (RD-98).
	_, fallbackErr := ed.FindFallback()
	terminal := fallbackErr == nil
	for _, line := range output.ChooseComputer(computers, terminal) {
		ed.say(line)
	}
	number, answer, err := AskChoice(ed.TTY, ctx.Done(), len(choices), terminal)
	switch {
	case err != nil:
		return Connection{}, err
	case answer == core.Here:
		return Connection{}, errHere
	case number == 0:
		return Connection{}, errNotChosen
	}
	chosen, err := ConnectTo(ctx, choices[number-1], o.Handshake)
	ed.sayStale(chosen.Found, false)
	return chosen, err
}

// sayStale says which stale redit-NAME.sock sockets Connect removed,
// whatever came after, and which stale sockets it could not remove. When no helper answered and no socket
// accepted, one of them most likely stopped this connection's forward, since
// a stale socket of this computer's stops it for every later connection, so
// it says to reconnect.
func (ed Editor) sayStale(found Found, noHelper bool) {
	for _, failed := range found.NotRemoved {
		ed.problem(output.StaleNotRemoved(failed.Path, failed.Err, !failed.OneConnection))
	}
	if len(found.Removed) > 0 {
		ed.say(output.StaleRemoved(found.Removed, noHelper && !found.Reached))
	}
}

// withHelper edits the files through the helper that answered, after
// checking that redit can: each exists and is a text file it may write, each
// is named once, and together they fit in one message. A helper not proven to
// be on the computer the user is at is named when the files open.
func (ed Editor) withHelper(ctx context.Context, c Connection, parsed core.Args, n naming) int {
	targets, problem := readTargets(parsed.Files, n)
	if problem != "" {
		return ed.problem(problem)
	}
	s := session{ed: ed, ctx: ctx, conn: c.Conn, raw: c.Raw, targets: targets, copies: n.copies}
	if !c.Proven {
		s.computer = c.Computer
	}
	return s.run(parsed.Line)
}

// naming is how a session's files are named: the path to show for each,
// which is the real file when the file is a caller's temporary copy, the
// names messages use, and the copies found (RD-3.9).
type naming struct {
	shown, names []string
	copies       []core.Copy
}

// nameFiles names the files, taking the real files of a caller's copies from
// their paths and the command line of the program that started redit
// (core.CopiesOf). Problem lines that give a command or a place to look, or
// say the state of the file at its path, keep the path of the copy, the file
// redit writes; the others say the name (RD-97).
func nameFiles(files, parent []string) naming {
	n := naming{shown: slices.Clone(files)}
	abs := slices.Clone(files)
	for i, file := range files {
		if a, err := filepath.Abs(file); err == nil {
			abs[i] = a
		}
	}
	for i, c := range core.CopiesOf(abs, parent) {
		if c.Real != "" {
			n.shown[i] = c.Real
			n.copies = append(n.copies, c)
		}
	}
	n.names = core.DisplayNames(n.shown)
	return n
}

// A target is a file the session edits: its path as named, the path shown
// for it, the name messages use, and the content sent, which is empty for a
// file that does not exist yet and is created when the user applies.
type target struct {
	file, shown, name string
	original          []byte
	info              os.FileInfo
	at                *readAt // where the name led when read; nil for a new file
	isNew             bool
}

// readAt is where a file's name led when redit read it: the path, links
// followed (RD-74), and that path's folder then (RD-91).
type readAt struct {
	resolved string
	folder   os.FileInfo
}

// callerReal is the real file behind a caller's copy, or "" for a file the
// user named itself: nameFiles changes only a copy's shown path.
func (t target) callerReal() string {
	if t.shown != t.file {
		return t.shown
	}
	return ""
}

// sameAs says whether two targets are one file: the same file for two that
// exist, the same path for two new ones.
func (t target) sameAs(u target) bool {
	switch {
	case t.isNew && u.isNew:
		return filepath.Base(t.file) == filepath.Base(u.file) && sameFolder(t.file, u.file)
	case t.isNew || u.isNew:
		return false
	default:
		return os.SameFile(t.info, u.info)
	}
}

// readTargets reads each file to edit, with its name for messages, or gives
// the line that says why it cannot: the first file redit refuses, a file
// named twice, through a link or another path, more files than one session
// takes, or files too large together for one message.
func readTargets(files []string, n naming) ([]target, string) {
	if len(files) > proto.MaxFiles { // before reading any
		return nil, output.TooMany(len(files))
	}
	targets := make([]target, 0, len(files))
	total := 0
	for i, file := range files {
		t, problem := readTarget(file)
		if problem != "" {
			return nil, problem
		}
		if slices.ContainsFunc(targets, t.sameAs) {
			return nil, output.NamedTwice(file)
		}
		t.shown, t.name = n.shown[i], n.names[i]
		total += len(t.original)
		targets = append(targets, t)
	}
	if total > proto.MaxTotalSize {
		return nil, output.TooMuch()
	}
	return targets, ""
}

// sameFolder says whether two files' folders are one, also through a link.
func sameFolder(a, b string) bool {
	aInfo, aErr := os.Stat(folderOf(a))
	bInfo, bErr := os.Stat(folderOf(b))
	return aErr == nil && bErr == nil && os.SameFile(aInfo, bInfo)
}

// readTarget reads a file to edit, or takes one that does not exist as new
// when it may be created, or gives the line that says why it cannot.
func readTarget(file string) (target, string) {
	original, info, err := readOriginal(file)
	if errors.Is(err, fs.ErrNotExist) {
		if problem := newFileProblem(file); problem != "" {
			return target{}, problem
		}
		return target{file: file, isNew: true}, ""
	}
	if err != nil {
		return target{}, FileProblem(file, err)
	}
	// The path the name leads to, which must be the file just read, so a link
	// changed meanwhile is not taken for it (RD-74).
	resolved, err := filepath.EvalSymlinks(file)
	if err != nil {
		return target{}, FileProblem(file, err)
	}
	if at, statErr := os.Stat(resolved); statErr != nil || !os.SameFile(at, info) {
		return target{}, output.LeadsElsewhere(file)
	}
	folder, err := os.Stat(filepath.Dir(resolved))
	if err != nil { // only a race at the read: the folder check must not turn off (RD-91)
		return target{}, FileProblem(file, err)
	}
	return target{file: file, original: original, info: info, at: &readAt{resolved, folder}}, ""
}

// newFileProblem says why a file that does not exist cannot be created, or
// gives "": it is a link that leads nowhere, which redit does not create
// through; its folder does not exist; or the user may not write the folder.
func newFileProblem(file string) string {
	if isLink(file) {
		return output.BrokenLink(file, linkTarget(file))
	}
	if os.IsPathSeparator(file[len(file)-1]) { // a name for a folder, not a file
		return output.Folder(file)
	}
	dir := folderOf(file)
	//nolint:gosec // G703: the folder of the file the user asked redit to edit.
	switch info, err := os.Stat(dir); {
	case errors.Is(err, fs.ErrNotExist):
		if link := brokenLinkIn(file); link != "" {
			target := linkTarget(link)
			return output.LinkInPathBroken(
				file,
				link,
				target,
				core.FolderToMake(folderOf(file), link, target),
			)
		}
		return output.MissingFolder(file, dir)
	case err != nil || !info.IsDir(): // a file as a folder gives ENOTDIR before this
		return FileProblem(file, err)
	}
	if err := mayCreateIn(dir); err != nil {
		return FileProblem(file, err)
	}
	return ""
}

// readOriginal reads a file to edit, refusing before anything is sent a file
// that is missing, a folder, special, too large, not writable or not text.
// The file's information lets readTargets find a file named twice.
func readOriginal(file string) ([]byte, os.FileInfo, error) {
	info, err := os.Stat(file)
	switch {
	case err != nil:
		return nil, nil, err //nolint:wrapcheck // FileProblem reads it as it is.
	case info.IsDir():
		return nil, nil, ErrFolder
	case !info.Mode().IsRegular():
		return nil, nil, ErrNotRegular
	case info.Size() > proto.MaxFileSize:
		return nil, nil, core.ErrTooLarge
	}
	err = writable(file)
	if err != nil {
		return nil, nil, err
	}
	content, info, err := readBounded(file, 0)
	if err != nil {
		return nil, nil, err
	}
	return content, info, core.Editable(content)
}

func (ed Editor) problem(line string) int {
	_ = output.Say(ed.Errors, line) // nowhere else to report it
	return exitFailed
}

func (ed Editor) say(line string) {
	_ = output.Say(ed.TTY, line) // the terminal is gone if this fails, and the answer decides
}

// session is the files sent to a helper that passed the handshake.
type session struct {
	ed         Editor
	ctx        context.Context //nolint:containedctx // the session's lifetime, ended by a signal.
	conn       *proto.Conn
	raw        *idle.Conn
	targets    []target
	computer   string      // the helper's computer, named when it is not proven
	copies     []core.Copy // the callers' copies among the files, said when they open
	askedTwice bool
	// waits says the editor's close applies (decision 0005); closed that the
	// helper said so. read is the helper's next message while it is read
	// during the question, and wake is closed when that message is closed.
	waits, closed bool
	read          chan received
	wake          chan struct{}
}

// received is a message read from the helper, or why it could not be.
type received struct {
	m   proto.Message
	err error
}

// names are the files' names for messages, in order.
func (s *session) names() []string {
	names := make([]string, len(s.targets))
	for i, t := range s.targets {
		names[i] = t.name
	}
	return names
}

// splitNew names the targets that existed and, apart, the new ones.
func splitNew(targets []target) (existing, fresh []string) {
	for _, t := range targets {
		if t.isNew {
			fresh = append(fresh, t.name)
		} else {
			existing = append(existing, t.name)
		}
	}
	return existing, fresh
}

// run sends the files, then asks until the user decides.
func (s *session) run(line int) int {
	files := make([]proto.File, len(s.targets))
	for i, t := range s.targets {
		files[i] = proto.File{Path: displayPath(t.shown), Content: t.original}
	}
	open := proto.Message{
		Type: proto.TypeOpen, Host: proto.Printable(s.ed.Host), Line: line, Files: files,
	}
	opened, err := s.exchange(open, openTimeout, proto.TypeOpened)
	if err != nil {
		if s.ctx.Err() != nil {
			return s.cancel()
		}
		s.finish(proto.OutcomeFailed)
		return s.ed.problem(OpenProblem(s.names(), err))
	}
	s.waits = opened.Waits
	if _, fresh := splitNew(s.targets); len(fresh) > 0 {
		s.ed.say(output.NewFiles(fresh))
	}
	s.ed.say(output.Opened(s.names(), opened.Editor, s.computer, s.copies, s.waits))
	for {
		answer, err := Ask(s.ed.TTY, s.ctx.Done(), s.listen())
		if err != nil {
			return s.fail(err)
		}
		if answer != core.Apply && answer != core.Closed {
			return s.cancel()
		}
		if status, done := s.apply(); done {
			return status
		}
	}
}

// listen reads the helper's next message while the user is asked, when the
// editor waits and has not closed yet, so the close, which the helper sends
// then, or a lost connection ends the question; it gives the channel closed
// when one does, or nil.
// A message read this way that is not the close is the reply to the next
// exchange (receive).
func (s *session) listen() <-chan struct{} {
	if !s.waits || s.closed {
		return nil
	}
	if s.read == nil {
		// The question has no time limit; the next exchange sets one.
		_ = s.raw.Wait(0)
		read, wake := make(chan received, 1), make(chan struct{})
		go func() {
			m, err := s.conn.Receive()
			// A lost connection ends the question too: the next exchange
			// says so at once, rather than after the user presses Enter.
			if err != nil || m.Type == proto.TypeClosed {
				close(wake)
			}
			read <- received{m: m, err: err}
		}()
		s.read, s.wake = read, wake
	}
	return s.wake
}

// receive reads the helper's reply: the message read during the question,
// when there is one, under the deadline the exchange set, or the next one;
// the editor's close, which can come at any time, is noted and passed over.
func (s *session) receive() (proto.Message, error) {
	for {
		var r received
		if s.read != nil {
			r = <-s.read
			s.read, s.wake = nil, nil
		} else {
			r.m, r.err = s.conn.Receive()
		}
		if r.err != nil || r.m.Type != proto.TypeClosed {
			return r.m, r.err
		}
		s.closed = true
	}
}

// apply fetches the edited contents and writes each file that changed. It
// returns done false when the user is asked again: nothing changed the first
// time, or an edited copy is not text or could not be read.
func (s *session) apply() (int, bool) {
	content, err := s.exchange(
		proto.Message{Type: proto.TypeFetch},
		fetchTimeout,
		proto.TypeContent,
	)
	if err == nil && len(content.Files) != len(s.targets) {
		err = proto.ErrBadMessage
	}
	if proto.Reported(err, proto.CodeNotRead) {
		s.ed.problem(output.CopyNotRead(s.names())) // a copy may be fixed, as when it is not text
		return 0, false
	}
	if err != nil {
		return s.fail(err), true
	}
	if s.ctx.Err() != nil { // a signal came while the content was on its way
		return s.cancel(), true
	}
	decisions, ok := s.decide(content.Files)
	switch {
	case !ok:
		return 0, false
	case slices.ContainsFunc(decisions, func(d core.Decision) bool { return d.Changed }):
		return s.write(decisions), true
	case !s.askedTwice && !s.closed: // after a close the editor holds nothing unsaved
		s.askedTwice = true
		s.ed.say(output.NothingChangedWithNew(splitNew(s.targets)))
		return 0, false
	default:
		s.finish(proto.OutcomeUnchanged)
		existing, fresh := splitNew(s.targets)
		if len(existing) > 0 {
			s.ed.say(output.Unchanged(existing))
		}
		if len(fresh) > 0 {
			s.ed.say(output.NotCreated(fresh))
		}
		return exitOK, true
	}
}

// decide compares each edited copy with its original. An edited copy that is
// not editable text is said, and nothing is written: the user is asked again.
func (s *session) decide(files []proto.File) ([]core.Decision, bool) {
	decisions := make([]core.Decision, len(files))
	for i, f := range files {
		decision, err := core.Decide(s.targets[i].original, f.Content)
		if err != nil {
			s.ed.problem(output.EditedNotText(s.targets[i].name, err))
			return nil, false
		}
		decisions[i] = decision
	}
	return decisions, true
}

// write writes the files that changed, all or none (WriteAll), and says how
// the session ended. When not every file was written, the outcome is a
// failure or a cancel, so the helper keeps the copies, and the status 1.
func (s *session) write(decisions []core.Decision) int {
	var changes []Change
	var unchanged []target
	for i, decision := range decisions {
		t := s.targets[i]
		if !decision.Changed {
			unchanged = append(unchanged, t)
			continue
		}
		change := Change{
			File:     t.file,
			Shown:    t.callerReal(),
			Content:  decision.Content,
			Original: t.original,
			New:      t.isNew,
			Read:     t.info,
		}
		if t.at != nil { // a file that existed (RD-74, RD-91)
			change.Resolved, change.Folder = t.at.resolved, t.at.folder
		}
		changes = append(changes, change)
	}
	if status, written := s.writeAll(changes); !written {
		return status
	}
	s.finish(proto.OutcomeSaved)
	s.sayWritten(decisions, changes, unchanged)
	return exitOK
}

// sayWritten says how each file ended after a write: Created for a new file
// redit made, and Saved for the others, a new one too when the user agreed
// to write over a file that appeared meanwhile; then the files left alone,
// those that existed apart from new ones left empty.
func (s *session) sayWritten(decisions []core.Decision, changes []Change, unchanged []target) {
	agreed := map[string]bool{}
	for i := range changes {
		agreed[changes[i].File] = changes[i].Agreed
	}
	for i, decision := range decisions {
		switch t := s.targets[i]; {
		case decision.Changed && t.isNew && !agreed[t.file]:
			s.ed.say(output.Created(t.name, decision.Repairs))
		case decision.Changed:
			s.ed.say(output.Saved(t.name, decision.Repairs))
		}
	}
	existing, fresh := splitNew(unchanged)
	if len(existing) > 0 {
		s.ed.say(output.AlsoUnchanged(existing))
	}
	if len(fresh) > 0 {
		s.ed.say(output.NotCreated(fresh))
	}
}

// writeAll writes the changes, asking before it writes over a file that
// changed on the server since it was sent, as often as that happens. It gives
// true when every file was written; otherwise the session has ended, with
// that status.
func (s *session) writeAll(changes []Change) (int, bool) {
	for {
		err := WriteAll(changes, s.ed.Places.Copies, s.ctx.Done(), s.sayWaiting)
		conflict, isConflict := errors.AsType[*ConflictError](err)
		switch {
		case err == nil:
			return exitOK, true
		case !isConflict:
			return s.notWritten(err), false
		}
		if status, overwrite := s.askOverwrite(conflict); !overwrite {
			return status, false
		}
		// Write over what each file held when the user was asked, and over
		// nothing else: a change made during the question is asked about too.
		conflict.Agree(changes)
	}
}

// sayWaiting says that redit waits for another program's lock on a file of
// the session, by the name the user knows it by (RD-80).
func (s *session) sayWaiting(file string) {
	s.ed.say(waitingLine(nameIn(s.targets, file)))
}

// askOverwrite says which files changed on the server since redit sent them
// and asks whether to write over them (owner, 2026-12-20). It gives true when
// the user pressed O; otherwise the session has ended, with that status.
func (s *session) askOverwrite(conflict *ConflictError) (int, bool) {
	var names []string
	for _, t := range s.targets {
		if slices.Contains(conflict.Files, t.file) {
			names = append(names, t.name)
		}
	}
	s.ed.say(output.Conflict(names, len(s.targets), conflict.Replaced))
	answer, err := AskConflict(s.ed.TTY, s.ctx.Done())
	switch {
	case err != nil:
		return s.fail(err), false
	case answer != core.Apply:
		return s.cancel(), false
	default:
		return 0, true
	}
}

// notWritten ends a session whose files WriteAll did not write.
func (s *session) notWritten(err error) int {
	batch, ok := errors.AsType[*BatchError](err)
	if !ok {
		return s.fail(err)
	}
	outcome, problems, status := notWrittenEnd(s.targets, batch)
	s.finish(outcome)
	for _, line := range problems {
		s.ed.problem(line)
	}
	if status != "" {
		s.ed.say(status)
	}
	return exitFailed
}

// nameIn is the name a session's file is said by, as Saved and Waiting say
// it, or the path itself for a file not among targets.
func nameIn(targets []target, file string) string {
	for i := range targets {
		if targets[i].file == file {
			return targets[i].name
		}
	}
	return file
}

// notWrittenEnd is how a session ends when WriteAll wrote none of its files:
// the outcome for the helper; the problem lines, first the file that failed
// unless a signal stopped the write, then each file that could not be put
// back, which may be incomplete; and the line that names the rest, which are
// untouched, or "" when there are none.
func notWrittenEnd(targets []target, batch *BatchError) (proto.Outcome, []string, string) {
	stopped := errors.Is(batch.Err, ErrStopped)
	var untouched []target
	for _, t := range targets {
		failed := !stopped && t.file == batch.File
		notPutBack := slices.ContainsFunc(batch.NotPutBack,
			func(w *WriteError) bool { return w.File == t.file })
		if !failed && !notPutBack {
			untouched = append(untouched, t)
		}
	}
	outcome, problems := proto.OutcomeCancelled, []string(nil)
	if !stopped {
		outcome, problems = proto.OutcomeFailed, []string{
			WriteProblem(batch.File, nameIn(targets, batch.File), batch.Err),
		}
	}
	for _, w := range batch.NotPutBack {
		if errors.Is(w.Err, ErrNotMade) {
			problems = append(problems, output.NotMade(w.File))
			continue
		}
		if errors.Is(w.Err, ErrChangedMeanwhile) {
			problems = append(problems, output.ChangedMeanwhile(w.File, w.Kept))
			continue
		}
		problems = append(problems, output.NotPutBack(w.File, w.Kept, w.Err))
	}
	switch {
	case stopped:
		return outcome, problems, output.CancelledWithNew(splitNew(untouched))
	case len(untouched) > 0:
		return outcome, problems, output.NoneWrittenWithNew(splitNew(untouched))
	default:
		return outcome, problems, ""
	}
}

// exchange sends a message and waits for a reply of the wanted type, until
// the connection moves nothing for the timeout or a signal cancels the
// session.
func (s *session) exchange(
	m proto.Message,
	timeout time.Duration,
	want proto.Type,
) (proto.Message, error) {
	if err := s.raw.Wait(timeout); err != nil {
		return proto.Message{}, err
	}
	// A signal ends the wait at once. Before returning, the exchange waits for
	// that to have happened, so it cannot cut short the next deadline.
	ended := make(chan struct{})
	stopWaiting := context.AfterFunc(s.ctx, func() {
		defer close(ended)
		s.raw.Stop()
	})
	defer func() {
		if !stopWaiting() {
			<-ended
		}
	}()
	err := s.conn.Send(m)
	var reply proto.Message
	if err == nil {
		reply, err = s.receive()
	}
	if err == nil && reply.Type != want {
		err = proto.ErrBadMessage
	}
	return reply, err
}

// finish tells the helper how the session ended, so it keeps or deletes the
// edited copy. The outcome is already decided, so a helper that is gone, or
// stopped reading, changes nothing: the message gets a few seconds at most.
func (s *session) finish(outcome proto.Outcome) {
	if s.raw.Wait(finishTimeout) == nil {
		_ = s.conn.Send(proto.Message{Type: proto.TypeDone, Outcome: outcome})
	}
}

// cancel ends the session without writing, by the user's choice or a signal.
func (s *session) cancel() int {
	s.finish(proto.OutcomeCancelled)
	s.ed.say(output.CancelledWithNew(splitNew(s.targets)))
	return exitFailed
}

// fail ends the session after an error: nothing is written, and the helper
// keeps the edited copy. A signal that ended a wait is a cancel.
func (s *session) fail(err error) int {
	if s.ctx.Err() != nil {
		return s.cancel()
	}
	s.finish(proto.OutcomeFailed)
	return s.ed.problem(SessionProblem(s.names(), err))
}

// displayPath is the file's absolute path for the helper to show, made
// printable and short enough as the protocol requires. A caller's copy named
// by a bare name, such as crontab (core.CopiesOf), becomes that name in
// redit's working folder, a path that only shows when two files in a session
// share the name, since the helper names each file by its base name.
func displayPath(file string) string {
	if abs, err := filepath.Abs(file); err == nil {
		file = abs
	}
	return proto.DisplayPath(file)
}
