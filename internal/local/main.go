package local

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
)

// The exit statuses: 0 when the helper stopped as asked, 1 for every problem;
// redit-local ssh gives ssh's own instead, once ssh has run.
const (
	exitOK     = 0
	exitFailed = 1
)

// Main runs redit-local with its arguments and returns its exit status: run,
// the helper, setup HOST, editor, which chooses the editor, doctor, which
// checks this computer, doctor HOST, which checks a server too, sessions,
// which lists, opens or removes kept copies, servers, which lists the
// servers whose keys this computer keeps or deletes one's, history, which
// says how the latest sessions ended, log, which says the latest lines of
// run, stop, which stops run, login on or off, which start run at login or
// stop that, or ssh, which connects as ssh does with a socket of its own, or
// version, which says which build it is.
func Main(args []string, in io.Reader, out, errs io.Writer) int {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
		syscall.SIGHUP,
	)
	defer stop()
	if len(args) > 0 && withArgs[args[0]] != nil {
		return withArgs[args[0]](ctx, args[1:], in, out, errs)
	}
	switch {
	case len(args) == 1 && args[0] == "run":
		return Run(ctx, out, errs)
	case len(args) == 1 && args[0] == "stop":
		return RunStop(ctx, out, errs)
	case len(args) == 2 && args[0] == "login" && (args[1] == "on" || args[1] == "off"):
		return RunLogin(ctx, args[1] == "on", out, errs)
	case len(args) == 1 && args[0] == "log":
		return RunLog(ctx, out, errs)
	case len(args) == 1 && args[0] == "history":
		return RunHistory(ctx, out, errs)
	case len(args) == 1 && args[0] == "editor":
		return RunEditor(ctx, in, out, errs)
	case len(args) == 2 && args[0] == "setup":
		return RunSetup(ctx, args[1], in, out, errs)
	case len(args) == 1 && args[0] == "doctor":
		return RunDoctor(ctx, out, errs)
	case len(args) == 2 && args[0] == "doctor":
		return RunDoctorHost(ctx, args[1], out, errs)
	case len(args) == 1 && (args[0] == "version" || args[0] == "--version"):
		return sayDone(out, versionLine())
	default:
		return sayProblem(errs, usage(args))
	}
}

// withArgs are the commands that take their own arguments and the input.
var withArgs = map[string]func(context.Context, []string, io.Reader, io.Writer, io.Writer) int{
	"ssh":      RunSSH,
	"sessions": RunSessions,
	"servers":  RunServers,
}

// versionLine says which build this redit-local is (RD-5.6).
func versionLine() string {
	info, _ := debug.ReadBuildInfo() // nil when there is none, a development build
	return output.Version("redit-local", core.BuildOf(info))
}

// sayDone says how a command went well, and gives exitOK.
func sayDone(out io.Writer, line string) int {
	_ = output.Say(out, line) // the terminal is gone if this fails
	return exitOK
}

// sayProblem says a command's problem, and gives exitFailed.
func sayProblem(errs io.Writer, line string) int {
	_ = output.Say(errs, line) // as for sayDone
	return exitFailed
}

// usages are the lines for a command given the wrong arguments.
var usages = map[string]func() string{
	"login":  output.LoginUsage,
	"setup":  output.SetupUsage,
	"doctor": output.DoctorUsage,
}

// takesNothing are the commands that take no arguments (RD-79).
var takesNothing = []string{"run", "stop", "editor", "log", "history", "version", "--version"}

// usage is the line for arguments redit-local does not take: how to use the
// command they name, or which commands there are.
func usage(args []string) string {
	switch {
	case len(args) > 0 && usages[args[0]] != nil:
		return usages[args[0]]()
	case len(args) > 0 && slices.Contains(takesNothing, args[0]):
		return output.TakesNothing(args[0])
	}
	return output.LocalUsage(args)
}

// RunSetup is redit-local setup HOST: it prepares the server with this
// computer's settings, key and SSH config, asking on in.
func RunSetup(ctx context.Context, host string, in io.Reader, out, errs io.Writer) int {
	s, ok := setupFor(host, in, out, errs, true)
	if !ok {
		return exitFailed
	}
	return s.Run(ctx)
}

// RunDoctorHost is redit-local doctor HOST: it checks this computer, then the
// server, as setup would, saying each change setup would offer without asking
// or changing anything.
func RunDoctorHost(ctx context.Context, host string, out, errs io.Writer) int {
	d, ok := newDoctor(out, errs)
	if !ok {
		return exitFailed
	}
	return d.RunWithServer(ctx, host, func() (*Setup, bool) {
		return setupFor(host, strings.NewReader(""), out, errs, false)
	})
}

// setupFor makes the setup of a server with this computer's settings, key
// and SSH config, asking which editor first when chooseEditor is set and
// the settings name none; it says why when it cannot.
func setupFor(host string, in io.Reader, out, errs io.Writer, chooseEditor bool) (*Setup, bool) {
	s := &Setup{
		Host:          host,
		Server:        SSH{Host: host, Errors: errs},
		Resolve:       ResolveWithSSH,
		ResolveTagged: ResolveTaggedWithSSH,
		SSHVersions:   SSHVersionsWithSSH,
		Answers:       bufio.NewReader(in),
		Out:           out,
		Errors:        errs,
		Name:          computerName(),
	}
	f, err := localFiles()
	if err == nil {
		var settings Settings
		// setup needs only the port, and may ask for the editor; run says
		// what is wrong with one that is set.
		settings, err = loadForChoice(f.settings, systemEditor)
		s.Port = settings.Port
		if err == nil && chooseEditor {
			s.editor = editorQuestion(f.settings, settings, InstalledEditors())
		}
	}
	if err != nil {
		_ = output.Say(errs, startProblem(err, f.settings))
		return nil, false
	}
	s.KeyFile, s.ConfigFile = f.key, f.config
	return s, true
}

// RunDoctor is redit-local doctor: it checks this computer.
func RunDoctor(ctx context.Context, out, errs io.Writer) int {
	d, ok := newDoctor(out, errs)
	if !ok {
		return exitFailed
	}
	return d.Run(ctx)
}

// newDoctor makes the checks of this computer with its own places; it says
// why when it cannot.
func newDoctor(out, errs io.Writer) (*Doctor, bool) {
	d := &Doctor{
		Resolve:     ResolveWithSSH,
		SSHVersions: SSHVersionsWithSSH,
		Out:         out,
		Errors:      errs,
		Name:        computerName(),
	}
	if loginHere() == "" { // where login on refuses, doctor does not send the user to it
		d.Login = loginOfThisProgram
	}
	f, err := localFiles()
	d.SettingsFile, d.KeyFile, d.ConfigFile = f.settings, f.key, f.config
	if err != nil {
		_ = output.Say(errs, startProblem(err, d.SettingsFile))
		return nil, false
	}
	d.Sessions, _ = SessionsRoot() // without it, the count of kept sessions is left out
	return d, true
}

// files are this computer's settings file, key and SSH config.
type files struct {
	settings, key, config string
}

// localFiles finds this computer's files; with an error, the settings file
// as far as it was found, for the line that names it.
func localFiles() (files, error) {
	var f files
	var err error
	if f.settings, err = SettingsFile(); err != nil {
		return f, err
	}
	if f.key, err = KeyFile(); err != nil {
		return f, err
	}
	f.config, err = sshConfigFile()
	return f, err
}

// sshConfigFile is the user's SSH config.
func sshConfigFile() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err //nolint:wrapcheck // startProblem reads it as it is.
	}
	return filepath.Join(home, ".ssh", "config"), nil
}

// computerName is this computer's name, made from its host name; an empty
// host name gives the name "computer".
func computerName() string {
	hostname, _ := os.Hostname()
	return core.ComputerName(hostname)
}

// Run is redit-local run: it reads the settings and the key, removes old
// session folders, and serves redit until ctx ends. Every line it says also
// goes to its log.
func Run(ctx context.Context, out, errs io.Writer) int {
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	h, err := newHelper()
	out, errs, windowProblem := shownIn(h.Settings, stop, out, errs)
	var logProblem string
	h.Out, h.Errors, logProblem = logged(out, errs)
	h.Notify = notifyHere
	h.startNotifications()
	defer h.stopNotifications(notifyWait)
	for _, problem := range []string{logProblem, windowProblem} {
		if problem != "" {
			h.problemLine(problem)
		}
	}
	if err != nil {
		h.problemLine(startProblem(err, h.SettingsFile))
		return exitFailed
	}
	ln, release, line := h.listenAlone(ctx)
	if line != "" {
		h.problemLine(line)
		return exitFailed
	}
	defer release()
	// Holding the port and the sessions folder's run lock, with no run
	// answering on the port its stop file names (listenAlone), makes this the
	// only redit-local run, so no session is open yet and none of the old
	// folders can be in use.
	h.tidySessions()
	// Before Serve: redit-local stop reads the stop file once its handshake
	// passed, which only Serve lets happen (RD-72).
	removeSecret := h.keepStopSecret(stopFileBeside(h.Sessions))
	defer removeSecret()
	h.say(output.HelperReady(h.Settings.Port, inTerminal()))
	if line := defaultLine(h.Settings, h.SettingsFile); line != "" {
		h.say(line)
	}
	if h.Serve(ctx, ln) != nil { // Serve said why
		return exitFailed
	}
	return exitOK
}

// lockProblem says why a lock file in the sessions folder could not be
// taken, naming it when it can (RD-93).
func lockProblem(err error, sessions string) string {
	if le, ok := errors.AsType[*lockError](err); ok {
		return output.SessionsLockFailed(le.file, sessions, le.err)
	}
	return output.SessionsLockFailed(sessions, sessions, err)
}

// tidySessions removes the old session folders and says of the others that
// none is open, as none is at a run's start.
func (h *Helper) tidySessions() {
	if err := RemoveOld(h.Sessions, time.Now()); err != nil {
		h.problemLine(output.OldNotRemoved(h.Sessions, err))
	}
	clearOpen(h.Sessions)
}

// listenAlone listens on the port setting, unless a redit-local run already
// runs on another port, and takes the sessions folder's run lock, so only
// one run serves it, even two started at the same moment on different ports
// (RD-93); it gives the listener, the lock's release, and the line that says
// why it did not.
func (h *Helper) listenAlone(ctx context.Context) (net.Listener, func(), string) {
	if line := runsElsewhere(ctx, h.Sessions, h.Settings.Port, h.Key); line != "" {
		return nil, nil, line
	}
	ln, err := Listen(ctx, h.Settings.Port)
	if err != nil {
		return nil, nil, startProblem(err, h.SettingsFile)
	}
	release, err := lockSessions(h.Sessions, runLock, false)
	switch {
	case errors.Is(err, errLockHeld):
		_ = ln.Close()
		return nil, nil, output.HelperFolderTaken(h.Sessions)
	case err != nil:
		_ = ln.Close()
		return nil, nil, lockProblem(err, h.Sessions)
	}
	return ln, release, ""
}

// runsElsewhere says, when a redit-local run with key answers on the port
// the stop file beside sessions names, other than port, that it runs there,
// with stop and run again as the fix, or "" otherwise. A second redit-local
// run says it rather than start beside it, and doctor says it too; the same
// port is the port's own business, where Listen fails (RD-65.6, RD-84).
func runsElsewhere(ctx context.Context, sessions string, port int, key []byte) string {
	_, running, err := readStopFile(stopFileBeside(sessions))
	if err != nil || running == 0 || running == port || !helperAnswers(ctx, running, key) {
		return ""
	}
	return output.HelperRunsElsewhere(running, port)
}

// defaultLine is what redit-local run says about the editor when none is
// chosen: the system's own, and how to choose another; "" when one is.
func defaultLine(s Settings, settingsFile string) string {
	if s.Editor != "" || len(s.EditorCommand) > 0 {
		return ""
	}
	return output.HelperSystemEditor(
		s.ChosenEditor().Display,
		settingsFile,
		systemEditorNote,
		otherEditor(InstalledEditors(), s.systemName()),
	)
}

// otherEditor says whether redit-local editor has an editor to offer besides
// the system's own, the rule named system, or none, which nothing is named.
func otherEditor(installed []EditorRule, system string) bool {
	return slices.ContainsFunc(installed, func(r EditorRule) bool { return r.Name != system })
}

// notifyWait is how long redit-local run waits, as it ends, for the
// notifications still to be shown, such as the problem that stops it.
const notifyWait = 15 * time.Second

// notifyHere shows the helper's notifications; tests replace it, so they
// never show one.
var notifyHere = systemNotify

// newHelper finds the helper's places and reads its settings and key; Run
// gives it its writers once the settings say where its lines go.
func newHelper() (*Helper, error) {
	h := &Helper{}
	var err error
	if h.SettingsFile, err = SettingsFile(); err != nil {
		return h, err
	}
	if h.Settings, err = LoadSettings(h.SettingsFile); err != nil {
		return h, err
	}
	if h.Sessions, err = SessionsRoot(); err != nil {
		return h, err
	}
	keyFile, err := KeyFile()
	if err != nil {
		return h, err
	}
	h.Key, err = ReadKey(keyFile)
	h.ServerKeys = serverKeysFolder(keyFile)
	return h, err
}

// startProblem is the line for a problem that stops the helper from starting.
func startProblem(err error, settingsFile string) string {
	if settingsErr, ok := errors.AsType[*SettingsError](err); ok {
		return settingsErr.Problem()
	}
	if keyErr, ok := errors.AsType[*KeyError](err); ok {
		return keyErr.Problem()
	}
	if listenErr, ok := errors.AsType[*ListenError](err); ok {
		return listenErr.Problem(settingsFile)
	}
	return output.NoPlace(err)
}

// inTerminal says whether redit-local runs in a terminal, where Ctrl+C stops
// it, by opening the terminal's own device; tests replace it.
var inTerminal = func() bool {
	f, err := os.OpenFile(terminalDevice, os.O_RDWR, 0)
	if err == nil {
		_ = f.Close() // only a check
	}
	return err == nil
}
