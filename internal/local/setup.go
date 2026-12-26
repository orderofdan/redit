package local

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// A Setup prepares one server for redit: redit-local setup HOST. It lists
// each change and makes only those the user agrees to.
type Setup struct {
	Host       string
	Name       string // this computer's name, from core.ComputerName
	Port       int
	KeyFile    string
	ConfigFile string // the user's SSH config
	Server     Server
	Resolve    func(ctx context.Context, host string) (string, error) // what ssh -G HOST prints
	// ResolveTagged is Resolve with the tag of redit-local ssh.
	ResolveTagged func(ctx context.Context, host string) (string, error)
	// SSHVersions is what ssh -V prints for each ssh on this computer;
	// without it, or with one older than 9.4, setup writes the Host form of
	// its lines (core.HostHeader).
	SSHVersions func(ctx context.Context) ([]string, error)
	Answers     *bufio.Reader
	Out         io.Writer
	Errors      io.Writer
	// Check makes it redit-local doctor HOST: each change setup would offer
	// is said, nothing is asked or changed, and the last line says whether
	// the server is ready or setup is needed.
	Check bool

	// serverKey is the key the server gets, its own (RD-67); serverKeyNew
	// says this computer keeps none for it yet.
	serverKey    []byte
	serverKeyNew bool
	// serverChanged is whether setup changed the server, said when it stops
	// or fails before the SSH config (RD-102).
	serverChanged bool
	editor        *editorChoice                                         // asked first when set
	reditFor      func(system, machine string) ([]byte, error)          // ReditFor; tests replace it
	putConfig     func(file string, content []byte, existed bool) error // putConfig; tests replace it
	reader        *answerReader
	cancelled     bool   // the user stopped setup at a question
	afterEnd      string // a line said after setup's last line, or "" for none
	skipped       int    // in a check, changes setup cannot make, said as Skipped lines
	// forwardIgnored is setup's block already in the config, which ssh does
	// not use (RD-95).
	forwardIgnored bool
	needed         int // changes to the server and the config listed
	agreed         int // of those, the ones agreed to
}

// Run prepares the server and returns setup's exit status.
func (s *Setup) Run(ctx context.Context) int {
	if core.CheckHost(s.Host) != nil {
		return s.problem(output.BadHost(s.Host))
	}
	s.reader = newAnswerReader(s.Answers)
	defer s.reader.stop()
	keyText, release, ok := s.prepareHere(ctx)
	if !ok {
		return exitFailed
	}
	defer release()
	tagged := tagsWork(ctx, s.SSHVersions)
	if !tagged && s.taggedBlockThere() {
		return s.problem(output.ConfigNeedsNewerSSH(s.ConfigFile, s.Host))
	}
	probe, err := ProbeServer(ctx, s.Server, s.Name)
	if err != nil && s.Check && ctx.Err() != nil {
		return exitFailed // doctor says it was stopped
	}
	if err != nil {
		return s.problem(ServerProblem(s.Host, err))
	}
	program, err := s.program(probe.System, probe.Machine)
	if err != nil {
		return s.problem(ReditProblem(s.Host, err))
	}
	config, ok := s.planConfig(probe, tagged)
	if !ok {
		return exitFailed
	}
	config.changed = config.changed && !s.forwardElsewhere(ctx, config)
	s.checkForward(ctx, config)
	install := s.planServer(ctx, probe, keyText, program)
	config.agreed = config.changed && s.ask(ctx, config.question, true)
	if s.cancelled || ctx.Err() != nil {
		s.say(output.SetupStopped(s.Host))
		return exitFailed
	}
	return s.finish(ctx, probe, install, config)
}

// finish applies what was agreed, then offers the change that needs root as
// an extra; doctor says that line before its verdict on the server.
func (s *Setup) finish(
	ctx context.Context,
	probe core.Probe,
	install core.Install,
	config configChange,
) int {
	if s.Check {
		s.unlink(ctx, probe)
		return s.apply(ctx, install, config)
	}
	status := s.apply(ctx, install, config)
	if status == exitOK {
		s.unlink(ctx, probe)
	}
	return status
}

// chooseEditor asks which editor redit-local opens files in, when setup was
// given the question, before anything about the server; false when the user
// stopped or the choice could not be saved.
func (s *Setup) chooseEditor(ctx context.Context) bool {
	if s.editor == nil {
		return true
	}
	err := s.editor.ask(s.say, func() (string, bool) { return s.reader.read(ctx) })
	switch {
	case errors.Is(err, errStopped):
		s.say(output.SetupStopped(s.Host))
		return false
	case err != nil:
		return s.fail(saveProblem(err, s.editor.file))
	}
	return true
}

func (s *Setup) program(system, machine string) ([]byte, error) {
	if s.reditFor != nil {
		return s.reditFor(system, machine)
	}
	return ReditFor(system, machine)
}

// An answerReader reads one line of the user's answers each time a question
// asks for one, and never between questions, when ssh may be asking on the
// same terminal for a password or a host key.
type answerReader struct {
	requests chan struct{}
	replies  chan string
}

func newAnswerReader(r *bufio.Reader) *answerReader {
	a := &answerReader{requests: make(chan struct{}), replies: make(chan string, 1)}
	go func() {
		for range a.requests {
			line, _ := r.ReadString(
				'\n',
			) // the end of the input, or an error, gives "", which is no
			a.replies <- line
		}
	}()
	return a
}

// read gives the next line, or false when ctx ends first.
func (a *answerReader) read(ctx context.Context) (string, bool) {
	select {
	case a.requests <- struct{}{}:
	case <-ctx.Done():
		return "", false
	}
	select {
	case line := <-a.replies:
		return line, ctx.Err() == nil
	case <-ctx.Done():
		return "", false
	}
}

func (a *answerReader) stop() { close(a.requests) }

// yes is whether an answer to output.Ask agrees: y or yes, in any case.
func yes(answer string) bool {
	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes"
}

// An asker asks before a command of redit-local's removes anything: sessions
// or servers.
type asker struct {
	command   string
	reader    *answerReader
	out, errs io.Writer
}

// agree asks the change's question; when the user does not agree, or stops
// redit-local first, it says so and gives the status to end with.
func (c asker) agree(ctx context.Context, change string) (int, bool) {
	_ = output.Say(c.out, change)
	_ = output.Say(c.out, output.Ask())
	answer, ok := c.reader.read(ctx)
	switch {
	case !ok:
		return sayProblem(c.errs, output.RemoveStopped(c.command)), false
	case !yes(answer):
		return sayDone(c.out, output.NothingRemoved()), false
	}
	return exitOK, true
}

// newAsker asks for command on in; its reader stops with a.reader.stop.
func newAsker(command string, in io.Reader, out, errs io.Writer) asker {
	return asker{
		command: command,
		reader:  newAnswerReader(bufio.NewReader(in)),
		out:     out,
		errs:    errs,
	}
}

// key reads this computer's key, or makes it when there is none, or a new one
// when the file does not hold a key, or makes it private, keeping it, when
// others can read it (owner, 2026-12-21), each when the user agrees; without
// a key nothing else can work, so a refusal ends setup.
func (s *Setup) key(ctx context.Context) bool {
	key, err := ReadKey(s.KeyFile)
	switch {
	case errors.Is(err, errKeyNotPrivate):
		key, err = s.privateKey(ctx)
	case errors.Is(err, fs.ErrNotExist) || errors.Is(err, proto.ErrKeyFormat):
		key, err = s.newKey(ctx, errors.Is(err, fs.ErrNotExist))
	}
	if key == nil && err == nil {
		return false
	}
	if keyErr, ok := errors.AsType[*KeyError](err); ok {
		return s.fail(keyErr.Problem())
	}
	if err != nil {
		return s.fail(output.SetupFailed(s.Host, err))
	}
	return true
}

// prepareHere does what this computer needs before the server is asked
// anything: it asks for the editor when none is chosen, makes sure of this
// computer's own key, which redit-local stop and doctor use, takes the
// server's lock (lockServer), then gives the server's own key
// (serverKeyText) and the function that lets the lock go.
func (s *Setup) prepareHere(ctx context.Context) ([]byte, func(), bool) {
	if !s.chooseEditor(ctx) || !s.key(ctx) {
		return nil, nil, false
	}
	release, ok := s.lockServer(ctx)
	if !ok {
		return nil, nil, false
	}
	keyText, ok := s.serverKeyText()
	if !ok {
		release()
		return nil, nil, false
	}
	return keyText, release, true
}

// setupLockWait is how long setup waits between tries for a lock another
// process holds: a server's (RD-100) or the SSH config's (RD-102).
const setupLockWait = time.Second

// setupLockFile is the lock file of setup for host in the servers' folder,
// named by the SHA-256 of the name in lower case, so every letter case has
// the same and no name makes a path. The kept keys are compared with
// strings.EqualFold (findServerKey), which also folds a few letters outside ASCII that
// ToLower leaves, such as the long s; ssh's host names are ASCII in practice.
func setupLockFile(folder, host string) string {
	return filepath.Join(folder, ".setup-"+core.Sum([]byte(strings.ToLower(host)))[:16]+".lock")
}

// lockServer takes the lock that keeps one setup at a time for the server,
// in any letter case, so two never both make it a key (RD-100); while
// another setup holds it, it says so and tries again each second, until it
// gets it or ctx ends. Doctor HOST, which makes nothing, takes none.
func (s *Setup) lockServer(ctx context.Context) (func(), bool) {
	if s.Check {
		return func() {}, true
	}
	folder := serverKeysFolder(s.KeyFile)
	file := setupLockFile(folder, s.Host)
	if err := ensureServersFolder(folder); err != nil {
		return nil, s.fail(output.SetupFailed(s.Host, err)) // as when its key is kept there
	}
	return s.takeLock(ctx, file, output.SetupWaiting(s.Host))
}

// takeLock takes the lock on file and gives the function that lets it go;
// while another process holds it, it says waiting once and tries again each
// setupLockWait, until it gets it, or ctx ends, which it says as a stop.
// Any other failure is said with the file.
func (s *Setup) takeLock(ctx context.Context, file, waiting string) (func(), bool) {
	release, err := lockAt(file, false)
	if errors.Is(err, errLockHeld) {
		s.say(waiting)
	}
	for errors.Is(err, errLockHeld) {
		select {
		case <-ctx.Done():
			s.say(s.stoppedLine())
			return nil, false
		case <-time.After(setupLockWait):
		}
		release, err = lockAt(file, false)
	}
	if err != nil {
		return nil, s.fail(output.SetupLockFailed(s.Host, file, lockCause(err)))
	}
	return release, true
}

// stoppedLine says setup stopped before the SSH config changed, and
// whether it had changed the server by then.
func (s *Setup) stoppedLine() string {
	if s.serverChanged {
		return output.SetupStoppedBeforeConfig(s.Host)
	}
	return output.SetupStopped(s.Host)
}

// configLock is the lock file, beside this computer's key, that setup holds
// while it changes the SSH config, so two setups, for different servers,
// never both find it unchanged and write over each other (RD-102).
const configLock = "ssh-config.lock"

// writeConfig takes the SSH config's lock, then changes the config
// (changeConfig), holding the lock until the change is checked or put back.
func (s *Setup) writeConfig(ctx context.Context, c configChange) bool {
	file := filepath.Join(filepath.Dir(s.KeyFile), configLock)
	release, ok := s.takeLock(ctx, file, output.ConfigWaiting(s.ConfigFile))
	if !ok {
		return false
	}
	defer release()
	return s.changeConfig(ctx, c)
}

// serverKeyText gives the key the server gets, as its key file holds it:
// the one this computer keeps for the server, or a new one, kept only when
// setup installs it (RD-67), so a check makes nothing.
func (s *Setup) serverKeyText() ([]byte, bool) {
	key, unusable, err := findServerKey(serverKeysFolder(s.KeyFile), s.Host)
	if err != nil {
		return nil, s.fail(output.SetupFailed(s.Host, err))
	}
	for _, file := range unusable {
		// Said, not counted as a change skipped: the key used is fine (RD-83).
		s.say(output.KeptKeyUnusable(s.Host, file, key != nil))
	}
	if key == nil {
		key = make([]byte, proto.KeySize)
		_, _ = rand.Read(key) // crypto/rand.Read never fails
		s.serverKeyNew = true
	}
	s.serverKey = key
	return []byte(proto.KeyText(key)), true
}

// newKey asks to make the key, replacing a file that does not hold one, and
// makes it; it gives neither a key nor an error when the user declined.
func (s *Setup) newKey(ctx context.Context, missing bool) ([]byte, error) {
	change := output.ChangeReplaceLocalKey(s.KeyFile)
	if missing {
		change = output.ChangeCreateKey(s.KeyFile)
	}
	if !s.ask(ctx, change, false) {
		s.declined()
		return nil, nil
	}
	if !missing {
		if err := os.Remove(s.KeyFile); err != nil {
			return nil, &KeyError{File: s.KeyFile, Err: err}
		}
	}
	key, err := CreateKey(s.KeyFile)
	if errors.Is(err, fs.ErrExist) { // another setup made it just now
		return ReadKey(s.KeyFile)
	}
	return key, err
}

// privateKey asks to make the key's file private, keeping the key, so no
// server needs setup again, and makes it so; it gives neither a key nor an
// error when the user declined.
func (s *Setup) privateKey(ctx context.Context) ([]byte, error) {
	if !s.ask(ctx, output.ChangeMakeKeyPrivate(s.KeyFile), false) {
		s.declined()
		return nil, nil
	}
	if err := makePrivate(s.KeyFile); err != nil {
		return nil, &KeyError{File: s.KeyFile, Err: err}
	}
	return ReadKey(s.KeyFile)
}

// declined says what a refused question about the key means: doctor HOST
// says setup is needed, and setup that it stopped or changed nothing.
func (s *Setup) declined() {
	switch {
	case s.Check:
		s.problem(output.DoctorNeedsSetup(s.Host))
	case s.cancelled:
		s.say(output.SetupStopped(s.Host))
	default:
		s.say(output.SetupNothingAgreed(s.Host))
	}
}

// planServer asks about each change the server needs, and gives the agreed
// ones, with what the probe found, so nothing changed since is replaced. A
// missing ~/.redit is made private with the key, so only an open one is a
// change of its own.
func (s *Setup) planServer(
	ctx context.Context,
	p core.Probe,
	keyText, program []byte,
) core.Install {
	in := core.Install{Name: s.Name, KeyWas: p.KeySum, ReditWas: p.ReditSum}
	if p.ReditDir == core.DirOpen && s.ask(ctx, output.ChangePrivateDir(s.Host), true) {
		in.MakeDir = true
	}
	if p.ReditSum != core.Sum(program) &&
		s.ask(ctx, output.ChangeInstallRedit(s.Host, p.Machine, p.ReditSum != ""), true) {
		in.Redit = program
	}
	// A check takes the changes it listed as made, so it judges the startup
	// file and root's copy as setup would after them.
	reditThere := p.ReditSum == core.Sum(program) || in.Redit != nil || s.Check
	s.checkRootCopy(p, program, reditThere)
	private := p.ReditDir != core.DirOpen || in.MakeDir || s.Check
	keyChange := output.ChangeCopyKey(s.Host, core.ServerKey(s.Name))
	if p.KeySum != "" {
		keyChange = output.ChangeReplaceKey(s.Host, core.ServerKey(s.Name))
	}
	switch {
	case p.KeySum == core.Sum(keyText):
	case !private: // others may change what is in the folder, and so the key (RD-65.4)
		s.skip(output.KeyDirOpen(s.Host))
	case s.ask(ctx, keyChange, true):
		in.Key = keyText
	}
	in.Startup = s.planStartup(ctx, p, reditThere, private)
	return in
}

// checkRootCopy notices a /usr/local/bin/redit that someone other than root
// could change, itself or through a folder on its way, or, when redit there
// will be this one, so the line's command copies it, one that differs from
// the redit this redit-local installs; not after setup was stopped. As setup uses sudo only
// for StreamLocalBindUnlink (decision 0016),
// it is a Skipped line: in a check where it is found, counted as a problem,
// and in setup after the end, once redit there is the new one (RD-36).
func (s *Setup) checkRootCopy(p core.Probe, program []byte, reditThere bool) {
	installed := core.InstalledRedit(p.Home)
	var line string
	switch {
	case s.cancelled:
		return
	case p.RootCopyUnsafe():
		// Whatever it holds: someone other than root could change what runs
		// as root (RD-38).
		line = output.RootCopyUnsafe(s.Host, p.RootCopyKind, installed)
	case p.RootCopyOpenDir != "" && p.RootCopyKind != core.CopyNone:
		// A copy only root may change, on a way others may change; this comes
		// before a stale copy, which the next run then says (RD-43).
		line = output.RootCopyFolderOpen(s.Host, p.RootCopyOpenDir)
	case reditThere && core.IsSum(p.RootCopySum) && p.RootCopySum != core.Sum(program):
		line = output.RootCopyStale(s.Host, installed)
	default:
		return
	}
	if s.Check {
		s.skip(line)
		return
	}
	s.afterEnd = line
}

// planStartup works out setup's lines that set VISUAL and EDITOR in the
// login shell's startup file, and asks about them when they need a change.
// When setup cannot offer it, it says why and what to do instead, and goes
// on without it: when redit will not be there, or not this one with its
// fallback, so the editor would be missing; when ~/.redit, where the file is
// prepared, stays open to others; for a shell it does not know, a path to
// redit that callers would split, or a file it cannot change safely.
func (s *Setup) planStartup(
	ctx context.Context,
	p core.Probe,
	reditThere, private bool,
) *core.StartupChange {
	switch {
	case s.cancelled:
		return nil
	case !reditThere:
		s.skip(output.StartupNoRedit(s.Host))
		return nil
	case !private:
		s.skip(output.StartupDirOpen(s.Host))
		return nil
	}
	redit := core.InstalledRedit(p.Home)
	exists := func(file string) bool { return p.Startup[file].Sum != "" }
	profile, err := core.ProfileFor(p.Shell, exists, redit)
	switch {
	case errors.Is(err, core.ErrUnplainPath):
		s.skip(output.StartupUnplainPath(s.Host, redit))
		return nil
	case err != nil:
		s.skip(output.StartupUnknownShell(s.Host, p.Shell, redit))
		return nil
	}
	file := p.Startup[profile.File]
	updated, changed, skip := s.startupText(file, profile, redit)
	if skip != "" {
		s.skip(skip)
		return nil
	}
	replace := core.HasProfileBlock(string(file.Text))
	if !changed ||
		!s.ask(ctx, output.ChangeStartup(s.Host, profile.File, profile.Lines, replace), true) {
		return nil
	}
	return &core.StartupChange{File: profile.File, Text: []byte(updated), Was: file.Sum}
}

// startupText gives the startup file's text with setup's lines, and whether
// that changes it, or the line that says why setup cannot change it.
func (s *Setup) startupText(
	f core.StartupFile,
	profile core.Profile,
	redit string,
) (string, bool, string) {
	switch {
	case f.Sum == core.SumUnreadable:
		return "", false, output.StartupUnreadable(s.Host, profile.File, redit)
	case f.Sum == core.SumUnwritable:
		return "", false, output.StartupUnwritable(s.Host, profile.File, redit)
	case f.TooLarge:
		return "", false, output.StartupTooLarge(
			s.Host,
			profile.File,
			proto.SizeText(core.MaxStartupFile),
			redit,
		)
	}
	updated, changed, err := core.SetProfileBlock(string(f.Text), profile)
	switch {
	case errors.Is(err, core.ErrBrokenBlock):
		return "", false, output.StartupBrokenBlock(s.Host, profile.File)
	case err != nil:
		return "", false, output.StartupNotPlainText(s.Host, profile.File)
	}
	return updated, changed, ""
}

// configChange is the SSH config as it was and as setup would write it, the
// question that asks about it, and the socket the forward makes on the
// server.
type configChange struct {
	old, updated string
	existed      bool
	changed      bool
	agreed       bool
	tagged       bool // the lines are in the Match form, which redit-local ssh needs
	question     string
	socket       string
}

// tagsWork says whether every ssh on this computer, as versions finds them,
// knows Match tagged and ssh -P, so setup's lines can skip the connections
// of redit-local ssh: they all read the same SSH config, and an older one
// refuses the whole of it. An ssh -V that fails or says nothing known gives
// the Host form, which every ssh reads.
func tagsWork(ctx context.Context, versions func(context.Context) ([]string, error)) bool {
	if versions == nil {
		return false
	}
	found, err := versions(ctx)
	if err != nil || len(found) == 0 {
		return false
	}
	for _, version := range found {
		if !core.TagsWork(version) {
			return false
		}
	}
	return true
}

// taggedBlockThere says whether the SSH config holds setup's Match form for
// the host, which an ssh that tags do not work with refuses, so setup cannot
// even reach the server; a config it cannot read is left to planConfig.
func (s *Setup) taggedBlockThere() bool {
	config, err := os.ReadFile(s.ConfigFile)
	return err == nil && core.HasTaggedBlock(string(config), s.Host)
}

// planConfig works out setup's block for the host in the SSH config before
// anything is asked, so a config or socket setup cannot use stops it first;
// tagged writes it in the Match form that redit-local ssh skips.
func (s *Setup) planConfig(p core.Probe, tagged bool) (configChange, bool) {
	dir := core.SocketDir(p)
	line, err := core.ForwardLine(dir, s.Name, s.Port)
	switch {
	case errors.Is(err, core.ErrLongSocketPath):
		return configChange{}, s.fail(output.SocketPathTooLong(s.Host, dir))
	case err != nil:
		return configChange{}, s.fail(output.SocketPathBadCharacter(s.Host, dir))
	}
	old, err := os.ReadFile(s.ConfigFile)
	existed := err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return configChange{}, s.fail(output.ConfigNotWritten(s.ConfigFile, err))
	}
	updated, changed, err := core.SetHostBlock(string(old), s.Host, []string{line}, tagged)
	switch {
	case errors.Is(err, core.ErrBrokenBlock):
		return configChange{}, s.fail(output.ConfigBrokenBlock(s.ConfigFile, s.Host))
	case err != nil:
		return configChange{}, s.fail(output.ConfigNotPlainText(s.ConfigFile))
	}
	return configChange{
		old:     string(old),
		updated: updated,
		existed: existed,
		changed: changed,
		tagged:  tagged,
		question: output.ChangeConfig(
			s.ConfigFile,
			s.Host,
			[]string{core.HostHeader(s.Host, tagged), line},
			core.HasHostBlock(string(old), s.Host),
			tagged,
		),
		socket: path.Join(dir, core.SocketFile(s.Name)),
	}, true
}

// apply makes the agreed changes, the server's first, then says what was done.
func (s *Setup) apply(ctx context.Context, in core.Install, config configChange) int {
	switch {
	case s.Check && s.needed > 0:
		return s.problem(output.DoctorNeedsSetup(s.Host))
	case s.Check && s.skipped > 0:
		return s.problem(output.DoctorCannotSetUp(s.Host))
	case s.Check:
		s.say(output.DoctorServerReady(s.Host))
		return exitOK
	case s.needed == 0 && s.forwardIgnored:
		return s.problem(output.ConfigBlockIgnored(s.ConfigFile, s.Host))
	case s.needed == 0:
		s.say(output.SetupUnchanged(s.Host))
		s.sayAfterEnd()
		return exitOK
	case s.agreed == 0:
		s.say(output.SetupNothingAgreed(s.Host))
		s.sayAfterEnd()
		return exitFailed
	}
	if in.Key != nil && s.serverKeyNew {
		// Kept before the server has it, so the helper knows it at once;
		// one kept for a server that then did not take it is used next time.
		if err := writeServerKey(serverKeysFolder(s.KeyFile), s.Host, s.serverKey); err != nil {
			return s.problem(output.SetupFailed(s.Host, err))
		}
	}
	if in.MakeDir || in.Key != nil || in.Redit != nil || in.Startup != nil {
		if err := InstallOnServer(ctx, s.Server, in); err != nil {
			return s.problem(ServerProblem(s.Host, err))
		}
		s.serverChanged = true
	}
	if config.agreed && !s.writeConfig(ctx, config) {
		return exitFailed
	}
	return s.end(config)
}

// end says how setup ended once the agreed changes are made: a problem when
// the server is set up but ssh ignores setup's lines (RD-95), otherwise done,
// or done in part.
func (s *Setup) end(config configChange) int {
	switch {
	case s.forwardIgnored:
		return s.problem(output.ConfigBlockIgnored(s.ConfigFile, s.Host))
	case s.agreed < s.needed:
		s.say(output.SetupPartly(s.Host))
	default:
		s.say(output.SetupDone(s.Host, config.tagged))
	}
	s.sayAfterEnd()
	return exitOK
}

// sayAfterEnd says the line kept for after setup's last line, if any.
func (s *Setup) sayAfterEnd() {
	if s.afterEnd != "" {
		s.say(s.afterEnd)
	}
}

// ask lists a change and asks whether to make it; only y or yes agrees, and
// the end of the input or a stop is no. A change counts toward Done only when
// it is to the server or the config.
func (s *Setup) ask(ctx context.Context, change string, counts bool) bool {
	if s.cancelled {
		return false
	}
	if counts {
		s.needed++
	}
	s.say(change)
	if s.Check {
		return false
	}
	s.say(output.Ask())
	answer, ok := s.reader.read(ctx)
	if !ok {
		s.cancelled = true
		return false
	}
	if !yes(answer) {
		return false
	}
	if counts {
		s.agreed++
	}
	return true
}

// skip says a change setup cannot make, which a check counts as a problem.
func (s *Setup) skip(line string) {
	if s.Check {
		s.skipped++
	}
	s.say(line)
}

func (s *Setup) say(line string) {
	_ = output.Say(s.Out, line) // the terminal is gone if this fails; setup's outcome stands
}

func (s *Setup) problem(line string) int {
	_ = output.Say(s.Errors, line) // as for say
	return exitFailed
}

// fail says a problem and gives false, for the steps that report success.
func (s *Setup) fail(line string) bool {
	s.problem(line)
	return false
}

// forwardElsewhere says whether ssh already forwards the socket through lines
// other than a block of setup's in the SSH config, such as ones the user moved
// to a file it includes, or wrote for several servers, so setup need not add
// its own. A block of setup's in the config is still kept up to date, and with
// an ssh that knows tags, lines redit-local ssh cannot skip do not count, since
// it sends the user back to setup for ones it can.
func (s *Setup) forwardElsewhere(ctx context.Context, c configChange) bool {
	if core.HasHostBlock(c.old, s.Host) {
		return false
	}
	resolved, err := s.Resolve(ctx, s.Host)
	want := core.Forward{Socket: c.socket, Port: s.Port}
	if err != nil || !slices.Contains(core.Forwards(resolved), want) {
		return false
	}
	if !c.tagged {
		return true
	}
	resolved, err = s.ResolveTagged(ctx, s.Host)
	_, still := forwardFor(resolved, s.Name)
	return err == nil && !still
}

// checkForward checks, when setup's block for the host is already in the SSH
// config, that ssh still forwards the socket, as another program may have
// changed the config since so that ssh ignores the block; setup then ends
// with a problem rather than say all is set up (RD-95). A check, redit-local
// doctor HOST, leaves it to doctor's own look at the forward, which says it.
// An ssh that cannot read the config is left to the other checks.
func (s *Setup) checkForward(ctx context.Context, c configChange) {
	if c.changed || s.Check {
		return // writeConfig checks it once written
	}
	resolved, err := s.Resolve(ctx, s.Host)
	s.forwardIgnored = err == nil && ctx.Err() == nil && !forwardsSocket(resolved, c.socket)
}

// forwardsSocket says whether what ssh -G prints forwards socket.
func forwardsSocket(resolved, socket string) bool {
	return strings.Contains(resolved, "\nremoteforward "+socket+" ")
}

// changeConfig writes the SSH config, after checking nothing changed it since
// setup read it and keeping a private copy of it, then checks with ssh -G
// that ssh reads it and the forward is there; on any failure or a stop it
// puts the old one back.
func (s *Setup) changeConfig(ctx context.Context, c configChange) bool {
	now, err := os.ReadFile(s.ConfigFile)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return s.fail(output.ConfigNotWritten(s.ConfigFile, err))
	}
	if string(now) != c.old || (err == nil) != c.existed {
		return s.fail(output.ConfigChangedMeanwhile(s.ConfigFile, s.Host, s.serverChanged))
	}
	if ctx.Err() != nil {
		s.say(s.stoppedLine())
		return false
	}
	backup, madeDir, err := s.prepareConfig(c)
	if err != nil {
		return s.fail(output.ConfigNotWritten(s.ConfigFile, err))
	}
	put := s.putConfig
	if put == nil {
		put = putConfig
	}
	if err := put(s.ConfigFile, []byte(c.updated), c.existed); err != nil {
		return s.putBack(c, backup, madeDir, output.ConfigNotWritten(s.ConfigFile, err), false)
	}
	resolved, resolveErr := s.Resolve(ctx, s.Host)
	undo := undoConfig{c: c, backup: backup, madeDir: madeDir}
	switch {
	case ctx.Err() != nil:
		undo.line, undo.why, undo.stopped = s.stoppedLine(), output.WhyStopped, true
	case resolveErr == nil && forwardsSocket(resolved, c.socket):
		removeCopy(backup)
		return true
	case resolveErr == nil:
		undo.line, undo.why = output.ConfigNotUsed(s.ConfigFile, s.Host), output.WhyNotUsed(s.Host)
	default:
		said := sshSaid(resolveErr)
		undo.line, undo.why = output.ConfigRestored(s.ConfigFile, said), output.WhyNotRead(said)
	}
	return s.putBackOurs(undo)
}

// undoConfig is a config setup wrote and puts back: what it was, its copy,
// whether setup made ~/.ssh, the line to say once it is back, why it is put
// back, and whether that is a stop.
type undoConfig struct {
	c         configChange
	backup    string
	madeDir   bool
	line, why string
	stopped   bool
}

// prepareConfig keeps a private copy of the config beside the key before it
// is changed, and makes ~/.ssh, private, when it is not there. A copy left by
// a run that crashed is kept; each copy has its own name.
func (s *Setup) prepareConfig(c configChange) (backup string, madeDir bool, err error) {
	if c.existed {
		backup = filepath.Join(filepath.Dir(s.KeyFile), "ssh-config-before-setup-"+
			time.Now().Format("20060102-150405")+"-"+strconv.Itoa(os.Getpid()))
		if err := writePrivateFile(backup, []byte(c.old)); err != nil {
			return "", false, err
		}
	}
	dir := filepath.Dir(s.ConfigFile)
	if _, statErr := os.Stat(dir); errors.Is(statErr, fs.ErrNotExist) {
		if err := makePrivateDir(dir); err != nil {
			removeCopy(backup)
			return "", false, err
		}
		madeDir = true
	}
	return backup, madeDir, nil
}

// putBackOurs is putBack for a config setup wrote, only while it still
// holds what setup wrote: another program's change since is kept, with the
// copy of the earlier config, and setup says so and why it would have put it
// back (RD-65.5). A config setup made that is gone by then is as good as
// removed; one that cannot be read is said as such.
func (s *Setup) putBackOurs(u undoConfig) bool {
	now, err := os.ReadFile(s.ConfigFile)
	switch {
	case err == nil && string(now) == u.c.updated, !u.c.existed && errors.Is(err, fs.ErrNotExist):
		return s.putBack(u.c, u.backup, u.madeDir, u.line, u.stopped)
	case err != nil && u.c.existed:
		return s.fail(output.ConfigNotRestored(s.ConfigFile, u.backup, err))
	case err != nil:
		return s.fail(output.ConfigNewNotRemoved(s.ConfigFile, err))
	}
	return s.fail(output.ConfigChangedAfterSetup(s.ConfigFile, u.backup, u.why))
}

// putBack puts the config back as it was and says line, a problem or, for a
// stop, a status line, or says where the copy is when it cannot.
func (s *Setup) putBack(
	c configChange,
	backup string,
	madeDir bool,
	line string,
	stopped bool,
) bool {
	var err error
	if c.existed {
		err = putConfig(s.ConfigFile, []byte(c.old), true)
	} else if removeErr := os.Remove(s.ConfigFile); removeErr != nil && !errors.Is(removeErr, fs.ErrNotExist) {
		err = fmt.Errorf("remove %s: %w", s.ConfigFile, removeErr)
	}
	switch {
	case err != nil && c.existed:
		return s.fail(output.ConfigNotRestored(s.ConfigFile, backup, err))
	case err != nil:
		return s.fail(output.ConfigNewNotRemoved(s.ConfigFile, err))
	}
	if madeDir {
		_ = os.Remove(filepath.Dir(s.ConfigFile)) // empty again; if not, it stays
	}
	removeCopy(backup)
	if stopped {
		s.say(line)
		return false
	}
	return s.fail(line)
}

// removeCopy deletes the copy of the config once it is not needed.
func removeCopy(backup string) {
	if backup != "" {
		_ = os.Remove(backup) // the config is right; a copy left behind does no harm
	}
}

// putConfig writes the config: in place when it exists, keeping the file and
// its permissions, and as a new file only the user can read otherwise.
func putConfig(file string, content []byte, existed bool) error {
	if !existed {
		return writePrivateFile(file, content)
	}
	//nolint:gosec // G304: the user's own SSH config.
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_TRUNC, 0)
	if err != nil {
		return fmt.Errorf("open %s: %w", file, err)
	}
	return writeSyncClose(f, content)
}

// SSHVersionsWithSSH is what ssh -V prints, to standard error, for the ssh
// on PATH, which setup runs, and for each other ssh this system ships that is
// there (otherSSH), which reads the same SSH config; one of those whose -V
// fails counts as an old one.
func SSHVersionsWithSSH(ctx context.Context) ([]string, error) {
	version, err := sshVersion(ctx, "ssh")
	if err != nil {
		return nil, err
	}
	versions := []string{version}
	for _, program := range otherSSH() {
		if _, statErr := os.Stat(program); statErr != nil {
			continue
		}
		other, _ := sshVersion(ctx, program)
		versions = append(versions, other)
	}
	return versions, nil
}

// sshVersion is what program -V prints, to standard error.
func sshVersion(ctx context.Context, program string) (string, error) {
	out, err := exec.CommandContext(ctx, program, "-V").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s -V: %w", program, err)
	}
	return string(out), nil
}

// ResolveWithSSH is what ssh -G HOST prints: the settings ssh would use for
// the host, read from the user's SSH config without connecting. A failure is
// an SSHError with ssh's own last line.
func ResolveWithSSH(ctx context.Context, host string) (string, error) {
	return resolveSSH(ctx, "ssh", host, nil)
}

// ResolveTaggedWithSSH is ResolveWithSSH for a connection of redit-local ssh.
func ResolveTaggedWithSSH(ctx context.Context, host string) (string, error) {
	return resolveSSH(ctx, "ssh", host, []string{"-P", core.SSHTag})
}

// resolveSSH is what program -G prints for host with the ssh options given
// before it, as ResolveWithSSH says.
func resolveSSH(ctx context.Context, program, host string, options []string) (string, error) {
	var out, errs bytes.Buffer
	args := append(append(slices.Clone(options), "-G", "--"), host)
	//nolint:gosec // G204: ssh with the user's own options, and the host after --.
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Stdout, cmd.Stderr = &out, &errs
	if err := cmd.Run(); err != nil {
		return "", &SSHError{Host: host, Said: lastLine(errs.String()), Err: err}
	}
	return "\n" + out.String(), nil
}
