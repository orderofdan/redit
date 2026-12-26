package local

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"

	"github.com/orderofdan/redit/internal/core"
	"github.com/orderofdan/redit/internal/output"
	"github.com/orderofdan/redit/internal/proto"
)

// A Doctor is redit-local doctor: it checks this computer, one line for each
// check, OK or a problem with how to fix it, without changing anything: the
// settings, the editor, this computer's key, how many sessions are kept,
// redit-local run answering on the port, whether redit-local run starts at login as login on would set it up
// now, and, for each server set up, that ssh forwards this computer's socket
// there to the port.
type Doctor struct {
	SettingsFile string
	KeyFile      string
	ConfigFile   string
	Name         string                                                 // this computer's name
	Resolve      func(ctx context.Context, host string) (string, error) // what ssh -G HOST prints
	SSHVersions  func(ctx context.Context) ([]string, error)            // as for Setup
	// Login says what starts redit-local run at login (loginNow); without
	// it, as in tests and on a Windows that login does not work on, that
	// check is left out.
	Login     func(window bool) (loginState, error)
	Sessions  string // the sessions folder, whose kept sessions doctor counts and beside which the stop file names a run's port; "" leaves both out
	Out       io.Writer
	Errors    io.Writer
	problems  int
	portKnown bool // the settings gave the port, so setup can read them too
}

// Run runs the checks and gives 0 when all are OK, 1 otherwise.
func (d *Doctor) Run(ctx context.Context) int {
	d.check(ctx)
	return d.finish(ctx)
}

// check runs the checks of this computer, in order, until a stop. With
// settings that lose the port, the checks that need it wait for the fix.
func (d *Doctor) check(ctx context.Context) {
	d.say(versionLine())
	settings, portKnown := d.settings()
	d.portKnown = portKnown
	key, haveKey := d.key()
	d.kept()
	switch {
	case ctx.Err() != nil:
		return
	case !portKnown:
		d.say(output.DoctorPortUnknown(d.SettingsFile))
		return
	case haveKey:
		d.helper(ctx, settings.Port, key)
	}
	if ctx.Err() == nil {
		d.login(settings)
		d.forwards(ctx, settings.Port)
	}
}

// RunWithServer is doctor HOST: the checks of this computer, then the
// server's, through the setup server gives in check mode, which says each
// change setup would offer and changes nothing. With settings setup cannot
// read, the server waits for their fix.
func (d *Doctor) RunWithServer(ctx context.Context, host string, server func() (*Setup, bool)) int {
	d.check(ctx)
	switch {
	case ctx.Err() != nil:
	case !d.portKnown:
		d.say(output.DoctorServerSkipped(host))
	default:
		s, ok := server()
		if ok {
			s.Check = true
			ok = s.Run(ctx) == exitOK
		}
		if !ok {
			d.problems++
		}
	}
	return d.finish(ctx)
}

// finish says how the checks went, or that they were stopped, and gives the
// exit status.
func (d *Doctor) finish(ctx context.Context) int {
	switch {
	case ctx.Err() != nil:
		d.say(output.DoctorCancelled())
		return exitFailed
	case d.problems > 0:
		d.say(output.DoctorDone(d.problems))
		return exitFailed
	default:
		d.say(output.DoctorDone(0))
		return exitOK
	}
}

// settings reads the settings and checks the editor they choose. It gives
// whether the port is known: a problem only with the editor still gives it.
func (d *Doctor) settings() (Settings, bool) {
	s, err := LoadSettings(d.SettingsFile)
	settingsErr, isSettingsErr := errors.AsType[*SettingsError](err)
	switch {
	case isSettingsErr:
		d.problem(settingsErr.Problem())
		return s, settingsErr.editorOnly()
	case err != nil:
		d.problem(startProblem(err, d.SettingsFile))
		return s, false
	}
	_, statErr := os.Stat(d.SettingsFile)
	d.say(output.DoctorSettings(d.SettingsFile, statErr == nil))
	d.editor(s)
	return s, true
}

// login says whether redit-local run starts at login, as login on would
// set it up now, with the login setting.
func (d *Doctor) login(s Settings) {
	if d.Login == nil {
		return
	}
	state, err := d.Login(s.Login == loginWindow)
	switch {
	case err != nil:
		d.problem(output.DoctorLoginUnreadable(err))
	case state == loginStale:
		d.problem(output.DoctorLoginStale())
	case state == loginSwitchedOff:
		d.problem(loginSwitchedOffLine())
	default:
		d.say(output.DoctorLogin(state == loginCurrent))
	}
}

// editor finds the chosen editor's program, as starting it would, without
// starting it.
func (d *Doctor) editor(s Settings) {
	rule := s.ChosenEditor()
	program, err := rule.Locate()
	if err == nil {
		_, err = rule.startArgs(program) // what Start reads first, such as VS Code's cli.js
	}
	if launchErr, ok := errors.AsType[*LaunchError](err); ok {
		d.problem(launchErr.Problem(d.SettingsFile))
		return
	}
	d.say(output.DoctorEditor(rule.Display, program))
}

// key reads this computer's key.
func (d *Doctor) key() ([]byte, bool) {
	key, err := ReadKey(d.KeyFile)
	if err != nil {
		d.problem(startProblem(err, d.SettingsFile))
		return nil, false
	}
	d.say(output.DoctorKey(d.KeyFile))
	return key, true
}

// kept says how many sessions are kept, and how much they hold, which
// redit-local run removes 14 days after each was made or last opened again
// (RD-65.7, RD-73, RD-78).
// It is never a problem: a copy kept is one to look at.
func (d *Doctor) kept() {
	if d.Sessions == "" {
		return
	}
	count, size, err := keptSessions(d.Sessions)
	if err != nil {
		d.problem(output.DoctorSessionsUnreadable(d.Sessions, err))
		return
	}
	d.say(output.DoctorSessions(d.Sessions, count, size))
}

// helper checks that redit-local run answers on the port, by passing the
// handshake as redit would and closing without a session, which the helper
// takes as no session. When nothing answers, it checks that the port could
// be listened on, which names a port Windows keeps or one taken.
func (d *Doctor) helper(ctx context.Context, port int, key []byte) {
	c, err := connectHelper(ctx, port, key)
	if c.raw == nil {
		ln, listenErr := Listen(ctx, port)
		switch {
		case ctx.Err() != nil:
		case listenErr != nil:
			d.problem(startProblem(listenErr, d.SettingsFile))
		default:
			_ = ln.Close() // only a check
			d.notRunning(ctx, port, key)
		}
		return
	}
	defer c.Close()
	version, isVersion := errors.AsType[*proto.VersionError](err)
	switch {
	case err == nil:
		d.say(output.DoctorHelper(port))
	case ctx.Err() != nil:
	case errors.Is(err, proto.ErrWrongKey):
		d.problem(output.DoctorHelperWrongKey(port))
	case isVersion:
		d.problem(output.DoctorHelperVersion(port, version))
	default:
		d.problem(output.PortInUse(port, d.SettingsFile))
	}
}

// notRunning says that nothing answers on the port setting, or, when a run
// started before the setting changed answers on the port its stop file
// names, that it runs there (RD-84).
func (d *Doctor) notRunning(ctx context.Context, port int, key []byte) {
	if d.Sessions != "" {
		if line := runsElsewhere(ctx, d.Sessions, port, key); line != "" {
			d.problem(line)
			return
		}
	}
	if ctx.Err() == nil { // stopped while it looked: nothing is known
		d.problem(output.DoctorHelperNotRunning(port))
	}
}

// forwards checks, for each server with setup's lines in the SSH config, and
// each other one setup made a key for that ssh forwards this computer's
// socket to, such as through lines in a file the config includes, that the
// forward leads to the port.
func (d *Doctor) forwards(ctx context.Context, port int) {
	config, err := os.ReadFile(d.ConfigFile)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		d.problem(output.DoctorConfigUnreadable(d.ConfigFile, err))
		return
	}
	hosts := core.SetupHosts(string(config))
	tagged := tagsWork(ctx, d.SSHVersions)
	for _, host := range hosts {
		if !tagged && core.HasTaggedBlock(string(config), host) {
			d.problem(output.ConfigNeedsNewerSSH(d.ConfigFile, host))
			continue
		}
		d.forward(ctx, host, port, true)
	}
	found := len(hosts) > 0
	for _, host := range d.otherServers(hosts) {
		found = d.forward(ctx, host, port, false) || found
	}
	if !found && ctx.Err() == nil {
		d.problem(output.DoctorNoServers(d.ConfigFile))
	}
}

// otherServers lists the servers this computer keeps keys for that are not in
// hosts, in any letter case, as ssh matches setup's lines.
func (d *Doctor) otherServers(hosts []string) []string {
	folder := serverKeysFolder(d.KeyFile)
	kept, err := keptServers(folder)
	if err != nil {
		d.problem(output.FolderNotListed(folder, err))
	}
	var others []string
	for _, s := range kept {
		host := s.shown.Host
		if !slices.ContainsFunc(hosts, func(h string) bool { return strings.EqualFold(h, host) }) {
			others = append(others, host)
		}
	}
	return others
}

// forward checks that ssh forwards this computer's socket on host to the port,
// and gives whether it said anything: a host without setup's lines in the SSH
// config is left out when ssh makes no forward or cannot read its settings, as
// its key alone does not say the user still wants one.
func (d *Doctor) forward(ctx context.Context, host string, port int, lines bool) bool {
	resolved, err := d.Resolve(ctx, host)
	f, ok := forwardFor(resolved, d.Name)
	switch {
	case ctx.Err() != nil:
		return false
	case err != nil && lines:
		d.problem(output.ResolveFailed(host, sshSaid(err)))
	case ok && f.Port == port:
		d.say(output.DoctorForward(host, port))
	case ok || lines:
		d.problem(output.DoctorNoForward(host, port))
	default:
		return false
	}
	return true
}

func (d *Doctor) say(line string) {
	_ = output.Say(d.Out, line) // the terminal is gone if this fails
}

func (d *Doctor) problem(line string) {
	d.problems++
	_ = output.Say(d.Errors, line) // as for say
}
